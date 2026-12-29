package telnyx

// Reading a lead's reply for an opt-out (D207-D209, D351).
//
//   - A reply that is only an opt-out blocks at once, for this agency: "stop texting me" texts, "stop calling me" calls, and "stop",
//     "leave me alone" or "never call me again" both (when unclear, both). The CRM keeps the block on the agency's list; the thread shows
//     the reply as the opt-out. The agent cannot undo it; the owner or an admin lifts it in the CRM, with a reason (D207), and the lead
//     texting START lifts a block their own reply made.
//   - A reply that uses an opt-out word inside a normal sentence ("let's stop at that price") waits for the person who sends in the
//     thread to choose "opt-out" or "not an opt-out"; nothing else is sent to the lead until then, and the choice is kept (D208).
//   - The carrier answers STOP with its own confirmation on registered (10DLC) numbers; Caller Whale does not send a second one.
//   - "No calls from anyone" never comes from a text alone: the agent confirms it in the CRM (D351).

import (
	"context"
	"log"
	"regexp"

	"github.com/jackc/pgx/v5"
	"slices"
	"strings"
)

var (
	optOutTexts = []string{"stop texting me", "stop texting", "stop sending texts", "stop sending me texts", "stop messaging me", "no more texts",
		"dont text me", "do not text me", "dont text me again", "do not text me again", "stop text"}
	optOutCalls = []string{"stop calling me", "stop calling", "dont call me", "do not call me", "dont call me again", "do not call me again",
		"no more calls", "stop calling this number"}
	optOutBoth = []string{"stop", "stopall", "stop all", "unsubscribe", "cancel", "end", "quit", "revoke", "optout", "opt out",
		"leave me alone", "never call me again", "never contact me again", "never contact me", "do not contact me", "dont contact me",
		"stop contacting me", "remove me", "remove me from your list", "take me off your list", "take me off your list", "remove my number",
		"wrong number stop", "not interested stop", "stop it"}
	// Words that may be an opt-out inside a longer message.
	optOutHints = []string{"stop", "unsubscribe", "opt out", "optout", "remove me", "leave me alone", "dont call", "dont text", "do not call",
		"do not text", "dont contact", "do not contact", "take me off", "never call", "never text"}
	notLetters = regexp.MustCompile(`[^a-z ]+`)
	spaces     = regexp.MustCompile(` +`)
)

// plainWords is a reply in lower-case words only: punctuation, digits and apostrophes go ("don't" is "dont").
func plainWords(text string) string {
	t := strings.ToLower(strings.NewReplacer("'", "", "’", "", "-", " ").Replace(text))
	t = notLetters.ReplaceAllString(t, " ")
	return strings.TrimSpace(spaces.ReplaceAllString(t, " "))
}

type optOutReading struct {
	clear, unclear bool
	calls, texts   bool
}

// readOptOut reads a reply: clear when it is only an opt-out (with what it stops), unclear when it only mentions one.
func readOptOut(text string) optOutReading {
	w := plainWords(text)
	for _, polite := range []string{"please ", "pls "} {
		w = strings.TrimPrefix(w, polite)
	}
	for _, polite := range []string{" please", " pls", " thanks", " thank you", " now"} {
		w = strings.TrimSuffix(w, polite)
	}
	switch {
	case w == "":
		return optOutReading{}
	case slices.Contains(optOutTexts, w):
		return optOutReading{clear: true, texts: true}
	case slices.Contains(optOutCalls, w):
		return optOutReading{clear: true, calls: true}
	case slices.Contains(optOutBoth, w):
		return optOutReading{clear: true, calls: true, texts: true}
	}
	padded := " " + w + " "
	for _, h := range optOutHints {
		if strings.Contains(padded, " "+h+" ") {
			return optOutReading{unclear: true}
		}
	}
	return optOutReading{}
}

