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
}
