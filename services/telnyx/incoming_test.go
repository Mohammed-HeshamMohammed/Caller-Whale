package telnyx

import (
	"context"
	"strings"
	"testing"
	"time"
)

// answers gives a person a browser phone, the right to call and the status Taking calls.
func (e *env) answers(user, login string) {
	e.t.Helper()
	e.s.rules.(*fakeRules).grants[user+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call", "message"}}
	if _, err := e.s.st.db.Exec(context.Background(), `INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, $2, $2)`, user, login); err != nil {
		e.t.Fatal(err)
	}
	if status, out := e.callAs(user, "PUT", "/api/v1/status", map[string]any{"status": "available"}); status != 200 {
		e.t.Fatalf("status: %d %v", status, out)
	}
}

// comesIn is a call to the agency's number, played until done says so (or to its end).
func (e *env) comesIn(from string, done func(*callRow) bool) *callRow {
	e.t.Helper()
	if status, out := e.simCall("/sim/inbound-call", map[string]any{"from": from, "to": e.number}); status != 200 {
		e.t.Fatalf("inbound: %d %v", status, out)
	}
	for e.sim.step() {
		c, err := e.s.loadCall(context.Background(), nil, `direction = 'incoming' ORDER BY created_at DESC LIMIT 1`)
		if err != nil {
			e.t.Fatal(err)
		}
		if c != nil && done != nil && done(c) {
			return c
		}
	}
	c, err := e.s.loadCall(context.Background(), nil, `direction = 'incoming' ORDER BY created_at DESC LIMIT 1`)
	if err != nil || c == nil {
		e.t.Fatalf("no incoming call: %v", err)
	}
	return c
}

func ringingSomeone(c *callRow) bool { return len(c.Rung) > 0 }

func TestACallFromAnUnknownNumberRingsTheNumbersOwnerAndIsListedAndCharged(t *testing.T) {
	e := newEnv(t)
	fake := &fakeBudgets{monthly: map[string]int{}, used: map[string]int{}, charged: map[string]int{}}
	e.s.budget = fake
	e.setClock(time.Now()) // the database's clock, which dates the call: it does not count as the owner being on a call
	e.answers(e.user, "owner-phone")
	if _, out := e.call("GET", "/api/v1/calls/ringing", nil); out["call"] != nil {
		t.Fatalf("nothing rings: %v", out)
	}
	c := e.comesIn("+15125557777", ringingSomeone)
	_, out := e.call("GET", "/api/v1/calls/ringing", nil)
	who, _ := out["call"].(map[string]any)
	if who["id"] != c.ID || who["phone"] != "+15125557777" || who["to"] != e.number || who["lead_id"] != nil || who["answered_at"] != nil {
		t.Fatalf("who calls: %v", out)
	}
	e.sim.drain()
	if c = e.loadCall(c.ID); c.AgentAnsweredAt == nil || c.UserID != e.user || c.VoicemailAt != nil {
		t.Fatalf("taken: %+v", c)
	}
	e.settle()
	if c = e.loadCall(c.ID); c.ReportState != "wrapup" {
		t.Fatalf("they say how it went: %s", c.ReportState)
	}
	if status, _ := e.call("POST", "/api/v1/calls/"+c.ID+"/disposition", map[string]any{"outcome": "Do not call", "notes": strings.Repeat("x", 20001)}); status != 400 {
		t.Fatalf("a note without an end: %d", status)
	}
	if status, out := e.call("POST", "/api/v1/calls/"+c.ID+"/disposition", map[string]any{"outcome": "Do not call"}); status != 200 {
		t.Fatalf("wrap-up: %d %v", status, out)
	}
	if e.crm.blocks["+15125557777"] == nil {
		t.Fatal("the caller's number is not blocked")
	}
	if len(e.crm.logged) != 0 || fake.charged[c.ID] != 1 {
		t.Fatalf("logged %v, charged %v", e.crm.logged, fake.charged)
	}
	_, out = e.call("GET", "/api/v1/calls/typed", nil)
	listed := out["calls"].([]any)[0].(map[string]any)
	if listed["direction"] != "incoming" || listed["phone"] != "+15125557777" || listed["outcome"] != "Do not call" || listed["answered_at"] == nil || listed["ended_by_contact"] != true {
		t.Fatalf("in the call log: %v", listed)
	}
	// Someone who sees numbers masked sees this one so too, in the log as while it rings; so does everyone while the CRM cannot say.
	phones := func() (rings, logged any) {
		_, out := e.call("GET", "/api/v1/calls/typed", nil)
		logged = out["calls"].([]any)[0].(map[string]any)["phone"]
		if _, err := e.s.st.db.Exec(context.Background(), `UPDATE calls SET report_state = 'live', ended_at = NULL WHERE id = $1`, c.ID); err != nil {
			t.Fatal(err)
		}
		_, out = e.call("GET", "/api/v1/calls/ringing", nil)
		rings = out["call"].(map[string]any)["phone"]
		if _, err := e.s.st.db.Exec(context.Background(), `UPDATE calls SET report_state = 'skipped', ended_at = now() WHERE id = $1`, c.ID); err != nil {
			t.Fatal(err)
		}
		return rings, logged
	}
	e.crm.masked = map[string]bool{e.user: true}
	if rings, logged := phones(); rings != "••• 7777" || logged != "••• 7777" {
		t.Fatalf("masked: it rings as %v, in the log %v", rings, logged)
	}
	e.crm.masked, e.crm.callerDown = nil, true
	if rings, logged := phones(); rings != "" || logged != "••• 7777" {
		t.Fatalf("the CRM is away: it rings as %v, in the log %v", rings, logged)
	}
}

func TestALeadsCallRingsTheNextPersonWhenTheirAgentDoesNotPickUp(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		e := newEnv(t)
		e.sim.Reorder, e.sim.Dupes = reorder, reorder
		agent, mate := newUUID(), newUUID()
		e.answers(agent, "agent-phone")
		e.answers(mate, "mate-phone")
		e.sim.NoPickUp = []string{"agent-phone"}
		lead := e.addLead("+15125551234")
		e.crm.leads[lead].AssigneeID, e.crm.leads[lead].TeamAgents, e.crm.leads[lead].PhoneShown = agent, []string{agent, mate}, "••• 1234"
		c := e.comesIn("+15125551234", func(c *callRow) bool { return len(c.Rung) == 2 })
		if c.UserID != mate || c.LeadID == nil || *c.LeadID != lead {
			t.Fatalf("reorder %v: rings the teammate next: %+v", reorder, c)
		}
		if _, out := e.callAs(agent, "GET", "/api/v1/calls/ringing", nil); out["call"] != nil {
			t.Fatalf("it still rings their agent: %v", out)
		}
		_, out := e.callAs(mate, "GET", "/api/v1/calls/ringing", nil)
		if who, _ := out["call"].(map[string]any); who["name"] != "Lead +15125551234" || who["phone"] != "••• 1234" || who["lead_id"] != lead {
			t.Fatalf("who calls: %v", out)
		}
		e.sim.drain()
		if status, out := e.callAs(mate, "POST", "/api/v1/calls/"+c.ID+"/disposition", map[string]any{"outcome": "Not interested"}); status != 200 {
			t.Fatalf("whoever took it says how it went: %d %v", status, out)
		}
		e.settle()
		p := e.crm.logged[c.ID]
		d, _ := p["details"].(map[string]any)
		if len(e.crm.logged) != 1 || p["outcome"] != "Not interested" || p["lead_id"] != lead || d["answered"] != true || d["talk_seconds"].(int) >= 60 || d["ring_seconds"].(int) < 12 {
			t.Fatalf("reorder %v: logged %v", reorder, e.crm.logged)
		}
	}
}