// optedOut blocks a number after a clear opt-out or the agent's choice: texts here at once, and the agency's block in the CRM (which
// stops calls too when asked). The CRM's part is queued with it and sent until the CRM takes it (sendBlocks).
func (s *server) optedOut(ctx context.Context, org, user, lead, phone string, calls, texts bool, said string) error {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if texts {
		if _, err := tx.Exec(ctx, `INSERT INTO sms_opt_outs (org_id, phone_number, keyword) VALUES ($1, $2, $3)
			ON CONFLICT (org_id, phone_number) DO UPDATE SET keyword = EXCLUDED.keyword, at = now()`, org, phone, truncate(said, 100)); err != nil {
			return err
		}
	}
	blockID, err := queueBlock(ctx, tx, org, user, phone, map[string]any{"calls": calls, "texts": texts, "note": "Replied: " + truncate(said, 200)})
	if err != nil {
		return err
	}
	if lead != "" {
		if _, err := tx.Exec(ctx, `UPDATE crm_blocks SET lead_id = $2 WHERE id = $1`, blockID, lead); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	// Kept until the CRM takes it: the scheduled-texts loop sends it again if the CRM is down now.
	if err := s.sendBlocks(ctx, org, phone); err != nil {
		log.Printf("WARN the CRM did not take the opt-out for %s yet: %v", maskNumber(phone), err)
	}
	return nil
}

// blockLock is the lock that keeps one number's blocks in order: queueing takes it until the reply's transaction ends, sending
// takes it for the whole number, so a block is always queued after the ones before it and the CRM gets them one by one, in order.
const blockLock = `pg_advisory_xact_lock(727402, hashtext($1::text || '|' || $2))`

// queueBlock saves a block (or a lift) for the CRM in the reply's own transaction and answers its id.
func queueBlock(ctx context.Context, tx pgx.Tx, org, user, phone string, payload map[string]any) (int64, error) {
	var u *string
	if validID(user) {
		u = &user
	}
	if _, err := tx.Exec(ctx, `SELECT `+blockLock, org, phone); err != nil {
		return 0, err
	}
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO crm_blocks (org_id, user_id, phone_number, payload) VALUES ($1, $2, $3, $4) RETURNING id`, org, u, phone, payload).Scan(&id)
	return id, err
}

// sendBlocks hands waiting blocks to the CRM, oldest first, and removes each it takes. A number whose block the CRM did not take
// keeps its later ones waiting too, so a START never overtakes the STOP before it. With org and phone empty it sends every
// number's, those not tried for longest first; it answers the first failure.
func (s *server) sendBlocks(ctx context.Context, org, phone string) error {
	rows, err := s.st.db.Query(ctx, `SELECT org_id::text, phone_number FROM crm_blocks
		WHERE ($1 = '' OR (org_id::text = $1 AND phone_number = $2))
		GROUP BY org_id, phone_number ORDER BY coalesce(max(tried_at), '-infinity'), min(id) LIMIT 500`, org, phone)
	if err != nil {
		return err
	}
	type number struct{ org, phone string }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (number, error) {
		var n number
		err := r.Scan(&n.org, &n.phone)
		return n, err
	})
	if err != nil {
		return err
	}
	var first error
	for _, n := range list {
		if err := s.sendNumberBlocks(ctx, n.org, n.phone); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// sendNumberBlocks sends one number's blocks in order under its lock, stopping at the first the CRM does not take. A number whose
// blocks another sender is sending, or a reply is queueing, is left to them.
func (s *server) sendNumberBlocks(ctx context.Context, org, phone string) error {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var mine bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(727402, hashtext($1::text || '|' || $2))`, org, phone).Scan(&mine); err != nil || !mine {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT id, coalesce(user_id::text, ''), lead_id, payload FROM crm_blocks
		WHERE org_id::text = $1 AND phone_number = $2 ORDER BY id`, org, phone)
	if err != nil {
		return err
	}
	type block struct {
		id         int64
		user, lead string
		payload    map[string]any
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (block, error) {
		var b block
		err := r.Scan(&b.id, &b.user, &b.lead, &b.payload)
		return b, err
	})
	if err != nil {
		return err
	}
	var failed error
	for _, b := range list {
		if err := s.crm.block(ctx, org, b.user, phone, b.lead, b.payload); err != nil {
			failed = err
			if _, err := tx.Exec(ctx, `UPDATE crm_blocks SET tries = tries + 1, error = $2, tried_at = now() WHERE id = $1`, b.id, truncate(err.Error(), 300)); err != nil {
				return err
			}
			break
		}
		if _, err := tx.Exec(ctx, `DELETE FROM crm_blocks WHERE id = $1`, b.id); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return failed
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// chooseOptOut is POST /api/v1/sms/{id}/opt-out {opt_out}: the person who sends in the lead's thread answers a reply that waits for
// their choice (D208).
func (s *server) chooseOptOut(ctx context.Context, sc scope, id string, optOut bool) error {
	if !validID(id) {
		return notFound("No such text.")
	}
	var lead, from, body string
	err := s.st.db.QueryRow(ctx, `SELECT coalesce(lead_id::text, ''), from_number, body FROM sms_messages
		WHERE id = $1 AND org_id = $2 AND direction = 'incoming' AND opt_out_question = 'waiting'`, id, sc.orgID).Scan(&lead, &from, &body)
	if err != nil {
		return notFound("No reply waits for a choice under that id.")
	}
	if lead == "" { // an unknown number's: whoever sees it answers (strangers.go)
		if err := s.maySeeStranger(ctx, sc, from); err != nil {
			return err
		}
	} else {
		_, thread, err := s.leadThread(ctx, sc, lead)
		if err != nil {
			return err
		}
		if err := thread.mustBeSender(sc.userID); err != nil {
			return err
		}
	}
	answer := "not_opt_out"
	if optOut {
		answer = "opt_out"
		if err := s.optedOut(ctx, sc.orgID, sc.userID, lead, from, true, true, body); err != nil {
			return err
		}
	}
	_, err = s.st.db.Exec(ctx, `UPDATE sms_messages SET opt_out_question = $2, opt_out_by = $3, opt_out_at = now(), updated_at = now() WHERE id = $1`, id, answer, sc.userID)
	return err
}
