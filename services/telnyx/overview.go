package telnyx

// The dialer's card on the owner's overview (step 32, CRM-12): budgets running low (billing's, which the dialer already reads) and the
// health of each of the agency's numbers. The dashboard puts this card beside crm-core's overview and the sign-in service's card;
// each service answers for its own, so one that is down leaves only its card empty.

import (
	"context"
	"encoding/json"
	"time"
)

var (
	// budgetLowShare is how much of a monthly budget is used before it counts as running low.
	budgetLowShare = 0.8
	// A number is to be watched when, over healthDays, it made at least healthMinCalls outgoing calls and fewer than healthLowAnswer
	// of them were answered: carriers' spam labels show first as calls nobody picks up. Starting lines, to tune with real traffic.
	healthDays      = 7
	healthMinCalls  = 50
	healthLowAnswer = 0.15
)

type lowBudget struct {
	Scope     string  `json:"scope"`
	SubjectID string  `json:"subject_id"`
	Kind      string  `json:"kind"`
	Monthly   float64 `json:"monthly"`
	Used      float64 `json:"used"`
}

type numberHealth struct {
	Phone    string  `json:"phone_number"`
	Calls    int     `json:"calls"`
	Answered int     `json:"answered"`
	Rate     float64 `json:"answer_rate"`
	Health   string  `json:"health"` // good, watch, or quiet (too few calls to tell)
}

// overviewCard is GET /api/v1/overview/card, for the owner and admins.
func (s *server) overviewCard(q *req) error {
	if !q.sc.runsAgency() {
		return forbidden("The owner and admins see the overview.")
	}
	ctx := q.r.Context()
	numbers, err := s.numberHealth(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	out := map[string]any{"numbers": numbers, "health_days": healthDays}
	// Billing not answering leaves the budgets out, not the card.
	if low, err := s.lowBudgets(ctx, q.sc.orgID); err == nil {
		out["budgets_low"] = low
	} else {
		out["budgets_low"], out["budgets_unavailable"] = []lowBudget{}, true
	}
	writeJSON(q.w, 200, out)
	return nil
}

func (s *server) lowBudgets(ctx context.Context, org string) ([]lowBudget, error) {
	low := []lowBudget{}
	if s.budget == nil {
		return low, nil
	}
	listed, err := s.budget.list(ctx, org)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(listed["budgets"])
	var all []lowBudget
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	// The agency's own allowance from its plan (call minutes, skip tracing credits): when it runs out the whole agency stops, so it is
	// shown running low like a budget, with scope "agency".
	raw, _ = json.Marshal(listed["allowance"])
	var plan []struct {
		Kind    string  `json:"kind"`
		Allowed float64 `json:"allowed"`
		Used    float64 `json:"used"`
	}
	_ = json.Unmarshal(raw, &plan)
	for _, a := range plan {
		all = append(all, lowBudget{Scope: "agency", Kind: a.Kind, Monthly: a.Allowed, Used: a.Used})
	}
	for _, b := range all {
		if b.Monthly > 0 && b.Used >= b.Monthly*budgetLowShare {
			low = append(low, b)
		}
	}
	return low, nil
}

func (s *server) numberHealth(ctx context.Context, org string) ([]numberHealth, error) {
	since := s.now().Add(-time.Duration(healthDays) * 24 * time.Hour)
	rows, err := s.st.db.Query(ctx, `SELECT n.phone_number, count(c.id)::int, count(c.answered_at)::int FROM numbers n
		LEFT JOIN calls c ON c.org_id = n.org_id AND c.from_number = n.phone_number AND c.direction = 'outgoing' AND c.sip_code <> '403' AND c.created_at >= $2
		WHERE n.org_id = $1 GROUP BY n.phone_number, n.created_at ORDER BY n.created_at`, org, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []numberHealth{}
	for rows.Next() {
		var n numberHealth
		if err := rows.Scan(&n.Phone, &n.Calls, &n.Answered); err != nil {
			return nil, err
		}
		n.Health = "quiet"
		if n.Calls > 0 {
			n.Rate = float64(n.Answered) / float64(n.Calls)
		}
		if n.Calls >= healthMinCalls {
			n.Health = "good"
			if n.Rate < healthLowAnswer {
				n.Health = "watch"
			}
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
