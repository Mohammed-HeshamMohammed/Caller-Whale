package main

import (
	"sync"
	"testing"
)

// What a system admin asks for waits for a founder: never the person who asked, never another system admin. Approving runs it once, as
// the person who asked, and only while they are still staff.
func TestWhatASystemAdminAsksForWaitsForAFounder(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder", "admin@example.com": "system_admin", "admin2@example.com": "system_admin"})
	w.confirmed("new@example.com")
	w.confirmed("new2@example.com")
	owner, co, admin, admin2 := token["owner@example.com"], token["co@example.com"], token["admin@example.com"], token["admin2@example.com"]
	roleOf := func(email string) string {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return fake.platform[w.idOf(email)]
	}
	ask := func(tok, email string) answer {
		t.Helper()
		a := w.call("POST", "/v1/admin/staff", map[string]any{"email": email, "role": "system_admin"}, tok)
		if a.status != 202 || a.str("approval_id") == "" {
			t.Fatalf("asking: %d %v", a.status, a.body)
		}
		return a
	}
	decide := func(tok, id, decision string) answer {
		return w.call("POST", "/v1/admin/approvals/"+id+"/"+decision, nil, tok)
	}

	asked := ask(admin, "new@example.com")
	id := asked.str("approval_id")
	if again := ask(admin, "new@example.com"); again.str("approval_id") != id {
		t.Error("asking twice for the same thing makes two requests")
	}
	if roleOf("new@example.com") != "" {
		t.Fatal("the role was given before anyone approved it")
	}
	// Asked several times at once (a double click), it is still one request, so it cannot be approved and run twice (CRM-46 review).
	w.confirmed("new3@example.com")
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.call("POST", "/v1/admin/staff", map[string]any{"email": "new3@example.com", "role": "system_admin"}, admin)
		}()
	}
	wg.Wait()
	if n := w.count("SELECT count(*) FROM staff_approvals WHERE summary = 'Make new3@example.com a system admin' AND decided_at IS NULL"); n != 1 {
		t.Errorf("the same request asked at once was kept %d times", n)
	}
	// An ordinary role is given at once.
	if a := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new2@example.com", "role": "tester"}, admin); a.status != 200 {
		t.Errorf("a tester waits: %d %v", a.status, a.body)
	}
	if a := decide(admin, id, "approve"); a.status != 403 {
		t.Errorf("the person who asked approved it: %d", a.status)
	}
	if a := decide(admin2, id, "approve"); a.status != 403 {
		t.Errorf("another system admin approved it: %d", a.status)
	}
	if a := decide(admin2, id, "refuse"); a.status != 403 {
		t.Errorf("a system admin refused someone else's: %d", a.status)
	}
	listed := w.call("GET", "/v1/admin/approvals", nil, co)
	// Found by its id: the newest comes first, and which of the two that is depends on whether a second passed between them.
	var first map[string]any
	for _, waiting := range listed.body["approvals"].([]any) {
		if w := waiting.(map[string]any); w["id"] == id {
			first = w
		}
	}
	if listed.status != 200 || first["id"] != id || first["can_approve"] != true || first["summary"] != "Make new@example.com a system admin" {
		t.Fatalf("what waits for the cofounder: %d %v", listed.status, listed.body)
	}
	if a := decide(co, id, "approve"); a.status != 200 || roleOf("new@example.com") != "system_admin" {
		t.Fatalf("the cofounder approves: %d %v, role %q", a.status, a.body, roleOf("new@example.com"))
	}
	if a := decide(co, id, "approve"); a.status != 404 {
		t.Errorf("approved twice: %d", a.status)
	}
	// Both steps are in the history, and the action itself is the asker's.
	if w.count("SELECT count(*) FROM access_log WHERE action='staff.approval_asked' AND actor_id=$1 AND detail->>'what'='Make new@example.com a system admin'", w.idOf("admin@example.com")) != 1 ||
		w.count("SELECT count(*) FROM access_log WHERE action='staff.approval_approved' AND actor_id=$1", w.idOf("co@example.com")) != 1 ||
		w.count("SELECT count(*) FROM access_log WHERE action='staff.role_set' AND actor_id=$1 AND detail->>'role'='system_admin'", w.idOf("admin@example.com")) != 1 {
		t.Error("the history does not have both steps and the action")
	}

	// Refused: nothing happens. The person who asked may take it back themself.
	refused := ask(admin, "new2@example.com").str("approval_id")
	if a := decide(owner, refused, "refuse"); a.status != 200 || roleOf("new2@example.com") != "tester" {
		t.Errorf("refuse: %d, role %q", a.status, roleOf("new2@example.com"))
	}
	if a := decide(admin, ask(admin, "new2@example.com").str("approval_id"), "refuse"); a.status != 200 {
		t.Errorf("taking it back: %d", a.status)
	}

	// The person who asked is no longer staff, or it lapsed: it cannot be approved.
	stale := ask(admin2, "new2@example.com").str("approval_id")
	fake.mu.Lock()
	fake.platform[w.idOf("admin2@example.com")] = ""
	fake.mu.Unlock()
	if a := decide(owner, stale, "approve"); a.status != 409 || roleOf("new2@example.com") != "tester" {
		t.Errorf("approved for someone who left: %d, role %q", a.status, roleOf("new2@example.com"))
	}
	old := ask(admin, "new2@example.com").str("approval_id")
	w.exec("UPDATE staff_approvals SET asked_at = asked_at - 8 * 86400 WHERE id = $1", old)
	if a := decide(owner, old, "approve"); a.status != 404 {
		t.Errorf("a lapsed request was approved: %d", a.status)
	}

	// Pausing an agency waits; ending a pause does not.
	if a := w.call("PUT", "/v1/admin/workspaces/"+mgmtOrg+"/paused", map[string]any{"on": true}, admin); a.status != 202 {
		t.Errorf("pausing: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/workspaces/"+mgmtOrg+"/paused", map[string]any{"on": false}, admin); a.status != 200 {
		t.Errorf("ending a pause: %d %v", a.status, a.body)
	}
	// Only a founder gives a membership, so a system admin cannot even ask.
	if a := w.call("POST", "/v1/admin/memberships", map[string]any{"user_id": w.idOf("new2@example.com"), "plan": "solo", "payment": "free"}, admin); a.status != 403 {
		t.Errorf("a system admin gave a membership: %d %v", a.status, a.body)
	}
}

