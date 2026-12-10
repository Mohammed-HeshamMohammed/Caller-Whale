package crm

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCalendar stands in for Google: busy times per person, and the events on each "Caller Whale" calendar.
type fakeCalendar struct {
	mu      sync.Mutex
	busyOf  map[string][][2]time.Time    // refresh token -> busy
	events  map[string]map[string]string // calendar -> event id -> description
	revoked []string
	n       int
	failing bool // Google does not answer a delete
}

func (f *fakeCalendar) authURL(state string) string { return "https://google.test/auth?state=" + state }
func (f *fakeCalendar) exchange(_ context.Context, code string) (string, error) {
	return "refresh-" + code, nil
}
func (f *fakeCalendar) busy(_ context.Context, refresh string, _, _ time.Time) ([][2]time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.busyOf[refresh], nil
}
func (f *fakeCalendar) makeCalendar(_ context.Context, refresh string) (string, error) {
	return "cal-" + refresh, nil
}
func (f *fakeCalendar) hasCalendar(_ context.Context, refresh, calendar string) (bool, error) {
	return calendar == "cal-"+refresh, nil // a calendar is its own account's only
}
func (f *fakeCalendar) createEvent(_ context.Context, _, calendar string, start, end time.Time, summary, link string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	if f.events[calendar] == nil {
		f.events[calendar] = map[string]string{}
	}
	id := "ev" + strings.Repeat("x", f.n)
	f.events[calendar][id] = summary + " | " + link
	return id, nil
}
func (f *fakeCalendar) deleteEvent(_ context.Context, _, calendar, event string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failing {
		return errors.New("google is not answering")
	}
	delete(f.events[calendar], event)
	return nil
}
func (f *fakeCalendar) revoke(_ context.Context, refresh string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, refresh)
	return nil
}

func (f *fakeCalendar) on(calendar string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, d := range f.events[calendar] {
		out = append(out, d)
	}
	return out
}

