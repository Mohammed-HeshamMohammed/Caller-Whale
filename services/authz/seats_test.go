package main

import "testing"

// D432: a seat is for someone who works leads. A plan for one caller fits one person doing everything, and also an agency with one
// caller and people managing above them.
func TestAPlanForOneCallerFitsManagersAboveThem(t *testing.T) {
	h := newHarness(t)
	if code, _ := h.call(coreToken, "PUT", "/v1/orgs/"+org1+"/owner", map[string]any{"user_id": ownerID, "role": "owner"}); code != 200 {
		t.Fatal("open")
	}
	put := func(path string, body map[string]any) (int, map[string]any) {
		body["actor_id"], body["actor_second_step"] = ownerID, true
		return h.call(authToken, "PUT", "/v1/orgs/"+org1+path, body)
	}
	if code, _ := put("/teams/"+team1, map[string]any{"name": "First"}); code != 200 {
		t.Fatal("team")
	}
	h.call(billingToken, "PUT", "/v1/orgs/"+org1+"/standing", map[string]any{"seats": 1})
	may := func(user, action string) bool {
		_, out := h.call(coreToken, "POST", "/v1/grant", map[string]any{"user_id": user, "org_id": org1, "action": action, "second_step_passed": true})
		return out["allowed"] == true
	}
	seats := func() map[string]any {
		_, out := h.call(authToken, "GET", "/v1/orgs/"+org1+"/seats", nil)
		return out
	}

	// One person doing everything: the owner calls, and is the one seat.
	if !may(ownerID, "call") || seats()["used"] != float64(1) {
		t.Fatalf("the owner starts as the one who calls: %v", seats())
	}
	caller := map[string]any{"roles": []string{"caller"}, "team_ids": []string{team1}}
	if code, out := put("/members/"+callerID, caller); code != 409 || out["code"] != "seats_full" {
		t.Fatalf("no second person who calls on a plan for one: %d %v", code, out)
	}

	// The owner stops calling: their seat goes to a caller, and managers come on top of it.
	if code, out := put("/members/"+ownerID+"/calls", map[string]any{"calls": false}); code != 200 || out["access_changed"] != true {
		t.Fatalf("the owner stops calling: %d %v", code, out)
	}
	if may(ownerID, "call") {
		t.Fatal("someone without a seat cannot call")
	}
	for _, action := range []string{"read", "assign", "message", "export", "admin"} {
		if !may(ownerID, action) {
			t.Errorf("without a seat the owner still runs the workspace: %s", action)
		}
	}
	if code, out := put("/members/"+callerID, caller); code != 200 {
		t.Fatalf("the caller takes the seat: %d %v", code, out)
	}
	if code, out := put("/members/"+managerID, map[string]any{"roles": []string{"manager"}, "restrictions": []string{"call"}}); code != 200 {
		t.Fatalf("a manager above them needs none: %d %v", code, out)
	}
	if out := seats(); out["used"] != float64(1) || out["over"] != float64(0) || len(out["managing"].([]any)) != 0 {
		t.Fatalf("one seat used by the caller: %v", out)
	}

	// Nobody gets a second line on it: not the owner, not the manager, not by another name.
	for _, user := range []string{ownerID, managerID} {
		if code, out := put("/members/"+user+"/calls", map[string]any{"calls": true}); code != 409 || out["code"] != "seats_full" {
			t.Errorf("calling again needs a free seat: %d %v", code, out)
		}
	}
	if code, _ := put("/members/"+managerID, map[string]any{"roles": []string{"manager"}, "restrictions": []string{}}); code != 409 {
		t.Errorf("giving the calls back the other way needs one too: %d", code)
	}
	if code, _ := put("/members/"+managerID, map[string]any{"roles": []string{"manager", "closer"}, "team_ids": []string{team1}, "restrictions": []string{"call"}}); code == 200 {
		t.Error("a manager who also closes takes a seat")
	}
	if code, _ := put("/roles/helper", map[string]any{"capabilities": []string{"edit", "import"}, "scope": "team"}); code == 200 {
		if code, out := put("/members/"+strangerID, map[string]any{"roles": []string{"helper"}, "restrictions": []string{"call"}}); code != 409 {
			t.Errorf("a role the workspace made takes a seat: %d %v", code, out)
		}
	}

	// A bigger plan: the owner may call beside the caller.
	h.call(billingToken, "PUT", "/v1/orgs/"+org1+"/standing", map[string]any{"seats": 2})
	if code, _ := put("/members/"+ownerID+"/calls", map[string]any{"calls": true}); code != 200 || !may(ownerID, "call") {
		t.Errorf("with a second seat the owner calls again: %d", code)
	}
	if out := seats(); out["used"] != float64(2) || len(out["managing"].([]any)) != 1 {
		t.Errorf("the owner is the one who could stop: %v", out)
	}
}

