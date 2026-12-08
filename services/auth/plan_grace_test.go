package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// graceAuthz stands in for authorization: the agencies, their members and their plan stage.
type graceAuthz struct {
	mu       sync.Mutex
	agencies []map[string]any
	members  map[string][]map[string]any
	stage    map[string]map[string]any
}

func (f *graceAuthz) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/") // v1 orgs {org} members|plan-stage
	w.Header().Set("Content-Type", "application/json")
	switch {
	case len(parts) == 2:
		_ = json.NewEncoder(w).Encode(map[string]any{"agencies": f.agencies})
	case len(parts) == 4 && parts[3] == "members":
		_ = json.NewEncoder(w).Encode(map[string]any{"members": f.members[parts[2]]})
	case len(parts) == 4 && parts[3] == "plan-stage":
		_ = json.NewEncoder(w).Encode(f.stage[parts[2]])
	default:
		http.NotFound(w, r)
	}
}

// Only the owner and admins of an agency in its grace period get the email, once a day, with a line in their notification list.
func TestTheOwnerAndAdminsGetOneGraceEmailADay(t *testing.T) {
	fake := &graceAuthz{members: map[string][]map[string]any{}, stage: map[string]map[string]any{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	w.withMail()
	for _, e := range []string{"owner@example.com", "admin@example.com", "caller@example.com", "away@example.com", "paid@example.com"} {
		w.confirmed(e)
	}
	owner, admin, caller, away, paid := w.idOf("owner@example.com"), w.idOf("admin@example.com"), w.idOf("caller@example.com"), w.idOf("away@example.com"), w.idOf("paid@example.com")
	since := now() - 2*86_400 - 60 // day 3 of grace
	suspended := now()
	fake.agencies = []map[string]any{
		{"org_id": "org-late", "owner_id": owner, "name": "Acme", "unpaid_since": since},
		{"org_id": "org-paid", "owner_id": paid, "name": "Paid Co"},
		{"org_id": "org-ro", "owner_id": paid, "name": "Read Only Co", "unpaid_since": now() - 10*86_400},
	}
	fake.members["org-late"] = []map[string]any{
		{"user_id": owner, "roles": []string{"owner"}},
		{"user_id": admin, "roles": []string{"admin"}},
		{"user_id": caller, "roles": []string{"caller"}},
		{"user_id": away, "roles": []string{"admin"}, "suspended_at": suspended},
	}
	fake.stage["org-late"] = map[string]any{"stage": "grace", "grace_ends": since + 7*86_400}
	fake.stage["org-ro"] = map[string]any{"stage": "read_only", "grace_ends": now() - 3*86_400}
	ctx := context.Background()

	w.s.planGraceEmails(ctx)
	w.mail.mu.Lock()
	to, templates, data, notices := append([]string{}, w.mail.tplTo...), append([]string{}, w.mail.templates...), w.mail.data, w.mail.notices
	w.mail.mu.Unlock()
	if len(to) != 2 || !strings.Contains(strings.Join(to, ","), "owner@example.com") || !strings.Contains(strings.Join(to, ","), "admin@example.com") {
		t.Fatalf("the grace email went to %v, want the owner and the admin only", to)
	}
	if templates[0] != "plan_grace" || !strings.Contains(data[0]["title"].(string), "Acme") || !strings.Contains(data[0]["message"].(string), "in 5 days") {
		t.Fatalf("the email: %s %v", templates[0], data[0])
	}
	if len(notices) != 1 || notices[0]["org_id"] != "org-late" || notices[0]["category"] != "work" || len(notices[0]["user_ids"].([]string)) != 2 {
		t.Fatalf("the notification list line: %v", notices)
	}

	// The next hour, the same day: nothing more.
	w.s.planGraceEmails(ctx)
	w.mail.mu.Lock()
	again := len(w.mail.tplTo)
	w.mail.mu.Unlock()
	if again != 2 {
		t.Fatalf("the same day sent %d emails in all, want 2", again)
	}
	if w.count("SELECT count(*) FROM plan_grace_emails WHERE org_id = 'org-late' AND day = 3") != 2 {
		t.Fatal("day 3 is not recorded as sent to two people")
	}

	// A notification service that takes nothing leaves the day to be tried again.
	if _, err := w.s.db.Exec(ctx, "DELETE FROM plan_grace_emails"); err != nil {
		t.Fatal(err)
	}
	w.mail.mu.Lock()
	w.mail.fail = true
	w.mail.mu.Unlock()
	w.s.planGraceEmails(ctx)
	if w.count("SELECT count(*) FROM plan_grace_emails") != 0 {
		t.Fatal("a day nothing was sent is marked as sent")
	}

	// Only the owner's email fails: the admin's goes, and the next hour only the owner is tried again.
	w.mail.mu.Lock()
	w.mail.fail, w.mail.failTo, w.mail.tplTo = false, "owner@example.com", nil
	w.mail.mu.Unlock()
	w.s.planGraceEmails(ctx)
	w.mail.mu.Lock()
	w.mail.failTo = ""
	w.mail.mu.Unlock()
	w.s.planGraceEmails(ctx)
	w.s.planGraceEmails(ctx)
	w.mail.mu.Lock()
	got := strings.Join(w.mail.tplTo, ",")
	w.mail.mu.Unlock()
	if got != "admin@example.com,owner@example.com" {
		t.Fatalf("after the owner's email failed once, the emails went to %s", got)
	}
}