// The owner and the cofounder never wait (D438): what they ask for runs at once, and either decides anything that waits, a request of
// their own kept from before this rule included. Nobody else looks at it, so it needs a second step done just now.
func TestTheFoundersDoNotWait(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder"})
	roleOf := func(email string) string {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return fake.platform[w.idOf(email)]
	}
	pause := func(on bool, tok string) answer {
		return w.call("PUT", "/v1/admin/workspaces/"+mgmtOrg+"/paused", map[string]any{"on": on}, tok)
	}
	for who, tok := range token {
		w.confirmed("new-" + who)
		w.confirmed("kept-" + who)
		w.confirmed("plan-" + who)
		if a := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new-" + who, "role": "system_admin"}, tok); a.status != 200 || roleOf("new-"+who) != "system_admin" {
			t.Errorf("%s waits to make a system admin: %d %v", who, a.status, a.body)
		}
		if a := w.call("POST", "/v1/admin/memberships", map[string]any{"user_id": w.idOf("plan-" + who), "plan": "solo", "payment": "free"}, tok); a.status != 200 {
			t.Errorf("%s waits to give a membership: %d %v", who, a.status, a.body)
		}
		if a := pause(true, tok); a.status != 200 {
			t.Errorf("%s waits to pause: %d %v", who, a.status, a.body)
		}
		id := "kept-" + who
		w.exec("INSERT INTO staff_approvals (id, action, payload, summary, asked_by, asked_at) VALUES ($1, 'system_admin', $2::jsonb, 'Kept from before', $3, $4)",
			id, `{"email":"kept-`+who+`","role":"system_admin"}`, w.idOf(who), now())
		if a := w.call("GET", "/v1/admin/approvals", nil, tok); a.body["approvals"].([]any)[0].(map[string]any)["can_approve"] != true {
			t.Errorf("%s may not approve their own: %v", who, a.body)
		}
		if a := w.call("POST", "/v1/admin/approvals/"+id+"/approve", nil, tok); a.status != 200 || roleOf("kept-"+who) != "system_admin" {
			t.Errorf("%s approving their own: %d %v", who, a.status, a.body)
		}
	}
	if n := w.count("SELECT count(*) FROM staff_approvals WHERE id NOT LIKE 'kept-%'"); n != 0 {
		t.Errorf("%d requests were kept for the founders", n)
	}

	// A second step from a while ago is not enough for any of them, and nothing happens.
	account := w.stepped("later@example.com")
	fake.mu.Lock()
	fake.platform[w.idOf("later@example.com")] = "cofounder"
	fake.mu.Unlock()
	w.exec("UPDATE sessions SET mfa_at = mfa_at - 600, created_at = created_at - 600 WHERE user_id = $1", w.idOf("later@example.com"))
	old := w.call("POST", "/v1/sessions/refresh", map[string]any{"refresh_token": account.refresh()}, "").access()
	for name, a := range map[string]answer{
		"pausing":        pause(true, old),
		"a system admin": w.call("POST", "/v1/admin/staff", map[string]any{"email": "plan-co@example.com", "role": "system_admin"}, old),
		"a membership":   w.call("POST", "/v1/admin/memberships", map[string]any{"user_id": w.idOf("plan-co@example.com"), "plan": "solo", "payment": "free"}, old),
	} {
		if a.status != 403 || a.str("code") != "step_up_required" {
			t.Errorf("%s with an old second step: %d %v", name, a.status, a.body)
		}
	}
	// Ending a pause gives access back and needs no new code.
	if a := pause(false, old); a.status != 200 {
		t.Errorf("ending a pause: %d %v", a.status, a.body)
	}
}

// With no founder to ask, a system admin's request is refused, not kept forever.
func TestWithNoFounderNothingWaits(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"admin@example.com": "system_admin"})
	w.confirmed("new@example.com")
	if a := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new@example.com", "role": "system_admin"}, token["admin@example.com"]); a.status != 403 {
		t.Errorf("asked with nobody to ask: %d %v", a.status, a.body)
	}
}
