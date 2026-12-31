package crm

// Shifts, attendance and timesheets. The phone service tells the CRM each status change (POST /internal/v1/dialer/status); the time
// between changes is worked (available, or meeting, shown apart) or break time, split into the workspace's days (orgs.timezone). The
// shift indicator (each person starting and ending their shift, D406) is in shift_sessions.go. A person's manager (the
// owner, an admin, or a lead of their team) sets their shift, corrects a day's worked minutes with a note and approves days; each
// person sees their own. A status left on for more than 12 hours counts only 12, so a forgotten "available" does not run on.

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const maxStretch = 12 * time.Hour

var weekdays = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

func (s *server) workforceRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/workforce/attendance", s.member(s.attendance))
	mux.Handle("GET /api/v1/workforce/shifts", s.member(s.listShifts))
	mux.Handle("PUT /api/v1/workforce/shifts/{user}", s.member(s.putShift))
	mux.Handle("PUT /api/v1/workforce/timesheets/{user}/{day}", s.member(s.putTimesheetDay))
	mux.Handle("POST /api/v1/workforce/timesheets/approve", s.member(s.approveTimesheetDays))
	mux.Handle("GET /api/v1/workforce/shift", s.member(s.myShift))
	mux.Handle("POST /api/v1/workforce/shift/start", s.member(s.startShift))
	mux.Handle("POST /api/v1/workforce/shift/end", s.member(s.endMyShift))
	mux.Handle("POST /api/v1/workforce/shift/ping", s.member(s.pingShift))
	mux.Handle("POST /api/v1/workforce/shift-sessions/{user}/end", s.member(s.endSomeonesShift))
	mux.Handle("GET /api/v1/workforce/live", s.member(s.liveShifts))
	mux.Handle("GET /api/v1/workforce/shift-history", s.member(s.shiftHistory))
	mux.Handle("GET /api/v1/workforce/status-rules", s.member(s.statusRules))
	mux.Handle("PUT /api/v1/workforce/status-rules", s.member(s.statusRules))
}

// dialerStatus answers POST /internal/v1/dialer/status {payload: {status, at}}: the phone service tells a status change, and when it
// was made. A change it could not tell at once (this service down) comes later, kept in its place by at; without at it is now.
func (s *server) dialerStatus(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	status, _ := ask.Payload["status"].(string)
	if !slices.Contains([]string{"available", "break", "meeting", "off"}, status) {
		return bad("status is available, break, meeting or off.")
	}
	at := s.now()
	if given, _ := ask.Payload["at"].(string); given != "" {
		t, err := time.Parse(time.RFC3339Nano, given)
		if err != nil {
			return bad("at is an RFC 3339 time.")
		}
		switch {
		case t.After(at.Add(time.Minute)):
			return bad("at is in the future.")
		case t.Before(at.Add(-7 * 24 * time.Hour)):
			return bad("at is more than a week ago.")
		case t.Before(at):
			at = t
		}
	}
	ctx := r.Context()
	// A workspace that has not opened the CRM yet has no row here: make it, as any first request does.
	if _, ok := s.seenOrgs.Load(sc.orgID); !ok {
		if _, err := s.st.db.Exec(ctx, `INSERT INTO orgs (id, name) VALUES ($1, 'Workspace') ON CONFLICT DO NOTHING`, sc.orgID); err != nil {
			return err
		}
		s.seenOrgs.Store(sc.orgID, true)
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// A status change is activity: an open shift does not end by itself while the person is setting their status. The shift is
	// touched first, so a shift that is ending by itself at this moment ends before this status is written, never after it.
	if err := touchShift(ctx, tx, sc.orgID, sc.userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO agent_status_log (org_id, user_id, status, at) VALUES (cw_org(), $1, $2, $3)`, sc.userID, status, at); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// managesPerson is whether this person may set someone's shift and timesheet: the owner or an admin, or a lead of their team. The
// person must work in this workspace (not only as a client).
func (s *server) managesPerson(ctx context.Context, q *req, user string) (bool, error) {
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return false, err
	}
	return q.manages(members, user), nil
}

// manages says whether the asking person manages this one of the workspace's members.
func (q *req) manages(members []member, user string) bool {
	i := slices.IndexFunc(members, func(m member) bool { return m.UserID == user })
	if i < 0 {
		return false
	}
	if roles := members[i].Roles; len(roles) == 0 || (len(roles) == 1 && roles[0] == "client") {
		return false
	}
	if slices.Contains(q.sc.scopes, "organization") {
		return true
	}
	return user != q.sc.userID && inTeams(members[i], q.grant.ManagedTeamIDs)
}

type shift struct {
	UserID       string              `json:"user_id"`
	TimeZone     string              `json:"time_zone"`
	Days         map[string][]string `json:"days"` // mon: ["09:00", "17:00"]
	GraceMinutes int                 `json:"grace_minutes"`
	// MeetingLimitMinutes is the most Meeting a day the manager allows; nil is no limit (D406).
	MeetingLimitMinutes *int `json:"meeting_limit_minutes"`
}

func readShifts(ctx context.Context, tx pgx.Tx, ids []string) (map[string]shift, error) {
	rows, err := tx.Query(ctx, `SELECT user_id::text, time_zone, days, grace_minutes, meeting_limit_minutes FROM shifts WHERE user_id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]shift{}
	for rows.Next() {
		var sh shift
		var raw []byte
		if err := rows.Scan(&sh.UserID, &sh.TimeZone, &raw, &sh.GraceMinutes, &sh.MeetingLimitMinutes); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &sh.Days)
		out[sh.UserID] = sh
	}
	return out, rows.Err()
}

