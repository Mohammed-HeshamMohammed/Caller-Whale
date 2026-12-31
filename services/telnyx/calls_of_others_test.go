package telnyx

import (
	"testing"
)

// Someone who sees only a team's leads goes by the lead: another team's calls are not found, whatever they know of their ids, and a
// call of their team is acted on only by whoever is on it and those who manage it.
func TestCallsOfAnotherTeam(t *testing.T) {
	e := newEnv(t)
	agent, teamLead, otherLead, researcher, client := newUUID(), newUUID(), newUUID(), newUUID(), newUUID()
	rules := e.s.rules.(*fakeRules)
	for _, u := range []string{teamLead, otherLead, researcher} {
		rules.grants[u+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"edit"}}
	}
	rules.grants[agent+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call"}}
	rules.grants[client+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}}
	lead := e.addLead("+15125550001")
	e.crm.mu.Lock()
	e.crm.ranks = map[string]string{teamLead + "|" + lead: "lead", agent + "|" + lead: "agent"}
	e.crm.outside = map[string]bool{otherLead: true, client: true}
	e.crm.mu.Unlock()
	status, out := e.callAs(agent, "POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "human_answered"})
	if status != 200 {
		t.Fatalf("placing the call: %d %v", status, out)
	}
	call := "/api/v1/calls/" + out["id"].(string)
	acts := map[string]map[string]any{"/hangup": {}, "/transfer": {"to": "+15125550199"}, "/disposition": {"outcome": "Reached"}, "/signals/" + newUUID(): {"confirm": true}, "/summary": {}}
	if status, out := e.callAs(client, "PUT", "/api/v1/status", map[string]any{"status": "available"}); status != 403 {
		t.Errorf("a client's person has no work status: %d %v", status, out)
	}
	for name, who := range map[string]string{"another team's lead": otherLead, "a client's person": client} {
		for _, read := range []string{"", "/captions", "/joins"} {
			if status, out := e.callAs(who, "GET", call+read, nil); status != 404 {
				t.Errorf("%s reads %s: %d %v", name, read, status, out)
			}
		}
		for act, body := range acts {
			if status, out := e.callAs(who, "POST", call+act, body); status != 404 {
				t.Errorf("%s does %s: %d %v", name, act, status, out)
			}
		}
		if _, out := e.callAs(who, "GET", "/api/v1/calls", nil); len(out["calls"].([]any)) != 0 {
			t.Errorf("%s lists the call: %v", name, out)
		}
	}
	// A researcher of the team sees its calls and changes none.
	if status, _ := e.callAs(researcher, "GET", call, nil); status != 200 {
		t.Errorf("a researcher of the team reads the call: %d", status)
	}
	if _, out := e.callAs(researcher, "GET", "/api/v1/calls", nil); len(out["calls"].([]any)) != 1 {
		t.Errorf("a researcher of the team lists its calls: %v", out)
	}
	for act, body := range acts {
		if status, out := e.callAs(researcher, "POST", call+act, body); status != 403 {
			t.Errorf("a researcher does %s: %d %v", act, status, out)
		}
	}
	if status, _ := e.callAs(client, "GET", "/api/v1/numbers", nil); status != 403 {
		t.Errorf("a client's person reads the agency's numbers: %d", status)
	}
	if status, _ := e.callAs(agent, "GET", "/api/v1/numbers", nil); status != 200 {
		t.Errorf("an agent reads the agency's numbers: %d", status)
	}
	if status, _ := e.callAs(agent, "POST", "/api/v1/calls/13/recording", map[string]any{"pause": true}); status != 404 {
		t.Errorf("pausing a call that is not one: %d", status)
	}
	if status, out := e.callAs(teamLead, "POST", call+"/hangup", nil); status != 200 {
		t.Errorf("the team's lead ends the call: %d %v", status, out)
	}
	if status, _ := e.callAs(agent, "GET", call, nil); status != 200 {
		t.Errorf("the agent reads their own call")
	}
}
