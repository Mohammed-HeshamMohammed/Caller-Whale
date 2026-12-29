package telnyx

// Texts with leads. Texting is conversations only (decided 2026-11-14): a lead may be texted when they texted first, gave
// consent on a form, or agreed on a call. A number that sent STOP is never texted by that workspace again until it sends
// START. The carrier's delivery reports move a text forward (queued, sent, delivered or failed) and never back.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type smsRow struct {
	ID         string     `db:"id" json:"id"`
	OrgID      string     `db:"org_id" json:"org_id"`
	UserID     *string    `db:"user_id" json:"user_id"`
	LeadID     *string    `db:"lead_id" json:"lead_id"`
	Direction  string     `db:"direction" json:"direction"`
	FromNumber string     `db:"from_number" json:"from"`
	ToNumber   string     `db:"to_number" json:"to"`
	Body       string     `db:"body" json:"body"`
	CarrierID  *string    `db:"carrier_id" json:"carrier_id"`
	Route      string     `db:"route" json:"route"`
	Status     string     `db:"status" json:"status"`
	Error      string     `db:"error" json:"error"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at" json:"updated_at"`
	SendAt     *time.Time `db:"send_at" json:"send_at"`   // a scheduled text's time
	BatchID    *string    `db:"batch_id" json:"batch_id"` // one message to many leads
	// A reply read as an opt-out, or waiting for the agent's choice (D207, D208).
	OptOutQuestion string     `db:"opt_out_question" json:"opt_out_question"`
	OptOutBy       *string    `db:"opt_out_by" json:"opt_out_by"`
	OptOutAt       *time.Time `db:"opt_out_at" json:"opt_out_at"`
	Complaint      bool       `db:"complaint" json:"complaint"` // a reply that complains
}

var (
	startWords = []string{"start", "unstop", "yes", "subscribe"}
)

type textAsk struct {
	ID       string `json:"id"` // the app's own id for this text: asked for again with the same one, it is not sent again
	LeadID   string `json:"lead_id"`
	Text     string `json:"text"`
	From     string `json:"from"`
	Scenario string `json:"scenario"` // simulate mode only: sms_delivered or sms_failed
	// Later instead of now (D211): sent then, inside the lead's texting hours, unless the number was blocked meanwhile.
	SendAt *time.Time `json:"send_at"`
}

// newTextID is the id a new text gets: the one it was asked for with, or one of ours.
func (a textAsk) newTextID() string {
	if a.ID != "" {
		return a.ID
	}
	return newUUID()
}

// askedBefore answers a text that was already asked for with this id: the app got no answer the first time and asks again. Nil: it is new.
func (s *server) askedBefore(ctx context.Context, sc scope, ask textAsk) (*smsRow, error) {
	if ask.ID == "" {
		return nil, nil
	}
	if !validID(ask.ID) {
		return nil, bad("The text's id is not valid.")
	}
	m, err := s.loadText(ctx, `id = $1`, ask.ID)
	if err != nil || m == nil {
		return nil, err
	}
	if m.OrgID != sc.orgID || m.Direction != "outgoing" || m.UserID == nil || *m.UserID != sc.userID || m.LeadID == nil || *m.LeadID != ask.LeadID || m.Body != strings.TrimSpace(ask.Text) {
		return nil, textRefused("text_id_used", "This text's id belongs to another text. Send it again.")
	}
	if m.Status == "failed" {
		return nil, textRefused("not_sent", "The carrier did not take the text. Send it again.")
	}
	lead, _, err := s.leadThread(ctx, sc, ask.LeadID)
	if err != nil {
		return nil, err
	}
	*m = lead.shown(*m)
	return m, nil
}

