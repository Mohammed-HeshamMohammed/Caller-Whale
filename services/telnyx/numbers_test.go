package telnyx

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Step 21, part A: team numbers and the agency's default (D116); a lead keeps the number it knows (D117); calls and texts only in the
// allowed hours, which the agency can shorten (D151); agents' status (D152); who an incoming call rings (D150).
func TestTeamNumbersHoursStatusAndInboundRinging(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	teamA, teamB := newUUID(), newUUID()
	agent, other, teamLead := newUUID(), newUUID(), newUUID()
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
	for _, u := range []string{agent, other, teamLead} {
		rules.grants[u+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message"}}
	}
	// The agency's default number and team A's own.
	if status, out := e.giveNumber("+15125550200", map[string]any{"user_id": e.user, "default": true}); status != 200 {
		t.Fatalf("default number: %d %v", status, out)
	}
	if status, out := e.giveNumber("+15125550300", map[string]any{"user_id": teamLead, "team_id": teamA}); status != 200 {
		t.Fatalf("team number: %d %v", status, out)
	}
	lead := e.addLead("+15125556666")
	e.crm.mu.Lock()
	e.crm.leads[lead].TeamID = teamA
	e.crm.mu.Unlock()
	info, _ := e.crm.lead(ctx, e.org, e.user, lead)
	sc := scope{userID: e.user, orgID: e.org}
	if from, _ := e.s.numberFor(ctx, sc, info, "", "texts"); from != "+15125550300" {
		t.Fatalf("a team's lead is texted from the team's number: %s", from)
	}
	info.TeamID = teamB
	if from, _ := e.s.numberFor(ctx, sc, info, "", "texts"); from != "+15125550200" {
		t.Fatalf("a team without a number uses the agency's default: %s", from)
	}
	// The lead texted team A's number before moving to team B: it keeps that number.
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125556666", "to": "+15125550300", "text": "Hi"})
	e.sim.drain()
	if from, _ := e.s.numberFor(ctx, sc, info, "", "texts"); from != "+15125550300" {
		t.Fatalf("a moved lead keeps the number it knows: %s", from)
	}

	// Hours, in the lead's own time (a 512 number: Chicago): not at 22:00; the agency may shorten them, never lengthen.
	day := e.now()
	chicago, _ := time.LoadLocation("America/Chicago")
	e.setClock(time.Date(day.Year(), day.Month(), day.Day(), 22, 0, 0, 0, chicago))
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Late"}); status != 409 || out["error"].(map[string]any)["code"] != "outside_hours" {
		t.Fatalf("a text at 22:00: %d %v", status, out)
	}
	if status, _ := e.call("PUT", "/api/v1/sms/settings", map[string]any{"contact_from": 7, "contact_until": 21}); status != 400 {
		t.Fatalf("hours longer than allowed: %d", status)
	}
	if status, _ := e.call("PUT", "/api/v1/sms/settings", map[string]any{"contact_from": 9, "contact_until": 17}); status != 200 {
		t.Fatalf("shorter hours: %d", status)
	}
	e.setClock(time.Date(day.Year(), day.Month(), day.Day(), 18, 0, 0, 0, chicago))
	if status, _ := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Evening"}); status != 409 {
		t.Fatalf("a text after the agency's own hours: %d", status)
	}
	e.setClock(time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, chicago))

	// Status, and who an incoming call from the lead rings: its agent, else the team's available agents, then its leads.
	e.crm.mu.Lock()
	e.crm.leads[lead].AssigneeID, e.crm.leads[lead].TeamAgents, e.crm.leads[lead].TeamLeads = agent, []string{other}, []string{teamLead}
	e.crm.mu.Unlock()
	for _, u := range []string{agent, other, teamLead} {
		if _, err := e.s.st.db.Exec(ctx, `INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, $2, $3)`, u, "cred-"+u[:4], "agent"+u[:4]); err != nil {
			t.Fatal(err)
		}
	}
	if status, _ := e.callAs(agent, "PUT", "/api/v1/status", map[string]any{"status": "on_call"}); status != 400 {
		t.Fatalf("setting on a call by hand: %d", status)
	}
	ring := func() string {
		from, _ := e.crm.caller(ctx, e.org, e.user, "+15125556666")
		target, err := e.s.inboundTarget(ctx, e.org, e.user, from, nil)
		if err != nil {
			t.Fatal(err)
		}
		return target
	}
	if ring() != "" {
		t.Fatal("nobody available: voicemail")
	}
	e.callAs(teamLead, "PUT", "/api/v1/status", map[string]any{"status": "available"})
	e.crm.mu.Lock()
	told := e.crm.statuses[teamLead]
	e.crm.mu.Unlock()
	if told != "available" {
		t.Fatalf("the CRM is told the status for attendance: %q", told)
	}
	if ring() != teamLead {
		t.Fatal("only the team's lead is available")
	}
	e.callAs(other, "PUT", "/api/v1/status", map[string]any{"status": "available"})
	if ring() != other {
		t.Fatal("the team's other agent before its lead")
	}
	e.callAs(agent, "PUT", "/api/v1/status", map[string]any{"status": "available"})
	if ring() != agent {
		t.Fatal("the lead's own agent first")
	}
	// TEL-19: an available person who has since left the workspace, or lost the right to call, is passed over.
	rules.grants[agent+"|"+e.org] = grantReply{Code: "not_member", Reason: "You are not in this workspace."}
	if got := ring(); got != other {
		t.Fatalf("a removed agent is rung: %q", got)
	}
	rules.grants[other+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"message"}}
	if got := ring(); got != teamLead {
		t.Fatalf("someone who may not call is rung: %q", got)
	}
	rules.grants[agent+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message"}}
	rules.grants[other+"|"+e.org] = rules.grants[agent+"|"+e.org]
	_, statuses := e.call("GET", "/api/v1/status", nil)
	if len(statuses["people"].([]any)) != 3 {
		t.Fatalf("the owner sees everyone's status: %v", statuses)
	}
	if _, mine := e.callAs(agent, "GET", "/api/v1/status", nil); len(mine["people"].([]any)) != 1 || mine["mine"].(map[string]any)["user_id"] != agent || mine["no_number"] != false {
		t.Fatalf("an agent sees their own: %v", mine)
	}
	// Whoever sees several people is told which status is their own: the first of the list may be somebody else's.
	for _, who := range []string{teamLead, other} {
		if _, out := e.callAs(who, "GET", "/api/v1/status", nil); out["mine"].(map[string]any)["user_id"] != who {
			t.Fatalf("%s got somebody else's status as their own: %v", who, out["mine"])
		}
	}
	// A team lead sees the people of the teams they lead, and no one of another team.
	g = rules.grants[teamLead+"|"+e.org]
	g.ManagedTeamIDs = []string{teamA}
	rules.grants[teamLead+"|"+e.org] = g
	g.ManagedTeamIDs, g.TeamIDs = nil, []string{teamA}
	rules.grants[agent+"|"+e.org] = g
	g.TeamIDs = []string{teamB}
	rules.grants[other+"|"+e.org] = g
	_, seen := e.callAs(teamLead, "GET", "/api/v1/status", nil)
	if text := fmt.Sprint(seen["people"]); len(seen["people"].([]any)) != 2 || !strings.Contains(text, agent) || !strings.Contains(text, teamLead) {
		t.Fatalf("a team lead sees their team: %v", seen["people"])
	}
	// Someone moved to another team leaves the lead's list within a minute.
	rules.grants[agent+"|"+e.org] = g
	e.advance(time.Minute)
	if _, seen = e.callAs(teamLead, "GET", "/api/v1/status", nil); len(seen["people"].([]any)) != 1 {
		t.Fatalf("a team lead sees someone who left their team: %v", seen["people"])
	}
	// With every number taken away there is nothing to call from, and the page can say so before somebody tries.
	if _, err := e.s.st.db.Exec(t.Context(), "DELETE FROM numbers"); err != nil {
		t.Fatal(err)
	}
	e.s.cfg.fromNumber = "" // nor one of Caller Whale's own for everybody
	if _, out := e.callAs(agent, "GET", "/api/v1/status", nil); out["no_number"] != true {
		t.Fatalf("an agency without a number: %v", out)
	}
}

