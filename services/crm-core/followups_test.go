package crm

import (
	"context"
	"testing"
	"time"
)

const (
	dave  = "44444444-4444-4444-8444-444444444444"
	teamT = "aaaaaaaa-0000-4000-8000-0000000000f1"
)

// followUpTeam puts Bob (a caller) and Dave (its lead) in one team, with Carol who takes its handoffs. Alice owns the agency.
func (e *env) followUpTeam() {
	e.t.Helper()
	e.seed()
	e.rules.mu.Lock()
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave, ManagerIDs: []string{dave}}}}
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: dave, Roles: []string{"manager"}, TeamIDs: []string{teamT}},
		{UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}}, {UserID: carol, Roles: []string{"closer"}, TeamIDs: []string{teamT}}}
	e.rules.grants[alice+"|"+orgA] = owner()
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team"}, TeamIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "assign", "accept", "call", "rules"}, Roles: []string{"manager"}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "handoff", "call"}, Roles: []string{"caller"}}
	e.rules.grants[carol+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "accept", "call"}, Roles: []string{"closer"}}
	e.rules.mu.Unlock()
	if status, _ := e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil); status != 200 { // the CRM's copy of the team
		e.t.Fatal("the teams")
	}
}

func (e *env) setRules(rules map[string]any) {
	e.t.Helper()
	if status, out := e.call(alice, orgA, "PUT", "/api/v1/follow-up-rules", rules); status != 200 {
		e.t.Fatalf("setting %v: %d %v", rules, status, out)
	}
}

