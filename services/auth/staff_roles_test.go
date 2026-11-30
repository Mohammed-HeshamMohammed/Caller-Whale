package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// staffWorld is a sign-in service with an authz that knows these platform roles: email to role.
func staffWorld(t *testing.T, roles map[string]string) (*world, *mgmtAuthz, map[string]string) {
	t.Helper()
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	tokens := map[string]string{}
	for email, role := range roles {
		tokens[email] = w.stepped(email).access()
		fake.mu.Lock()
		fake.platform[w.idOf(email)] = role
		fake.mu.Unlock()
	}
	return w, fake, tokens
}

// Support works in the staff dashboard without managing it; a viewer reads it and changes nothing; a tester is not in it.
func TestSupportAndViewersInTheStaffDashboard(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support", "viewer@example.com": "viewer", "tester@example.com": "tester"})
	w.confirmed("new@example.com")
	const announce, incidents, staff = "/v1/admin/announcement", "/v1/admin/status/incidents", "/v1/admin/staff"
	incident := map[string]any{"components": []string{"calls"}, "severity": "degraded", "title": "Calls are slow"}
	for _, c := range []struct {
		who, method, path string
		body              any
		want              int
		code              string
	}{
		{"viewer@example.com", "GET", "/v1/admin/reset-requests", nil, 200, ""},
		{"viewer@example.com", "GET", "/v1/admin/members", nil, 503, ""}, // allowed in; this authz keeps no staff list
		{"viewer@example.com", "POST", incidents, incident, 403, "read_only"},
		{"viewer@example.com", "POST", staff, map[string]any{"email": "new@example.com", "role": "tester"}, 403, "read_only"},
		{"viewer@example.com", "GET", "/v1/admin/costs", nil, 403, "not_staff"},
		{"support@example.com", "GET", "/v1/admin/reset-requests", nil, 200, ""},
		{"support@example.com", "POST", incidents, incident, 200, ""},
		{"support@example.com", "POST", staff, map[string]any{"email": "new@example.com", "role": "tester"}, 403, "not_staff"},
		{"support@example.com", "PUT", announce, map[string]any{"tone": "info"}, 403, "not_staff"},
		{"support@example.com", "GET", "/v1/admin/costs", nil, 403, "not_staff"},
		{"tester@example.com", "GET", "/v1/admin/reset-requests", nil, 403, "not_staff"},
		{"owner@example.com", "POST", staff, map[string]any{"email": "new@example.com", "role": "support"}, 200, ""},
		{"owner@example.com", "POST", staff, map[string]any{"email": "new@example.com", "role": "viewer"}, 200, ""},
		{"owner@example.com", "POST", staff, map[string]any{"email": "new@example.com", "role": "owner"}, 400, ""},
	} {
		a := w.call(c.method, c.path, c.body, token[c.who])
		if a.status != c.want || (c.code != "" && a.str("code") != c.code) {
			t.Errorf("%s %s %s: %d %v, want %d %s", c.who, c.method, c.path, a.status, a.body, c.want, c.code)
		}
	}
	// Both roles can end on a date, like a tester's.
	if a := w.call("PUT", "/v1/admin/access-ends/"+w.idOf("support@example.com"), map[string]any{"days": 7}, token["owner@example.com"]); a.status != 200 {
		t.Errorf("support's role ends on a date: %d %v", a.status, a.body)
	}
}
