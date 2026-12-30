package crm

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// What is typed on the New lead form is kept: the property's value (only from someone who may see values), and what is known so far as
// the lead's first note, however long it is.
func TestANewLeadKeepsItsValueAndNote(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	lead, known := newID(t), "Moving closer to family.\n"+strings.Repeat("Wants to close by June. ", 40)
	made := e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "value_amount": 385000, "note": known}), "applied")
	if asNumber(made["value_amount"]) == nil || *asNumber(made["value_amount"]) != 385000 {
		t.Fatalf("the new lead: %v", made)
	}
	var note, author string
	if err := e.admin.QueryRow(ctx, `SELECT body, author_id::text FROM crm.notes WHERE lead_id = $1`, lead).Scan(&note, &author); err != nil || note != strings.TrimSpace(known) || author != alice {
		t.Fatalf("its first note: %q by %s %v", note, author, err)
	}
	// A device that was already open is told of the new lead with its property's address, as a snapshot would.
	_, first := e.call(alice, orgA, "GET", "/sync/snapshot", nil)
	withPlace := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": withPlace, "name": "Kim", "address": "12 Oak St", "city": "Tampa", "region": "FL", "postal_code": "33602"}), "applied")
	_, pulled := e.call(alice, orgA, "GET", fmt.Sprintf("/sync/pull?cursor=%.0f&access_revision=%.0f", first["cursor"], first["access_revision"]), nil)
	told := false
	for _, c := range pulled["changes"].([]any) {
		if change := c.(map[string]any); change["id"] == withPlace {
			place, _ := change["record"].(map[string]any)["property"].(map[string]any)
			told = place["address"] == "12 Oak St" && place["city"] == "Tampa"
		}
	}
	if !told {
		t.Fatalf("the new lead came without its address: %v", pulled)
	}
	plain := e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Sam"}), "applied")
	var notes int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.notes WHERE lead_id = $1`, plain["id"]).Scan(&notes); err != nil || notes != 0 || plain["value_amount"] != nil {
		t.Fatalf("a lead made without them: %v %d %v", plain, notes, err)
	}
	agents := newID(t)
	e.want(e.op(bob, orgA, "lead.create", map[string]any{"id": agents, "name": "Agent's", "value_amount": 999}), "applied")
	var value *float64
	if err := e.admin.QueryRow(ctx, `SELECT value_amount FROM crm.leads WHERE id = $1`, agents).Scan(&value); err != nil || value != nil {
		t.Fatalf("a value from someone who may not see values: %v %v", value, err)
	}
	if out := e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Bad", "value_amount": -5}); out["status"] != "rejected" {
		t.Fatalf("a negative value: %v", out)
	}
}

// The Leads page of a big workspace is one page of the server's list: its column titles order all of the leads, and "Export view" gives all
// that the page's search and filters find.
func TestTheLeadsPageOrdersAndExportsEveryLead(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamT, dave = "aaaaaaaa-0000-4000-8000-000000000101", "44444444-4444-4444-8444-444444444444"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "assign", "call", "export"}, Roles: []string{"manager"}}
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"manager"}}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil) // the agency's first request sets it up here
	for _, sql := range []string{`DELETE FROM crm.tasks WHERE org_id = $1`, `DELETE FROM crm.leads WHERE org_id = $1`} {
		if _, err := e.admin.Exec(ctx, sql, orgA); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name, address, phone, email, stage, priority string, value, next, owner any) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, `WITH p AS (INSERT INTO crm.properties (org_id, address) VALUES ($1, $3) RETURNING id)
			INSERT INTO crm.leads (org_id, property_id, name, phone, email, stage, priority, value_amount, next_action_at, assignee_id)
			SELECT $1, p.id, $2, $4, $5, $6, $7, $8, $9::timestamptz, $10 FROM p`, orgA, name, address, phone, email, stage, priority, value, next, owner); err != nil {
			t.Fatal(err)
		}
	}
	add("Ann", "9 Zoo Rd", "+15125550003", "z@example.com", "Closed", "Low", 100, "2030-01-03", bob)
	add("Ben", "1 apple St", "+15125550001", "", "New", "High", 300, nil, alice)
	add("Cat", "", "", "a@example.com", "Contacted", "Normal", nil, "2030-01-01", nil)

	order := func(user, query string) string {
		t.Helper()
		var names []string
		// Two pages of the same list, as the page asks for them: no lead is missed or shown twice.
		for _, page := range []string{"&limit=2", "&limit=2&offset=2&count=0"} {
			code, body := e.call(user, orgA, "GET", "/api/v1/leads/search?"+query+page, nil)
			if code != 200 {
				t.Fatalf("%q: %d %v", query, code, body)
			}
			for _, lead := range body["leads"].([]any) {
				names = append(names, lead.(map[string]any)["name"].(string))
			}
		}
		return strings.Join(names, " ")
	}
	for query, want := range map[string]string{
		"":                       "Ann Ben Cat",
		"sort=owner&dir=desc":    "Cat Ben Ann",
		"sort=property":          "Ben Ann Cat",
		"sort=property&dir=desc": "Ann Ben Cat",
		"sort=phone":             "Ben Ann Cat",
		"sort=phone&dir=desc":    "Ann Ben Cat",
		"sort=email":             "Cat Ann Ben",
		"sort=email&dir=desc":    "Ann Cat Ben",
		"sort=stage":             "Ben Cat Ann",
		"sort=stage&dir=desc":    "Ann Cat Ben",
		"sort=priority":          "Ann Cat Ben",
		"sort=value":             "Ann Ben Cat",
		"sort=value&dir=desc":    "Ben Ann Cat",
		"sort=next":              "Cat Ann Ben",
		"sort=next&dir=desc":     "Ann Cat Ben",
		"sort=email&q=example":   "Cat Ann",
	} {
		if got := order(alice, query); got != want {
			t.Errorf("%q: %s, want %s", query, got, want)
		}
	}
	for user, name := range map[string]string{alice: "zed Alice", bob: "Bob B"} {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.people (user_id, name) VALUES ($1, $2) ON CONFLICT (user_id) DO UPDATE SET name = $2`, user, name); err != nil {
			t.Fatal(err)
		}
	}
	if up, down := order(alice, "sort=assignee"), order(alice, "sort=assignee&dir=desc"); up != "Ann Ben Cat" || down != "Ben Ann Cat" {
		t.Errorf("by responsible person, nobody's last: %q %q", up, down)
	}
	// An agent sees no values, so their order tells nothing either: it is the newest first.
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $2, created_at = now() - value_amount * interval '1 minute' WHERE org_id = $1 AND value_amount IS NOT NULL`, orgA, bob); err != nil {
		t.Fatal(err)
	}
	if up, down := order(bob, "sort=value"), order(bob, "sort=value&dir=desc"); up != "Ann Ben" || up != down {
		t.Errorf("an agent orders by a value they cannot see: %q %q", up, down)
	}

	export := func(user, query string) (int, string) {
		t.Helper()
		status, csv := e.raw(user, orgA, "GET", "/api/v1/leads/export?view=1"+query, nil, nil)
		return status, string(csv)
	}
	for query, want := range map[string][]string{"": {"Ann", "Ben", "Cat"}, "&stage=New": {"Ben"}, "&q=example": {"Ann", "Cat"}, "&assignee=unassigned": {"Cat"}, "&stage=Qualified": nil} {
		status, csv := export(alice, query)
		if lines := strings.Count(strings.TrimSpace(csv), "\n"); status != 200 || lines != len(want) {
			t.Errorf("export %q: %d, %d leads: %s", query, status, lines, csv)
		}
		for _, name := range want {
			if !strings.Contains(csv, "\n"+name+",") {
				t.Errorf("export %q has no %s: %s", query, name, csv)
			}
		}
	}
	if status, _ := export(bob, ""); status != 403 {
		t.Errorf("an agent exports the view: %d", status)
	}
	if status, _ := export(dave, ""); status != 403 {
		t.Errorf("a team lead exports the whole agency's view: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/protection", map[string]any{"managers_export": true})
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2 WHERE org_id = $1 AND name = 'Ben'`, orgA, teamT); err != nil {
		t.Fatal(err)
	}
	if status, csv := export(dave, "&team_id="+teamT); status != 200 || !strings.Contains(csv, "\nBen,") || strings.Count(strings.TrimSpace(csv), "\n") != 1 {
		t.Errorf("a team lead's own team, and nobody else's leads: %d %s", status, csv)
	}
	var kept string
	if err := e.admin.QueryRow(ctx, `SELECT filters::text FROM crm.lead_exports WHERE filters->>'searched' = 'true'`).Scan(&kept); err != nil || strings.Contains(kept, "example") {
		t.Errorf("the record of an export: %s %v", kept, err)
	}
}

