package crm

// What the agency's plan allows (billing's entitlements), where the CRM is the one to hold it: how many active leads it keeps on
// the server, how many lists it brings in each month, and the skip tracing credits a check uses. Over a limit nothing is deleted: only
// new lists wait. A lead added by hand, by a form or over the API always goes in.

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type planLimits struct {
	limits map[string]*int64 // by limit; missing or null: no limit
	at     time.Time
}

// planLimitsOf is the agency's limits; none when billing is not set up. Kept a minute.
func (s *server) planLimitsOf(ctx context.Context, org string) (map[string]*int64, error) {
	if s.cfg.billingURL == "" {
		return nil, nil
	}
	if v, ok := s.planLimits.Load(org); ok && time.Since(v.(planLimits).at) < time.Minute {
		return v.(planLimits).limits, nil
	}
	var out struct {
		Limits map[string]*int64 `json:"limits"`
	}
	if err := getJSON(ctx, s.cfg.billingURL+"/v1/orgs/"+url.PathEscape(org)+"/entitlements", s.cfg.billingToken, &out); err != nil {
		return nil, err
	}
	s.planLimits.Store(org, planLimits{out.Limits, time.Now()})
	return out.Limits, nil
}

func overPlan(format string, args ...any) error {
	return &apiError{http.StatusPaymentRequired, "limit_reached", fmt.Sprintf(format, args...)}
}

// activeLeads is what counts against the plan: not archived, not deleted.
const activeLeads = `(SELECT count(*) FROM leads WHERE org_id = cw_org() AND deleted_at IS NULL AND archived_at IS NULL)`

// importAllowed answers the upload service before a list's first piece: may this agency bring in another one now? Billing being
// away stops nobody: the leads are counted again before they go in.
func (s *server) importAllowed(q *req) error {
	if err := s.importRights(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	limits, err := s.planLimitsOf(ctx, q.sc.orgID)
	if err != nil {
		log.Printf("WARN reading the plan of %s before an import: %v", q.sc.orgID, err)
	}
	imports, leads := limits["imports_monthly"], limits["active_leads"]
	if imports != nil || leads != nil {
		tx, err := s.st.begin(ctx, q.sc)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		now := s.now().UTC()
		var made, have int64
		if err = tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM importing.jobs WHERE org_id = cw_org() AND kind = 'lead_list' AND status NOT IN ('failed', 'cancelled') AND created_at >= $1),
			CASE WHEN $2 THEN `+activeLeads+` ELSE 0 END`, time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC), leads != nil).Scan(&made, &have); err != nil {
			return err
		}
		if imports != nil && made >= *imports {
			return overPlan("This month's new lists are used up (your plan brings in %s a month). You can bring in more next month, or with a bigger plan.", commas(*imports))
		}
		if leads != nil && have >= *leads {
			return overPlan("Your plan keeps %s active leads and they are all in use. Archive leads you no longer need, or move to a bigger plan.", commas(*leads))
		}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// roomForLeads refuses to add a cleaned list whose new leads, with those of the lists being added now, would pass the plan's active leads.
func (s *server) roomForLeads(ctx context.Context, sc scope, job string) error {
	limits, err := s.planLimitsOf(ctx, sc.orgID)
	if err != nil {
		log.Printf("WARN reading the plan of %s before adding a list: %v", sc.orgID, err)
	}
	most := limits["active_leads"]
	if most == nil {
		return nil
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var have, adds int64
	if err = tx.QueryRow(ctx, `SELECT `+activeLeads+`, (SELECT count(*) FROM importing.rows r JOIN importing.jobs j ON j.id = r.job_id
		WHERE j.org_id = cw_org() AND (j.id = $1 OR j.status = 'merging') AND r.state IN ('clean', 'import'))`, job).Scan(&have, &adds); err != nil {
		return err
	}
	if adds == 0 || have+adds <= *most {
		return nil
	}
	return overPlan("This list adds %s leads and your plan has room for %s more (%s active leads in all). Archive leads you no longer need, or move to a bigger plan. The list waits here meanwhile.",
		commas(adds), commas(max(0, *most-have)), commas(*most))
}

// useCredits takes a skip tracing check's credits from the plan, one for each lead checked (D221). Asked again with the same request
// id, it takes nothing more.
func (s *server) useCredits(q *req) error {
	if !q.sc.can("import") && !q.sc.can("review") {
		return forbidden("Your role cannot check lists.")
	}
	var body struct {
		Kind      string `json:"kind"`
		Credits   int64  `json:"credits"`
		RequestID string `json:"request_id"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Kind != "skip_trace" || body.Credits < 1 || !validID(body.RequestID) {
		return bad("Say what the credits are for, how many, and the request's id.")
	}
	if s.cfg.billingURL != "" {
		if err := s.askBilling(q.r.Context(), http.MethodPost, "/v1/usage", map[string]any{"org_id": q.sc.orgID, "kind": "skiptrace", "amount": body.Credits,
			"request_id": body.RequestID, "user_id": q.sc.userID}, &struct{}{}, "Your skip tracing credits can't be counted right now. Try again in a minute."); err != nil {
			return err
		}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// commas writes 25000 as 25,000.
func commas(n int64) string {
	text := strconv.FormatInt(n, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}
