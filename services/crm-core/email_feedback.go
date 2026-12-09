package crm

// Bounces and complaints from Amazon SES, and each agency's email standing (CRM-10, steps 29 and 39, D269, migrations/0058).
//
// SES reports a bounce or a complaint through SNS on the same topic as replies (a configuration set, EMAIL_SES_CONFIGURATION_SET,
// whose event destination is that topic). A permanent bounce or a complaint marks the email and stops email to that address for the
// agency. The agency's rates over 30 days (from the last time staff cleared it) move it through warned, limited and suspended; the
// owner is told at each step and can appeal; staff see every agency's rates and clear a step.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// emailRateMinimum is how many emails in the window before the rates count: a handful of emails says nothing.
	emailRateMinimum = 50
	// emailLimitedPerDay is the most emails an agency at the "limited" step sends in a day.
	emailLimitedPerDay = 50
	emailRateWindow    = 30 * 24 * time.Hour
)

// emailThresholds are the bounce, complaint and opt-out rates that raise each step. Bounces and complaints follow Amazon SES's own
// review levels (bounces 5% and 10%, complaints 0.1% and 0.5%), so an agency is stopped here before SES stops Caller Whale. SES sets
// no level for opt-outs (the unsubscribe link); 2%, 3% and 5% are Caller Whale's own (D269, owner 2026-12-08).
var emailThresholds = []struct {
	step                         string
	bounces, complaints, optOuts float64
}{
	{"suspended", 0.10, 0.005, 0.05},
	{"limited", 0.08, 0.003, 0.03},
	{"warned", 0.05, 0.001, 0.02},
}

var emailStepWords = map[string]string{
	"warned":    "Email warning: too many of the agency's emails bounce, draw complaints or are unsubscribed from",
	"limited":   fmt.Sprintf("Email is limited to %d emails a day: too many of the agency's emails bounce, draw complaints or are unsubscribed from", emailLimitedPerDay),
	"suspended": "Email to leads is suspended until Caller Whale reviews it",
	"ok":        "Email to leads is back in good standing",
}

// errTryAgain marks a failure SNS should deliver again: applying a bounce or complaint twice changes nothing.
var errTryAgain = errors.New("try again")

func stepRank(step string) int {
	return slices.Index([]string{"ok", "warned", "limited", "suspended"}, step)
}

// emailStep is the step an agency's rates call for, and why.
func emailStep(sent, bounces, complaints, optOuts int) (string, string) {
	if sent < emailRateMinimum {
		return "ok", ""
	}
	b, c, o := float64(bounces)/float64(sent), float64(complaints)/float64(sent), float64(optOuts)/float64(sent)
	reason := fmt.Sprintf("Of the last %d emails, %d bounced (%.1f%%), %d drew complaints (%.2f%%) and %d unsubscribed (%.1f%%).",
		sent, bounces, b*100, complaints, c*100, optOuts, o*100)
	for _, t := range emailThresholds {
		if b >= t.bounces || c >= t.complaints || o >= t.optOuts {
			return t.step, reason
		}
	}
	return "ok", reason
}

func (s *server) emailStandingRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/email/standing", s.member(s.myEmailStanding))
	mux.Handle("POST /api/v1/email/standing/appeal", s.member(s.appealEmailStanding))
	mux.Handle("GET /api/v1/platform/email", s.user(s.staffEmail))
	mux.Handle("POST /api/v1/platform/email/{org}/clear", s.user(s.staffClearEmail))
}

// emailNotification is one SNS notification on the email topic: a reply SES received, or SES reporting a bounce or a complaint.
func (s *server) emailNotification(ctx context.Context, message string) error {
	var kind struct {
		NotificationType string `json:"notificationType"` // identity notifications
		EventType        string `json:"eventType"`        // configuration set events
	}
	if err := json.Unmarshal([]byte(message), &kind); err != nil {
		return err
	}
	switch t := kind.NotificationType + kind.EventType; t {
	case "Bounce", "Complaint":
		if err := s.emailFeedback(ctx, message); err != nil {
			return fmt.Errorf("%w: %v", errTryAgain, err)
		}
		return nil
	default:
		return s.receiveEmail(ctx, message)
	}
}