func (s *server) sendText(ctx context.Context, sc scope, ask textAsk) (*smsRow, error) {
	if m, err := s.askedBefore(ctx, sc, ask); m != nil || err != nil {
		return m, err
	}
	// A time given: the text waits for it (D211).
	if ask.SendAt != nil {
		return s.scheduleText(ctx, sc, ask, *ask.SendAt, "", false)
	}
	to, lead, err := s.mayText(ctx, sc, ask, false)
	if err != nil {
		return nil, err
	}
	// Only inside the hours leads may be texted (D151); later ones can be scheduled.
	if err := s.mayContactNow(ctx, sc.orgID, to); err != nil {
		return nil, err
	}
	if err := s.mayUse(ctx, sc.orgID, sc.userID, lead, "texts"); err != nil {
		return nil, err
	}
	from, err := s.numberFor(ctx, sc, lead, ask.From, "texts")
	if err != nil {
		return nil, err
	}
	id := ask.newTextID()
	saved, err := s.st.db.Exec(ctx, `INSERT INTO sms_messages (id, org_id, user_id, lead_id, direction, from_number, to_number, body, route)
		VALUES ($1, $2, $3, $4, 'outgoing', $5, $6, $7, $8) ON CONFLICT (id) DO NOTHING`, id, sc.orgID, sc.userID, ask.LeadID, from, to, strings.TrimSpace(ask.Text), s.route())
	if err != nil {
		return nil, err
	}
	if saved.RowsAffected() == 0 { // the same text asked for twice at once
		return s.askedBefore(ctx, sc, ask)
	}
	ctx = context.WithoutCancel(ctx) // it goes even when the person's internet drops now: the app asks for it again and finds it sent
	m, err := s.deliver(ctx, sc.orgID, ask.LeadID, id, from, to, strings.TrimSpace(ask.Text), ask.Scenario)
	if err == nil {
		s.charge(ctx, sc.orgID, sc.userID, lead, "texts", 1, id) // to the lead's team and the sender
		*m = lead.shown(*m)
	}
	return m, err
}

// sendScheduled sends a text that waited for its time, checking again as its sender is now (a bulk text skips the one-sender rule).
func (s *server) sendScheduled(ctx context.Context, sc scope, id string, ask textAsk, bulk bool) (*smsRow, error) {
	to, lead, err := s.mayText(ctx, sc, ask, bulk)
	if err != nil {
		return nil, err
	}
	if err := s.mayUse(ctx, sc.orgID, sc.userID, lead, "texts"); err != nil {
		return nil, err
	}
	// The number chosen when it was written may have stopped texting since, or be off the agency's campaign: then another sends it.
	from, err := s.numberFor(ctx, sc, lead, ask.From, "texts")
	if err != nil {
		return nil, err
	}
	if from != ask.From {
		if _, err := s.st.db.Exec(ctx, `UPDATE sms_messages SET from_number = $2 WHERE id = $1`, id, from); err != nil {
			return nil, err
		}
	}
	m, err := s.deliver(ctx, sc.orgID, ask.LeadID, id, from, to, ask.Text, "")
	if err == nil {
		s.charge(ctx, sc.orgID, sc.userID, lead, "texts", 1, id)
	}
	return m, err
}

// mayText checks that the person may text the lead now: their role, the conversation's one sender (unless anySender: a bulk text,
// D212), do-not-call, a number that takes texts, STOP, and that texting is a conversation (the lead texted first or agreed).
func (s *server) mayText(ctx context.Context, sc scope, ask textAsk, anySender bool) (string, leadInfo, error) {
	if err := s.mayTextAtAll(ctx, sc, anySender); err != nil {
		return "", leadInfo{}, err
	}
	text := strings.TrimSpace(ask.Text)
	if text == "" || len([]rune(text)) > 1600 {
		return "", leadInfo{}, bad("Write a text of up to 1,600 characters.")
	}
	if why := textProblem(text); why != "" {
		return "", leadInfo{}, textRefused("text_content", why)
	}
	if !validID(ask.LeadID) {
		return "", leadInfo{}, bad("Choose a lead (lead_id).")
	}
	lead, thread, err := s.leadThread(ctx, sc, ask.LeadID)
	if err != nil {
		return "", lead, err
	}
	to, err := s.mayTextLead(ctx, sc, lead, thread, ask.LeadID, anySender)
	return to, lead, err
}

