package telnyx

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// agencyTakes asks what crm-core asks for an agency's owner.
func (e *env) agencyTakes(path string, more map[string]any) (int, map[string]any) {
	e.t.Helper()
	body := map[string]any{"org_id": e.org, "user_id": e.user, "staff": "Ann", "included": 5}
	for k, v := range more {
		body[k] = v
	}
	status, out := e.staff("POST", path, body)
	if order, ok := out["order"].(map[string]any); ok {
		return status, order
	}
	return status, out
}

func (e *env) offered(area string) []string {
	e.t.Helper()
	status, out := e.staff("GET", "/for-agency?org="+e.org+"&area_code="+area, nil)
	if status != 200 {
		e.t.Fatalf("searching: %d %v", status, out)
	}
	return phonesOf(out["numbers"])
}

func (e *env) hold(phones ...string) string {
	e.t.Helper()
	status, order := e.agencyTakes("/reserve", map[string]any{"phone_numbers": phones})
	if status != 200 || order["state"] != "reserved" {
		e.t.Fatalf("holding %v: %d %v", phones, status, order)
	}
	return order["id"].(string)
}

func (e *env) numbersNow() []string {
	e.t.Helper()
	_, out := e.staff("GET", "/agency?org="+e.org, nil)
	return phonesOf(out["numbers"])
}

func (e *env) simSays(what string) {
	e.sim.mu.Lock()
	e.sim.orderSaid = what
	e.sim.mu.Unlock()
}

func (e *env) simOrders() int {
	e.sim.mu.Lock()
	defer e.sim.mu.Unlock()
	return len(e.sim.orders)
}

// D440: the owner looks for numbers, holds them and takes them; only those offered, only as many as the plan has, once.
func TestAnAgencyTakesItsIncludedNumbers(t *testing.T) {
	e := newEnv(t)
	_, out := e.staff("GET", "/for-agency?org="+e.org+"&area_code=737", nil)
	if n := out["numbers"].([]any)[0].(map[string]any); n["monthly_cost"] != nil || n["upfront_cost"] != nil {
		t.Fatalf("the agency reads our prices: %v", n)
	}
	sale := phonesOf(out["numbers"])
	other := newUUID()
	e.s.rules.(*fakeRules).grants[e.user+"|"+other] = grantReply{Allowed: true}
	for name, c := range map[string]struct {
		more map[string]any
		want int
	}{
		"not offered":              {map[string]any{"phone_numbers": []string{"+17375559999"}}, 409},
		"offered to somebody else": {map[string]any{"phone_numbers": sale[:1], "org_id": other}, 409},
		"none":                     {map[string]any{"phone_numbers": []string{}}, 400},
		"past the plan":            {map[string]any{"phone_numbers": sale[:5]}, 409}, // it has one already
		"no plan":                  {map[string]any{"phone_numbers": sale[:1], "included": 0}, 409},
	} {
		if status, out := e.agencyTakes("/reserve", c.more); status != c.want {
			t.Errorf("%s: %d %v", name, status, out)
		}
	}

	id := e.hold(sale[0], sale[1], sale[0])
	if status, _ := e.agencyTakes("/reserve", map[string]any{"phone_numbers": sale[2:3]}); status != 409 {
		t.Fatalf("two open orders: %d", status)
	}
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", map[string]any{"org_id": other}); status != 404 {
		t.Fatalf("another agency bought it: %d", status)
	}
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", map[string]any{"included": 2}); status != 409 {
		t.Fatalf("the plan got smaller meanwhile: %d", status)
	}
	if e.simOrders() != 0 {
		t.Fatal("something was bought before it was asked for")
	}
	for range 2 { // the second click changes nothing
		status, order := e.agencyTakes("/orders/"+id+"/buy", map[string]any{"resting": true, "daily_limit": 900})
		if status != 200 || order["state"] != "done" || len(order["missed"].([]any)) != 0 {
			t.Fatalf("taking them: %d %v", status, order)
		}
	}
	if e.simOrders() != 1 || e.sim.orders[0].Reference != id {
		t.Fatalf("orders at Telnyx: %+v", e.sim.orders)
	}
	_, out = e.staff("GET", "?org="+e.org, nil)
	if got := phonesOf(out["numbers"]); len(got) != 3 || !slices.Contains(got, sale[0]) || !slices.Contains(got, sale[1]) {
		t.Fatalf("the agency has %v", got)
	}
	if n := out["numbers"].([]any)[1].(map[string]any); n["daily_limit"] != 100.0 || n["resting"] != false || n["user_id"] != e.user {
		t.Fatalf("a new number: %v", n)
	}
	if h := out["history"].([]any)[0].(map[string]any); h["action"] != "bought" || h["by"] != "agency" || h["staff"] != "Ann" {
		t.Fatalf("history: %v", h)
	}
	// The agency makes calls from it at once.
	if got, err := e.s.numberFor(t.Context(), scope{orgID: e.org, userID: e.user}, leadInfo{Phone: "+17375550188"}, "", "calls"); err != nil || !strings.HasPrefix(got, "+1737") {
		t.Fatalf("a lead near the new numbers is called from %s: %v", got, err)
	}
}

