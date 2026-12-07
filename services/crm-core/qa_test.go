package crm

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// QA: the owner makes a scorecard, a team's lead reviews their caller's call with it, the caller sees and marks it seen; nobody
// reviews someone they do not manage, or themself.
func TestQAScorecardsAndReviews(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const teamT, teamU = "aaaaaaaa-0000-4000-8000-0000000000d1", "aaaaaaaa-0000-4000-8000-0000000000d2"
	const dave, erin = "44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555"
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}},
		{UserID: dave, Roles: []string{"manager"}}, {UserID: erin, Roles: []string{"caller"}, TeamIDs: []string{teamU}}}
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}, {TeamID: teamU, Name: "U"}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "assign", "call"}, Roles: []string{"manager"}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	e.rules.grants[erin+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamU}, TeamScopeIDs: []string{}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	for _, p := range []string{dave, bob, erin} {
		e.rules.people_[p] = peopleReply{UserID: p, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"caller"}}}}
	}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)

	card := map[string]any{"name": "Opening", "items": []map[string]any{{"label": "Said who they are", "points": 2}, {"label": "Asked for the owner", "points": 3}}}
	if status, _ := e.call(bob, orgA, "POST", "/api/v1/qa/scorecards", card); status != 403 {
		t.Fatalf("a caller makes a scorecard: %d", status)
	}
	if status, _ := e.call(dave, orgA, "POST", "/api/v1/qa/scorecards", card); status != 403 {
		t.Fatalf("a team lead makes the agency's scorecard: %d", status)
	}
	status, made := e.call(alice, orgA, "POST", "/api/v1/qa/scorecards", card)
	if status != 200 {
		t.Fatalf("the owner makes a scorecard: %d %v", status, made)
	}
	cardID, _ := made["id"].(string)
	teamUCard := map[string]any{"name": "Team U", "team_id": teamU, "items": []map[string]any{{"label": "Booked a meeting", "points": 5}}}
	status, madeU := e.call(alice, orgA, "POST", "/api/v1/qa/scorecards", teamUCard)
	if status != 200 {
		t.Fatalf("team U's scorecard: %d %v", status, madeU)
	}
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/qa/scorecards", map[string]any{"name": "Nobody", "team_id": "aaaaaaaa-0000-4000-8000-0000000000d9", "items": card["items"]}); status != 404 {
		t.Fatalf("a scorecard for a team that does not exist: %d", status)
	}

	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "QA lead", "phone": "555-0401"}, newID(t)), "applied")
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET assignee_id = $1, team_id = $2`, bob, teamT); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Reached"}), "applied")

	status, listed := e.call(dave, orgA, "GET", "/api/v1/qa/calls?reached=1", nil)
	calls, _ := listed["calls"].([]any)
	if status != 200 || len(calls) != 1 {
		t.Fatalf("the lead sees their caller's call: %d %v", status, listed)
	}
	callID, _ := calls[0].(map[string]any)["id"].(string)
	review := map[string]any{"call_id": callID, "scorecard_id": cardID, "answers": map[string]bool{"i1": true}, "comment": "Ask for the owner sooner."}
	if status, _ := e.call(erin, orgA, "POST", "/api/v1/qa/reviews", review); status != 403 {
		t.Fatalf("another team's caller reviews: %d", status)
	}
	if status, _ := e.call(bob, orgA, "POST", "/api/v1/qa/reviews", review); status != 403 {
		t.Fatalf("a caller reviews their own call: %d", status)
	}
	if status, _ := e.call(dave, orgA, "POST", "/api/v1/qa/reviews", map[string]any{"call_id": callID, "scorecard_id": madeU["id"], "answers": map[string]bool{"i1": true}}); status != 400 {
		t.Fatalf("bob's call scored with team U's scorecard: %d", status)
	}
	status, scored := e.call(dave, orgA, "POST", "/api/v1/qa/reviews", review)
	if status != 200 || scored["score"] != float64(2) || scored["max_score"] != float64(5) {
		t.Fatalf("the lead reviews: %d %v", status, scored)
	}

	status, mine := e.call(bob, orgA, "GET", "/api/v1/qa/reviews", nil)
	reviews, _ := mine["reviews"].([]any)
	if status != 200 || len(reviews) != 1 {
		t.Fatalf("the caller sees their review: %d %v", status, mine)
	}
	first := reviews[0].(map[string]any)
	if first["comment"] != "Ask for the owner sooner." || first["seen_at"] != nil {
		t.Fatalf("the review: %v", first)
	}
	// The owner rewrites the scorecard afterwards: the review still shows the items it was scored against.
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/qa/scorecards/"+cardID, map[string]any{"name": "Opening", "items": []map[string]any{{"label": "Something else", "points": 10}}}); status != 200 {
		t.Fatalf("changing the scorecard: %d", status)
	}
	_, mine = e.call(bob, orgA, "GET", "/api/v1/qa/reviews", nil)
	kept, _ := json.Marshal(mine["reviews"].([]any)[0].(map[string]any)["items"])
	if !strings.Contains(string(kept), "Said who they are") || strings.Contains(string(kept), "Something else") {
		t.Fatalf("the review's items after the scorecard changed: %s", kept)
	}
	if status, _ := e.call(dave, orgA, "POST", "/api/v1/qa/reviews/"+first["id"].(string)+"/seen", nil); status != 404 {
		t.Fatalf("someone else marks it seen: %d", status)
	}
	if status, _ := e.call(bob, orgA, "POST", "/api/v1/qa/reviews/"+first["id"].(string)+"/seen", nil); status != 200 {
		t.Fatalf("the caller marks it seen: %d", status)
	}
	_, mine = e.call(bob, orgA, "GET", "/api/v1/qa/reviews", nil)
	raw, _ := json.Marshal(mine["averages"])
	if string(raw) == "[]" || mine["reviews"].([]any)[0].(map[string]any)["seen_at"] == nil {
		t.Fatalf("seen, with an average: %v", mine)
	}
	if status, _ := e.call(erin, orgA, "GET", "/api/v1/qa/reviews?agent="+bob, nil); status != 403 {
		t.Fatalf("another caller reads bob's reviews: %d", status)
	}
}
