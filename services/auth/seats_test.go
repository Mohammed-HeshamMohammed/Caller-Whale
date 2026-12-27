package main

import (
	"net/http"
	"slices"
	"testing"
)

// D432: a team lead or an admin takes a seat only when they will make calls. An invitation says whether they will, holds a seat only
// then, and gives them their access without calls otherwise.
func TestInvitingAManagerWhoMakesNoCalls(t *testing.T) {
	w, fake, owner := lifecycleWorld(t)
	invite := func(body map[string]any) answer {
		t.Helper()
		return w.call("POST", "/v1/orgs/"+flowOrg+"/invitations", body, owner)
	}
	accept := func(email, id string) string {
		t.Helper()
		if a := w.call("POST", "/v1/me/invitations/"+id+"/accept", nil, w.confirmed(email).access()); a.status != 200 {
			t.Fatalf("%s accepts: %d %v", email, a.status, a.body)
		}
		return w.idOf(email)
	}

	// A full plan refuses someone who calls and takes a manager who does not.
	fake.mu.Lock()
	fake.seatsFull = true
	fake.mu.Unlock()
	if a := invite(map[string]any{"email": "calls@example.com", "role": "manager", "calls": true}); a.status != http.StatusConflict || a.str("code") != "seats_full" {
		t.Fatalf("a manager who calls needs a seat: %d %v", a.status, a.body)
	}
	if a := invite(map[string]any{"email": "caller@example.com", "role": "caller", "team_id": flowTeam, "calls": false}); a.status != http.StatusConflict {
		t.Fatalf("a caller always needs one: %d %v", a.status, a.body)
	}
	quiet := invite(map[string]any{"email": "quiet@example.com", "role": "manager"})
	if quiet.status != http.StatusCreated {
		t.Fatalf("a manager who only manages: %d %v", quiet.status, quiet.body)
	}
	if seen := w.agencySees(owner, quiet.str("id")); seen["calls"] != false || seen["status"] != "pending" {
		t.Fatalf("the list says they make no calls, and nothing blocks them: %v", seen)
	}
	fake.mu.Lock()
	fake.seatsFull = false
	fake.mu.Unlock()

	// Waiting, they hold no seat; one who calls does.
	loud := invite(map[string]any{"email": "loud@example.com", "role": "manager", "calls": true})
	if loud.status != http.StatusCreated || fake.askedPending != 0 {
		t.Fatalf("a manager without calls holds no seat while waiting: %d, counted %d", loud.status, fake.askedPending)
	}
	if a := invite(map[string]any{"email": "caller@example.com", "role": "caller", "team_id": flowTeam}); a.status != http.StatusCreated || fake.askedPending != 1 {
		t.Fatalf("one who calls holds one: %d, counted %d", a.status, fake.askedPending)
	}

	if id := accept("quiet@example.com", quiet.str("id")); !slices.Equal(fake.restrictions[id], []string{"call"}) {
		t.Errorf("they join without calls: %v", fake.restrictions[id])
	}
	if id := accept("loud@example.com", loud.str("id")); len(fake.restrictions[id]) != 0 {
		t.Errorf("one who calls joins with them: %v", fake.restrictions[id])
	}
}

func TestAManagerStartsAndStopsMakingCalls(t *testing.T) {
	w, fake, owner := lifecycleWorld(t)
	ann := w.confirmed("ann@example.com").access()
	annID, ownerID := w.idOf("ann@example.com"), w.idOf("owner@example.com")
	fake.mu.Lock()
	fake.joined[annID], fake.roles = true, map[string][]string{annID: {"manager"}}
	fake.mu.Unlock()
	path := "/v1/orgs/" + flowOrg + "/members/"
	if a := w.call("PUT", path+annID+"/calls", map[string]any{"calls": true}, owner); a.status != 200 || fake.callsSet[annID] != true {
		t.Fatalf("the owner lets a manager call: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", path+ownerID+"/calls", map[string]any{"calls": false}, owner); a.status != 200 || fake.callsSet[ownerID] != false {
		t.Fatalf("the owner stops calling: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", path+annID+"/calls", map[string]any{}, owner); a.status != 400 {
		t.Errorf("it says which: %d", a.status)
	}
	if a := w.call("PUT", path+annID+"/calls", map[string]any{"calls": true}, ann); a.status != 403 {
		t.Errorf("a manager does not decide it for themselves: %d", a.status)
	}
}

// When a plan shrinks, someone who only manages stops making calls and keeps everything else; the owner may be one of them.
func TestAManagerWithoutASeatIsNotSuspended(t *testing.T) {
	w, fake, _ := lifecycleWorld(t)
	boss := w.stepped("boss@example.com").access()
	w.confirmed("ann@example.com")
	w.confirmed("mia@example.com")
	bossID, annID, miaID := w.idOf("boss@example.com"), w.idOf("ann@example.com"), w.idOf("mia@example.com")
	fake.mu.Lock()
	fake.owner, fake.seats = bossID, 1
	fake.joined[annID], fake.joined[miaID] = true, true
	fake.managing = []string{bossID, miaID}
	fake.mu.Unlock()
	use := w.call("GET", "/v1/orgs/"+flowOrg+"/seats", nil, boss)
	for _, p := range use.body["people"].([]any) {
		if person := p.(map[string]any); person["manages"] != (person["user_id"] != annID) {
			t.Errorf("who only manages: %v", person)
		}
	}
	if a := w.call("POST", "/v1/orgs/"+flowOrg+"/seats/keep", map[string]any{"keep": []string{annID, bossID}}, boss); a.status != 400 {
		t.Fatalf("two people on one seat: %d", a.status)
	}
	kept := w.call("POST", "/v1/orgs/"+flowOrg+"/seats/keep", map[string]any{"keep": []string{annID}}, boss)
	if kept.status != 200 || len(kept.body["suspended"].([]any)) != 0 || len(kept.body["stopped_calls"].([]any)) != 2 || len(fake.suspended) != 0 {
		t.Fatalf("the caller keeps the seat and nobody is suspended: %d %v", kept.status, kept.body)
	}
	if on, set := fake.callsSet[bossID]; !set || on {
		t.Errorf("the owner's calls stopped: %v", fake.callsSet)
	}
}