// textRefused is why a text may not go, with a code the page can offer help for (inbox.go).
func textRefused(code, message string) error {
	return &apiError{http.StatusConflict, code, message}
}

// mayTextAtAll checks the person's role, that the carriers approved the agency's texting, and that its opt-out and complaint rates
// allow it.
func (s *server) mayTextAtAll(ctx context.Context, sc scope, bulk bool) error {
	if !sc.can("message") {
		return forbidden("Your role does not allow texting.")
	}
	return s.textingAllowed(ctx, sc.orgID, bulk)
}

// mayTextLead checks what the lead and their conversation allow, and answers the number to text.
func (s *server) mayTextLead(ctx context.Context, sc scope, lead leadInfo, thread threadRow, id string, anySender bool) (string, error) {
	// One person sends in a lead's conversation (D17).
	if !anySender {
		if err := thread.mustBeSender(sc.userID); err != nil {
			return "", err
		}
	}
	if lead.BlockedTexts {
		why := lead.BlockReason
		if why == "" {
			why = "This number is blocked for texts."
		}
		return "", textRefused("blocked", why)
	}
	if lead.TextsWait != "" {
		return "", textRefused("texts_wait", lead.TextsWait)
	}
	if lead.WaitingApproval {
		return "", textRefused("waiting_approval", "This list is waiting for its client's approval.")
	}
	to := e164(lead.Phone)
	if to == "" {
		return "", textRefused("no_phone", "The lead's phone number cannot receive texts.")
	}
	if !numberAllowed(to, s.cfg.allowedPrefixes) {
		return "", textRefused("country_off", "Texts to this country are switched off.")
	}
	// Consent belongs to the agency, the lead's client and the number (D353, D366): the lead's own reply, a form, the agent marking it
	// on a call, or the agency confirming it for the lead's list. Without contact for 6 months it is confirmed again on a call (D358).
	var why string
	err := s.st.db.QueryRow(ctx, `SELECT CASE
			WHEN EXISTS (SELECT 1 FROM sms_opt_outs WHERE org_id = $1 AND phone_number = $2) THEN 'stop'
			WHEN EXISTS (SELECT 1 FROM sms_messages WHERE org_id = $1 AND lead_id = $3 AND direction = 'incoming' AND opt_out_question = 'waiting') THEN 'choose'
			WHEN NOT ($5 OR EXISTS (SELECT 1 FROM sms_messages WHERE org_id = $1 AND from_number = $2 AND lead_id = $3 AND direction = 'incoming')
				OR EXISTS (SELECT 1 FROM sms_consents WHERE org_id = $1 AND client_key = $4 AND phone_number = $2)) THEN 'no_conversation'
			WHEN greatest(
				(SELECT max(created_at) FROM sms_messages WHERE org_id = $1 AND (from_number = $2 OR to_number = $2) AND status <> 'failed'),
				(SELECT max(at) FROM sms_consents WHERE org_id = $1 AND client_key = $4 AND phone_number = $2),
				(SELECT max(answered_at) FROM calls WHERE org_id = $1 AND (from_number = $2 OR to_number = $2))) < now() - interval '180 days' THEN 'stale'
			ELSE '' END`, sc.orgID, to, id, lead.ClientID, lead.ListConsent).Scan(&why)
	if err != nil {
		return "", err
	}
	switch why {
	case "stop":
		return "", textRefused("opted_out", "This number opted out of texts. It cannot be texted until it sends START.")
	case "choose":
		return "", textRefused("opt_out_waiting", "The lead's last reply may be an opt-out: choose \"opt-out\" or \"not an opt-out\" first.")
	case "no_conversation":
		return "", textRefused("no_consent", "Texting needs consent: the lead texted first, agreed on a form or a call, or the agency confirmed it for this list.")
	case "stale":
		return "", textRefused("consent_stale", "No contact with this number for 6 months: confirm on a call that they still agree to texts first.")
	}
	return to, nil
}

