package crm

// Google Calendar per person (migrations/0036_google_calendar.sql, D158-D160).
//
// Set up with GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL (this service's /api/v1/google/callback, as the gateway
// serves it), GOOGLE_TOKEN_KEY (32 random bytes in base64, to encrypt the stored tokens) and APP_URL (the CRM web app, for the link in
// events). Without them connecting answers that it is not set up, and nothing else changes.

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const googleScopes = "https://www.googleapis.com/auth/calendar.freebusy https://www.googleapis.com/auth/calendar.app.created"

// calendarAPI is what Caller Whale asks of Google; tests use a stand-in.
type calendarAPI interface {
	authURL(state string) string
	exchange(ctx context.Context, code string) (refresh string, err error)
	busy(ctx context.Context, refresh string, from, to time.Time) ([][2]time.Time, error)
	makeCalendar(ctx context.Context, refresh string) (string, error)
	// hasCalendar says whether this account can use the calendar: false when it belongs to another Google account or was deleted.
	hasCalendar(ctx context.Context, refresh, calendar string) (bool, error)
	createEvent(ctx context.Context, refresh, calendar string, start, end time.Time, summary, link string) (string, error)
	deleteEvent(ctx context.Context, refresh, calendar, event string) error
	revoke(ctx context.Context, refresh string) error
}

type googleAPI struct {
	clientID, secret, redirect             string
	authBase, tokenURL, apiBase, revokeURL string
	http                                   *http.Client
	mu                                     sync.Mutex
	access                                 map[string]accessToken // refresh token -> access token
}

type accessToken struct {
	token   string
	expires time.Time
}

func newGoogleAPI(clientID, secret, redirect string) *googleAPI {
	return &googleAPI{clientID: clientID, secret: secret, redirect: redirect, authBase: "https://accounts.google.com/o/oauth2/v2/auth",
		tokenURL: "https://oauth2.googleapis.com/token", apiBase: "https://www.googleapis.com/calendar/v3", revokeURL: "https://oauth2.googleapis.com/revoke",
		http: &http.Client{Timeout: 10 * time.Second}, access: map[string]accessToken{}}
}

func (g *googleAPI) authURL(state string) string {
	v := url.Values{"client_id": {g.clientID}, "redirect_uri": {g.redirect}, "response_type": {"code"}, "scope": {googleScopes},
		"access_type": {"offline"}, "prompt": {"consent"}, "include_granted_scopes": {"false"}, "state": {state}}
	return g.authBase + "?" + v.Encode()
}

func (g *googleAPI) token(ctx context.Context, form url.Values) (map[string]any, error) {
	form.Set("client_id", g.clientID)
	form.Set("client_secret", g.secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := g.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var out map[string]any
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK || json.Unmarshal(data, &out) != nil {
		return nil, fmt.Errorf("google token: status %d", res.StatusCode)
	}
	return out, nil
}

func (g *googleAPI) exchange(ctx context.Context, code string) (string, error) {
	out, err := g.token(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {g.redirect}})
	if err != nil {
		return "", err
	}
	refresh, _ := out["refresh_token"].(string)
	if refresh == "" {
		return "", errors.New("google gave no refresh token")
	}
	if at, _ := out["access_token"].(string); at != "" {
		g.mu.Lock()
		g.access[refresh] = accessToken{at, time.Now().Add(50 * time.Minute)}
		g.mu.Unlock()
	}
	return refresh, nil
}

func (g *googleAPI) bearer(ctx context.Context, refresh string) (string, error) {
	g.mu.Lock()
	t, ok := g.access[refresh]
	g.mu.Unlock()
	if ok && time.Now().Before(t.expires) {
		return t.token, nil
	}
	out, err := g.token(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}})
	if err != nil {
		return "", err
	}
	at, _ := out["access_token"].(string)
	if at == "" {
		return "", errors.New("google gave no access token")
	}
	g.mu.Lock()
	g.access[refresh] = accessToken{at, time.Now().Add(50 * time.Minute)}
	g.mu.Unlock()
	return at, nil
}

