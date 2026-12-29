package telnyx

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// moveEnv is an agency with one number, and another whose owner is e.user too.
func moveEnv(t *testing.T) (e *env, other string) {
	e = newEnv(t)
	other = newUUID()
	e.s.rules.(*fakeRules).grants[e.user+"|"+other] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"call", "message", "admin"}}
	codeTries = perHour{}
	return e, other
}

func (e *env) moveCode(org string) (int, string) {
	e.t.Helper()
	status, out := e.staff("PUT", "/"+e.number+"/move", map[string]any{"org_id": org, "staff": "Ann"})
	code, _ := out["code"].(string)
	return status, code
}

func (e *env) receives(org, code string, included int) (int, map[string]any) {
	e.t.Helper()
	return e.staff("POST", "/receive", map[string]any{"org_id": org, "user_id": e.user, "staff": "Ben", "included": included, "code": code})
}

func (e *env) has(org string) map[string]map[string]any {
	e.t.Helper()
	_, out := e.staff("GET", "/agency?org="+org, nil)
	found := map[string]map[string]any{}
	for _, n := range out["numbers"].([]any) {
		found[n.(map[string]any)["phone_number"].(string)] = n.(map[string]any)
	}
	return found
}

// D444: a number goes to the agency whose owner types its code in, once, and to nobody else.
func TestANumberMovesWithItsCode(t *testing.T) {
	e, other := moveEnv(t)
	if status, _ := e.moveCode(other); status != 404 {
		t.Fatalf("a code for another agency's number: %d", status)
	}
	_, first := e.moveCode(e.org)
	status, code := e.moveCode(e.org)
	if status != 200 || len(code) != 11 || code == first {
		t.Fatalf("%d %q after %q", status, code, first)
	}
	if n := e.has(e.org)[e.number]; n["move_code_until"] == nil || n["moving"] != false {
		t.Fatalf("its owner does not see the code: %v", n)
	}
	for _, c := range []struct {
		name, org, code string
		included, want  int
	}{
		{"nothing", other, "", 5, 400},
		{"another code", other, "AAAAA-AAAAA", 5, 400},
		{"the code before", other, first, 5, 400},
		{"its own agency", e.org, code, 5, 409},
		{"no room in the plan", other, code, 0, 409},
	} {
		if status, out := e.receives(c.org, c.code, c.included); status != c.want {
			t.Errorf("%s: %d %v", c.name, status, out)
		}
	}
	if len(e.has(other)) != 0 || len(e.has(e.org)) != 1 {
		t.Fatal("a refused code moved it")
	}
	// Typed the way people type.
	status, out := e.receives(other, " "+strings.ToLower(strings.Replace(code, "-", " ", 1)), 1)
	if status != 200 || out["arrived"] != true || out["from_org"] != e.org || out["phone_number"] != e.number {
		t.Fatalf("%d %v", status, out)
	}
	n := e.has(other)[e.number]
	if n == nil || n["default"] != true || n["by_agency"] != true || n["moving"] != false || n["user_id"] != e.user || len(e.has(e.org)) != 0 {
		t.Fatalf("%v, and the first agency has %v", n, e.has(e.org))
	}
	if status, _ := e.receives(other, code, 5); status != 400 {
		t.Fatalf("the code worked twice: %d", status)
	}
	if rest, err := e.s.restingFrom(t.Context(), []string{e.number}, other); err != nil || len(rest) != 0 {
		t.Fatalf("it rests: %v %v", rest, err)
	}
	for org, want := range map[string]string{e.org: "moved_out Ann", other: "moved_in Ben"} {
		var last string
		if err := e.s.st.db.QueryRow(t.Context(), `SELECT action || ' ' || staff FROM number_log WHERE org_id = $1 AND by_agency ORDER BY id DESC LIMIT 1`, org).Scan(&last); err != nil || last != want {
			t.Errorf("history says %q, not %q: %v", last, want, err)
		}
	}
}

func TestACodeEndsAndAStoppedNumberStays(t *testing.T) {
	e, other := moveEnv(t)
	_, code := e.moveCode(e.org)
	e.advance(moveCodeLasts + time.Minute)
	if status, _ := e.receives(other, code, 5); status != 400 {
		t.Fatalf("after 7 days: %d", status)
	}
	_, code = e.moveCode(e.org)
	if status, _ := e.staff("DELETE", "/"+e.number+"/move", map[string]any{"org_id": other, "staff": "Ben"}); status != 404 {
		t.Fatalf("another agency ended it: %d", status)
	}
	if status, _ := e.staff("DELETE", "/"+e.number+"/move", map[string]any{"org_id": e.org, "staff": "Ann"}); status != 200 {
		t.Fatal(status)
	}
	if status, _ := e.receives(other, code, 5); status != 400 {
		t.Fatalf("after it was ended: %d", status)
	}

	// Locked after the code was made, not paid for, or given back: it stays.
	for name, set := range map[string]string{"locked": "locked_at", "not paid for": "unpaid_at", "given back": "ends_at"} {
		_, code := e.moveCode(e.org)
		if _, err := e.s.st.db.Exec(t.Context(), `UPDATE numbers SET `+set+` = now()`); err != nil {
			t.Fatal(err)
		}
		if status, _ := e.receives(other, code, 5); status != 409 {
			t.Errorf("%s, with a code: %d", name, status)
		}
		if status, _ := e.moveCode(e.org); status != 409 {
			t.Errorf("%s, a new code: %d", name, status)
		}
		if status, _ := e.staff("POST", "/"+e.number+"/move-to", map[string]any{"org_id": e.org, "to_org": other, "user_id": e.user, "staff": "Mona"}); status != 409 {
			t.Errorf("%s, by staff: %d", name, status)
		}
		if _, err := e.s.st.db.Exec(t.Context(), `UPDATE numbers SET `+set+` = NULL`); err != nil {
			t.Fatal(err)
		}
	}
	for range searchesAnHour {
		e.receives(other, "AAAAA-AAAAA", 5)
	}
	if status, _ := e.receives(other, "AAAAA-AAAAA", 5); status != 429 {
		t.Fatalf("codes can be tried for ever: %d", status)
	}
}