// A lead's page tells what was changed on it, its deal and its handoffs: who, when, from what to what.
func TestALeadsHistoryTellsWhatChanged(t *testing.T) {
	e := newEnv(t)
	e.seed()
	lead, deal := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "512-555-0177", "assignee_id": bob}), "applied")
	e.want(e.op(alice, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"stage": "Contacted"}, "base": map[string]any{"stage": "New"}}), "applied")
	e.want(e.op(alice, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"phone": "512-555-0188", "value_amount": 5000}, "base": map[string]any{"phone": "512-555-0177", "value_amount": nil}}), "applied")
	e.want(e.op(alice, orgA, "deal.create", map[string]any{"id": deal, "lead_id": lead, "amount": 120000}), "applied")
	e.want(e.op(alice, orgA, "deal.update", map[string]any{"id": deal, "changes": map[string]any{"amount": 130000}, "base": map[string]any{"amount": 120000}}), "applied")

	read := func(user, org string) (int, []map[string]any) {
		t.Helper()
		status, body := e.call(user, org, "GET", "/api/v1/leads/"+lead+"/history", nil)
		var events []map[string]any
		list, _ := body["events"].([]any)
		for _, item := range list {
			events = append(events, item.(map[string]any))
		}
		return status, events
	}
	find := func(events []map[string]any, action string) map[string]any {
		for _, event := range events {
			if event["action"] == action {
				return event
			}
		}
		return nil
	}
	status, events := read(alice, orgA)
	if status != 200 || len(events) != 5 || events[0]["action"] != "deal.updated" || events[4]["action"] != "lead.created" {
		t.Fatalf("the owner reads: %d %v", status, events)
	}
	if moved := find(events, "lead.stage_changed"); fmt.Sprint(moved["was"], moved["now"], moved["changed"]) != "map[stage:New] map[stage:Contacted] []" || moved["actor_id"] != alice {
		t.Fatalf("a stage change: %v", moved)
	}
	if edited := find(events, "lead.updated"); fmt.Sprint(edited["was"], edited["changed"]) != "map[] [phone value_amount]" {
		t.Fatalf("other fields are only named: %v", edited)
	}
	if changed := find(events, "deal.updated"); fmt.Sprint(changed["was"], changed["now"]) != "map[amount:120000] map[amount:130000]" {
		t.Fatalf("a deal's change: %v", changed)
	}
	// The agent sees the lead's own changes: no money, no number.
	status, events = read(bob, orgA)
	if text := fmt.Sprint(events); status != 200 || len(events) != 3 || find(events, "deal.created") != nil || strings.Contains(text, "value_amount") || strings.Contains(text, "0188") {
		t.Fatalf("the agent reads: %d %v", status, events)
	}
	if status, _ := read(carol, orgB); status != 404 {
		t.Fatalf("another agency reads it: %d", status)
	}
}
