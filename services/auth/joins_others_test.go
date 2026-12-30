package main

import (
	"net/url"
	"strings"
	"testing"
)

// linkKey is the one-time key of the newest emailed invitation.
func (w *world) linkKey() string {
	w.t.Helper()
	link, err := url.Parse(w.lastLink())
	if err != nil {
		w.t.Fatal(err)
	}
	return link.Query().Get("key")
}

// Somebody who comes to work in an agency is not asked what their business is and how big its team is; whoever runs one still is.
func TestSomebodyInvitedIntoAnAgencyIsNotAskedAboutTheirBusiness(t *testing.T) {
	w, fake, owner := lifecycleWorld(t)
	asked := func(token string) bool {
		t.Helper()
		me := w.call("GET", "/v1/me", nil, token)
		if me.status != 200 {
			t.Fatalf("me: %d %v", me.status, me.body)
		}
		return me.body["work_profile"] == nil
	}
	sami := w.confirmed("sami@example.com").access()
	if !asked(sami) || !asked(owner) {
		t.Fatal("somebody nobody invited, and an agency's owner, are asked")
	}
	id := w.inviteInto(owner, "sami@example.com", flowTeam).str("id")
	if asked(sami) {
		t.Fatal("an invited person is asked about a business that is not theirs")
	}
	// The place they were invited to is known before signing up, and is not one on Caller Whale's own team.
	if p := w.call("GET", "/v1/invitations/"+id+"/preview?key="+url.QueryEscape(w.linkKey()), nil, ""); p.status != 200 || p.str("gives") != "Caller" || p.body["staff"] != false {
		t.Fatalf("preview: %d %v", p.status, p.body)
	}
	if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, sami); a.status != 200 {
		t.Fatalf("accept: %d %v", a.status, a.body)
	}
	if asked(sami) {
		t.Fatal("a member is asked")
	}
	// When the authorization service cannot be asked, everybody is asked as usual.
	fake.mu.Lock()
	w.s.cfg.authzURL = "http://127.0.0.1:1"
	fake.mu.Unlock()
	if !asked(sami) {
		t.Fatal("without an answer about their places")
	}
	if a := w.call("GET", "/v1/me", nil, sami); strings.Contains(a.str("error"), "authz") {
		t.Fatalf("their account still opens: %v", a.body)
	}
}
