package telnyx

import (
	"context"
	"strings"
	"testing"
)

// D439: a number on hold or locked sends nothing, whoever asks for it by name; each switch is lifted on its own; what comes in still arrives.
func TestAStoppedNumberSendsNothing(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	other := "+15125550200"
	e.giveNumber(other, map[string]any{"user_id": e.user})
	sc := scope{orgID: e.org, userID: e.user}
	from := func(asked, kind string) (string, error) {
		return e.s.numberFor(ctx, sc, leadInfo{Phone: "+15126660001"}, asked, kind)
	}
	set := func(phone, what string, on bool, reason string) map[string]any {
		t.Helper()
		status, out := e.staff("PUT", "/"+phone+"/"+what, map[string]any{"org_id": e.org, "staff": "Ann", "on": on, "reason": reason, "by_agency": what == "hold"})
		if status != 200 {
			t.Fatalf("%s %v: %d %v", what, on, status, out)
		}
		return out
	}
	// The lead knows this number, and it is asked for by name: neither wins over a hold.
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number) VALUES ($1, $2, $3, 'outgoing', $4, '+15126660001')`, newUUID(), e.org, e.user, e.number); err != nil {
		t.Fatal(err)
	}
	if got, _ := from("", "calls"); got != e.number {
		t.Fatalf("the number the lead knows: %s", got)
	}
	set(e.number, "hold", true, "")
	for _, kind := range []string{"calls", "texts"} {
		if got, err := from(e.number, kind); err != nil || got != other {
			t.Fatalf("%s with the number on hold: %s %v", kind, got, err)
		}
	}
	if status, _ := e.staff("PUT", "/"+e.number+"/lock", map[string]any{"org_id": e.org, "staff": "Mona", "on": true}); status != 400 {
		t.Fatalf("locked without a reason: %d", status)
	}
	set(e.number, "lock", true, "Spam complaints")
	if out := set(e.number, "lock", true, "Spam complaints"); out["changed"] != false {
		t.Fatalf("locked twice: %v", out)
	}
	set(other, "lock", true, "Spam complaints")
	e.s.cfg.fromNumber = "+15125550999" // the spare number must not carry what a lock stopped
	set(e.number, "hold", false, "")
	if got, err := from("", "calls"); err == nil || !strings.Contains(err.Error(), "on hold or locked, or not paid for") {
		t.Fatalf("lifting the hold lifted the lock: %s %v", got, err)
	}

	lead := e.addLead("+15126660001")
	if status, _ := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status != 409 {
		t.Fatalf("a call with every number locked: %d", status)
	}
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15126660001", "to": e.number, "text": "STOP"})
	e.sim.drain()
	var texts int
	if err := e.s.st.db.QueryRow(ctx, `SELECT count(*) FROM sms_messages WHERE direction = 'incoming' AND to_number = $1`, e.number).Scan(&texts); err != nil || texts != 1 {
		t.Fatalf("STOP to a locked number: %d %v", texts, err)
	}
	e.crm.mu.Lock()
	blocked := e.crm.blocks["+15126660001"] != nil
	e.crm.mu.Unlock()
	if !blocked {
		t.Fatal("STOP to a locked number did not block the lead")
	}

	// The agency reads why, not who of Caller Whale's staff it was; staff read both.
	_, out := e.staff("GET", "/agency?org="+e.org, nil)
	if n := out["numbers"].([]any)[0].(map[string]any); n["locked"] != true || n["held"] != false || n["lock_reason"] != "Spam complaints" {
		t.Fatalf("the agency sees %v", n)
	}
	seen := map[string]bool{}
	for _, h := range out["history"].([]any) {
		seen[h.(map[string]any)["staff"].(string)] = true
	}
	if seen["Mona"] || seen["Test"] || !seen["Ann"] || !seen["Caller Whale"] || out["free"] != nil {
		t.Fatalf("the agency's history names %v, free %v", seen, out["free"])
	}
	set(e.number, "lock", false, "")
	if got, err := from("", "calls"); err != nil || got != e.number {
		t.Fatalf("unlocked: %s %v", got, err)
	}
}

// D439: a number given to a person or a team is theirs for new leads; a lead who knows it keeps it (D117).
func TestANumberGivenToSomeoneIsTheirs(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	team, agent := newUUID(), scope{orgID: e.org, userID: newUUID()}
	use := func(ask map[string]any) (int, map[string]any) {
		body := map[string]any{"org_id": e.org, "user_id": e.user, "staff": "Ann"}
		for k, v := range ask {
			body[k] = v
		}
		return e.staff("PUT", "/"+e.number+"/use", body)
	}
	if status, out := e.giveNumber(e.number, map[string]any{"user_id": e.user, "resting": true, "daily_limit": 40, "default": true}); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
	if status, out := use(map[string]any{"assigned_to": e.user, "daily_limit": 900, "resting": false}); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
	_, out := e.staff("GET", "?org="+e.org, nil)
	if n := out["numbers"].([]any)[0].(map[string]any); n["daily_limit"] != 40.0 || n["resting"] != true || n["default"] != true {
		t.Fatalf("the agency changed what is staff's: %v", n)
	}
	if got, err := e.s.numberFor(ctx, agent, leadInfo{Phone: "+15126660001"}, e.number, "calls"); err == nil {
		t.Fatalf("someone else called a new lead from it: %s", got)
	}
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number) VALUES ($1, $2, $3, 'outgoing', $4, '+15126660001')`, newUUID(), e.org, e.user, e.number); err != nil {
		t.Fatal(err)
	}
	if got, err := e.s.numberFor(ctx, agent, leadInfo{Phone: "+15126660001"}, "", "calls"); err != nil || got != e.number {
		t.Fatalf("a lead who knows the number: %s %v", got, err)
	}
	use(map[string]any{"team_id": team})
	if _, err := e.s.numberFor(ctx, agent, leadInfo{Phone: "+15126660002", TeamID: newUUID()}, "", "calls"); err == nil {
		t.Fatal("another team's new lead was called from it")
	}
	if got, err := e.s.numberFor(ctx, agent, leadInfo{Phone: "+15126660002", TeamID: team}, "", "calls"); err != nil || got != e.number {
		t.Fatalf("the team's own lead: %s %v", got, err)
	}

	// Another agency reaches none of it, nor a number nobody has.
	elsewhere, owner := newUUID(), newUUID()
	e.s.rules.(*fakeRules).grants[owner+"|"+elsewhere] = grantReply{Allowed: true}
	theirs := map[string]any{"org_id": elsewhere, "user_id": owner, "staff": "Bob", "on": true, "reason": "x"}
	for _, what := range []string{"use", "hold", "lock"} {
		for _, phone := range []string{e.number, "+15125550777"} {
			if status, _ := e.staff("PUT", "/"+phone+"/"+what, theirs); status != 404 {
				t.Errorf("%s of %s by another agency: %d", what, phone, status)
			}
		}
	}
	var n int
	if err := e.s.st.db.QueryRow(ctx, `SELECT count(*) FROM numbers WHERE org_id = $1`, elsewhere).Scan(&n); err != nil || n != 0 {
		t.Fatalf("another agency got %d numbers: %v", n, err)
	}
}

