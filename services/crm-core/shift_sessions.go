package crm

// The shift indicator (D406). Each person starts and ends their own shift; the app pings while it is open, and a status change
// counts as activity too. A shift whose app stays closed 30 minutes ends by itself at the last activity, marked for the manager. A
// manager may end someone's shift. Ending a shift sets the person off, so their worked time stops with it.
//
// Managers see live who is on shift, late or missing, and the history of each shift: start, end, calls, talk time, results, and the
// minutes available, on Break, in a Meeting and idle (on shift but off or with no status).

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

const shiftIdle = 30 * time.Minute

type shiftSession struct {
	ID         int64      `json:"id"`
	UserID     string     `json:"user_id"`
	StartedAt  time.Time  `json:"started_at"`
	LastActive time.Time  `json:"last_activity_at"`
	EndedAt    *time.Time `json:"ended_at"`
	EndedBy    string     `json:"ended_by,omitempty"`
}

// touchShift records activity on the person's open shift, if they have one.
func touchShift(ctx context.Context, tx pgx.Tx, org, user string) error {
	tag, err := tx.Exec(ctx, `UPDATE shift_sessions SET last_activity_at = now() WHERE user_id = $1 AND ended_at IS NULL`, user)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE open_shifts SET last_activity_at = now() WHERE org_id = $1 AND user_id = $2`, org, user)
	return err
}

func openShift(ctx context.Context, tx pgx.Tx, user string) (*shiftSession, error) {
	var sh shiftSession
	err := tx.QueryRow(ctx, `SELECT id, user_id::text, started_at, last_activity_at FROM shift_sessions WHERE user_id = $1 AND ended_at IS NULL`, user).
		Scan(&sh.ID, &sh.UserID, &sh.StartedAt, &sh.LastActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sh, nil
}

// endShift ends a person's open shift at the given moment and sets them off then, unless off is already the status in force. It
// answers false when there was no open shift.
func endShift(ctx context.Context, tx pgx.Tx, org, user string, at time.Time, by string) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE shift_sessions SET ended_at = greatest($2::timestamptz, started_at), ended_by = $3 WHERE user_id = $1 AND ended_at IS NULL`, user, at, by)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM open_shifts WHERE org_id = $1 AND user_id = $2`, org, user); err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	var last string
	err = tx.QueryRow(ctx, `SELECT status FROM agent_status_log WHERE user_id = $1 AND at <= $2 ORDER BY at DESC, id DESC LIMIT 1`, user, at).Scan(&last)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	if last != "" && last != "off" {
		if _, err := tx.Exec(ctx, `INSERT INTO agent_status_log (org_id, user_id, status, at) VALUES (cw_org(), $1, 'off', $2)`, user, at); err != nil {
			return false, err
		}
	}
	return true, nil
}

// myShift answers GET /api/v1/workforce/shift: the person's open shift (null when off shift).
func (s *server) myShift(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	sh, err := openShift(ctx, tx, q.sc.userID)
	if err != nil {
		return err
	}
	// The app switches the person's status by the agency's rules (D427): Break after idle_break_minutes with no activity, and Off
	// when their own shift (schedule) ends.
	rules, err := readStatusRules(ctx, tx)
	if err != nil {
		return err
	}
	shifts, err := readShifts(ctx, tx, []string{q.sc.userID})
	if err != nil {
		return err
	}
	var schedule *shift
	if mine, ok := shifts[q.sc.userID]; ok {
		schedule = &mine
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"shift": sh, "idle_minutes": int(shiftIdle.Minutes()), "schedule": schedule,
		"idle_break_minutes": rules.IdleBreakMinutes, "off_after_shift": rules.OffAfterShift})
	return nil
}

// startShift answers POST /api/v1/workforce/shift/start: the person starts their shift (their open one, if it is already on).
func (s *server) startShift(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO shift_sessions (org_id, user_id) VALUES (cw_org(), $1) ON CONFLICT (org_id, user_id) WHERE ended_at IS NULL DO NOTHING`, q.sc.userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO open_shifts (org_id, user_id) VALUES ($1, $2) ON CONFLICT (org_id, user_id) DO UPDATE SET last_activity_at = now()`, q.sc.orgID, q.sc.userID); err != nil {
		return err
	}
	if err := touchShift(ctx, tx, q.sc.orgID, q.sc.userID); err != nil {
		return err
	}
	sh, err := openShift(ctx, tx, q.sc.userID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"shift": sh})
	return nil
}

// endMyShift answers POST /api/v1/workforce/shift/end: the person ends their shift.
func (s *server) endMyShift(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ended, err := endShift(ctx, tx, q.sc.orgID, q.sc.userID, s.now(), "person")
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true, "ended": ended})
	return nil
}

// pingShift answers POST /api/v1/workforce/shift/ping: the app is open (it pings every few minutes while it is).
func (s *server) pingShift(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := touchShift(ctx, tx, q.sc.orgID, q.sc.userID); err != nil {
		return err
	}
	sh, err := openShift(ctx, tx, q.sc.userID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"shift": sh})
	return nil
}

// endSomeonesShift answers POST /api/v1/workforce/shift-sessions/{user}/end: a manager ends a person's shift.
func (s *server) endSomeonesShift(q *req) error {
	user := q.r.PathValue("user")
	if !validID(user) {
		return bad("Choose a person.")
	}
	ctx := q.r.Context()
	ok, err := s.managesPerson(ctx, q, user)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden("The owner, an admin or the person's team lead ends their shift.")
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ended, err := endShift(ctx, tx, q.sc.orgID, user, s.now(), "manager")
	if err != nil {
		return err
	}
	if !ended {
		return notFound("That person is not on shift.")
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// endIdleShifts ends every shift whose app has been closed for 30 minutes, at its last activity (the queue runs it every minute).
func (s *server) endIdleShifts(ctx context.Context) error {
	rows, err := s.st.db.Query(ctx, `SELECT org_id::text, user_id::text FROM open_shifts WHERE last_activity_at < now() - make_interval(mins => $1)
		ORDER BY last_activity_at LIMIT 200`, int(shiftIdle.Minutes()))
	if err != nil {
		return err
	}
	type due struct{ org, user string }
	var list []due
	for rows.Next() {
		var d due
		if err := rows.Scan(&d.org, &d.user); err != nil {
			rows.Close()
			return err
		}
		list = append(list, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, d := range list {
		if err := s.endIdleShift(ctx, d.org, d.user); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) endIdleShift(ctx context.Context, org, user string) error {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// The open shift is held while it is judged, so activity at that moment (a ping, a status) either lands first and keeps it, or
	// waits for it to end.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM shift_sessions WHERE user_id = $1 AND ended_at IS NULL FOR UPDATE`, user); err != nil {
		return err
	}
	sh, err := openShift(ctx, tx, user)
	if err != nil {
		return err
	}
	if sh != nil && s.now().Sub(sh.LastActive) < shiftIdle {
		// Active again since the queue looked: keep it, and bring the index up to date.
		_, err := tx.Exec(ctx, `UPDATE open_shifts SET last_activity_at = $3 WHERE org_id = $1 AND user_id = $2`, org, user, sh.LastActive)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	at := s.now()
	if sh != nil {
		at = sh.LastActive
	}
	if _, err := endShift(ctx, tx, org, user, at, "idle"); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if sh != nil {
		log.Printf("INFO a shift ended by itself after %d minutes with the app closed", int(shiftIdle.Minutes()))
	}
	return nil
}

