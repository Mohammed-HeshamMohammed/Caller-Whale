package crm

import (
	"context"
	"testing"
)

// Step 27: commission tracking, off until the owner switches it on; a fixed amount per appointment for callers, a percentage of a won
// deal for its closer, split with the caller who set it up; each person sees their own, the owner everyone's, and the owner's override
// replaces a figure (D144, D149).
func TestCommissions(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const dave = "44444444-4444-4444-8444-444444444444"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	closer := owner()
	closer.Roles = []string{"closer"}
	e.rules.grants[dave+"|"+orgA] = closer
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"closer"}}}}
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}}, {UserID: dave, Roles: []string{"closer"}}}
	e.rules.mu.Unlock()

	if status, _ := e.call(alice, orgA, "GET", "/api/v1/commissions", nil); status != 409 {
		t.Fatalf("commissions while off: %d", status)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/commissions/settings", map[string]any{"on": true}); status != 403 {
		t.Fatalf("someone else switches commissions on: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/commissions/settings", map[string]any{"on": true, "split": 20})
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/commissions/rules", map[string]any{"role": "caller", "per_appointment": 25}); status != 200 {
		t.Fatalf("role rule: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/commissions/rules", map[string]any{"user_id": dave, "deal_percent": 10})

	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "512-555-0501"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $2 WHERE id = $1`, lead, bob); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Transfer"}), "applied")
	deal := newID(t)
	e.want(e.op(alice, orgA, "deal.create", map[string]any{"id": deal, "lead_id": lead, "amount": 250000, "fee": 10000}), "applied")
	e.want(e.op(dave, orgA, "deal.update", map[string]any{"id": deal, "changes": map[string]any{"stage": "Closed won"}}), "applied")

	_, mine := e.call(bob, orgA, "GET", "/api/v1/commissions", nil)
	if items := mine["items"].([]any); len(items) != 2 {
		t.Fatalf("the caller's own items: %v", mine)
	}
	if total := mine["totals"].(map[string]any)[bob].(map[string]any)["USD"]; total != float64(225) {
		t.Fatalf("the caller earns 25 for the appointment and 20%% of the 1,000 deal commission: %v", total)
	}
	_, all := e.call(alice, orgA, "GET", "/api/v1/commissions", nil)
	if total := all["totals"].(map[string]any)[dave].(map[string]any)["USD"]; total != float64(800) {
		t.Fatalf("the closer earns the rest: %v", all)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/commissions/overrides", map[string]any{"source": "deal", "source_id": deal, "user_id": dave, "amount": 2000, "reason": "Me"}); status != 403 {
		t.Fatalf("a closer overrides their own figure: %d", status)
	}
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/commissions/overrides", map[string]any{"source": "deal", "source_id": deal, "user_id": dave, "amount": 900, "reason": "Closed it alone at the end"}); status != 200 {
		t.Fatalf("override: %d", status)
	}
	_, all = e.call(alice, orgA, "GET", "/api/v1/commissions", nil)
	if total := all["totals"].(map[string]any)[dave].(map[string]any)["USD"]; total != float64(900) {
		t.Fatalf("the override replaces the figure: %v", all)
	}
	// A deal moved out of "Closed won" earns nothing.
	e.want(e.op(alice, orgA, "deal.update", map[string]any{"id": deal, "changes": map[string]any{"stage": "Negotiation"}}), "applied")
	if _, all = e.call(alice, orgA, "GET", "/api/v1/commissions", nil); all["totals"].(map[string]any)[dave] != nil {
		t.Fatalf("a reopened deal still earns: %v", all)
	}

	// CRM-08: a caller who books the lead through the calendar and also logs the call as "Transfer" earns for one appointment,
	// not two. If the booking is cancelled, the transfer counts instead.
	callerEarns := func() any {
		_, mine := e.call(bob, orgA, "GET", "/api/v1/commissions", nil)
		return mine["totals"].(map[string]any)[bob].(map[string]any)["USD"]
	}
	if got := callerEarns(); got != float64(25) {
		t.Fatalf("before the second lead, the caller earns for the first transfer only: %v", got)
	}
	booked := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": booked, "name": "Sam", "phone": "512-555-0502"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $2 WHERE id = $1`, booked, bob); err != nil {
		t.Fatal(err)
	}
	var appointment string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, now() + interval '1 day', now() + interval '1 day 30 minutes') RETURNING id::text`, orgA, booked, dave, bob).Scan(&appointment); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": booked, "outcome": "Transfer"}), "applied")
	if got := callerEarns(); got != float64(50) {
		t.Fatalf("a booking and its transfer earn once (25 + 25): %v", got)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.appointments SET status = 'cancelled' WHERE id = $1`, appointment); err != nil {
		t.Fatal(err)
	}
	if got := callerEarns(); got != float64(50) {
		t.Fatalf("with the booking cancelled, the transfer earns instead: %v", got)
	}

	// The closer books the time while the caller has them on the line (D155): one appointment, the caller's; and a second Transfer
	// logged on the same lead the same day is the same appointment.
	helped := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": helped, "name": "Lee", "phone": "512-555-0503"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $2 WHERE id = $1`, helped, bob); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": helped, "outcome": "Transfer"}), "applied")
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": helped, "outcome": "Transfer"}), "applied")
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at)
		VALUES ($1, $2, $3, $3, now() + interval '1 day', now() + interval '1 day 30 minutes')`, orgA, helped, dave); err != nil {
		t.Fatal(err)
	}
	if got := callerEarns(); got != float64(75) {
		t.Fatalf("the caller earns once for the helped lead, however many Transfers: %v", got)
	}
	_, all = e.call(alice, orgA, "GET", "/api/v1/commissions", nil)
	for _, it := range all["items"].([]any) {
		if m := it.(map[string]any); m["lead_id"] == helped && m["user_id"] == dave {
			t.Fatalf("the closer who booked during the caller's transfer is counted for the appointment too: %v", m)
		}
	}
	// Its won deal still gives the caller their split: the closer's own booking does not make them the caller too.
	helpedDeal := newID(t)
	e.want(e.op(alice, orgA, "deal.create", map[string]any{"id": helpedDeal, "lead_id": helped, "amount": 100000, "fee": 5000}), "applied")
	e.want(e.op(dave, orgA, "deal.update", map[string]any{"id": helpedDeal, "changes": map[string]any{"stage": "Closed won"}}), "applied")
	if got := callerEarns(); got != float64(175) {
		t.Fatalf("the caller earns 20%% of the 500 deal commission on the helped lead: %v", got)
	}
}