// Once a number is on the agency's texting registration, holding it never sends its texts from one the carriers block.
func TestTextsNeverMoveToAnUnregisteredNumber(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.giveNumber("+15125550200", map[string]any{"user_id": e.user})
	if _, err := e.s.st.db.Exec(ctx, `UPDATE numbers SET campaign_id = 'c', campaign_status = $2, held_at = now() WHERE phone_number = $1`, e.number, onCampaign[0]); err != nil {
		t.Fatal(err)
	}
	e.s.cfg.carrierCheck = true
	sc := scope{orgID: e.org, userID: e.user}
	if got, err := e.s.numberFor(ctx, sc, leadInfo{Phone: "+15126660001"}, "", "texts"); err == nil {
		t.Fatalf("a text went from %s", got)
	}
	if got, err := e.s.numberFor(ctx, sc, leadInfo{Phone: "+15126660001"}, "", "calls"); err != nil || got != "+15125550200" {
		t.Fatalf("calls still go: %s %v", got, err)
	}
}

// A number given to someone who left, or to a team that is gone, goes back to the whole agency.
func TestNumbersOfTheGoneAreFreed(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	owner := newUUID()
	if status, _ := e.giveNumber(e.number, map[string]any{"user_id": e.user, "assigned_to": e.user}); status != 200 {
		t.Fatal(status)
	}
	e.crm.gone = func(has []numberPeople) []numberPeople {
		return []numberPeople{{Phone: has[0].Phone, UserID: owner}}
	}
	for range 2 {
		if err := e.s.freeNumbersOfTheGone(ctx); err != nil {
			t.Fatal(err)
		}
	}
	_, out := e.staff("GET", "?org="+e.org, nil)
	if n := out["numbers"].([]any)[0].(map[string]any); n["assigned_to"] != nil || n["user_id"] != owner {
		t.Fatalf("still %v", n)
	}
	freed := 0
	for _, h := range out["history"].([]any) {
		if h.(map[string]any)["action"] == "freed" {
			freed++
		}
	}
	if freed != 1 {
		t.Fatalf("%d lines in the history", freed)
	}
}