// Staff move a number at once, whatever the other agency's plan has, and never to one that is not there.
func TestStaffMoveANumber(t *testing.T) {
	e, other := moveEnv(t)
	send := func(to string) (int, map[string]any) {
		return e.staff("POST", "/"+e.number+"/move-to", map[string]any{"org_id": e.org, "to_org": to, "user_id": e.user, "staff": "Mona"})
	}
	for _, to := range []string{"", e.org, newUUID()} {
		if status, _ := send(to); status != 400 {
			t.Errorf("to %q: %d", to, status)
		}
	}
	_, code := e.moveCode(e.org)
	if status, out := send(other); status != 200 || out["arrived"] != true {
		t.Fatalf("%d %v", status, out)
	}
	if n := e.has(other)[e.number]; n == nil || n["by_agency"] != false {
		t.Fatalf("one staff gave is not the agency's own to pay for: %v", n)
	}
	if status, _ := e.receives(e.org, code, 5); status != 400 {
		t.Fatalf("the owner's code outlived it: %d", status)
	}
}

// D444: nothing the first agency registered goes along. Until the carriers took the number off its texting campaign it stays, a STOP to
// it still counts, and then it goes by itself.
func TestANumberWaitsForItsTextingCampaign(t *testing.T) {
	e, other := moveEnv(t)
	ctx := t.Context()
	slow := &deaf{registrar: e.s.reg, asked: map[string]int{}, slow: true}
	e.s.reg = slow
	if _, err := e.s.st.db.Exec(ctx, `UPDATE numbers SET campaign_id = 'campaign-1', campaign_status = 'ASSIGNED'`); err != nil {
		t.Fatal(err)
	}
	_, code := e.moveCode(e.org)
	if status, out := e.receives(other, code, 5); status != 202 || out["arrived"] != false {
		t.Fatalf("%d %v", status, out)
	}
	if n := e.has(e.org)[e.number]; n == nil || n["moving"] != true || len(e.has(other)) != 0 {
		t.Fatalf("on its way: %v", n)
	}
	if status, _ := e.moveCode(e.org); status != 409 {
		t.Fatalf("another code while it is on its way: %d", status)
	}
	if status, _ := e.staff("DELETE", "/"+e.number+"/move", map[string]any{"org_id": e.org, "staff": "Ann"}); status != 409 {
		t.Fatalf("ended after it was taken: %d", status)
	}
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15126660001", "to": e.number, "text": "STOP"})
	e.sim.drain()
	stopped := func(org, phone string) bool {
		var yes bool
		if err := e.s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sms_opt_outs WHERE org_id = $1 AND phone_number = $2)`, org, phone).Scan(&yes); err != nil {
			t.Fatal(err)
		}
		return yes
	}
	if !stopped(e.org, "+15126660001") {
		t.Fatal("a STOP was lost while the number waited")
	}
	if err := e.s.finishMoves(ctx); err != nil || len(e.has(other)) != 0 {
		t.Fatalf("it went before the carriers were done: %v", err)
	}
	// Two leads the first agency texted from it, one of them only from another number.
	for lead, from := range map[string]string{"+15126660002": e.number, "+15126660003": "+15125550999"} {
		if _, err := e.s.st.db.Exec(ctx, `INSERT INTO sms_messages (id, org_id, user_id, direction, from_number, to_number, body, route, status) VALUES ($1, $2, $3, 'outgoing', $4, $5, 'Hi', '', 'delivered')`,
			newUUID(), e.org, e.user, from, lead); err != nil {
			t.Fatal(err)
		}
	}
	slow.slow = false
	if err := e.s.finishMoves(ctx); err != nil {
		t.Fatal(err)
	}
	var campaign string
	var texts bool
	if err := e.s.st.db.QueryRow(ctx, `SELECT campaign_id, texts FROM numbers WHERE phone_number = $1 AND org_id = $2`, e.number, other).Scan(&campaign, &texts); err != nil || campaign != "" || !texts {
		t.Fatalf("arrived on %q, texts %v: %v", campaign, texts, err)
	}
	// Their STOP now arrives at the new agency, and still counts for the one that texted them.
	for _, lead := range []string{"+15126660002", "+15126660003"} {
		e.simCall("/sim/inbound-sms", map[string]any{"from": lead, "to": e.number, "text": "Stop"})
	}
	e.sim.drain()
	got := []bool{stopped(other, "+15126660002"), stopped(e.org, "+15126660002"), stopped(other, "+15126660003"), stopped(e.org, "+15126660003")}
	if !slices.Equal(got, []bool{true, true, true, false}) {
		t.Fatalf("stopped for %v", got)
	}
}
