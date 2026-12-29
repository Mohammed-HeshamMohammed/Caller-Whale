package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// A number hidden from an agent (D163) is hidden inside a call's details too: who called whom, and the lead's numbers a ReadyMode file
// brought. Whoever sees full numbers gets the details as they were saved.
func TestHiddenNumbersAreHiddenInACallsDetails(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamT, dave, token = "aaaaaaaa-0000-4000-8000-000000000101", "44444444-4444-4444-8444-444444444444", "dialer-token-dialer-token-dialer-token"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "assign", "call"}, Roles: []string{"manager"}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	e.rules.people_[dave] = peopleReply{UserID: dave, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"manager"}}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "(512) 555-0901"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2, assignee_id = $3 WHERE id = $1`, lead, teamT, bob); err != nil {
		t.Fatal(err)
	}
	_, first := e.call(bob, orgA, "GET", "/sync/snapshot", nil)

	// The dialer logs a call and its recording, and a ReadyMode file brought another. One call has no number of its own.
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	dial := func(path, op string, payload map[string]any) {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "operation_id": op, "payload": payload})
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/"+path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		e.want(out, "applied")
	}
	dialed, recorded := newID(t), newID(t)
	dial("calls", dialed, map[string]any{"lead_id": lead, "outcome": "No answer", "phone": "+15125550901",
		"details": map[string]any{"direction": "outgoing", "from": "+13055550100", "to": "+15125550901", "talk_seconds": 35}})
	dial("recording", recorded, map[string]any{"call_operation_id": dialed, "recording_url": "https://recordings.test/1.mp3"})
	var imported string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.call_events (org_id, lead_id, agent_id, phone, outcome, meaning, source, occurred_at, details)
		VALUES ($1, $2, $3, '+15125550901', 'No answer', 'no_answer', 'readymode', now(), '{"phone": "+15125550901", "phones": ["+15125550901", "+15125550902"], "raw_outcome": "NA"}') RETURNING id::text`, orgA, lead, bob).Scan(&imported); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, agent_id, phone, outcome, meaning, occurred_at, details)
		VALUES ($1, $2, $3, '', 'No answer', 'no_answer', now(), '{"direction": "incoming", "from": "+15125550901", "to": "+13055550100"}')`, orgA, lead, bob); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.change_log (org_id, entity, entity_id, lead_id, op) VALUES ($1, 'call', $2, $3, 'upsert')`, orgA, imported, lead); err != nil {
		t.Fatal(err)
	}
	saved := map[string]any{}
	rows, err := e.admin.Query(ctx, `SELECT id::text, details FROM crm.call_events WHERE lead_id = $1`, lead)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		var details map[string]any
		if err = rows.Scan(&id, &details); err != nil {
			t.Fatal(err)
		}
		saved[id] = details
	}
	if rows.Close(); rows.Err() != nil || len(saved) != 3 {
		t.Fatalf("saved calls: %d %v", len(saved), rows.Err())
	}

	paths := map[string]string{
		"the snapshot":       "/sync/snapshot",
		"the changes":        "/sync/pull?cursor=" + strconv.FormatInt(int64(first["cursor"].(float64)), 10) + "&access_revision=" + strconv.FormatInt(int64(first["access_revision"].(float64)), 10),
		"the lead's details": "/api/v1/leads/" + lead + "/details",
		"the overview":       "/api/v1/overview/mine",
		"the Calls page":     "/api/v1/calls",
	}
	// calls are every call in an answer, wherever it stands.
	var calls func(v any, found map[string]any)
	calls = func(v any, found map[string]any) {
		switch x := v.(type) {
		case map[string]any:
			if id := asString(x["id"]); saved[id] != nil && x["details"] != nil {
				found[id] = x["details"]
			}
			for _, inner := range x {
				calls(inner, found)
			}
		case []any:
			for _, inner := range x {
				calls(inner, found)
			}
		}
	}
	hidden := func(what string, answer any) {
		t.Helper()
		text, _ := json.Marshal(answer)
		for _, number := range []string{"5550901", "5550902", "5550100", "555-0901"} {
			if strings.Contains(string(text), number) {
				t.Errorf("%s shows the agent %s: %s", what, number, text)
			}
		}
	}
	look := func(user string, full bool) {
		t.Helper()
		for what, path := range paths {
			if what == "the changes" && user != bob {
				continue // the cursor is the agent's
			}
			status, out := e.call(user, orgA, "GET", path, nil)
			if status != 200 {
				t.Fatalf("%s: %d %v", what, status, out)
			}
			found := map[string]any{}
			calls(out, found)
			if want := 3; len(found) != want && !(what == "the changes" && len(found) == 2) {
				t.Fatalf("%s has %d calls: %v", what, len(found), out)
			}
			if !full {
				hidden(what, out)
				continue
			}
			for id, details := range found {
				if !reflect.DeepEqual(details, saved[id]) {
					t.Errorf("%s changed the details for someone who sees full numbers: %v, saved %v", what, details, saved[id])
				}
			}
		}
	}
	look(bob, false)
	look(dave, true)
	look(alice, true)

	// The dialer's answers, asked for again by the agent.
	hidden("the dialer's call again", e.want(e.opWith(bob, orgA, "lead.update", map[string]any{}, dialed), "duplicate"))
	hidden("the dialer's recording again", e.want(e.opWith(bob, orgA, "lead.update", map[string]any{}, recorded), "duplicate"))

	// The owner shows the team full numbers: its agents get everything.
	e.call(alice, orgA, "PUT", "/api/v1/teams/"+teamT+"/full-numbers", map[string]any{"on": true})
	delete(paths, "the changes") // the change of access starts the device over
	look(bob, true)
}
