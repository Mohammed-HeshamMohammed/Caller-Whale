package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

// A lead who calls in: the phone service asks who they are, whoever works them, and says how the call went.
func TestALeadsOwnCall(t *testing.T) {
	e := newEnv(t)
	e.followUpTeam()
	ctx := context.Background()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	var notices []map[string]any
	e.s.noticer = func(_ context.Context, n map[string]any) error {
		notices = append(notices, n)
		return nil
	}
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	post := func(path, user string, body map[string]any) map[string]any {
		body["org_id"], body["user_id"] = orgA, user
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/"+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	record := func(user, lead, outcome string) map[string]any {
		return post("calls", user, map[string]any{"operation_id": newID(t), "payload": map[string]any{"lead_id": lead, "outcome": outcome, "source": "telnyx",
			"occurred_at": time.Now().UTC().Format(time.RFC3339), "details": map[string]any{"direction": "incoming"}}})
	}
	newLead := func(phone string, assignee any) string {
		id := newID(t)
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": id, "name": "Pat Seller", "phone": phone}), "applied")
		if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2, assignee_id = $3 WHERE id = $1`, id, teamT, assignee); err != nil {
			t.Fatal(err)
		}
		return id
	}
	row := func(lead string) (stage, action string, due *time.Time) {
		if err := e.admin.QueryRow(ctx, `SELECT stage, next_action, next_action_at FROM crm.leads WHERE id = $1`, lead).Scan(&stage, &action, &due); err != nil {
			t.Fatal(err)
		}
		return
	}
	pat := newLead("(512) 555-0142", bob)

	// Carol does not see Bob's lead, yet the phone service learns who calls the number she has, and whom to ring.
	who := post("caller", carol, map[string]any{"phone": "+15125550142"})
	if who["found"] != true || who["lead_id"] != pat || who["name"] != "Pat Seller" || who["assignee_id"] != bob || who["phone_shown"] == "(512) 555-0142" {
		t.Fatalf("who calls: %v", who)
	}
	if got := who["team_leads"].([]any); len(got) != 1 || got[0] != dave || len(who["team_agents"].([]any)) != 2 {
		t.Fatalf("whom to ring: %v", who)
	}
	if out := post("caller", alice, map[string]any{"phone": "+15125550142"}); out["phone_shown"] != "(512) 555-0142" {
		t.Fatalf("the owner sees the number: %v", out)
	}
	// Nobody we know: shown as a lead of theirs would be.
	if out := post("caller", carol, map[string]any{"phone": "+15125559999"}); out["found"] != false || out["phone_shown"] != "••• 9999" {
		t.Fatalf("nobody we know, for a caller: %v", out)
	}
	if out := post("caller", alice, map[string]any{"phone": "+15125559999"}); out["found"] != false || out["phone_shown"] != "+15125559999" {
		t.Fatalf("nobody we know, for the owner: %v", out)
	}

	// Nobody took it: not "reached", still New, a callback to make now, and their agent is told.
	if out := record(bob, pat, "Missed call"); out["status"] != "applied" {
		t.Fatalf("missed: %v", out)
	}
	if stage, action, due := row(pat); stage != "New" || action != "Callback" || due == nil || time.Since(*due) > time.Minute {
		t.Fatalf("after a missed call: %s %s %v", stage, action, due)
	}
	if e.openTasks(pat, "Call back: Pat Seller%") != 1 {
		t.Fatal("no callback to make")
	}
	if len(notices) != 1 || notices[0]["kind"] != "call.missed" || !slices.Equal(notices[0]["user_ids"].([]string), []string{bob}) || notices[0]["link"] != "work/leads/"+pat {
		t.Fatalf("notice: %v", notices)
	}
	_, stats := e.call(alice, orgA, "GET", "/api/v1/stats/members", nil)
	totals, _ := stats["totals"].([]any)
	if !slices.ContainsFunc(totals, func(p any) bool { m := p.(map[string]any); return m["user_id"] == bob && m["dials"] == 0.0 }) {
		t.Fatalf("a missed call is no dial of theirs: %v", totals)
	}

	// They call again and Carol takes it: logged on Bob's lead as hers, and the callback is done.
	if out := record(carol, pat, "Reached"); out["status"] != "applied" {
		t.Fatalf("taken by a teammate: %v", out)
	}
	var agent string
	if err := e.admin.QueryRow(ctx, `SELECT agent_id::text FROM crm.call_events WHERE lead_id = $1 AND outcome = 'Reached'`, pat).Scan(&agent); err != nil || agent != carol {
		t.Fatalf("whose call: %s %v", agent, err)
	}
	if stage, _, _ := row(pat); stage != "Contacted" || e.openTasks(pat, "%") != 0 {
		t.Fatalf("after they spoke: %s", stage)
	}

	// Nobody works the lead: the team's lead is told.
	if out := record(dave, newLead("(512) 555-0143", nil), "Missed call"); out["status"] != "applied" || len(notices) != 2 || !slices.Equal(notices[1]["user_ids"].([]string), []string{dave}) {
		t.Fatalf("an unassigned lead: %v %v", out, notices)
	}

	// Someone who asked not to be called may still call: it is logged, and nobody is asked to call them back.
	quiet := newLead("(512) 555-0144", bob)
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET do_not_call = true, stage = 'Closed' WHERE id = $1`, quiet); err != nil {
		t.Fatal(err)
	}
	if out := record(bob, quiet, "Missed call"); out["status"] != "applied" || e.openTasks(quiet, "%") != 0 {
		t.Fatalf("a do-not-call lead calls: %v", out)
	}
}
