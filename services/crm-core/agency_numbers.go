package crm

import (
	"encoding/json"
	"net/http"
)

// One agency's CRM numbers for Caller Whale's staff (the agency page in the staff dashboard). Agency-level counts only: no lead, number
// or recording.

func (s *server) agencyNumberRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/agencies/{org}/numbers", s.user(s.staffAgencyNumbers))
}

// staffAgencyNumbers is GET /api/v1/platform/agencies/{org}/numbers: calls, minutes talked, people reached and the people who called, over
// the last 30 days. These are the calls kept on leads: ones logged by hand or imported without a length count as calls with no minutes.
// phone is every call the phone service made or took for the agency, on a lead or not; null when it cannot be reached.
func (s *server) staffAgencyNumbers(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	if !q.c.SecondFactor {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	org := q.r.PathValue("org")
	if !validID(org) {
		return bad("Choose a valid agency.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var calls, reached, callers int
	var seconds float64
	err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE meaning = 'reached'), count(DISTINCT agent_id),
			coalesce(sum((details->>'talk_seconds')::float8) FILTER (WHERE jsonb_typeof(details->'talk_seconds') = 'number'), 0)
		FROM call_events WHERE org_id = cw_org() AND occurred_at >= $1 AND occurred_at <= $2`, s.now().AddDate(0, 0, -30), s.now()).
		Scan(&calls, &reached, &callers, &seconds)
	if err != nil {
		return err
	}
	tx.Rollback(ctx) // the phone service may take a while: no connection waits for it
	phone := json.RawMessage("null")
	if status, out, err := s.askPhoneService(ctx, http.MethodGet, "/agency-calls?org="+org, nil); err == nil && status == http.StatusOK {
		phone = out
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"days": 30, "calls": calls, "reached": reached, "callers": callers, "minutes": int(seconds/60 + 0.5), "phone": phone})
	return nil
}
