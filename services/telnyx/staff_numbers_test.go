package telnyx

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func phonesOf(list any) []string {
	out := []string{}
	for _, v := range list.([]any) {
		if m, ok := v.(map[string]any); ok {
			v = m["phone_number"]
		}
		out = append(out, v.(string))
	}
	return out
}

// Staff find numbers, buy them for an agency, and take one back: it is then free for another agency, which could not have it before.
func TestStaffBuyGiveAndTakeBackNumbers(t *testing.T) {
	e := newEnv(t)
	rules := e.s.rules.(*fakeRules)
	other, owner := newUUID(), newUUID()
	rules.grants[owner+"|"+other] = grantReply{Allowed: true}

	if status, _ := e.staff("GET", "/for-sale?area_code=5a2", nil); status != 400 {
		t.Fatalf("a wrong area code: %d", status)
	}
	_, out := e.staff("GET", "/for-sale?area_code=737", nil)
	sale := phonesOf(out["numbers"])
	if len(sale) != 10 || out["numbers"].([]any)[0].(map[string]any)["monthly_cost"] != "1.00" {
		t.Fatalf("for sale: %v", out)
	}
	buy := map[string]any{"org_id": e.org, "user_id": e.user, "staff": "Mona", "phone_numbers": []string{sale[0], sale[1], sale[0]}}
	if status, out := e.staff("POST", "/buy", buy); status != 200 || len(out["bought"].([]any)) != 2 {
		t.Fatalf("buying: %d %v", status, out)
	}
	if status, _ := e.staff("POST", "/buy", buy); status != 409 {
		t.Fatalf("the same numbers bought again: %d", status)
	}
	if len(e.sim.numbers) != 2 {
		t.Fatalf("the account has %v", e.sim.numbers)
	}
	for name, wrong := range map[string]map[string]any{
		"abroad":       {"phone_numbers": []string{"+447700900123"}},
		"none":         {"phone_numbers": []string{}},
		"not a member": {"phone_numbers": []string{sale[2]}, "user_id": newUUID()},
		"nobody asks":  {"phone_numbers": []string{sale[2]}, "staff": ""},
	} {
		body := map[string]any{"org_id": e.org, "user_id": e.user, "staff": "Mona"}
		for k, v := range wrong {
			body[k] = v
		}
		if status, _ := e.staff("POST", "/buy", body); status != 400 {
			t.Errorf("%s: %d", name, status)
		}
	}

	toOther := map[string]any{"org_id": other, "user_id": owner}
	if status, _ := e.giveNumber(sale[0], toOther); status != 409 {
		t.Fatalf("another agency's number was given: %d", status)
	}
	if status, _ := e.staff("POST", "/"+sale[0]+"/take-back", map[string]any{"org_id": other, "staff": "Mona"}); status != 404 {
		t.Fatalf("taken back from an agency that does not have it: %d", status)
	}
	if status, out := e.staff("POST", "/"+sale[0]+"/take-back", map[string]any{"org_id": e.org, "staff": "Mona"}); status != 200 {
		t.Fatalf("taking back: %d %v", status, out)
	}
	_, out = e.staff("GET", "?org="+e.org, nil)
	if free := phonesOf(out["free"]); len(free) != 1 || free[0] != sale[0] {
		t.Fatalf("free: %v", free)
	}
	if got := phonesOf(out["numbers"]); len(got) != 2 || got[1] != sale[1] {
		t.Fatalf("the agency's: %v", got)
	}
	if h := out["history"].([]any); h[0].(map[string]any)["action"] != "taken_back" || h[1].(map[string]any)["action"] != "bought" || h[1].(map[string]any)["staff"] != "Mona" {
		t.Fatalf("history: %v", h)
	}
	if status, _ := e.giveNumber(sale[0], toOther); status != 409 {
		t.Fatalf("given to another agency before it rested: %d", status)
	}
	if _, err := e.s.st.db.Exec(t.Context(), `UPDATE number_rests SET until = now() - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	if status, out := e.giveNumber(sale[0], toOther); status != 200 {
		t.Fatalf("given to another agency: %d %v", status, out)
	}
	_, out = e.staff("GET", "?org="+other, nil)
	if n := out["numbers"].([]any)[0].(map[string]any); n["default"] != true || n["daily_limit"] != 100.0 {
		t.Fatalf("an agency's first number is its default: %v", n)
	}

	token := e.s.cfg.crmToken
	e.s.cfg.crmToken = ""
	if status, _ := e.staff("GET", "?org="+e.org, nil); status != 401 {
		t.Fatalf("without a secret: %d", status)
	}
	e.s.cfg.crmToken = token
}

// An order the phone company refuses, or never answers, gives the agency nothing, and staff are told which of the two it was.
func TestAnOrderThatFailsGivesNothing(t *testing.T) {
	e := newEnv(t)
	status := http.StatusUnprocessableEntity
	account := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSON(w, 200, map[string]any{"data": []any{}})
			return
		}
		telnyxError(w, status, "10015", "No funds", "Insufficient funds.")
	}))
	defer account.Close()
	e.s.carrier = &telnyx{base: account.URL, key: "k", connectionID: "calls", http: account.Client()}
	buy := map[string]any{"org_id": e.org, "user_id": e.user, "staff": "Mona", "phone_numbers": []string{"+17375550101"}}
	got, out := e.staff("POST", "/buy", buy)
	if got != 503 || out["error"].(map[string]any)["message"] != "The phone company did not sell the numbers: Insufficient funds. Nothing was bought." {
		t.Errorf("refused: %d %v", got, out)
	}
	status = 500
	if got, out := e.staff("POST", "/buy", buy); got != 202 || len(out["pending"].([]any)) != 1 {
		t.Errorf("no answer: %d %v", got, out)
	}
	if got, _ := e.staff("POST", "/buy", buy); got != 409 {
		t.Errorf("asked again while it is being bought: %d", got)
	}
	var n int
	if err := e.s.st.db.QueryRow(t.Context(), `SELECT count(*) FROM numbers WHERE phone_number = '+17375550101'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("given: %d %v", n, err)
	}
}

