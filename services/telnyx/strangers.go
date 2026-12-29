package telnyx

// Texts from numbers that are no lead of the agency's (D447). They are listed with the leads' conversations and seen by whoever answers
// unknown people on the number they wrote to (numbers.user_id) or has that number, those who lead their team, the owner and admins.
// Nobody texts back before the number is a lead: added as a new one, or given to a lead who writes from another phone. From then on it
// is that lead's conversation, with every check a text to a lead has.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// strangersReply is what the CRM says about numbers for one person: whether they see numbers masked, whether they may add leads, and
// which of the numbers are leads of the agency, also those this person may not see.
type strangersReply struct {
	Masked bool             `json:"masked"`
	MayAdd bool             `json:"may_add"`
	Leads  []strangerIsLead `json:"leads"`
}

type strangerIsLead struct {
	Phone      string `json:"phone"`
	LeadID     string `json:"lead_id"`
	AssigneeID string `json:"assignee_id"`
}

func (c *crmClient) strangers(ctx context.Context, org, user string, phones []string) (strangersReply, error) {
	var out strangersReply
	return out, c.post(ctx, "/internal/v1/dialer/strangers", map[string]any{"org_id": org, "user_id": user, "phones": phones}, &out)
}

func (c *crmClient) strangerLead(ctx context.Context, org, user, id, phone, lead, name string) (opAnswer, error) {
	var out opAnswer
	return out, c.post(ctx, "/internal/v1/dialer/stranger-lead", map[string]any{"org_id": org, "user_id": user, "operation_id": id, "phone": phone, "lead_id": lead,
		"payload": map[string]any{"name": name}}, &out)
}

// strangerReach answers, for the agency's numbers someone wrote to, whether this person sees it and whether it is theirs to answer.
func (s *server) strangerReach(ctx context.Context, sc scope) (func(numbers []string) (sees, answers bool), error) {
	if !sc.can("message") {
		return func([]string) (bool, bool) { return false, false }, nil
	}
	type held struct{ answers, has, team string }
	rows, err := s.st.db.Query(ctx, `SELECT phone_number, user_id::text, coalesce(assigned_to::text, ''), coalesce(team_id::text, '') FROM numbers WHERE org_id = $1`, sc.orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	numbers := map[string]held{}
	for rows.Next() {
		var phone string
		var h held
		if err := rows.Scan(&phone, &h.answers, &h.has, &h.team); err != nil {
			return nil, err
		}
		numbers[phone] = h
	}
	leads := map[string]bool{} // people, by whether this person leads a team of theirs
	leadsOf := func(user string) bool {
		if user == "" || len(sc.managed) == 0 {
			return false
		}
		if known, ok := leads[user]; ok {
			return known
		}
		g, err := s.rules.grant(ctx, user, sc.orgID, false)
		leads[user] = err == nil && slices.ContainsFunc(g.TeamIDs, func(team string) bool { return slices.Contains(sc.managed, team) })
		return leads[user]
	}
	return func(texted []string) (sees, answers bool) {
		sees = sc.runsAgency()
		for _, phone := range texted {
			h, ok := numbers[phone]
			if !ok {
				continue
			}
			answers = answers || h.answers == sc.userID || h.has == sc.userID
			sees = sees || answers || h.team != "" && slices.Contains(sc.managed, h.team) || leadsOf(h.answers) || leadsOf(h.has)
		}
		return sees, answers
	}, rows.Err()
}

type stranger struct {
	id, phone string
	texted    []string // the agency's numbers they wrote to
}

// stranger is the unknown number behind an id, for someone who sees it; nil when the id is none (a lead's).
func (s *server) stranger(ctx context.Context, sc scope, id string) (*stranger, error) {
	if !validID(id) {
		return nil, nil
	}
	st := stranger{id: id}
	var lead string
	err := s.st.db.QueryRow(ctx, `SELECT phone_number, coalesce(lead_id::text, ''),
			ARRAY(SELECT DISTINCT to_number FROM sms_messages m WHERE m.org_id = x.org_id AND m.lead_id IS NULL AND m.from_number = x.phone_number)
		FROM sms_strangers x WHERE org_id = $1 AND id = $2`, sc.orgID, id).Scan(&st.phone, &lead, &st.texted)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	reach, err := s.strangerReach(ctx, sc)
	if err != nil {
		return nil, err
	}
	if lead != "" {
		return nil, notFound("This number is a lead now. Open the lead's conversation.")
	}
	if sees, _ := reach(st.texted); !sees {
		return nil, notFound("No such conversation.")
	}
	return &st, nil
}

// maySeeStranger refuses someone who does not see the texts of this unknown number.
func (s *server) maySeeStranger(ctx context.Context, sc scope, phone string) error {
	var id string
	err := s.st.db.QueryRow(ctx, `SELECT id::text FROM sms_strangers WHERE org_id = $1 AND phone_number = $2 AND lead_id IS NULL`, sc.orgID, phone).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("No such conversation.")
	}
	if err == nil {
		_, err = s.stranger(ctx, sc, id)
	}
	return err
}

