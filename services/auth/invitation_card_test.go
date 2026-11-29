package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheCardSaysTheNameOrTheLinkName(t *testing.T) {
	for _, c := range []struct{ name, link, want string }{
		{"Rana", "", "Rana, you're invited to Caller Whale"},
		{"Rana", "rana-the-cupid.e8d4", "Rana, you're invited to Caller Whale"},
		{"", "rana-the-cupid.e8d4", "rana the cupid, you're invited to Caller Whale"},
		{"", "rana-the-smartest", "rana the smartest, you're invited to Caller Whale"},
		{"", "", "You're invited to Caller Whale"},
	} {
		if got := cardTitle(c.name, c.link); got != c.want {
			t.Fatalf("%q %q: %q", c.name, c.link, got)
		}
	}
	if got, err := cardText("  Welcome\n\tto the   team ", 200, "x"); err != nil || got != "Welcome to the team" {
		t.Fatalf("one line: %q %v", got, err)
	}
	if _, err := cardText(strings.Repeat("é", 61), 60, "x"); err == nil {
		t.Fatal("too long")
	}
}

// The sender writes the invited person's name and a message; the link's card says them, escaped, and only for its own key.
func TestAnInvitationLinkHasItsOwnCard(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.mu.Unlock()

	if a := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester", "card_message": strings.Repeat("a", 201)}, owner); a.status != 400 {
		t.Fatalf("a message too long: %d %v", a.status, a.body)
	}
	sent := w.call("POST", "/v1/admin/invitations", map[string]any{"role": "tester", "link_name": "rana the cupid", "card_name": "Rana <b>", "card_message": "Welcome to the team & good luck"}, owner)
	if sent.status != 201 {
		t.Fatalf("invite: %d %v", sent.status, sent.body)
	}
	link := sent.str("link")
	name := link[strings.Index(link, "invitation=")+len("invitation="):]
	p := w.call("GET", "/v1/invitations/"+name+"/preview?key="+name, nil, "")
	if p.status != 200 || p.str("card_name") != "Rana <b>" || p.str("card_message") != "Welcome to the team & good luck" {
		t.Fatalf("preview: %d %v", p.status, p.body)
	}
	req := httptest.NewRequest("GET", "/v1/invitations/"+name+"/card?key="+name, nil)
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, req)
	card := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(card, `<meta property="og:title" content="Rana &lt;b&gt;, you&#39;re invited to Caller Whale" />`) ||
		!strings.Contains(card, `<meta property="og:description" content="Welcome to the team &amp; good luck" />`) || strings.Contains(card, "<b>") {
		t.Fatalf("card: %d %s", rec.Code, card)
	}
	rec = httptest.NewRecorder()
	w.h.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/invitations/"+name+"/card?key=wrong", nil))
	if rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("another key: %d %s", rec.Code, rec.Body.String())
	}
}
