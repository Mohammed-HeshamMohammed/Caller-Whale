package telnyx

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// lines gives the account this many calls at once, and a call this long to wait for one.
func (e *env) lines(n int, wait time.Duration) { e.s.cfg.callsAtOnce, e.s.cfg.lineWait = n, wait }

// going puts a call of some other agency's in the air.
func (e *env) going(direction, transferTo string, answered bool, age time.Duration) string {
	e.t.Helper()
	id := newUUID()
	if _, err := e.s.st.db.Exec(context.Background(), `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, transfer_to, created_at, answered_at)
		VALUES ($1, $2, $3, $4, '+15125550900', '+15125550901', $5, now() - make_interval(secs => $6), CASE WHEN $7 THEN now() END)`,
		id, newUUID(), newUUID(), direction, transferTo, age.Seconds(), answered); err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) taken() (n int) {
	e.t.Helper()
	err := pgx.BeginFunc(context.Background(), e.s.st.db, func(tx pgx.Tx) (err error) { n, err = e.s.linesTaken(context.Background(), tx); return err })
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

// logOf is what the service logs while f runs.
func logOf(f func()) string {
	var out bytes.Buffer
	was := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(was)
	f()
	return out.String()
}

// D437: every agency's calls count against the account's limit, and only the ones that take a line.
func TestTheAccountsCallsAreCounted(t *testing.T) {
	e := newEnv(t)
	e.going("outgoing", "", true, time.Hour)
	e.going("outgoing", "", false, 10*time.Second)
	e.going("incoming", "", true, time.Minute)                           // comes in: no
	e.going("incoming", "+15125550999", true, time.Minute)               // passed on to a phone: yes
	e.going("outgoing", "sip:someone@sip.telnyx.com", true, time.Minute) // once
	e.going("outgoing", "", false, 5*time.Minute)                        // its end was lost: no
	e.going("outgoing", "", true, 5*time.Hour)
	if n := e.taken(); n != 4 {
		t.Fatalf("%d lines taken, want 4", n)
	}
}

func TestACallWaitsForAFreeLine(t *testing.T) {
	e := newEnv(t)
	e.lines(1, 300*time.Millisecond)
	other := e.going("outgoing", "", true, time.Minute)
	lead := e.addLead("+15125550001")
	var status int
	var out map[string]any
	said := logOf(func() { status, out = e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}) })
	if status != 503 || !strings.Contains(fmt.Sprint(out), "lines_busy") || !strings.Contains(said, "account_calls_high") {
		t.Fatalf("%d %v %s", status, out, said)
	}
	var kept int
	if err := e.s.st.db.QueryRow(context.Background(), `SELECT count(*) FROM calls WHERE org_id = $1`, e.org).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("a call that never went out left %d records, %v", kept, err)
	}
	// The other call ends while this one waits.
	e.lines(1, 5*time.Second)
	go func() {
		time.Sleep(700 * time.Millisecond)
		_, _ = e.s.st.db.Exec(context.Background(), `UPDATE calls SET ended_at = now(), report_state = 'due' WHERE id = $1`, other)
	}()
	if status, out = e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status != 200 {
		t.Fatalf("a call did not go out when a line came free: %d %v", status, out)
	}
	// Someone who gives up waiting is not called for.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	placed := false
	if err := e.s.takeLine(ctx, newUUID(), time.Now().Add(time.Minute), func(pgx.Tx) error { placed = true; return nil }); err == nil || placed {
		t.Fatal("a call went out for someone who had left")
	}
}