// deliver hands a saved text to the carrier and ends the lead's wait.
func (s *server) deliver(ctx context.Context, org, lead, id, from, to, text, scenario string) (*smsRow, error) {
	if !s.cfg.simulate {
		scenario = ""
	}
	carrierID, err := s.carrier.sendText(withScenario(ctx, scenario), from, to, text)
	if err != nil {
		log.Printf("WARN text %s: %v", id, err)
		_, _ = s.st.db.Exec(ctx, `UPDATE sms_messages SET status = 'failed', error = $2, updated_at = now() WHERE id = $1`, id, err.Error())
		return nil, carrierErr(err, "The carrier did not take the text. Try again in a moment.")
	}
	if err = s.textSent(ctx, id, carrierID); err != nil {
		return nil, err
	}
	// The lead is answered: their wait ends.
	if err = s.textAnswered(ctx, org, lead); err != nil {
		return nil, err
	}
	return s.loadText(ctx, `id = $1`, id)
}

// textSent records the carrier's id for a text it took, and applies any delivery report that came before the carrier's answer.
// The carrier id is saved first and on its own: the carrier has the text, so a failure to apply waiting reports must not lose it.
// Reports it could not apply are applied by relinkTextReports.
func (s *server) textSent(ctx context.Context, id, carrierID string) error {
	if _, err := s.st.db.Exec(ctx, `UPDATE sms_messages SET carrier_id = $2, status = 'queued', updated_at = now() WHERE id = $1`, id, carrierID); err != nil {
		return err
	}
	if err := s.forText(ctx, carrierID, func(tx pgx.Tx) error { return s.replayTextEvents(ctx, tx, carrierID) }); err != nil {
		log.Printf("WARN text %s: waiting delivery reports not applied yet: %v", id, err)
	}
	return nil
}

// relinkTextReports applies delivery reports that were saved before their text had its carrier id and are still unapplied (the
// send's own attempt failed). The scheduled-texts loop runs it.
func (s *server) relinkTextReports(ctx context.Context) error {
	rows, err := s.st.db.Query(ctx, `SELECT DISTINCT m.carrier_id FROM webhook_events w JOIN sms_messages m ON m.carrier_id = w.payload->'payload'->>'id'
		WHERE w.message_id IS NULL AND w.event_type LIKE 'message.%' AND w.event_type <> 'message.received' LIMIT 100`)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, carrierID := range ids {
		if err := s.forText(ctx, carrierID, func(tx pgx.Tx) error { return s.replayTextEvents(ctx, tx, carrierID) }); err != nil {
			return err
		}
	}
	return nil
}

