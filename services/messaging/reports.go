package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Reports and what staff decide (D12, D50, D61, D89, D193, D195, D196).
//
// A report keeps a copy of the reported message with a few before and after (or a request's first message). Staff read that copy and
// nothing else of a personal chat, and it is emptied after 90 days. Only the platform owner and cofounder review, with their second
// step, and every look and decision is recorded. They can warn, limit new personal chats for a number of days, suspend personal
// chats, or dismiss. The person sees their standing and can appeal a limit or suspension once; someone other than the first
// reviewer decides the appeal.

var reportReasons = []string{"spam", "harassment", "lead_data", "impersonation"}

const (
	reportContext = 3  // messages kept before and after the reported one
	reportsADay   = 20 // reports one person can make in a day
)

// report answers POST /personal/reports {message_id | request_id, reason, note}. Reporting a request also turns it down.
func (s *server) report(q *req) error {
	var body struct {
		MessageID string `json:"message_id"`
		RequestID string `json:"request_id"`
		Reason    string `json:"reason"`
		Note      string `json:"note"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	body.Note = strings.TrimSpace(body.Note)
	if !slices.Contains(reportReasons, body.Reason) {
		return bad("Choose why you report: spam or scam, harassment or threats, sharing an agency's lead data, or pretending to be someone else.")
	}
	if utf8.RuneCountInString(body.Note) > 1000 {
		return bad("Keep the note to 1,000 characters.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var today int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM reports WHERE reporter_id = cw_user() AND created_at > now() - interval '1 day'`).Scan(&today); err != nil {
		return err
	}
	if today >= reportsADay {
		return tooMany("reports_limit", "You have made many reports today. Try again tomorrow.")
	}
	var reported, conversation string
	var requestID *string
	var copy []byte
	switch {
	case validID(body.MessageID):
		// The message and a few around it, as the reporter sees them; their own messages and the conversation's lines are kept too.
		var seq int64
		err = tx.QueryRow(ctx, `SELECT sender_id::text, conversation_id::text, seq FROM messages WHERE id = $1 AND kind <> 'system' AND sender_id <> cw_user() AND cw_member(conversation_id)`,
			body.MessageID).Scan(&reported, &conversation, &seq)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("That message cannot be reported.")
		}
		if err != nil {
			return err
		}
		if err = tx.QueryRow(ctx, `SELECT jsonb_agg(jsonb_build_object('id', m.id, 'seq', m.seq, 'sender_id', m.sender_id, 'kind', m.kind,
				'body', CASE WHEN m.deleted_at IS NULL THEN m.body ELSE '' END, 'deleted', m.deleted_at IS NOT NULL, 'created_at', m.created_at,
				'reported', m.id = $1::uuid) ORDER BY m.seq)
			FROM messages m WHERE m.conversation_id = $2 AND m.seq BETWEEN $3 AND $4`, body.MessageID, conversation, seq-reportContext, seq+reportContext).Scan(&copy); err != nil {
			return err
		}
	case validID(body.RequestID):
		var first, kind, title string
		var answer *string
		err = tx.QueryRow(ctx, `SELECT asked_by::text, coalesce(conversation_id::text, ''), first_message, kind, group_title, answer FROM requests WHERE id = $1 AND user_id = cw_user()`,
			body.RequestID).Scan(&reported, &conversation, &first, &kind, &title, &answer)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("That request cannot be reported.")
		}
		if err != nil {
			return err
		}
		copy, _ = json.Marshal([]map[string]any{{"kind": "request", "request_kind": kind, "group_title": title, "sender_id": reported, "body": first, "reported": true}})
		requestID = &body.RequestID
		if answer == nil && conversation != "" {
			if err = turnDown(q, tx, body.RequestID, conversation, "reported"); err != nil {
				return err
			}
		}
	default:
		return bad("Choose the message or the request you report.")
	}
	// One report per message or request: the same one again is answered with the first.
	var id string
	if requestID != nil {
		err = tx.QueryRow(ctx, `SELECT id::text FROM reports WHERE reporter_id = cw_user() AND request_id = $1`, *requestID).Scan(&id)
	} else {
		err = tx.QueryRow(ctx, `SELECT id::text FROM reports WHERE reporter_id = cw_user() AND copy @> jsonb_build_array(jsonb_build_object('id', $1::text, 'reported', true))`,
			strings.ToLower(body.MessageID)).Scan(&id)
	}
	if err == nil {
		writeJSON(q.w, 200, map[string]any{"report": map[string]any{"id": id, "reviewed": false}})
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	var conversationID *string
	if conversation != "" {
		conversationID = &conversation
	}
	if err = tx.QueryRow(ctx, `INSERT INTO reports (reporter_id, reported_id, reason, note, conversation_id, request_id, copy) VALUES (cw_user(), $1, $2, $3, $4, $5, $6::jsonb) RETURNING id::text`,
		reported, body.Reason, body.Note, conversationID, requestID, string(copy)).Scan(&id); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusCreated, map[string]any{"report": map[string]any{"id": id, "reviewed": false}})
	return nil
}

