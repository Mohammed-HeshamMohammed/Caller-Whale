package crm

import (
	"context"
	"strings"
	"testing"
)

// WEB-03: the CRM's team switch. The CRM is told which teams the person is in and which they lead, and the Leads list of a big workspace
// asks the server for one team's leads; a team the person cannot see gives none.
func TestTheTeamSwitchFiltersTheLeadsByTeam(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamA, teamB = "aaaaaaaa-0000-4000-8000-0000000000a1", "aaaaaaaa-0000-4000-8000-0000000000b2"
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.orgs (id, name) VALUES ($1, 'Agency A') ON CONFLICT DO NOTHING`, orgA); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.teams (id, org_id, name) VALUES ($1, $3, 'Tampa'), ($2, $3, 'Orlando')`, teamA, teamB, orgA); err != nil {
		t.Fatal(err)
	}
	for _, l := range []struct {
		name string
		team any
	}{{"Tampa lead", teamA}, {"Orlando lead", teamB}, {"No team", nil}} {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name, team_id) VALUES ($1, $2, $3)`, orgA, l.name, l.team); err != nil {
			t.Fatal(err)
		}
	}
	e.rules.mu.Lock()
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team"}, TeamIDs: []string{teamA, teamB}, TeamScopeIDs: []string{teamA, teamB}, ManagedTeamIDs: []string{teamB}, Capabilities: []string{"edit", "call"}, Roles: []string{"manager"}}
	e.rules.mu.Unlock()

	status, me := e.call(bob, orgA, "GET", "/api/v1/me", nil)
	if status != 200 || len(me["team_ids"].([]any)) != 2 || len(me["managed_team_ids"].([]any)) != 1 || me["managed_team_ids"].([]any)[0] != teamB {
		t.Fatalf("me: %d %v", status, me)
	}
	names := func(query string) []string {
		status, out := e.call(bob, orgA, "GET", "/api/v1/leads/search?limit=10"+query, nil)
		if status != 200 {
			t.Fatalf("search %s: %d %v", query, status, out)
		}
		got := []string{}
		for _, l := range out["leads"].([]any) {
			got = append(got, l.(map[string]any)["name"].(string))
		}
		return got
	}
	if got := names("&team=" + teamA); len(got) != 1 || got[0] != "Tampa lead" {
		t.Errorf("Tampa only: %v", got)
	}
	if got := strings.Join(names(""), ","); !strings.Contains(got, "Tampa lead") || !strings.Contains(got, "Orlando lead") {
		t.Errorf("all my teams: %v", got)
	}
	if status, _ := e.call(bob, orgA, "GET", "/api/v1/leads/search?team=not-a-team", nil); status != 400 {
		t.Errorf("a team that is not an id: %d", status)
	}
	// Carol's agency's team, or any team outside Bob's reach, gives nothing.
	if got := names("&team=aaaaaaaa-0000-4000-8000-0000000000c3"); len(got) != 0 {
		t.Errorf("a team outside his reach: %v", got)
	}
}
