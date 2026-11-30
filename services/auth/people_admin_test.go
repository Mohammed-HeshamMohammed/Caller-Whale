package main

import (
	"slices"
	"testing"
	"time"
)

// Staff look at a person, disable and enable the account and sign it out; never their own, a founder's, or (a system admin) another
// system admin's. The founders are emailed, except whoever did it.
func TestStaffActOnAPersonsAccount(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder", "admin@example.com": "system_admin", "admin2@example.com": "system_admin", "support@example.com": "support"})
	owner, admin := token["owner@example.com"], token["admin@example.com"]
	person := w.confirmed("person@example.com")
	path := func(email, action string) string { return "/v1/admin/people/" + w.idOf(email) + "/" + action }
	why := map[string]any{"reason": "Reported as stolen"}

	a := w.call("GET", "/v1/admin/people/"+w.idOf("person@example.com"), nil, token["support@example.com"])
	if a.status != 200 || a.str("email") != "person@example.com" || len(a.body["sessions"].([]any)) != 1 {
		t.Fatalf("support reads a person: %d %v", a.status, a.body)
	}
	if a := w.call("GET", "/v1/admin/people/"+w.idOf("person@example.com"), nil, person.access()); a.status != 403 {
		t.Errorf("a person reads the staff page: %d", a.status)
	}
	for name, c := range map[string]struct {
		token, email string
		want         int
	}{
		"support":                        {token["support@example.com"], "person@example.com", 403},
		"oneself":                        {owner, "owner@example.com", 400},
		"a founder":                      {owner, "co@example.com", 403},
		"a system admin by another":      {admin, "admin2@example.com", 403},
		"a system admin by the owner":    {owner, "admin2@example.com", 200},
		"a person by a system admin":     {admin, "person@example.com", 200},
		"a person who is disabled twice": {owner, "person@example.com", 409},
	} {
		if name == "a person who is disabled twice" {
			continue // after the others, below
		}
		if a := w.call("POST", path(c.email, "disable"), why, c.token); a.status != c.want {
			t.Errorf("disabling %s: %d %v, want %d", name, a.status, a.body, c.want)
		}
	}
	if a := w.call("POST", path("person@example.com", "disable"), why, owner); a.status != 409 {
		t.Errorf("disabled twice: %d", a.status)
	}
	if a := w.call("GET", "/v1/me", nil, person.access()); a.status != 401 {
		t.Errorf("a disabled person still has a session: %d", a.status)
	}
	signIn := map[string]any{"email": "person@example.com", "password": goodPassword}
	if a := w.call("POST", "/v1/sessions", signIn, ""); a.status == 200 || a.status == 201 {
		t.Errorf("a disabled person signs in: %d", a.status)
	}
	if a := w.call("POST", path("person@example.com", "enable"), nil, owner); a.status != 200 {
		t.Errorf("enable: %d %v", a.status, a.body)
	}
	back := w.call("POST", "/v1/sessions", signIn, "")
	if back.status != 200 && back.status != 201 {
		t.Fatalf("an enabled person cannot sign in: %d %v", back.status, back.body)
	}
	if a := w.call("POST", path("person@example.com", "sign-out"), nil, owner); a.status != 200 || a.body["signed_out"] != float64(1) {
		t.Errorf("sign out: %d %v", a.status, a.body)
	}
	if a := w.call("GET", "/v1/me", nil, back.access()); a.status != 401 {
		t.Errorf("still signed in: %d", a.status)
	}

	// The emails go out beside the request: wait for them.
	told := func() (list []string) {
		w.mail.mu.Lock()
		defer w.mail.mu.Unlock()
		for i, tpl := range w.mail.templates {
			if tpl == "staff_alert" {
				list = append(list, w.mail.tplTo[i])
			}
		}
		return list
	}
	for i := 0; i < 50 && len(told()) < 4; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	// owner disables admin2 and enables person (co told twice); admin disables person (both told).
	if got := told(); len(got) != 4 || !slices.Contains(got, "owner@example.com") || !slices.Contains(got, "co@example.com") || slices.Contains(got, "admin@example.com") {
		t.Errorf("who was told: %v", got)
	}
}