// TEL-28 review: a status change made while the CRM is down reaches it later, in order and with the time it was made; it was
// only logged and lost, and the CRM's attendance and timesheets are made of these changes.
func TestAStatusChangeReachesTheCRMAfterAnOutage(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	start := e.now()
	e.crm.mu.Lock()
	e.crm.statusDown = true
	e.crm.mu.Unlock()
	if status, _ := e.call("PUT", "/api/v1/status", map[string]any{"status": "available"}); status != 200 {
		t.Fatalf("setting a status while the CRM is down: %d", status)
	}
	e.advance(10 * time.Minute)
	e.call("PUT", "/api/v1/status", map[string]any{"status": "break"})
	e.crm.mu.Lock()
	e.crm.statusDown = false
	e.crm.mu.Unlock()
	e.advance(5 * time.Minute)
	if err := e.s.sendStatuses(ctx, "", ""); err != nil {
		t.Fatal(err)
	}
	e.crm.mu.Lock()
	got := strings.Join(e.crm.statusLog, " ")
	e.crm.mu.Unlock()
	want := "available@" + start.UTC().Format("15:04") + " break@" + start.Add(10*time.Minute).UTC().Format("15:04")
	if got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}
	var left int
	_ = e.s.st.db.QueryRow(ctx, `SELECT count(*) FROM waiting_statuses`).Scan(&left)
	if left != 0 {
		t.Fatalf("%d status changes still waiting", left)
	}
}