// Step 28, part B: a person connects Google once (the state is theirs and usable once); their busy times are not offered; a booking
// becomes an event holding the time and a link, never the lead's name or number; cancelling removes it; handing the work on moves it to
// the new closer's calendar; disconnecting removes the events and revokes access (D158-D160).
func TestGoogleCalendar(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	cal := &fakeCalendar{busyOf: map[string][][2]time.Time{}, events: map[string]map[string]string{}}
	e.s.calendar = cal
	e.s.cfg.googleKey = []byte(strings.Repeat("k", 32))
	e.s.cfg.appURL = "https://app.callerwhale.test"
	const teamT = "aaaaaaaa-0000-4000-8000-0000000000e1"
	const carl, dana = "55555555-5555-4555-8555-555555555555", "77777777-7777-4777-8777-777777777777"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T"}}}
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}, {UserID: bob, Roles: []string{"caller"}, TeamIDs: []string{teamT}},
		{UserID: carl, Roles: []string{"closer"}, TeamIDs: []string{teamT}}, {UserID: dana, Roles: []string{"closer"}, TeamIDs: []string{teamT}}}
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call"}, Roles: []string{"caller"}}
	for _, p := range []string{carl, dana} {
		e.rules.grants[p+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call", "finance"}, Roles: []string{"closer"}}
		e.rules.people_[p] = peopleReply{UserID: p, Workspaces: []workspaceRoles{{OrgID: orgA, Roles: []string{"closer"}}}}
	}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil)

	// Google sends the browser back with a code; the app, signed in, finishes with the one-use token the browser was given (CRM-34).
	begin := func(user string) string {
		_, out := e.call(user, "", "POST", "/api/v1/me/google/connect", nil)
		u, _ := url.Parse(out["url"].(string))
		return u.Query().Get("state")
	}
	googleBack := func(state, code string) string {
		rec := httptest.NewRecorder()
		e.s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/google/callback?state="+state+"&code="+code, nil))
		loc, _ := url.Parse(rec.Header().Get("Location"))
		if rec.Code != http.StatusFound || loc == nil {
			t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
		}
		if loc.Query().Get("google") != "finish" {
			return loc.Query().Get("google")
		}
		return loc.Query().Get("token")
	}
	connectWith := func(user, code string) string {
		state := begin(user)
		if status, out := e.call(user, "", "POST", "/api/v1/me/google/finish", map[string]any{"token": googleBack(state, code)}); status != 200 || out["connected"] != true {
			t.Fatalf("finish: %d %v", status, out)
		}
		return state
	}
	connect := func(user string) string { return connectWith(user, user[:4]) }

	// A consent link carl made, opened and agreed to by dana: Google's answer is held for carl's state, but dana (signed in, with the
	// token) is not the one who started it, and carl never sees the token. Nobody's account is tied to the other's.
	token := googleBack(begin(carl), "dana-google")
	if status, _ := e.call(dana, "", "POST", "/api/v1/me/google/finish", map[string]any{"token": token}); status != 404 {
		t.Fatalf("dana finished carl's connecting: %d", status)
	}
	if status, _ := e.call(carl, "", "POST", "/api/v1/me/google/finish", map[string]any{"token": "guess"}); status != 404 {
		t.Fatalf("carl finished without the token: %d", status)
	}
	var linked int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.google_accounts`).Scan(&linked); err != nil || linked != 0 {
		t.Fatalf("an account was linked: %d %v", linked, err)
	}

	state := connect(carl)
	if got := googleBack(state, "again"); got != "refused" {
		t.Fatalf("a state used twice: %s", got)
	}
	var sealed []byte
	if err := e.admin.QueryRow(ctx, `SELECT refresh_token FROM crm.google_accounts WHERE user_id = $1`, carl).Scan(&sealed); err != nil || strings.Contains(string(sealed), "refresh-") {
		t.Fatalf("the token is kept encrypted: %v", err)
	}
	connect(dana)

	week := []map[string]any{}
	for d := 0; d < 7; d++ {
		week = append(week, map[string]any{"weekday": d, "from": "00:00", "until": "24:00"})
	}
	e.call(carl, orgA, "PUT", "/api/v1/closers/"+carl+"/hours", map[string]any{"days": week})
	_, before := e.call(bob, orgA, "GET", "/api/v1/teams/"+teamT+"/slots?days=2", nil)
	first := before["slots"].([]any)[0].(map[string]any)
	start, _ := time.Parse(time.RFC3339, first["starts_at"].(string))
	cal.mu.Lock()
	cal.busyOf["refresh-"+carl[:4]] = [][2]time.Time{{start, start.Add(time.Hour)}}
	cal.mu.Unlock()
	_, after := e.call(bob, orgA, "GET", "/api/v1/teams/"+teamT+"/slots?days=2", nil)
	if len(after["slots"].([]any)) >= len(before["slots"].([]any)) || after["slots"].([]any)[0].(map[string]any)["starts_at"] == first["starts_at"] {
		t.Fatal("a busy time on Google is still offered")
	}

	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Private", "phone": "512-555-0701"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET team_id = $2, assignee_id = $3 WHERE id = $1`, lead, teamT, bob); err != nil {
		t.Fatal(err)
	}
	slot := after["slots"].([]any)[0].(map[string]any)
	status, appt := e.call(bob, orgA, "POST", "/api/v1/appointments", map[string]any{"lead_id": lead, "closer_id": carl, "starts_at": slot["starts_at"]})
	if status != 200 {
		t.Fatalf("book: %d %v", status, appt)
	}
	events := cal.on("cal-refresh-" + carl[:4])
	if len(events) != 1 || strings.Contains(events[0], "Pat") || strings.Contains(events[0], "555") || !strings.Contains(events[0], "org="+orgA) || !strings.Contains(events[0], "lead="+lead) {
		t.Fatalf("the event: %v", events)
	}
	e.call(bob, orgA, "POST", "/api/v1/appointments/"+appt["id"].(string)+"/cancel", nil)
	if len(cal.on("cal-refresh-"+carl[:4])) != 0 {
		t.Fatal("a cancelled appointment stayed on the calendar")
	}

	// Handed on: carl leaves; his appointment and its event go to dana, though the lead is bob's, who booked it (CRM-09).
	slot = after["slots"].([]any)[1].(map[string]any)
	_, booked := e.call(bob, orgA, "POST", "/api/v1/appointments", map[string]any{"lead_id": lead, "closer_id": carl, "starts_at": slot["starts_at"]})
	// Two more of carl's clash with dana's time: one with her own appointment, one with a busy time on her Google Calendar. They wait.
	var clashes []string
	for i, busyOn := range []string{"appointment", "google"} {
		at := after["slots"].([]any)[2+i].(map[string]any)
		_, b := e.call(bob, orgA, "POST", "/api/v1/appointments", map[string]any{"lead_id": lead, "closer_id": carl, "starts_at": at["starts_at"]})
		clashes = append(clashes, b["id"].(string))
		s, _ := time.Parse(time.RFC3339, at["starts_at"].(string))
		if busyOn == "appointment" {
			if _, err := e.admin.Exec(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				orgA, lead, dana, bob, s.Add(10*time.Minute), s.Add(40*time.Minute)); err != nil {
				t.Fatal(err)
			}
		} else {
			cal.mu.Lock()
			cal.busyOf["refresh-"+dana[:4]] = [][2]time.Time{{s.Add(-5 * time.Minute), s.Add(5 * time.Minute)}}
			cal.mu.Unlock()
		}
	}
	gone := time.Now().Unix()
	e.rules.mu.Lock()
	e.rules.roster[orgA][2].SuspendedAt = &gone
	e.rules.mu.Unlock()
	if status, out := e.call(alice, orgA, "POST", "/api/v1/handon/"+carl, map[string]any{"to": dana}); status != 200 || out["appointments_waiting"] != float64(2) {
		t.Fatalf("hand on, with two appointments waiting: %d %v", status, out)
	}
	for _, id := range clashes {
		var c string
		if err := e.admin.QueryRow(ctx, `SELECT closer_id::text FROM crm.appointments WHERE id = $1`, id).Scan(&c); err != nil || c != carl {
			t.Fatalf("an appointment that clashes with dana's time moved to her: %s %v", c, err)
		}
	}
	if len(cal.on("cal-refresh-"+carl[:4])) != 2 || len(cal.on("cal-refresh-"+dana[:4])) != 1 {
		t.Fatalf("the event did not move: carl %v, dana %v", cal.on("cal-refresh-"+carl[:4]), cal.on("cal-refresh-"+dana[:4]))
	}
	var closer, holder string
	if err := e.admin.QueryRow(ctx, `SELECT a.closer_id::text, l.assignee_id::text FROM crm.appointments a JOIN crm.leads l ON l.id = a.lead_id WHERE a.id = $1`,
		booked["id"]).Scan(&closer, &holder); err != nil || closer != dana || holder != bob {
		t.Fatalf("the appointment should be dana's and the lead still bob's: closer %s, holder %s, %v", closer, holder, err)
	}
	var taskHolder string
	if err := e.admin.QueryRow(ctx, `SELECT t.assignee_id::text FROM crm.appointments a JOIN crm.tasks t ON t.id = a.task_id WHERE a.id = $1`, booked["id"]).Scan(&taskHolder); err != nil || taskHolder != dana {
		t.Fatalf("the appointment's task stayed with the closer who left: %s %v", taskHolder, err)
	}

	// D160: dana leaves before her work is handed on; the agency's events come off her calendar at once, the appointment stays hers
	// until someone hands it on. A suspended person is still a member and keeps theirs.
	e.rules.mu.Lock()
	saved := e.rules.roster[orgA]
	var kept []member
	for _, m := range saved {
		if m.UserID != dana {
			kept = append(kept, m)
		}
	}
	e.rules.roster[orgA] = kept
	e.rules.mu.Unlock()
	if err := e.s.removeLeaversEvents(ctx); err != nil {
		t.Fatal(err)
	}
	if len(cal.on("cal-refresh-"+dana[:4])) != 0 {
		t.Fatalf("the events stayed on the calendar of someone who left: %v", cal.on("cal-refresh-"+dana[:4]))
	}
	if err := e.admin.QueryRow(ctx, `SELECT closer_id::text FROM crm.appointments WHERE id = $1`, booked["id"]).Scan(&closer); err != nil || closer != dana {
		t.Fatalf("the appointment should wait with dana until handed on: %s %v", closer, err)
	}
	e.rules.mu.Lock()
	e.rules.roster[orgA] = saved
	e.rules.mu.Unlock()

	// CRM-34 review: connecting again with the same Google account keeps the calendar and its events; with another account the old
	// account's events come off its calendar, its access is revoked, and a new calendar is made, where the account can reach it.
	calendarOf := func(user string) (c string) {
		if err := e.admin.QueryRow(ctx, `SELECT calendar_id FROM crm.google_accounts WHERE user_id = $1`, user).Scan(&c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	connectWith(carl, carl[:4])
	if calendarOf(carl) != "cal-refresh-"+carl[:4] || len(cal.on("cal-refresh-"+carl[:4])) != 2 {
		t.Fatalf("the same account again: %s %v", calendarOf(carl), cal.on("cal-refresh-"+carl[:4]))
	}
	connectWith(carl, "other")
	if calendarOf(carl) != "cal-refresh-other" || len(cal.on("cal-refresh-"+carl[:4])) != 0 || len(cal.revoked) != 1 || cal.revoked[0] != "refresh-"+carl[:4] {
		t.Fatalf("another account: calendar %s, left on the old one %v, revoked %v", calendarOf(carl), cal.on("cal-refresh-"+carl[:4]), cal.revoked)
	}
	if len(cal.on("cal-refresh-other")) != 2 {
		t.Fatalf("carl's two coming appointments should be on his new calendar: %v", cal.on("cal-refresh-other"))
	}
	cal.revoked = nil

	// CRM-34 review: an appointment that goes with its lead (a lead deleted, also on a person's request), or is cancelled without the
	// calendar hearing of it, leaves no event behind: the sweep takes it off. A held one keeps its event.
	lead2 := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead2, "name": "Sam Spare", "phone": "512-555-0702"}), "applied")
	var appts [3]string
	for i := range appts {
		s0 := time.Now().Add(time.Duration(48+i) * time.Hour).Truncate(time.Hour)
		if err := e.admin.QueryRow(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
			orgA, map[bool]string{true: lead, false: lead2}[i == 0], carl, bob, s0, s0.Add(30*time.Minute)).Scan(&appts[i]); err != nil {
			t.Fatal(err)
		}
		e.s.addEvent(ctx, orgA, appts[i], carl, lead, s0, s0.Add(30*time.Minute))
	}
	if len(cal.on("cal-refresh-other")) != 5 {
		t.Fatalf("five events: %v", cal.on("cal-refresh-other"))
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.appointments SET status = 'done' WHERE id = $1`, appts[2]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.appointments SET status = 'cancelled' WHERE id = $1`, appts[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.leads WHERE id = $1`, lead); err != nil {
		t.Fatal(err)
	}
	// While Google does not answer, nothing is forgotten; the next sweep takes the events off.
	cal.mu.Lock()
	cal.failing = true
	cal.mu.Unlock()
	if err := e.s.removeLeaversEvents(ctx); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.google_events WHERE user_id = $1`, carl).Scan(&rows); err != nil || rows != 5 {
		t.Fatalf("events Google did not take off were forgotten: %d %v", rows, err)
	}
	cal.mu.Lock()
	cal.failing = false
	cal.mu.Unlock()
	if err := e.s.removeLeaversEvents(ctx); err != nil {
		t.Fatal(err)
	}
	if left := cal.on("cal-refresh-other"); len(left) != 1 {
		t.Fatalf("events of a deleted lead's or a cancelled appointment stayed on the calendar: %v", left)
	}
	var held int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.google_events WHERE appointment_id = $1`, appts[2]).Scan(&held); err != nil || held != 1 {
		t.Fatalf("a held appointment's event went: %d %v", held, err)
	}

	// CRM-34 review: while carl's account is being connected (the lock held), no event is put on his calendar; it waits.
	lockConn := e.admin
	if _, err := lockConn.Exec(ctx, `SELECT pg_advisory_lock(hashtextextended('google:' || $1::text, 0))`, carl); err != nil {
		t.Fatal(err)
	}
	waitAt := time.Now().Add(72 * time.Hour).Truncate(time.Hour)
	var waiting string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.appointments (org_id, lead_id, closer_id, booked_by, starts_at, ends_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id::text`,
		orgA, lead2, carl, bob, waitAt, waitAt.Add(30*time.Minute)).Scan(&waiting); err != nil {
		t.Fatal(err)
	}
	added := make(chan struct{})
	go func() {
		e.s.addEvent(ctx, orgA, waiting, carl, lead2, waitAt, waitAt.Add(30*time.Minute))
		close(added)
	}()
	select {
	case <-added:
		t.Fatal("an event was put on the calendar while the account was being connected")
	case <-time.After(300 * time.Millisecond):
	}
	if _, err := lockConn.Exec(ctx, `SELECT pg_advisory_unlock(hashtextextended('google:' || $1::text, 0))`, carl); err != nil {
		t.Fatal(err)
	}
	<-added
	if len(cal.on("cal-refresh-other")) != 2 {
		t.Fatalf("the waiting event: %v", cal.on("cal-refresh-other"))
	}

	// Disconnecting removes the events and revokes access.
	e.call(dana, "", "DELETE", "/api/v1/me/google", nil)
	if len(cal.on("cal-refresh-"+dana[:4])) != 0 || len(cal.revoked) != 1 {
		t.Fatalf("disconnect: %v %v", cal.on("cal-refresh-"+dana[:4]), cal.revoked)
	}
	if _, out := e.call(dana, "", "GET", "/api/v1/me/google", nil); out["connected"] != false {
		t.Fatalf("still connected: %v", out)
	}
}

