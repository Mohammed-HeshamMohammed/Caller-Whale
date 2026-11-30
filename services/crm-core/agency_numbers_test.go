package crm

import (
	"context"
	"testing"
)

// Staff see one agency's call counts and minutes, and only that agency's; nobody else does.
func TestStaffSeeAnAgencysNumbers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	staffer, tester := newID(t), newID(t)
	e.rules.people_[staffer] = peopleReply{UserID: staffer, PlatformRole: "viewer"}
	e.rules.people_[tester] = peopleReply{UserID: tester, PlatformRole: "tester"}
	path := "/api/v1/platform/agencies/" + orgA + "/numbers"

	e.call(alice, "", "GET", "/api/v1/me", nil) // opens the agency's row
	var lead string
	if err := e.admin.QueryRow(context.Background(), `INSERT INTO crm.leads (org_id, name) VALUES ($1, 'Lead') RETURNING id::text`, orgA).Scan(&lead); err != nil {
		t.Fatal(err)
	}
	before := func() map[string]any {
		status, out := e.call(staffer, "", "GET", path, nil)
		if status != 200 {
			t.Fatalf("staff: %d %v", status, out)
		}
		return out
	}()
	for _, details := range []string{`{"talk_seconds": 90}`, `{"talk_seconds": "soon"}`, `{}`} {
		if _, err := e.admin.Exec(context.Background(), `INSERT INTO crm.call_events (org_id, lead_id, agent_id, outcome, meaning, occurred_at, details)
			VALUES ($1, $2, $3, 'Reached', 'reached', now() - interval '1 hour', $4::jsonb)`, orgA, lead, alice, details); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.admin.Exec(context.Background(), `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at, details)
		VALUES ($1, $2, 'Reached', 'reached', now() - interval '40 days', '{"talk_seconds": 6000}')`, orgA, lead); err != nil {
		t.Fatal(err)
	}
	after := before
	if status, out := e.call(staffer, "", "GET", path, nil); status == 200 {
		after = out
	}
	if after["calls"].(float64)-before["calls"].(float64) != 3 || after["minutes"].(float64)-before["minutes"].(float64) != 2 {
		t.Errorf("three calls, a minute and a half of talk: %v, then %v", before, after)
	}
	if _, out := e.call(staffer, "", "GET", "/api/v1/platform/agencies/"+orgB+"/numbers", nil); out["minutes"] != float64(0) {
		t.Errorf("another agency: %v", out)
	}
	for who, id := range map[string]string{"the agency's owner": alice, "a tester": tester} {
		if status, _ := e.call(id, "", "GET", path, nil); status != 403 {
			t.Errorf("%s: %d", who, status)
		}
	}
	if status, _ := e.call(staffer, "", "GET", "/api/v1/platform/agencies/x/numbers", nil); status != 400 {
		t.Errorf("not an id: %d", status)
	}
	// A viewer reads; they never change the shared do-not-call database.
	if status, _ := e.call(staffer, "", "POST", "/api/v1/platform/do-not-call/"+orgA+"/confirm", nil); status != 403 {
		t.Errorf("a viewer confirms a number: %d", status)
	}
}