func (s *server) listShifts(q *req) error {
	ctx := q.r.Context()
	people, err := s.whoMayIWatch(ctx, q, nil)
	if err != nil {
		return err
	}
	ids := []string{}
	for _, p := range people {
		ids = append(ids, p.UserID)
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	shifts, err := readShifts(ctx, tx, ids)
	if err != nil {
		return err
	}
	list := []shift{}
	for _, id := range ids {
		if sh, ok := shifts[id]; ok {
			list = append(list, sh)
		}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"shifts": list, "people": people})
	return nil
}

// putShift answers PUT /api/v1/workforce/shifts/{user} {time_zone, days: {mon: ["09:00", "17:00"]}, grace_minutes}; no days removes it.
func (s *server) putShift(q *req) error {
	user := q.r.PathValue("user")
	if !validID(user) {
		return bad("Choose a person.")
	}
	var body shift
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	ok, err := s.managesPerson(ctx, q, user)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden("The owner, an admin or the person's team lead sets their shift.")
	}
	if _, err := time.LoadLocation(body.TimeZone); err != nil || body.TimeZone == "" {
		return bad("Choose a time zone, like America/New_York.")
	}
	if body.GraceMinutes < 0 || body.GraceMinutes > 120 {
		return bad("Grace is 0 to 120 minutes.")
	}
	if l := body.MeetingLimitMinutes; l != nil && (*l < 0 || *l > 1440) {
		return bad("A meeting limit is 0 to 1440 minutes a day, or none.")
	}
	for day, hours := range body.Days {
		if !slices.Contains(weekdays, day) || len(hours) != 2 {
			return bad("Each day is mon to sun with a start and an end, like [\"09:00\", \"17:00\"].")
		}
		start, err1 := time.Parse("15:04", hours[0])
		end, err2 := time.Parse("15:04", hours[1])
		if err1 != nil || err2 != nil || !end.After(start) {
			return bad("Hours are HH:MM, and a shift ends after it starts.")
		}
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if len(body.Days) == 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM shifts WHERE user_id = $1`, user); err != nil {
			return err
		}
	} else {
		days, _ := json.Marshal(body.Days)
		if _, err := tx.Exec(ctx, `INSERT INTO shifts (org_id, user_id, time_zone, days, grace_minutes, set_by, meeting_limit_minutes) VALUES (cw_org(), $1, $2, $3, $4, $5, $6)
			ON CONFLICT (org_id, user_id) DO UPDATE SET time_zone = EXCLUDED.time_zone, days = EXCLUDED.days, grace_minutes = EXCLUDED.grace_minutes, set_by = EXCLUDED.set_by,
				meeting_limit_minutes = EXCLUDED.meeting_limit_minutes, set_at = now()`,
			user, body.TimeZone, days, body.GraceMinutes, q.sc.userID, body.MeetingLimitMinutes); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// approveTimesheetDays answers POST /api/v1/workforce/timesheets/approve {days: [{user_id, day}]}: a manager approves many days at once, each
// as it stands (its counted or corrected time and its note stay). All of them, or none.
func (s *server) approveTimesheetDays(q *req) error {
	var body struct {
		Days []struct {
			UserID string `json:"user_id"`
			Day    string `json:"day"`
		} `json:"days"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if len(body.Days) == 0 || len(body.Days) > 2000 {
		return bad("Choose 1 to 2,000 days.")
	}
	ctx := q.r.Context()
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	users, days, checked := []string{}, []string{}, map[string]bool{}
	for _, d := range body.Days {
		if _, err := time.Parse(time.DateOnly, d.Day); err != nil {
			return bad("day is YYYY-MM-DD.")
		}
		if !checked[d.UserID] && !q.manages(members, d.UserID) {
			return forbidden("The owner, an admin or the person's team lead corrects and approves their timesheet.")
		}
		checked[d.UserID] = true
		users, days = append(users, d.UserID), append(days, d.Day)
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO timesheet_days (org_id, user_id, day, approved_by, approved_at)
		SELECT DISTINCT cw_org(), who, day, $3::uuid, now() FROM unnest($1::uuid[], $2::date[]) AS picked(who, day)
		ON CONFLICT (org_id, user_id, day) DO UPDATE SET approved_by = EXCLUDED.approved_by, approved_at = EXCLUDED.approved_at`, users, days, q.sc.userID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// putTimesheetDay answers PUT /api/v1/workforce/timesheets/{user}/{day} {adjusted_minutes (null keeps the counted time), note,
// approved}: a manager corrects or approves one day. An approved day is changed only by approving it again.
func (s *server) putTimesheetDay(q *req) error {
	user, day := q.r.PathValue("user"), q.r.PathValue("day")
	if !validID(user) {
		return bad("Choose a person.")
	}
	if _, err := time.Parse(time.DateOnly, day); err != nil {
		return bad("day is YYYY-MM-DD.")
	}
	var body struct {
		AdjustedMinutes *int   `json:"adjusted_minutes"`
		Note            string `json:"note"`
		Approved        bool   `json:"approved"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.AdjustedMinutes != nil && (*body.AdjustedMinutes < 0 || *body.AdjustedMinutes > 1440) {
		return bad("Worked minutes are 0 to 1440.")
	}
	body.Note = strings.TrimSpace(body.Note)
	if body.AdjustedMinutes != nil && body.Note == "" {
		return bad("Say why the time was changed.")
	}
	if len(body.Note) > 500 {
		return bad("Keep the note under 500 characters.")
	}
	ctx := q.r.Context()
	ok, err := s.managesPerson(ctx, q, user)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden("The owner, an admin or the person's team lead corrects and approves their timesheet.")
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var approved bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM timesheet_days WHERE user_id = $1 AND day = $2::date AND approved_at IS NOT NULL)`, user, day).Scan(&approved); err != nil {
		return err
	}
	if approved && !body.Approved {
		return conflictErr("This day is approved: approve it again with the change.")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO timesheet_days (org_id, user_id, day, adjusted_minutes, note, approved_by, approved_at)
		VALUES (cw_org(), $1, $2::date, $3, $4, CASE WHEN $5 THEN $6::uuid END, CASE WHEN $5 THEN now() END)
		ON CONFLICT (org_id, user_id, day) DO UPDATE SET adjusted_minutes = EXCLUDED.adjusted_minutes, note = EXCLUDED.note,
			approved_by = EXCLUDED.approved_by, approved_at = EXCLUDED.approved_at`, user, day, body.AdjustedMinutes, body.Note, body.Approved, q.sc.userID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type statusChange struct {
	user   string
	status string
	at     time.Time
}

type attendanceDay struct {
	UserID          string `json:"user_id"`
	Day             string `json:"day"`
	WorkedMinutes   int    `json:"worked_minutes"` // available and meeting
	BreakMinutes    int    `json:"break_minutes"`
	MeetingMinutes  int    `json:"meeting_minutes"`
	MeetingOver     bool   `json:"meeting_over_limit"`
	FirstAvailable  string `json:"first_available,omitempty"`
	ShiftStart      string `json:"shift_start,omitempty"`
	ShiftEnd        string `json:"shift_end,omitempty"`
	ShiftZone       string `json:"shift_zone,omitempty"` // the time zone of those hours, when it is not the agency's
	LateMinutes     int    `json:"late_minutes"`
	Absent          bool   `json:"absent"`
	AdjustedMinutes *int   `json:"adjusted_minutes"`
	Note            string `json:"note,omitempty"`
	ApprovedAt      string `json:"approved_at,omitempty"`
}

// attendance answers GET /api/v1/workforce/attendance?from&to: each followed person's worked and break minutes per day, when they
// started against their shift, and the day's correction and approval.
func (s *server) attendance(q *req) error {
	ctx := q.r.Context()
	from, to, err := statsRange(q.r, s.now())
	if err != nil {
		return err
	}
	people, err := s.whoMayIWatch(ctx, q, nil)
	if err != nil {
		return err
	}
	ids, joined := []string{}, map[string]time.Time{}
	for _, p := range people {
		ids = append(ids, p.UserID)
		joined[p.UserID] = time.Unix(p.joined, 0)
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	zoneName := "UTC"
	_ = tx.QueryRow(ctx, `SELECT coalesce(timezone, 'UTC') FROM orgs WHERE id = cw_org()`).Scan(&zoneName)
	zone, err := time.LoadLocation(zoneName)
	if err != nil {
		zone = time.UTC
	}
	startDay, _ := time.ParseInLocation(time.DateOnly, from, zone)
	endDay, _ := time.ParseInLocation(time.DateOnly, to, zone)
	end := endDay.AddDate(0, 0, 1)
	// Each person's changes in the range, and the one in force when it began; two days more on each side, as a shift's own day, in
	// its own time zone, can reach past the workspace's days (time zones lie up to 26 hours apart). Changes at the same moment are
	// taken in the order they were written.
	rows, err := tx.Query(ctx, `
		(SELECT DISTINCT ON (user_id) user_id::text, status, at, id FROM agent_status_log WHERE user_id = ANY($1::uuid[]) AND at < $2 ORDER BY user_id, at DESC, id DESC)
		UNION ALL
		(SELECT user_id::text, status, at, id FROM agent_status_log WHERE user_id = ANY($1::uuid[]) AND at >= $2 AND at < $3)
		ORDER BY 1, 3, 4`, ids, startDay.AddDate(0, 0, -2), end.AddDate(0, 0, 2))
	if err != nil {
		return err
	}
	changes := map[string][]statusChange{}
	for rows.Next() {
		var c statusChange
		var id int64
		if err := rows.Scan(&c.user, &c.status, &c.at, &id); err != nil {
			rows.Close()
			return err
		}
		changes[c.user] = append(changes[c.user], c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	shifts, err := readShifts(ctx, tx, ids)
	if err != nil {
		return err
	}
	type key struct{ user, day string }
	sheets := map[key]attendanceDay{}
	sheetRows, err := tx.Query(ctx, `SELECT user_id::text, to_char(day, 'YYYY-MM-DD'), adjusted_minutes, note, approved_at FROM timesheet_days
		WHERE user_id = ANY($1::uuid[]) AND day BETWEEN $2::date AND $3::date`, ids, from, to)
	if err != nil {
		return err
	}
	for sheetRows.Next() {
		var d attendanceDay
		var approved *time.Time
		if err := sheetRows.Scan(&d.UserID, &d.Day, &d.AdjustedMinutes, &d.Note, &approved); err != nil {
			sheetRows.Close()
			return err
		}
		if approved != nil {
			d.ApprovedAt = approved.UTC().Format(time.RFC3339)
		}
		sheets[key{d.UserID, d.Day}] = d
	}
	sheetRows.Close()
	if err := sheetRows.Err(); err != nil {
		return err
	}

	now := s.now()
	days := []attendanceDay{}
	for _, id := range ids {
		worked, breaks, meetings, first := map[string]time.Duration{}, map[string]time.Duration{}, map[string]time.Duration{}, map[string]time.Time{}
		type stretch struct{ from, to time.Time }
		var available []stretch // when the person was available, for lateness on their shift's own day
		list := changes[id]
		for i, c := range list {
			stop := now
			if i+1 < len(list) {
				stop = list[i+1].at
			}
			if stop.Sub(c.at) > maxStretch {
				stop = c.at.Add(maxStretch)
			}
			if c.status == "available" && stop.After(c.at) {
				available = append(available, stretch{c.at, stop})
			}
			begin := c.at
			if begin.Before(startDay) {
				begin = startDay
			}
			if stop.After(end) {
				stop = end
			}
			for t := begin; t.Before(stop); {
				local := t.In(zone)
				dayEnd := time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, zone)
				piece := stop
				if dayEnd.Before(piece) {
					piece = dayEnd
				}
				name := local.Format(time.DateOnly)
				switch c.status {
				case "available":
					worked[name] += piece.Sub(t)
					if f, ok := first[name]; !ok || t.Before(f) {
						first[name] = t
					}
				case "break":
					breaks[name] += piece.Sub(t)
				case "meeting":
					worked[name] += piece.Sub(t)
					meetings[name] += piece.Sub(t)
				}
				t = piece
			}
		}
		sh, hasShift := shifts[id]
		var shiftZone *time.Location
		if hasShift {
			shiftZone, _ = time.LoadLocation(sh.TimeZone)
		}
		for d := startDay; d.Before(end); d = d.AddDate(0, 0, 1) {
			name := d.Format(time.DateOnly)
			row := attendanceDay{UserID: id, Day: name, WorkedMinutes: int(worked[name].Minutes()), BreakMinutes: int(breaks[name].Minutes()),
				MeetingMinutes: int(meetings[name].Minutes())}
			if hasShift && sh.MeetingLimitMinutes != nil && row.MeetingMinutes > *sh.MeetingLimitMinutes {
				row.MeetingOver = true
			}
			if f, ok := first[name]; ok {
				row.FirstAvailable = f.UTC().Format(time.RFC3339)
			}
			if hasShift && shiftZone != nil {
				dayStart, _ := time.ParseInLocation(time.DateOnly, name, shiftZone)
				// No shift is expected of someone on the days before they joined the agency.
				if hours, ok := sh.Days[weekdays[d.Weekday()]]; ok && joined[id].Before(dayStart.AddDate(0, 0, 1)) {
					row.ShiftStart, row.ShiftEnd = hours[0], hours[1]
					if sh.TimeZone != zone.String() {
						row.ShiftZone = sh.TimeZone
					}
					// Late and absent are judged on the shift's own day, in its time zone, which need not be the workspace's: the
					// first time the person was available that day, against the start and its grace.
					start, _ := time.ParseInLocation("2006-01-02 15:04", name+" "+hours[0], shiftZone)
					due := start.Add(time.Duration(sh.GraceMinutes) * time.Minute)
					dayEnd := dayStart.AddDate(0, 0, 1)
					if due.After(dayEnd) { // a late start whose grace runs past midnight: arriving within the grace counts
						dayEnd = due
					}
					var firstOnShiftDay time.Time
					for _, a := range available {
						if a.to.After(dayStart) && a.from.Before(dayEnd) {
							from := a.from
							if from.Before(dayStart) {
								from = dayStart
							}
							if firstOnShiftDay.IsZero() || from.Before(firstOnShiftDay) {
								firstOnShiftDay = from
							}
						}
					}
					switch {
					case joined[id].After(due): // they joined after it began: neither late nor absent on their first day
					case !firstOnShiftDay.IsZero():
						if late := firstOnShiftDay.Sub(due); late > 0 {
							row.LateMinutes = int(late.Minutes())
						}
					case due.Before(now):
						row.Absent = true
					}
				}
			}
			if sheet, ok := sheets[key{id, name}]; ok {
				row.AdjustedMinutes, row.Note, row.ApprovedAt = sheet.AdjustedMinutes, sheet.Note, sheet.ApprovedAt
			}
			if row.WorkedMinutes > 0 || row.BreakMinutes > 0 || row.ShiftStart != "" || row.AdjustedMinutes != nil {
				days = append(days, row)
			}
		}
	}
	can := map[string]bool{}
	for _, p := range people {
		ok, err := s.managesPerson(ctx, q, p.UserID)
		if err != nil {
			return err
		}
		can[p.UserID] = ok
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"from": from, "to": to, "time_zone": zone.String(), "people": people, "days": days, "can_manage": can})
	return nil
}