// shownPhone is a number as this person sees numbers: masked for a caller (D163).
func shownPhone(phone string, masked bool) string {
	if masked && len(phone) > 4 {
		return "••• " + phone[len(phone)-4:]
	}
	return phone
}

// strangerList are the unknown numbers' lines of the Inbox, newest first; with since, those that changed after it. A number that has
// become a lead meanwhile (added by hand, imported) is linked to it here, and is not among them.
func (s *server) strangerList(ctx context.Context, sc scope, since *time.Time) ([]textConversation, bool, error) {
	list := []textConversation{}
	if !sc.can("message") {
		return list, false, nil
	}
	// A number is given its id the first time its texts are listed, and a new one if it was a lead that is gone.
	if _, err := s.st.db.Exec(ctx, `INSERT INTO sms_strangers (org_id, phone_number)
		SELECT DISTINCT org_id, from_number FROM sms_messages m WHERE org_id = $1 AND lead_id IS NULL AND direction = 'incoming' AND from_number <> ''
			AND NOT EXISTS (SELECT 1 FROM sms_strangers x WHERE x.org_id = $1 AND x.phone_number = m.from_number AND x.lead_id IS NULL)
		ON CONFLICT (org_id, phone_number) DO UPDATE SET id = gen_random_uuid(), lead_id = NULL, linked_at = NULL WHERE sms_strangers.lead_id IS NOT NULL`, sc.orgID); err != nil {
		return nil, false, err
	}
	rows, err := s.st.db.Query(ctx, `SELECT x.id::text, x.phone_number, left(m.body, 300), m.status, m.created_at,
			ARRAY(SELECT DISTINCT to_number FROM sms_messages i WHERE i.org_id = $1 AND i.lead_id IS NULL AND i.from_number = x.phone_number),
			m.created_at > coalesce(k.read_at, '-infinity'), k.archived_at IS NOT NULL AND m.created_at <= k.archived_at
		FROM sms_strangers x
		JOIN LATERAL (SELECT * FROM sms_messages m WHERE m.org_id = $1 AND m.lead_id IS NULL AND m.from_number = x.phone_number ORDER BY m.created_at DESC, m.id DESC LIMIT 1) m ON true
		LEFT JOIN sms_marks k ON k.org_id = $1 AND k.user_id = $2 AND k.lead_id = x.id
		WHERE x.org_id = $1 AND x.lead_id IS NULL AND ($3::timestamptz IS NULL OR m.updated_at >= $3)
		ORDER BY m.created_at DESC, x.id LIMIT $4`, sc.orgID, sc.userID, since, textListPage)
	if err != nil {
		return nil, false, err
	}
	type line struct {
		textConversation
		texted []string
	}
	found, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (line, error) {
		l := line{textConversation: textConversation{Direction: "incoming"}}
		err := r.Scan(&l.StrangerID, &l.Phone, &l.Body, &l.Status, &l.At, &l.texted, &l.Unread, &l.Archived)
		return l, err
	})
	if err != nil || len(found) == 0 {
		return list, false, err
	}
	phones := []string{}
	for _, l := range found {
		phones = append(phones, l.Phone)
	}
	known, err := s.crm.strangers(ctx, sc.orgID, sc.userID, phones)
	if err != nil {
		return nil, false, err
	}
	linked := map[string]bool{}
	for _, l := range known.Leads {
		if err := s.linkTexts(ctx, sc.orgID, l.Phone, l.LeadID); err != nil {
			return nil, false, err
		}
		linked[l.Phone] = true
	}
	reach, err := s.strangerReach(ctx, sc)
	if err != nil {
		return nil, false, err
	}
	for _, l := range found {
		sees, answers := reach(l.texted)
		if linked[l.Phone] || !sees {
			continue
		}
		if len(list) == textListRows {
			return list, true, nil
		}
		l.Phone, l.Unread = shownPhone(l.Phone, known.Masked), l.Unread && answers // everyone else only reads along
		list = append(list, l.textConversation)
	}
	return list, len(found) == textListPage, nil
}

