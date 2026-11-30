package main

import (
	"strings"
	"testing"
)

// The banner reaches its audience and nobody else, and never says who else it is for. The staff's editor reads all of it.
func TestTheAnnouncementReachesItsAudience(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "viewer@example.com": "viewer"})
	owner := token["owner@example.com"]
	member, other := w.confirmed("member@example.com").access(), w.confirmed("other@example.com").access()
	fake.mu.Lock()
	fake.owns[w.idOf("member@example.com")] = mgmtOrg
	fake.mu.Unlock()
	const second = "77777777-7777-4777-8777-777777777777"
	set := func(extra map[string]any) answer {
		body := map[string]any{"enabled": true, "message": "Maintenance on Sunday", "tone": "info", "tab_enabled": true, "tab_text": "Start", "tab_url": "/signup"}
		for k, v := range extra {
			body[k] = v
		}
		return w.call("PUT", "/v1/admin/announcement", body, owner)
	}
	shows := func(tok string) bool {
		t.Helper()
		a := w.call("GET", "/v1/announcement", nil, tok)
		if a.status != 200 || a.body["tab_text"] != "Start" {
			t.Fatalf("reading it: %d %v", a.status, a.body)
		}
		if text := mustJSON(a.body); strings.Contains(text, "audience") || strings.Contains(text, second) {
			t.Errorf("it says who it is for: %s", text)
		}
		if a.body["enabled"] != true && a.str("message") != "" {
			t.Errorf("the message reaches someone outside: %v", a.body)
		}
		return a.body["enabled"] == true
	}
	for _, c := range []struct {
		name                   string
		extra                  map[string]any
		visitor, member, other bool
	}{
		{"everyone (and an older dashboard that sends no audience)", nil, true, true, true},
		{"these agencies", map[string]any{"audience": "agencies", "audience_orgs": []string{second, mgmtOrg}}, false, true, false},
		{"another agency", map[string]any{"audience": "agencies", "audience_orgs": []string{second}}, false, false, false},
		{"on a trial, before it is", map[string]any{"audience": "trial"}, false, false, false},
	} {
		if a := set(c.extra); a.status != 200 {
			t.Fatalf("%s: %d %v", c.name, a.status, a.body)
		}
		if v, m, o := shows(""), shows(member), shows(other); v != c.visitor || m != c.member || o != c.other {
			t.Errorf("%s: visitor %v, member %v, other %v", c.name, v, m, o)
		}
	}
	w.exec(`INSERT INTO workspace_memberships (org_id, user_id, plan, payment, status, period_start, period_end, paid_minor, currency, limits, given_by, given_at)
		VALUES ($1, $2, 'solo', 'trial', 'trialing', $3, $4, 0, 'USD', '{}', 'x', $3)`, mgmtOrg, w.idOf("member@example.com"), now(), now()+86_400)
	if !shows(member) || shows(other) {
		t.Error("an agency on a trial does not see it, or another does")
	}
	if set(map[string]any{"audience": "plan", "audience_plan": "solo"}); !shows(member) || shows(other) || shows("") {
		t.Error("an agency on the plan does not see it, or another does")
	}
	if set(map[string]any{"audience": "plan", "audience_plan": "team"}); shows(member) {
		t.Error("an agency on another plan sees it")
	}

	for name, extra := range map[string]map[string]any{"no such audience": {"audience": "friends"}, "no plan": {"audience": "plan"}, "no agencies": {"audience": "agencies"},
		"a bad agency": {"audience": "agencies", "audience_orgs": []string{"x"}}} {
		if a := set(extra); a.status != 400 {
			t.Errorf("%s: %d", name, a.status)
		}
	}
	if a := w.call("GET", "/v1/admin/announcement", nil, owner); a.status != 200 || a.str("audience") != "plan" || a.str("audience_plan") != "team" || a.str("message") != "Maintenance on Sunday" {
		t.Errorf("the editor: %d %v", a.status, a.body)
	}
	if a := w.call("GET", "/v1/admin/announcement", nil, member); a.status != 403 {
		t.Errorf("someone who is not staff reads the editor: %d", a.status)
	}
	// What staff do is in the history.
	if a := w.call("GET", "/v1/admin/access-log?action=staff.announcement_set", nil, owner); len(a.body["entries"].([]any)) != 6 {
		t.Errorf("the announcement's history: %d %v", a.status, a.body)
	}
}

// Every staff action leaves a line in the management's access history.
func TestStaffActionsAreRecorded(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	owner := token["owner@example.com"]
	must := func(a answer) answer {
		t.Helper()
		if a.status >= 300 {
			t.Fatalf("%d %v", a.status, a.body)
		}
		return a
	}
	opened := must(w.call("POST", "/v1/admin/status/incidents", map[string]any{"components": []string{"calls"}, "severity": "down", "title": "Calls are down"}, owner))
	must(w.call("POST", "/v1/admin/status/incidents/"+opened.str("id"), map[string]any{"message": "Looking"}, owner))
	must(w.call("POST", "/v1/admin/status/incidents/"+opened.str("id"), map[string]any{"resolved": true}, owner))
	cost := must(w.call("POST", "/v1/admin/costs", map[string]any{"label": "Server", "category": "hosting", "amount_minor": 4000, "currency": "USD", "interval": "monthly"}, owner))
	must(w.call("DELETE", "/v1/admin/costs/"+cost.str("id"), nil, owner))
	rate := must(w.call("POST", "/v1/admin/rates", map[string]any{"label": "Telnyx", "kind": "minute", "rate_micros": 8500, "currency": "USD"}, owner))
	must(w.call("DELETE", "/v1/admin/rates/"+rate.str("id"), nil, owner))
	must(w.call("DELETE", "/v1/admin/rates/"+rate.str("id"), nil, owner)) // already gone: nothing to record
	note := must(w.call("POST", "/v1/admin/whats-new", map[string]any{"title": "New goals", "body": "Goals per team."}, owner))
	must(w.call("DELETE", "/v1/admin/whats-new/"+note.str("id"), nil, owner))
	w.confirmed("lost@example.com")
	w.exec(`INSERT INTO reset_support_requests (id, user_id, reason, created_at, ready_at) VALUES ('r1', $1, 'lost my phone', $2, $2)`, w.idOf("lost@example.com"), now())
	must(w.call("POST", "/v1/admin/reset-requests/r1/refuse", nil, owner))
	for action, want := range map[string]int{"staff.incident_opened": 1, "staff.incident_updated": 1, "staff.incident_resolved": 1, "staff.cost_added": 1, "staff.cost_removed": 1,
		"staff.rate_added": 1, "staff.rate_removed": 1, "staff.note_added": 1, "staff.note_removed": 1, "staff.reset_refuse": 1} {
		if n := w.count("SELECT count(*) FROM access_log WHERE scope='platform' AND action=$1 AND actor_id=$2", action, w.idOf("owner@example.com")); n != want {
			t.Errorf("%s: %d lines, want %d", action, n, want)
		}
	}
}
