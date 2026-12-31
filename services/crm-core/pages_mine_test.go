package crm

import (
	"context"
	"net/url"
	"slices"
	"testing"
	"time"
)

// The Tasks, Calendar, Deals, Handoffs and Reports pages and the menu's counts are answered over every record the person sees, send the records they show with their
// leads, and give a person nothing of a lead they may not see.
func TestMyPages(t *testing.T) {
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

	bobs, other, won, archived := newID(t), newID(t), newID(t), newID(t)
	for _, l := range []struct {
		id, name, stage, source, verdict string
		team, owner                      any
		dnc, archived                    bool
	}{
		{bobs, "Bob's", "Qualified", "Mail", "Ready to call", teamT, bob, false, false},
		{other, "Other", "New", "Mail", "Ready to call", nil, nil, true, false},
		{won, "Won", "Closed", "Web", "Unverified", nil, nil, false, false},
		{archived, "Archived", "New", "Web", "Unverified", teamT, bob, false, true},
	} {
		exec(`INSERT INTO crm.leads (id, org_id, name, stage, source, verdict, team_id, assignee_id, do_not_call, archived_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CASE WHEN $10::boolean THEN now() END)`, l.id, orgA, l.name, l.stage, l.source, l.verdict, l.team, l.owner, l.dnc, l.archived)
	}
	day := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	first, second, finished, alone := newID(t), newID(t), newID(t), newID(t)
	for _, task := range []struct {
		id, title string
		lead, who any
		due       time.Time
		done      bool
	}{
		{first, "Call back 100%", bobs, bob, day, false},
		{second, "Send the offer", other, alice, day.AddDate(0, 1, 0), false},
		{finished, "Finished", other, alice, day.AddDate(0, 0, 1), true},
		{alone, "No lead", nil, dave, day.AddDate(0, 0, 2), false},
	} {
		exec(`INSERT INTO crm.tasks (id, org_id, lead_id, assignee_id, title, due_at, done_at) VALUES ($1, $2, $3, $4, $5, $6, CASE WHEN $7::boolean THEN now() END)`, task.id, orgA, task.lead, task.who, task.title, task.due, task.done)
	}
	offer, closedWon := newID(t), newID(t)
	exec(`INSERT INTO crm.deals (id, org_id, lead_id, stage, amount, fee) VALUES ($1, $2, $3, 'Offer', 1000, 100)`, offer, orgA, bobs)
	exec(`INSERT INTO crm.deals (id, org_id, lead_id, stage, amount, fee) VALUES ($1, $2, $3, 'Closed won', 5000, 500)`, closedWon, orgA, won)

	get := func(user, path string) map[string]any {
		t.Helper()
		code, body := e.call(user, orgA, "GET", "/api/v1/"+path, nil)
		if code != 200 {
			t.Fatalf("%s for %s: %d %v", path, user, code, body)
		}
		return body
	}
	part := func(o map[string]any, key string) map[string]any { return o[key].(map[string]any) }
	ids := func(o map[string]any, kind string) []string {
		out := []string{}
		for _, item := range part(o, "records")[kind].([]any) {
			out = append(out, item.(map[string]any)["id"].(string))
		}
		return out
	}

	december := "from=" + url.QueryEscape("2026-12-01T00:00:00Z") + "&to=" + url.QueryEscape("2027-01-01T00:00:00Z")
	for _, c := range []struct {
		user, query string
		want        []string
	}{
		{alice, "status=open", []string{first, alone, second}},
		{alice, "status=done", []string{finished}},
		{alice, "", []string{second, alone, finished, first}},
		{alice, "status=open&assignee=" + alice, []string{second}},
		{alice, "status=all&lead_id=" + other, []string{second, finished}},
		{alice, "q=" + url.QueryEscape("BACK 100%"), []string{first}},
		{alice, "q=" + url.QueryEscape("%"), []string{first}},
		{alice, december, []string{first, finished, alone}},
		{bob, "", []string{first}},
		{dave, "", []string{alone, first}},
	} {
		got := get(c.user, "tasks?"+c.query)
		if !slices.Equal(ids(got, "tasks"), c.want) || got["total"] != float64(len(c.want)) {
			t.Fatalf("tasks?%s for %s: %v of %v, want %v", c.query, c.user, ids(got, "tasks"), got["total"], c.want)
		}
	}
	if some := get(alice, "tasks?status=open&rows=1"); some["total"] != float64(3) || some["sent"] != float64(1) || !slices.Equal(ids(some, "leads"), []string{bobs}) {
		t.Fatalf("one row of three, with its lead: %v", some)
	}

	deals := get(alice, "deals")
	if !slices.Equal(ids(deals, "deals"), []string{offer, closedWon}) || len(ids(deals, "leads")) != 2 || len(deals["stages"].([]any)) != 2 {
		t.Fatalf("every deal, open ones first: %v", deals)
	}
	if one := get(alice, "deals?team_id="+teamT); !slices.Equal(ids(one, "deals"), []string{offer}) {
		t.Fatalf("one team's deals: %v", one)
	}
	if one := get(alice, "deals?id="+closedWon); !slices.Equal(ids(one, "deals"), []string{closedWon}) || one["total"] != float64(1) {
		t.Fatalf("one deal: %v", one)
	}

	report := get(alice, "reports/mine")
	rows := report["sources"].([]any)
	if mail := rows[0].(map[string]any); len(rows) != 2 || mail["source"] != "Mail" || mail["leads"] != float64(2) || mail["ready"] != float64(1) || mail["qualified"] != float64(1) || mail["deals"] != float64(1) {
		t.Fatalf("what each source brought: %v", rows)
	}
	if part(report, "leads")["total"] != float64(3) || report["pipeline"] != float64(1000) || part(report, "tasks")["open"] != float64(3) || part(report, "tasks")["done"] != float64(1) {
		t.Fatalf("the report's totals: %v", report)
	}
	// A team leader without finance: their team's lead, no money.
	if r := get(dave, "reports/mine"); part(r, "leads")["total"] != float64(1) || r["pipeline"] != float64(0) || part(r, "tasks")["open"] != float64(2) {
		t.Fatalf("the team leader's report: %v", r)
	}

	// A period: the calls and minutes in it on the leads the person sees, and the leads added in it. A call nobody answered has no minutes,
	// whatever its row says, and a missed one is not counted as a call made.
	call := func(lead, outcome, meaning, details string, at time.Time) {
		t.Helper()
		exec(`INSERT INTO crm.call_events (id, org_id, lead_id, agent_id, outcome, meaning, occurred_at, details) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, newID(t), orgA, lead, bob, outcome, meaning, at, details)
	}
	call(bobs, "Callback", "reached", `{"talk_seconds": 90, "answered": true}`, day)
	call(bobs, "No answer", "no_answer", `{"talk_seconds": 40, "answered": false}`, day)
	call(bobs, "Missed call", "no_answer", `{"direction": "incoming"}`, day)
	call(bobs, "Callback", "reached", `{"talk_seconds": 600}`, day.AddDate(0, -1, 0))
	call(won, "Callback", "reached", `{"talk_seconds": 31.4}`, day)
	call(won, "Callback", "reached", `{"talk_seconds": "soon"}`, day)
	call(archived, "Callback", "reached", `{"talk_seconds": 500}`, day)
	exec(`UPDATE crm.leads SET created_at = $2 WHERE id = $1`, bobs, day)
	exec(`UPDATE crm.leads SET created_at = $2 WHERE id = ANY($1)`, []string{other, won}, day.AddDate(0, -2, 0))
	inPeriod := func(user, query string, calls, reached, missed, seconds, added float64) map[string]any {
		t.Helper()
		r := get(user, "reports/mine?"+query)
		if p := part(r, "period"); p["calls"] != calls || p["reached"] != reached || p["missed"] != missed || p["seconds"] != seconds || p["new_leads"] != added {
			t.Fatalf("the period %q for %s: %v", query, user, p)
		}
		return r
	}
	rows = inPeriod(alice, december, 4, 3, 1, 121, 1)["sources"].([]any)
	if mail, web := rows[0].(map[string]any), rows[1].(map[string]any); mail["calls"] != float64(2) || mail["reached"] != float64(1) || mail["seconds"] != float64(90) || mail["leads"] != float64(2) || web["seconds"] != float64(31) {
		t.Fatalf("each source in the period: %v", rows)
	}
	inPeriod(alice, "", 5, 4, 1, 721, 3)
	inPeriod(alice, december+"&team_id="+teamT, 2, 1, 1, 90, 1)
	inPeriod(dave, december, 2, 1, 1, 90, 1)
	if code, _ := e.call(alice, orgA, "GET", "/api/v1/reports/mine?from=yesterday", nil); code != 400 {
		t.Fatalf("a period that is none: %d", code)
	}
	exec(`DELETE FROM crm.call_events WHERE org_id = $1`, orgA)

	// After the report: a handoff lets the person it was sent to see its lead.
	accepted, asked, asked2, hidden := newID(t), newID(t), newID(t), newID(t)
	for _, h := range []struct {
		id, lead, to, status string
		daysAgo              int
	}{{accepted, bobs, bob, "Accepted", 1}, {asked, bobs, dave, "Requested", 2}, {asked2, other, dave, "Requested", 3}, {hidden, archived, dave, "Requested", 0}} {
		exec(`INSERT INTO crm.handoffs (id, org_id, lead_id, from_user, to_user, note, status, created_at) VALUES ($1, $2, $3, $4, $5, 'Please take it', $6, now() - make_interval(days => $7))`, h.id, orgA, h.lead, alice, h.to, h.status, h.daysAgo)
	}
	for _, c := range []struct {
		user, query string
		want        []string
	}{
		{alice, "", []string{asked, asked2, accepted}},
		{alice, "status=Requested", []string{asked, asked2}},
		{alice, "status=Declined", []string{}},
		{alice, "team_id=" + teamT, []string{asked, accepted}},
		{bob, "", []string{asked, accepted}},
	} {
		got := get(c.user, "handoffs?"+c.query)
		if !slices.Equal(ids(got, "handoffs"), c.want) || got["total"] != float64(len(c.want)) {
			t.Fatalf("handoffs?%s for %s: %v of %v, want %v", c.query, c.user, ids(got, "handoffs"), got["total"], c.want)
		}
	}
	if some := get(alice, "handoffs?rows=1"); some["total"] != float64(3) || !slices.Equal(ids(some, "leads"), []string{bobs}) {
		t.Fatalf("one handoff of three, with its lead: %v", some)
	}
	exec(`UPDATE crm.tasks SET due_at = now() + interval '30 days' WHERE id = $1`, second)
	exec(`UPDATE crm.tasks SET due_at = now() - interval '2 days' WHERE id = $1`, first)
	exec(`UPDATE crm.tasks SET due_at = now() + interval '20 days' WHERE id = $1`, alone)
	for _, c := range []struct {
		user, query          string
		tasks, due, handoffs int
		first                []string
	}{{alice, "", 3, 1, 2, []string{first, alone, second}}, {alice, "?team_id=" + teamT, 3, 1, 1, []string{first, alone, second}}, {bob, "", 1, 1, 1, []string{first}}} {
		got := get(c.user, "menu"+c.query)
		if got["tasks"] != float64(c.tasks) || got["tasks_due"] != float64(c.due) || got["handoffs"] != float64(c.handoffs) || !slices.Equal(ids(got, "tasks"), c.first) || len(ids(got, "handoffs")) != c.handoffs {
			t.Fatalf("menu%s for %s: %v", c.query, c.user, got)
		}
	}

	for _, c := range []struct {
		user, path string
		want       int
	}{
		{dave, "deals", 403}, {cara, "tasks", 403}, {cara, "deals", 403}, {cara, "reports/mine", 403}, {cara, "handoffs", 403}, {cara, "menu", 403},
		{alice, "handoffs?status=late", 400}, {alice, "handoffs?team_id=x", 400}, {alice, "menu?team_id=x", 400},
		{alice, "tasks?status=late", 400}, {alice, "tasks?assignee=x", 400}, {alice, "tasks?from=today", 400}, {alice, "deals?id=x", 400}, {alice, "reports/mine?team_id=x", 400},
	} {
		if code, body := e.call(c.user, orgA, "GET", "/api/v1/"+c.path, nil); code != c.want {
			t.Fatalf("%s for %s: %d %v, want %d", c.path, c.user, code, body, c.want)
		}
	}
}