func (e *env) openTasks(lead, title string) (n int) {
	e.t.Helper()
	if err := e.admin.QueryRow(context.Background(), `SELECT count(*) FROM crm.tasks WHERE lead_id = $1 AND title LIKE $2 AND done_at IS NULL`, lead, title).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func TestTheOwnerSetsTheFollowUpRules(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	if status, out := e.call(bob, orgA, "GET", "/api/v1/follow-up-rules", nil); status != 200 || out["missed_call_days"] != 1.0 || out["handoff_wait_hours"] != 24.0 || out["qualified_task"] != false || out["can_change"] != false {
		t.Fatalf("as they start: %d %v", status, out)
	}
	for _, who := range []string{bob, dave} { // a team lead sets rules for their team, never for the agency
		if status, _ := e.call(who, orgA, "PUT", "/api/v1/follow-up-rules", map[string]any{"missed_call_days": 3}); status != 403 {
			t.Fatalf("%s changing them: %d", who, status)
		}
	}
	for _, wrong := range []map[string]any{{"missed_call_days": 31}, {"missed_call_days": -1}, {"handoff_wait_hours": 337}} {
		if status, _ := e.call(alice, orgA, "PUT", "/api/v1/follow-up-rules", wrong); status != 400 {
			t.Fatalf("%v: %d", wrong, status)
		}
	}
	e.setRules(map[string]any{"missed_call_days": 3})
	if status, out := e.call(alice, orgA, "GET", "/api/v1/follow-up-rules", nil); status != 200 || out["missed_call_days"] != 3.0 || out["handoff_wait_hours"] != 24.0 || out["can_change"] != true {
		t.Fatalf("one changed, the others kept: %v", out)
	}
	// Another agency keeps its own.
	var other int
	if err := e.admin.QueryRow(context.Background(), `SELECT count(*) FROM crm.orgs WHERE id <> $1 AND missed_call_days <> 1`, orgA).Scan(&other); err != nil || other != 0 {
		t.Fatalf("other agencies changed: %d %v", other, err)
	}
}

func TestAMissedCallIsTriedAgainAsTheAgencySays(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	ctx := context.Background()
	call := func(outcome string) (days int, planned bool, lead string) {
		t.Helper()
		lead = newID(t)
		e.want(e.op(bob, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat"}), "applied")
		e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": outcome}), "applied")
		var next *time.Time
		if err := e.admin.QueryRow(ctx, `SELECT next_action_at FROM crm.leads WHERE id = $1`, lead).Scan(&next); err != nil {
			t.Fatal(err)
		}
		if next == nil {
			return 0, false, lead
		}
		return int(time.Until(*next).Hours()/24 + 0.5), true, lead
	}
	if days, _, lead := call("Voicemail"); days != 1 || e.openTasks(lead, "Try again%") != 1 {
		t.Fatalf("as it always was: %d days", days)
	}
	e.setRules(map[string]any{"missed_call_days": 5})
	for _, outcome := range []string{"Voicemail", "Not available", "No answer", "Dead call"} {
		if days, _, lead := call(outcome); days != 5 || e.openTasks(lead, "Try again%") != 1 {
			t.Fatalf("%s: %d days", outcome, days)
		}
	}
	if days, _, _ := call("Not interested"); days != 90 {
		t.Fatalf("someone who answered keeps their own time: %d days", days)
	}
	e.setRules(map[string]any{"missed_call_days": 0})
	if _, planned, lead := call("No answer"); planned || e.openTasks(lead, "%") != 0 {
		t.Fatal("the rule is off, and a next try was planned")
	}
}

func TestAWaitingHandoffIsToldToTheTeamsLead(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	ctx := context.Background()
	waiting := "The handoff of Pat is still waiting"
	ask := func(to string) (lead, id string) {
		t.Helper()
		lead = newID(t)
		e.want(e.op(bob, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat"}), "applied")
		if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2 WHERE id = $1`, lead, teamT); err != nil {
			t.Fatal(err)
		}
		return lead, e.want(e.op(bob, orgA, "handoff.request", map[string]any{"lead_id": lead, "to_user": to, "note": "Wants an offer"}), "applied")["id"].(string)
	}
	after := func(hours int) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, `UPDATE crm.handoff_waits SET asked_at = now() - make_interval(hours => $1)`, hours); err != nil {
			t.Fatal(err)
		}
		if err := e.s.checkHandoffWaits(ctx); err != nil {
			t.Fatal(err)
		}
	}
	told := func(lead string) (who string) {
		t.Helper()
		_ = e.admin.QueryRow(ctx, `SELECT coalesce(string_agg(assignee_id::text, ','), '') FROM crm.tasks WHERE lead_id = $1 AND title = $2 AND done_at IS NULL`, lead, waiting).Scan(&who)
		return who
	}
	lead, id := ask(carol)
	after(23)
	if who := told(lead); who != "" {
		t.Fatalf("told early: %s", who)
	}
	after(25)
	after(26) // and once only
	if who := told(lead); who != dave {
		t.Fatalf("told %q, want the team's lead", who)
	}
	// Accepting it closes that task: it must not follow the lead to the closer.
	e.want(e.op(carol, orgA, "handoff.decide", map[string]any{"id": id, "decision": "accept"}), "applied")
	if who := told(lead); who != "" {
		t.Fatalf("still open after the answer, with %s", who)
	}

	// The lead is the one it waits for: the owner is told instead.
	lead, id = ask(dave)
	after(25)
	if who := told(lead); who != alice {
		t.Fatalf("told %q, want the owner", who)
	}
	e.want(e.op(dave, orgA, "handoff.decide", map[string]any{"id": id, "decision": "decline"}), "applied")

	// Off, and on again with a shorter wait.
	e.setRules(map[string]any{"handoff_wait_hours": 0})
	lead, _ = ask(carol)
	after(300)
	if who := told(lead); who != "" {
		t.Fatalf("the rule is off, and %s was told", who)
	}
	e.setRules(map[string]any{"handoff_wait_hours": 2})
	after(3)
	if who := told(lead); who != dave {
		t.Fatalf("on again: told %q", who)
	}
	var left int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.handoff_waits`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("only the open one still waits: %d %v", left, err)
	}
}

func TestAQualifiedLeadGetsATask(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	add := func() string {
		t.Helper()
		lead := newID(t)
		e.want(e.op(bob, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat"}), "applied")
		return lead
	}
	qualify := func(lead, stage string) {
		t.Helper()
		e.want(e.op(bob, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"stage": stage}}), "applied")
	}
	lead := add()
	qualify(lead, "Qualified")
	if n := e.openTasks(lead, "Start the deal%"); n != 0 {
		t.Fatalf("the rule starts off: %d", n)
	}
	e.setRules(map[string]any{"qualified_task": true})
	lead = add()
	qualify(lead, "Qualified")
	qualify(lead, "Interested")
	qualify(lead, "Qualified") // it still has the first one
	if n := e.openTasks(lead, "Start the deal: Pat"); n != 1 {
		t.Fatalf("by hand: %d", n)
	}
	lead = add()
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Transfer"}), "applied")
	if n := e.openTasks(lead, "Start the deal: Pat"); n != 1 {
		t.Fatalf("by a call: %d", n)
	}
	lead = add()
	id := e.want(e.op(bob, orgA, "handoff.request", map[string]any{"lead_id": lead, "to_user": alice, "note": "Wants an offer"}), "applied")["id"]
	e.want(e.op(alice, orgA, "handoff.decide", map[string]any{"id": id, "decision": "accept"}), "applied")
	var who string
	if err := e.admin.QueryRow(context.Background(), `SELECT assignee_id::text FROM crm.tasks WHERE lead_id = $1 AND title = 'Start the deal: Pat'`, lead).Scan(&who); err != nil || who != alice {
		t.Fatalf("by a handoff: %q %v", who, err)
	}
}

func TestTheWorkspacesTimeZone(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	ctx := context.Background()
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/reports/schedules", map[string]any{"frequency": "weekly"}); status != 200 {
		t.Fatal("a weekly report")
	}
	change := func(user string, body map[string]any) (int, map[string]any) {
		return e.call(user, orgA, "PATCH", "/api/v1/organization", body)
	}
	if status, _ := change(bob, map[string]any{"timezone": "America/New_York"}); status != 403 {
		t.Fatalf("a caller: %d", status)
	}
	for _, wrong := range []string{"", "Local", "Mars/Olympus", "../etc/passwd"} {
		if status, _ := change(alice, map[string]any{"timezone": wrong}); status != 400 {
			t.Fatalf("%q: %d", wrong, status)
		}
	}
	if status, _ := change(alice, map[string]any{}); status != 400 {
		t.Fatalf("nothing sent: %d", status)
	}
	_, before := change(alice, map[string]any{"name": "Blue Door"})
	if status, out := change(alice, map[string]any{"timezone": "America/New_York"}); status != 200 || out["timezone"] != "America/New_York" || out["name"] != "Blue Door" || before["timezone"] != "UTC" {
		t.Fatalf("the zone alone: %d %v", status, out)
	}
	_, me := e.call(alice, orgA, "GET", "/api/v1/me", nil)
	if org := me["organizations"].([]any)[0].(map[string]any); org["timezone"] != "America/New_York" || org["missed_call_days"] != 1.0 {
		t.Fatalf("what the app starts with: %v", org)
	}
	// Its weekly report now goes out as Monday starts in New York, not at midnight UTC.
	var scheduled, due time.Time
	if err := e.admin.QueryRow(ctx, `SELECT s.next_at, d.next_at FROM crm.report_schedules s JOIN crm.report_due d ON d.schedule_id = s.id`).Scan(&scheduled, &due); err != nil {
		t.Fatal(err)
	}
	newYork, _ := time.LoadLocation("America/New_York")
	if want := nextReport(time.Now(), newYork, "weekly"); want.In(newYork).Hour() != 0 || !scheduled.Equal(want) || !due.Equal(want) {
		t.Fatalf("the report is due %s and %s, want %s", scheduled, due, want)
	}
}