// The real client's requests, against a stand-in Google server: only the two narrow permissions are asked for, tokens are swapped for
// access, and the calendar calls carry them.
func TestGoogleClientRequests(t *testing.T) {
	var seen []string
	google := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		seen = append(seen, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization")+" "+r.Form.Get("grant_type"))
		switch {
		case r.URL.Path == "/token":
			writeJSON(w, 200, map[string]any{"access_token": "at-1", "refresh_token": "rt-1", "expires_in": 3599})
		case r.URL.Path == "/freeBusy":
			writeJSON(w, 200, map[string]any{"calendars": map[string]any{"primary": map[string]any{"busy": []map[string]string{{"start": "2026-11-19T15:00:00Z", "end": "2026-11-19T16:00:00Z"}}}}})
		case r.URL.Path == "/calendars":
			writeJSON(w, 200, map[string]any{"id": "cw-cal"})
		case strings.HasSuffix(r.URL.Path, "/events"):
			writeJSON(w, 200, map[string]any{"id": "ev-1"})
		case r.URL.Path == "/calendars/cw-cal":
			writeJSON(w, 200, map[string]any{"id": "cw-cal"})
		case r.URL.Path == "/calendars/theirs":
			w.WriteHeader(http.StatusNotFound)
		case r.URL.Path == "/calendars/deleted":
			w.WriteHeader(http.StatusGone)
		case r.URL.Path == "/calendars/busy":
			w.WriteHeader(http.StatusForbidden) // too many requests, for a moment
		case r.URL.Path == "/revoke" && r.Form.Get("token") == "already":
			w.WriteHeader(http.StatusBadRequest)
		case r.URL.Path == "/revoke" && r.Form.Get("token") == "down":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer google.Close()
	g := newGoogleAPI("client", "secret", "https://api.callerwhale.test/api/v1/google/callback")
	g.tokenURL, g.apiBase, g.revokeURL = google.URL+"/token", google.URL, google.URL+"/revoke"
	auth, _ := url.Parse(g.authURL("st"))
	if scopes := auth.Query().Get("scope"); scopes != googleScopes || strings.Contains(scopes, "calendar.events ") || strings.Contains(scopes, "auth/calendar ") {
		t.Fatalf("scopes: %q", scopes)
	}
	ctx := context.Background()
	refresh, err := g.exchange(ctx, "code")
	if err != nil || refresh != "rt-1" {
		t.Fatalf("exchange: %q %v", refresh, err)
	}
	busy, err := g.busy(ctx, refresh, time.Now(), time.Now().Add(48*time.Hour))
	if err != nil || len(busy) != 1 {
		t.Fatalf("busy: %v %v", busy, err)
	}
	if cal, err := g.makeCalendar(ctx, refresh); err != nil || cal != "cw-cal" {
		t.Fatalf("calendar: %q %v", cal, err)
	}
	if ev, err := g.createEvent(ctx, refresh, "cw-cal", time.Now(), time.Now().Add(time.Hour), "Caller Whale appointment", "https://app/x"); err != nil || ev != "ev-1" {
		t.Fatalf("event: %q %v", ev, err)
	}
	if err := g.deleteEvent(ctx, refresh, "cw-cal", "ev-1"); err != nil {
		t.Fatal(err)
	}
	// CRM-34 review: only "not found" or "gone" says a calendar is not the account's; a passing refusal is an error. A token Google no
	// longer knows counts as revoked; a revoke Google did not do is an error.
	for cal, want := range map[string]bool{"cw-cal": true, "theirs": false, "deleted": false} {
		if has, err := g.hasCalendar(ctx, refresh, cal); err != nil || has != want {
			t.Fatalf("has calendar %s: %v %v", cal, has, err)
		}
	}
	if _, err := g.hasCalendar(ctx, refresh, "busy"); err == nil {
		t.Fatal("a passing 403 read as the calendar not being the account's")
	}
	if err := g.revoke(ctx, "already"); err != nil {
		t.Fatalf("an already revoked token: %v", err)
	}
	if err := g.revoke(ctx, "down"); err == nil {
		t.Fatal("a revoke Google did not do counted as done")
	}
	if !strings.Contains(strings.Join(seen, "\n"), "POST /freeBusy Bearer at-1") {
		t.Fatalf("requests: %v", seen)
	}
}
