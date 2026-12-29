package main

import (
	"net/url"
	"testing"
)

// A founder's management invitation goes at once, whatever it gives (D438). One that waits (kept from before that) does nothing until a
// founder approves it, and refusing it ends it.
func TestPowerfulInvitationsAndTheOnesThatWait(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "co@example.com": "cofounder", "admin@example.com": "system_admin"})
	someone := w.confirmed("new@example.com").access()
	owner, co := token["owner@example.com"], token["co@example.com"]
	invite := func(tok string, body map[string]any) answer {
		t.Helper()
		a := w.call("POST", "/v1/admin/invitations", body, tok)
		if a.status != 201 || a.str("delivery_state") == "awaiting_approval" || a.str("approval_id") != "" {
			t.Fatalf("%v: %d %v", body, a.status, a.body)
		}
		return a
	}
	// held is the cofounder's invitation as it was kept when it still had to wait.
	held := func(body map[string]any) answer {
		t.Helper()
		a := invite(co, body)
		w.exec("UPDATE access_invitations SET awaiting_approval = true, delivery_state = 'awaiting_approval' WHERE id = $1", a.str("id"))
		w.exec("INSERT INTO staff_approvals (id, action, payload, summary, asked_by, asked_at) VALUES ('held-' || $1::text, 'management_invite', jsonb_build_object('invitation_id', $1::text), 'Kept from before', $2, $3)",
			a.str("id"), w.idOf("co@example.com"), now())
		a.body["approval_id"] = "held-" + a.str("id")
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

	gift := map[string]any{"own_agency": map[string]any{"plan": "solo", "payment": "free", "months": 3, "role": "owner"}}
	for who, tok := range map[string]string{"owner": owner, "co": co} {
		invite(tok, map[string]any{"email": who + "-t@example.com", "role": "tester"})
		invite(tok, map[string]any{"email": who + "-sa@example.com", "role": "system_admin"})
		if link := invite(tok, gift); preview(link) != 200 {
			t.Errorf("the %s's open link that gives an agency waits: %d", who, preview(link))
		}
	}
	// A system admin still cannot send either.
	for _, body := range []map[string]any{{"email": "x@example.com", "role": "system_admin"}, gift} {
		if a := w.call("POST", "/v1/admin/invitations", body, token["admin@example.com"]); a.status != 403 {
			t.Errorf("a system admin invited %v: %d", body, a.status)
		}
	}

	// To an address: they cannot see or accept it, and nobody gets round the approval.
	sent := held(map[string]any{"email": "new@example.com", "role": "system_admin"})
	before := w.lastLink()
	id := sent.str("id")
	accept := func() int { return w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, someone).status }
	if mine() != 0 || accept() != 404 || w.lastLink() != before {
		t.Fatal("it can be used before it is approved")
	}
	if a := w.call("POST", "/v1/invitations/"+id+"/resend", nil, owner); a.status != 409 {
		t.Errorf("resent while it waits: %d", a.status)
	}
	if a := w.call("POST", "/v1/invitations/"+id+"/approve", nil, owner); a.status != 404 {
		t.Errorf("approved the way an agency does it: %d", a.status)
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
	link := held(gift)
	if keyOf(link) == "" || preview(link) == 200 {
		t.Fatal("the open link works before it is approved")
	}
	if a := decide(co, link, "approve"); a.status != 200 || preview(link) != 200 {
		t.Errorf("the open link after approval: %d, %d", a.status, preview(link))
	}
	// Refused, or withdrawn while it waits: it never works.
	no := held(gift)
	if a := decide(co, no, "refuse"); a.status != 200 || preview(no) == 200 {
		t.Errorf("refused: %d", a.status)
	}
	gone := held(gift)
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
