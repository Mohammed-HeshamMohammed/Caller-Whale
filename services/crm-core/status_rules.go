package crm

// The agency's rules for switching a person's status on its own (D427). The four statuses are Taking calls (stored as available),
// Break, Meeting and Off; the app applies these rules on the person's device and tells the phone service, as a choice by hand would.

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type statusRules struct {
	// IdleBreakMinutes is how long someone Taking calls may go without activity in the app before they go on Break; 0 is never.
	IdleBreakMinutes int `json:"idle_break_minutes"`
	// OffAfterShift sends someone with a shift Off when it ends, after its grace minutes.
	OffAfterShift bool `json:"off_after_shift"`
}

func readStatusRules(ctx context.Context, tx pgx.Tx) (statusRules, error) {
	var r statusRules
	err := tx.QueryRow(ctx, `SELECT idle_break_minutes, off_after_shift FROM orgs WHERE id = cw_org()`).Scan(&r.IdleBreakMinutes, &r.OffAfterShift)
	return r, err
}

// statusRules answers GET and PUT /api/v1/workforce/status-rules. Everyone reads them; the owner or an admin changes them.
func (s *server) statusRules(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if q.r.Method == http.MethodPut {
		if !manages(q.sc) {
			return forbidden("The owner or an admin sets when a status changes on its own.")
		}
		var body struct {
			IdleBreakMinutes *int  `json:"idle_break_minutes"`
			OffAfterShift    *bool `json:"off_after_shift"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		if body.IdleBreakMinutes != nil && (*body.IdleBreakMinutes < 0 || *body.IdleBreakMinutes > 240) {
			return bad("Break after 1 to 240 minutes with no activity, or 0 for never.")
		}
		if _, err := tx.Exec(ctx, `UPDATE orgs SET idle_break_minutes = coalesce($1, idle_break_minutes), off_after_shift = coalesce($2, off_after_shift) WHERE id = cw_org()`,
			body.IdleBreakMinutes, body.OffAfterShift); err != nil {
			return err
		}
	}
	rules, err := readStatusRules(ctx, tx)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, rules)
	return nil
}
