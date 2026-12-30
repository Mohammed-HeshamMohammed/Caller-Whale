package main

import (
	"testing"
)

const (
	mainContactID = "a1a1a1a1-a1a1-4a1a-8a1a-a1a1a1a1a1a1"
	colleagueID   = "b2b2b2b2-b2b2-4b2b-8b2b-b2b2b2b2b2b2"
	newColleague  = "c3c3c3c3-c3c3-4c3c-8c3c-c3c3c3c3c3c3"
	clientX       = "d4d4d4d4-d4d4-4d4d-8d4d-d4d4d4d4d4d4"
	clientY       = "e5e5e5e5-e5e5-4e5e-8e5e-e5e5e5e5e5e5"
)

// A client's main contact adds and removes their own colleagues, who become that client's people too; nobody else on the client's
// side changes anyone, and the main contact touches no one outside their client (D134).
func TestAClientsMainContactAddsAndRemovesTheirColleagues(t *testing.T) {
	h := newHarness(t)
	h.opened()
	put := func(actor, user string, body map[string]any) (int, map[string]any) {
		body["actor_id"], body["actor_second_step"] = actor, true
		return h.call(coreToken, "PUT", "/v1/orgs/"+org1+"/members/"+user, body)
	}
	for _, id := range []string{mainContactID, colleagueID} {
		if code, out := put(ownerID, id, map[string]any{"roles": []string{"client"}}); code != 200 {
			t.Fatalf("add a client's person: %d %v", code, out)
		}
	}
	link := func(user, client string, main bool) (int, map[string]any) {
		return h.call(coreToken, "PUT", "/v1/orgs/"+org1+"/members/"+user+"/client", map[string]any{"client_id": client, "main": main})
	}
	if code, out := link(mainContactID, clientX, true); code != 200 || out["client_main"] != true {
		t.Fatalf("link the main contact: %d %v", code, out)
	}
	if code, out := link(colleagueID, clientY, false); code != 200 {
		t.Fatalf("link another client's person: %d %v", code, out)
	}
	if code, _ := link(callerID, clientX, false); code != 400 {
		t.Errorf("a caller was linked to a client: %d", code)
	}
	// The member list says which client each person belongs to.
	_, listed := h.call(coreToken, "GET", "/v1/orgs/"+org1+"/members", nil)
	// It also counts the seats in use, as the plan's own count does: a client's people take none.
	if _, plan := h.call(authToken, "GET", "/v1/orgs/"+org1+"/seats", nil); listed["seats_used"] != plan["used"] || len(listed["members"].([]any)) == int(plan["used"].(float64)) {
		t.Fatalf("seats in use: %v of the list, %v of the plan", listed["seats_used"], plan["used"])
	}
	found := false
	for _, m := range listed["members"].([]any) {
		if row := m.(map[string]any); row["user_id"] == mainContactID {
			found = row["client_id"] == clientX && row["client_main"] == true
		}
	}
	if !found {
		t.Fatalf("the member list does not carry the client: %v", listed)
	}

	check := func(actor string, role string) map[string]any {
		_, out := h.call(coreToken, "POST", "/v1/orgs/"+org1+"/relations/check", map[string]any{"actor_id": actor, "actor_second_step": true, "action": "invite", "roles": []string{role}})
		return out
	}
	if out := check(mainContactID, "client"); out["allowed"] != true {
		t.Fatalf("the main contact may not invite a colleague: %v", out)
	}
	if out := check(mainContactID, "caller"); out["allowed"] == true {
		t.Error("the main contact may invite a caller")
	}
	if out := check(colleagueID, "client"); out["allowed"] == true {
		t.Error("a client's person who is not the main contact may invite")
	}
	// Every role asked for is checked, not only the first: a client's main contact cannot add a colleague who is also a team lead
	// or a caller (CRM-28 review).
	for _, roles := range [][]string{{"client", "manager"}, {"caller", "client"}} {
		if code, out := put(mainContactID, newColleague, map[string]any{"roles": roles}); code != 403 {
			t.Fatalf("the main contact added %v: %d %v", roles, code, out)
		}
	}
	// Accepting the invitation adds the colleague as the main contact.
	if code, out := put(mainContactID, newColleague, map[string]any{"roles": []string{"client"}}); code != 200 {
		t.Fatalf("the main contact's colleague joins: %d %v", code, out)
	}
	link(newColleague, clientX, false)

	remove := func(actor, user string) int {
		code, _ := h.call(coreToken, "DELETE", "/v1/orgs/"+org1+"/members/"+user, map[string]any{"actor_id": actor, "actor_second_step": true})
		return code
	}
	if code := remove(mainContactID, colleagueID); code != 403 {
		t.Errorf("the main contact removed another client's person: %d", code)
	}
	if code := remove(mainContactID, callerID); code != 403 {
		t.Errorf("the main contact removed a caller: %d", code)
	}
	if code := remove(mainContactID, newColleague); code != 200 {
		t.Errorf("the main contact could not remove their own colleague: %d", code)
	}
	// Unlinked, the main contact can no longer invite.
	link(mainContactID, "", false)
	if out := check(mainContactID, "client"); out["allowed"] == true {
		t.Error("an unlinked client's person may still invite")
	}
}

// Authz never puts a client's person in a team, and a team left on their membership from before gives them nothing of it.
func TestATeamLeftOnAClientGivesThemNothing(t *testing.T) {
	f := facts{capabilities: map[string]bool{}}
	settleScopes(&f, map[string]bool{"shared": true}, nil, []string{team1}, false)
	if len(f.teams) != 0 || len(f.teamScope) != 0 {
		t.Fatalf("a client is given the team: %v %v", f.teams, f.teamScope)
	}
	f = facts{capabilities: map[string]bool{}}
	settleScopes(&f, map[string]bool{"shared": true, "own": true}, nil, []string{team1}, false)
	if len(f.teams) != 1 {
		t.Fatalf("a client who also works there loses their team: %v", f.teams)
	}
}
