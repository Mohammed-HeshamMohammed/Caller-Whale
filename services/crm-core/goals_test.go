package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

// Goals: the owner sets the agency's, a team's lead their team's and their people's; a person's own goal comes before the team's,
// which comes before the agency's; progress counts this period's calls.
func TestGoalsPerAgencyTeamAndPerson(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const teamT, teamU = "aaaaaaaa-0000-4000-8000-0000000000c1", "aaaaaaaa-0000-4000-8000-0000000000c2"
	const dave, erin = "44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555"
	const frank, cleo = "66666666-6666-4666-8666-666666666666", "77777777-7777-4777-8777-777777777777"
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}},
		{UserID: dave, Roles: []string{"manager"}}, {UserID: erin, Roles: []string{"caller"}, TeamIDs: []string{teamU}},
		{UserID: frank, Roles: []string{"caller"}, TeamIDs: []string{teamU, teamT}}, {UserID: cleo, Roles: []string{"client"}}}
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
	if s := set(alice, map[string]any{"user_id": cleo, "metric": "dials", "period": "day", "target": 5}); s != 400 {
		t.Fatalf("a goal for a client: %d", s)
	}
	if s := set(alice, map[string]any{"team_id": "aaaaaaaa-0000-4000-8000-0000000000c9", "metric": "dials", "period": "day", "target": 5}); s != 404 {
		t.Fatalf("a goal for a team that does not exist: %d", s)
	}
	// Erin's own goal and team U's are set (twice: the second changes the first); Bob, in team T, sees neither.
	for _, target := range []int{4, 6} {
		if s := set(alice, map[string]any{"user_id": erin, "metric": "tasks_done", "period": "month", "target": target}); s != 200 {
			t.Fatalf("erin's goal: %d", s)
		}
	}
	if s := set(alice, map[string]any{"team_id": teamU, "metric": "dials", "period": "day", "target": 30}); s != 200 {
		t.Fatalf("team U's goal: %d", s)
	}

	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Goal lead", "phone": "555-0301"}, newID(t)), "applied")
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET assignee_id = $1`, bob); err != nil {
		t.Fatal(err)
	}
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Reached"}), "applied")
	// Bob hands the lead to Frank, a closer, who accepts: the lead is qualified, and that counts for Bob, who found it, not for Frank
	// (CRM-40 review), on the goals and on the numbers alike.
	e.rules.mu.Lock()
	e.rules.grants[frank+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamU, teamT}, TeamScopeIDs: []string{}, Capabilities: []string{"edit", "call", "handoff", "accept"}, Roles: []string{"caller"}}
	g := e.rules.grants[bob+"|"+orgA]
	g.Capabilities = append(g.Capabilities, "handoff")
	e.rules.grants[bob+"|"+orgA] = g
	e.rules.mu.Unlock()
	if s := set(alice, map[string]any{"metric": "qualified", "period": "day", "target": 2}); s != 200 {
		t.Fatalf("the agency's qualified goal: %d", s)
	}
	handoff := e.want(e.op(bob, orgA, "handoff.request", map[string]any{"lead_id": lead, "to_user": frank, "note": "Ready for a closer"}), "applied")
	e.want(e.op(frank, orgA, "handoff.decide", map[string]any{"id": handoff["id"], "decision": "accept"}), "applied")
	// The lead is then merged into another copy of the person: the handoff moves to the kept lead and its history stays on this one,
	// and the credit still goes to Bob.
	kept := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": kept, "name": "Goal lead (copy)", "phone": "555-0302"}, newID(t)), "applied")
	e.want(e.op(alice, orgA, "lead.merge", map[string]any{"keep_id": kept, "merge_id": lead}), "applied")
	_, statsOut := e.call(alice, orgA, "GET", "/api/v1/stats/members", nil)
	qualifiedOn := map[string]float64{}
	for _, raw := range statsOut["totals"].([]any) {
		m := raw.(map[string]any)
		n, _ := m["qualified"].(float64)
		qualifiedOn[fmt.Sprint(m["user_id"])] = n
	}
	if qualifiedOn[bob] != 1 || qualifiedOn[frank] != 0 {
		t.Fatalf("qualified on the numbers: bob %v, frank %v", qualifiedOn[bob], qualifiedOn[frank])
	}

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
	if g := find(bob, "qualified", "day"); g == nil || g.Value != 1 {
		t.Fatalf("bob qualified the lead he handed off: %+v", g)
	}
	if g := find(frank, "qualified", "day"); g == nil || g.Value != 0 {
		t.Fatalf("frank accepted a handoff, which is not qualifying: %+v", g)
	}
	if g := find(bob, "connects", "week"); g == nil || g.Target != 3 || g.From != "person" {
		t.Fatalf("bob's own weekly goal: %+v", g)
	}
	if g := find(erin, "dials", "day"); g == nil || g.Target != 30 || g.From != "team" || g.Value != 0 {
		t.Fatalf("erin has team U's goal: %+v", g)
	}
	if g := find(erin, "tasks_done", "month"); g == nil || g.Target != 6 || g.From != "person" {
		t.Fatalf("erin's own goal, changed: %+v", g)
	}
	// Frank is in team U, then team T: team U's goal counts for him, whoever looks (Dave leads team T).
	if g := find(frank, "dials", "day"); g == nil || g.Target != 30 || g.From != "team" {
		t.Fatalf("frank's goal for the owner: %+v", g)
	}
	_, out = e.call(dave, orgA, "GET", "/api/v1/goals", nil)
	raw, _ = json.Marshal(out["people"])
	_ = json.Unmarshal(raw, &people)
	if g := find(frank, "dials", "day"); g == nil || g.Target != 30 || g.From != "team" {
		t.Fatalf("frank's goal for team T's lead: %+v", g)
	}
	if s := set(alice, map[string]any{"team_id": teamU, "metric": "dials", "period": "day", "target": 0}); s != 200 {
		t.Fatalf("remove team U's goal: %d", s)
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
	raw, _ = json.Marshal(out["goals"])
	var seen []goal
	_ = json.Unmarshal(raw, &seen)
	for _, g := range seen {
		if g.UserID != "" && g.UserID != bob || g.TeamID != "" && g.TeamID != teamT {
			t.Fatalf("bob sees a goal that is not his, his team's or the agency's: %+v", g)
		}
	}
	if len(seen) == 0 {
		t.Fatal("bob sees no goals at all")
	}
	if g := find(bob, "dials", "day"); g == nil || g.From != "agency" {
		t.Fatalf("with the team's goal gone, the agency's counts: %+v", g)
	}
}
