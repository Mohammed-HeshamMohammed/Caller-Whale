package main

// Tools for the staff: many records changed at once, the founders' weekly email, the question owners are asked about Caller Whale, help
// articles the staff write, a drafted answer to a support conversation, and which settings this service is missing.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *server) staffToolRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/admin/records/bulk", serve(s.changeRecords))
	mux.Handle("GET /v1/orgs/{org}/survey", serve(s.survey))
	mux.Handle("POST /v1/orgs/{org}/survey", serve(s.survey))
	mux.Handle("GET /v1/help-articles", serve(s.helpArticles))
	mux.Handle("GET /v1/admin/help-articles", serve(s.staffHelpArticles))
	mux.Handle("PUT /v1/admin/help-articles/{slug}", serve(s.putHelpArticle))
	mux.Handle("DELETE /v1/admin/help-articles/{slug}", serve(s.deleteHelpArticle))
	mux.Handle("POST /v1/admin/support-chats/{id}/draft", serve(s.draftReply))
	mux.Handle("GET /v1/admin/settings-check", serve(s.settingsCheck))
	mux.Handle("GET /v1/admin/monitoring/{page}", serve(s.monitoringPage))
}

// ---- many records at once ----

// changeRecords is POST /v1/admin/records/bulk {ids, status?, assignee_id?, due_at?}: what is given is set on every record, all or none.
// A step is set only when all of them are of one kind.
func (s *server) changeRecords(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	var b struct {
		IDs        []string `json:"ids"`
		Status     string   `json:"status"`
		AssigneeID *string  `json:"assignee_id"`
		DueAt      *int64   `json:"due_at"`
	}
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	slices.Sort(b.IDs)
	b.IDs = slices.Compact(b.IDs)
	if len(b.IDs) == 0 || len(b.IDs) > 200 || (b.Status == "" && b.AssigneeID == nil && b.DueAt == nil) {
		return bad("Choose 1 to 200 records and what to change.")
	}
	ctx := r.Context()
	rows, err := s.db.Query(ctx, `SELECT `+recordColumns+` WHERE r.id = ANY($1)`, b.IDs)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (staffRecord, error) { return scanRecord(row) })
	if err != nil {
		return err
	}
	if len(list) != len(b.IDs) {
		return newError(http.StatusNotFound, "not_found", "One of them is gone. Load the list again.")
	}
	checked := map[string]bool{}
	for _, t := range list {
		if b.Status != "" && t.Kind != list[0].Kind {
			return bad("Change the step of one kind at a time.")
		}
		if !checked[t.Kind] {
			if _, _, err := s.recordActor(r, t.Kind); err != nil {
				return err
			}
			checked[t.Kind] = true
		}
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, t := range list {
		k := recordKinds[t.Kind]
		n := recordBody{Kind: t.Kind, OrgID: t.OrgID, Title: t.Title, Body: t.Body, Status: t.Status, Fields: t.Fields, AssigneeID: t.AssigneeID, DueAt: t.DueAt}
		changed := []string{}
		if b.Status != "" && b.Status != t.Status {
			n.Status = b.Status
			changed = append(changed, "step: "+t.Status+" to "+b.Status)
		}
		if b.AssigneeID != nil && *b.AssigneeID != t.AssigneeID {
			n.AssigneeID = *b.AssigneeID
			changed = append(changed, "who has it")
		}
		if b.DueAt != nil && *b.DueAt != t.DueAt {
			n.DueAt = *b.DueAt
			changed = append(changed, "the date")
		}
		if len(changed) == 0 {
			continue
		}
		if err := n.clean(k); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE staff_records SET status = $2, closed = $3, assignee_id = $4, due_at = $5, updated_at = $6 WHERE id = $1`,
			t.ID, n.Status, slices.Contains(k.Ends, n.Status), n.AssigneeID, n.DueAt, now()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO staff_record_notes (record_id, at, by_id, note) VALUES ($1, $2, $3, $4)`, t.ID, now(), c.Sub, "Changed "+strings.Join(changed, ", ")+" (with others)"); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.records_changed", map[string]any{"count": len(list), "status": b.Status})
	writeJSON(w, http.StatusOK, map[string]any{"changed": len(list)})
	return nil
}