func TestTwoCallsNeverShareTheLastLine(t *testing.T) {
	e := newEnv(t)
	e.lines(3, 0)
	var wg sync.WaitGroup
	var mu sync.Mutex
	took := 0
	for range 12 {
		wg.Go(func() {
			ok, err := e.s.tryLine(context.Background(), newUUID(), func(tx pgx.Tx) error {
				_, err := tx.Exec(context.Background(), `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number) VALUES ($1, $2, $3, 'outgoing', '+15125550900', '+15125550901')`, newUUID(), newUUID(), newUUID())
				return err
			})
			if err != nil {
				t.Error(err)
			}
			if ok {
				mu.Lock()
				took++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if took != 3 {
		t.Fatalf("%d calls took one of 3 lines", took)
	}
}

func TestStaffHearWhenLinesRunLow(t *testing.T) {
	e := newEnv(t)
	e.lines(10, 0)
	place := func() string {
		return logOf(func() {
			if ok, err := e.s.tryLine(context.Background(), newUUID(), func(pgx.Tx) error { return nil }); !ok || err != nil {
				t.Fatal(ok, err)
			}
		})
	}
	for range 6 {
		e.going("outgoing", "", true, time.Minute)
	}
	if said := place(); strings.Contains(said, "account_calls_high") {
		t.Fatalf("the 7th of 10 calls: %s", said)
	}
	e.going("outgoing", "", true, time.Minute)
	if said := place(); !strings.Contains(said, "account_calls_high: 8 of 10") {
		t.Fatalf("the 8th of 10 calls: %q", said)
	}
}

func TestTelnyxsLimitIsAskedAgainAndNeverBlamedOnTheLead(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125550001")
	// Refused once, then taken.
	e.lines(0, 5*time.Second)
	e.sim.refuseDials = 1
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead})
	if status != 200 {
		t.Fatalf("not asked again: %d %v", status, out)
	}
	// Telnyx takes it, then ends it with 403 before it rings.
	id := out["id"].(string)
	c := e.loadCall(id)
	e.sim.mu.Lock()
	leg := e.sim.calls[c.ccid()]
	e.sim.mu.Unlock()
	e.sim.hangup(leg, "call_rejected", "unknown", "403")
	e.advance(time.Minute)
	e.settle()
	if c = e.loadCall(id); c.ReportState != "skipped" || c.Outcome != "" || c.SIPCode != "403" {
		t.Fatalf("a call that never rang: %s %q %s", c.ReportState, c.Outcome, c.SIPCode)
	}
	// Refused until the wait is over.
	e.lines(0, 100*time.Millisecond)
	e.sim.refuseDials = 1
	if status, out = e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status != 503 || !strings.Contains(fmt.Sprint(out), "lines_busy") {
		t.Fatalf("%d %v", status, out)
	}
	if n := e.taken(); n != 0 {
		t.Fatalf("refused calls hold %d lines", n)
	}
	if len(e.crm.logged) != 0 {
		t.Fatalf("the CRM was told of a call that never rang: %v", e.crm.logged)
	}
	// Neither counts against the number.
	var today int
	if err := e.s.st.db.QueryRow(context.Background(), `SELECT `+callsToday+` FROM numbers n WHERE n.phone_number = $1`, e.number).Scan(&today); err != nil || today != 0 {
		t.Fatalf("the number made %d calls, %v", today, err)
	}
	// Any other refusal is final.
	for what, want := range map[string]bool{"403 10010 Forbidden: User channel limit exceeded D1": true, "403 D11 Concurrent outbound calls exceed global limit": true, "403 billing_blocked": false} {
		if got := tooManyCalls(&refusal{403, what, ""}); got != want {
			t.Errorf("%s: %v", what, got)
		}
	}
}

func TestTheAccountsLimitIsASetting(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "x", "AUTH_JWKS_URL": "x", "AUTHZ_URL": "x", "CRM_URL": "x", "AUTHZ_TOKEN": strings.Repeat("a", 32), "CRM_TOKEN": strings.Repeat("b", 32),
		"TELNYX_API_KEY": "KEY0123", "TELNYX_MODE": "live", "TELNYX_WEBHOOK_URL": "https://x.test"}
	for value, want := range map[string]int{"": 10, "50": 50, "0": 0} {
		c, err := loadConfig(func(name string) string {
			if name == "TELNYX_CALLS_AT_ONCE" {
				return value
			}
			return base[name]
		})
		if err != nil || c.callsAtOnce != want || c.lineWait != usualLineWait {
			t.Errorf("%q: %d %v", value, c.callsAtOnce, err)
		}
	}
	if _, err := loadConfig(func(name string) string {
		if name == "TELNYX_CALLS_AT_ONCE" {
			return "many"
		}
		return base[name]
	}); err == nil {
		t.Error("a limit that is no number was taken")
	}
}