// With recording on, whoever calls hears so before anyone is rung, and the call is recorded from when someone takes it (D276).
func TestACallThatComesInIsRecordedWhenTheOwnerRecordsCalls(t *testing.T) {
	said := func(e *env, action string) (n int) {
		e.sim.mu.Lock()
		defer e.sim.mu.Unlock()
		for _, a := range e.sim.actions {
			if strings.HasSuffix(a, "|"+action) {
				n++
			}
		}
		return n
	}
	team, otherTeam := newUUID(), newUUID()
	for name, c := range map[string]struct {
		teams    []string // whose calls are recorded; nilTeam: everyone's
		taken    bool
		reorder  bool
		recorded bool
	}{
		"everyone's":                 {[]string{nilTeam}, true, false, true},
		"everyone's, out of order":   {[]string{nilTeam}, true, true, true},
		"the lead's team's":          {[]string{team}, true, false, true},
		"another team's":             {[]string{otherTeam}, true, false, false},
		"nobody's":                   {nil, true, false, false},
		"everyone's, nobody took it": {[]string{nilTeam}, false, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.sim.Reorder, e.sim.Dupes = c.reorder, c.reorder
			agent := newUUID()
			e.answers(agent, "agent-phone")
			if !c.taken {
				e.sim.NoPickUp = []string{"agent-phone"}
			}
			lead := e.addLead("+15125551234")
			e.crm.leads[lead].AssigneeID, e.crm.leads[lead].TeamID = agent, team
			for _, id := range c.teams {
				if _, err := e.s.st.db.Exec(context.Background(), `INSERT INTO call_recording (org_id, team_id) VALUES ($1, $2)`, e.org, id); err != nil {
					t.Fatal(err)
				}
			}
			call := e.comesIn("+15125551234", ringingSomeone)
			if spoke := said(e, "speak") == 1; spoke != c.recorded || call.Record != c.recorded || call.UserID != agent {
				t.Fatalf("while it rings: told %v, %+v", spoke, call)
			}
			e.sim.mu.Lock()
			early := e.sim.calls[call.ccid()].recording
			e.sim.mu.Unlock()
			if early {
				t.Fatal("it is recorded before anyone took it")
			}
			e.sim.drain()
			if c.taken {
				if status, out := e.callAs(agent, "POST", "/api/v1/calls/"+call.ID+"/disposition", map[string]any{"outcome": "Not interested"}); status != 200 {
					t.Fatalf("wrap-up: %d %v", status, out)
				}
			}
			e.settle()
			p := e.crm.logged[call.ID]
			d, _ := p["details"].(map[string]any)
			if d["answered"] != c.taken || d["voicemail"] != !c.taken || (d["recording_url"] != nil) != c.recorded {
				t.Fatalf("logged %v", p)
			}
		})
	}
}

