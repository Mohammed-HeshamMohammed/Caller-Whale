package main

import "testing"

// The Members page reaches everyone: the server searches, filters, sorts and pages, and counts the cards over the list.
func TestMembersPageSearchesFiltersSortsAndPages(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "viewer@example.com": "viewer"})
	for _, email := range []string{"carol@example.com", "alice@example.com", "bob@example.com"} {
		w.confirmed(email)
	}
	names := func(a answer) []string {
		out := []string{}
		for _, m := range a.body["members"].([]any) {
			out = append(out, m.(map[string]any)["email"].(string))
		}
		return out
	}
	viewer := token["viewer@example.com"]

	a := w.call("GET", "/v1/admin/members?page=1&sort=email&dir=asc", nil, viewer)
	if a.status != 200 {
		t.Fatalf("page: %d %v", a.status, a.body)
	}
	got := names(a)
	if len(got) != 3 || got[0] != "alice@example.com" || got[2] != "carol@example.com" {
		t.Errorf("staff are left out and the rest sorted by email: %v", got)
	}
	counts := a.body["counts"].(map[string]any)
	if counts["members"].(float64) != 3 || counts["new"].(float64) != 3 || counts["no_two_step"].(float64) != 3 {
		t.Errorf("counts: %v", counts)
	}

	if got := names(w.call("GET", "/v1/admin/members?page=2&per=2&sort=email&dir=asc", nil, viewer)); len(got) != 1 || got[0] != "carol@example.com" {
		t.Errorf("page 2 of 2 a page: %v", got)
	}
	if a := w.call("GET", "/v1/admin/members?page=1&q=BOB", nil, viewer); len(names(a)) != 1 || a.body["matched"].(float64) != 1 {
		t.Errorf("search by part of the email, any case: %v", a.body)
	}
	if got := names(w.call("GET", "/v1/admin/members?page=1&q=%25", nil, viewer)); len(got) != 0 {
		t.Errorf("a %% in the search is a plain character: %v", got)
	}
	if got := names(w.call("GET", "/v1/admin/members?page=1&show=no_two_step,new", nil, viewer)); len(got) != 3 {
		t.Errorf("filters combine: %v", got)
	}
	if got := names(w.call("GET", "/v1/admin/members?page=1&show=disabled", nil, viewer)); len(got) != 0 {
		t.Errorf("nobody is disabled: %v", got)
	}
	if got := names(w.call("GET", "/v1/admin/members?page=1&show=no_workspace&sort=email", nil, viewer)); len(got) != 3 {
		t.Errorf("nobody is in a workspace yet: %v", got)
	}
	if a := w.call("GET", "/v1/admin/members?page=1&show=nonsense", nil, viewer); a.status != 400 {
		t.Errorf("an unknown filter is refused: %d", a.status)
	}
	// An agency owner and the person under them: the owner filter, the agency filter, and whose agency the caller works under.
	fake.mu.Lock()
	fake.owns[w.idOf("alice@example.com")] = "org-alice"
	fake.members["org-alice"] = map[string][]string{w.idOf("bob@example.com"): {"caller"}}
	fake.mu.Unlock()
	if got := names(w.call("GET", "/v1/admin/members?page=1&show=agency_owner", nil, viewer)); len(got) != 1 || got[0] != "alice@example.com" {
		t.Errorf("agency owners: %v", got)
	}
	a = w.call("GET", "/v1/admin/members?page=1&org=org-alice&sort=email&dir=asc", nil, viewer)
	if got := names(a); len(got) != 2 || got[0] != "alice@example.com" || got[1] != "bob@example.com" {
		t.Errorf("one agency: %v", got)
	}
	alice, bob := a.body["members"].([]any)[0].(map[string]any), a.body["members"].([]any)[1].(map[string]any)
	if spaces := bob["spaces"].([]any); len(spaces) != 1 || spaces[0].(map[string]any)["owner_name"] != alice["name"] || spaces[0].(map[string]any)["owner"] != false {
		t.Errorf("bob works under alice's agency: %v", bob["spaces"])
	}

	// Without page, the old full list still answers (the staff search reads it).
	if a := w.call("GET", "/v1/admin/members", nil, viewer); a.status != 200 || len(names(a)) != 3 {
		t.Errorf("the full list: %d %v", a.status, a.body)
	}
}

// Each staff role gets the controls that fit its job: support helps a member back in, a viewer only looks, a system admin keeps
// accounts safe, and only the founders give memberships or export everyone.
func TestMembersControlsByRole(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "admin@example.com": "system_admin", "support@example.com": "support", "viewer@example.com": "viewer"})
	w.confirmed("member@example.com")
	member := w.idOf("member@example.com")
	people := "/v1/admin/people/" + member
	for _, c := range []struct {
		who, method, path string
		body              any
		want              int
	}{
		{"viewer@example.com", "POST", people + "/notes", map[string]any{"note": "hi"}, 403},
		{"viewer@example.com", "POST", people + "/sign-out", nil, 403},
		{"viewer@example.com", "POST", people + "/password-reset", nil, 403},
		{"viewer@example.com", "GET", people + "/notes", nil, 200},
		{"support@example.com", "POST", people + "/notes", map[string]any{"note": "Called about billing"}, 200},
		{"support@example.com", "POST", people + "/notes", map[string]any{"note": "  "}, 400},
		{"support@example.com", "POST", people + "/sign-out", nil, 200},
		{"support@example.com", "POST", people + "/confirmation", nil, 409},
		{"support@example.com", "POST", people + "/disable", map[string]any{"reason": "x"}, 403},
		{"support@example.com", "GET", "/v1/admin/members/export", nil, 403},
		{"admin@example.com", "POST", people + "/disable", map[string]any{"reason": "Fraud check"}, 200},
		{"admin@example.com", "POST", people + "/enable", nil, 200},
		{"admin@example.com", "GET", "/v1/admin/members/export", nil, 403},
		{"admin@example.com", "POST", "/v1/admin/memberships", map[string]any{"user_id": member, "plan": "solo", "payment": "free"}, 403},
		{"owner@example.com", "GET", "/v1/admin/members/export", nil, 200},
	} {
		if a := w.call(c.method, c.path, c.body, token[c.who]); a.status != c.want {
			t.Errorf("%s %s %s: %d %v, want %d", c.who, c.method, c.path, a.status, a.body, c.want)
		}
	}
	a := w.call("GET", people+"/notes", nil, token["viewer@example.com"])
	if notes := a.body["notes"].([]any); len(notes) != 1 || notes[0].(map[string]any)["note"] != "Called about billing" {
		t.Errorf("the note is kept: %v", a.body)
	}
}