// ---- the founders' week ----

// weekOf is the Monday of t's week, as a name.
func weekOf(t time.Time) string {
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7).Format("2006-01-02")
}

// weeklyEmail tells the founders once a week, on Monday from 07:00 UTC (or at the first look after it), how the week stood.
func (s *server) weeklyEmail(ctx context.Context) {
	t := time.Unix(now(), 0).UTC()
	if t.Weekday() == time.Monday && t.Hour() < 7 {
		return
	}
	mark := "week:" + weekOf(t)
	var sent, ever bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM staff_marks WHERE name = $1), EXISTS (SELECT 1 FROM staff_marks WHERE name LIKE 'week:%')`, mark).Scan(&sent, &ever); err != nil {
		log.Printf("WARN the founders' week: %v", err)
		return
	}
	// The first one goes on a Monday: switching this on in the middle of a week sends nothing then.
	if sent || (!ever && t.Weekday() != time.Monday) {
		return
	}
	tag, err := s.db.Exec(ctx, `INSERT INTO staff_marks (name, at) VALUES ($1, $2) ON CONFLICT DO NOTHING`, mark, now())
	if err != nil || tag.RowsAffected() == 0 { // another copy of this service sends it
		return
	}
	lines, err := s.weekLines(ctx)
	if err == nil && s.tellFounders(ctx, "Caller Whale: your week", lines) {
		return
	}
	if err != nil {
		log.Printf("WARN the founders' week: %v", err)
	}
	if _, err := s.db.Exec(ctx, `DELETE FROM staff_marks WHERE name = $1`, mark); err != nil { // tried again in an hour
		log.Printf("WARN the founders' week: %v", err)
	}
}

func (s *server) weekLines(ctx context.Context) ([]string, error) {
	at := now()
	week := at - 7*86_400
	var joined, active, chats, prospects, late, silent, answers int
	var score float64
	if err := s.db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users WHERE created_at >= $1),
		(SELECT count(DISTINCT user_id) FROM sessions WHERE last_seen_at >= $1),
		(SELECT count(*) FROM support_threads WHERE status = 'open' AND waiting_on = 'staff'),
		(SELECT count(*) FROM staff_records WHERE kind = 'lead' AND created_at >= $1),
		(SELECT count(*) FROM staff_records WHERE NOT closed AND due_at > 0 AND due_at < $2),
		(SELECT count(*) FROM heartbeats WHERE NOT ok OR at + every_h * 3600 < $2),
		(SELECT count(*) FROM staff_records WHERE kind = 'survey' AND created_at >= $1 AND fields->>'score' ~ '^(10|[0-9])$'),
		(SELECT coalesce(avg(CASE WHEN fields->>'score' ~ '^(10|[0-9])$' THEN (fields->>'score')::int END), 0)::float8 FROM staff_records WHERE kind = 'survey' AND created_at >= $1)`, week, at).
		Scan(&joined, &active, &chats, &prospects, &late, &silent, &answers, &score); err != nil {
		return nil, err
	}
	lines := []string{
		fmt.Sprintf("New accounts: %d. Accounts used: %d.", joined, active),
		fmt.Sprintf("New prospects: %d.", prospects),
		fmt.Sprintf("Support conversations waiting for you: %d.", chats),
		fmt.Sprintf("Staff work that is late: %d.", late),
	}
	if plans, err := s.agencyPlans(ctx); err != nil {
		log.Printf("WARN the founders' week leaves out the plans that end: %v", err)
	} else {
		ending := 0
		for _, p := range plans {
			if p.Status != "canceled" && p.PeriodEnd >= at && p.PeriodEnd <= at+14*86_400 {
				ending++
			}
		}
		lines = append(lines, fmt.Sprintf("Plans ending in the next 14 days: %d.", ending))
	}
	if answers > 0 {
		lines = append(lines, fmt.Sprintf("Would they recommend Caller Whale: %.1f out of 10 (answers: %d).", score, answers))
	}
	if silent > 0 {
		lines = append(lines, fmt.Sprintf("Backups or tests that failed or stopped reporting in: %d.", silent))
	}
	if b := s.billing(ctx); b != nil {
		near := 0
		for _, a := range b.Allowances {
			if a.Allowed > 0 && a.Used*100 >= a.Allowed*80 {
				near++
			}
		}
		lines = append(lines, fmt.Sprintf("Agencies at 80%% of their minutes or more: %d.", near))
		month := time.Unix(at, 0).UTC().Format("2006-01")
		for _, m := range b.RevenueByMonth {
			if m.Month == month {
				lines = append(lines, fmt.Sprintf("Paid this month so far: %d.%02d %s (payments: %d).", m.AmountMinor/100, m.AmountMinor%100, m.Currency, m.Payments))
			}
		}
	}
	return lines, nil
}