func (g *googleAPI) call(ctx context.Context, refresh, method, path string, body, into any) error {
	at, err := g.bearer(ctx, refresh)
	if err != nil {
		return err
	}
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, g.apiBase+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+at)
	req.Header.Set("Content-Type", "application/json")
	res, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if method == http.MethodDelete && (res.StatusCode == http.StatusGone || res.StatusCode == http.StatusNotFound) {
		return nil // already gone
	}
	if res.StatusCode >= 300 {
		return &googleStatus{fmt.Sprintf("google %s %s", method, path), res.StatusCode}
	}
	if into != nil {
		return json.Unmarshal(data, into)
	}
	return nil
}

func (g *googleAPI) busy(ctx context.Context, refresh string, from, to time.Time) ([][2]time.Time, error) {
	var out struct {
		Calendars map[string]struct {
			Busy []struct {
				Start time.Time `json:"start"`
				End   time.Time `json:"end"`
			} `json:"busy"`
		} `json:"calendars"`
	}
	if err := g.call(ctx, refresh, http.MethodPost, "/freeBusy", map[string]any{"timeMin": from.UTC().Format(time.RFC3339), "timeMax": to.UTC().Format(time.RFC3339),
		"items": []map[string]string{{"id": "primary"}}}, &out); err != nil {
		return nil, err
	}
	var busy [][2]time.Time
	for _, b := range out.Calendars["primary"].Busy {
		busy = append(busy, [2]time.Time{b.Start, b.End})
	}
	return busy, nil
}

func (g *googleAPI) makeCalendar(ctx context.Context, refresh string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := g.call(ctx, refresh, http.MethodPost, "/calendars", map[string]any{"summary": "Caller Whale", "description": "Appointments booked in Caller Whale."}, &out)
	return out.ID, err
}

// googleStatus is an answer from Google that was not a success, with its status.
type googleStatus struct {
	what string
	code int
}

func (e *googleStatus) Error() string { return fmt.Sprintf("%s: status %d", e.what, e.code) }

func (g *googleAPI) hasCalendar(ctx context.Context, refresh, calendar string) (bool, error) {
	err := g.call(ctx, refresh, http.MethodGet, "/calendars/"+url.PathEscape(calendar), nil, nil)
	var status *googleStatus
	// Only "not found" or "gone" says the calendar is not this account's: Google answers a calendar of another account with 404. Any
	// other failure, a 403 for too many requests too, is an error, so a passing problem never replaces a calendar that works.
	if errors.As(err, &status) && (status.code == http.StatusNotFound || status.code == http.StatusGone) {
		return false, nil
	}
	return err == nil, err
}

func (g *googleAPI) createEvent(ctx context.Context, refresh, calendar string, start, end time.Time, summary, link string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := g.call(ctx, refresh, http.MethodPost, "/calendars/"+url.PathEscape(calendar)+"/events", map[string]any{"summary": summary,
		"description": "Open in Caller Whale: " + link, "start": map[string]string{"dateTime": start.UTC().Format(time.RFC3339)},
		"end": map[string]string{"dateTime": end.UTC().Format(time.RFC3339)}, "source": map[string]string{"title": "Caller Whale", "url": link}}, &out)
	return out.ID, err
}

func (g *googleAPI) deleteEvent(ctx context.Context, refresh, calendar, event string) error {
	return g.call(ctx, refresh, http.MethodDelete, "/calendars/"+url.PathEscape(calendar)+"/events/"+url.PathEscape(event), nil, nil)
}

func (g *googleAPI) revoke(ctx context.Context, refresh string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.revokeURL, strings.NewReader(url.Values{"token": {refresh}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := g.http.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	// 400 is Google's answer for a token that is no longer valid: already revoked, or never good, so nothing is left to revoke.
	if res.StatusCode >= 300 && res.StatusCode != http.StatusBadRequest {
		return &googleStatus{"google revoke", res.StatusCode}
	}
	return nil
}

// ---- stored tokens, encrypted ----

func sealToken(key []byte, plain string) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, []byte(plain), nil), nil
}

func openToken(key, sealed []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(sealed) < gcm.NonceSize() {
		return "", errors.New("sealed token too short")
	}
	plain, err := gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], nil)
	return string(plain), err
}

func parseTokenKey(text string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil || len(key) != 32 {
		return nil, errors.New("GOOGLE_TOKEN_KEY must be 32 random bytes in base64")
	}
	return key, nil
}

type googleAccount struct {
	refresh, calendar string
}