// A number on the agency's texting campaign comes off it before the agency loses it.
func TestANumberLeavesItsCampaignBeforeItIsTakenBack(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.sim.mu.Lock()
	e.sim.onCampaign = map[string]string{e.number: "campaign-1"}
	e.sim.mu.Unlock()
	if _, err := e.s.st.db.Exec(ctx, `UPDATE numbers SET campaign_id = 'campaign-1', campaign_status = 'ASSIGNED'`); err != nil {
		t.Fatal(err)
	}
	if status, out := e.staff("POST", "/"+e.number+"/take-back", map[string]any{"org_id": e.org, "staff": "Mona"}); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
	e.sim.mu.Lock()
	defer e.sim.mu.Unlock()
	if on := e.sim.onCampaign[e.number]; on != "" {
		t.Fatalf("still on %s", on)
	}
}

// D436: calls to new leads are spread evenly over the agency's numbers; a lead keeps the number it knows; one that made its calls for
// the day, that nobody answers or that rests waits; one given to a person is theirs; and no call is ever stopped by any of it.
func TestCallsAreSpreadOverTheNumbers(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, b, c := e.number, "+15125550200", "+15125550300"
	for _, p := range []string{b, c} {
		if status, out := e.giveNumber(p, map[string]any{"user_id": e.user}); status != 200 {
			t.Fatalf("%d %v", status, out)
		}
	}
	sc := scope{orgID: e.org, userID: e.user}
	lead := 0
	called := func(from, to string, answered bool) {
		t.Helper()
		if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, answered_at) VALUES ($1, $2, $3, 'outgoing', $4, $5, CASE WHEN $6 THEN now() END)`,
			newUUID(), e.org, e.user, from, to, answered); err != nil {
			t.Fatal(err)
		}
	}
	next := func(sc scope, to string) string {
		t.Helper()
		from, err := e.s.numberFor(ctx, sc, leadInfo{Phone: to}, "", "calls")
		if err != nil {
			t.Fatal(err)
		}
		return from
	}
	fresh := func() string { lead++; return fmt.Sprintf("+1512666%04d", lead) }
	count := map[string]int{}
	first := ""
	for range 30 {
		to := fresh()
		from := next(sc, to)
		called(from, to, true)
		count[from]++
		if first == "" {
			first = from
		}
	}
	if count[a] != 10 || count[b] != 10 || count[c] != 10 {
		t.Fatalf("30 calls went out as %v", count)
	}
	if got := next(sc, "+15126660001"); got != first {
		t.Fatalf("a lead called from %s is now called from %s", first, got)
	}

	set := func(phone string, ask map[string]any) {
		t.Helper()
		ask["user_id"] = e.user
		if status, out := e.giveNumber(phone, ask); status != 200 {
			t.Fatalf("%d %v", status, out)
		}
	}
	set(a, map[string]any{"daily_limit": 10}) // made its calls
	set(b, map[string]any{"resting": true})
	for range 5 {
		if got := next(sc, fresh()); got != c {
			t.Fatalf("called from %s, want the only number left, %s", got, c)
		}
		called(c, fresh(), true)
	}
	for range 60 {
		called(c, fresh(), false) // nobody answers it any more: 15 of 75
	}
	for range 40 {
		called(c, fresh(), false) // 15 of 115
	}
	if got := next(sc, fresh()); got != a {
		t.Fatalf("with every number tired, calls still go out from the one that called least: %s", got)
	}

	set(a, map[string]any{})
	set(b, map[string]any{"assigned_to": e.user})
	agent := scope{orgID: e.org, userID: newUUID()}
	for range 3 {
		if got := next(agent, fresh()); got != a {
			t.Fatalf("someone else calls from a number given to one person: %s", got)
		}
		called(a, fresh(), true)
	}
	if got := next(sc, fresh()); got != b {
		t.Fatalf("their own number, which called less: %s", got)
	}
}

// Choosing a number stays quick with many calls behind it.
func TestChoosingANumberIsQuick(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for i := range 10 {
		e.giveNumber(fmt.Sprintf("+15125551%03d", i), map[string]any{"user_id": e.user})
	}
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, created_at)
		SELECT gen_random_uuid(), $1, $2, 'outgoing', '+15125551' || lpad((i % 10)::text, 3, '0'), '+1512' || (2000000 + i), now() - make_interval(mins => i % 40000) FROM generate_series(1, 60000) i`, e.org, e.user); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.st.db.Exec(ctx, `ANALYZE calls`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	for i := range 10 {
		if _, err := e.s.numberFor(ctx, scope{orgID: e.org, userID: e.user}, leadInfo{Phone: fmt.Sprintf("+1512777%04d", i)}, "", "calls"); err != nil {
			t.Fatal(err)
		}
	}
	each := time.Since(start) / 10
	t.Logf("%v a choice", each)
	if each > 150*time.Millisecond {
		t.Fatalf("%v a choice", each)
	}
}