// myReports answers GET /personal/reports: what the person reported and whether it was reviewed (D196). Never what was decided.
func (s *server) myReports(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := manyJSON(ctx, tx, `SELECT jsonb_build_object('id', id, 'reason', reason, 'created_at', created_at, 'reviewed', decision IS NOT NULL, 'reviewed_at', decided_at)
		FROM reports WHERE reporter_id = cw_user() AND reason <> 'automatic' ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"reports": rows})
	return nil
}

// standingJSON is one decision as the person and staff see it.
const standingJSON = `jsonb_build_object('id', s.id, 'user_id', s.user_id, 'kind', s.kind, 'until', s.until, 'note', s.note, 'created_at', s.created_at,
	'active', s.kind <> 'warn' AND s.lifted_at IS NULL AND (s.until IS NULL OR s.until > now()), 'lifted_at', s.lifted_at,
	'appeal', s.appeal, 'appealed_at', s.appealed_at, 'appeal_decision', s.appeal_decision, 'appeal_decided_at', s.appeal_decided_at,
	'can_appeal', s.kind <> 'warn' AND s.appeal IS NULL AND s.lifted_at IS NULL AND (s.until IS NULL OR s.until > now()))`

// myStanding answers GET /personal/standing: warnings, limits and suspensions on the person's personal chats, newest first.
func (s *server) myStanding(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := manyJSON(ctx, tx, `SELECT `+standingJSON+` FROM standing s WHERE s.user_id = cw_user() ORDER BY s.created_at DESC LIMIT 100`)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"standing": rows})
	return nil
}

// appeal answers POST /personal/standing/{id}/appeal {text}: once, for a limit or suspension still in force (D89).
func (s *server) appeal(q *req) error {
	var body struct {
		Text string `json:"text"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	body.Text = strings.TrimSpace(body.Text)
	if body.Text == "" || utf8.RuneCountInString(body.Text) > 2000 {
		return bad("Say why the decision should change, in up to 2,000 characters.")
	}
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("That decision does not exist.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE standing SET appeal = $2, appealed_at = now() WHERE id = $1 AND user_id = cw_user() AND kind <> 'warn' AND appeal IS NULL
		AND lifted_at IS NULL AND (until IS NULL OR until > now())`, id, body.Text)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("This decision cannot be appealed: it was appealed already, or it is over.")
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"appealed": true})
	return nil
}

// ---- staff ----

// staff lets a request into the personal chats' report review: the platform owner or cofounder (D61), signed in with their second
// step. Their transaction says so (cw.staff), which is what lets them read reports and decide.
func (s *server) staff(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, err := s.identify(w, r)
		if err == nil {
			err = s.enterStaff(r.Context(), q)
		}
		if err == nil {
			err = h(q)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

func (s *server) enterStaff(ctx context.Context, q *req) error {
	if s.personal == nil {
		return &apiError{http.StatusNotFound, "personal_off", "Personal chats are not open yet."}
	}
	role, err := s.rules.platformRole(ctx, q.c.Sub)
	if err != nil {
		return err
	}
	if role != "owner" && role != "cofounder" {
		return &apiError{http.StatusForbidden, "not_staff", "Only the platform owner and cofounder review personal chat reports."}
	}
	if !q.c.SecondFactor {
		return &apiError{http.StatusForbidden, "mfa_required", "This sign-in has not passed your second step. Enter your authenticator code first."}
	}
	q.sc, q.st = scope{userID: strings.ToLower(q.c.Sub), staff: true}, s.personal
	return nil
}

// looked records one look or decision by staff (D61).
func looked(ctx context.Context, tx pgx.Tx, action string, report, standing *string) error {
	_, err := tx.Exec(ctx, `INSERT INTO staff_looks (staff_id, report_id, standing_id, action) VALUES (cw_user(), $1, $2, $3)`, report, standing, action)
	return err
}

// reportQueue answers GET /staff/personal/reports: open reports, one row per person with all of theirs together. Anyone with a
// "harassment or threats" report comes first, then everyone else oldest first (D195). Threats are due within a day, others within 3
// (D196); 'overdue' marks those past it. No copies here: opening one is a look of its own.
func (s *server) reportQueue(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := manyJSON(ctx, tx, `SELECT jsonb_build_object('user_id', reported_id, 'threat', bool_or(reason = 'harassment'), 'oldest', min(created_at),
			'due_at', min(created_at + CASE WHEN reason = 'harassment' THEN interval '1 day' ELSE interval '3 days' END),
			'overdue', min(created_at + CASE WHEN reason = 'harassment' THEN interval '1 day' ELSE interval '3 days' END) < now(),
			'reports', jsonb_agg(jsonb_build_object('id', id, 'reason', reason, 'reporter_id', reporter_id, 'created_at', created_at, 'note', note) ORDER BY created_at))
		FROM reports WHERE decision IS NULL GROUP BY reported_id
		ORDER BY bool_or(reason = 'harassment') DESC, min(created_at) LIMIT 200`)
	if err != nil {
		return err
	}
	appeals, err := manyJSON(ctx, tx, `SELECT `+standingJSON+` FROM standing s WHERE s.appeal IS NOT NULL AND s.appeal_decision IS NULL ORDER BY s.appealed_at`)
	if err != nil {
		return err
	}
	if err = looked(ctx, tx, "queue", nil, nil); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"people": rows, "appeals": appeals})
	return nil
}

// staffReport answers GET /staff/personal/reports/{id}: the report with its copy, and the person's earlier decisions. Recorded.
func (s *server) staffReport(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("That report does not exist.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	raw, ok, err := oneJSON(ctx, tx, `SELECT jsonb_build_object('id', r.id, 'reporter_id', r.reporter_id, 'reported_id', r.reported_id, 'reason', r.reason, 'note', r.note,
			'conversation_id', r.conversation_id, 'created_at', r.created_at, 'copy', r.copy, 'copy_removed_at', r.copy_removed_at,
			'decision', r.decision, 'decided_by', r.decided_by, 'decided_at', r.decided_at,
			'standing', coalesce((SELECT jsonb_agg(`+standingJSON+` ORDER BY s.created_at DESC) FROM standing s WHERE s.user_id = r.reported_id), '[]'::jsonb))
		FROM reports r WHERE r.id = $1`, id)
	if err != nil {
		return err
	}
	if !ok {
		return notFound("That report does not exist.")
	}
	if err = looked(ctx, tx, "report", &id, nil); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, raw)
	return nil
}

// decide answers POST /staff/personal/people/{user}/decision {decision, days, note}: one decision for all the person's open reports
// (D50). A limit lasts 1 to 365 days; a suspension until it is lifted. The spam protection's own limit is replaced by it.
func (s *server) decide(q *req) error {
	var body struct {
		Decision string `json:"decision"`
		Days     int    `json:"days"`
		Note     string `json:"note"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	user := strings.ToLower(q.r.PathValue("user"))
	if !validID(user) {
		return notFound("That person has no open reports.")
	}
	if !slices.Contains([]string{"warn", "limit", "suspend", "dismiss"}, body.Decision) {
		return bad("Decide to warn, limit, suspend or dismiss.")
	}
	if body.Decision == "limit" && (body.Days < 1 || body.Days > 365) {
		return bad("A limit lasts 1 to 365 days.")
	}
	body.Note = strings.TrimSpace(body.Note)
	if utf8.RuneCountInString(body.Note) > 1000 {
		return bad("Keep the note to 1,000 characters.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE reports SET decision = $2, decided_by = cw_user(), decided_at = now() WHERE reported_id = $1 AND decision IS NULL`, user, body.Decision)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("That person has no open reports.")
	}
	if _, err = tx.Exec(ctx, `UPDATE standing SET lifted_at = now(), lifted_by = cw_user() WHERE user_id = $1 AND kind = 'automatic' AND lifted_at IS NULL`, user); err != nil {
		return err
	}
	var standingID *string
	if body.Decision != "dismiss" {
		var id string
		if err = tx.QueryRow(ctx, `INSERT INTO standing (user_id, kind, until, decided_by, note)
			VALUES ($1, $2, CASE WHEN $3 > 0 THEN now() + make_interval(days => $3) END, cw_user(), $4) RETURNING id::text`,
			user, body.Decision, body.Days*boolInt(body.Decision == "limit"), body.Note).Scan(&id); err != nil {
			return err
		}
		standingID = &id
	}
	if err = looked(ctx, tx, "decision:"+body.Decision, nil, standingID); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"decided": tag.RowsAffected(), "decision": body.Decision, "standing_id": standingID})
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// decideAppeal answers POST /staff/personal/appeals/{id} {decision: "upheld" | "lifted"}. The reviewer who made the decision cannot
// decide its appeal (D89).
func (s *server) decideAppeal(q *req) error {
	var body struct {
		Decision string `json:"decision"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Decision != "upheld" && body.Decision != "lifted" {
		return bad("Uphold the decision or lift it.")
	}
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("That appeal does not exist.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var decidedBy *string
	err = tx.QueryRow(ctx, `SELECT decided_by::text FROM standing WHERE id = $1 AND appeal IS NOT NULL AND appeal_decision IS NULL FOR UPDATE`, id).Scan(&decidedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That appeal does not exist, or it was decided.")
	}
	if err != nil {
		return err
	}
	if decidedBy != nil && *decidedBy == q.sc.userID {
		return forbidden("You made this decision, so its appeal is for the other reviewer.")
	}
	if _, err = tx.Exec(ctx, `UPDATE standing SET appeal_decision = $2, appeal_decided_by = cw_user(), appeal_decided_at = now(),
		lifted_at = CASE WHEN $2 = 'lifted' THEN now() ELSE lifted_at END, lifted_by = CASE WHEN $2 = 'lifted' THEN cw_user() ELSE lifted_by END WHERE id = $1`,
		id, body.Decision); err != nil {
		return err
	}
	if err = looked(ctx, tx, "appeal:"+body.Decision, nil, &id); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"appeal": body.Decision})
	return nil
}

// ---- the clean-up ----

// sweepPersonal is the personal chats' share of the ten-minute sweep: requests unanswered (or declined) for 30 days go, and a direct
// chat that never got past its request goes with its one message (D191); report copies older than 90 days are emptied (D12); the
// counts behind the daily limits are kept only as long as they are read.
func (s *server) sweepPersonal(ctx context.Context) error {
	if s.personal == nil {
		return nil
	}
	tx, err := s.personal.begin(ctx, scope{sweep: true})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, stmt := range []string{
		`WITH gone AS (UPDATE requests SET removed_at = now() WHERE removed_at IS NULL AND answer IS DISTINCT FROM 'accepted'
				AND created_at < now() - interval '30 days' RETURNING conversation_id, user_id)
			UPDATE conversations c SET asked_ids = (SELECT coalesce(array_agg(a), '{}') FROM unnest(c.asked_ids) AS a
				WHERE NOT EXISTS (SELECT 1 FROM gone g WHERE g.conversation_id = c.id AND g.user_id = a))
			WHERE c.id IN (SELECT conversation_id FROM gone)`,
		`DELETE FROM conversations c WHERE c.kind = 'direct' AND cardinality(c.member_ids) = 1 AND c.asked_ids = '{}'
			AND EXISTS (SELECT 1 FROM requests r WHERE r.conversation_id = c.id AND r.removed_at IS NOT NULL)
			AND NOT EXISTS (SELECT 1 FROM requests r WHERE r.conversation_id = c.id AND (r.answer = 'accepted' OR r.removed_at IS NULL))`,
		`UPDATE reports SET copy = NULL, copy_removed_at = now() WHERE copy IS NOT NULL AND created_at < now() - interval '90 days'`,
		`DELETE FROM new_people WHERE at < now() - interval '2 days'`,
		`DELETE FROM requests WHERE removed_at IS NOT NULL AND created_at < now() - interval '90 days'`,
	} {
		if _, err = tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *server) sweepPersonalLogged(ctx context.Context) {
	if err := s.sweepPersonal(ctx); err != nil && ctx.Err() == nil {
		log.Printf("WARN clearing old personal chat requests and report copies: %v", err)
	}
}
