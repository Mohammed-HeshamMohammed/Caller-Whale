package main

// The notification list inside the app (build step 14, CRM-03).
//
// Other services tell a person something with POST /v1/notices (their NOTIFY_TOKEN_<CALLER> token, private network only). People read their
// list through the gateway at /api/v1/notifications, signed in. There are four categories (D40):
//
//   - work: something in an agency, stored with that agency's id;
//   - other_agencies: the same notices seen from anywhere else (another agency's workspace, or Personal). They say only that something
//     happened there, with no details and no link (D39). This category is not stored; it is how "work" reads from outside;
//   - personal: personal chats;
//   - account: invitations, sign-ins, role changes, suspension and removal. It cannot be switched off.
//
// Many of the same kind at once are one line ("40 leads were assigned to you", D198): a notice of the same kind, group and agency
// that is still unread and was added in the last 10 minutes is counted up instead of added again. Notices go after 90 days, read or
// not (D197); what they point to is never touched.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"callerwhale/authverify"
	"github.com/jackc/pgx/v5"
)

const (
	noticePerMinute     = 600 // notice requests a minute from one service; each may name up to maxNoticeRecipients people
	maxNoticeRecipients = 1000
	groupWindow         = 10 * time.Minute
	keepNotices         = 90 * 24 * time.Hour
	pageSize            = 50
	orgHeader           = "x-callerwhale-org"
)

// categories in the order screens show them; "account" is always on.
var categories = []string{"work", "other_agencies", "personal", "account"}

