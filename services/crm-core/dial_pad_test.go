package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// D402: a number typed on the dial pad. One that is a lead the person may call is named, so it is called as that lead; a lead they may
// not call, a do-not-call number and a stopped agency are refused, also for someone who cannot see why; any other number may be called.
func TestATypedNumberIsAnsweredLikeALeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	post := func(path string, body map[string]any) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", door.URL+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		if res.StatusCode != 200 {
			t.Fatalf("%s: %d %v", path, res.StatusCode, out)
		}
		return out
	}
	ask := func(user, phone string) map[string]any {
		t.Helper()
		return post("/internal/v1/dialer/number", map[string]any{"org_id": orgA, "user_id": user, "phone": phone})
	}
	refused := func(user, phone, words string) {
		t.Helper()
		if out := ask(user, phone); out["may_call"] != false || out["lead_id"] != nil || !strings.Contains(out["reason"].(string), words) {
			t.Fatalf("%s: %v, want %q", phone, out, words)
		}
	}
	// Not a lead: it may be called, and no cap counts it.
	if out := ask(bob, "+15125550301"); out["may_call"] != true || out["lead_id"] != nil || out["calls_left_today"] != nil {
		t.Fatalf("a new number: %v", out)
	}
	// A lead: the owner calls it as that lead; a caller it is not assigned to is refused, and not told whose it is.
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Doe", "phone": "(512) 555-0302"}), "applied")
	if out := ask(alice, "+15125550302"); out["may_call"] != true || out["lead_id"] != lead {
		t.Fatalf("the owner's lead: %v", out)
	}
	refused(bob, "+15125550302", "not assigned to you")
	if out := ask(bob, "+15125550302"); strings.Contains(out["reason"].(string), "Pat") {
		t.Fatalf("a hidden lead's name: %v", out)
	}
	// Another agency's lead is nothing to this one.
	theirs := newID(t)
	e.want(e.op(carol, orgB, "lead.create", map[string]any{"id": theirs, "name": "Sam", "phone": "512-555-0303"}), "applied")
	if out := ask(bob, "+15125550303"); out["may_call"] != true || out["lead_id"] != nil {
		t.Fatalf("another agency's lead: %v", out)
	}
	// Someone on a dial-pad call asks for no more: the number is blocked, as the person who called marked it, and START never lifts it.
	post("/internal/v1/dialer/block", map[string]any{"org_id": orgA, "user_id": bob, "phone": "+15125550301",
		"payload": map[string]any{"calls": true, "texts": true, "asked_on_call": true, "kind": "agency", "note": "Asked on the phone"}})
	refused(bob, "+15125550301", "asked this agency to stop")
	refused(alice, "+15125550301", "asked this agency to stop")
	var reason, source, by string
	if err := e.admin.QueryRow(context.Background(), `SELECT reason, source, marked_by::text FROM crm.number_blocks WHERE phone_key = '5125550301'`).Scan(&reason, &source, &by); err != nil ||
		reason != "asked_agency" || source != "call" || by != bob {
		t.Fatalf("who marked it: %s %s %s %v", reason, source, by, err)
	}
	post("/internal/v1/dialer/block", map[string]any{"org_id": orgA, "user_id": bob, "phone": "+15125550301", "payload": map[string]any{"lift": true}})
	refused(bob, "+15125550301", "asked this agency to stop")
	// The staff's caps are told, so the dialer can count its calls to numbers that are not leads.
	boss := newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	limits := func(body map[string]any) {
		t.Helper()
		if status, out := e.call(boss, "", "PUT", "/api/v1/platform/agencies/"+orgA+"/limits", body); status != 200 {
			t.Fatalf("limits: %d %v", status, out)
		}
	}
	limits(map[string]any{"calls_per_lead": 2, "calls_per_day": 50, "why": "New agency"})
	if out := ask(bob, "+15125550304"); out["may_call"] != true || out["calls_left_number"] != float64(2) || out["calls_left_today"] != float64(50) {
		t.Fatalf("the caps: %v", out)
	}
	limits(map[string]any{"calls_stopped": true, "why": "Complaints today"})
	refused(bob, "+15125550304", "stopped this agency's calls")
	// A role that does not call.
	g := e.rules.grants[bob+"|"+orgA]
	g.Capabilities = []string{"edit"}
	e.rules.grants[bob+"|"+orgA] = g
	refused(bob, "+15125550305", "role does not allow calls")
}

// The area's rules are for US and Canadian area codes: a Cairo number whose last ten digits start like one is not held to them.
func TestAreaRulesAreOnlyForUSAndCanadianNumbers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	if _, err := e.admin.Exec(context.Background(), `INSERT INTO crm.calling_rules (name, area_codes, zones, days, from_min, until_min, source, updated_by)
		VALUES ('Never', '{212}', '{America/New_York}', '{}', 0, 1, 'test', 'test')`); err != nil {
		t.Fatal(err)
	}
	for phone, want := range map[string]bool{"+12125550306": false, "+2012125550306": true} {
		b, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "phone": phone})
		req := httptest.NewRequest("POST", "/internal/v1/dialer/number", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		e.s.handler().ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if rec.Code != 200 || out["may_call"] != want {
			t.Fatalf("%s: %d %v", phone, rec.Code, out)
		}
	}
}
