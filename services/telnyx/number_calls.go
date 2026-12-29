package telnyx

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	numberCallDays = 30 // what the totals cover
	numberCallPage = 50
)

// numberCall is a call as Caller Whale's staff see it: the other side's number keeps its last four digits, and no lead is named.
type numberCall struct {
	ID        string    `json:"id"`
	At        time.Time `json:"at"`
	Direction string    `json:"direction"`
	UserID    *string   `json:"user_id"` // who called or answered; nil for a call nobody answered
	Other     string    `json:"other"`
	Result    string    `json:"result"` // live, answered, voicemail, refused, missed or no_answer
	Seconds   int       `json:"seconds"`
}

// numberAnswered is when a person's talk began: a call that came in is answered by an agent, whatever this service said to the caller.
const numberAnswered = `(CASE WHEN direction = 'incoming' THEN agent_answered_at ELSE answered_at END)`

// numberCalls answers GET /internal/v1/numbers/{phone}/calls?org=&after=: what an agency's number did in the last 30 days, and its calls,
// the newest first. after is the last call of the page before.
func (s *server) numberCalls(w http.ResponseWriter, r *http.Request) error {
	org, phone, after, ctx := r.URL.Query().Get("org"), r.PathValue("phone"), r.URL.Query().Get("after"), r.Context()
	if !validID(org) || (after != "" && !validID(after)) {
		return bad("Name the agency.")
	}
	var theirs bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM numbers WHERE org_id = $1 AND phone_number = $2)`, org, phone).Scan(&theirs); err != nil {
		return err
	}
	if !theirs {
		return &apiError{http.StatusNotFound, "not_found", "The agency does not have this number."}
	}
	const its = ` FROM calls LEFT JOIN call_rings ON call_id = id WHERE org_id = $1 AND (direction = 'outgoing' AND from_number = $2 OR direction = 'incoming' AND to_number = $2)`
	var out, in, answered, seconds int
	if err := s.st.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE direction = 'outgoing')::int, count(*) FILTER (WHERE direction = 'incoming')::int, count(`+numberAnswered+`)::int,
			coalesce(sum(extract(epoch FROM ended_at - `+numberAnswered+`)), 0)::int`+its+` AND created_at >= $3`, org, phone, s.now().AddDate(0, 0, -numberCallDays)).Scan(&out, &in, &answered, &seconds); err != nil {
		return err
	}
	rows, _ := s.st.db.Query(ctx, `SELECT id::text, created_at, direction, CASE WHEN direction = 'outgoing' OR agent_answered_at IS NOT NULL THEN user_id::text END,
			CASE WHEN direction = 'outgoing' THEN to_number ELSE from_number END,
			CASE WHEN ended_at IS NULL AND report_state = 'live' THEN 'live' WHEN sip_code = '403' THEN 'refused'
				WHEN voicemail_at IS NOT NULL OR amd_result = 'machine' THEN 'voicemail' WHEN `+numberAnswered+` IS NOT NULL THEN 'answered'
				WHEN direction = 'incoming' THEN 'missed' ELSE 'no_answer' END,
			coalesce(greatest(extract(epoch FROM ended_at - `+numberAnswered+`), 0), 0)::int`+its+`
		AND ($3 = '' OR (created_at, id) < (SELECT created_at, id FROM calls WHERE org_id = $1 AND id = nullif($3, '')::uuid))
		ORDER BY created_at DESC, calls.id DESC LIMIT $4`, org, phone, after, numberCallPage+1)
	calls, err := pgx.CollectRows(rows, pgx.RowToStructByPos[numberCall])
	if err != nil {
		return err
	}
	more := len(calls) > numberCallPage
	if more {
		calls = calls[:numberCallPage]
	}
	for i := range calls {
		calls[i].Other = maskedNumber(calls[i].Other)
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": numberCallDays, "out": out, "in": in, "answered": answered, "minutes": (seconds + 30) / 60, "calls": calls, "more": more})
	return nil
}

// agencyCalls answers GET /internal/v1/numbers/agency-calls?org=: an agency's calls of the last 30 days from all its numbers, counted the way
// numberCalls counts one number's.
func (s *server) agencyCalls(w http.ResponseWriter, r *http.Request) error {
	org := r.URL.Query().Get("org")
	if !validID(org) {
		return bad("Name the agency.")
	}
	var calls, answered, callers, seconds int
	if err := s.st.db.QueryRow(r.Context(), `SELECT count(*)::int, count(`+numberAnswered+`)::int, (count(DISTINCT user_id) FILTER (WHERE direction = 'outgoing' OR agent_answered_at IS NOT NULL))::int,
			coalesce(sum(extract(epoch FROM ended_at - `+numberAnswered+`)), 0)::int
		FROM calls LEFT JOIN call_rings ON call_id = id WHERE org_id = $1 AND created_at >= $2`, org, s.now().AddDate(0, 0, -numberCallDays)).Scan(&calls, &answered, &callers, &seconds); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": numberCallDays, "calls": calls, "answered": answered, "callers": callers, "minutes": (seconds + 30) / 60})
	return nil
}

// maskedNumber is how a number is shown to someone who may not see it: the last four digits.
func maskedNumber(phone string) string {
	if len(phone) <= 4 {
		return phone
	}
	return "••• " + phone[len(phone)-4:]
}