// account is a person's Google connection; nil when they have none.
func (s *server) googleAccount(ctx context.Context, user string) (*googleAccount, error) {
	if s.calendar == nil {
		return nil, nil
	}
	var sealed []byte
	var cal string
	err := s.st.db.QueryRow(ctx, `SELECT refresh_token, calendar_id FROM google_accounts WHERE user_id = $1`, user).Scan(&sealed, &cal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	refresh, err := openToken(s.cfg.googleKey, sealed)
	if err != nil {
		return nil, err
	}
	return &googleAccount{refresh: refresh, calendar: cal}, nil
}

// ---- connecting ----

func (s *server) googleRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/me/google/connect", s.user(s.googleConnect))
	mux.Handle("GET /api/v1/me/google", s.user(s.googleStatus))
	mux.Handle("DELETE /api/v1/me/google", s.user(s.googleDisconnect))
	mux.Handle("POST /api/v1/me/google/finish", s.user(s.googleFinish))
	mux.HandleFunc("GET /api/v1/google/callback", s.googleCallback)
}

func (s *server) googleOff() error {
	return &apiError{http.StatusServiceUnavailable, "google_off", "Google Calendar is not set up for Caller Whale yet."}
}

// googleConnect is POST /api/v1/me/google/connect: the address of Google's consent page for this person.
func (s *server) googleConnect(q *req) error {
	if s.calendar == nil {
		return s.googleOff()
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	state := hex.EncodeToString(b)
	if _, err := s.st.db.Exec(q.r.Context(), `INSERT INTO google_states (state, user_id, expires_at) VALUES ($1, $2, now() + interval '10 minutes')`, state, q.c.Sub); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"url": s.calendar.authURL(state)})
	return nil
}

// googleCallback is where Google sends the person back. The state, made a moment ago and usable once, says whose connecting it is;
// Google's answer is kept with it, and the browser goes on to the app with a one-use token. The connecting is finished there, by the
// person signed in, with that token (googleFinish): so a consent link made for one CRM account and opened by someone else is never
// finished for either of them (CRM-34 review).
func (s *server) googleCallback(w http.ResponseWriter, r *http.Request) {
	back := func(query string) { http.Redirect(w, r, s.cfg.appURL+"/?"+query, http.StatusFound) }
	if s.calendar == nil {
		back("google=off")
		return
	}
	code := r.URL.Query().Get("code")
	sealed, err := sealToken(s.cfg.googleKey, code)
	if code == "" || err != nil {
		back("google=refused")
		return
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	token := hex.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))
	tag, err := s.st.db.Exec(r.Context(), `UPDATE google_states SET code = $2, finish_hash = $3, expires_at = now() + interval '10 minutes'
		WHERE state = $1 AND code IS NULL AND expires_at > now()`, r.URL.Query().Get("state"), sealed, hash[:])
	if err != nil || tag.RowsAffected() != 1 {
		back("google=refused")
		return
	}
	back("google=finish&token=" + token)
}

// googleFinish is POST /api/v1/me/google/finish {token}: the app, signed in as the person, finishes the connecting Google sent their
// browser back from. Only the person who started it can, and only with the token their browser was given.
func (s *server) googleFinish(q *req) error {
	if s.calendar == nil {
		return s.googleOff()
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	hash := sha256.Sum256([]byte(body.Token))
	var sealed []byte
	err := s.st.db.QueryRow(ctx, `DELETE FROM google_states WHERE finish_hash = $1 AND user_id = $2 AND expires_at > now() RETURNING code`,
		hash[:], q.c.Sub).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return &apiError{http.StatusNotFound, "google_not_yours", "This Google connection was not started from your account, or it has expired. Connect again from your settings."}
	}
	if err != nil {
		return err
	}
	code, err := openToken(s.cfg.googleKey, sealed)
	if err != nil {
		return err
	}
	refresh, err := s.calendar.exchange(ctx, code)
	if err != nil {
		log.Printf("WARN google connect: %v", err)
		// 503, not 502: Cloudflare puts its own page in place of a 502, and the browser never sees these words.
		return &apiError{http.StatusServiceUnavailable, "google_failed", "Google did not finish the connection. Try again."}
	}
	if err := s.connectGoogle(ctx, q.c.Sub, refresh); err != nil {
		log.Printf("WARN google connect: %v", err)
		return &apiError{http.StatusServiceUnavailable, "google_failed", "Google did not finish the connection. Try again."}
	}
	s.putBackEvents(ctx, q.c.Sub)
	writeJSON(q.w, 200, map[string]any{"connected": true})
	return nil
}

