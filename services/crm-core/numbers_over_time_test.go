package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// D442, a year in minutes: an unpaid month, 7 days, payment hold on the newest, 30 days, gone; a smaller plan; giving back.
func TestNumbersOverTime(t *testing.T) {
	e := newEnv(t)
	e.seed()
	now := time.Now().UTC().Truncate(time.Second)
	e.s.now = func() time.Time { return now }
	day := 24 * time.Hour
	type num struct {
		Phone    string     `json:"phone_number"`
		Since    time.Time  `json:"since"`
		ByAgency bool       `json:"by_agency"`
		Unpaid   bool       `json:"unpaid"`
		EndsAt   *time.Time `json:"ends_at"`
	}
	var has []num
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ask struct {
			Phones []string   `json:"phone_numbers"`
			EndsAt *time.Time `json:"ends_at"`
			OrgID  string     `json:"org_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&ask)
		if r.Method == "PUT" && ask.OrgID != orgA {
			t.Errorf("asked about %q", ask.OrgID)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/agencies"):
			_ = json.NewEncoder(w).Encode(map[string]any{"orgs": []string{orgA}})
			return
		case strings.HasSuffix(r.URL.Path, "/unpaid"):
			for i := range has {
				has[i].Unpaid = slices.Contains(ask.Phones, has[i].Phone)
			}
		case strings.HasSuffix(r.URL.Path, "/ending"):
			for i := range has {
				if strings.Contains(r.URL.Path, "/"+has[i].Phone+"/") {
					has[i].EndsAt = ask.EndsAt
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"numbers": has, "order": nil})
	}))
	defer dialer.Close()
	status, places, next := "active", 2, any(nil)
	start, end := now.Add(-20*day), now.Add(10*day)
	var opened map[string]any
	nexts := 0
	billing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ask map[string]any
		_ = json.NewDecoder(r.Body).Decode(&ask)
		switch {
		case strings.HasSuffix(r.URL.Path, "/standing"):
			_ = json.NewEncoder(w).Encode(map[string]any{"period_end": now.Add(12 * day)})
		case strings.HasSuffix(r.URL.Path, "/numbers/next"):
			nexts, next = nexts+1, ask["places"]
			_, _ = w.Write([]byte(`{}`))
		case strings.HasSuffix(r.URL.Path, "/numbers/page"):
			_, _ = w.Write([]byte(`{"url":"https://pay.example.com/card"}`))
		case strings.HasSuffix(r.URL.Path, "/number-orders"):
			opened = ask
			_ = json.NewEncoder(w).Encode(map[string]any{"id": ask["order_id"], "state": "awaiting_payment", "url": "https://pay.example.com/o"})
		default:
			pays, n := places, 1
			if status != "active" {
				pays = 0
			}
			_, _ = fmt.Sscan(r.URL.Query().Get("quantity"), &n)
			_ = json.NewEncoder(w).Encode(map[string]any{"open": true, "price_minor": 300, "currency": "USD", "places": pays, "status": status, "now_minor": 300 * n,
				"next_places": next, "period_start": start, "period_end": end})
		}
	}))
	defer billing.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken, e.s.cfg.billingURL, e.s.cfg.billingToken = dialer.URL, "dialer", billing.URL, "billing"
	plan, planErr := 2, error(nil)
	e.s.planNumbersFn = func(context.Context, string) (int, error) { return plan, planErr }
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	admin := newID(t)
	g.Roles = []string{"admin"}
	e.rules.grants[admin+"|"+orgA] = g

	fresh := func() { // s1 staff gave; a1 to a3 the agency took, a3 last
		has = []num{{Phone: "a1", Since: now.Add(-300 * day), ByAgency: true}, {Phone: "a2", Since: now.Add(-200 * day), ByAgency: true},
			{Phone: "a3", Since: now.Add(-100 * day), ByAgency: true}, {Phone: "s1", Since: now.Add(-10 * day)}}
	}
	step := func() {
		t.Helper()
		if err := e.s.stepAllNumbers(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	stopped := func() string {
		list := []string{}
		for _, n := range has {
			if n.Unpaid {
				list = append(list, n.Phone)
			}
		}
		return strings.Join(list, " ")
	}
	told := func() int {
		c, err := e.s.notCoveredOf(t.Context(), orgA)
		if err != nil {
			t.Fatal(err)
		}
		if c == nil {
			return -1
		}
		return c.Told
	}
	want := func(when, unpaid string, step int) {
		t.Helper()
		if stopped() != unpaid || told() != step {
			t.Fatalf("%s: stopped %q, told %d; want %q, %d", when, stopped(), told(), unpaid, step)
		}
	}

	fresh()
	step()
	want("all covered", "", -1)

	// The month is not paid.
	status = "past_due"
	step()
	want("the first day", "", 1)
	now = now.Add(5 * day)
	step()
	want("two days before", "", 2)
	planErr = errors.New("away")
	now = now.Add(3 * day)
	step()
	want("billing does not say what the plan has", "", 2)
	planErr = nil
	step()
	want("after 7 days, the newest it took", "a2 a3", 3)
	status = "active"
	step()
	want("paid", "", -1)

	// Never paid.
	status = "past_due"
	step()
	now = now.Add(8 * day)
	step()
	want("again after 7 days", "a2 a3", 3)
	now = now.Add(30 * day)
	step()
	if has[1].EndsAt == nil || has[2].EndsAt == nil || has[0].EndsAt != nil || has[3].EndsAt != nil || told() != 4 {
		t.Fatalf("after 30 more days: %+v", has)
	}
	has = []num{has[0], has[3]} // the phone service took them
	step()
	want("the rest are covered", "", -1)

	// A smaller plan: the owner gives one back, and that one stops first.
	fresh()
	status, places, plan = "ended", 0, 5
	step()
	want("a plan with room", "", -1)
	plan = 3
	step()
	want("a smaller plan", "", 1)
	call := func(who string, ago time.Duration, method, path, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, e.ts.URL+"/api/v1/phone-numbers"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
			m["sub"], m["name"], m["email"], m["mfa"], m["auth_time"] = who, "Alice", "alice@example.com", true, now.Add(-ago).Unix()
			m["iat"], m["exp"] = now.Unix(), now.Add(5*time.Minute).Unix()
		}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-callerwhale-org", orgA)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	for _, path := range []struct{ method, path, body string }{{"PUT", "/a1/give-back", `{"on":true}`}, {"POST", "/pay-to-keep", `{"amount_minor":300}`}, {"POST", "/payment-page", ``}} {
		if code, _ := call(admin, 0, path.method, path.path, path.body); code != 403 {
			t.Errorf("%s by an admin: %d", path.path, code)
		}
		if code, _ := call(alice, 6*time.Minute, path.method, path.path, path.body); code != 403 {
			t.Errorf("%s with an old code: %d", path.path, code)
		}
	}
	if has[0].EndsAt != nil || opened != nil {
		t.Fatal("something was done anyway")
	}
	if code, out := call(alice, 0, "PUT", "/a1/give-back", `{"on":true}`); code != 200 || has[0].EndsAt == nil || !has[0].EndsAt.Equal(now.Add(12*day)) {
		t.Fatalf("given back with the plan's month: %d %v %v", code, out, has[0].EndsAt)
	}
	now = now.Add(7 * day)
	step()
	want("the one given back stops first", "a1", 3)
	if _, out := call(alice, 0, "GET", "", ""); out["buying"].(map[string]any)["not_covered"].(map[string]any)["now_minor"] != 300.0 {
		t.Fatalf("the page is told %v", out["buying"])
	}
	if code, out := call(alice, 0, "POST", "/pay-to-keep", `{"amount_minor":300}`); code != 200 || out["url"] != "https://pay.example.com/o" ||
		opened["quantity"] != 1.0 || opened["target"] != 4.0 || opened["payer_id"] != alice {
		t.Fatalf("paying to keep: %d %v %v", code, out, opened)
	}
	status, places = "active", 1
	start, end = now, now.Add(30*day)
	step()
	want("paid for", "", -1)
	if code, _ := call(alice, 0, "POST", "/pay-to-keep", `{"amount_minor":300}`); code != 409 {
		t.Fatalf("paid for what is covered: %d", code)
	}

	// Paid numbers given back: with the paid month, and the next month costs less; one taken during the month stays through a full one.
	fresh()
	plan, places, nexts, next = 2, 2, 0, nil
	if code, _ := call(alice, 0, "PUT", "/a3/give-back", `{"on":true}`); code != 200 || !has[2].EndsAt.Equal(end) || next != 1.0 {
		t.Fatalf("given back: %d %v, pays for %v", code, has[2].EndsAt, next)
	}
	step()
	if nexts != 1 {
		t.Fatalf("billing was told %d times", nexts)
	}
	if code, _ := call(alice, time.Hour, "PUT", "/a3/give-back", `{"on":false}`); code != 200 || has[2].EndsAt != nil || next != 2.0 {
		t.Fatalf("kept after all: %d %v", code, next)
	}
	now = now.Add(5 * day)
	has[2].Since = now
	next = nil
	if call(alice, 0, "PUT", "/a3/give-back", `{"on":true}`); !has[2].EndsAt.Equal(end.AddDate(0, 0, 31)) || next != nil {
		t.Fatalf("taken this month: %v, pays for %v", has[2].EndsAt, next)
	}
	// The next month: it pays for one less from then on, and the days between the two are not worth a warning.
	now, start, end = end.Add(day), end, end.Add(28*day)
	step()
	if next != 1.0 {
		t.Fatalf("pays for %v", next)
	}
	now, start, end, places, next = end.Add(time.Hour), end, end.Add(31*day), 1, nil
	step()
	want("leaving within days", "", -1)
	if code, _ := call(alice, 0, "PUT", "/zz/give-back", `{"on":true}`); code != 404 {
		t.Fatalf("a number it does not have: %d", code)
	}
	if code, out := call(alice, 0, "POST", "/payment-page", ""); code != 200 || out["url"] != "https://pay.example.com/card" {
		t.Fatalf("the payment page: %d %v", code, out)
	}
}

func TestWhichNumbersStopFirst(t *testing.T) {
	at, back := time.Now(), time.Now().Add(time.Hour)
	got := stopFirst([]agencyNumber{{Phone: "old", Since: at.Add(-time.Hour), ByAgency: true}, {Phone: "x3", Since: at, ByAgency: true, Default: true}, {Phone: "x1", Since: at, ByAgency: true},
		{Phone: "x2", Since: at, ByAgency: true}, {Phone: "staff", Since: at}, {Phone: "back", Since: at.Add(-2 * time.Hour), ByAgency: true, EndsAt: &back}})
	if strings.Join(got, " ") != "back x2 x1 x3 old" {
		t.Fatal(got)
	}
}
