package crm

import (
	"context"
	"net/url"
	"slices"
	"testing"
	"time"
)

// The Calls page's log is answered over every call of the leads the person works with, latest first, with what to filter by; a person gets
// nothing of a lead they may not see, and nothing that tells them a number their agency hides from them.
func TestTheCallsPageListsEveryCall(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`DELETE FROM crm.leads WHERE org_id = $1`, orgA)
	const teamT, cara = "aaaaaaaa-0000-4000-8000-000000000302", "55555555-5555-4555-8555-555555555502"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T"}}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	e.rules.grants[cara+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)

	bobs, other, archived := newID(t), newID(t), newID(t)
	for _, l := range []struct {
		id, name string
		owner    any
		archived bool
	}{{bobs, "Bob's lead", bob, false}, {other, "Other lead", nil, false}, {archived, "Archived", bob, true}} {
		exec(`INSERT INTO crm.leads (id, org_id, name, team_id, assignee_id, archived_at) VALUES ($1, $2, $3, $4, $5, CASE WHEN $6::boolean THEN now() END)`, l.id, orgA, l.name, teamT, l.owner, l.archived)
	}
	day := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	made := map[string]string{}
	for i, c := range []struct {
		key, lead            string
		agent                any
		label, phone         string
		outcome, note, facts string
	}{
		{"old", other, nil, "Imported Ivy", "+15125550101", "No answer", "", `{"phones": ["+15125550101", "+15125550199"]}`},
		{"out", bobs, bob, "Bob", "+15125550102", "Callback", "Asked about the roof", `{"direction": "outgoing", "from": "+13055550100", "to": "+15125550102", "talk_seconds": 65}`},
		{"in", bobs, bob, "Bob", "+15125550102", "Reached", "", `{"direction": "incoming", "from": "+15125550102", "to": "+13055550100", "recording_url": "https://example.com/a.mp3"}`},
		{"alices", other, alice, "Alice", "+15125550101", "Reached", "", `{"direction": "outgoing"}`},
		{"gone", archived, bob, "Bob", "+15125550103", "Reached", "", `{}`},
	} {
		made[c.key] = newID(t)
		meaning := "reached"
		if c.outcome == "No answer" {
			meaning = "no_answer"
		}
		exec(`INSERT INTO crm.call_events (id, org_id, lead_id, agent_id, agent_label, phone, outcome, meaning, occurred_at, notes, details)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb)`, made[c.key], orgA, c.lead, c.agent, c.label, c.phone, c.outcome, meaning, day.AddDate(0, 0, i), c.note, c.facts)
	}
	keyOf := func(id string) string {
		for key, made := range made {
			if made == id {
				return key
			}
		}
		return id
	}
	get := func(user, query string) (map[string]any, []map[string]any, []string) {
		t.Helper()
		code, body := e.call(user, orgA, "GET", "/api/v1/calls?"+query, nil)
		if code != 200 {
			t.Fatalf("calls?%s for %s: %d %v", query, user, code, body)
		}
		calls, keys := []map[string]any{}, []string{}
		for _, item := range body["records"].(map[string]any)["calls"].([]any) {
			call := item.(map[string]any)
			calls, keys = append(calls, call), append(keys, keyOf(call["id"].(string)))
		}
		return body, calls, keys
	}

	from := "from=" + url.QueryEscape(day.AddDate(0, 0, 1).Format(time.RFC3339)) + "&to=" + url.QueryEscape(day.AddDate(0, 0, 3).Format(time.RFC3339))
	for _, c := range []struct {
		user, query string
		want        []string
	}{
		{alice, "", []string{"alices", "in", "out", "old"}},
		{alice, from, []string{"in", "out"}},
		{alice, "outcome=Reached", []string{"alices", "in"}},
		{alice, "agent=" + bob, []string{"in", "out"}},
		{alice, "agent=" + url.QueryEscape("Imported Ivy"), []string{"old"}},
		{alice, "direction=incoming", []string{"in"}},
		{alice, "direction=outgoing", []string{"alices", "out"}},
		{alice, "q=" + url.QueryEscape("(512) 555-0102"), []string{"in", "out"}},
		{alice, "q=THE+ROOF", []string{"out"}},
		{alice, "q=other", []string{"alices", "old"}},
		{alice, "q=" + url.QueryEscape("%"), []string{}},
		{bob, "", []string{"in", "out"}},
		{bob, "agent=" + alice, []string{}},
	} {
		got, _, keys := get(c.user, c.query)
		if !slices.Equal(keys, c.want) || got["total"] != float64(len(c.want)) || got["oldest"] != nil {
			t.Fatalf("calls?%s for %s: %v of %v, want %v", c.query, c.user, keys, got["total"], c.want)
		}
	}

	for query, want := range map[string]float64{"": 3, "agent=" + bob: 2} {
		if got, _, _ := get(alice, query); got["reached"] != want {
			t.Fatalf("calls?%s reached a person %v times, want %v", query, got["reached"], want)
		}
	}
	some, _, keys := get(alice, "rows=2")
	oldest, err := time.Parse(time.RFC3339, some["oldest"].(string))
	if err != nil || !oldest.Equal(day.AddDate(0, 0, 2)) || !slices.Equal(keys, []string{"alices", "in"}) || some["total"] != float64(4) || some["sent"] != float64(2) {
		t.Fatalf("two of four, and how far back they go: %v %v", keys, some)
	}
	if leads := some["records"].(map[string]any)["leads"].([]any); len(leads) != 2 {
		t.Fatalf("the calls come with their leads: %v", leads)
	}
	// What there is to choose from stays the same whatever is chosen.
	for _, query := range []string{"", "outcome=Callback"} {
		all, _, _ := get(alice, query)
		names := []string{}
		for _, item := range all["callers"].([]any) {
			names = append(names, item.(map[string]any)["name"].(string))
		}
		if !slices.Equal(names, []string{"Alice", "Bob", "Imported Ivy"}) || len(all["outcomes"].([]any)) != 3 {
			t.Fatalf("the people and outcomes to filter by: %v %v", names, all["outcomes"])
		}
	}

	for _, bad := range []string{"direction=sideways", "from=yesterday"} {
		if code, body := e.call(alice, orgA, "GET", "/api/v1/calls?"+bad, nil); code != 400 {
			t.Fatalf("calls?%s: %d %v", bad, code, body)
		}
	}
	if code, body := e.call(cara, orgA, "GET", "/api/v1/calls", nil); code != 403 {
		t.Fatalf("a client has no call log: %d %v", code, body)
	}

	// Numbers hidden from agents: not in the row, not in its details, and not to be found out by searching.
	exec(`UPDATE crm.call_events SET details = details || '{"phones": ["+15125550102", "+15125550177"]}' WHERE id = $1`, made["in"])
	hidden, calls, _ := get(bob, "")
	facts := calls[0]["details"].(map[string]any)
	if calls[0]["phone"] != "••• 0102" || facts["from"] != nil || facts["to"] != nil || facts["phones"] != nil || facts["recording_url"] == nil {
		t.Fatalf("a hidden number shows in the call: %v", hidden)
	}
	if _, _, keys = get(bob, "q=5125550"); len(keys) != 0 {
		t.Fatalf("a hidden number was found by searching for it: %v", keys)
	}
	if _, _, keys = get(bob, "q=0102"); len(keys) != 2 {
		t.Fatalf("the digits that show can be searched: %v", keys)
	}
	if _, calls, _ = get(alice, "direction=incoming"); calls[0]["phone"] != "+15125550102" || calls[0]["details"].(map[string]any)["from"] != "+15125550102" {
		t.Fatalf("the owner sees the number: %v", calls[0])
	}
}
