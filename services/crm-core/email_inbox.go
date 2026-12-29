package crm

// The Mail page's list: emails with leads as conversations, one lead and one subject each, and why an email may not go to a lead now,
// asked before anyone writes one (D444).

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// emailSetUp is whether this installation can send email to leads and take their replies.
func (s *server) emailSetUp() bool {
	return s.mail != nil && s.cfg.emailReplyDomain != "" && s.cfg.emailPublicURL != ""
}

func emailRefused(code, message string) error {
	return &apiError{http.StatusConflict, code, message}
}

// emailing is a refusal as the page reads it before sending: code for a link that helps, message for the person. Any other error is
// answered as one.
func emailing(refused error) (map[string]any, error) {
	var why *apiError
	if errors.As(refused, &why) {
		return map[string]any{"allowed": false, "code": why.code, "message": why.message}, nil
	}
	return map[string]any{"allowed": refused == nil, "code": "", "message": ""}, refused
}

// emailRoute is where an email to a lead goes, and whose name and domain it carries.
type emailRoute struct {
	to                            *mail.Address
	agency, postal, domain, local string
}

// agencyEmails checks what the agency needs before it emails leads: email set up, its bounces and complaints, its postal address and a
// verified domain. client is the lead's client, whose own domain goes first (D161, D319); without a lead, any verified domain will do.
func (s *server) agencyEmails(ctx context.Context, tx pgx.Tx, sc scope, client string, anyDomain bool) (emailRoute, error) {
	var out emailRoute
	if !s.emailSetUp() {
		return out, s.emailOff()
	}
	if !sc.can("message") || sc.external() {
		return out, forbidden("Your role does not write to leads.")
	}
	if err := emailAllowed(ctx, tx); err != nil {
		return out, err
	}
	if err := tx.QueryRow(ctx, `SELECT name, postal_address FROM orgs WHERE id = cw_org()`).Scan(&out.agency, &out.postal); err != nil {
		return out, err
	}
	if out.postal == "" {
		return out, emailRefused("no_postal_address", "Set the agency's postal address first: every email carries it.")
	}
	err := tx.QueryRow(ctx, `SELECT domain, from_local FROM sending_domains WHERE status = 'verified' AND (client_id = $1::uuid OR client_id IS NULL OR $2)
		ORDER BY client_id NULLS LAST LIMIT 1`, nullID(client), anyDomain).Scan(&out.domain, &out.local)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, emailRefused("no_domain", "This agency (or the lead's client) has no verified sending domain yet.")
	}
	return out, err
}