// connectGoogle stores the person's Google account. While it runs, no event is put on their calendar (googleLock), so none goes to
// an account that is being replaced.
func (s *server) connectGoogle(ctx context.Context, user, refresh string) error {
	unlock, err := s.googleLock(ctx, user)
	if err != nil {
		return err
	}
	defer unlock()
	// Connecting again keeps the Caller Whale calendar when this Google account can still use it. Another Google account (or a
	// calendar the person deleted) gets a new one: the old account's events come off its calendar, its access is revoked, and the
	// appointments that were on it go onto the new one. Each step stops the connecting on a failure while the old account is still
	// stored, so connecting once more picks up where it stopped (CRM-34 review).
	var cal string
	old, err := s.googleAccount(ctx, user)
	if err != nil {
		return fmt.Errorf("the account before: %w", err)
	}
	if old != nil {
		same, err := s.calendar.hasCalendar(ctx, refresh, old.calendar)
		if err != nil {
			return fmt.Errorf("google calendar: %w", err)
		}
		if same {
			cal = old.calendar
		} else {
			if err := s.removeEvents(ctx, `user_id = $1`, user); err != nil {
				return fmt.Errorf("the old account's events: %w", err)
			}
		}
	}
	if cal == "" {
		if cal, err = s.calendar.makeCalendar(ctx, refresh); err != nil {
			return fmt.Errorf("google calendar: %w", err)
		}
	}
	if old != nil && old.refresh != refresh && cal != old.calendar {
		if err := s.calendar.revoke(ctx, old.refresh); err != nil {
			return fmt.Errorf("revoking the account before: %w", err)
		}
	}
	sealed, err := sealToken(s.cfg.googleKey, refresh)
	if err == nil {
		_, err = s.st.db.Exec(ctx, `INSERT INTO google_accounts (user_id, refresh_token, calendar_id) VALUES ($1, $2, $3)
			ON CONFLICT (user_id) DO UPDATE SET refresh_token = EXCLUDED.refresh_token, calendar_id = EXCLUDED.calendar_id, connected_at = now()`, user, sealed, cal)
	}
	if err != nil {
		return fmt.Errorf("google store: %w", err)
	}
	return nil
}