// forText runs fn in one transaction that holds the carrier id's lock. A delivery report and the carrier's answer to the send
// take it in turn: otherwise a report that found no text yet could be saved just after the send looked for waiting reports,
// and would never be applied.
func (s *server) forText(ctx context.Context, carrierID string, fn func(pgx.Tx) error) error {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(727401, hashtext($1))`, carrierID); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// textLookedUp, in tests, runs once a delivery report has looked for its text.
var textLookedUp func()

func (s *server) loadText(ctx context.Context, where string, args ...any) (*smsRow, error) {
	return s.loadTextIn(ctx, s.st.db, where, args...)
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

var textFields = fieldsOf[smsRow]()

func (s *server) loadTextIn(ctx context.Context, q queryer, where string, args ...any) (*smsRow, error) {
	rows, err := q.Query(ctx, `SELECT `+textFields+` FROM sms_messages WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	m, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[smsRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &m, err
}

var statusRank = map[string]int{"queued": 0, "sent": 1, "delivered": 2, "failed": 2}

// textEvent applies one messaging webhook.
func (s *server) textEvent(ctx context.Context, ev event) error {
	raw, _ := json.Marshal(ev)
	if ev.EventType == "message.received" {
		return s.textReceived(ctx, ev, raw)
	}
	carrierID := ev.str("id")
	// The report is saved and applied together: one that is saved is never left unapplied.
	return s.forText(ctx, carrierID, func(tx pgx.Tx) error {
		msg, err := s.loadTextIn(ctx, tx, `carrier_id = $1`, carrierID)
		if err != nil {
			return err
		}
		if textLookedUp != nil {
			textLookedUp()
		}
		var msgID *string
		if msg != nil {
			msgID = &msg.ID
		}
		tag, err := tx.Exec(ctx, `INSERT INTO webhook_events (id, event_type, occurred_at, message_id, payload) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
			ev.ID, ev.EventType, ev.OccurredAt, msgID, raw)
		if err != nil || tag.RowsAffected() == 0 || msg == nil {
			return err // a repeat, or a report for a text whose send has not returned yet (textSent applies it)
		}
		return s.applyTextStatus(ctx, tx, msg.ID, ev)
	})
}

func (s *server) applyTextStatus(ctx context.Context, tx pgx.Tx, id string, ev event) error {
	status, problem := "", ""
	to, _ := ev.Payload["to"].([]any)
	carrierStatus := ""
	if len(to) > 0 {
		if m, ok := to[0].(map[string]any); ok {
			carrierStatus, _ = m["status"].(string)
		}
	}
	switch {
	case ev.EventType == "message.sent":
		status = "sent"
	case ev.EventType == "message.finalized" && (carrierStatus == "delivered" || carrierStatus == "delivery_unconfirmed"):
		status = "delivered"
	case ev.EventType == "message.finalized":
		status = "failed"
		if errs, ok := ev.Payload["errors"].([]any); ok && len(errs) > 0 {
			if m, ok := errs[0].(map[string]any); ok {
				problem = strings.TrimSpace(firstNonEmpty(str(m, "detail"), str(m, "title")) + " " + str(m, "code"))
			}
		}
		if problem == "" {
			problem = carrierStatus
		}
	default:
		return nil
	}
	// Forward only: a late "sent" never undoes "delivered", and the first final answer stays.
	_, err := tx.Exec(ctx, `UPDATE sms_messages SET status = $2, error = $3, updated_at = now()
		WHERE id = $1 AND (CASE status WHEN 'queued' THEN 0 WHEN 'sent' THEN 1 ELSE 2 END) < $4`, id, status, problem, statusRank[status])
	return err
}

func (s *server) replayTextEvents(ctx context.Context, tx pgx.Tx, carrierID string) error {
	rows, err := tx.Query(ctx, `SELECT payload FROM webhook_events WHERE message_id IS NULL AND event_type LIKE 'message.%' AND payload->'payload'->>'id' = $1 ORDER BY received_at`, carrierID)
	if err != nil {
		return err
	}
	evs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (event, error) {
		var ev event
		var raw []byte
		if err := r.Scan(&raw); err != nil {
			return ev, err
		}
		return ev, json.Unmarshal(raw, &ev)
	})
	if err != nil {
		return err
	}
	msg, err := s.loadTextIn(ctx, tx, `carrier_id = $1`, carrierID)
	if err != nil || msg == nil {
		return err
	}
	for _, ev := range evs {
		if _, err = tx.Exec(ctx, `UPDATE webhook_events SET message_id = $2 WHERE id = $1`, ev.ID, msg.ID); err != nil {
			return err
		}
		if err = s.applyTextStatus(ctx, tx, msg.ID, ev); err != nil {
			return err
		}
	}
	return nil
}

// textReceived stores a lead's text to a workspace number, links it to the lead, and handles STOP and START.
func (s *server) textReceived(ctx context.Context, ev event, raw []byte) error {
	to, from := e164(ev.phone("to")), e164(ev.phone("from"))
	var org, user string
	err := s.st.db.QueryRow(ctx, `SELECT org_id::text, user_id::text FROM numbers n WHERE phone_number = $1
		AND (texts OR EXISTS (SELECT 1 FROM number_moves m WHERE m.phone_number = n.phone_number AND m.to_org IS NOT NULL))`, to).Scan(&org, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		log.Printf("WARN text to %s, which no workspace has", maskNumber(to))
		_, err = s.st.db.Exec(ctx, `INSERT INTO webhook_events (id, event_type, occurred_at, payload) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`, ev.ID, ev.EventType, ev.OccurredAt, raw)
		return err
	}
	if err != nil {
		return err
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	id := newUUID()
	tag, err := tx.Exec(ctx, `INSERT INTO webhook_events (id, event_type, occurred_at, message_id, payload) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
		ev.ID, ev.EventType, ev.OccurredAt, id, raw)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	text := ev.str("text")
	if tag, err = tx.Exec(ctx, `INSERT INTO sms_messages (id, org_id, user_id, direction, from_number, to_number, body, carrier_id, route, status)
		VALUES ($1, $2, $3, 'incoming', $4, $5, $6, $7, $8, 'received') ON CONFLICT (carrier_id) DO NOTHING`,
		id, org, user, from, to, text, ev.str("id"), s.route()); err != nil || tag.RowsAffected() == 0 {
		return err
	}
	// A complaining reply counts toward the agency's complaint rate (D269).
	if isComplaint(text) {
		if _, err = tx.Exec(ctx, `UPDATE sms_messages SET complaint = true WHERE id = $1`, id); err != nil {
			return err
		}
	}
	// An opt-out reply blocks at once; a reply that only mentions one waits for the agent's choice (D207, D208).
	word := plainWords(text)
	reading := readOptOut(text)
	var blockID int64
	started := slices.Contains(startWords, word)
	switch {
	case reading.clear:
		if reading.texts {
			_, err = tx.Exec(ctx, `INSERT INTO sms_opt_outs (org_id, phone_number, keyword) VALUES ($1, $2, $3) ON CONFLICT (org_id, phone_number) DO UPDATE SET keyword = EXCLUDED.keyword, at = now()`, org, from, word)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE sms_messages SET opt_out_question = 'opt_out', opt_out_at = now() WHERE id = $1`, id)
		}
		if err == nil {
			blockID, err = queueBlock(ctx, tx, org, user, from, map[string]any{"calls": reading.calls, "texts": reading.texts, "note": "Replied: " + truncate(text, 200)})
		}
		if err == nil {
			err = s.stopForThoseBefore(ctx, tx, org, to, from, word, reading)
		}
	case reading.unclear:
		_, err = tx.Exec(ctx, `UPDATE sms_messages SET opt_out_question = 'waiting' WHERE id = $1`, id)
	case started:
		_, err = tx.Exec(ctx, `DELETE FROM sms_opt_outs WHERE org_id = $1 AND phone_number = $2`, org, from)
		if err == nil {
			_, err = queueBlock(ctx, tx, org, user, from, map[string]any{"lift": true})
		}
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	// Which lead wrote: the thread is theirs. Done after the text is safe, so a CRM outage loses nothing.
	lead, err := s.crm.findLead(ctx, org, user, from)
	asker := user
	if err != nil || !lead.Found {
		// None the number's owner sees: it may still be a colleague's lead, whose conversation it then is. Otherwise the text is an
		// unknown number's (strangers.go).
		if known, kerr := s.crm.strangers(ctx, org, user, []string{from}); kerr == nil && len(known.Leads) > 0 {
			lead, err = leadInfo{Found: true, LeadID: known.Leads[0].LeadID}, nil
			asker = firstNonEmpty(known.Leads[0].AssigneeID, user)
		}
	}
	// The agency's block list in the CRM: an opt-out blocks the number there (calls too when asked), START lifts what a reply made.
	// It was queued with the reply; sent now, and again by the scheduled-texts loop until the CRM takes it.
	if reading.clear || started {
		if err == nil && lead.Found && blockID != 0 {
			_, _ = s.st.db.Exec(ctx, `UPDATE crm_blocks SET lead_id = $2 WHERE id = $1 AND lead_id = ''`, blockID, lead.LeadID)
		}
		if berr := s.sendBlocks(ctx, org, from); berr != nil {
			log.Printf("WARN the CRM did not take the reply from %s yet: %v", maskNumber(from), berr)
		}
	}
	if err == nil && lead.Found {
		if err := s.linkTexts(ctx, org, from, lead.LeadID); err != nil {
			log.Printf("WARN the texts of lead %s: %v", lead.LeadID, err)
		}
		// The text now waits for an answer: too long, and the team's leads are told (D21).
		if !reading.clear {
			s.leadWaits(ctx, scope{userID: asker, orgID: org}, lead.LeadID)
		}
	}
	return nil
}

// leadWaits starts a lead's wait for an answer. Who works the lead and leads its team is asked first, as someone who sees the lead, so
// the right people are told if it waits too long.
func (s *server) leadWaits(ctx context.Context, sc scope, lead string) {
	if _, _, err := s.leadThread(ctx, sc, lead); err != nil {
		log.Printf("WARN the thread of lead %s: %v", lead, err)
	}
	if err := s.textWaiting(ctx, sc.orgID, lead); err != nil {
		log.Printf("WARN the wait of a text from lead %s: %v", lead, err)
	}
}

func (s *server) textThread(ctx context.Context, sc scope, lead string) ([]smsRow, error) {
	if !validID(lead) {
		return nil, bad("Choose a lead (lead_id).")
	}
	// The lead must be one the person may see (the CRM decides).
	info, err := s.crm.lead(ctx, sc.orgID, sc.userID, lead)
	if err != nil {
		var refused errCRMRefused
		if errors.As(err, &refused) {
			return nil, notFound(refused.message)
		}
		return nil, err
	}
	rows, err := s.st.db.Query(ctx, `SELECT `+textFields+` FROM sms_messages WHERE org_id = $1 AND lead_id = $2 ORDER BY created_at, id`, sc.orgID, lead)
	if err != nil {
		return nil, err
	}
	msgs, err := pgx.CollectRows(rows, pgx.RowToStructByName[smsRow])
	for i := range msgs {
		msgs[i] = info.shown(msgs[i])
	}
	return msgs, err
}

func (s *server) textConsent(ctx context.Context, sc scope, lead, source, call string) error {
	if source != "form" && source != "call" {
		return bad("source is form or call.")
	}
	info, err := s.crm.lead(ctx, sc.orgID, sc.userID, lead)
	var refused errCRMRefused
	if errors.As(err, &refused) {
		return notFound(refused.message)
	}
	if err != nil {
		return err
	}
	phone := e164(info.Phone)
	if phone == "" {
		return conflictErr("The lead has no number that can receive texts.")
	}
	if info.BlockedTexts {
		return conflictErr("This number opted out of texts; consent cannot be marked over it.")
	}
	// The consent is for the lead's client only (D366), with the call it was given on when there is one (D354).
	var callID any
	if validID(call) {
		callID = call
	}
	_, err = s.st.db.Exec(ctx, `INSERT INTO sms_consents (org_id, client_key, phone_number, source, user_id, call_id) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (org_id, client_key, phone_number) DO UPDATE SET source = EXCLUDED.source, user_id = EXCLUDED.user_id, call_id = EXCLUDED.call_id, at = now()`,
		sc.orgID, info.ClientID, phone, source, sc.userID, callID)
	return err
}

func str(m map[string]any, name string) string {
	s, _ := m[name].(string)
	return s
}

type scenarioKey struct{}

func withScenario(ctx context.Context, scenario string) context.Context {
	if scenario == "" {
		return ctx
	}
	return context.WithValue(ctx, scenarioKey{}, scenario)
}

func scenarioFrom(ctx context.Context) string {
	s, _ := ctx.Value(scenarioKey{}).(string)
	return s
}