// linkedSince are the unknown numbers that became leads since a moment, or in the last day: the pages open the lead's conversation
// in their place.
func (s *server) linkedSince(ctx context.Context, org string, since *time.Time) (map[string]string, error) {
	rows, err := s.st.db.Query(ctx, `SELECT id::text, lead_id::text FROM sms_strangers WHERE org_id = $1 AND linked_at >= coalesce($2, now() - interval '1 day') LIMIT 1000`, org, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, lead string
		if err := rows.Scan(&id, &lead); err != nil {
			return nil, err
		}
		out[id] = lead
	}
	return out, rows.Err()
}

// linkTexts makes what a number wrote while it was no lead part of a lead's conversation, with what each person had read of it.
func (s *server) linkTexts(ctx context.Context, org, phone, lead string) error {
	if phone == "" {
		return nil
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE sms_messages SET lead_id = $3, updated_at = now() WHERE org_id = $1 AND lead_id IS NULL AND (from_number = $2 OR to_number = $2)`, org, phone, lead); err != nil {
		return err
	}
	var id string
	err = tx.QueryRow(ctx, `UPDATE sms_strangers SET lead_id = $3, linked_at = now() WHERE org_id = $1 AND phone_number = $2 AND lead_id IS NULL RETURNING id::text`, org, phone, lead).Scan(&id)
	if err == nil {
		if _, err = tx.Exec(ctx, `INSERT INTO sms_marks (org_id, user_id, lead_id, read_at, archived_at)
			SELECT org_id, user_id, $3, read_at, archived_at FROM sms_marks WHERE org_id = $1 AND lead_id = $2 ON CONFLICT DO NOTHING`, org, id, lead); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM sms_marks WHERE org_id = $1 AND lead_id = $2`, org, id)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return tx.Commit(ctx)
}