// googleLock holds, until the returned func is called, a lock on the person's Google account: putting an event on their calendar
// and connecting another account take it, so an event read for the old account is never saved after that account's events were
// removed (CRM-34 review).
func (s *server) googleLock(ctx context.Context, user string) (func(), error) {
	conn, err := s.st.db.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtextextended('google:' || $1::text, 0))`, user); err != nil {
		conn.Release()
		return nil, err
	}
	return func() {
		if _, err := conn.Exec(context.Background(), `SELECT pg_advisory_unlock(hashtextextended('google:' || $1::text, 0))`, user); err != nil {
			conn.Conn().Close(context.Background()) // a lock that cannot be let go goes with its connection
		}
		conn.Release()
	}, nil
}

func (s *server) googleStatus(q *req) error {
	var at *time.Time
	err := s.st.db.QueryRow(q.r.Context(), `SELECT connected_at FROM google_accounts WHERE user_id = $1`, q.c.Sub).Scan(&at)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"set_up": s.calendar != nil, "connected": at != nil, "connected_at": at})
	return nil
}

// googleDisconnect is DELETE /api/v1/me/google: the person's coming appointments leave their calendar, Google's access is revoked and
// the token forgotten.
func (s *server) googleDisconnect(q *req) error {
	ctx := q.r.Context()
	acct, err := s.googleAccount(ctx, q.c.Sub)
	if err != nil || acct == nil {
		if err == nil {
			writeJSON(q.w, 200, map[string]any{"connected": false})
		}
		return err
	}
	if err := s.removeEvents(ctx, `user_id = $1`, q.c.Sub); err != nil {
		log.Printf("WARN google disconnect: %v", err)
	}
	_ = s.calendar.revoke(ctx, acct.refresh)
	if _, err := s.st.db.Exec(ctx, `DELETE FROM google_accounts WHERE user_id = $1`, q.c.Sub); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"connected": false})
	return nil
}

// ---- busy times and events ----

// googleBusy is each connected closer's busy times; a closer whose Google cannot be read is shown as free there (and it is logged).
func (s *server) googleBusy(ctx context.Context, closers []string, from, to time.Time) map[string][][2]time.Time {
	out := map[string][][2]time.Time{}
	for _, c := range closers {
		acct, err := s.googleAccount(ctx, c)
		if err != nil || acct == nil {
			continue
		}
		busy, err := s.calendar.busy(ctx, acct.refresh, from, to)
		if err != nil {
			log.Printf("WARN google busy times of %s: %v", c, err)
			continue
		}
		out[c] = busy
	}
	return out
}

// removeEvents takes events off the calendars they are on and forgets them: those of a person, or of some appointments. An event is
// forgotten once Google has taken it off (or the person has no Google account any more); one Google could not take off is kept, so the
// next sweep tries again, and the error is returned (CRM-34 review).
func (s *server) removeEvents(ctx context.Context, where string, args ...any) error {
	if s.calendar == nil {
		return nil
	}
	rows, err := s.st.db.Query(ctx, `SELECT appointment_id::text, user_id::text, event_id FROM google_events WHERE `+where, args...)
	if err != nil {
		return err
	}
	type ev struct{ appointment, user, event string }
	var evs []ev
	for rows.Next() {
		var e ev
		if err := rows.Scan(&e.appointment, &e.user, &e.event); err != nil {
			rows.Close()
			return err
		}
		evs = append(evs, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	var failed error
	for _, e := range evs {
		acct, err := s.googleAccount(ctx, e.user)
		if err != nil {
			failed = err
			continue
		}
		if acct != nil {
			if err := s.calendar.deleteEvent(ctx, acct.refresh, acct.calendar, e.event); err != nil {
				log.Printf("WARN google event %s: %v", e.event, err)
				failed = err
				continue
			}
		}
		if _, err := s.st.db.Exec(ctx, `DELETE FROM google_events WHERE appointment_id = $1 AND event_id = $2`, e.appointment, e.event); err != nil {
			failed = err
		}
	}
	return failed
}

// putBackEvents puts on the person's calendar their coming booked appointments that have no event yet: after connecting (again, or
// another account), whatever was booked before is on it. Each agency's appointments are read inside it, under its row security.
func (s *server) putBackEvents(ctx context.Context, user string) {
	if s.rules == nil {
		return
	}
	ppl, err := s.rules.people(ctx, user)
	if err != nil {
		log.Printf("WARN google events back for %s: %v", user, err)
		return
	}
	for _, w := range ppl.Workspaces {
		tx, err := s.st.begin(ctx, scope{orgID: w.OrgID})
		if err != nil {
			log.Printf("WARN google events back in %s: %v", w.OrgID, err)
			continue
		}
		rows, err := tx.Query(ctx, `SELECT a.id::text, a.lead_id::text, a.starts_at, a.ends_at FROM appointments a
			WHERE a.closer_id = $1 AND a.status = 'booked' AND a.ends_at > now()
			AND NOT EXISTS (SELECT 1 FROM google_events g WHERE g.appointment_id = a.id)`, user)
		var back []movedAppointment
		if err == nil {
			back, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (movedAppointment, error) {
				m := movedAppointment{closer: user}
				return m, r.Scan(&m.id, &m.lead, &m.start, &m.end)
			})
		}
		tx.Rollback(ctx)
		if err != nil {
			log.Printf("WARN google events back in %s: %v", w.OrgID, err)
			continue
		}
		for _, m := range back {
			s.addEvent(ctx, w.OrgID, m.id, m.closer, m.lead, m.start, m.end)
		}
	}
}

// addEvent puts an appointment on its closer's Caller Whale calendar: the time and a link to the lead in the agency, nothing more (D159).
func (s *server) addEvent(ctx context.Context, org, appointment, closer, lead string, start, end time.Time) {
	if s.calendar == nil {
		return
	}
	unlock, err := s.googleLock(ctx, closer)
	if err != nil {
		log.Printf("WARN google event for appointment %s: %v", appointment, err)
		return
	}
	defer unlock()
	acct, err := s.googleAccount(ctx, closer)
	if err != nil || acct == nil {
		return
	}
	link := s.cfg.appURL + "/?org=" + url.QueryEscape(org) + "&lead=" + url.QueryEscape(lead)
	id, err := s.calendar.createEvent(ctx, acct.refresh, acct.calendar, start, end, "Caller Whale appointment", link)
	if err != nil {
		log.Printf("WARN google event for appointment %s: %v", appointment, err)
		return
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO google_events (appointment_id, org_id, user_id, event_id) VALUES ($1, $2, $3, $4)
		ON CONFLICT (appointment_id) DO UPDATE SET user_id = EXCLUDED.user_id, event_id = EXCLUDED.event_id`, appointment, org, closer, id); err != nil {
		log.Printf("WARN google event for appointment %s: %v", appointment, err)
	}
}

