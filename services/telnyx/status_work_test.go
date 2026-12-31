package telnyx

import (
	"context"
	"strings"
	"testing"
	"time"
)

// D451: only time somebody works is counted. The minutes with no activity before a Break are not, and a CRM that was closed, or fell
// asleep, counts nothing from the person's last activity.
func TestOnlyTheTimeSomebodyWorksIsCounted(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	start := e.now()
	clock := func(d time.Duration) string { return start.Add(d).UTC().Format("15:04") }
	told := func() string {
		t.Helper()
		e.crm.mu.Lock()
		defer e.crm.mu.Unlock()
		got := strings.Join(e.crm.statusLog, " ")
		e.crm.statusLog = nil
		return got
	}
	set := func(status string) {
		t.Helper()
		if code, out := e.call("PUT", "/api/v1/status", map[string]any{"status": status}); code != 200 {
			t.Fatalf("choosing %s: %d %v", status, code, out)
		}
	}
	seen := func(idle time.Duration, want string) {
		t.Helper()
		if code, out := e.call("POST", "/api/v1/status/seen", map[string]any{"idle_seconds": int(idle.Seconds())}); code != 200 || out["status"] != want {
			t.Fatalf("the CRM says it is open: %d %v, want %s", code, out, want)
		}
	}
	idleFor := func(idle time.Duration, want string) map[string]any {
		t.Helper()
		code, out := e.call("PUT", "/api/v1/status", map[string]any{"status": "break", "idle_seconds": int(idle.Seconds())})
		if code != 200 || out["status"] != want {
			t.Fatalf("no activity for %s: %d %v, want %s", idle, code, out, want)
		}
		return out
	}
	leave := func() {
		t.Helper()
		if err := e.s.offWhoLeft(ctx); err != nil {
			t.Fatal(err)
		}
	}

	// Five minutes with no activity: on Break from the last activity.
	set("available")
	seen(0, "available")
	e.advance(20 * time.Minute)
	out := idleFor(5*time.Minute, "break")
	if since, _ := time.Parse(time.RFC3339Nano, out["since"].(string)); since.UTC().Format("15:04") != clock(15*time.Minute) {
		t.Fatalf("on Break since %v", out["since"])
	}
	if got, want := told(), "available@"+clock(0)+" break@"+clock(15*time.Minute); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}
	// Said again, or by somebody who is Off, it changes nothing.
	idleFor(6*time.Minute, "break")
	set("off")
	idleFor(6*time.Minute, "off")
	if got, want := told(), "off@"+clock(20*time.Minute); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}

	// The CRM closed two minutes after the last thing they did: Off from then, once it has been silent for half an hour.
	set("available") // minute 20
	seen(0, "available")
	e.advance(10 * time.Minute)
	seen(2*time.Minute, "available") // minute 30, last active at 28
	e.advance(29 * time.Minute)
	leave()
	seen(31*time.Minute, "available") // still there after 29 silent minutes
	e.advance(31 * time.Minute)       // minute 90
	leave()
	leave()
	if got, want := told(), "available@"+clock(20*time.Minute)+" off@"+clock(28*time.Minute); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}
	seen(0, "off") // the page that wakes up learns it

	// A Meeting needs no touch of the CRM, only that it is open.
	set("meeting") // minute 90
	e.advance(30 * time.Minute)
	seen(30*time.Minute, "meeting") // minute 120
	e.advance(31 * time.Minute)
	leave()
	if got, want := told(), "meeting@"+clock(90*time.Minute)+" off@"+clock(120*time.Minute); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}

	// Taking calls chosen, or something done, in another window: the idle one puts nobody on Break.
	set("available") // minute 151
	idleFor(8*time.Minute, "available")
	e.advance(10 * time.Minute)
	seen(0, "available")
	idleFor(8*time.Minute, "available")
	// On a call, neither happens; an app from before this says nothing and is left as it was, also after one that did.
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, created_at) VALUES ($1, $2, $3, 'outgoing', '+15125550900', '+15125550901', $4)`,
		newUUID(), e.org, e.user, e.now()); err != nil {
		t.Fatal(err)
	}
	e.advance(40 * time.Minute)
	leave()
	idleFor(40*time.Minute, "on_call")
	if _, err := e.s.st.db.Exec(ctx, `UPDATE calls SET ended_at = $1`, e.now()); err != nil {
		t.Fatal(err)
	}
	set("available") // minute 201
	e.advance(40 * time.Minute)
	leave()
	if got, want := told(), "available@"+clock(151*time.Minute)+" available@"+clock(201*time.Minute); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}
	e.advance(12 * time.Hour)
	leave()
	if got, want := told(), "off@"+clock(201*time.Minute+12*time.Hour); got != want {
		t.Fatalf("the CRM was told %q, want %q", got, want)
	}
	for _, body := range []map[string]any{{"status": "off", "idle_seconds": 5}, {"status": "break", "idle_seconds": -5}} {
		if code, _ := e.call("PUT", "/api/v1/status", body); code != 400 {
			t.Fatalf("%v: %d", body, code)
		}
	}
}
