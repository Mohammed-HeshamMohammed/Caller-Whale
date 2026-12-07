package main

// The staff's own work: one table, one set of routes and one screen for every kind of it. A kind is its steps (the first is where a new
// record starts), which of them end it, how long it may take, and whether only those who manage may see it.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type recordKind struct {
	Steps  []string // in order
	Ends   []string // the steps that close it
	Days   int      // due this many days after it is made, unless a date is given; 0 for no date
	Hours  int      // the same in hours, for what cannot wait a day
	Manage bool     // only the owner, cofounder and system admins
	Org    bool     // always about one agency
}

// recordKinds. The calendar days are working aims for the staff, not legal advice: the lawyer sets what the law asks.
var recordKinds = map[string]recordKind{
	"lead":            {Steps: []string{"new", "contacted", "demo", "trial", "won", "lost"}, Ends: []string{"won", "lost"}, Days: 2},
	"note":            {Steps: []string{"kept", "removed"}, Ends: []string{"removed"}, Org: true},
	"task":            {Steps: []string{"open", "done"}, Ends: []string{"done"}},
	"renewal":         {Steps: []string{"upcoming", "talking", "renewed", "lost"}, Ends: []string{"renewed", "lost"}, Org: true},
	"business_check":  {Steps: []string{"waiting", "approved", "refused"}, Ends: []string{"approved", "refused"}, Days: 3, Manage: true, Org: true},
	"contract":        {Steps: []string{"active", "ended"}, Ends: []string{"ended"}, Manage: true, Org: true},
	"privacy":         {Steps: []string{"received", "working", "done", "refused"}, Ends: []string{"done", "refused"}, Days: 45},
	"traceback":       {Steps: []string{"received", "answered"}, Ends: []string{"answered"}, Hours: 24},
	"abuse":           {Steps: []string{"open", "warned", "stopped", "cleared"}, Ends: []string{"stopped", "cleared"}, Days: 1},
	"outage_review":   {Steps: []string{"draft", "agreed", "done"}, Ends: []string{"done"}, Days: 5},
	"offboarding":     {Steps: []string{"asked", "sign_in_blocked", "exported", "waiting", "deleted", "cancelled"}, Ends: []string{"deleted", "cancelled"}, Days: 30, Manage: true, Org: true},
	"number_move":     {Steps: []string{"asked", "sent", "dated", "done", "failed"}, Ends: []string{"done", "failed"}, Days: 14},
	"subprocessor":    {Steps: []string{"planned", "active", "removed"}, Ends: []string{"removed"}, Manage: true},
	"security_answer": {Steps: []string{"current", "old"}, Ends: []string{"old"}},
	"partner":         {Steps: []string{"applied", "active", "paused", "ended"}, Ends: []string{"ended"}, Manage: true},
	"on_call":         {Steps: []string{"planned", "over"}, Ends: []string{"over"}},
	"survey":          {Steps: []string{"received", "answered"}, Ends: []string{"answered"}},
	"playbook":        {Steps: []string{"current", "old"}, Ends: []string{"old"}},
}

type staffRecord struct {
	ID           string            `json:"id"`
	Kind         string            `json:"kind"`
	OrgID        string            `json:"org_id"`
	OrgName      string            `json:"org_name,omitempty"`
	Title        string            `json:"title"`
	Body         string            `json:"body"`
	Status       string            `json:"status"`
	Closed       bool              `json:"closed"`
	Fields       map[string]string `json:"fields"`
	AssigneeID   string            `json:"assignee_id"`
	AssigneeName string            `json:"assignee_name"`
	DueAt        int64             `json:"due_at"`
	CreatedName  string            `json:"created_name"`
	CreatedAt    int64             `json:"created_at"`
	UpdatedAt    int64             `json:"updated_at"`
}

// recordActor is the person, when their role may use the kind.
func (s *server) recordActor(r *http.Request, kind string) (claims, recordKind, error) {
	k, ok := recordKinds[kind]
	if !ok {
		return claims{}, k, bad("There is no such kind of record.")
	}
	c, err := s.staffActor(r, k.Manage)
	return c, k, err
}

const recordColumns = `r.id, r.kind, r.org_id, r.title, r.body, r.status, r.closed, r.fields, r.assignee_id, coalesce(a.display_name, ''), r.due_at, coalesce(c.display_name, ''), r.created_at, r.updated_at
	FROM staff_records r LEFT JOIN users a ON a.id::text = r.assignee_id LEFT JOIN users c ON c.id::text = r.created_by`

