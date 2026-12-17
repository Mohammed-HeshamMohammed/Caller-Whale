package crm

import (
	"context"
	"testing"
)

// A number that wants no calls from anyone is marked on the leads other agencies already hold, which stay in their lists; staff read the
// whole database and add to it.
func TestTheSharedDoNotCallList(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	lead := func(user, org, phone string) string {
		id := newID(t)
		e.want(e.op(user, org, "lead.create", map[string]any{"id": id, "name": "Lead " + phone, "phone": phone}), "applied")
		return id
	}
	dnc := func(id string) (v bool) {
		if err := e.admin.QueryRow(ctx, `SELECT do_not_call FROM crm.leads WHERE id = $1 AND deleted_at IS NULL`, id).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return
	}
	spread := func() {
		if err := e.s.spreadBlocks(ctx); err != nil {
			t.Fatal(err)
		}
	}
	theirs, added := lead(carol, orgB, "(512) 555-0111"), lead(carol, orgB, "512-555-0112")
	mine := lead(bob, orgA, "512-555-0111")
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": mine, "outcome": "Do not call", "dnc_kind": "anyone"}), "applied")
	spread()
	if !dnc(theirs) || dnc(added) {
		t.Fatalf("after one agency's mark, the other's lead: %v, the unmarked one: %v", dnc(theirs), dnc(added))
	}

	staffer := newID(t)
	e.rules.people_[staffer] = peopleReply{UserID: staffer, PlatformRole: "support"}
	add := map[string]any{"numbers": []string{"+1 512 555 0112", "5125550112", "512-555-0111", "12345"}, "kind": "complainer", "note": "From a complaint we checked"}
	if status, _ := e.call(alice, "", "POST", "/api/v1/platform/do-not-call/numbers", add); status != 403 {
		t.Fatalf("an agency owner adds to the database: %d", status)
	}
	status, out := e.call(staffer, "", "POST", "/api/v1/platform/do-not-call/numbers", add)
	if status != 200 || out["added"] != float64(1) || out["already"] != float64(1) || out["invalid"] != float64(1) {
		t.Fatalf("staff add: %d %v", status, out)
	}
	spread()
	if !dnc(added) {
		t.Fatal("a number staff added is not marked on the agency's lead")
	}
	if status, _ := e.call(alice, "", "GET", "/api/v1/platform/do-not-call/numbers", nil); status != 403 {
		t.Fatalf("an agency owner reads every number: %d", status)
	}
	status, out = e.call(staffer, "", "GET", "/api/v1/platform/do-not-call/numbers?q=0112", nil)
	found, _ := out["numbers"].([]any)
	if status != 200 || len(found) != 1 || out["next"] != "" || found[0].(map[string]any)["confirmed_how"] != "staff" {
		t.Fatalf("staff search: %d %v", status, out)
	}
}
