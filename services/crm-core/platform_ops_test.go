package crm

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Staff stop an agency's calls and texts and cap them: the dialer is refused from its next question. Support only reads; another agency
// is not touched; every change is kept with its reason.
func TestStaffLimitAnAgency(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.s.cfg.dialerToken = "dialer"
	ctx := context.Background()
	boss, helper := newID(t), newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.rules.people_[helper] = peopleReply{UserID: helper, PlatformRole: "support"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	e.call(carol, orgB, "GET", "/api/v1/me", nil)
	path := "/api/v1/platform/agencies/" + orgA + "/limits"
	var lead string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'Lead', '5125550177') RETURNING id::text`, orgA).Scan(&lead); err != nil {
		t.Fatal(err)
	}
	ask := func() map[string]any {
		t.Helper()
		tx, err := e.s.st.begin(ctx, scope{orgID: orgA})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		reply := map[string]any{"may_call": true, "block_reason": ""}
		if err := limitLead(ctx, tx, orgA, lead, reply); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	set := func(who string, body map[string]any) int {
		status, _ := e.call(who, "", "PUT", path, body)
		return status
	}
	if r := ask(); r["may_call"] != true || r["blocked_texts"] == true {
		t.Fatalf("nothing set: %v", r)
	}
	if set(helper, map[string]any{"calls_stopped": true, "why": "Complaints today"}) != 403 || set(alice, map[string]any{"calls_stopped": true, "why": "Complaints today"}) != 403 {
		t.Error("someone who may not stops an agency")
	}
	if set(boss, map[string]any{"calls_stopped": true}) != 400 {
		t.Error("a stop without a reason")
	}
	if set(boss, map[string]any{"calls_stopped": true, "texts_stopped": true, "why": "Complaints today"}) != 200 {
		t.Fatal("stopping")
	}
	if r := ask(); r["may_call"] != false || r["blocked_texts"] != true || !strings.Contains(r["reason"].(string), "stopped") {
		t.Errorf("stopped: %v", r)
	}
	if set(boss, map[string]any{"calls_per_lead": 2, "calls_at_once": 5, "why": "Sorted out with the owner"}) != 200 {
		t.Fatal("caps")
	}
	if r := ask(); r["may_call"] != true || r["calls_at_once"] != 5 {
		t.Errorf("open again: %v", r)
	}
	for range 2 {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at, phone) VALUES ($1, $2, 'No answer', 'no_answer', now(), '5125550177')`, orgA, lead); err != nil {
			t.Fatal(err)
		}
	}
	if r := ask(); r["may_call"] != false {
		t.Errorf("called more often than allowed: %v", r)
	}
	status, out := e.call(helper, "", "GET", path, nil)
	if changes, _ := out["changes"].([]any); status != 200 || len(changes) != 2 {
		t.Errorf("the history: %d %v", status, out)
	}

	// A traceback finds the calls in every agency, for those who may look.
	find := "/api/v1/platform/traceback?phone=512-555-0177&at=" + time.Now().UTC().Format(time.RFC3339)
	if status, out := e.call(boss, "", "GET", find, nil); status != 200 || len(out["calls"].([]any)) != 2 {
		t.Errorf("traceback: %d %v", status, out)
	}
	if status, _ := e.call(helper, "", "GET", find, nil); status != 403 {
		t.Errorf("support searches every agency: %d", status)
	}
	if _, out := e.call(boss, "", "GET", "/api/v1/platform/traceback?phone=5125550177&at="+time.Now().UTC().Add(-72*time.Hour).Format(time.RFC3339), nil); len(out["calls"].([]any)) != 0 {
		t.Errorf("another day: %v", out)
	}

	// Under a legal hold no lead is deleted, whatever asks; lifting it lets go. Another agency is not held.
	if set(boss, map[string]any{"legal_hold": true, "why": "Smith v. Blue Door"}) != 200 {
		t.Fatal("hold")
	}
	remove := func(org string) error {
		tx, err := e.s.st.begin(ctx, scope{orgID: org})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		_, err = tx.Exec(ctx, `DELETE FROM leads`)
		return err
	}
	if err := remove(orgA); err == nil || !strings.Contains(err.Error(), "legal hold") {
		t.Errorf("a held lead was deleted: %v", err)
	}
	if err := remove(orgB); err != nil {
		t.Errorf("another agency is held: %v", err)
	}
	if set(boss, map[string]any{"why": "The case is over"}) != 200 {
		t.Fatal("lift")
	}
	if err := remove(orgA); err != nil {
		t.Errorf("still held: %v", err)
	}
}
