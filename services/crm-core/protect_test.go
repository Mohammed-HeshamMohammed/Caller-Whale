package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// Step 30: agents see masked numbers unless the owner shows their team full numbers, and cannot change a number they see masked; team
// leads always see them (D163); exports by the owner and admins, by team leads only for their teams when allowed, never by agents, each
// recorded (D162); who opened a lead (D165, D264); far more opening than usual is flagged and slowed (D164).
func TestProtectingLeads(t *testing.T) {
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
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"manager"}}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "(512) 555-0901"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2, assignee_id = $3 WHERE id = $1`, lead, teamT, bob); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, agent_id, phone, outcome, meaning, occurred_at) VALUES ($1, $2, $3, '(512) 555-0901', 'No answer', 'no_answer', now())`, orgA, lead, bob); err != nil {
		t.Fatal(err)
	}
	details := func(user string) (string, string) {
		_, out := e.call(user, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil)
		l := out["leads"].([]any)[0].(map[string]any)
		c := out["calls"].([]any)[0].(map[string]any)
		return l["phone"].(string), c["phone"].(string)
	}
	if phone, call := details(bob); phone != "••• 0901" || call != "••• 0901" {
		t.Fatalf("the agent sees: %q %q", phone, call)
	}
	if phone, _ := details(dave); phone != "(512) 555-0901" {
		t.Fatalf("the team's lead sees: %q", phone)
	}
	_, snap := e.call(bob, orgA, "GET", "/sync/snapshot", nil)
	for _, l := range snap["leads"].([]any) {
		if strings.Contains(l.(map[string]any)["phone"].(string), "555") {
			t.Fatal("the snapshot shows the agent a full number")
		}
	}
	if out := e.op(bob, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"phone": "512-555-0000"}}); out["status"] != "rejected" {
		t.Fatalf("an agent changes a number they see masked: %v", out)
	}
	// A call logged from the agent's device with the masked number keeps the real one.
	calls := func() (n int) {
		if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.call_events WHERE lead_id = $1`, lead).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := calls()
	logged := e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "No answer", "phone": "••• 0901"}), "applied")
	if calls() != before+1 {
		t.Fatal("logging a call saved no call")
	}
	// ...and the answer shows the agent the call as they see the lead: masked (CRM-29 review).
	shownPhones := func(res map[string]any) (string, string) {
		c, _ := res["call"].(map[string]any)
		l, _ := res["lead"].(map[string]any)
		return asString(c["phone"]), asString(l["phone"])
	}
	if call, l := shownPhones(logged); call != "••• 0901" || l != "••• 0901" {
		t.Fatalf("logging a call showed the agent: %q %q", call, l)
	}
	var stored string
	if err := e.admin.QueryRow(ctx, `SELECT phone FROM crm.call_events WHERE lead_id = $1 ORDER BY received_at DESC LIMIT 1`, lead).Scan(&stored); err != nil || stored != "(512) 555-0901" {
		t.Fatalf("the logged call's number: %q %v", stored, err)
	}
	// A call the dialer logged for the agent keeps its first answer with the full number; the agent replaying that operation id
	// gets it masked (CRM-29 review).
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	dialed := newID(t)
	body, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "operation_id": dialed, "payload": map[string]any{"lead_id": lead, "outcome": "No answer", "phone": "+15125550901"}})
	req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/calls", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var fromDialer map[string]any
	_ = json.NewDecoder(res.Body).Decode(&fromDialer)
	res.Body.Close()
	if call, _ := shownPhones(e.want(fromDialer, "applied")); !strings.Contains(call, "555") {
		t.Fatalf("the dialer's answer: %v", fromDialer)
	}
	if call, l := shownPhones(e.want(e.opWith(bob, orgA, "lead.update", map[string]any{}, dialed), "duplicate")); call != "••• 0901" || l != "••• 0901" {
		t.Fatalf("replaying the dialer's call showed the agent: %q %q", call, l)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/teams/"+teamT+"/full-numbers", map[string]any{"on": true}); status != 403 {
		t.Fatalf("a team lead shows full numbers: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/teams/"+teamT+"/full-numbers", map[string]any{"on": true})
	if phone, _ := details(bob); phone != "(512) 555-0901" {
		t.Fatalf("full numbers for the team: %q", phone)
	}

	// Exports.
	if status, _ := e.raw(bob, orgA, "GET", "/api/v1/leads/export", nil, nil); status != 403 {
		t.Fatalf("an agent exports: %d", status)
	}
	if status, _ := e.raw(dave, orgA, "GET", "/api/v1/leads/export?team_id="+teamT, nil, nil); status != 403 {
		t.Fatalf("a team lead exports before the owner allows it: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/protection", map[string]any{"managers_export": true})
	if status, _ := e.raw(dave, orgA, "GET", "/api/v1/leads/export", nil, nil); status != 403 {
		t.Fatalf("a team lead exports the whole agency: %d", status)
	}
	status, csv := e.raw(dave, orgA, "GET", "/api/v1/leads/export?team_id="+teamT, nil, nil)
	if status != 200 || !strings.Contains(string(csv), "Pat,(512) 555-0901") {
		t.Fatalf("export: %d %s", status, csv)
	}
	if _, out := e.call(alice, orgA, "GET", "/api/v1/exports", nil); len(out["exports"].([]any)) != 1 {
		t.Fatalf("the record of exports: %v", out)
	}
	// CRM-36: a call list for the exports service is the same export, with the next action and blocked calls, kept as its kind.
	if status, _ := e.raw(alice, orgA, "GET", "/api/v1/leads/export?kind=labels", nil, nil); status != 400 {
		t.Fatalf("an unknown kind: %d", status)
	}
	if status, csv := e.raw(alice, orgA, "GET", "/api/v1/leads/export?kind=call_list", nil, nil); status != 200 || !strings.Contains(strings.SplitN(string(csv), "\n", 2)[0], ",next_action,calls_blocked") {
		t.Fatalf("call list export: %d %s", status, csv)
	}
	var kinds []string
	if err := e.admin.QueryRow(ctx, `SELECT array_agg(filters->>'kind' ORDER BY at) FROM crm.lead_exports`).Scan(&kinds); err != nil || !slices.Equal(kinds, []string{"leads", "call_list"}) {
		t.Fatalf("the kinds recorded: %v %v", kinds, err)
	}

	// Who opened the lead, and what a person looked at.
	if _, out := e.call(alice, orgA, "GET", "/api/v1/leads/"+lead+"/views", nil); len(out["views"].([]any)) < 2 {
		t.Fatalf("the lead's views: %v", out)
	}
	if status, _ := e.call(bob, orgA, "GET", "/api/v1/leads/"+lead+"/views", nil); status != 403 {
		t.Fatalf("an agent reads the views: %d", status)
	}
	if _, out := e.call(alice, orgA, "GET", "/api/v1/people/"+dave+"/views", nil); len(out["views"].([]any)) != 1 || len(out["exports"].([]any)) != 1 {
		t.Fatalf("what the team lead looked at: %v", out)
	}

	// Far more than usual: flagged and slowed.
	floor, delay := accessFloor, slowDelay
	accessFloor, slowDelay = 5, 0
	defer func() { accessFloor, slowDelay = floor, delay }()
	const carl = "55555555-5555-4555-8555-555555555555"
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: carl, Roles: []string{"admin"}}, {UserID: dave, Roles: []string{"manager"}}, {UserID: bob, Roles: []string{"caller"}}}
	e.rules.mu.Unlock()
	var notices []map[string]any
	e.s.noticer = func(_ context.Context, n map[string]any) error {
		notices = append(notices, n)
		return nil
	}
	for i := 0; i < 6; i++ {
		details(bob)
	}
	// CRM-11: the owner and admins get one notice for the alert, linking to the alerts; the person flagged and the team lead do not.
	if len(notices) != 1 {
		t.Fatalf("notices: %v", notices)
	}
	if n := notices[0]; !slices.Equal(n["user_ids"].([]string), []string{alice, carl}) || n["category"] != "work" || n["org_id"] != orgA || n["kind"] != "access.unusual" || n["link"] != "settings/protection" {
		t.Fatalf("notice: %v", n)
	}
	_, alerts := e.call(alice, orgA, "GET", "/api/v1/protection/alerts", nil)
	if list := alerts["alerts"].([]any); len(list) != 1 || list[0].(map[string]any)["user_id"] != bob {
		t.Fatalf("alerts: %v", alerts)
	}

	// A "phone" that is really a formula (a list brought in holds any text) is kept as text; a number written +1... is not touched
	// (CRM-29 review). Typed in, it is refused.
	formula := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"name": "Mallory", "phone": `=HYPERLINK("http://x",5125550199)`}), "rejected")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": formula, "name": "Mallory", "phone": "5125550199"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET phone = '=HYPERLINK("http://x",5125550199)' WHERE id = $1`, formula); err != nil {
		t.Fatal(err)
	}
	plus := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": plus, "name": "Plus", "phone": "+1 512 555 0198"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2 WHERE id = ANY($1::uuid[])`, []string{formula, plus}, teamT); err != nil {
		t.Fatal(err)
	}
	if status, out := e.raw(alice, orgA, "GET", "/api/v1/leads/export", nil, nil); status != 200 || !strings.Contains(string(out), `Mallory,"'=HYPERLINK(`) || !strings.Contains(string(out), "Plus,+1 512 555 0198") {
		t.Fatalf("formula phones in an export: %d %s", status, out)
	}

	// CRM-35 review: a cell starting with a tab or a carriage return is kept as text too; an export cut at its most says so in its
	// record, never quietly.
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET name = E'\t=1+1', email = E'\r=2+2', next_action = '  =3+3' WHERE id = $1`, plus); err != nil {
		t.Fatal(err)
	}
	if status, out := e.raw(alice, orgA, "GET", "/api/v1/leads/export", nil, nil); status != 200 || !strings.Contains(string(out), "\n'\t=1+1,") || !strings.Contains(string(out), "\"'\r=2+2\"") ||
		!strings.Contains(string(out), ",'  =3+3,") {
		t.Fatalf("a tab or a carriage return first: %d %q", status, out)
	}
	most := exportMax
	exportMax = 1
	defer func() { exportMax = most }()
	if status, out := e.raw(alice, orgA, "GET", "/api/v1/leads/export", nil, nil); status != 200 || strings.Count(strings.TrimSpace(string(out)), "\n") != 1 {
		t.Fatalf("an export of one lead at most: %d %s", status, out)
	}
	var cut string
	if err := e.admin.QueryRow(ctx, `SELECT coalesce(filters->>'cut_at', '') FROM crm.lead_exports ORDER BY at DESC LIMIT 1`).Scan(&cut); err != nil || cut != "1" {
		t.Fatalf("the cut export's record: %q %v", cut, err)
	}
}
