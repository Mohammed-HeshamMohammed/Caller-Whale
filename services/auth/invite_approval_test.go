package main

import (
	"net/url"
	"testing"
)

// A management invitation that gives system admin or an agency waits for another founder: its link does nothing until then, refusing it
// ends it, and other invitations go at once.
func TestPowerfulInvitationsWaitForAnotherFounder(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder", "admin@example.com": "system_admin"})
	someone := w.confirmed("new@example.com").access()
	// The cofounder invites and the owner decides: the owner's own invitations never wait.
	owner, co := token["co@example.com"], token["owner@example.com"]
	invite := func(body map[string]any, waits bool) answer {
		t.Helper()
		a := w.call("POST", "/v1/admin/invitations", body, owner)
		if a.status != 201 || (a.str("delivery_state") == "awaiting_approval") != waits || (a.str("approval_id") != "") != waits {
			t.Fatalf("%v: %d %v", body, a.status, a.body)
		}
		return a
	}
	keyOf := func(a answer) string {
		link, _ := url.Parse(a.str("link"))
		return link.Query().Get("key")
	}
	decide := func(tok string, a answer, what string) answer {
		return w.call("POST", "/v1/admin/approvals/"+a.str("approval_id")+"/"+what, nil, tok)
	}
	preview := func(a answer) int {
		return w.call("GET", "/v1/invitations/"+a.str("id")+"/preview?key="+url.QueryEscape(keyOf(a)), nil, "").status
	}
	mine := func() int {
		return len(w.call("GET", "/v1/me/invitations", nil, someone).body["invitations"].([]any))
	}

	invite(map[string]any{"email": "t@example.com", "role": "tester"}, false)
	invite(map[string]any{"email": "s@example.com", "role": "support"}, false)

	// To an address: they cannot see or accept it, and nobody gets round the approval.
	before := w.lastLink()
	sent := invite(map[string]any{"email": "new@example.com", "role": "system_admin"}, true)
	id := sent.str("id")
	accept := func() int { return w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, someone).status }
	if mine() != 0 || accept() != 404 || w.lastLink() != before {
		t.Fatal("it can be used, or was emailed, before it is approved")
	}
	if a := w.call("POST", "/v1/invitations/"+id+"/resend", nil, owner); a.status != 409 {
		t.Errorf("resent while it waits: %d", a.status)
	}
	if a := w.call("POST", "/v1/invitations/"+id+"/approve", nil, owner); a.status != 404 {
		t.Errorf("approved the way an agency does it: %d", a.status)
	}
	if a := decide(owner, sent, "approve"); a.status != 403 {
		t.Errorf("its sender approved it: %d", a.status)
	}
	if a := decide(token["admin@example.com"], sent, "approve"); a.status != 403 {
		t.Errorf("a system admin approved it: %d", a.status)
	}
	if mine() != 0 {
		t.Fatal("it was let go by someone who may not")
	}
	if a := decide(co, sent, "approve"); a.status != 200 || mine() != 1 || w.lastLink() == before {
		t.Fatalf("approved: %d %v, %d waiting", a.status, a.body, mine())
	}
	if n := w.count("SELECT count(*) FROM access_invitations WHERE id=$1 AND expires_at > $2", id, now()+6*86_400); n != 1 {
		t.Error("it does not last its full time from the approval")
	}
	if got := accept(); got != 200 {
		t.Errorf("accepting it: %d", got)
	}

	// An open link that gives an agency: the link is there to copy, and works once approved.
	gift := map[string]any{"own_agency": map[string]any{"plan": "solo", "payment": "free", "months": 3, "role": "owner"}}
	link := invite(gift, true)
	if keyOf(link) == "" || preview(link) == 200 {
		t.Fatal("the open link works before it is approved")
	}
	if a := decide(co, link, "approve"); a.status != 200 || preview(link) != 200 {
		t.Errorf("the open link after approval: %d, %d", a.status, preview(link))
	}
	// Refused, or withdrawn while it waits: it never works.
	no := invite(gift, true)
	if a := decide(co, no, "refuse"); a.status != 200 || preview(no) == 200 {
		t.Errorf("refused: %d", a.status)
	}
	gone := invite(gift, true)
	if a := w.call("DELETE", "/v1/invitations/"+gone.str("id"), nil, owner); a.status != 200 {
		t.Fatalf("withdrawing: %d", a.status)
	}
	if a := decide(co, gone, "approve"); a.status != 404 || preview(gone) == 200 {
		t.Errorf("approved after it was withdrawn: %d", a.status)
	}
	if n := w.count("SELECT count(*) FROM staff_approvals WHERE id=$1 AND decision='refused' AND failure='The invitation was withdrawn.'", gone.str("approval_id")); n != 1 {
		t.Error("withdrawing it leaves its approval waiting")
	}
}