// statusMinutes is how long each status was in force between from and to, from changes sorted by time (the first may be before from).
func statusMinutes(changes []statusChange, from, to time.Time) map[string]time.Duration {
	out := map[string]time.Duration{}
	for i, c := range changes {
		stop := to
		if i+1 < len(changes) && changes[i+1].at.Before(to) {
			stop = changes[i+1].at
		}
		begin := c.at
		if begin.Before(from) {
			begin = from
		}
		if stop.After(begin) {
			out[c.status] += stop.Sub(begin)
		}
	}
	return out
}

// statusChangesIn reads, for each span, the person's status changes from the one in force at its start up to its end.
func statusChangesIn(ctx context.Context, tx pgx.Tx, spans []span) ([][]statusChange, error) {
	users, from, to := []string{}, []time.Time{}, []time.Time{}
	for _, sp := range spans {
		users, from, to = append(users, sp.user), append(from, sp.from), append(to, sp.until)
	}
	rows, err := tx.Query(ctx, `SELECT s.n, l.user_id::text, l.status, l.at
		FROM unnest($1::uuid[], $2::timestamptz[], $3::timestamptz[]) WITH ORDINALITY AS s(who, since, until, n)
		CROSS JOIN LATERAL (
			(SELECT user_id, status, at, id FROM agent_status_log WHERE user_id = s.who AND at < s.since ORDER BY at DESC, id DESC LIMIT 1)
			UNION ALL
			(SELECT user_id, status, at, id FROM agent_status_log WHERE user_id = s.who AND at >= s.since AND at < s.until)
		) l ORDER BY s.n, l.at, l.id`, users, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([][]statusChange, len(spans))
	for rows.Next() {
		var c statusChange
		var n int64
		if err := rows.Scan(&n, &c.user, &c.status, &c.at); err != nil {
			return nil, err
		}
		out[n-1] = append(out[n-1], c)
	}
	return out, rows.Err()
}

// span is a stretch of one person's time.
type span struct {
	user        string
	from, until time.Time
}

type shiftRecord struct {
	shiftSession
	Minutes          int            `json:"minutes"`
	AvailableMinutes int            `json:"available_minutes"`
	BreakMinutes     int            `json:"break_minutes"`
	MeetingMinutes   int            `json:"meeting_minutes"`
	IdleMinutes      int            `json:"idle_minutes"`
	Calls            int            `json:"calls"`
	TalkSeconds      int            `json:"talk_seconds"`
	Results          map[string]int `json:"results"`
}

// shiftHistory answers GET /api/v1/workforce/shift-history?from&to&user=: the shifts of the people this person follows (their own
// for anyone else), newest first, each with its calls, talk time, results and how its time was spent.
func (s *server) shiftHistory(q *req) error {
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
	if user := q.r.URL.Query().Get("user"); user != "" {
		found := false
		for _, id := range ids {
			found = found || id == user
		}
		if !found {
			return forbidden("You see your own shifts and those of the people you follow.")
		}
		ids = []string{user}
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
	rows, err := tx.Query(ctx, `SELECT id, user_id::text, started_at, last_activity_at, ended_at, coalesce(ended_by, '') FROM shift_sessions
		WHERE user_id = ANY($1::uuid[]) AND started_at >= $2 AND started_at < $3 ORDER BY started_at DESC LIMIT 500`, ids, startDay, end)
	if err != nil {
		return err
	}
	var sessions []shiftSession
	for rows.Next() {
		var sh shiftSession
		if err := rows.Scan(&sh.ID, &sh.UserID, &sh.StartedAt, &sh.LastActive, &sh.EndedAt, &sh.EndedBy); err != nil {
			rows.Close()
			return err
		}
		sessions = append(sessions, sh)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	now := s.now()
	shiftIDs, spans := []int64{}, []span{}
	for _, sh := range sessions {
		stop := now
		if sh.EndedAt != nil {
			stop = *sh.EndedAt
		}
		shiftIDs, spans = append(shiftIDs, sh.ID), append(spans, span{sh.UserID, sh.StartedAt, stop})
	}
	changes, err := statusChangesIn(ctx, tx, spans)
	if err != nil {
		return err
	}
	// The calls made during each shift, by result.
	type made struct {
		meaning string
		n, talk int64
	}
	calls := map[int64][]made{}
	if rows, err = tx.Query(ctx, `SELECT s.id, e.meaning, count(*), coalesce(sum(CASE WHEN e.details->>'talk_seconds' ~ '^[0-9]+(\.[0-9]+)?$' THEN (e.details->>'talk_seconds')::numeric END), 0)::bigint
		FROM shift_sessions s JOIN call_events e ON e.org_id = cw_org() AND e.agent_id = s.user_id AND e.import_job_id IS NULL AND e.outcome <> 'Missed call'
			AND e.occurred_at >= s.started_at AND e.occurred_at < coalesce(s.ended_at, $2)
		WHERE s.id = ANY($1::bigint[]) GROUP BY s.id, e.meaning`, shiftIDs, now); err != nil {
		return err
	}
	for rows.Next() {
		var id int64
		var m made
		if err := rows.Scan(&id, &m.meaning, &m.n, &m.talk); err != nil {
			rows.Close()
			return err
		}
		calls[id] = append(calls[id], m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	out := []shiftRecord{}
	for i, sh := range sessions {
		stop := spans[i].until
		spent := statusMinutes(changes[i], sh.StartedAt, stop)
		total := stop.Sub(sh.StartedAt)
		rec := shiftRecord{shiftSession: sh, Minutes: int(total.Minutes()), AvailableMinutes: int(spent["available"].Minutes()),
			BreakMinutes: int(spent["break"].Minutes()), MeetingMinutes: int(spent["meeting"].Minutes()), Results: map[string]int{}}
		if idle := total - spent["available"] - spent["break"] - spent["meeting"]; idle > 0 {
			rec.IdleMinutes = int(idle.Minutes())
		}
		for _, m := range calls[sh.ID] {
			rec.Results[m.meaning] = int(m.n)
			rec.Calls += int(m.n)
			rec.TalkSeconds += int(m.talk)
		}
		out = append(out, rec)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"from": from, "to": to, "time_zone": zone.String(), "people": people, "shifts": out})
	return nil
}

type liveShift struct {
	watched
	OnShift        bool       `json:"on_shift"`
	ShiftStarted   *time.Time `json:"shift_started_at"`
	Status         string     `json:"status"`
	ShiftStart     string     `json:"shift_start,omitempty"`
	ShiftEnd       string     `json:"shift_end,omitempty"`
	Late           bool       `json:"late"`
	Missing        bool       `json:"missing"`
	MeetingMinutes int        `json:"meeting_minutes_today"`
	MeetingLimit   *int       `json:"meeting_limit_minutes"`
	MeetingOver    bool       `json:"meeting_over_limit"`
}

// liveShifts answers GET /api/v1/workforce/live: for each person this person follows, whether they are on shift, their status, and
// whether they are late (their shift began, past its grace, and they have not started) or missing (their shift ended and they never
// started), with today's Meeting time against its limit.
func (s *server) liveShifts(q *req) error {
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
	now := s.now()
	// Each person's status now, and the shifts they are on or were on within the last day (a day can have 25 hours).
	status, worked := map[string]string{}, map[string][]shiftSession{}
	rows, err := tx.Query(ctx, `SELECT p.who::text, l.status FROM unnest($1::uuid[]) AS p(who)
		CROSS JOIN LATERAL (SELECT status FROM agent_status_log WHERE user_id = p.who ORDER BY at DESC, id DESC LIMIT 1) l`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var user, is string
		if err := rows.Scan(&user, &is); err != nil {
			rows.Close()
			return err
		}
		status[user] = is
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if rows, err = tx.Query(ctx, `SELECT user_id::text, started_at, ended_at FROM shift_sessions WHERE user_id = ANY($1::uuid[]) AND (ended_at IS NULL OR ended_at >= $2)`, ids, now.Add(-25*time.Hour)); err != nil {
		return err
	}
	for rows.Next() {
		var sh shiftSession
		if err := rows.Scan(&sh.UserID, &sh.StartedAt, &sh.EndedAt); err != nil {
			rows.Close()
			return err
		}
		worked[sh.UserID] = append(worked[sh.UserID], sh)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// Today is the person's shift day, in their shift's time zone; without a shift, the workspace's day in UTC.
	today := []span{}
	for _, p := range people {
		zone := time.UTC
		if sh, ok := shifts[p.UserID]; ok {
			if z, err := time.LoadLocation(sh.TimeZone); err == nil {
				zone = z
			}
		}
		local := now.In(zone)
		today = append(today, span{p.UserID, time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone), now})
	}
	changes, err := statusChangesIn(ctx, tx, today)
	if err != nil {
		return err
	}
	out := []liveShift{}
	for i, p := range people {
		row := liveShift{watched: p, Status: "off"}
		if is := status[p.UserID]; is != "" {
			row.Status = is
		}
		// Where the clock moves at midnight, the day begins at 1 am or at 11 pm of the day before: its name is read from now, not from there.
		dayStart, local := today[i].from, now.In(today[i].from.Location())
		startedToday := false
		for _, was := range worked[p.UserID] {
			if was.EndedAt == nil {
				row.OnShift, row.ShiftStarted = true, &was.StartedAt
			}
			startedToday = startedToday || ((was.EndedAt == nil || !was.EndedAt.Before(dayStart)) && was.StartedAt.Before(time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, local.Location())))
		}
		sh, hasShift := shifts[p.UserID]
		if hasShift {
			row.MeetingLimit = sh.MeetingLimitMinutes
		}
		row.MeetingMinutes = int(statusMinutes(changes[i], dayStart, now)["meeting"].Minutes())
		if row.MeetingLimit != nil && row.MeetingMinutes > *row.MeetingLimit {
			row.MeetingOver = true
		}
		if hasShift {
			if hours, ok := sh.Days[weekdays[local.Weekday()]]; ok {
				row.ShiftStart, row.ShiftEnd = hours[0], hours[1]
				name := local.Format(time.DateOnly)
				start, _ := time.ParseInLocation("2006-01-02 15:04", name+" "+hours[0], dayStart.Location())
				stop, _ := time.ParseInLocation("2006-01-02 15:04", name+" "+hours[1], dayStart.Location())
				if !startedToday {
					switch {
					case now.After(stop):
						row.Missing = true
					case now.After(start.Add(time.Duration(sh.GraceMinutes) * time.Minute)):
						row.Late = true
					}
				}
			}
		}
		out = append(out, row)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"people": out})
	return nil
}