func TestAnInvitedManagerTakesASeatOnlyToMakeCalls(t *testing.T) {
	h := newHarness(t)
	h.opened() // owner and caller: both seats taken
	h.call(billingToken, "PUT", "/v1/orgs/"+org1+"/standing", map[string]any{"seats": 2})
	for name, c := range map[string]struct {
		body map[string]any
		want bool
	}{
		"a manager who will not call":           {map[string]any{"roles": []string{"manager"}, "calls": false}, true},
		"one who will":                          {map[string]any{"roles": []string{"manager"}, "calls": true}, false},
		"one from a service that does not say":  {map[string]any{"roles": []string{"manager"}}, false},
		"asked the older way":                   {map[string]any{"role": "manager", "calls": false}, true},
		"a caller, whatever is said":            {map[string]any{"roles": []string{"caller"}, "team_ids": []string{team1}, "calls": false}, false},
		"one who will not call, others waiting": {map[string]any{"roles": []string{"manager"}, "calls": false, "pending": 9}, true},
	} {
		c.body["actor_id"], c.body["actor_second_step"], c.body["action"] = ownerID, true, "invite"
		if _, out := h.call(authToken, "POST", "/v1/orgs/"+org1+"/relations/check", c.body); out["allowed"] != c.want {
			t.Errorf("%s: %v", name, out)
		}
	}
}

func TestWhoDecidesWhichManagersMakeCalls(t *testing.T) {
	h := newHarness(t)
	h.opened()
	h.call(authToken, "PUT", "/v1/orgs/"+org1+"/features/teams_v2", map[string]any{"on": true})
	add := func(user, role string) {
		if code, out := h.call(authToken, "PUT", "/v1/orgs/"+org1+"/members/"+user, map[string]any{"actor_id": ownerID, "actor_second_step": true, "roles": []string{role}}); code != 200 {
			t.Fatalf("add a %s: %d %v", role, code, out)
		}
	}
	add(managerID, "manager")
	add(closerID, "admin")
	add(strangerID, "admin")
	set := func(actor, user string, calls bool) int {
		code, _ := h.call(authToken, "PUT", "/v1/orgs/"+org1+"/members/"+user+"/calls", map[string]any{"actor_id": actor, "actor_second_step": true, "calls": calls})
		return code
	}
	for _, c := range []struct {
		name, actor, user string
		want              int
	}{
		{"a caller decides nothing", callerID, managerID, 403},
		{"a team lead does not decide for themselves", managerID, managerID, 403},
		{"an admin decides for a team lead", closerID, managerID, 200},
		{"and for themselves", closerID, closerID, 200},
		{"not for another admin", closerID, strangerID, 403},
		{"nor for the owner", closerID, ownerID, 403},
		{"the owner decides for an admin", ownerID, strangerID, 200},
		{"a caller always takes a seat", ownerID, callerID, 409},
		{"nobody who is not a member", ownerID, clientID, 404},
	} {
		if got := set(c.actor, c.user, false); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	// A manager who made no calls becomes a caller: they call again.
	if code, _ := h.call(authToken, "PUT", "/v1/orgs/"+org1+"/members/"+managerID, map[string]any{"actor_id": ownerID, "actor_second_step": true, "roles": []string{"caller"}, "team_ids": []string{team1}, "restrictions": []string{"call"}}); code != 200 {
		t.Fatalf("a manager becomes a caller: %d", code)
	}
	if _, out := h.call(coreToken, "POST", "/v1/grant", map[string]any{"user_id": managerID, "org_id": org1, "action": "call", "second_step_passed": true}); out["allowed"] != true {
		t.Errorf("and calls: %v", out)
	}
}

func TestASoloWorkspaceKeepsItsOneCaller(t *testing.T) {
	h := newHarness(t)
	h.call(coreToken, "PUT", "/v1/orgs/"+org1+"/owner", map[string]any{"user_id": ownerID, "role": "solo"})
	if code, _ := h.call(authToken, "PUT", "/v1/orgs/"+org1+"/members/"+ownerID+"/calls", map[string]any{"actor_id": ownerID, "actor_second_step": true, "calls": false}); code != 409 {
		t.Errorf("they make it an agency first: %d", code)
	}
}
