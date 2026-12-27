package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Only the agency's owner, with a code from the last minutes, opens the payment provider's pages. They pay as themselves whatever the
// request says, they see exactly what is charged, and billing's refusals reach them in its words.
func TestTheOwnerPaysForThePlanOnline(t *testing.T) {
	w, fake, plain := lifecycleWorld(t)
	owner := w.stepped("boss@example.com").access()
	member := w.stepped("nia@example.com").access()
	boss := w.idOf("boss@example.com")
	fake.mu.Lock()
	fake.owner = boss
	fake.joined[w.idOf("nia@example.com")] = true
	fake.roles = map[string][]string{w.idOf("nia@example.com"): {"admin"}}
	fake.mu.Unlock()
	base := "/v1/orgs/" + flowOrg

	// With no billing service nothing is on sale, and nothing can be opened.
	if a := w.call("GET", base+"/billing", nil, owner); a.status != 200 || a.body["open"] != false || a.body["buy"] != false || a.body["manage"] != false {
		t.Fatalf("no billing service: %d %v", a.status, a.body)
	}
	if a := w.call("POST", base+"/checkout", map[string]any{"plan": "solo"}, owner); a.status != 503 || a.str("code") != "payments_off" {
		t.Fatalf("checkout without billing: %d %v", a.status, a.body)
	}

	var mu sync.Mutex
	var asked []map[string]any
	standing, status, answer := `{"provider":"comp","provider_paid":true}`, 200, `{"url":"https://checkout.stripe.com/c/pay/1"}`
	billing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("billing was asked without auth's token: %s", r.URL.Path)
		}
		switch r.Method + " " + r.URL.Path {
		case "GET " + base + "/standing":
			_, _ = rw.Write([]byte(standing))
		case "GET /api/v1/plans":
			_, _ = rw.Write([]byte(`{"plans":[
				{"key":"trial","name":"Free trial","seats":1,"monthly_minutes":30,"price_minor":0,"currency":"USD","per_person":false,"on_sale":false},
				{"key":"solo","name":"Solo","seats":1,"monthly_minutes":3000,"price_minor":17900,"currency":"USD","per_person":false,"on_sale":true},
				{"key":"team","name":"Team","seats":3,"monthly_minutes":9000,"price_minor":43800,"currency":"USD","per_person":true,"on_sale":true}]}`))
		case "POST " + base + "/checkout", "POST " + base + "/plan-upgrade", "POST " + base + "/billing-portal":
			body := map[string]any{"page": r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]}
			_ = json.NewDecoder(r.Body).Decode(&body)
			asked = append(asked, body)
			rw.WriteHeader(status)
			_, _ = rw.Write([]byte(answer))
		default:
			t.Errorf("billing was asked %s %s", r.Method, r.URL.Path)
		}
	}))
	defer billing.Close()
	w.s.cfg.billingURL, w.s.cfg.billingToken = billing.URL, "token"
	set := func(newStanding string, newStatus int, newAnswer string) {
		mu.Lock()
		standing, status, answer = newStanding, newStatus, newAnswer
		mu.Unlock()
	}

	seen := w.call("GET", base+"/billing", nil, owner)
	plans, _ := seen.body["plans"].([]any)
	if seen.status != 200 || seen.body["open"] != true || seen.body["buy"] != true || seen.body["manage"] != false || len(plans) != 2 {
		t.Fatalf("a plan staff gave: %d %v", seen.status, seen.body)
	}
	if team := plans[1].(map[string]any); team["price_minor"] != 14600.0 || team["people"] != 3.0 || team["per_person"] != true || team["minutes"] != 3000.0 {
		t.Fatalf("Team is priced for each person, from three: %v", team)
	}

	// Not an admin of the agency, nor its owner without a fresh code.
	for path, method := range map[string]string{"/billing": "GET", "/checkout": "POST", "/plan-upgrade": "POST", "/billing-portal": "POST"} {
		if a := w.call(method, base+path, map[string]any{"plan": "solo"}, member); a.status != 403 || a.str("code") != "forbidden" {
			t.Errorf("a member, %s: %d %v", path, a.status, a.body)
		}
		if a := w.call(method, base+path, map[string]any{"plan": "solo"}, ""); a.status != 401 {
			t.Errorf("nobody, %s: %d", path, a.status)
		}
	}
	fake.mu.Lock()
	fake.owner = w.idOf("owner@example.com")
	fake.mu.Unlock()
	for _, path := range []string{"/checkout", "/plan-upgrade", "/billing-portal"} {
		if a := w.call("POST", base+path, map[string]any{"plan": "solo"}, plain); a.status != 403 || a.str("code") != "step_up_required" {
			t.Errorf("the owner without a code, %s: %d %v", path, a.status, a.body)
		}
	}
	fake.mu.Lock()
	fake.owner = boss
	fake.mu.Unlock()
	for _, body := range []map[string]any{{}, {"plan": strings.Repeat("x", 41)}, {"plan": "team", "people": -1}, {"plan": "team", "people": 1001}} {
		for _, path := range []string{"/checkout", "/plan-upgrade"} {
			if a := w.call("POST", base+path, body, owner); a.status != 400 {
				t.Errorf("%s %v: %d", path, body, a.status)
			}
		}
	}
	if len(asked) != 0 {
		t.Fatalf("billing heard of refused requests: %v", asked)
	}

	// The owner pays as themselves, whoever the request names.
	a := w.call("POST", base+"/checkout", map[string]any{"plan": "team", "people": 5, "payer_id": "someone-else", "email": "other@example.com"}, owner)
	if a.status != 200 || a.str("url") != "https://checkout.stripe.com/c/pay/1" {
		t.Fatalf("checkout: %d %v", a.status, a.body)
	}
	if got := asked[0]; got["plan"] != "team" || got["people"] != 5.0 || got["payer_id"] != boss || got["email"] != "boss@example.com" {
		t.Fatalf("billing was asked for: %v", got)
	}

	// Billing's own refusals keep their words; an address that is none, or a refused token, is only "not available".
	set(standing, 400, `{"error":"Team is for 3 people or more.","code":"too_few_people"}`)
	if a := w.call("POST", base+"/checkout", map[string]any{"plan": "team", "people": 2}, owner); a.status != 400 || a.str("code") != "too_few_people" || a.str("error") != "Team is for 3 people or more." {
		t.Fatalf("two people: %d %v", a.status, a.body)
	}
	set(standing, 200, `{"url":"javascript:alert(1)"}`)
	if a := w.call("POST", base+"/checkout", map[string]any{"plan": "solo"}, owner); a.status != 503 {
		t.Fatalf("an address that is none: %d %v", a.status, a.body)
	}
	set(standing, 401, `{"error":"This request is for Caller Whale's own services.","code":"unknown_caller"}`)
	if a := w.call("POST", base+"/billing-portal", nil, owner); a.status != 503 || a.str("code") != "billing_unavailable" {
		t.Fatalf("a refused token: %d %v", a.status, a.body)
	}

	// Who pays through Stripe manages it and cannot buy a second plan; after it is canceled they can do both.
	set(`{"provider":"stripe","provider_paid":true,"plan":"team","people":4,"status":"active"}`, 200, `{"url":"https://billing.stripe.com/p/session/1"}`)
	a = w.call("GET", base+"/billing", nil, owner)
	if has, _ := a.body["has"].(map[string]any); a.body["buy"] != false || a.body["manage"] != true || has["plan"] != "team" || has["people"] != 4.0 {
		t.Fatalf("paying through Stripe: %v", a.body)
	}
	// They move to a bigger plan on Stripe's page, and are told when a choice is not one.
	if a := w.call("POST", base+"/plan-upgrade", map[string]any{"plan": "team", "people": 6}, owner); a.status != 200 || a.str("url") != "https://billing.stripe.com/p/session/1" {
		t.Fatalf("upgrade: %d %v", a.status, a.body)
	}
	if got := asked[len(asked)-1]; got["page"] != "plan-upgrade" || got["plan"] != "team" || got["people"] != 6.0 || got["payer_id"] != nil {
		t.Fatalf("billing was asked for: %v", got)
	}
	paying := `{"provider":"stripe","provider_paid":true,"plan":"team","people":4,"status":"active"}`
	set(paying, 409, `{"error":"Choose a plan bigger than the one you have, for 4 people or more.","code":"not_bigger"}`)
	if a := w.call("POST", base+"/plan-upgrade", map[string]any{"plan": "solo"}, owner); a.status != 409 || a.str("code") != "not_bigger" {
		t.Fatalf("a smaller plan: %d %v", a.status, a.body)
	}
	set(strings.Replace(paying, "active", "past_due", 1), 200, `{"url":"https://billing.stripe.com/p/session/1"}`)
	if a := w.call("GET", base+"/billing", nil, owner); a.body["has"] != nil || a.body["manage"] != true {
		t.Fatalf("what is due is paid before an upgrade: %v", a.body)
	}
	if a := w.call("POST", base+"/billing-portal", nil, owner); a.status != 200 || a.str("url") != "https://billing.stripe.com/p/session/1" {
		t.Fatalf("the portal: %d %v", a.status, a.body)
	}
	set(`{"provider":"stripe","provider_paid":false}`, 200, "{}")
	if a := w.call("GET", base+"/billing", nil, owner); a.body["buy"] != true || a.body["manage"] != true || a.body["has"] != nil {
		t.Fatalf("canceled: %v", a.body)
	}
}