// emailFeedback applies one bounce or complaint report to the email it is about.
func (s *server) emailFeedback(ctx context.Context, message string) error {
	type recipient struct {
		EmailAddress string `json:"emailAddress"`
	}
	var n struct {
		NotificationType string `json:"notificationType"`
		EventType        string `json:"eventType"`
		Mail             struct {
			MessageID string `json:"messageId"`
		} `json:"mail"`
		Bounce struct {
			BounceType        string      `json:"bounceType"`
			BouncedRecipients []recipient `json:"bouncedRecipients"`
		} `json:"bounce"`
		Complaint struct {
			ComplainedRecipients []recipient `json:"complainedRecipients"`
		} `json:"complaint"`
	}
	if err := json.Unmarshal([]byte(message), &n); err != nil {
		return err
	}
	status, reason, recipients := "bounced", "bounced", n.Bounce.BouncedRecipients
	if n.NotificationType+n.EventType == "Complaint" {
		status, reason, recipients = "complained", "complained", n.Complaint.ComplainedRecipients
	} else if n.Bounce.BounceType != "Permanent" {
		return nil // a full mailbox or a passing failure: SES tries again, and the address may work later
	}
	var org, email string
	err := s.st.db.QueryRow(ctx, `SELECT org_id::text, email_id::text FROM email_sent WHERE provider_id = $1`, n.Mail.MessageID).Scan(&org, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // not an email we sent
	}
	if err != nil {
		return err
	}
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var to string
	if err := tx.QueryRow(ctx, `UPDATE lead_emails SET status = $2 WHERE id = $1 AND direction = 'outgoing' RETURNING lower(to_addr)`, email, status).Scan(&to); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	for _, r := range recipients {
		if strings.EqualFold(strings.TrimSpace(r.EmailAddress), to) {
			if _, err := tx.Exec(ctx, `INSERT INTO email_unsubscribes (org_id, address, email_id, reason) VALUES (cw_org(), $1, $2, $3)
				ON CONFLICT (org_id, address) DO NOTHING`, to, email, reason); err != nil {
				return err
			}
		}
	}
	raised, err := s.refreshEmailStanding(ctx, tx, org)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if raised != "" {
		s.tellOwners(ctx, org, raised)
	}
	return nil
}

// refreshEmailStanding counts the agency's emails, bounces and complaints since the window began and raises its step when the
// rates call for it; steps only go down when staff clear them. It answers what to tell the owners ("" when the step stayed).
func (s *server) refreshEmailStanding(ctx context.Context, tx pgx.Tx, org string) (string, error) {
	step := "ok"
	var cleared *time.Time
	err := tx.QueryRow(ctx, `SELECT step, cleared_at FROM email_standing WHERE org_id = $1`, org).Scan(&step, &cleared)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	from := time.Now().Add(-emailRateWindow)
	if cleared != nil && cleared.After(from) {
		from = *cleared
	}
	var sent, bounces, complaints int
	if err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE status = 'bounced'), count(*) FILTER (WHERE status = 'complained')
		FROM lead_emails WHERE direction = 'outgoing' AND status IN ('sent', 'bounced', 'complained') AND created_at >= $1`, from).Scan(&sent, &bounces, &complaints); err != nil {
		return "", err
	}
	// Opt-outs (the unsubscribe link) over the same window, shown beside the complaint rate (D269).
	var optOuts int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM email_unsubscribes WHERE reason = 'unsubscribed' AND at >= $1`, from).Scan(&optOuts); err != nil {
		return "", err
	}
	next, reason := emailStep(sent, bounces, complaints, optOuts)
	if stepRank(next) <= stepRank(step) {
		_, err := tx.Exec(ctx, `INSERT INTO email_standing (org_id, sent, bounces, complaints, opt_outs) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (org_id) DO UPDATE SET sent = EXCLUDED.sent, bounces = EXCLUDED.bounces, complaints = EXCLUDED.complaints, opt_outs = EXCLUDED.opt_outs,
				updated_at = now()`, org, sent, bounces, complaints, optOuts)
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO email_standing (org_id, step, step_since, reason, sent, bounces, complaints, opt_outs) VALUES ($1, $2, now(), $3, $4, $5, $6, $7)
		ON CONFLICT (org_id) DO UPDATE SET step = EXCLUDED.step, step_since = now(), reason = EXCLUDED.reason, sent = EXCLUDED.sent,
			bounces = EXCLUDED.bounces, complaints = EXCLUDED.complaints, opt_outs = EXCLUDED.opt_outs, appeal = '', appeal_at = NULL, updated_at = now()`,
		org, next, reason, sent, bounces, complaints, optOuts); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO email_standing_steps (org_id, step, kind, note) VALUES ($1, $2, 'raised', $3)`, org, next, reason); err != nil {
		return "", err
	}
	return emailStepWords[next] + ". " + reason, nil
}

