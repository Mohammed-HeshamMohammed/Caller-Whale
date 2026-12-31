package crm

import (
	"context"
	"slices"
	"testing"
)

// The Overview's one request counts every lead the person sees, names what needs them today in time order with the records to show it,
// keeps to one team when asked, and gives a person nothing of a lead they may not see.
func TestMyOverview(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamT, dave = "aaaaaaaa-0000-4000-8000-000000000301", "44444444-4444-4444-8444-444444444444"
	cara := newID(t)
	e.rules.mu.Lock()
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "call", "accept"}, Roles: []string{"manager"}}
	e.rules.grants[cara+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"manager"}}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`DELETE FROM crm.tasks WHERE org_id = $1`, orgA)
	exec(`DELETE FROM crm.leads WHERE org_id = $1`, orgA)

	missed, withTask, later, closed, blocked, archived := newID(t), newID(t), newID(t), newID(t), newID(t), newID(t)
	for _, l := range []struct {
		id, name, stage string
		team, owner     any
		due             any
		dnc, archived   bool
	}{
		{missed, "Missed", "Contacted", teamT, bob, "-2 days", false, false},
		{withTask, "Has a task", "New", nil, nil, "-1 day", false, false},
		{later, "Later", "Qualified", nil, nil, "3 days", false, false},
		{closed, "Closed", "Closed", nil, nil, "-1 day", false, false},
		{blocked, "Blocked", "New", nil, nil, nil, true, false},
		{archived, "Archived", "New", teamT, bob, "-1 day", false, true},
	} {
		exec(`INSERT INTO crm.leads (id, org_id, name, stage, team_id, assignee_id, next_action_at, do_not_call, archived_at)
			VALUES ($1, $2, $3, $4, $5, $6, now() + $7::text::interval, $8, CASE WHEN $9::boolean THEN now() END)`, l.id, orgA, l.name, l.stage, l.team, l.owner, l.due, l.dnc, l.archived)
	}
	exec(`INSERT INTO crm.tasks (org_id, lead_id, title, type, due_at) VALUES ($1, $2, 'Call back', 'Callback', now() - interval '3 days')`, orgA, withTask)
	exec(`INSERT INTO crm.tasks (org_id, lead_id, title, due_at) VALUES ($1, $2, 'Send the offer', now() + interval '5 days')`, orgA, later)
	exec(`INSERT INTO crm.tasks (org_id, lead_id, title, due_at, done_at) VALUES ($1, $2, 'Finished', now() - interval '5 days', now())`, orgA, later)
	exec(`INSERT INTO crm.handoffs (org_id, lead_id, from_user, to_user, note) VALUES ($1, $2, $3, $4, 'Yours')`, orgA, missed, alice, bob)
	exec(`INSERT INTO crm.deals (org_id, lead_id, stage, amount) VALUES ($1, $2, 'Offer', 1000)`, orgA, later)
	exec(`INSERT INTO crm.deals (org_id, lead_id, stage, amount) VALUES ($1, $2, 'Closed won', 5000)`, orgA, closed)
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": missed, "outcome": "Reached"}), "applied")
	exec(`UPDATE crm.leads SET next_action_at = now() - interval '2 days', stage = 'Contacted', phone = '5125550101' WHERE id = $1`, missed) // the only one with a number to call

	get := func(user, query string) map[string]any {
		t.Helper()
		code, body := e.call(user, orgA, "GET", "/api/v1/overview/mine"+query, nil)
		if code != 200 {
			t.Fatalf("the overview of %s%s: %d %v", user, query, code, body)
		}
		return body
	}
	part := func(o map[string]any, key string) map[string]any { return o[key].(map[string]any) }
	ids := func(list any) []string {
		out := []string{}
		for _, item := range list.([]any) {
			if m, ok := item.(map[string]any); ok {
				item = m["id"]
			}
			out = append(out, item.(string))
		}
		return out
	}

	owner := get(alice, "")
	if l := part(owner, "leads"); l["total"] != float64(5) || l["active"] != float64(4) || part(l, "stages")["New"] != float64(2) || part(l, "verdicts")["Do not call"] != float64(1) {
		t.Fatalf("leads counted: %v", l)
	}
	needs := part(owner, "needs")
	if got := ids(needs["callbacks"]); !slices.Equal(got, []string{missed}) {
		t.Fatalf("callbacks due: %v (the one with its own task, the closed and the archived are not listed)", got)
	}
	if len(ids(needs["tasks"])) != 1 || len(ids(owner["upcoming"])) != 1 || owner["tasks_open"] != float64(2) {
		t.Fatalf("tasks: %v, upcoming %v, open %v", needs["tasks"], owner["upcoming"], owner["tasks_open"])
	}
	records := part(owner, "records")
	if held := ids(records["leads"]); !slices.Contains(held, missed) || !slices.Contains(held, withTask) || !slices.Contains(held, later) || slices.Contains(held, blocked) {
		t.Fatalf("the records sent are those named: %v", held)
	}
	if len(ids(records["calls"])) != 1 || owner["calls_total"] != float64(1) || owner["next_lead"] != missed {
		t.Fatalf("activity and the next lead: %v", owner)
	}
	if d := part(owner, "deals"); d["open"] != float64(1) || d["value"] != float64(1000) || len(ids(d["closing"])) != 1 {
		t.Fatalf("open deals: %v", d)
	}

	// One team, a caller and the team's leader: only that team's, and only their own.
	for who, o := range map[string]map[string]any{"one team": get(alice, "?team_id="+teamT), "the team's leader": get(dave, "")} {
		if part(o, "leads")["total"] != float64(1) || !slices.Equal(ids(part(o, "needs")["callbacks"]), []string{missed}) {
			t.Fatalf("%s: %v", who, o)
		}
	}
	leader := get(dave, "")
	if part(leader, "needs")["total"] != float64(2) || len(ids(part(leader, "needs")["handoffs"])) != 1 {
		t.Fatalf("a callback and a handoff wait on the team's leader: %v", leader["needs"])
	}
	if d := part(leader, "deals"); d["open"] != float64(0) || len(ids(part(leader, "records")["deals"])) != 0 {
		t.Fatalf("no finance, no deals: %v", d)
	}
	caller := get(bob, "")
	if held := ids(part(caller, "records")["leads"]); part(caller, "leads")["total"] != float64(1) || !slices.Equal(held, []string{missed}) {
		t.Fatalf("a caller gets their own lead only: %v %v", caller["leads"], held)
	}
	if code, _ := e.call(cara, orgA, "GET", "/api/v1/overview/mine", nil); code != 403 {
		t.Fatalf("a client: %d", code)
	}

	// Fewer rows than there are: the total still says how many.
	exec(`INSERT INTO crm.leads (org_id, name, next_action_at) SELECT $1, 'More ' || n, now() - interval '1 hour' FROM generate_series(1, 30) n`, orgA)
	many := part(get(alice, ""), "needs")
	if len(ids(many["callbacks"])) != 20 || ids(many["callbacks"])[0] != missed {
		t.Fatalf("the first 20, oldest first: %d", len(ids(many["callbacks"])))
	}
	if all := part(get(alice, "?rows=500"), "needs"); len(ids(all["callbacks"])) != 31 || all["total"] != many["total"] {
		t.Fatalf("all of them: %d, total %v and %v", len(ids(all["callbacks"])), all["total"], many["total"])
	}
}