// Whatever Telnyx does, it is never asked twice for one purchase that it may have taken, and what it sold reaches the agency.
func TestAPurchaseIsFinishedWhateverTelnyxSays(t *testing.T) {
	e := newEnv(t)
	buy := func(phones ...string) (string, map[string]any) {
		id := e.hold(phones...)
		status, order := e.agencyTakes("/orders/"+id+"/buy", nil)
		if status != 200 {
			t.Fatalf("buying %v: %d %v", phones, status, order)
		}
		return id, order
	}
	finish := func() string {
		if err := e.s.finishPurchases(t.Context()); err != nil {
			t.Fatal(err)
		}
		order, err := e.s.lastOrder(t.Context(), e.org)
		if err != nil {
			t.Fatal(err)
		}
		return order.State
	}
	sale := e.offered("737")

	// Sold, but the answer was lost.
	e.simSays("lost")
	if _, order := buy(sale[0]); order["state"] != "buying" {
		t.Fatalf("lost answer: %v", order)
	}
	if status, _ := e.giveNumber(sale[0], map[string]any{"user_id": e.user}); status != 409 {
		t.Fatalf("staff gave away a number being bought: %d", status)
	}
	_, out := e.staff("GET", "?org="+e.org, nil)
	if free := phonesOf(out["free"]); len(free) != 0 {
		t.Fatalf("a number being bought is offered to staff: %v", free)
	}
	if got := finish(); got != "done" || e.simOrders() != 1 || !slices.Contains(e.numbersNow(), sale[0]) {
		t.Fatalf("after a lost answer: %s, %d orders, %v", got, e.simOrders(), e.numbersNow())
	}

	// Telnyx never got it: asked again, but only once its list has had time to show the first.
	e.simSays("down")
	buy(sale[1])
	e.simSays("")
	if got := finish(); got != "buying" || e.simOrders() != 1 {
		t.Fatalf("asked again at once: %s, %d orders", got, e.simOrders())
	}
	e.advance(orderAgain + time.Second)
	if got := finish(); got != "done" || e.simOrders() != 2 {
		t.Fatalf("not asked again: %s, %d orders", got, e.simOrders())
	}

	// Telnyx takes its time: the number is not the agency's until it says so.
	e.simSays("pending")
	if _, order := buy(sale[2]); order["state"] != "buying" || slices.Contains(e.numbersNow(), sale[2]) {
		t.Fatalf("a pending order: %v", order)
	}
	if got := finish(); got != "buying" {
		t.Fatalf("still pending: %s", got)
	}
	e.sim.mu.Lock()
	e.sim.fill(e.sim.orders[2])
	e.sim.mu.Unlock()
	if got := finish(); got != "done" || e.simOrders() != 3 || !slices.Contains(e.numbersNow(), sale[2]) {
		t.Fatalf("once sold: %s, %d orders", got, e.simOrders())
	}

	// One of two is gone by then.
	e.simSays("")
	id := e.hold(sale[3])
	e.sim.mu.Lock()
	e.sim.sold = map[string]bool{sale[3]: true}
	e.sim.mu.Unlock()
	if _, order := e.agencyTakes("/orders/"+id+"/buy", nil); order["state"] != "failed" || phonesOf(order["missed"])[0] != sale[3] || slices.Contains(e.numbersNow(), sale[3]) {
		t.Fatalf("a number that was gone: %v", order)
	}
	e.sim.mu.Lock()
	e.sim.sold = map[string]bool{sale[4]: true}
	e.sim.mu.Unlock()
	if _, err := e.s.st.db.Exec(t.Context(), `UPDATE number_purchases SET created_at = created_at - interval '2 hours'`); err != nil {
		t.Fatal(err)
	}
	if status, out := e.agencyTakes("/reserve", map[string]any{"included": 9, "phone_numbers": []string{sale[4], sale[5]}}); status != 409 || !strings.Contains(out["error"].(map[string]any)["message"].(string), sale[4]) {
		t.Fatalf("holding a number that is gone: %d %v", status, out)
	}

	// Telnyx refuses the order: nothing was bought, and the agency may pick again.
	e.simSays("refused")
	if _, order := buy(sale[5]); order["state"] != "failed" || e.simOrders() != 4 {
		t.Fatalf("a refused order: %v", order)
	}
	e.simSays("")
	if _, order := buy(sale[5]); order["state"] != "done" {
		t.Fatalf("picked again: %v", order)
	}
}