// removeLeaversEvents takes off the Google Calendar the events of appointments that are gone (removeStaleEvents), and an agency's events
// off the calendar of someone who left it (D160), without waiting for their work
// to be handed on; their appointments stay theirs until it is, and go onto the new closer's calendar then. A suspended person is still
// a member and keeps them. An agency whose members cannot be read is left alone, so a failure never removes anything.
func (s *server) removeLeaversEvents(ctx context.Context) error {
	if s.calendar == nil || s.rules == nil {
		return nil
	}
	rows, err := s.st.db.Query(ctx, `SELECT DISTINCT org_id::text, user_id::text FROM google_events`)
	if err != nil {
		return err
	}
	byOrg := map[string][]string{}
	for rows.Next() {
		var org, user string
		if err := rows.Scan(&org, &user); err != nil {
			rows.Close()
			return err
		}
		byOrg[org] = append(byOrg[org], user)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for org := range byOrg {
		if err := s.removeStaleEvents(ctx, org); err != nil {
			log.Printf("WARN google events of gone appointments in %s: %v", org, err)
		}
	}
	for org, users := range byOrg {
		members, err := s.rules.members(ctx, org)
		if err != nil || len(members) == 0 {
			continue
		}
		in := map[string]bool{}
		for _, m := range members {
			if len(m.Roles) > 0 { // no roles left: gone, as for handing on
				in[m.UserID] = true
			}
		}
		for _, user := range users {
			if !in[user] {
				if err := s.removeEvents(ctx, `org_id = $1 AND user_id = $2`, org, user); err != nil {
					log.Printf("WARN google events of someone who left %s: %v", org, err) // kept, and tried again next time
				}
			}
		}
	}
	return nil
}

// removeStaleEvents takes off the calendars the events of an agency's appointments that are gone or cancelled (a held one keeps its event): an appointment
// goes with its lead (a lead deleted, also on a person's request), and that left its event on the closer's calendar for good (CRM-34
// review). The appointments are read inside the agency, under its row security.
func (s *server) removeStaleEvents(ctx context.Context, org string) error {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT g.appointment_id::text FROM google_events g WHERE g.org_id = $1
		AND NOT EXISTS (SELECT 1 FROM appointments a WHERE a.id = g.appointment_id AND a.status <> 'cancelled')`, org)
	if err != nil {
		return err
	}
	stale, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	tx.Rollback(ctx)
	if len(stale) == 0 {
		return nil
	}
	return s.removeEvents(ctx, `appointment_id = ANY($1::uuid[])`, stale)
}

// moveAppointments puts handed-on appointments on their new closer's calendar (D160): off the old one, onto the new one's if connected.
func (s *server) moveAppointments(ctx context.Context, org string, moved []movedAppointment) {
	if s.calendar == nil || len(moved) == 0 {
		return
	}
	ids := make([]string, len(moved))
	for i, m := range moved {
		ids[i] = m.id
	}
	if err := s.removeEvents(ctx, `appointment_id = ANY($1::uuid[])`, ids); err != nil {
		log.Printf("WARN google events of handed-on appointments: %v", err)
	}
	for _, m := range moved {
		if m.closer != "" {
			s.addEvent(ctx, org, m.id, m.closer, m.lead, m.start, m.end)
		}
	}
}

type movedAppointment struct {
	id, closer, lead string
	start, end       time.Time
}
