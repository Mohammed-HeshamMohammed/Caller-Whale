package telnyx

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// D442: a number nobody pays for sends nothing until it is covered, and only one the agency took itself is ever stopped for money.
func TestANumberNobodyPaysForSendsNothing(t *testing.T) {
	e := newEnv(t)
	id := e.hold(e.offered("737")[0])
	if status, out := e.agencyTakes("/orders/"+id+"/buy", nil); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
	var own string
	for _, p := range e.numbersNow() {
		if p != e.number {
			own = p
		}
	}
	unpaid := func(org string, phones ...string) {
		t.Helper()
		if status, out := e.staff("PUT", "/unpaid", map[string]any{"org_id": org, "phone_numbers": phones}); status != 200 {
			t.Fatalf("%d %v", status, out)
		}
	}
	stopped := func() []string {
		_, out := e.staff("GET", "/agency?org="+e.org, nil)
		list := []string{}
		for _, n := range out["numbers"].([]any) {
			if n := n.(map[string]any); n["unpaid"] == true {
				list = append(list, n["phone_number"].(string))
			}
		}
		return list
	}
	if _, out := e.staff("GET", "/agencies", nil); !slices.Contains(out["orgs"].([]any), any(e.org)) {
		t.Fatalf("agencies that took numbers: %v", out)
	}
	unpaid(newUUID(), own)
	if got := stopped(); len(got) != 0 {
		t.Fatalf("another agency's word stopped %v", got)
	}
	unpaid(e.org, own, e.number)
	unpaid(e.org, own, e.number)
	if got := stopped(); !slices.Equal(got, []string{own}) {
		t.Fatalf("stopped %v, not only the one the agency took", got)
	}
	from := func() (string, error) {
		return e.s.numberFor(t.Context(), scope{orgID: e.org, userID: e.user}, leadInfo{Phone: "+15126660001"}, own, "calls")
	}
	if got, err := from(); err != nil || got != e.number {
		t.Fatalf("called from %s %v", got, err)
	}
	e.staff("PUT", "/"+e.number+"/hold", map[string]any{"org_id": e.org, "staff": "Ann", "on": true, "by_agency": true})
	if _, err := from(); err == nil || !strings.Contains(err.Error(), "not paid for") {
		t.Fatalf("with nothing left: %v", err)
	}
	unpaid(e.org)
	if got, err := from(); err != nil || got != own {
		t.Fatalf("covered again: %s %v", got, err)
	}
	var lines int
	if err := e.s.st.db.QueryRow(t.Context(), `SELECT count(*) FROM number_log WHERE phone_number = $1 AND action IN ('unpaid', 'covered')`, own).Scan(&lines); err != nil || lines != 2 {
		t.Fatalf("history has %d lines: %v", lines, err)
	}
}

// D442: a number given back works to its last day, can be kept until then, and then rests 90 days before another agency has it.
func TestANumberGivenBackLeavesAndRests(t *testing.T) {
	e := newEnv(t)
	other := newUUID()
	e.s.rules.(*fakeRules).grants[e.user+"|"+other] = grantReply{Allowed: true}
	now := time.Now().UTC()
	e.s.now = func() time.Time { return now }
	e.giveNumber("+15125550200", map[string]any{"user_id": e.user})
	end := func(org string, at any) int {
		status, _ := e.staff("PUT", "/"+e.number+"/ending", map[string]any{"org_id": org, "staff": "Ann", "by_agency": true, "ends_at": at})
		return status
	}
	leaves := now.AddDate(0, 0, 10)
	if status := end(other, leaves); status != 404 {
		t.Fatalf("another agency gave it back: %d", status)
	}
	turn := func() bool {
		t.Helper()
		if err := e.s.endNumbers(t.Context()); err != nil {
			t.Fatal(err)
		}
		return slices.Contains(e.numbersNow(), e.number)
	}
	end(e.org, leaves)
	if !turn() {
		t.Fatal("it left before its time")
	}
	end(e.org, nil)
	now = leaves
	if !turn() {
		t.Fatal("it left although it was kept after all")
	}
	end(e.org, now)
	if turn() {
		t.Fatal("it did not leave")
	}

	give := func(org string) int {
		status, _ := e.staff("PUT", "/"+e.number, map[string]any{"org_id": org, "user_id": e.user, "staff": "Mona"})
		return status
	}
	free := func(org string) (bool, float64) {
		_, out := e.staff("GET", "?org="+org, nil)
		return slices.Contains(out["free"].([]any), any(e.number)), out["free_resting"].(float64)
	}
	// The simulated carrier has it only if it was bought there; the rule itself is asked too.
	if rest, err := e.s.restingFrom(t.Context(), []string{e.number}, other); err != nil || len(rest) != 1 {
		t.Fatalf("resting: %v %v", rest, err)
	}
	if offered, _ := free(other); offered {
		t.Fatal("offered to another agency while it rests")
	}
	if status := give(other); status != 409 {
		t.Fatalf("given to another agency at once: %d", status)
	}
	if status := give(e.org); status != 200 {
		t.Fatalf("the agency that had it could not have it again: %d", status)
	}
	if status, _ := e.staff("POST", "/"+e.number+"/take-back", map[string]any{"org_id": e.org, "staff": "Mona"}); status != 200 {
		t.Fatal(status)
	}
	now = time.Now().UTC().AddDate(0, 0, 91)
	if status := give(other); status != 200 {
		t.Fatalf("after 90 days: %d", status)
	}
	var had int
	if err := e.s.st.db.QueryRow(t.Context(), `SELECT count(DISTINCT org_id) FROM number_log WHERE phone_number = $1`, e.number).Scan(&had); err != nil || had != 2 {
		t.Fatalf("the history knows %d agencies: %v", had, err)
	}
}
