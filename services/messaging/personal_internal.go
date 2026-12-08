package main

// What the sign-in service asks about personal chats (CRM-02), with the secret this service already shares with it (AUTH_TOKEN here,
// AUTH_MESSAGING_TOKEN there):
//
//   - GET /internal/v1/personal/blocks/{user}: everyone the person blocked or was blocked by, so people search leaves them out (D34);
//   - POST /internal/v1/personal/overdue-reports: open reports past their day (threats 1 day, others 3) that have not had their
//     reminder yet, marked as reminded, so the owner and cofounder are emailed once for each (D196).

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// signInOnly answers 401 unless the request carries the sign-in service's secret.
func (s *server) signInOnly(w http.ResponseWriter, r *http.Request) bool {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.authToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.authToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return false
	}
	return true
}

func (s *server) personalBlocks(w http.ResponseWriter, r *http.Request) {
	if !s.signInOnly(w, r) {
		return
	}
	user := strings.ToLower(r.PathValue("user"))
	if !validID(user) {
		writeError(w, bad("Name the person."))
		return
	}
	ids := []string{}
	if s.personal == nil {
		writeJSON(w, http.StatusOK, map[string]any{"user_ids": ids})
		return
	}
	ctx := r.Context()
	tx, err := s.personal.begin(ctx, scope{sweep: true})
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	if err = tx.QueryRow(ctx, `SELECT coalesce(array_agg(DISTINCT other::text), '{}') FROM (
			SELECT blocked_id AS other FROM blocks WHERE user_id = $1 UNION SELECT user_id FROM blocks WHERE blocked_id = $1) b`, user).Scan(&ids); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user_ids": ids})
}

func (s *server) overdueReports(w http.ResponseWriter, r *http.Request) {
	if !s.signInOnly(w, r) {
		return
	}
	if s.personal == nil {
		writeJSON(w, http.StatusOK, map[string]any{"reports": 0, "threats": 0, "people": 0})
		return
	}
	ctx := r.Context()
	tx, err := s.personal.begin(ctx, scope{sweep: true})
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	var reports, threats, people int
	if err = tx.QueryRow(ctx, `WITH due AS (UPDATE reports SET reminded_at = now() WHERE decision IS NULL AND reminded_at IS NULL
			AND created_at + CASE WHEN reason = 'harassment' THEN interval '1 day' ELSE interval '3 days' END < now() RETURNING reason, reported_id)
		SELECT count(*), count(*) FILTER (WHERE reason = 'harassment'), count(DISTINCT reported_id) FROM due`).Scan(&reports, &threats, &people); err != nil {
		writeError(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reports, "threats": threats, "people": people})
}
