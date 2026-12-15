package main

import (
	"sync"
	"testing"
)

// A dangerous action waits for another founder: never the person who asked, never a system admin. Approving runs it once, as the person
// who asked, and only while they are still staff.
func TestDangerousActionsWaitForAnotherFounder(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder", "admin@example.com": "system_admin", "admin2@example.com": "system_admin"})
	w.confirmed("new@example.com")
	w.confirmed("new2@example.com")
	// The cofounder asks and the owner decides: the owner's own requests never wait (TestTheOwnerDoesNotWait).
	owner, co, admin, admin2 := token["co@example.com"], token["owner@example.com"], token["admin@example.com"], token["admin2@example.com"]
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

	asked := ask(owner, "new@example.com")
	id := asked.str("approval_id")
	if again := ask(owner, "new@example.com"); again.str("approval_id") != id {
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
			w.call("POST", "/v1/admin/staff", map[string]any{"email": "new3@example.com", "role": "system_admin"}, owner)
		}()
	}
	wg.Wait()
	if n := w.count("SELECT count(*) FROM staff_approvals WHERE summary = 'Make new3@example.com a system admin' AND decided_at IS NULL"); n != 1 {
		t.Errorf("the same request asked at once was kept %d times", n)
	}
	// An ordinary role is given at once.
	if a := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new2@example.com", "role": "tester"}, owner); a.status != 200 {
		t.Errorf("a tester waits: %d %v", a.status, a.body)
	}
	if a := decide(owner, id, "approve"); a.status != 403 {
		t.Errorf("the person who asked approved it: %d", a.status)
	}
	if a := decide(admin, id, "approve"); a.status != 403 {
		t.Errorf("a system admin approved it: %d", a.status)
	}
	if a := decide(admin, id, "refuse"); a.status != 403 {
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
	if w.count("SELECT count(*) FROM access_log WHERE action='staff.approval_asked' AND actor_id=$1 AND detail->>'what'='Make new@example.com a system admin'", w.idOf("co@example.com")) != 1 ||
		w.count("SELECT count(*) FROM access_log WHERE action='staff.approval_approved' AND actor_id=$1", w.idOf("owner@example.com")) != 1 ||
		w.count("SELECT count(*) FROM access_log WHERE action='staff.role_set' AND actor_id=$1 AND detail->>'role'='system_admin'", w.idOf("co@example.com")) != 1 {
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
	if a := w.call("PUT", "/v1/admin/workspaces/"+mgmtOrg+"/paused", map[string]any{"on": true}, owner); a.status != 202 {
		t.Errorf("pausing: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/workspaces/"+mgmtOrg+"/paused", map[string]any{"on": false}, owner); a.status != 200 {
		t.Errorf("ending a pause: %d %v", a.status, a.body)
	}
	// So does giving a membership.
	if a := w.call("POST", "/v1/admin/memberships", map[string]any{"user_id": w.idOf("new2@example.com"), "plan": "solo", "payment": "free"}, owner); a.status != 202 {
		t.Errorf("a membership: %d %v", a.status, a.body)
	} else if b := decide(co, a.str("approval_id"), "approve"); b.status != 200 || w.count("SELECT count(*) FROM workspace_memberships") != 1 {
		t.Errorf("approving it: %d %v", b.status, b.body)
	}
}

// With no other founder there is nobody to ask: the only founder's own request runs at once; a system admin's still waits for them.
// The owner (the original founder) is the last word: their own requests run at once, and they decide any that wait, their own too.
func TestTheOwnerDoesNotWait(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder"})
	w.confirmed("new@example.com")
	w.confirmed("new2@example.com")
	roleOf := func(email string) string {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return fake.platform[w.idOf(email)]
	}
	if a := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new@example.com", "role": "system_admin"}, token["owner@example.com"]); a.status != 200 || roleOf("new@example.com") != "system_admin" {
		t.Errorf("the owner waits: %d %v", a.status, a.body)
	}
	// One kept before this rule, waiting for someone else: the owner may approve it.
	id := "kept-before"
	w.exec("INSERT INTO staff_approvals (id, action, payload, summary, asked_by, asked_at) VALUES ($1, 'system_admin', $2::jsonb, 'Make new2 a system admin', $3, $4)",
		id, `{"email":"new2@example.com","role":"system_admin"}`, w.idOf("owner@example.com"), now())
	if a := w.call("GET", "/v1/admin/approvals", nil, token["owner@example.com"]); a.body["approvals"].([]any)[0].(map[string]any)["can_approve"] != true {
		t.Errorf("the owner may not approve their own: %v", a.body)
	}
	if a := w.call("POST", "/v1/admin/approvals/"+id+"/approve", nil, token["owner@example.com"]); a.status != 200 || roleOf("new2@example.com") != "system_admin" {
		t.Errorf("approving their own: %d %v", a.status, a.body)
	}
	// A cofounder still waits, and still cannot approve their own.
	asked := w.call("POST", "/v1/admin/staff", map[string]any{"email": "new@example.com", "role": "support"}, token["co@example.com"])
	if asked.status != 200 {
		t.Fatalf("an ordinary role: %d", asked.status)
	}
	w.confirmed("new3@example.com")
	asked = w.call("POST", "/v1/admin/staff", map[string]any{"email": "new3@example.com", "role": "system_admin"}, token["co@example.com"])
	if asked.status != 202 {
		t.Fatalf("a cofounder does not wait: %d", asked.status)
	}
	if a := w.call("POST", "/v1/admin/approvals/"+asked.str("approval_id")+"/approve", nil, token["co@example.com"]); a.status != 403 {
		t.Errorf("a cofounder approved their own: %d", a.status)
	}
}

func TestTheOnlyFounderDoesNotWait(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "admin@example.com": "system_admin"})
	w.confirmed("new@example.com")
	body := map[string]any{"email": "new@example.com", "role": "system_admin"}
	if a := w.call("POST", "/v1/admin/staff", body, token["admin@example.com"]); a.status != 202 {
		t.Errorf("a system admin does not wait: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/admin/staff", body, token["owner@example.com"]); a.status != 200 {
		t.Errorf("the only founder waits: %d %v", a.status, a.body)
	}
}