// ---- would you recommend us ----

const (
	surveyAfterDays = 30 // the account is at least this old
	surveyEveryDays = 90 // and is asked at most this often
)

// survey is GET {due} and POST {score 0-10, why} or {later: true} on /v1/orgs/{org}/survey, for the agency's owner and admins. The answer
// is a staff record; a low one is due in two days.
func (s *server) survey(w http.ResponseWriter, r *http.Request) error {
	org := r.PathValue("org")
	c, _, err := s.agencyManager(r, org)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var name string
	var due bool
	if err := s.db.QueryRow(ctx, `SELECT u.display_name, u.created_at < $2 AND NOT EXISTS (SELECT 1 FROM survey_asks a WHERE a.user_id = u.id::text AND a.at > $3) FROM users u WHERE u.id = $1`,
		c.Sub, now()-surveyAfterDays*86_400, now()-surveyEveryDays*86_400).Scan(&name, &due); err != nil {
		return err
	}
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"due": due})
		return nil
	}
	var b struct {
		Score *int   `json:"score"`
		Why   string `json:"why"`
		Later bool   `json:"later"`
	}
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	why := strings.TrimSpace(b.Why)
	if !b.Later && (b.Score == nil || *b.Score < 0 || *b.Score > 10 || utf8.RuneCountInString(why) > 900) {
		return bad("Choose 0 to 10, and say why in up to 900 characters if you like.")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Said and kept in one step, so two answers at once count once.
	tag, err := tx.Exec(ctx, `INSERT INTO survey_asks (user_id, at) SELECT $1, $2 WHERE $3 ON CONFLICT (user_id) DO UPDATE SET at = $2 WHERE survey_asks.at <= $4`, c.Sub, now(), due, now()-surveyEveryDays*86_400)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return newError(http.StatusConflict, "answered", "You were asked a short while ago. Thank you.")
	}
	if !b.Later {
		agency, err := s.agencyName(r, org)
		if err != nil {
			agency = "an agency"
		}
		var dueAt int64
		if *b.Score <= 6 {
			dueAt = now() + 2*86_400
		}
		if _, err := tx.Exec(ctx, `INSERT INTO staff_records (id, kind, org_id, title, status, fields, due_at, created_by, created_at, updated_at) VALUES ($1, 'survey', $2, $3, 'received', $4, $5, $6, $7, $7)`,
			uuid.NewString(), org, cutBytes(fmt.Sprintf("%d of 10: %s, %s", *b.Score, name, agency), 200), map[string]string{"score": fmt.Sprint(*b.Score), "why": cutBytes(why, 1000)}, dueAt, c.Sub, now()); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// ---- help articles ----

var helpSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,59}$`)

// helpArticles is GET /v1/help-articles: what the staff wrote or changed, for everyone; the built-in ones are in the website. A hidden
// one is named with its address only, so the help page leaves a built-in one out, and its words stay with the staff (CRM-47).
func (s *server) helpArticles(w http.ResponseWriter, r *http.Request) error {
	// Hidden ones come last, by address, with no date: neither their order nor when they were changed says anything about them.
	return s.writeHelpArticles(w, r, `SELECT CASE WHEN hidden THEN jsonb_build_object('slug', slug, 'topic', '', 'title', '', 'body', '', 'hidden', true)
		ELSE jsonb_build_object('slug', slug, 'topic', topic, 'title', title, 'body', body, 'hidden', false, 'updated_at', updated_at) END FROM help_articles
		ORDER BY hidden, CASE WHEN hidden THEN '' ELSE topic END, CASE WHEN hidden THEN '' ELSE title END, slug LIMIT 500`)
}

// staffHelpArticles is GET /v1/admin/help-articles: every one the staff wrote or changed, hidden ones whole, for the editor.
func (s *server) staffHelpArticles(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	return s.writeHelpArticles(w, r, `SELECT jsonb_build_object('slug', slug, 'topic', topic, 'title', title, 'body', body, 'hidden', hidden, 'updated_at', updated_at) FROM help_articles ORDER BY topic, title LIMIT 500`)
}

func (s *server) writeHelpArticles(w http.ResponseWriter, r *http.Request, query string) error {
	rows, err := s.db.Query(r.Context(), query)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"articles": nonNilSlice(list)})
	return nil
}

// putHelpArticle is PUT /v1/admin/help-articles/{slug} {topic, title, body, hidden}: support writes them too.
func (s *server) putHelpArticle(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	slug := r.PathValue("slug")
	var b struct {
		Topic  string `json:"topic"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Hidden bool   `json:"hidden"`
	}
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	b.Topic, b.Title, b.Body = strings.TrimSpace(b.Topic), strings.TrimSpace(b.Title), strings.TrimSpace(b.Body)
	if !helpSlug.MatchString(slug) {
		return bad("The address is 2 to 60 small letters, digits and dashes.")
	}
	if b.Topic == "" || utf8.RuneCountInString(b.Topic) > 60 || b.Title == "" || utf8.RuneCountInString(b.Title) > 150 || b.Body == "" || utf8.RuneCountInString(b.Body) > 10_000 {
		return bad("Give a topic (up to 60 characters), a title (150) and the text (10,000).")
	}
	if _, err := s.db.Exec(r.Context(), `INSERT INTO help_articles (slug, topic, title, body, hidden, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (slug) DO UPDATE SET topic = $2, title = $3, body = $4, hidden = $5, updated_by = $6, updated_at = $7`, slug, b.Topic, b.Title, b.Body, b.Hidden, c.Sub, now()); err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.help_saved", map[string]any{"title": b.Title, "hidden": b.Hidden})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// deleteHelpArticle is DELETE /v1/admin/help-articles/{slug}: a built-in one shows its own text again.
