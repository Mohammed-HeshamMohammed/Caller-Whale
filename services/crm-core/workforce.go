package crm

// Shifts, attendance and timesheets. The phone service tells the CRM each status change (POST /internal/v1/dialer/status); the time
// between changes is worked (available) or break time, split into the workspace's days (orgs.timezone). A person's manager (the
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
}

// dialerStatus answers POST /internal/v1/dialer/status {payload: {status}}: the phone service tells a status change.
func (s *server) dialerStatus(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	status, _ := ask.Payload["status"].(string)
	if !slices.Contains([]string{"available", "break", "off"}, status) {
		return bad("status is available, break or off.")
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
	if _, err := tx.Exec(ctx, `INSERT INTO agent_status_log (org_id, user_id, status) VALUES (cw_org(), $1, $2)`, sc.userID, status); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// managesPerson is whether this person may set someone's shift and timesheet: the owner or an admin, or a lead of their team.
func (s *server) managesPerson(ctx context.Context, q *req, user string) (bool, error) {
	if slices.Contains(q.sc.scopes, "organization") {
		return true, nil
	}
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(members, func(m member) bool { return m.UserID == user })
	return i >= 0 && user != q.sc.userID && inTeams(members[i], q.grant.ManagedTeamIDs), nil
}

type shift struct {
	UserID       string              `json:"user_id"`
	TimeZone     string              `json:"time_zone"`
	Days         map[string][]string `json:"days"` // mon: ["09:00", "17:00"]
	GraceMinutes int                 `json:"grace_minutes"`
}

func readShifts(ctx context.Context, tx pgx.Tx, ids []string) (map[string]shift, error) {
	rows, err := tx.Query(ctx, `SELECT user_id::text, time_zone, days, grace_minutes FROM shifts WHERE user_id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]shift{}
	for rows.Next() {
		var sh shift
		var raw []byte
		if err := rows.Scan(&sh.UserID, &sh.TimeZone, &raw, &sh.GraceMinutes); err != nil {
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
		if _, err := tx.Exec(ctx, `INSERT INTO shifts (org_id, user_id, time_zone, days, grace_minutes, set_by) VALUES (cw_org(), $1, $2, $3, $4, $5)
			ON CONFLICT (org_id, user_id) DO UPDATE SET time_zone = EXCLUDED.time_zone, days = EXCLUDED.days, grace_minutes = EXCLUDED.grace_minutes, set_by = EXCLUDED.set_by, set_at = now()`,
			user, body.TimeZone, days, body.GraceMinutes, q.sc.userID); err != nil {
			return err
		}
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
	WorkedMinutes   int    `json:"worked_minutes"`
	BreakMinutes    int    `json:"break_minutes"`
	FirstAvailable  string `json:"first_available,omitempty"`
	ShiftStart      string `json:"shift_start,omitempty"`
	ShiftEnd        string `json:"shift_end,omitempty"`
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
	ids := []string{}
	for _, p := range people {
		ids = append(ids, p.UserID)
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
	// Each person's changes in the range, and the one in force when it began.
	rows, err := tx.Query(ctx, `
		(SELECT DISTINCT ON (user_id) user_id::text, status, at FROM agent_status_log WHERE user_id = ANY($1::uuid[]) AND at < $2 ORDER BY user_id, at DESC)
		UNION ALL
		(SELECT user_id::text, status, at FROM agent_status_log WHERE user_id = ANY($1::uuid[]) AND at >= $2 AND at < $3)
		ORDER BY 1, 3`, ids, startDay, end)
	if err != nil {
		return err
	}
	changes := map[string][]statusChange{}
	for rows.Next() {
		var c statusChange
		if err := rows.Scan(&c.user, &c.status, &c.at); err != nil {
			rows.Close()
			return err
		}
		changes[c.user] = append(changes[c.user], c)
	}
	rows.Close()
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

	now := s.now()
	days := []attendanceDay{}
	for _, id := range ids {
		worked, breaks, first := map[string]time.Duration{}, map[string]time.Duration{}, map[string]time.Time{}
		list := changes[id]
		for i, c := range list {
			stop := now
			if i+1 < len(list) {
				stop = list[i+1].at
			}
			if stop.Sub(c.at) > maxStretch {
				stop = c.at.Add(maxStretch)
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
			row := attendanceDay{UserID: id, Day: name, WorkedMinutes: int(worked[name].Minutes()), BreakMinutes: int(breaks[name].Minutes())}
			if f, ok := first[name]; ok {
				row.FirstAvailable = f.UTC().Format(time.RFC3339)
			}
			if hasShift && shiftZone != nil {
				if hours, ok := sh.Days[weekdays[d.Weekday()]]; ok {
					row.ShiftStart, row.ShiftEnd = hours[0], hours[1]
					start, _ := time.ParseInLocation("2006-01-02 15:04", name+" "+hours[0], shiftZone)
					if f, ok := first[name]; ok {
						if late := f.Sub(start.Add(time.Duration(sh.GraceMinutes) * time.Minute)); late > 0 {
							row.LateMinutes = int(late.Minutes())
						}
					} else if start.Before(now) {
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