// strangerView is GET /api/v1/sms/threads/{id} for an unknown number: their texts, and what has to happen before anyone answers.
func (s *server) strangerView(ctx context.Context, sc scope, st stranger) (map[string]any, error) {
	known, err := s.crm.strangers(ctx, sc.orgID, sc.userID, []string{st.phone})
	if err != nil {
		return nil, err
	}
	rows, err := s.st.db.Query(ctx, `SELECT * FROM sms_messages WHERE org_id = $1 AND lead_id IS NULL AND from_number = $2 ORDER BY created_at, id`, sc.orgID, st.phone)
	if err != nil {
		return nil, err
	}
	msgs, err := pgx.CollectRows(rows, pgx.RowToStructByName[smsRow])
	if err != nil {
		return nil, err
	}
	may := texting{Code: "not_a_lead", Message: "This number is not a lead yet. Add it as a lead to text back."}
	if !known.MayAdd {
		may.Message = "This number is not a lead yet. Someone who may add leads has to add it before anyone texts back."
	}
	for i := range msgs {
		msgs[i].FromNumber = shownPhone(msgs[i].FromNumber, known.Masked)
		if msgs[i].OptOutQuestion == "waiting" {
			may = texting{Code: "opt_out_waiting", Message: "Their last text may be an opt-out: choose \"opt-out\" or \"not an opt-out\" first."}
		}
	}
	if stopped, err := s.saidStop(ctx, sc.orgID, st.phone); err != nil {
		return nil, err
	} else if stopped {
		may = texting{Code: "opted_out", Message: "This number opted out of texts. It cannot be texted until it sends START."}
	}
	return map[string]any{
		"messages": msgs, "notes": []any{}, "texting": may, "control": threadRow{}, "sender_id": "", "your_rank": "",
		"may_send": false, "may_take_over": false, "may_hand_back": false, "may_ask_back": false,
		// Whoever sees a lead's number masked may not change it (D163), and linking changes it.
		"may_add": known.MayAdd, "may_link": known.MayAdd && !known.Masked,
	}, nil
}

// strangerAction is POST /api/v1/sms/threads/{id}/{read|archive|unarchive|add-lead|link-lead} for an unknown number. The last two
// make it a lead, a new one by name or one there is, and answer the lead.
func (s *server) strangerAction(ctx context.Context, sc scope, st stranger, action, name, lead string) (map[string]any, error) {
	switch action {
	case "read", "archive", "unarchive":
		if err := s.markThread(ctx, sc, st.id, action); err != nil {
			return nil, err
		}
		return s.strangerView(ctx, sc, st)
	case "add-lead":
		if name = strings.TrimSpace(name); name == "" || len([]rune(name)) > 200 {
			return nil, bad("Write the lead's name, in up to 200 letters.")
		}
		lead = ""
	case "link-lead":
		if !validID(lead) {
			return nil, bad("Choose a lead (lead_id).")
		}
	default:
		return nil, &apiError{http.StatusConflict, "not_a_lead", "This number is not a lead yet. Add it as a lead first."}
	}
	known, err := s.crm.strangers(ctx, sc.orgID, sc.userID, []string{st.phone})
	if err != nil {
		return nil, err
	}
	if len(known.Leads) > 0 { // someone was quicker
		lead = known.Leads[0].LeadID
	} else {
		// Asked twice (a slow answer, a second press), adding makes one lead: the operation is the number's own.
		id := st.id
		if lead != "" {
			id = newUUID()
		}
		made, err := s.crm.strangerLead(ctx, sc.orgID, sc.userID, id, st.phone, lead, name)
		var refused errCRMRefused
		if errors.As(err, &refused) {
			return nil, conflictErr(refused.message)
		}
		if err != nil {
			return nil, err
		}
		if made.Status != "applied" && made.Status != "duplicate" {
			return nil, conflictErr(firstNonEmpty(made.Message, "The CRM did not take that. Try again in a moment."))
		}
		if lead == "" {
			lead, _ = made.Result["id"].(string)
		}
	}
	if !validID(lead) {
		return nil, errors.New("the CRM did not name the lead it made")
	}
	if err := s.linkTexts(ctx, sc.orgID, st.phone, lead); err != nil {
		return nil, err
	}
	if stopped, err := s.saidStop(ctx, sc.orgID, st.phone); err == nil && !stopped {
		s.leadWaits(ctx, sc, lead)
	}
	return map[string]any{"lead_id": lead}, nil
}

func (s *server) saidStop(ctx context.Context, org, phone string) (stopped bool, err error) {
	err = s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sms_opt_outs WHERE org_id = $1 AND phone_number = $2)`, org, phone).Scan(&stopped)
	return stopped, err
}