var (
	idPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	kindPattern = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,39}$`)
	// A link is a place inside the app, like "work/handoffs" or "leads/123?tab=notes": never an address on another site.
	linkPattern = regexp.MustCompile(`^[A-Za-z0-9/_.?=&%-]{0,300}$`)
)

type noticeRequest struct {
	UserIDs  []string `json:"user_ids"`
	Category string   `json:"category"`
	OrgID    string   `json:"org_id"`
	Kind     string   `json:"kind"`
	Group    string   `json:"group"`
	Text     string   `json:"text"`
	TextMany string   `json:"text_many"`
	Link     string   `json:"link"`
	LinkMany string   `json:"link_many"`
}

func (n *noticeRequest) check() string {
	if len(n.UserIDs) == 0 || len(n.UserIDs) > maxNoticeRecipients {
		return "Name 1 to 1000 people in user_ids."
	}
	for _, id := range n.UserIDs {
		if !idPattern.MatchString(id) {
			return "A user id is not valid."
		}
	}
	switch n.Category {
	case "work":
		if !idPattern.MatchString(n.OrgID) {
			return "A work notice needs the agency's org_id."
		}
	case "personal", "account":
		if n.OrgID != "" {
			return "Only a work notice carries an org_id."
		}
	default:
		return "category is work, personal or account."
	}
	if !kindPattern.MatchString(n.Kind) {
		return "kind is a short lower-case name, like lead.assigned."
	}
	if len(n.Group) > 100 {
		return "group is at most 100 characters."
	}
	n.Text, n.TextMany = strings.TrimSpace(n.Text), strings.TrimSpace(n.TextMany)
	if n.Text == "" || len(n.Text) > 300 || len(n.TextMany) > 300 {
		return "text is 1 to 300 characters, and text_many at most 300."
	}
	if n.TextMany != "" && !strings.Contains(n.TextMany, "{n}") {
		return "text_many says how many with {n}, like \"{n} leads were assigned to you\"."
	}
	if !linkPattern.MatchString(n.Link) || !linkPattern.MatchString(n.LinkMany) || strings.HasPrefix(n.Link, "//") || strings.HasPrefix(n.LinkMany, "//") {
		return "A link is a place inside the app, like work/handoffs."
	}
	return ""
}

// notice answers POST /v1/notices: another service tells people something.
func (s *Server) notice(w http.ResponseWriter, r *http.Request) {
	caller, ok := s.caller(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Not allowed."})
		return
	}
	if s.queue == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "The notification list needs its database (DATABASE_URL).", "code": "notifications_off"})
		return
	}
	if !s.allowUpTo("notice:"+caller, noticePerMinute) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Too many notices this minute."})
		return
	}
	var n noticeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&n); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "The body is not valid JSON."})
		return
	}
	if problem := n.check(); problem != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": problem})
		return
	}
	saved, grouped, err := s.queue.addNotice(r.Context(), caller, n, s.deliveryChannels())
	if err != nil {
		log.Printf("ERROR notice from %s: %v", caller, err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "The notice could not be saved."})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "added": saved, "grouped": grouped})
}

// addNotice adds the notice for each person, or counts up the same unread notice of the last 10 minutes. A new notice is also queued
// for each of channels that the person has on for its category (unless they switched the category off in the app), and everyone it
// reached gets a live prompt, so an open app shows it at once (CRM-39).
func (q *queue) addNotice(ctx context.Context, caller string, n noticeRequest, channels []string) (added, grouped int, err error) {
	people := uniq(n.UserIDs)
	var org *string
	if n.OrgID != "" {
		org = &n.OrgID
	}
	if channels == nil {
		channels = []string{}
	}
	var sending int
	err = q.db.QueryRow(ctx, `WITH bumped AS (
			UPDATE notices SET count = count + 1, updated_at = now(), text_one = $6, text_many = $7, link = $8, link_many = $9
			WHERE user_id = ANY ($1) AND kind = $4 AND grp = $5 AND org_id IS NOT DISTINCT FROM $3 AND read_at IS NULL
				AND updated_at > now() - make_interval(secs => $11)
			RETURNING user_id),
		made AS (
			INSERT INTO notices (user_id, category, org_id, kind, grp, text_one, text_many, link, link_many, caller)
			SELECT u, $2, $3, $4, $5, $6, $7, $8, $9, $10 FROM unnest($1::text[]) AS u WHERE u NOT IN (SELECT user_id FROM bumped)
			RETURNING id, user_id),
		queued AS (
			INSERT INTO deliveries (notice_id, user_id, channel)
			SELECT m.id, m.user_id, c FROM made m CROSS JOIN unnest($12::text[]) AS c
			WHERE NOT EXISTS (SELECT 1 FROM notice_settings ns WHERE ns.user_id = m.user_id AND $2 = ANY (ns.off))
				AND coalesce((SELECT cs.is_on FROM channel_settings cs WHERE cs.user_id = m.user_id AND cs.channel = c AND cs.category = $2),
					channel_default(c, $2))
			RETURNING 1),
		live AS (
			INSERT INTO outbox (method, payload, partition)
			SELECT 'broadcast', jsonb_build_object('channels', jsonb_build_array($13 || u), 'data', jsonb_build_object('type', 'notice', 'category', $2::text)),
				((hashtext(u) % $14) + $14) % $14
			FROM (SELECT user_id AS u FROM made UNION SELECT user_id FROM bumped) AS reached
			RETURNING 1)
		SELECT (SELECT count(*) FROM made), (SELECT count(DISTINCT user_id) FROM bumped), (SELECT count(*) FROM queued)`,
		people, n.Category, org, n.Kind, n.Group, n.Text, n.TextMany, n.Link, n.LinkMany, caller, groupWindow.Seconds(),
		channels, liveChannel, livePartitions).Scan(&added, &grouped, &sending)
	if err == nil && sending > 0 {
		select {
		case q.outWake <- struct{}{}:
		default:
		}
	}
	return added, grouped, err
}

func uniq(list []string) []string {
	seen := map[string]bool{}
	out := list[:0:0]
	for _, v := range list {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// person is a signed-in request to /api/v1/notifications: who it is and which agency's workspace they are in ("" for Personal).
type person struct {
	id, org string
}

// signedIn checks the token with auth's public keys and answers the request itself when it cannot go on.
func (s *Server) signedIn(w http.ResponseWriter, r *http.Request) (person, bool) {
	s.listCORS(w, r)
	if s.keys == nil || s.queue == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "The notification list is not open yet.", "code": "notifications_off"})
		return person{}, false
	}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	c, err := s.keys.Verify(strings.TrimSpace(token), s.now())
	if err != nil || !idPattern.MatchString(c.Sub) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Sign in again.", "code": "unauthorized"})
		return person{}, false
	}
	org := strings.TrimSpace(r.Header.Get(orgHeader))
	if org != "" && !idPattern.MatchString(org) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "The workspace (x-callerwhale-org) is not valid."})
		return person{}, false
	}
	return person{id: c.Sub, org: org}, true
}

// listCORS lets the app's pages (CORS_ORIGINS) read the notification list.
func (s *Server) listCORS(w http.ResponseWriter, r *http.Request) {
	if origin := r.Header.Get("Origin"); origin != "" && s.listOrigins[origin] {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Vary", "Origin")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		h.Set("Access-Control-Allow-Headers", "authorization, content-type, "+orgHeader)
		h.Set("Access-Control-Max-Age", "600")
	}
}

func (s *Server) listPreflight(w http.ResponseWriter, r *http.Request) {
	s.listCORS(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// shownAs is the SQL for the category a notice shows under for this person in this workspace ($2): an agency's work seen from
// anywhere else is "other_agencies".
const shownAs = `CASE WHEN category = 'work' AND org_id IS DISTINCT FROM nullif($2, '') THEN 'other_agencies' ELSE category END`

// offFor is the categories this person switched off.
func (q *queue) offFor(ctx context.Context, tx pgx.Tx, user string) ([]string, error) {
	off := []string{}
	err := tx.QueryRow(ctx, `SELECT off FROM notice_settings WHERE user_id = $1`, user).Scan(&off)
	if errors.Is(err, pgx.ErrNoRows) {
		return []string{}, nil
	}
	return off, err
}

// listNotices answers GET /api/v1/notifications?tab=unread|read&category=...&before=<cursor>: one page, newest first, and the unread
// count of each category that is on.
func (s *Server) listNotices(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	tab := query.Get("tab")
	if tab == "" {
		tab = "unread"
	}
	if tab != "unread" && tab != "read" && tab != "all" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "tab is unread, read or all."})
		return
	}
	category := query.Get("category")
	if category != "" && !isCategory(category) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "category is work, other_agencies, personal or account."})
		return
	}
	// The cursor is the last notice of the page before: "<unix micro>.<id>".
	var beforeAt, beforeID *int64 // nil: the first page
	if before := query.Get("before"); before != "" {
		at, id, found := strings.Cut(before, ".")
		a, err1 := strconv.ParseInt(at, 10, 64)
		b, err2 := strconv.ParseInt(id, 10, 64)
		if !found || err1 != nil || err2 != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "before is the next value of an earlier page."})
			return
		}
		beforeAt, beforeID = &a, &b
	}
	ctx := r.Context()
	tx, err := s.queue.db.Begin(ctx)
	if err != nil {
		s.failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	off, err := s.queue.offFor(ctx, tx, p.id)
	if err != nil {
		s.failed(w, err)
		return
	}
	rows, err := tx.Query(ctx, `SELECT id, shown, org_id, kind, text_one, text_many, link, link_many, count, created_at, updated_at, read_at IS NOT NULL
		FROM (SELECT *, `+shownAs+` AS shown FROM notices WHERE user_id = $1) n
		WHERE shown <> ALL ($3) AND ($4 = '' OR shown = $4)
			AND ($5 = 'all' OR ($5 = 'read') = (read_at IS NOT NULL))
			AND ($6::bigint IS NULL OR (updated_at, id) < (timestamptz 'epoch' + $6::bigint * interval '1 microsecond', $7::bigint))
		ORDER BY updated_at DESC, id DESC LIMIT $8`,
		p.id, p.org, off, category, tab, beforeAt, beforeID, pageSize+1)
	if err != nil {
		s.failed(w, err)
		return
	}
	list := []map[string]any{}
	next := ""
	for rows.Next() {
		var (
			id, count                           int64
			shown, kind, one, many, link, lmany string
			org                                 *string
			created, updated                    time.Time
			read                                bool
		)
		if err = rows.Scan(&id, &shown, &org, &kind, &one, &many, &link, &lmany, &count, &created, &updated, &read); err != nil {
			rows.Close()
			s.failed(w, err)
			return
		}
		if len(list) == pageSize {
			next = strconv.FormatInt(list[len(list)-1]["_at"].(int64), 10) + "." + strconv.FormatInt(list[len(list)-1]["id"].(int64), 10)
			break
		}
		item := map[string]any{"id": id, "category": shown, "org_id": org, "kind": kind, "text": one, "link": link, "count": count,
			"created_at": created, "updated_at": updated, "read": read, "_at": updated.UnixMicro()}
		if count > 1 && many != "" {
			item["text"] = strings.ReplaceAll(many, "{n}", strconv.FormatInt(count, 10))
		}
		if count > 1 && lmany != "" {
			item["link"] = lmany
		}
		if shown == "other_agencies" {
			// No details from an agency the person is not working in (D39): only that something happened there, not what or how much.
			item["kind"], item["text"], item["link"], item["count"] = "activity", "New activity in another agency", "", 1
		}
		list = append(list, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		s.failed(w, err)
		return
	}
	for _, item := range list {
		delete(item, "_at")
	}
	unread, err := s.queue.unreadCounts(ctx, tx, p, off)
	if err != nil {
		s.failed(w, err)
		return
	}
	body := map[string]any{"notifications": list, "unread": unread}
	if next != "" {
		body["next"] = next
	}
	writeJSON(w, http.StatusOK, body)
}

// unreadCounts gives the unread notices of each category that is on, and the total.
func (q *queue) unreadCounts(ctx context.Context, tx pgx.Tx, p person, off []string) (map[string]int, error) {
	counts := map[string]int{"total": 0}
	for _, c := range categories {
		if !contains(off, c) {
			counts[c] = 0
		}
	}
	rows, err := tx.Query(ctx, `SELECT shown, count(*) FROM (SELECT `+shownAs+` AS shown FROM notices WHERE user_id = $1 AND read_at IS NULL) n
		WHERE shown <> ALL ($3) GROUP BY shown`, p.id, p.org, off)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		var n int
		if err = rows.Scan(&c, &n); err != nil {
			return nil, err
		}
		counts[c] = n
		counts["total"] += n
	}
	return counts, rows.Err()
}

type markRequest struct {
	IDs      []int64 `json:"ids"`
	All      bool    `json:"all"`
	Category string  `json:"category"`
}

// markNotices answers POST /api/v1/notifications/read and /unread: the notices named, or (read only) all of them, or all of one
// category as seen from this workspace.
func (s *Server) markNotices(read bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.signedIn(w, r)
		if !ok {
			return
		}
		var m markRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&m); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "The body is not valid JSON."})
			return
		}
		switch {
		case m.All && !read:
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Name the notices to mark unread."})
			return
		case m.All == (len(m.IDs) > 0):
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send ids, or all: true."})
			return
		case len(m.IDs) > 500:
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "At most 500 at once."})
			return
		case m.Category != "" && (!m.All || !isCategory(m.Category)):
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "category goes with all: true, and is work, other_agencies, personal or account."})
			return
		}
		set := "read_at = NULL"
		if read {
			set = "read_at = now()"
		}
		var (
			tag interface{ RowsAffected() int64 }
			err error
		)
		if m.All {
			// Only what the person can see: a category they switched off keeps its unread notices for when they switch it back on.
			tag, err = s.queue.db.Exec(r.Context(), `UPDATE notices SET `+set+` WHERE user_id = $1 AND read_at IS NULL AND ($3 = '' OR `+shownAs+` = $3)
				AND `+shownAs+` <> ALL (coalesce((SELECT off FROM notice_settings WHERE user_id = $1), '{}'))`, p.id, p.org, m.Category)
		} else {
			tag, err = s.queue.db.Exec(r.Context(), `UPDATE notices SET `+set+` WHERE user_id = $1 AND id = ANY ($2)`, p.id, m.IDs)
		}
		if err != nil {
			s.failed(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "changed": tag.RowsAffected()})
	}
}

// noticeSettings answers GET /api/v1/notifications/settings.
func (s *Server) noticeSettings(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.queue.db.Begin(ctx)
	if err != nil {
		s.failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	off, err := s.queue.offFor(ctx, tx, p.id)
	if err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, settingsBody(off))
}

// changeNoticeSettings answers PUT /api/v1/notifications/settings with {"categories": {"personal": false, ...}}; categories left
// out stay as they were. Account and security stay on (D40).
func (s *Server) changeNoticeSettings(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var body struct {
		Categories map[string]bool `json:"categories"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&body); err != nil || len(body.Categories) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send {\"categories\": {\"personal\": false}}."})
		return
	}
	for c, on := range body.Categories {
		if !isCategory(c) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "A category is work, other_agencies, personal or account."})
			return
		}
		if c == "account" && !on {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Account and security notifications cannot be switched off.", "code": "always_on"})
			return
		}
	}
	ctx := r.Context()
	tx, err := s.queue.db.Begin(ctx)
	if err != nil {
		s.failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO notice_settings (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, p.id); err != nil {
		s.failed(w, err)
		return
	}
	var off []string
	if err = tx.QueryRow(ctx, `SELECT off FROM notice_settings WHERE user_id = $1 FOR UPDATE`, p.id).Scan(&off); err != nil {
		s.failed(w, err)
		return
	}
	kept := []string{}
	for _, c := range categories {
		on, named := body.Categories[c]
		if (named && !on) || (!named && contains(off, c)) {
			kept = append(kept, c)
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE notice_settings SET off = $2, updated_at = now() WHERE user_id = $1`, p.id, kept); err != nil {
		s.failed(w, err)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, settingsBody(kept))
}

func settingsBody(off []string) map[string]any {
	on := map[string]bool{}
	for _, c := range categories {
		on[c] = !contains(off, c)
	}
	return map[string]any{"categories": on, "always_on": []string{"account"}}
}

func isCategory(c string) bool { return contains(categories, c) }

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (s *Server) failed(w http.ResponseWriter, err error) {
	log.Printf("ERROR notification list: %v", err)
	writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "The notification list could not be read just now. Try again."})
}

// sweepNotices removes notices older than 90 days, read or not (D197).
func (q *queue) sweepNotices(ctx context.Context) (int64, error) {
	tag, err := q.db.Exec(ctx, `DELETE FROM notices WHERE updated_at < now() - make_interval(secs => $1)`, keepNotices.Seconds())
	if err != nil {
		return 0, err
	}
	// Live prompts the live server has not read within the hour are worth nothing: the app catches up when it reconnects.
	_, err = q.db.Exec(ctx, `DELETE FROM outbox WHERE created_at < now() - make_interval(secs => $1)`, staleLivePrompt.Seconds())
	return tag.RowsAffected(), err
}

// sweepNoticesEveryHour runs the 90-day sweep until ctx ends.
func (q *queue) sweepNoticesEveryHour(ctx context.Context) {
	for {
		if n, err := q.sweepNotices(ctx); err != nil {
			log.Printf("WARN the notification sweep failed: %v", err)
		} else if n > 0 {
			log.Printf("INFO removed %d notifications older than 90 days", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// withList turns the notification list on: auth's public keys check who is reading, and origins may read it from a browser.
func (s *Server) withList(jwksURL string, origins []string) *Server {
	if jwksURL != "" {
		s.keys = authverify.NewKeyset(jwksURL)
	}
	s.listOrigins = map[string]bool{}
	for _, origin := range origins {
		if origin = strings.TrimSpace(origin); origin != "" {
			s.listOrigins[origin] = true
		}
	}
	return s
}
