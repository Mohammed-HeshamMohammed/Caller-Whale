package crm

import (
	"context"
	"encoding/json"
	"testing"
)

// Goals: the owner sets the agency's, a team's lead their team's and their people's; a person's own goal comes before the team's,
// which comes before the agency's; progress counts this period's calls.
func TestGoalsPerAgencyTeamAndPerson(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const teamT, teamU = "aaaaaaaa-0000-4000-8000-0000000000c1", "aaaaaaaa-0000-4000-8000-0000000000c2"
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

	set := func(who string, body map[string]any) int {
		status, _ := e.call(who, orgA, "PUT", "/api/v1/goals", body)
		return status
	}
	if s := set(dave, map[string]any{"metric": "dials", "period": "day", "target": 10}); s != 403 {
		t.Fatalf("a team lead sets the agency's goal: %d", s)
	}
	if s := set(alice, map[string]any{"metric": "dials", "period": "day", "target": 10}); s != 200 {
		t.Fatalf("the owner sets the agency's goal: %d", s)
	}
	if s := set(dave, map[string]any{"team_id": teamT, "metric": "dials", "period": "day", "target": 20}); s != 200 {
		t.Fatalf("the lead sets their team's goal: %d", s)
	}
	if s := set(dave, map[string]any{"team_id": teamU, "metric": "dials", "period": "day", "target": 20}); s != 403 {
		t.Fatalf("the lead sets another team's goal: %d", s)
	}
	if s := set(dave, map[string]any{"user_id": erin, "metric": "connects", "period": "week", "target": 3}); s != 403 {
		t.Fatalf("the lead sets someone else's person's goal: %d", s)
	}
	if s := set(dave, map[string]any{"user_id": bob, "metric": "connects", "period": "week", "target": 3}); s != 200 {
		t.Fatalf("the lead sets their person's goal: %d", s)
	}
	if s := set(bob, map[string]any{"user_id": bob, "metric": "dials", "period": "day", "target": 1}); s != 403 {
		t.Fatalf("an agent sets their own goal: %d", s)
	}
	if s := set(alice, map[string]any{"metric": "nothing", "period": "day", "target": 1}); s != 400 {
		t.Fatalf("an unknown metric: %d", s)
	}

	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Goal lead", "phone": "555-0301"}, newID(t)), "applied")
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET assignee_id = $1`, bob); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Reached"}), "applied")

	status, out := e.call(alice, orgA, "GET", "/api/v1/goals", nil)
	if status != 200 {
		t.Fatalf("goals: %d %v", status, out)
	}
	raw, _ := json.Marshal(out["people"])
	var people []struct {
		UserID string         `json:"user_id"`
		Goals  []goalProgress `json:"goals"`
	}
	if err := json.Unmarshal(raw, &people); err != nil {
		t.Fatal(err)
	}
	find := func(user, metric, period string) *goalProgress {
		for _, p := range people {
			if p.UserID != user {
				continue
			}
			for i := range p.Goals {
				if p.Goals[i].Metric == metric && p.Goals[i].Period == period {
					return &p.Goals[i]
				}
			}
		}
		return nil
	}
	if g := find(bob, "dials", "day"); g == nil || g.Target != 20 || g.From != "team" || g.Value != 1 {
		t.Fatalf("bob's daily calls come from the team's goal, one made: %+v", g)
	}
	if g := find(bob, "connects", "week"); g == nil || g.Target != 3 || g.From != "person" {
		t.Fatalf("bob's own weekly goal: %+v", g)
	}
	if g := find(erin, "dials", "day"); g == nil || g.Target != 10 || g.From != "agency" || g.Value != 0 {
		t.Fatalf("erin has the agency's goal: %+v", g)
	}
	if s := set(alice, map[string]any{"team_id": teamT, "metric": "dials", "period": "day", "target": 0}); s != 200 {
		t.Fatalf("remove the team's goal: %d", s)
	}
	_, out = e.call(bob, orgA, "GET", "/api/v1/goals", nil)
	raw, _ = json.Marshal(out["people"])
	_ = json.Unmarshal(raw, &people)
	if len(people) != 1 || people[0].UserID != bob {
		t.Fatalf("an agent sees only themself: %v", out["people"])
	}
	if g := find(bob, "dials", "day"); g == nil || g.From != "agency" {
		t.Fatalf("with the team's goal gone, the agency's counts: %+v", g)
	}
}
