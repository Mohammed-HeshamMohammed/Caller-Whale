package crm

import (
	"context"
	"testing"
)

// Staff see how each agency works and which keys and hooks it has, and can switch one off; its owner is not asked first.
func TestStaffSeeActivityAndKeys(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	boss, helper := newID(t), newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.rules.people_[helper] = peopleReply{UserID: helper, PlatformRole: "support"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	e.call(carol, orgB, "GET", "/api/v1/me", nil)
	var lead string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name) VALUES ($1, 'Lead') RETURNING id::text`, orgA).Scan(&lead); err != nil {
		t.Fatal(err)
	}
	for _, days := range []int{1, 2, 40, 400} {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, agent_id, outcome, meaning, occurred_at) VALUES ($1, $2, $3, 'Reached', 'reached', now() - make_interval(days => $4))`, orgA, lead, alice, days); err != nil {
			t.Fatal(err)
		}
	}
	status, out := e.call(helper, "", "GET", "/api/v1/platform/activity", nil)
	list, _ := out["agencies"].([]any)
	if status != 200 || len(list) != 2 {
		t.Fatalf("activity: %d %v", status, out)
	}
	for _, row := range list {
		a := row.(map[string]any)
		if a["org_id"] == orgA && (a["calls"] != float64(2) || a["calls_before"] != float64(1) || a["callers"] != float64(1) || a["has_leads"] != true || a["first_call"] == nil) {
			t.Errorf("the agency that calls: %v", a)
		}
		if a["org_id"] == orgB && (a["calls"] != float64(0) || a["has_leads"] != false || a["first_call"] != nil) {
			t.Errorf("the one that does not: %v", a)
		}
	}
	if status, _ := e.call(alice, "", "GET", "/api/v1/platform/activity", nil); status != 403 {
		t.Errorf("an agency owner reads it: %d", status)
	}

	var key, hook string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.api_keys (org_id, name, key_hash, scopes, created_by) VALUES ($1, 'Zap', 'hash', '{leads:add}', $2) RETURNING id::text`, orgA, alice).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.event_hooks (org_id, url, events, secret, created_by) VALUES ($1, 'https://hooks.example.com/private/path', '{lead.booked}', 'shh', $2) RETURNING id::text`, orgA, alice).Scan(&hook); err != nil {
		t.Fatal(err)
	}
	status, out = e.call(boss, "", "GET", "/api/v1/platform/keys", nil)
	keys, _ := out["keys"].([]any)
	hooks, _ := out["hooks"].([]any)
	if status != 200 || len(keys) != 1 || len(hooks) != 1 || hooks[0].(map[string]any)["host"] != "hooks.example.com" {
		t.Fatalf("keys and hooks: %d %v", status, out)
	}
	if status, _ := e.call(helper, "", "GET", "/api/v1/platform/keys", nil); status != 403 {
		t.Errorf("support reads the keys: %d", status)
	}
	off := func(who, org, what, id string) int {
		status, _ := e.call(who, "", "POST", "/api/v1/platform/agencies/"+org+"/"+what+"/"+id+"/off", map[string]any{"why": "It leaks leads"})
		return status
	}
	if off(helper, orgA, "keys", key) != 403 || off(boss, orgB, "keys", key) != 404 || off(boss, orgA, "leads", key) != 404 {
		t.Error("a key was switched off wrongly")
	}
	if off(boss, orgA, "keys", key) != 200 || off(boss, orgA, "keys", key) != 404 || off(boss, orgA, "hooks", hook) != 200 {
		t.Error("switching off")
	}
}