// Local presence: after the number a lead knows and its team's, a lead is called from the agency's number with its own area code,
// else one in its time zone, else the default; the owner or an admin can switch it off.
func TestALeadIsCalledFromTheAgencysNumberNearestThem(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
	agent := newUUID()
	rules.grants[agent+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message"}}
	for _, n := range []struct {
		number string
		body   map[string]any
	}{
		{"+15125550200", map[string]any{"user_id": e.user, "default": true}}, // Austin, Central time
		{"+12125550300", map[string]any{"user_id": e.user}},                  // New York, Eastern time
		{"+13105550400", map[string]any{"user_id": e.user}},                  // Los Angeles, Pacific time
	} {
		if status, out := e.giveNumber(n.number, n.body); status != 200 {
			t.Fatalf("number %s: %d %v", n.number, status, out)
		}
	}
	sc := scope{userID: e.user, orgID: e.org}
	from := func(phone string) string {
		t.Helper()
		got, err := e.s.numberFor(ctx, sc, leadInfo{Phone: phone}, "", "calls")
		if err != nil {
			t.Fatalf("numberFor %s: %v", phone, err)
		}
		return got
	}
	for phone, want := range map[string]string{
		"+12125556666":  "+12125550300", // the same area code
		"+13055556666":  "+12125550300", // Miami: Eastern time, like New York
		"+14155556666":  "+13105550400", // San Francisco: Pacific time, like Los Angeles
		"+16125556666":  "+15125550200", // Minneapolis: Central time; the default is there too
		"+447700900123": "+15125550200", // abroad: the default
	} {
		if got := from(phone); got != want {
			t.Fatalf("a lead on %s is called from %s, want %s", phone, got, want)
		}
	}
	// A team's own number still comes before a nearer one.
	team := newUUID()
	if status, out := e.giveNumber("+17025550500", map[string]any{"user_id": e.user, "team_id": team}); status != 200 {
		t.Fatalf("team number: %d %v", status, out)
	}
	if got, _ := e.s.numberFor(ctx, sc, leadInfo{Phone: "+12125556666", TeamID: team}, "", "calls"); got != "+17025550500" {
		t.Fatalf("a team's lead is called from the team's number: %s", got)
	}
	// Only the owner or an admin switches it off; then the default comes first again.
	if status, _ := e.callAs(agent, "PUT", "/api/v1/sms/settings", map[string]any{"local_presence": false}); status != 403 {
		t.Fatalf("an agent switches local presence off: %d", status)
	}
	if status, out := e.call("PUT", "/api/v1/sms/settings", map[string]any{"local_presence": false}); status != 200 {
		t.Fatalf("switching local presence off: %d %v", status, out)
	}
	if got := from("+12125556666"); got != "+15125550200" {
		t.Fatalf("with local presence off, a New York lead is called from %s, want the default", got)
	}
}

// D427: only someone Taking calls places a call. Break, Meeting and Off are refused with what to do; back on Taking calls, it goes.
func TestOnlySomeoneTakingCallsPlacesACall(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125557777")
	for _, status := range []string{"break", "meeting", "off"} {
		if code, _ := e.call("PUT", "/api/v1/status", map[string]any{"status": status}); code != 200 {
			t.Fatalf("setting %s: %d", status, code)
		}
		code, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead})
		if code != 409 || !strings.Contains(fmt.Sprint(out), "Taking calls") {
			t.Fatalf("a call while %s: %d %v", status, code, out)
		}
	}
	e.call("PUT", "/api/v1/status", map[string]any{"status": "available"})
	if code, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); code != 200 {
		t.Fatalf("a call while taking calls: %d %v", code, out)
	}
}