// Whoever is alone to take a call is rung for 30 seconds; with somebody after them, for 12.
func TestTheOnlyPersonWhoCanTakeACallIsRungForLonger(t *testing.T) {
	for name, c := range map[string]struct {
		mate   string // the teammate's status; "" when there is none
		rings  int
		lasted time.Duration
	}{
		"alone":                {"", 1, 30 * time.Second},
		"the teammate is off":  {"off", 1, 30 * time.Second},
		"the teammate can too": {"available", 2, (12 + 20) * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.answers(e.user, "owner-phone")
			e.sim.NoPickUp = []string{"owner-phone", "mate-phone"}
			lead := e.addLead("+15125551234")
			e.crm.leads[lead].AssigneeID = e.user
			if c.mate != "" {
				mate := newUUID()
				e.answers(mate, "mate-phone")
				e.crm.leads[lead].TeamAgents = []string{mate}
				if status, out := e.callAs(mate, "PUT", "/api/v1/status", map[string]any{"status": c.mate}); status != 200 {
					t.Fatalf("status: %d %v", status, out)
				}
			}
			call := e.comesIn("+15125551234", nil)
			if len(call.Rung) != c.rings || call.AgentAnsweredAt != nil || call.VoicemailAt == nil {
				t.Fatalf("whom it rang: %+v", call)
			}
			var lasted time.Duration
			e.sim.mu.Lock()
			for _, leg := range e.sim.calls {
				if leg.parent != nil {
					lasted += leg.t.Sub(leg.start)
				}
			}
			e.sim.mu.Unlock()
			if lasted.Round(time.Second) != c.lasted {
				t.Fatalf("it rang for %v", lasted)
			}
		})
	}
}

func TestACallNobodyTakesIsAMissedCallWithAVoicemail(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		e := newEnv(t)
		e.sim.Reorder, e.sim.Dupes = reorder, reorder
		fake := &fakeBudgets{monthly: map[string]int{}, used: map[string]int{}, charged: map[string]int{}}
		e.s.budget = fake
		agent := newUUID()
		e.answers(agent, "agent-phone")
		e.answers(e.user, "owner-phone")
		e.sim.NoPickUp = []string{"agent-phone", "owner-phone"}
		lead := e.addLead("+15125551234")
		e.crm.leads[lead].AssigneeID = agent
		c := e.comesIn("+15125551234", nil)
		if c.AgentAnsweredAt != nil || c.VoicemailAt == nil || c.UserID != agent || len(c.Rung) != 2 || c.RecordingURL == "" {
			t.Fatalf("reorder %v: nobody took it: %+v", reorder, c)
		}
		e.settle()
		p := e.crm.logged[c.ID]
		d, _ := p["details"].(map[string]any)
		if len(e.crm.logged) != 1 || p["outcome"] != "Missed call" || d["answered"] != false || d["voicemail"] != true || d["talk_seconds"] != 0 || d["recording_url"] == nil {
			t.Fatalf("reorder %v: logged %v", reorder, e.crm.logged)
		}
		if fake.charged[c.ID] != 1 {
			t.Fatalf("charged %v", fake.charged)
		}
	}
}

func TestAMissedCallWaitsForTheCRMToSayWhoCalled(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125551234")
	e.crm.callerDown = true
	c := e.comesIn("+15125551234", nil)
	e.settle()
	if c = e.loadCall(c.ID); c.ReportState != "due" || c.Attempts != 1 {
		t.Fatalf("it waits: %+v", c)
	}
	e.crm.callerDown = false
	e.advance(time.Hour)
	e.settle()
	if p := e.crm.logged[c.ID]; p["lead_id"] != lead || p["outcome"] != "Missed call" {
		t.Fatalf("logged %v", e.crm.logged)
	}
}