func scanRecord(row pgx.Row) (staffRecord, error) {
	var t staffRecord
	err := row.Scan(&t.ID, &t.Kind, &t.OrgID, &t.Title, &t.Body, &t.Status, &t.Closed, &t.Fields, &t.AssigneeID, &t.AssigneeName, &t.DueAt, &t.CreatedName, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// staffRecords is GET /v1/admin/records?kind=&org=&closed=1: one kind, one agency's, or (neither) everything open with a date, soonest
// first, which is the staff's work for today.
func (s *server) staffRecords(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	kind, org := q.Get("kind"), q.Get("org")
	c, err := s.staffActor(r, false)
	if kind != "" {
		c, _, err = s.recordActor(r, kind)
	}
	if err != nil {
		return err
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return errAccessUnavailable
	}
	if kind == "lead" {
		s.takeContactMessages(r.Context())
	}
	hidden := []string{}
	if !platformStaff(profile.PlatformRole) {
		for name, k := range recordKinds {
			if k.Manage {
				hidden = append(hidden, name)
			}
		}
	}
	rows, err := s.db.Query(r.Context(), `SELECT `+recordColumns+` WHERE ($1 = '' OR r.kind = $1) AND ($2 = '' OR r.org_id = $2) AND r.closed = $3 AND NOT r.kind = ANY($4)
			AND ($1 <> '' OR $2 <> '' OR r.due_at > 0) ORDER BY (r.due_at = 0), r.due_at, r.created_at DESC LIMIT 500`, kind, org, q.Get("closed") == "1", hidden)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (staffRecord, error) { return scanRecord(row) })
	if err != nil {
		return err
	}
	if list == nil {
		list = []staffRecord{}
	}
	names := map[string]string{}
	for i := range list {
		if org := list[i].OrgID; org != "" {
			if _, seen := names[org]; !seen {
				names[org], _ = s.agencyName(r, org)
			}
			list[i].OrgName = names[org]
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": list, "at": now()})
	return nil
}

type recordBody struct {
	Kind       string            `json:"kind"`
	OrgID      string            `json:"org_id"`
	OrgIDs     []string          `json:"org_ids"` // when added: the same about each of these agencies instead
	Title      string            `json:"title"`
	Body       string            `json:"body"`
	Status     string            `json:"status"`
	Fields     map[string]string `json:"fields"`
	AssigneeID string            `json:"assignee_id"`
	DueAt      int64             `json:"due_at"`
}

func (b *recordBody) clean(k recordKind) error {
	b.Title, b.Body = strings.TrimSpace(b.Title), strings.TrimSpace(b.Body)
	if b.Title == "" || len(b.Title) > 200 || len(b.Body) > 8000 {
		return bad("Give a title (up to 200 characters) and, if you like, the details (up to 8,000).")
	}
	if b.Status == "" {
		b.Status = k.Steps[0]
	}
	if !slices.Contains(k.Steps, b.Status) {
		return bad("The step is one of: " + strings.Join(k.Steps, ", ") + ".")
	}
	if b.OrgID != "" {
		if _, err := uuid.Parse(b.OrgID); err != nil {
			return bad("Choose a valid agency.")
		}
	} else if k.Org {
		return bad("Choose the agency this is about.")
	}
	if len(b.Fields) > 15 {
		return bad("Too many details.")
	}
	if b.Fields == nil {
		b.Fields = map[string]string{}
	}
	for key, value := range b.Fields {
		if len(key) > 40 || len(value) > 1000 {
			return bad("A detail can be up to 1,000 characters.")
		}
	}
	if b.AssigneeID != "" {
		if _, err := uuid.Parse(b.AssigneeID); err != nil {
			return bad("Choose a member of staff.")
		}
	}
	if b.DueAt < 0 || b.DueAt > now()+10*365*86_400 {
		return bad("Choose a sensible date.")
	}
	return nil
}

// addRecord is POST /v1/admin/records.
func (s *server) addRecord(w http.ResponseWriter, r *http.Request) error {
	var b recordBody
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	c, k, err := s.recordActor(r, b.Kind)
	if err != nil {
		return err
	}
	orgs := []string{b.OrgID}
	if len(b.OrgIDs) > 0 {
		slices.Sort(b.OrgIDs)
		if orgs = slices.Compact(b.OrgIDs); len(orgs) > 200 {
			return bad("Choose up to 200 agencies.")
		}
	}
	for _, b.OrgID = range orgs {
		if err := b.clean(k); err != nil {
			return err
		}
	}
	t := now()
	if b.DueAt == 0 && k.Days+k.Hours > 0 {
		b.DueAt = t + int64(k.Days)*86_400 + int64(k.Hours)*3600
	}
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())
	var id string
	for _, b.OrgID = range orgs {
		id = uuid.NewString()
		if _, err := tx.Exec(r.Context(), `INSERT INTO staff_records (id, kind, org_id, title, body, status, closed, fields, assignee_id, due_at, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)`, id, b.Kind, b.OrgID, b.Title, b.Body, b.Status, slices.Contains(k.Ends, b.Status), b.Fields, b.AssigneeID, b.DueAt, c.Sub, t); err != nil {
			return err
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		return err
	}
	for _, org := range orgs {
		s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.record_added", map[string]any{"kind": b.Kind, "title": b.Title, "org_id": org})
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
	return nil
}

// changeRecord is PUT /v1/admin/records/{id}: the whole record again; what changed is kept as a note.
func (s *server) changeRecord(w http.ResponseWriter, r *http.Request) error {
	ctx, id := r.Context(), r.PathValue("id")
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	before, err := scanRecord(s.db.QueryRow(ctx, `SELECT `+recordColumns+` WHERE r.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such record.")
	}
	if err != nil {
		return err
	}
	c, k, err := s.recordActor(r, before.Kind)
	if err != nil {
		return err
	}
	var b recordBody
	if err := readJSON(w, r, &b); err != nil {
		return err
	}
	b.Kind, b.OrgID = before.Kind, before.OrgID // what it is and who it is about never change
	if err := b.clean(k); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, `UPDATE staff_records SET title = $2, body = $3, status = $4, closed = $5, fields = $6, assignee_id = $7, due_at = $8, updated_at = $9 WHERE id = $1`,
		id, b.Title, b.Body, b.Status, slices.Contains(k.Ends, b.Status), b.Fields, b.AssigneeID, b.DueAt, now()); err != nil {
		return err
	}
	changed := []string{}
	if b.Status != before.Status {
		changed = append(changed, "step: "+before.Status+" to "+b.Status)
	}
	if b.AssigneeID != before.AssigneeID {
		changed = append(changed, "who has it")
	}
	if b.DueAt != before.DueAt {
		changed = append(changed, "the date")
	}
	if b.Title != before.Title || b.Body != before.Body || !mapsEqual(b.Fields, before.Fields) {
		changed = append(changed, "the details")
	}
	if len(changed) > 0 {
		if err := s.addRecordNote(ctx, id, c.Sub, "Changed "+strings.Join(changed, ", ")); err != nil {
			return err
		}
		s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.record_changed", map[string]any{"kind": before.Kind, "title": b.Title, "status": b.Status, "org_id": before.OrgID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func (s *server) addRecordNote(ctx context.Context, id, by, note string) error {
	_, err := s.db.Exec(ctx, `INSERT INTO staff_record_notes (record_id, at, by_id, note) VALUES ($1, $2, $3, $4)`, id, now(), by, note)
	return err
}

// recordNotes is GET (read) and POST {note} on /v1/admin/records/{id}/notes.
func (s *server) recordNotes(w http.ResponseWriter, r *http.Request) error {
	ctx, id := r.Context(), r.PathValue("id")
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	var kind string
	if err := s.db.QueryRow(ctx, `SELECT kind FROM staff_records WHERE id = $1`, id).Scan(&kind); errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such record.")
	} else if err != nil {
		return err
	}
	c, _, err := s.recordActor(r, kind)
	if err != nil {
		return err
	}
	if r.Method == http.MethodPost {
		var body struct {
			Note string `json:"note"`
		}
		if err := readJSON(w, r, &body); err != nil {
			return err
		}
		note := strings.TrimSpace(body.Note)
		if note == "" || len(note) > 4000 {
			return bad("Write a note (up to 4,000 characters).")
		}
		if err := s.addRecordNote(ctx, id, c.Sub, note); err != nil {
			return err
		}
	}
	rows, err := s.db.Query(ctx, `SELECT jsonb_build_object('at', n.at, 'by', coalesce(u.display_name, ''), 'note', n.note) FROM staff_record_notes n LEFT JOIN users u ON u.id::text = n.by_id
		WHERE n.record_id = $1 ORDER BY n.at, n.id LIMIT 500`, id)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	if list == nil {
		list = []json.RawMessage{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": list})
	return nil
}

// takeContactMessages brings the website's contact messages into the sales inbox, each once. When the notification service cannot be
// asked, the inbox shows what it has.
func (s *server) takeContactMessages(ctx context.Context) {
	if s.cfg.notifyURL == "" || s.cfg.notifyToken == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	err := func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.notifyURL+"/v1/contact-messages", nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+s.cfg.notifyToken)
		res, err := (&http.Client{Timeout: 4 * time.Second}).Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("the notification service answered %d", res.StatusCode)
		}
		var listed struct {
			Messages []struct {
				ID      string `json:"id"`
				Name    string `json:"name"`
				Email   string `json:"email"`
				Message string `json:"message"`
				At      int64  `json:"at"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&listed); err != nil {
			return err
		}
		for _, m := range listed.Messages {
			title := m.Name
			if title == "" {
				title = m.Email
			}
			if _, err := s.db.Exec(ctx, `INSERT INTO staff_records (id, kind, title, body, status, fields, due_at, created_at, updated_at)
				VALUES ($1, 'lead', $2, $3, 'new', $4, $5, $6, $6) ON CONFLICT (id) DO NOTHING`, "contact-"+m.ID, cutBytes(strings.TrimSpace(title), 200), cutBytes(m.Message, 8000),
				map[string]string{"email": cutBytes(m.Email, 320), "source": "Website contact form"}, m.At+int64(recordKinds["lead"].Days)*86_400, m.At); err != nil {
				return err
			}
		}
		return nil
	}()
	if err != nil {
		log.Printf("WARN the contact messages: %v", err)
	}
}