// emailTo checks that the person may email this lead now.
func (s *server) emailTo(ctx context.Context, tx pgx.Tx, sc scope, lead map[string]any) (emailRoute, error) {
	if !s.emailSetUp() {
		return emailRoute{}, s.emailOff()
	}
	if !canEditLead(sc, lead) {
		return emailRoute{}, notFound("The lead was not found, or is not one you work.")
	}
	to, err := mail.ParseAddress(asString(lead["email"]))
	if err != nil {
		return emailRoute{}, emailRefused("no_email", "The lead has no email address that can receive mail.")
	}
	var unsubscribed bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM email_unsubscribes WHERE address = lower($1))`, to.Address).Scan(&unsubscribed); err != nil {
		return emailRoute{}, err
	}
	if unsubscribed {
		return emailRoute{}, emailRefused("unsubscribed", "This address unsubscribed from the agency's emails, bounced or complained.")
	}
	route, err := s.agencyEmails(ctx, tx, sc, asString(lead["client_id"]), false)
	route.to = to
	return route, err
}

// emailsLooked is how many of the latest emails the list is made from.
const emailsLooked = 2000

// myEmails is GET /api/v1/emails?rows=: the conversations by email with the leads the person sees, newest first, with their leads, and
// whether the agency can email leads at all (sending).
func (s *server) myEmails(q *req) error {
	if q.sc.external() {
		return forbidden("Emails with leads are the agency's.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	f := reach(q.sc)
	me, answers := f.value(q.sc.userID)+"::uuid", f.value(q.sc.can("message"))+"::boolean"
	list, err := queryJSON(ctx, tx, `WITH latest AS (
			SELECT e.id, e.lead_id, e.direction, e.user_id, e.subject, e.body, e.status, e.waiting, e.created_at, email_conversation(e.lead_id, e.subject) AS conversation, l.assignee_id
			FROM lead_emails e JOIN leads l ON l.id = e.lead_id WHERE e.org_id = cw_org() AND `+f.where+` ORDER BY e.created_at DESC, e.id LIMIT `+strconv.Itoa(emailsLooked)+`),
		one AS (
			SELECT DISTINCT ON (conversation) *, count(*) OVER (PARTITION BY conversation) AS emails, bool_or(waiting) OVER (PARTITION BY conversation) AS waits,
				bool_or(direction = 'outgoing') OVER (PARTITION BY conversation) AS sent
			FROM latest ORDER BY conversation, created_at DESC, id)
		SELECT jsonb_build_object('id', o.conversation, 'lead_id', o.lead_id, 'subject', regexp_replace(o.subject, '^((re|fw|fwd)\s*:\s*)+', '', 'i'),
			'direction', o.direction, 'user_id', o.user_id, 'body', left(o.body, 300), 'status', o.status, 'at', o.created_at, 'emails', o.emails, 'waiting', o.waits, 'sent', o.sent,
			-- New to whoever works the lead. The team's leads get a task once it waited too long (checkEmailWaits).
			'unread', o.direction = 'incoming' AND o.created_at > coalesce(k.read_at, '-infinity') AND (o.assignee_id = `+me+` OR o.assignee_id IS NULL AND `+answers+`),
			'archived', k.archived_at IS NOT NULL AND NOT (o.direction = 'incoming' AND o.created_at > k.archived_at))
		FROM one o LEFT JOIN email_marks k ON k.user_id = `+me+` AND k.conversation = o.conversation
		ORDER BY o.created_at DESC, o.id LIMIT `+strconv.Itoa(queryRows(q)), f.args...)
	if err != nil {
		return err
	}
	_, refused := s.agencyEmails(ctx, tx, q.sc, "", true)
	may, err := emailing(refused)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, idsOf(list, "lead_id"))
	if err != nil {
		return err
	}
	if list == nil {
		list = []json.RawMessage{}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"conversations": list, "sending": may, "records": map[string]any{"leads": leads}})
	return nil
}

// markEmails is POST /api/v1/leads/{id}/emails/{conversation}/{read|archive|unarchive}: what this person has read, or put away until the
// lead writes again.
func (s *server) markEmails(q *req) error {
	set, ok := map[string]string{"read": "read_at = now()", "archive": "read_at = now(), archived_at = now()", "unarchive": "archived_at = NULL"}[q.r.PathValue("action")]
	id, conversation := q.r.PathValue("id"), q.r.PathValue("conversation")
	if !ok || !validID(id) || !validID(conversation) || q.sc.external() {
		return notFound("No such conversation.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if l, err := (&run{s: s, ctx: ctx, sc: q.sc, tx: tx}).lead(id, false); err != nil || l == nil {
		return notFound("No such conversation.")
	}
	tag, err := tx.Exec(ctx, `INSERT INTO email_marks (org_id, user_id, lead_id, conversation) SELECT cw_org(), $1, $2, $3
		WHERE EXISTS (SELECT 1 FROM lead_emails WHERE lead_id = $2 AND email_conversation(lead_id, subject) = $3)
		ON CONFLICT (org_id, user_id, conversation) DO UPDATE SET lead_id = EXCLUDED.lead_id`, q.sc.userID, id, conversation)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("No such conversation.")
	}
	if _, err := tx.Exec(ctx, `UPDATE email_marks SET `+set+` WHERE user_id = $1 AND conversation = $2`, q.sc.userID, conversation); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
