package main

import (
	"net/http"
	"strings"
	"testing"
)

// Build step 7: the messaging service reads a person's "who can message me" setting, and whether the account is closed, with its own
// secret (AUTH_MESSAGING_TOKEN) before a personal chat or a message request (D30).
func TestMessagingReadsWhoCanMessageMe(t *testing.T) {
	secret := strings.Repeat("s", 40)
	w := newWorld(t, func(c *config) { c.messagingToken = secret })
	person := w.signUp("reach@example.com")
	id := w.idOf("reach@example.com")
	path := "/v1/internal/people/" + id + "/reach"

	if a := w.call("GET", path, nil, ""); a.status != http.StatusUnauthorized {
		t.Fatalf("without the secret: %d", a.status)
	}
	if a := w.call("GET", path, nil, person.access()); a.status != http.StatusUnauthorized {
		t.Fatalf("a person's own sign-in is not the messaging service: %d", a.status)
	}
	a := w.call("GET", path, nil, secret)
	if a.status != 200 || a.str("message_me") != "requests" || a.body["disabled"] != false || a.str("user_id") != id {
		t.Fatalf("a new account: %d %v", a.status, a.body)
	}
	if p := w.call("PUT", "/v1/me/privacy", map[string]any{"message_me": "nobody"}, person.access()); p.status != 200 {
		t.Fatalf("changing the setting: %d", p.status)
	}
	if a := w.call("GET", path, nil, secret); a.str("message_me") != "nobody" {
		t.Fatalf("after the change: %v", a.body)
	}
	if a := w.call("GET", "/v1/internal/people/00000000-0000-4000-8000-000000000000/reach", nil, secret); a.status != http.StatusNotFound {
		t.Fatalf("someone who does not exist: %d", a.status)
	}
	// With no secret set, nothing is accepted.
	off := newWorld(t)
	if a := off.call("GET", path, nil, secret); a.status != http.StatusUnauthorized {
		t.Fatalf("with AUTH_MESSAGING_TOKEN unset: %d", a.status)
	}
}

// CRM-39: the notification service reads where to email a person their notifications, with the secret auth already shares with it
// (AUTH_NOTIFY_TOKEN). Only a confirmed address is given, and a closed account says so.
func TestNotificationsReadWhereToEmailSomeone(t *testing.T) {
	secret := strings.Repeat("n", 30)
	w := newWorld(t, func(c *config) { c.notifyToken = secret })
	person := w.signUp("notify@example.com")
	id := w.idOf("notify@example.com")
	path := "/v1/internal/people/" + id + "/contact"
	if a := w.call("GET", path, nil, ""); a.status != http.StatusUnauthorized {
		t.Fatalf("without the secret: %d", a.status)
	}
	if a := w.call("GET", path, nil, person.access()); a.status != http.StatusUnauthorized {
		t.Fatalf("a person's own sign-in: %d", a.status)
	}
	if _, err := w.s.db.Exec(t.Context(), `UPDATE users SET email_verified_at = NULL WHERE id::text = $1`, id); err != nil {
		t.Fatal(err)
	}
	if a := w.call("GET", path, nil, secret); a.status != 200 || a.str("email") != "" || a.body["disabled"] != false {
		t.Fatalf("an address not confirmed: %d %v", a.status, a.body)
	}
	if _, err := w.s.db.Exec(t.Context(), `UPDATE users SET email_verified_at = now() WHERE id::text = $1`, id); err != nil {
		t.Fatal(err)
	}
	if a := w.call("GET", path, nil, secret); a.status != 200 || a.str("email") != "notify@example.com" {
		t.Fatalf("a confirmed address: %d %v", a.status, a.body)
	}
	if a := w.call("GET", "/v1/internal/people/00000000-0000-4000-8000-000000000000/contact", nil, secret); a.status != http.StatusNotFound {
		t.Fatalf("someone who does not exist: %d", a.status)
	}
	if a := newWorld(t).call("GET", path, nil, secret); a.status != http.StatusUnauthorized {
		t.Fatalf("with AUTH_NOTIFY_TOKEN unset: %d", a.status)
	}
}
