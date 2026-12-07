package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Attendance: the phone service tells each status change; available time is worked, break time is break, a shift says who was late,
// and a manager corrects and approves a day. A caller sees only themself and cannot approve.
func TestAttendanceShiftsAndTimesheets(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	const teamT = "aaaaaaaa-0000-4000-8000-0000000000e1"
	const dave = "44444444-4444-4444-8444-444444444444"
	e.rules.mu.Lock()
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}}, {UserID: dave, Roles: []string{"manager"}}}
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T", ManagerID: dave}}}
	e.rules.grants[dave+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"team", "own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{teamT}, ManagedTeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"manager"}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, TeamScopeIDs: []string{}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	for _, p := range []string{dave, bob} {
		e.rules.people_[p] = peopleReply{UserID: p, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"caller"}}}}
	}
	e.rules.mu.Unlock()

	// The phone service's door.
	b, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": bob, "payload": map[string]any{"status": "available"}})
	req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/status", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("status from the phone service: %v %v", err, res)
	}
	res.Body.Close()

	// Yesterday, in UTC: available 09:20 to 12:00, break to 12:30, available to 17:00, off.
	ctx := context.Background()
	if _, err := e.admin.Exec(ctx, `UPDATE crm.orgs SET timezone = 'UTC' WHERE id = $1`, orgA); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.agent_status_log`); err != nil {
		t.Fatal(err)
	}
	y := time.Now().UTC().AddDate(0, 0, -1)
	at := func(h, m int) time.Time { return time.Date(y.Year(), y.Month(), y.Day(), h, m, 0, 0, time.UTC) }
	for _, c := range []struct {
		status string
		at     time.Time
	}{{"available", at(9, 20)}, {"break", at(12, 0)}, {"available", at(12, 30)}, {"off", at(17, 0)}} {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.agent_status_log (org_id, user_id, status, at) VALUES ($1, $2, $3, $4)`, orgA, bob, c.status, c.at); err != nil {
			t.Fatal(err)
		}
	}
	day := y.Format(time.DateOnly)
	weekday := weekdays[y.Weekday()]

	if status, _ := e.call(bob, orgA, "PUT", "/api/v1/workforce/shifts/"+bob, map[string]any{"time_zone": "UTC", "days": map[string]any{weekday: []string{"09:00", "17:00"}}}); status != 403 {
		t.Fatalf("a caller sets their own shift: %d", status)
	}
	if status, out := e.call(dave, orgA, "PUT", "/api/v1/workforce/shifts/"+bob, map[string]any{"time_zone": "UTC", "days": map[string]any{weekday: []string{"09:00", "17:00"}}, "grace_minutes": 10}); status != 200 {
		t.Fatalf("the team lead sets the shift: %d %v", status, out)
	}

	status, out := e.call(dave, orgA, "GET", "/api/v1/workforce/attendance?from="+day+"&to="+day, nil)
	if status != 200 {
		t.Fatalf("attendance: %d %v", status, out)
	}
	raw, _ := json.Marshal(out["days"])
	var days []attendanceDay
	_ = json.Unmarshal(raw, &days)
	var bobDay *attendanceDay
	for i := range days {
		if days[i].UserID == bob && days[i].Day == day {
			bobDay = &days[i]
		}
	}
	if bobDay == nil || bobDay.WorkedMinutes != 160+270 || bobDay.BreakMinutes != 30 || bobDay.LateMinutes != 10 || bobDay.ShiftStart != "09:00" {
		t.Fatalf("bob's day: %+v", bobDay)
	}

	if status, _ := e.call(bob, orgA, "PUT", "/api/v1/workforce/timesheets/"+bob+"/"+day, map[string]any{"approved": true}); status != 403 {
		t.Fatalf("a caller approves their own day: %d", status)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/workforce/timesheets/"+bob+"/"+day, map[string]any{"adjusted_minutes": 450}); status != 400 {
		t.Fatalf("a correction without a reason: %d", status)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/workforce/timesheets/"+bob+"/"+day, map[string]any{"adjusted_minutes": 450, "note": "Forgot to switch on after lunch", "approved": true}); status != 200 {
		t.Fatalf("the lead corrects and approves: %d", status)
	}
	_, out = e.call(bob, orgA, "GET", "/api/v1/workforce/attendance?from="+day+"&to="+day, nil)
	raw, _ = json.Marshal(out["days"])
	days = nil
	_ = json.Unmarshal(raw, &days)
	if len(days) != 1 || days[0].AdjustedMinutes == nil || *days[0].AdjustedMinutes != 450 || days[0].ApprovedAt == "" {
		t.Fatalf("bob sees his corrected, approved day and only his: %+v", days)
	}
	// An approved day changes only by approving it again.
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/workforce/timesheets/"+bob+"/"+day, map[string]any{"adjusted_minutes": 400, "note": "Changed my mind"}); status != 409 {
		t.Fatalf("changing an approved day without approving it: %d", status)
	}
	if status, _ := e.call(dave, orgA, "PUT", "/api/v1/workforce/timesheets/"+bob+"/"+day, map[string]any{"adjusted_minutes": 400, "note": "Changed my mind", "approved": true}); status != 200 {
		t.Fatalf("approving the change: %d", status)
	}
	// Nobody sets a shift or a timesheet for someone who does not work here, not even the owner.
	const stranger = "99999999-9999-4999-8999-999999999999"
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/workforce/shifts/"+stranger, map[string]any{"time_zone": "UTC", "days": map[string]any{weekday: []string{"09:00", "17:00"}}}); status != 403 {
		t.Fatalf("a shift for a stranger: %d", status)
	}
}