func (s *server) deleteHelpArticle(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	var title string
	err = s.db.QueryRow(r.Context(), `DELETE FROM help_articles WHERE slug = $1 RETURNING title`, r.PathValue("slug")).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such article.")
	}
	if err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.help_removed", map[string]any{"title": title})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// ---- a drafted answer ----

const draftsPerDay = 200 // for all the staff together: the bill has a ceiling

// draftReply is POST /v1/admin/support-chats/{id}/draft {help, stream}: the AI drafts an answer for the member of staff to change and send,
// from the conversation, the help articles and the ready security answers. With stream it comes as it is written: server-sent events,
// {"more": "..."} for each new piece and last the whole {"text": "..."} or an {"error": "..."}. Nothing is sent from here. Off without
// AUTH_ASSISTANT_URL.
func (s *server) draftReply(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	if s.cfg.assistantURL == "" || s.cfg.assistantToken == "" {
		return newError(http.StatusServiceUnavailable, "assistant_off", "Drafting is not switched on yet.")
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return newError(http.StatusNotFound, "not_found", "No such conversation.")
	}
	var b struct {
		Help   string `json:"help"` // the built-in help articles, which are in the website
		Stream bool   `json:"stream"`
	}
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	ctx := r.Context()
	var used int
	if err := s.db.QueryRow(ctx, `SELECT count(*) FROM access_log WHERE action = 'staff.reply_drafted' AND at > $1`, now()-86_400).Scan(&used); err != nil {
		return err
	}
	if used >= draftsPerDay {
		return newError(http.StatusTooManyRequests, "too_many", "Today's drafts are used up. Write this one yourself.")
	}
	var subject, said, written, ready string
	err = s.db.QueryRow(ctx, `SELECT t.subject,
		(SELECT coalesce(string_agg(x.line, E'\n' ORDER BY x.created_at, x.id), '') FROM (SELECT m.created_at, m.id, CASE WHEN m.from_staff THEN 'Caller Whale: ' ELSE 'Customer: ' END || left(m.body, 1000) AS line
			FROM support_messages m WHERE m.thread_id = t.id ORDER BY m.created_at DESC, m.id DESC LIMIT 10) x),
		(SELECT coalesce(string_agg(title || ': ' || body, E'\n'), '') FROM help_articles WHERE NOT hidden),
		(SELECT coalesce(string_agg(title || ': ' || body, E'\n'), '') FROM staff_records WHERE kind = 'security_answer' AND NOT closed)
		FROM support_threads t WHERE t.id = $1`, id).Scan(&subject, &said, &written, &ready)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such conversation.")
	}
	if err != nil {
		return err
	}
	// The assistant takes 24,000 bytes. The conversation comes last to cut: the rest is cut to fit around it. What is cut from it is
	// the oldest, so the message being answered is always there (CRM-47).
	said = lastBytes(said, 12_000)
	facts := "CONVERSATION: " + subject + "\n" + said + "\n\nHELP ARTICLES\n" + cutBytes(written+"\n"+b.Help, 7_000) + "\n\nREADY ANSWERS\n" + cutBytes(ready, 4_000)
	raw, _ := json.Marshal(map[string]any{"task": "support_reply", "facts": cutBytes(facts, 23_900), "request": "", "stream": b.Stream})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.assistantURL+"/v1/agent/complete", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.assistantToken)
	req.Header.Set("Content-Type", "application/json")
	unavailable := newError(http.StatusServiceUnavailable, "assistant_unavailable", "The assistant did not answer. Try again in a moment.")
	res, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
	if err != nil {
		return unavailable
	}
	defer res.Body.Close()
	made := func() {
		s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.reply_drafted", map[string]any{"chat": id})
	}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-store, no-transform")
		send := func(body map[string]any) {
			raw, _ := json.Marshal(body)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
			_ = http.NewResponseController(w).Flush()
		}
		whole := ""
		lines := bufio.NewScanner(io.LimitReader(res.Body, 1<<20))
		lines.Buffer(nil, 256<<10)
		for lines.Scan() {
			var part struct{ More, Text string }
			if data, ok := strings.CutPrefix(lines.Text(), "data: "); !ok || json.Unmarshal([]byte(data), &part) != nil {
				continue
			}
			if whole = part.Text; part.More != "" {
				send(map[string]any{"more": part.More})
			}
		}
		if whole == "" {
			log.Print("WARN drafting a reply: the assistant's answer broke off")
			send(map[string]any{"error": unavailable.Error()})
			return nil
		}
		made()
		send(map[string]any{"text": whole})
		return nil
	}
	var out struct {
		Text string `json:"text"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out) != nil || out.Text == "" {
		log.Printf("WARN drafting a reply: the assistant answered %d", res.StatusCode)
		return unavailable
	}
	made()
	writeJSON(w, http.StatusOK, map[string]any{"text": out.Text})
	return nil
}

// cutBytes is the start of text, at most n bytes, never with half a character.
func cutBytes(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return strings.ToValidUTF8(text[:n], "")
}

// lastBytes is the end of text, at most n bytes, never with half a character.
func lastBytes(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return strings.ToValidUTF8(text[len(text)-n:], "")
}

// ---- settings ----

// settingsCheck is GET /v1/admin/settings-check: which optional settings each service is missing and what is off without them. Names only,
// never a value. "settings" is this service's own; "services" is every service's (CRM-48): this one, the notification service and
// messaging, which it asks with the tokens it already holds, and crm-core, which answers for itself and for the private services only
// it reaches (the assistant, learning and the dialer). One that cannot be asked is named with why.
func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	own := s.ownSettings()
	services := []map[string]any{{"service": "auth", "settings": own}}
	current, _, _ := strings.Cut(s.cfg.messagingToken, ",")
	for _, src := range []struct{ name, url, path, token string }{
		{"notifications", s.cfg.notifyURL, "/v1/settings-check", s.cfg.notifyToken},
		{"messaging", s.cfg.messagingURL, "/internal/v1/settings-check", strings.TrimSpace(current)},
		{"crm-core", s.cfg.crmURL, "/internal/v1/settings-check", s.cfg.crmAgencyDataToken},
	} {
		if src.url == "" || src.token == "" {
			continue // this service's own list names the missing address or token
		}
		var got struct {
			Settings []map[string]any `json:"settings"`
			Services []map[string]any `json:"services"`
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		err := getJSON(ctx, src.url+src.path, src.token, &got)
		cancel()
		switch {
		case err != nil && (strings.HasPrefix(err.Error(), "answered") || strings.HasPrefix(err.Error(), "could not")):
			services = append(services, map[string]any{"service": src.name, "error": "It " + err.Error() + "."})
		case err != nil:
			services = append(services, map[string]any{"service": src.name, "error": "Its answer could not be read."})
		case got.Services != nil:
			services = append(services, got.Services...)
		default:
			services = append(services, map[string]any{"service": src.name, "settings": nonNilSlice(got.Settings)})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "auth", "settings": own, "services": services})
	return nil
}

// ownSettings is this service's own settings check.
func (s *server) ownSettings() []map[string]any {
	out := []map[string]any{}
	check := func(set bool, without string, names ...string) {
		out = append(out, map[string]any{"names": names, "set": set, "without": without})
	}
	c := s.cfg
	check(c.notifyURL != "" && c.notifyToken != "", "Emails: codes, invitations and alerts are not sent.", "AUTH_NOTIFY_URL", "AUTH_NOTIFY_TOKEN")
	check(s.billingConnected(), "Usage and money are empty; memberships are kept here.", "AUTH_BILLING_URL", "AUTH_BILLING_TOKEN")
	check(c.heartbeatToken != "", "Backups and tests cannot report in.", "AUTH_HEARTBEAT_TOKEN")
	check(c.assistantURL != "" && c.assistantToken != "", "No drafted answers in support.", "AUTH_ASSISTANT_URL", "AUTH_ASSISTANT_TOKEN")
	check(c.monitorToken != "", "The monitoring screens are empty; Grafana still works.", "AUTH_MONITOR_TOKEN")
	check(c.mcpToken != "", "AI assistants cannot be connected.", "AUTH_MCP_TOKEN")
	check(c.messagingToken != "", "Personal chats keep to people who share an agency: no message requests.", "AUTH_MESSAGING_TOKEN")
	check(len(c.statusProbes) > 0, "The status page shows incidents only, not the monitoring's own checks.", "STATUS_PROBES")
	check(c.telegramToken != "" && c.telegramBot != "" && c.telegramSecret != "", "Codes are not offered over Telegram, only by email.", "AUTH_TELEGRAM_BOT_TOKEN", "AUTH_TELEGRAM_BOT_NAME", "AUTH_TELEGRAM_WEBHOOK_SECRET")
	out[len(out)-1]["by_choice"] = true // extra: everything works without it
	check(!c.devTokens, "It is on: answers carry links meant only for a developer's machine. Switch it off.", "AUTH_DEV_TOKENS")
	check(c.crmURL != "" && c.crmAgencyDataToken != "", "A closed agency's CRM data is not counted, and the settings of the CRM, the assistant, learning and the dialer are not checked.", "AUTH_CRM_URL", "AUTH_CRM_AGENCY_DATA_TOKEN")
	check(c.messagingURL != "", "A closed agency's chats are not counted, and messaging's settings are not checked.", "AUTH_MESSAGING_URL")
	return out
}
