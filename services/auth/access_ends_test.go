package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A tester's role can be set to end on a date: two days before, a reminder is marked sent; on the day the role is taken away by
// itself and the access history says so.
func TestStaffAccessEndsOnItsDate(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	w.confirmed("tester@example.com")
	tester := w.idOf("tester@example.com")
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.platform[tester] = "tester"
	fake.mu.Unlock()
	ctx := context.Background()

	if a := w.call("PUT", "/v1/admin/access-ends/"+tester, map[string]any{"days": 400}, owner); a.status != 400 {
		t.Fatalf("more than a year: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/access-ends/"+w.idOf("owner@example.com"), map[string]any{"days": 7}, owner); a.status != 400 {
		t.Fatalf("the owner's role does not end: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/access-ends/"+tester, map[string]any{"days": 7}, owner); a.status != 200 {
		t.Fatalf("set the end: %d %v", a.status, a.body)
	}
	if w.count("SELECT count(*) FROM access_log WHERE action='access.end_set' AND target_id=$1", tester) != 1 {
		t.Fatal("setting the end is not in the history")
	}

	// Two days before: the reminder.
	if _, err := w.s.db.Exec(ctx, "UPDATE access_ends SET ends_at=$1 WHERE user_id=$2", now()+3600, tester); err != nil {
		t.Fatal(err)
	}
	w.s.remindAccessEnds(ctx)
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1 AND reminded_at IS NOT NULL", tester) != 1 {
		t.Fatal("no reminder two days before")
	}

	// On the day: the role is gone, by itself.
	if _, err := w.s.db.Exec(ctx, "UPDATE access_ends SET ends_at=$1 WHERE user_id=$2", now()-1, tester); err != nil {
		t.Fatal(err)
	}
	w.s.endDueAccess(ctx)
	fake.mu.Lock()
	role := fake.platform[tester]
	fake.mu.Unlock()
	if role != "" {
		t.Fatalf("the tester role is still there: %q", role)
	}
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1 AND ended_at IS NOT NULL", tester) != 1 || w.count("SELECT count(*) FROM access_log WHERE action='access.ended' AND target_id=$1", tester) != 1 {
		t.Fatal("the end is not recorded")
	}

	// Clearing an end keeps the access with no end.
	fake.mu.Lock()
	fake.platform[tester] = "tester"
	fake.mu.Unlock()
	if a := w.call("PUT", "/v1/admin/access-ends/"+tester, map[string]any{"days": 30}, owner); a.status != 200 {
		t.Fatalf("set again: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/access-ends/"+tester, map[string]any{}, owner); a.status != 200 {
		t.Fatalf("clear: %d %v", a.status, a.body)
	}
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1", tester) != 0 {
		t.Fatal("the end was not cleared")
	}

	// Set by a cofounder who can no longer remove it: it still happens, as Caller Whale's owner, and the history says who set it.
	w.stepped("cofounder@example.com")
	cofounder := w.idOf("cofounder@example.com")
	fake.mu.Lock()
	fake.platform[cofounder] = "cofounder"
	fake.refuse = map[string]bool{cofounder: true}
	fake.mu.Unlock()
	if _, err := w.s.db.Exec(ctx, "INSERT INTO access_ends (scope, org_id, user_id, ends_at, set_by, set_at) VALUES ('platform', '', $1, $2, $3, $4)", tester, now()-1, cofounder, now()-3600); err != nil {
		t.Fatal(err)
	}
	w.s.endDueAccess(ctx)
	fake.mu.Lock()
	role = fake.platform[tester]
	fake.mu.Unlock()
	if role != "" {
		t.Fatalf("an end whose setter lost the role did not happen: %q", role)
	}
	if w.count("SELECT count(*) FROM access_log WHERE action='access.ended' AND target_id=$1 AND actor_id=$2 AND detail->>'set_by'=$3", tester, w.idOf("owner@example.com"), cofounder) != 1 {
		t.Fatal("the history does not say the owner ended it for its setter")
	}

	// An end left from an earlier place is cleared when an invitation without one gives the access again.
	backToken := w.confirmed("back@example.com").access()
	back := w.idOf("back@example.com")
	if _, err := w.s.db.Exec(ctx, "INSERT INTO access_ends (scope, org_id, user_id, ends_at, set_by, set_at) VALUES ('platform', '', $1, $2, $3, $4)", back, now()+3600, cofounder, now()-86400); err != nil {
		t.Fatal(err)
	}
	sent := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "back@example.com", "role": "tester"}, owner)
	if a := w.call("POST", "/v1/me/invitations/"+sent.str("id")+"/accept", nil, backToken); a.status != 200 {
		t.Fatalf("accept: %d %v", a.status, a.body)
	}
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1", back) != 0 {
		t.Fatal("an earlier end would take the new access away")
	}

	// An invitation that gives nothing new leaves the end set on the access they have (CRM-45 review): it was sent before they got
	// the role another way, and accepting it is not a way for whoever sent it to clear an end they could not clear.
	lateToken := w.confirmed("late@example.com").access()
	late := w.idOf("late@example.com")
	early := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "late@example.com", "role": "tester"}, owner)
	if early.status != 201 {
		t.Fatalf("invite: %d %v", early.status, early.body)
	}
	fake.mu.Lock()
	fake.platform[late] = "tester"
	fake.mu.Unlock()
	if a := w.call("PUT", "/v1/admin/access-ends/"+late, map[string]any{"days": 7}, owner); a.status != 200 {
		t.Fatalf("set an end: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/me/invitations/"+early.str("id")+"/accept", nil, lateToken); a.status != 200 {
		t.Fatalf("accept: %d %v", a.status, a.body)
	}
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1 AND ends_at > $2", late, now()+6*86400) != 1 {
		t.Fatal("accepting an invitation for access they already have cleared its end")
	}
	// But an invitation with days of its own still starts them where no end is set: an earlier try gave the access and then failed.
	retryToken := w.confirmed("retry@example.com").access()
	retry := w.idOf("retry@example.com")
	timed := w.call("POST", "/v1/admin/invitations", map[string]any{"email": "retry@example.com", "role": "tester", "access_days": 5}, owner)
	if timed.status != 201 {
		t.Fatalf("invite for five days: %d %v", timed.status, timed.body)
	}
	fake.mu.Lock()
	fake.platform[retry] = "tester"
	fake.mu.Unlock()
	if a := w.call("POST", "/v1/me/invitations/"+timed.str("id")+"/accept", nil, retryToken); a.status != 200 {
		t.Fatalf("accept the retried invitation: %d %v", a.status, a.body)
	}
	if w.count("SELECT count(*) FROM access_ends WHERE user_id=$1 AND ends_at BETWEEN $2 AND $3", retry, now()+4*86400, now()+6*86400) != 1 {
		t.Fatal("a retried acceptance left the access without the invitation's end")
	}
}