// emailAllowed refuses an email the agency's standing does not allow: none while suspended, a daily cap while limited.
func emailAllowed(ctx context.Context, tx pgx.Tx) error {
	var step string
	err := tx.QueryRow(ctx, `SELECT step FROM email_standing WHERE org_id = cw_org()`).Scan(&step)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	switch step {
	case "suspended":
		return &apiError{http.StatusForbidden, "email_suspended", "Email to leads is suspended until Caller Whale reviews the agency's bounces and complaints. The owner can appeal."}
	case "limited":
		var today int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM lead_emails WHERE direction = 'outgoing' AND status <> 'failed' AND created_at >= date_trunc('day', now())`).Scan(&today); err != nil {
			return err
		}
		if today >= emailLimitedPerDay {
			return &apiError{http.StatusTooManyRequests, "email_limited", fmt.Sprintf("The agency's email is limited to %d emails a day for now, and today's are sent.", emailLimitedPerDay)}
		}
	}
	return nil
}

func standingJSON(step string, since *time.Time, reason string, sent, bounces, complaints, optOuts int, appeal string, appealAt *time.Time) map[string]any {
	rate := func(n int) any {
		if sent == 0 {
			return nil
		}
		return float64(n) / float64(sent)
	}
	return map[string]any{"step": step, "since": since, "reason": reason, "sent": sent, "bounces": bounces, "complaints": complaints,
		"bounce_rate": rate(bounces), "complaint_rate": rate(complaints), "opt_outs": optOuts, "opt_out_rate": rate(optOuts), "appeal": appeal, "appeal_at": appealAt}
}

// myEmailStanding is GET /api/v1/email/standing for the owner and admins: the agency's step and rates.
func (s *server) myEmailStanding(q *req) error {
	if !manages(q.sc) {
		return forbidden("The owner and admins see the agency's email standing.")
	}
	step, reason, appeal := "ok", "", ""
	var since, appealAt *time.Time
	var sent, bounces, complaints, optOuts int
	err := s.st.db.QueryRow(q.r.Context(), `SELECT step, step_since, reason, sent, bounces, complaints, opt_outs, appeal, appeal_at FROM email_standing WHERE org_id = $1`,
		q.sc.orgID).Scan(&step, &since, &reason, &sent, &bounces, &complaints, &optOuts, &appeal, &appealAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	writeJSON(q.w, http.StatusOK, standingJSON(step, since, reason, sent, bounces, complaints, optOuts, appeal, appealAt))
	return nil
}

// appealEmailStanding is POST /api/v1/email/standing/appeal {text}: the owner asks staff to review a step (D269).
func (s *server) appealEmailStanding(q *req) error {
	if !slices.Contains(q.grant.Roles, "owner") && !slices.Contains(q.grant.Roles, "solo") {
		return forbidden("The agency's owner appeals.")
	}
	var body struct {
		Text string `json:"text"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	text := strings.TrimSpace(body.Text)
	if len(text) < 10 || len(text) > 2000 {
		return bad("Say why the step should end (10 to 2,000 characters).")
	}
	ctx := q.r.Context()
	var step string
	err := s.st.db.QueryRow(ctx, `UPDATE email_standing SET appeal = $2, appeal_at = now(), updated_at = now() WHERE org_id = $1 AND step <> 'ok' RETURNING step`,
		q.sc.orgID, text).Scan(&step)
	if errors.Is(err, pgx.ErrNoRows) {
		return conflictErr("The agency's email is in good standing: there is nothing to appeal.")
	}
	if err != nil {
		return err
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO email_standing_steps (org_id, step, kind, note, by_user) VALUES ($1, $2, 'appealed', $3, $4)`,
		q.sc.orgID, step, text, q.sc.userID); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// staffEmail is GET /api/v1/platform/email: every agency's email rates and step, worst first. Agency-level numbers only (D269, D271).
func (s *server) staffEmail(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('org_id', e.org_id, 'agency', coalesce(o.name, ''), 'step', e.step, 'since', e.step_since,
			'reason', e.reason, 'sent', e.sent, 'bounces', e.bounces, 'complaints', e.complaints,
			'bounce_rate', CASE WHEN e.sent > 0 THEN round(e.bounces::numeric / e.sent, 4) END,
			'complaint_rate', CASE WHEN e.sent > 0 THEN round(e.complaints::numeric / e.sent, 4) END, 'opt_outs', e.opt_outs,
			'opt_out_rate', CASE WHEN e.sent > 0 THEN round(e.opt_outs::numeric / e.sent, 4) END,
			'appeal', e.appeal, 'appeal_at', e.appeal_at, 'cleared_at', e.cleared_at, 'clear_note', e.clear_note, 'updated_at', e.updated_at)
		FROM email_standing e LEFT JOIN orgs o ON o.id = e.org_id
		ORDER BY array_position(ARRAY['suspended', 'limited', 'warned', 'ok'], e.step), e.complaints DESC, e.bounces DESC LIMIT 1000`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"agencies": list})
	return nil
}

