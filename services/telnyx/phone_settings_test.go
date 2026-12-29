package telnyx

import "testing"

func TestTheOwnerReadsWhatTheyChoseForCallsAndTexts(t *testing.T) {
	e := newEnv(t)
	const team = "aaaaaaaa-0000-4000-8000-0000000000f1"
	as := func(role string) {
		rules := e.s.rules.(*fakeRules)
		g := rules.grants[e.user+"|"+e.org]
		g.Roles = []string{role}
		rules.grants[e.user+"|"+e.org] = g
	}
	as("owner")
	read := func() map[string]any {
		t.Helper()
		status, out := e.call("GET", "/api/v1/calls/settings", nil)
		if status != 200 {
			t.Fatalf("reading them: %d %v", status, out)
		}
		return out
	}
	first := read()
	if first["record"] != false || len(first["record_team_ids"].([]any)) != 0 || first["keep_days"] != nil || first["wait_minutes"] != 15.0 ||
		first["contact_from"] != 8.0 || first["contact_until"] != 21.0 || first["local_presence"] != true {
		t.Fatalf("before anything is chosen: %v", first)
	}
	for _, change := range []struct {
		path string
		body map[string]any
	}{
		{"/api/v1/recording", map[string]any{"on": true}},
		{"/api/v1/recording", map[string]any{"team_id": team, "on": true}},
		{"/api/v1/calls/keep", map[string]any{"days": 90}},
		{"/api/v1/sms/settings", map[string]any{"wait_minutes": 30, "contact_from": 9, "contact_until": 18, "local_presence": false}},
	} {
		if status, out := e.call("PUT", change.path, change.body); status != 200 {
			t.Fatalf("%s: %d %v", change.path, status, out)
		}
	}
	now := read()
	if teams := now["record_team_ids"].([]any); now["record"] != true || len(teams) != 1 || teams[0] != team || now["keep_days"] != 90.0 || now["wait_minutes"] != 30.0 ||
		now["contact_from"] != 9.0 || now["contact_until"] != 18.0 || now["local_presence"] != false {
		t.Fatalf("after: %v", now)
	}
	// The whole agency's switch goes off and the team's stays.
	if status, _ := e.call("PUT", "/api/v1/recording", map[string]any{"on": false}); status != 200 {
		t.Fatal("switching it off")
	}
	if now = read(); now["record"] != false || len(now["record_team_ids"].([]any)) != 1 {
		t.Fatalf("only the agency's: %v", now)
	}
	as("caller")
	if status, _ := e.call("GET", "/api/v1/calls/settings", nil); status != 403 {
		t.Fatalf("a caller reads them: %d", status)
	}
}
