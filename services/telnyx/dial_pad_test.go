package telnyx

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// typed places a call to a typed number as the person, and lets it end; wrap is how they say it went ("" leaves it to the carrier).
func (e *env) typed(phone, wrap string) *callRow {
	e.t.Helper()
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"phone": phone})
	if status != 200 {
		e.t.Fatalf("calling %s: %d %v", phone, status, out)
	}
	id := out["id"].(string)
	if wrap != "" {
		if status, out := e.call("POST", "/api/v1/calls/"+id+"/disposition", map[string]any{"outcome": wrap, "dnc_kind": "agency"}); status != 200 {
			e.t.Fatalf("disposition: %d %v", status, out)
		}
	}
	e.sim.drain()
	e.settle()
	return e.loadCall(id)
}

// D402: calls to numbers that are not leads are off until someone who manages callers turns them on, for everyone, a team or themself.
func TestTheDialPadIsOffUntilAManagerTurnsItOn(t *testing.T) {
	e := newEnv(t)
	owner, agent, teamLead, stranger := e.user, newUUID(), newUUID(), newUUID()
	team := newUUID()
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[owner+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[owner+"|"+e.org] = g
	rules.grants[agent+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call"}, TeamIDs: []string{team}}
	rules.grants[teamLead+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call"}, ManagedTeamIDs: []string{team}}
	rules.grants[stranger+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call"}, TeamIDs: []string{newUUID()}}
	on := func(user string) bool {
		t.Helper()
		status, out := e.callAs(user, "GET", "/api/v1/calls/dial-pad", nil)
		if status != 200 {
			t.Fatalf("reading it: %d %v", status, out)
		}
		return out["on"] == true
	}
	set := func(user string, ask map[string]any) int {
		status, _ := e.callAs(user, "PUT", "/api/v1/calls/dial-pad", ask)
		return status
	}
	for _, who := range []string{owner, agent, teamLead} {
		if on(who) {
			t.Fatal("it starts off, for the owner too")
		}
		if status, out := e.callAs(who, "POST", "/api/v1/calls", map[string]any{"phone": "(512) 555-0001"}); status != 403 || !strings.Contains(fmt.Sprint(out), "dial_pad_off") {
			t.Fatalf("a typed number while it is off: %d %v", status, out)
		}
	}
	// A caller turns on nothing; a team's lead their own team and themself, nobody else's.
	for _, ask := range []map[string]any{{"for": "everyone", "on": true}, {"for": "team", "team_id": team, "on": true}, {"for": "me", "on": true}} {
		if status := set(agent, ask); status != 403 {
			t.Fatalf("a caller sets %v: %d", ask, status)
		}
	}
	if a, b := set(teamLead, map[string]any{"for": "everyone", "on": true}), set(teamLead, map[string]any{"for": "team", "team_id": newUUID(), "on": true}); a != 403 || b != 403 {
		t.Fatalf("a team lead past their team: %d %d", a, b)
	}
	if status := set(teamLead, map[string]any{"for": "me", "on": true}); status != 200 || !on(teamLead) || on(agent) {
		t.Fatalf("a team lead for themself: %d", status)
	}
	if status := set(teamLead, map[string]any{"for": "team", "team_id": team, "on": true}); status != 200 || !on(agent) || on(stranger) || on(owner) {
		t.Fatalf("a team lead for their team: %d", status)
	}
	if _, out := e.callAs(owner, "GET", "/api/v1/calls/dial-pad", nil); fmt.Sprint(out["teams"]) != "["+team+"]" || out["everyone"] != false || out["me"] != false {
		t.Fatalf("what the owner sees: %v", out)
	}
	if status := set(owner, map[string]any{"for": "everyone", "on": true}); status != 200 || !on(stranger) {
		t.Fatalf("the owner for everyone: %d", status)
	}
	if status := set(owner, map[string]any{"for": "everyone", "on": false}); status != 200 || on(stranger) || !on(agent) {
		t.Fatalf("turning it off for everyone leaves the team's: %d", status)
	}
}

// A typed number is dialled without machine detection, kept without a lead, and its minutes are charged to the person.
func TestATypedNumberIsCalledAndCharged(t *testing.T) {
	e := newEnv(t)
	fake := &fakeBudgets{monthly: map[string]int{}, used: map[string]int{}, charged: map[string]int{}}
	e.s.budget = fake
	e.turnOnDialPad()
	c := e.typed("(512) 555-0001", "auto")
	if c.LeadID != nil || c.ToNumber != "+15125550001" || c.AnsweredAt == nil || c.AMDMode != "" {
		t.Fatalf("the call: %+v", c)
	}
	if c.ReportState != "skipped" || c.Outcome != "Reached" || len(e.crm.logged) != 0 {
		t.Fatalf("it is kept here, not logged on a lead: %s %s %v", c.ReportState, c.Outcome, e.crm.logged)
	}
	if fake.charged[c.ID] != 1 || fake.used["person|"+e.user+"|minutes"] != 1 {
		t.Fatalf("its minutes: %v %v", fake.charged, fake.used)
	}
	// Past the person's budget the next one is refused, like a lead's.
	fake.monthly["person|"+e.user+"|minutes"] = 1
	if status, _ := e.call("POST", "/api/v1/calls", map[string]any{"phone": "+15125550001"}); status != 402 {
		t.Fatalf("past the budget: %d", status)
	}
}

func (e *env) turnOnDialPad() {
	e.t.Helper()
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
	if status, out := e.call("PUT", "/api/v1/calls/dial-pad", map[string]any{"for": "everyone", "on": true}); status != 200 || out["on"] != true {
		e.t.Fatalf("turning the dial pad on: %d %v", status, out)
	}
}

// Every calling rule holds for a typed number: what is no number, another country, the hours, do not call, and the caps.
func TestATypedNumberFollowsEveryCallingRule(t *testing.T) {
	e := newEnv(t)
	e.turnOnDialPad()
	refused := func(phone string, want int, words string) {
		t.Helper()
		status, out := e.call("POST", "/api/v1/calls", map[string]any{"phone": phone})
		if status != want || !strings.Contains(fmt.Sprint(out), words) {
			t.Fatalf("%s: %d %v, want %d %q", phone, status, out, want, words)
		}
	}
	refused("12345", 400, "country code")
	refused("+20 10 1234 5678", 409, "country")
	refused("+19005550100", 409, "country")
	// Egypt switched on: the agency's own hours count, as the number's area code says nothing.
	e.s.cfg.allowedPrefixes = []string{"+1", "+20"}
	if c := e.typed("+20 10 1234 5678", "auto"); c.ToNumber != "+201012345678" {
		t.Fatalf("Egypt: %s", c.ToNumber)
	}
	// Someone who asks for no more calls goes on the do-not-call list, though they are not a lead, also when the CRM is away.
	e.crm.blocksDown = true
	c := e.typed("+15125550013", "Do not call")
	if c.Outcome != "Do not call" || len(e.crm.blocks) != 0 {
		t.Fatalf("while the CRM is away: %s %v", c.Outcome, e.crm.blocks)
	}
	e.crm.blocksDown = false
	if err := e.s.sendBlocks(t.Context(), "", ""); err != nil {
		t.Fatal(err)
	}
	if b := e.crm.blocks["+15125550013"]; b["calls"] != true || b["asked_on_call"] != true || b["kind"] != "agency" {
		t.Fatalf("the block: %v", b)
	}
	refused("+15125550013", 409, "asked this agency to stop")
	// The caps the CRM names count the calls it has no record of: one is left to this number, and it is used up here.
	one, plenty := 1, 100
	e.crm.numbers = map[string]leadInfo{"+15125550001": {MayCall: true, CallsLeftNumber: &one, CallsLeftToday: &plenty}, "+15125550003": {MayCall: true, CallsLeftToday: &plenty}}
	e.typed("+15125550001", "auto")
	refused("+15125550001", 409, "as often as allowed")
	plenty = 3
	refused("+15125550003", 409, "as many calls as allowed")
}

// A number outside +1 that the server lists whole is called at any hour. Its neighbours in a country opened by its prefix keep the
// agency's hours, and so does a US number listed whole.
func TestANumberListedWholeHasNoHours(t *testing.T) {
	e := newEnv(t)
	e.turnOnDialPad()
	e.s.cfg.allowedPrefixes = []string{"+1", "+20", "+201012345678", "+15125550001"}
	day := e.now()
	e.setClock(time.Date(day.Year(), day.Month(), day.Day(), 23, 30, 0, 0, time.UTC).AddDate(0, 0, 1))
	if c := e.typed("+20 10 1234 5678", "auto"); c.ToNumber != "+201012345678" {
		t.Fatalf("listed whole: %s", c.ToNumber)
	}
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"phone": "+201012345679"})
	if status != 409 || !strings.Contains(fmt.Sprint(out), "outside_hours") || !strings.Contains(fmt.Sprint(out), "in your agency's time zone") {
		t.Fatalf("only its country is open: %d %v", status, out)
	}
	chicago, _ := time.LoadLocation("America/Chicago")
	e.setClock(time.Date(day.Year(), day.Month(), day.Day(), 23, 30, 0, 0, chicago).AddDate(0, 0, 2))
	if status, out = e.call("POST", "/api/v1/calls", map[string]any{"phone": "+15125550001"}); status != 409 || !strings.Contains(fmt.Sprint(out), "where this lead lives") {
		t.Fatalf("a US number listed whole: %d %v", status, out)
	}
}

// A call outside +1 ends after 30 minutes, also one a US call is transferred to; the others after 4 hours.
func TestCallsAbroadEndAfter30Minutes(t *testing.T) {
	e := newEnv(t)
	e.turnOnDialPad()
	e.s.cfg.allowedPrefixes = []string{"+1", "+201012345678"}
	limit := func(phone string) int {
		t.Helper()
		e.sim.mu.Lock()
		defer e.sim.mu.Unlock()
		for _, c := range e.sim.calls {
			if c.to == phone {
				return c.limit
			}
		}
		t.Fatalf("no call to %s", phone)
		return 0
	}
	e.typed("+201012345678", "auto")
	if got := limit("+201012345678"); got != 30*60 {
		t.Fatalf("to Egypt: %d seconds", got)
	}
	e.typed("+15125550001", "auto")
	if got := limit("+15125550001"); got != 4*3600 {
		t.Fatalf("to the US: %d seconds", got)
	}

	e = newEnv(t)
	e.turnOnDialPad()
	e.s.cfg.allowedPrefixes = []string{"+1", "+201012345678"}
	_, out := e.call("POST", "/api/v1/calls", map[string]any{"phone": "+15125550001"})
	id := out["id"].(string)
	for e.loadCall(id).AnsweredAt == nil && e.sim.step() {
	}
	if status, out := e.call("POST", "/api/v1/calls/"+id+"/transfer", map[string]any{"to": "+201012345678"}); status != 200 {
		t.Fatalf("transfer: %d %v", status, out)
	}
	if got := limit("+201012345678"); got != 30*60 {
		t.Fatalf("transferred to Egypt: %d seconds", got)
	}
}

// A number that is a lead's is called as that lead, dial pad on or off, and logged on it.
func TestATypedLeadsNumberIsCalledAsTheLead(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("(512) 555-0001")
	c := e.typed("5125550001", "Reached")
	if c.LeadID == nil || *c.LeadID != lead || e.crm.logged[c.ID]["outcome"] != "Reached" {
		t.Fatalf("called as the lead: %+v %v", c.LeadID, e.crm.logged)
	}
}