// staffClearEmail is POST /api/v1/platform/email/{org}/clear {note}: staff reviewed the agency's email and end its step; counting
// starts again from now, and the owner is told.
func (s *server) staffClearEmail(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	var body struct {
		Note string `json:"note"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	note := strings.TrimSpace(body.Note)
	if len(note) < 5 || len(note) > 1000 {
		return bad("Say what was reviewed (5 to 1,000 characters).")
	}
	ctx, org := q.r.Context(), q.r.PathValue("org")
	if !validID(org) {
		return notFound("That agency's email is in good standing.")
	}
	var step string
	err := s.st.db.QueryRow(ctx, `UPDATE email_standing e SET step = 'ok', step_since = now(), reason = '', cleared_at = now(), cleared_by = $2, clear_note = $3,
			appeal = '', appeal_at = NULL, sent = 0, bounces = 0, complaints = 0, opt_outs = 0, updated_at = now()
		FROM email_standing old WHERE e.org_id = $1 AND old.org_id = e.org_id AND old.step <> 'ok' RETURNING old.step`, org, q.c.Sub, note).Scan(&step)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That agency's email is in good standing.")
	}
	if err != nil {
		return err
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO email_standing_steps (org_id, step, kind, note, by_user) VALUES ($1, 'ok', 'cleared', $2, $3)`, org, note, q.c.Sub); err != nil {
		log.Printf("WARN email standing step for %s: %v", org, err)
	}
	s.tellOwners(ctx, org, emailStepWords["ok"]+". "+note)
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true, "was": step})
	return nil
}