// A hold ends by itself or when let go, and nothing starts that our Telnyx balance cannot pay, or at more than the normal price.
func TestAHoldEndsAndMoneyIsChecked(t *testing.T) {
	e := newEnv(t)
	sale := e.offered("737")
	id := e.hold(sale[0])
	if _, order := e.agencyTakes("/orders/"+id+"/release", nil); order["state"] != "released" {
		t.Fatalf("let go: %v", order)
	}
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", nil); status != 409 {
		t.Fatalf("bought after it was let go: %d", status)
	}
	id = e.hold(sale[0])
	e.advance(31 * time.Minute)
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", nil); status != 409 || e.simOrders() != 0 {
		t.Fatalf("bought after 30 minutes: %d", status)
	}
	e.hold(sale[1]) // the old one is not in the way
	if _, err := e.s.st.db.Exec(t.Context(), `UPDATE number_purchases SET state = 'released'`); err != nil {
		t.Fatal(err)
	}
	e.sim.mu.Lock()
	e.sim.credit = "1.99"
	e.sim.mu.Unlock()
	if status, out := e.agencyTakes("/reserve", map[string]any{"phone_numbers": sale[:1]}); status != 503 || strings.Contains(strings.ToLower(out["error"].(map[string]any)["message"].(string)), "balance") {
		t.Fatalf("held without money: %d %v", status, out)
	}
	e.sim.mu.Lock()
	e.sim.credit, e.sim.price = "", "25.00"
	e.sim.mu.Unlock()
	if dear := e.offered("738"); len(dear) != 0 {
		t.Fatalf("numbers at $25 are offered: %v", dear)
	}
	for range holdsAnHour - 3 {
		e.agencyTakes("/orders/"+e.hold(sale[0])+"/release", nil)
	}
	if status, _ := e.agencyTakes("/reserve", map[string]any{"phone_numbers": sale[:1]}); status != 429 {
		t.Fatalf("held again and again: %d", status)
	}
	for range searchesAnHour {
		e.staff("GET", "/for-agency?org="+e.org+"&area_code=739", nil)
	}
	if status, _ := e.staff("GET", "/for-agency?org="+e.org+"&area_code=739", nil); status != 429 {
		t.Fatalf("searched again and again: %d", status)
	}
}

// D441: what the agency paid for is bought past the plan, and also when the money came in as the 30 minutes ended; what it let go is not.
func TestAPaidOrderIsBoughtWhateverThePlanHas(t *testing.T) {
	e := newEnv(t)
	sale := e.offered("737")
	paid := map[string]any{"included": 0, "paid": true}
	age := func(id string) {
		if _, err := e.s.st.db.Exec(t.Context(), `UPDATE number_purchases SET expires_at = $2 WHERE id = $1`, id, e.s.now().Add(-time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	id := e.hold(sale[0])
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", map[string]any{"included": 0}); status != 409 {
		t.Fatalf("past the plan without paying: %d", status)
	}
	age(id)
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", nil); status != 409 {
		t.Fatalf("not paid and out of time: %d", status)
	}
	if err := e.s.finishPurchases(t.Context()); err != nil { // the timer lets it go
		t.Fatal(err)
	}
	for range 2 {
		if status, order := e.agencyTakes("/orders/"+id+"/buy", paid); status != 200 || order["state"] != "done" {
			t.Fatalf("paid at the last moment: %d %v", status, order)
		}
	}
	if e.simOrders() != 1 || !slices.Contains(e.numbersNow(), sale[0]) {
		t.Fatalf("%d orders, the agency has %v", e.simOrders(), e.numbersNow())
	}

	id = e.hold(sale[1])
	if status, _ := e.agencyTakes("/orders/"+id+"/release", nil); status != 200 {
		t.Fatal(status)
	}
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", paid); status != 409 {
		t.Fatalf("bought after it was let go: %d", status)
	}
	id = e.hold(sale[2])
	age(id)
	other := e.hold(sale[3])
	if status, _ := e.agencyTakes("/orders/"+id+"/buy", paid); status != 409 || other == id {
		t.Fatalf("bought beside another open order: %d", status)
	}
	if e.simOrders() != 1 {
		t.Fatalf("%d orders at Telnyx", e.simOrders())
	}
}
