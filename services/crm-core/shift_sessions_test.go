package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// noonZone is a fixed time zone where it is now about midday, so "late" and "missing" do not depend on when the test runs.
func noonZone() string {
	off := 12 - time.Now().UTC().Hour()
	switch {
	case off == 0:
		return "Etc/GMT"
	case off > 0:
		return "Etc/GMT-" + strconv.Itoa(off) // Etc/GMT-X is X hours ahead of UTC
	}
	return "Etc/GMT+" + strconv.Itoa(-off)
}

// The shift indicator (D406): a person starts and ends their shift; a shift left with the app closed 30 minutes ends at its last
// activity; a manager can end one; the history counts calls, talk time, results and how the time was spent; the live view says who
// is late or missing; Meeting is work time, shown apart, against the manager's limit.
func TestShiftIndicatorMeetingAndIdleEnd(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	const teamT = "aaaaaaaa-0000-4000-8000-0000000000f1"
	const dave, frank = "44444444-4444-4444-8444-444444444444", "66666666-6666-4666-8666-666666666666"
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}},
		{UserID: dave, Roles: []string{"manager"}}, {UserID: frank, Roles: []string{"caller"}, TeamIDs: []string{teamT}}}
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"manager"}}
	for _, p := range []string{bob, frank} {
		e.rules.grants[p+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	}
	for _, p := range []string{dave, bob, frank} {
		e.rules.people_[p] = peopleReply{UserID: p, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"caller"}}}}
	}
	e.rules.mu.Unlock()
	if _, err := e.admin.Exec(ctx, `UPDATE crm.orgs SET timezone = 'UTC' WHERE id = $1`, orgA); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	// Bob starts his shift; starting again keeps the same one.
	if status, out := e.call(bob, orgA, "GET", "/api/v1/workforce/shift", nil); status != 200 || out["shift"] != nil {
		t.Fatalf("off shift: %d %v", status, out)
	}
	_, out := e.call(bob, orgA, "POST", "/api/v1/workforce/shift/start", nil)
	first := out["shift"].(map[string]any)["id"]
	if _, out := e.call(bob, orgA, "POST", "/api/v1/workforce/shift/start", nil); out["shift"].(map[string]any)["id"] != first {
		t.Fatalf("a second start made another shift: %v", out)
	}
	if status, _ := e.call(bob, orgA, "POST", "/api/v1/workforce/shift/ping", nil); status != 200 {
		t.Fatalf("ping: %d", status)
	}
	// The phone service may now say Meeting.
	b, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "payload": map[string]any{"status": "meeting"}})
	req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/status", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("meeting from the phone service: %v %v", err, res)
	}
	res.Body.Close()
	// TEL-28 review: a change the phone service could not tell at once comes later with when it was made, and is kept at that time.
	tell := func(payload map[string]any) int {
		b, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "payload": payload})
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/status", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	earlier := time.Now().UTC().Add(-20 * time.Minute).Truncate(time.Second)
	if status := tell(map[string]any{"status": "break", "at": earlier.Format(time.RFC3339)}); status != 200 {
		t.Fatalf("a late status change: %d", status)
	}
	var lateAt time.Time
	if err := e.admin.QueryRow(ctx, `SELECT at FROM crm.agent_status_log WHERE user_id = $1 AND status = 'break'`, bob).Scan(&lateAt); err != nil || !lateAt.Equal(earlier) {
		t.Fatalf("a late status change is kept at %v, want %v (%v)", lateAt, earlier, err)
	}
	if status := tell(map[string]any{"status": "off", "at": time.Now().Add(time.Hour).Format(time.RFC3339)}); status != 400 {
		t.Fatalf("a status change in the future: %d", status)
	}

	// The app was closed: started an hour ago, available from 50 minutes ago, last seen 40 minutes ago, one call 45 minutes ago.
	base := time.Now().UTC().Truncate(time.Second)
	ago := func(m int) time.Time { return base.Add(-time.Duration(m) * time.Minute) }
	exec(`DELETE FROM crm.agent_status_log`)
	exec(`INSERT INTO crm.agent_status_log (org_id, user_id, status, at) VALUES ($1, $2, 'available', $3)`, orgA, bob, ago(50))
	exec(`UPDATE crm.shift_sessions SET started_at = $1, last_activity_at = $2`, ago(60), ago(40))
	exec(`UPDATE crm.open_shifts SET last_activity_at = $1`, ago(40))
	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Shift lead", "phone": "555-0501"}, newID(t)), "applied")
	exec(`UPDATE crm.leads SET assignee_id = $1`, bob)
	e.want(e.op(bob, orgA, "call.record", map[string]any{"lead_id": lead, "outcome": "Reached"}), "applied")
	exec(`UPDATE crm.call_events SET occurred_at = $1, details = '{"talk_seconds": 90}'`, ago(45))
	if err := e.s.endIdleShifts(ctx); err != nil {
		t.Fatal(err)
	}
	var endedBy string
	var gap float64
	if err := e.admin.QueryRow(ctx, `SELECT ended_by, extract(epoch FROM ended_at - last_activity_at) FROM crm.shift_sessions`).Scan(&endedBy, &gap); err != nil || endedBy != "idle" || gap != 0 {
		t.Fatalf("the idle shift: %q %v %v", endedBy, gap, err)
	}
	var offs int
	_ = e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.agent_status_log WHERE status = 'off' AND at < now() - interval '39 minutes'`).Scan(&offs)
	if offs != 1 {
		t.Fatalf("ending the shift sets bob off at its last activity: %d", offs)
	}

	// A manager ends a shift; there is then none to end.
	e.call(bob, orgA, "POST", "/api/v1/workforce/shift/start", nil)
	if status, _ := e.call(frank, orgA, "POST", "/api/v1/workforce/shift-sessions/"+bob+"/end", nil); status != 403 {
		t.Fatalf("a colleague ends bob's shift: %d", status)
	}
	if status, _ := e.call(dave, orgA, "POST", "/api/v1/workforce/shift-sessions/"+bob+"/end", nil); status != 200 {
		t.Fatalf("the lead ends bob's shift: %d", status)
	}
	if status, _ := e.call(dave, orgA, "POST", "/api/v1/workforce/shift-sessions/"+bob+"/end", nil); status != 404 {
		t.Fatalf("ending a shift that is not on: %d", status)
	}
	if _, out := e.call(bob, orgA, "POST", "/api/v1/workforce/shift/end", nil); out["ended"] != false {
		t.Fatalf("bob ends a shift he does not have: %v", out)
	}

	// The history: the idle shift had 20 minutes, 10 available and 10 idle, one call reached with 90 seconds of talk.
	_, out = e.call(dave, orgA, "GET", "/api/v1/workforce/shift-history?user="+bob, nil)
	raw, _ := json.Marshal(out["shifts"])
	var history []shiftRecord
	_ = json.Unmarshal(raw, &history)
	if len(history) != 2 || history[0].EndedBy != "manager" || history[1].EndedBy != "idle" {
		t.Fatalf("bob's shifts: %+v", history)
	}
	idle := history[1]
	if idle.Minutes != 20 || idle.AvailableMinutes != 10 || idle.IdleMinutes != 10 || idle.Calls != 1 || idle.TalkSeconds != 90 || idle.Results["reached"] != 1 {
		t.Fatalf("the idle shift's record: %+v", idle)
	}
	if status, _ := e.call(frank, orgA, "GET", "/api/v1/workforce/shift-history?user="+bob, nil); status != 403 {
		t.Fatalf("a colleague reads bob's shifts: %d", status)
	}

	// The live view, where it is about midday: Dave's shift runs all day and he never started (late); Frank's ended at 00:30 (missing);
	// Bob has been in a Meeting for 20 minutes against a 10-minute limit.
	zone := noonZone()
	setShift := func(user string, hours []string, limit any) {
		t.Helper()
		local := time.Now().In(func() *time.Location { l, _ := time.LoadLocation(zone); return l }())
		body := map[string]any{"time_zone": zone, "days": map[string]any{weekdays[local.Weekday()]: hours}, "grace_minutes": 0, "meeting_limit_minutes": limit}
		if status, out := e.call(alice, orgA, "PUT", "/api/v1/workforce/shifts/"+user, body); status != 200 {
			t.Fatalf("shift for %s: %d %v", user, status, out)
		}
	}
	setShift(dave, []string{"00:00", "23:59"}, nil)
	setShift(frank, []string{"00:00", "00:30"}, nil)
	setShift(bob, []string{"00:00", "23:59"}, 10)
	exec(`INSERT INTO crm.agent_status_log (org_id, user_id, status, at) VALUES ($1, $2, 'meeting', now() - interval '20 minutes')`, orgA, bob)
	_, out = e.call(alice, orgA, "GET", "/api/v1/workforce/live", nil)
	raw, _ = json.Marshal(out["people"])
	var live []liveShift
	_ = json.Unmarshal(raw, &live)
	by := map[string]liveShift{}
	for _, p := range live {
		by[p.UserID] = p
	}
	if !by[dave].Late || by[dave].Missing || !by[frank].Missing || by[bob].Late || by[bob].OnShift {
		t.Fatalf("late and missing: %+v", live)
	}
	if b := by[bob]; b.Status != "meeting" || b.MeetingMinutes < 19 || !b.MeetingOver {
		t.Fatalf("bob's meeting: %+v", b)
	}
	e.call(frank, orgA, "POST", "/api/v1/workforce/shift/start", nil)
	_, out = e.call(alice, orgA, "GET", "/api/v1/workforce/live", nil)
	raw, _ = json.Marshal(out["people"])
	live = nil
	_ = json.Unmarshal(raw, &live)
	for _, p := range live {
		if p.UserID == frank && (!p.OnShift || p.Missing) {
			t.Fatalf("frank on shift: %+v", p)
		}
	}

	// Meeting is work time, shown apart, in attendance: yesterday Frank was available 10:00 to 11:00, then in a Meeting to 11:45.
	y := time.Now().UTC().AddDate(0, 0, -1)
	at := func(h, m int) time.Time { return time.Date(y.Year(), y.Month(), y.Day(), h, m, 0, 0, time.UTC) }
	for _, c := range []struct {
		status string
		at     time.Time
	}{{"available", at(10, 0)}, {"meeting", at(11, 0)}, {"off", at(11, 45)}} {
		exec(`INSERT INTO crm.agent_status_log (org_id, user_id, status, at) VALUES ($1, $2, $3, $4)`, orgA, frank, c.status, c.at)
	}
	day := y.Format(time.DateOnly)
	_, out = e.call(alice, orgA, "GET", "/api/v1/workforce/attendance?from="+day+"&to="+day, nil)
	raw, _ = json.Marshal(out["days"])
	var days []attendanceDay
	_ = json.Unmarshal(raw, &days)
	found := false
	for _, d := range days {
		if d.UserID == frank && d.Day == day {
			found = true
			if d.WorkedMinutes != 105 || d.MeetingMinutes != 45 {
				t.Fatalf("frank's day: %+v", d)
			}
		}
	}
	if !found {
		t.Fatalf("frank's day is missing: %+v", days)
	}
}

// In Havana the clock goes from midnight to 1 am on the day summer time begins: that day's own hours count, not the day before's.
func TestTheLiveViewOnADayWhoseMidnightDoesNotExist(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}}}
	e.rules.people_[bob] = peopleReply{UserID: bob, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"caller"}}}}
	e.rules.mu.Unlock()
	if status, out := e.call(alice, orgA, "PUT", "/api/v1/workforce/shifts/"+bob, map[string]any{"time_zone": "America/Havana", "grace_minutes": 0,
		"days": map[string]any{weekdays[time.Saturday]: []string{"01:00", "02:00"}, weekdays[time.Sunday]: []string{"10:00", "18:00"}}}); status != 200 {
		t.Fatalf("shift: %d %v", status, out)
	}
	// Sunday noon in Havana. Asked past the door: nobody's sign-in is good on another day.
	e.s.now = func() time.Time { return time.Date(2026, 3, 8, 16, 0, 0, 0, time.UTC) }
	w := httptest.NewRecorder()
	if err := e.s.liveShifts(&req{w: w, r: httptest.NewRequest("GET", "/api/v1/workforce/live", nil), sc: scope{userID: alice, orgID: orgA, roles: []string{"owner"}, scopes: []string{"organization"}}}); err != nil {
		t.Fatal(err)
	}
	var out struct{ People []liveShift }
	raw := w.Body.Bytes()
	_ = json.Unmarshal(raw, &out)
	live := out.People
	for _, p := range live {
		if p.UserID == bob {
			if p.ShiftStart != "10:00" || p.ShiftEnd != "18:00" || !p.Late || p.Missing {
				t.Fatalf("bob's Sunday: %+v", p)
			}
			return
		}
	}
	t.Fatalf("bob is not there: %s", raw)
}
