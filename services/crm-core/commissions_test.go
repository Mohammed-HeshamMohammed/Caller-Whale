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
	// What one person is paid is for them and for who runs the agency; colleagues see the roles' rules only.
	for who, want := range map[string]int{alice: 2, dave: 2, bob: 1} {
		if _, out := e.call(who, orgA, "GET", "/api/v1/commissions/settings", nil); len(out["rules"].([]any)) != want {
			t.Fatalf("%s sees %v", who, out["rules"])
		}
	}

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

// CRM-08 review: each closer-booked appointment is paired with one Transfer, so a booking earns once and for one caller. A Transfer
// logged after the booking is not its caller, two callers' Transfers before one booking earn once, a separate booking by the caller
// still earns, two people who each booked as their own closer each earn, and the earning sits in the booking's period. The won-deal
// split goes to the same person, never to an older caller's appointment or an unrelated old Transfer.
func TestCommissionsPairEachBookingWithOneTransfer(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const dave, erin = "44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	closer := owner()
	closer.Roles = []string{"closer"}
	e.rules.grants[dave+"|"+orgA] = closer
	e.rules.grants[erin+"|"+orgA] = e.rules.grants[bob+"|"+orgA]
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"closer"}}}}
	e.rules.people_[erin] = peopleReply{UserID: erin, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"caller"}}}}
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}},
		{UserID: dave, Roles: []string{"closer"}}, {UserID: erin, Roles: []string{"caller"}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "PUT", "/api/v1/commissions/settings", map[string]any{"on": true, "split": 20})
	e.call(alice, orgA, "PUT", "/api/v1/commissions/rules", map[string]any{"role": "caller", "per_appointment": 25})
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/commissions/rules", map[string]any{"role": "closer", "per_appointment": 25, "deal_percent": 10}); status != 200 {
		t.Fatalf("closer rule: %d", status)
	}

	// Times are offsets from the start of this month, so every row is in this month's report unless a test says otherwise.
	newLead := func(phone string) string {
		lead := newID(t)
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Lead " + phone, "phone": phone}), "applied")
		return lead
	}
	transfer := func(lead, who, at string) {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, agent_id, outcome, meaning, occurred_at)
			VALUES ($1, $2, $3, 'Transfer', 'reached', date_trunc('month', now()) + $4::interval)`, orgA, lead, who, at); err != nil {
			t.Fatal(err)
		}
	}
	book := func(lead, closerID, bookedBy, at string) {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at, created_at)
			VALUES ($1, $2, $3, $4, now() + interval '2 days', now() + interval '2 days 30 minutes', date_trunc('month', now()) + $5::interval)`,
			orgA, lead, closerID, bookedBy, at); err != nil {
			t.Fatal(err)
		}
	}
	earnings := func(lead string) map[string]float64 {
		_, all := e.call(alice, orgA, "GET", "/api/v1/commissions", nil)
		got := map[string]float64{}
		items, _ := all["items"].([]any)
		for _, it := range items {
			if m := it.(map[string]any); m["lead_id"] == lead && m["source"] != "deal" {
				got[m["user_id"].(string)] += m["amount"].(float64)
			}
		}
		return got
	}
	expect := func(what, lead string, want map[string]float64) {
		t.Helper()
		got := earnings(lead)
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", what, got, want)
		}
		for who, amount := range want {
			if got[who] != amount {
				t.Fatalf("%s: got %v, want %v", what, got, want)
			}
		}
	}

	// A Transfer logged after the closer booked alone is not that booking's caller: the closer keeps it, and the late Transfer
	// earns on its own.
	late := newLead("512-555-0601")
	book(late, dave, dave, "5 days")
	transfer(late, erin, "5 days 2 hours")
	expect("a Transfer after the booking", late, map[string]float64{dave: 25, erin: 25})

	// Two callers' Transfers before one closer booking: the booking earns once, for the latest caller.
	two := newLead("512-555-0602")
	transfer(two, bob, "6 days")
	transfer(two, erin, "6 days 1 hour")
	book(two, dave, dave, "6 days 2 hours")
	expect("two callers, one booking", two, map[string]float64{erin: 25})

	// The caller books one appointment and the closer books another within a day of the caller's Transfer: two bookings, both
	// the caller's.
	both := newLead("512-555-0603")
	transfer(both, bob, "7 days")
	book(both, dave, bob, "7 days 1 hour")
	book(both, dave, dave, "7 days 2 hours")
	expect("a caller's booking and a closer's booking", both, map[string]float64{bob: 50})

	// Two people each log a Transfer and book as their own closer: each booking is its booker's.
	paired := newLead("512-555-0604")
	transfer(paired, bob, "8 days")
	book(paired, bob, bob, "8 days 1 hour")
	transfer(paired, dave, "8 days 2 hours")
	book(paired, dave, dave, "8 days 3 hours")
	expect("two self-booked appointments", paired, map[string]float64{bob: 25, dave: 25})

	// A Transfer at the end of last month and the closer's booking at the start of this one: the caller earns once, in this month.
	boundary := newLead("512-555-0605")
	transfer(boundary, bob, "-2 hours")
	book(boundary, dave, dave, "1 hour")
	expect("a Transfer and its booking in two months", boundary, map[string]float64{bob: 25})

	// Won deals: an older caller-booked appointment and a newer closer-booked one after another caller's Transfer: the split goes to
	// the newer booking's caller.
	split := func(lead string) string {
		deal := newID(t)
		e.want(e.op(alice, orgA, "deal.create", map[string]any{"id": deal, "lead_id": lead, "amount": 100000, "fee": 5000}), "applied")
		e.want(e.op(dave, orgA, "deal.update", map[string]any{"id": deal, "changes": map[string]any{"stage": "Closed won"}}), "applied")
		var who *string
		if err := e.admin.QueryRow(ctx, `SELECT user_id::text FROM crm.deal_credits WHERE deal_id = $1 AND role = 'caller'`, deal).Scan(&who); err != nil && err.Error() != "no rows in result set" {
			t.Fatal(err)
		}
		if who == nil {
			return ""
		}
		return *who
	}
	newer := newLead("512-555-0606")
	book(newer, dave, bob, "9 days")
	transfer(newer, erin, "10 days")
	book(newer, dave, dave, "10 days 1 hour")
	if got := split(newer); got != erin {
		t.Fatalf("the split goes to the latest booking's caller: %q", got)
	}
	// An old Transfer and, much later, a booking the closer made alone: no caller shares the deal.
	alone := newLead("512-555-0607")
	transfer(alone, bob, "11 days")
	book(alone, dave, dave, "14 days")
	if got := split(alone); got != "" {
		t.Fatalf("an unrelated old Transfer takes the split: %q", got)
	}
}
