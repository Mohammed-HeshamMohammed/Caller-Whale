package main

import (
	"net/http"
	"testing"
)

// With approval on, a team lead's invitation waits: it is not emailed and the invited person cannot see or accept it. The owner
// approves it (sent now) or denies it (ended), and the history says who did what.
func TestTeamLeadsInvitationsWaitForTheOwner(t *testing.T) {
	w, _, owner := lifecycleWorld(t)
	sent := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "lead@example.com", "roles": []string{"manager"}, "lead_team_ids": []string{flowTeam}}, owner)
	leadToken := w.confirmed("lead@example.com").access()
	if a := w.call("POST", "/v1/me/invitations/"+sent.str("id")+"/accept", nil, leadToken); a.status != 200 {
		t.Fatalf("the lead joins: %d %v", a.status, a.body)
	}

	if a := w.call("PUT", "/v1/orgs/"+flowOrg+"/invitation-settings", map[string]any{"leads_need_approval": true}, leadToken); a.status != 403 {
		t.Fatalf("a lead turns approval on: %d", a.status)
	}
	// Nobody has to turn it on: that is how every agency starts.
	if a := w.call("GET", "/v1/orgs/"+flowOrg+"/invitation-settings", nil, owner); a.status != 200 || a.body["leads_need_approval"] != true {
		t.Fatalf("approval is on from the start: %d %v", a.status, a.body)
	}

	asked := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "caller@example.com", "roles": []string{"caller"}, "team_ids": []string{flowTeam}}, leadToken)
	if asked.status != http.StatusCreated || asked.str("delivery_state") != "awaiting_approval" {
		t.Fatalf("a lead's invitation waits: %d %v", asked.status, asked.body)
	}
	if seen := w.agencySees(owner, asked.str("id")); seen["status"] != "requested" {
		t.Fatalf("the owner sees it waiting: %v", seen)
	}
	callerToken := w.confirmed("caller@example.com").access()
	if mine := w.call("GET", "/v1/me/invitations", nil, callerToken); len(mine.body["invitations"].([]any)) != 0 {
		t.Fatalf("the invited person sees a waiting invitation: %v", mine.body)
	}
	if a := w.call("POST", "/v1/me/invitations/"+asked.str("id")+"/accept", nil, callerToken); a.status != 404 {
		t.Fatalf("a waiting invitation is accepted: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/invitations/"+asked.str("id")+"/approve", nil, leadToken); a.status != 403 {
		t.Fatalf("a lead approves their own: %d", a.status)
	}
	if a := w.call("POST", "/v1/invitations/"+asked.str("id")+"/approve", nil, owner); a.status != 200 {
		t.Fatalf("approve: %d %v", a.status, a.body)
	}
	if seen := w.agencySees(owner, asked.str("id")); seen["status"] != "pending" {
		t.Fatalf("approved, it is sent: %v", seen)
	}
	if mine := w.call("GET", "/v1/me/invitations", nil, callerToken); len(mine.body["invitations"].([]any)) != 1 {
		t.Fatalf("the invited person sees it once approved: %v", mine.body)
	}

	// The owner's own invitations never wait; a denied one ends and says why.
	if a := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "closer@example.com", "roles": []string{"closer"}, "team_ids": []string{flowTeam}}, owner); a.str("delivery_state") == "awaiting_approval" {
		t.Fatalf("the owner's invitation waits: %v", a.body)
	}
	denied := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "nope@example.com", "roles": []string{"caller"}, "team_ids": []string{flowTeam}}, leadToken)
	if a := w.call("POST", "/v1/invitations/"+denied.str("id")+"/deny", nil, owner); a.status != 200 {
		t.Fatalf("deny: %d %v", a.status, a.body)
	}
	if seen := w.agencySees(owner, denied.str("id")); seen["status"] != "cancelled" || seen["status_reason"] != "The owner did not approve it." {
		t.Fatalf("denied: %v", seen)
	}
	if w.count("SELECT count(*) FROM access_log WHERE action IN ('invitation.requested','invitation.approved','invitation.denied') AND org_id=$1", flowOrg) != 4 {
		t.Fatal("the history misses the requests and decisions")
	}

	// The owner may turn it off: then a lead's invitation goes out at once.
	if a := w.call("PUT", "/v1/orgs/"+flowOrg+"/invitation-settings", map[string]any{"leads_need_approval": false}, owner); a.status != 200 || a.body["leads_need_approval"] != false {
		t.Fatalf("the owner turns approval off: %d %v", a.status, a.body)
	}
	if a := w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", map[string]any{"email": "direct@example.com", "roles": []string{"caller"}, "team_ids": []string{flowTeam}}, leadToken); a.status != http.StatusCreated || a.str("delivery_state") == "awaiting_approval" {
		t.Fatalf("with approval off a lead's invitation goes out: %d %v", a.status, a.body)
	}
}
