package crm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// D441: the owner pays with a fresh code, billing is told what the server worked out and never what the page says, a number is bought only
// once billing says it is paid, and what did not arrive is chosen again or paid back.
func TestTheOwnerPaysForMoreNumbers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	has, held, heldState := 5, []string{}, ""
	var bought, billed map[string]any
	released := 0
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ask map[string]any
		_ = json.NewDecoder(r.Body).Decode(&ask)
		switch {
		case strings.HasSuffix(r.URL.Path, "/buy"):
			bought = ask
			if heldState != "reserved" {
				w.WriteHeader(409)
				_, _ = w.Write([]byte(`{"error":{"code":"conflict","message":"no longer held"}}`))
				return
			}
			has, heldState = has+len(held)-1, "done" // one of them was gone
		case strings.HasSuffix(r.URL.Path, "/release"):
			released++
			heldState = "released"
		case strings.HasSuffix(r.URL.Path, "/reserve"):
			billed = ask
		}
		var order any
		if heldState != "" {
			order = map[string]any{"id": "o1", "state": heldState, "phone_numbers": held, "missed": []string{}, "expires_at": time.Now().Add(20 * time.Minute)}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"numbers": make([]map[string]any, has), "order": order})
	}))
	defer dialer.Close()
	places, state, open, disputed, unused, quantity, target := 0, "", true, false, 0, 0, 0
	var opened, outcome map[string]any
	seen, closeSays := 0, 200
	billing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer billing" {
			w.WriteHeader(401)
			return
		}
		var ask map[string]any
		_ = json.NewDecoder(r.Body).Decode(&ask)
		order := func() any {
			if state == "" {
				return nil
			}
			return map[string]any{"id": "o1", "state": state, "quantity": quantity, "target": target, "unused": unused, "payer_id": alice, "url": "https://pay.example.com/o1"}
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/entitlements"):
			_, _ = w.Write([]byte(`{"limits":{"phone_numbers":5}}`))
		case strings.HasSuffix(r.URL.Path, "/tend"):
			_ = json.NewEncoder(w).Encode(map[string]any{"orgs": []string{orgA}})
		case strings.HasSuffix(r.URL.Path, "/dispute-seen"):
			seen, disputed = seen+1, false
			_, _ = w.Write([]byte(`{"ok":true}`))
		case strings.HasSuffix(r.URL.Path, "/close"):
			w.WriteHeader(closeSays)
			_, _ = w.Write([]byte(`{"error":"This order is being paid right now.","code":"being_paid"}`))
		case strings.HasSuffix(r.URL.Path, "/number-orders"):
			opened, state = ask, "awaiting_payment"
			quantity, target = int(ask["quantity"].(float64)), int(ask["target"].(float64))
			_ = json.NewEncoder(w).Encode(order())
		case strings.HasSuffix(r.URL.Path, "/outcome"):
			outcome, unused = ask, int(ask["unused"].(float64))
			switch {
			case unused == 0:
				state = "done"
			case ask["give_back"] == true:
				state, places = "refunded", places-unused
			default:
				state = "choosing"
			}
			_ = json.NewEncoder(w).Encode(order())
		default:
			n := 1
			_, _ = fmt.Sscan(r.URL.Query().Get("quantity"), &n)
			_ = json.NewEncoder(w).Encode(map[string]any{"open": open, "price_minor": 300, "currency": "USD", "places": places, "status": "active", "disputed": disputed, "now_minor": 300 * n, "order": order()})
		}
	}))
	defer billing.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken, e.s.cfg.billingURL, e.s.cfg.billingToken = dialer.URL, "dialer", billing.URL, "billing"
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	admin := newID(t)
	g.Roles = []string{"admin"}
	e.rules.grants[admin+"|"+orgA] = g

	const mine = "/api/v1/phone-numbers"
	page := func() map[string]any {
		_, out := e.call(alice, orgA, "GET", mine, nil)
		return out["buying"].(map[string]any)
	}
	pay := func(who string, ago time.Duration) (int, map[string]any) {
		req, _ := http.NewRequest("POST", e.ts.URL+mine+"/orders/o1/pay", strings.NewReader(`{"amount_minor":600,"quantity":1,"org_id":"x"}`))
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
			m["sub"], m["name"], m["email"], m["mfa"], m["auth_time"] = who, "Alice", "alice@example.com", true, time.Now().Add(-ago).Unix()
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

	// The plan is full: more can be held, since they can be paid for, and only then.
	open = false
	e.call(alice, orgA, "POST", mine+"/orders", map[string]any{"phone_numbers": []string{"a"}})
	if billed["included"] != 5.0 {
		t.Fatalf("held while nothing can be paid for: %v", billed)
	}
	open = true
	e.call(alice, orgA, "POST", mine+"/orders", map[string]any{"phone_numbers": []string{"a", "b"}})
	if billed["included"] != 30.0 {
		t.Fatalf("held to pay for: %v", billed)
	}
	held, heldState = []string{"a", "b"}, "reserved"
	if b := page(); b["to_pay"].(map[string]any)["quantity"] != 2.0 || b["to_pay"].(map[string]any)["now_minor"] != 600.0 {
		t.Fatalf("the page is told %v", b)
	}
	if status, _ := pay(admin, 0); status != 403 {
		t.Fatalf("an admin paid: %d", status)
	}
	if status, _ := pay(alice, 6*time.Minute); status != 403 || opened != nil {
		t.Fatalf("paid with an old code: %d", status)
	}
	status, out := pay(alice, 0)
	if status != 200 || out["url"] != "https://pay.example.com/o1" || opened["quantity"] != 2.0 || opened["target"] != 7.0 || opened["payer_id"] != alice || opened["email"] != "alice@example.com" {
		t.Fatalf("paying: %d %v %v", status, out, opened)
	}
	page()
	if bought != nil {
		t.Fatal("bought before it was paid")
	}
	if status, _ := e.call(alice, orgA, "POST", mine+"/orders", map[string]any{"phone_numbers": []string{"c"}}); status != 409 {
		t.Fatalf("held more while paying: %d", status)
	}
	closeSays = 409
	if status, _ := e.call(alice, orgA, "DELETE", mine+"/orders/o1", nil); status != 409 || released != 0 {
		t.Fatalf("let go while it is being paid: %d", status)
	}

	// Paid: the next look at the page buys them. One was gone, so another may be held in its place at no cost.
	state, places = "paid", 2
	b := page()
	if bought["paid"] != true || bought["org_id"] != orgA || bought["user_id"] != alice || outcome["unused"] != 1.0 || state != "choosing" {
		t.Fatalf("after paying: %v %v %s", bought, outcome, state)
	}
	if b["free"] != 7.0 || b["paid"].(map[string]any)["order"].(map[string]any)["payer_id"] != nil {
		t.Fatalf("the page is told %v", b)
	}
	e.call(alice, orgA, "POST", mine+"/orders", map[string]any{"phone_numbers": []string{"c"}})
	if billed["included"] != 7.0 {
		t.Fatalf("another in its place: %v", billed)
	}
	held, heldState, outcome = []string{"c"}, "reserved", nil
	if err := e.s.settleAllNumbers(t.Context()); err != nil || outcome != nil {
		t.Fatalf("paid back while another is held: %v %v", outcome, err)
	}
	has, heldState = 7, "done"
	if err := e.s.settleAllNumbers(t.Context()); err != nil || state != "done" {
		t.Fatalf("all arrived: %s %v", state, err)
	}

	// The money back, on asking: only the owner, only when something did not arrive.
	if status, _ := e.call(alice, orgA, "POST", mine+"/orders/o1/refund", nil); status != 409 {
		t.Fatalf("money back for what arrived: %d", status)
	}
	state, has, unused = "choosing", 6, 1
	if status, _ := e.call(admin, orgA, "POST", mine+"/orders/o1/refund", nil); status != 403 {
		t.Fatalf("an admin asked for money back: %d", status)
	}
	if status, _ := e.call(alice, orgA, "POST", mine+"/orders/o1/refund", nil); status != 200 || state != "refunded" || places != 1 {
		t.Fatalf("money back: %d %s %d", status, state, places)
	}

	// A bank asks about a payment: nothing more is bought, what was paid goes back, and staff see why.
	state, disputed, has, places, bought, heldState = "paid", true, 6, 2, nil, "reserved"
	if err := e.s.settleAllNumbers(t.Context()); err != nil || bought != nil || seen != 1 || state != "refunded" || released != 1 {
		t.Fatalf("disputed: %v %v %d %s %d", err, bought, seen, state, released)
	}
	if b := page(); b["stopped"] != true || !strings.Contains(b["reason"].(string), "bank") {
		t.Fatalf("the page is told %v", b)
	}
}

// Staff gave the agency more than its plan has: it pays only for what it adds, and still gets what it paid for.
func TestWhatIsFree(t *testing.T) {
	choosing := func(n int) *paidOrder { return &paidOrder{State: "choosing", Unused: n} }
	for _, c := range []struct {
		p                   paidNumbers
		included, has, more int
		free, extra         int
	}{
		{paidNumbers{}, 5, 3, 2, 5, 0},
		{paidNumbers{}, 5, 4, 3, 5, 2},
		{paidNumbers{Places: 2}, 5, 6, 3, 7, 2},
		{paidNumbers{}, 5, 8, 1, 5, 1},
		{paidNumbers{Places: 1, Order: choosing(1)}, 5, 8, 1, 9, 0},
		{paidNumbers{Places: 1, Order: choosing(1)}, 5, 5, 1, 6, 0},
	} {
		if free, extra := c.p.free(c.included, c.has), c.p.extra(c.included, c.has, c.more); free != c.free || extra != c.extra {
			t.Errorf("%+v: free %d, to pay %d", c, free, extra)
		}
	}
}
