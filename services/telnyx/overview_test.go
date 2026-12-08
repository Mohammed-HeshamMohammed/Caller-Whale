package telnyx

import (
	"context"
	"testing"
	"time"
)

// CRM-12: the dialer's card on the owner's overview: budgets past 80% of the month, and each number's answer rate over a week, a
// number most people no longer pick up marked to watch. Agents do not see it; billing not answering leaves only the budgets out.
func TestOverviewCardShowsLowBudgetsAndNumberHealth(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
	agent, team, other := newUUID(), newUUID(), newUUID()
	rules.grants[agent+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call"}, TeamIDs: []string{team}}
	e.s.budget = &fakeBudgets{
		monthly: map[string]int{"team|" + team + "|minutes": 1000, "team|" + other + "|minutes": 1000},
		used:    map[string]int{"team|" + team + "|minutes": 850, "team|" + other + "|minutes": 100},
		charged: map[string]int{},
		// The plan's minutes 90% used show too; its skip tracing credits at 10% do not.
		plan: []map[string]any{{"kind": "minutes", "allowed": 5000, "used": 4500}, {"kind": "skiptrace", "allowed": 25000, "used": 2500}},
	}
	// 60 calls from the agency's number this week, 6 answered; older calls do not count.
	for i := 0; i < 64; i++ {
		at, answered := e.now().Add(-time.Duration(i)*time.Hour), any(nil)
		if i < 6 {
			answered = e.now().Add(-time.Duration(i) * time.Hour)
		}
		if i >= 60 {
			at = e.now().Add(-10 * 24 * time.Hour)
		}
		if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, created_at, answered_at)
			VALUES ($1, $2, $3, 'outgoing', $4, '+15125550001', $5, $6)`, newUUID(), e.org, e.user, e.number, at, answered); err != nil {
			t.Fatal(err)
		}
	}
	if status, _ := e.callAs(agent, "GET", "/api/v1/overview/card", nil); status != 403 {
		t.Fatalf("an agent sees the card: %d", status)
	}
	status, card := e.call("GET", "/api/v1/overview/card", nil)
	if status != 200 {
		t.Fatalf("card: %d %v", status, card)
	}
	low := card["budgets_low"].([]any)
	if len(low) != 2 || low[0].(map[string]any)["subject_id"] != team || low[0].(map[string]any)["used"] != float64(850) ||
		low[1].(map[string]any)["scope"] != "agency" || low[1].(map[string]any)["kind"] != "minutes" || low[1].(map[string]any)["monthly"] != float64(5000) {
		t.Fatalf("budgets running low, and the plan's minutes: %v", low)
	}
	numbers := card["numbers"].([]any)
	if len(numbers) != 1 {
		t.Fatalf("numbers: %v", numbers)
	}
	if n := numbers[0].(map[string]any); n["phone_number"] != e.number || n["calls"] != float64(60) || n["answered"] != float64(6) || n["health"] != "watch" {
		t.Fatalf("number health: %v", n)
	}
	e.s.budget = &brokenBudgets{}
	if _, card := e.call("GET", "/api/v1/overview/card", nil); card["budgets_unavailable"] != true || len(card["numbers"].([]any)) != 1 {
		t.Fatalf("billing down: %v", card)
	}
}

type brokenBudgets struct{ fakeBudgets }

func (*brokenBudgets) list(context.Context, string) (map[string]any, error) {
	return nil, &apiError{503, "down", "Billing is down."}
}
