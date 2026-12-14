package crm

// What the Tasks, Calendar, Deals, Handoffs and Reports pages and the menu's counts show, asked for a page at a time. Like the Overview (overview_mine.go), they used to
// work from the leads the device had downloaded, which in a big workspace is a small part of them. Each answer is counted over every
// record the person sees and carries only the records its page shows, in the snapshot's shape. A client's device already holds what was
// shared with them, so these are not for clients.

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	pageRows    = 200  // rows sent unless more are asked for
	pageMaxRows = 1000 // and the most that can be asked for
)

func (s *server) pageRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/tasks", s.member(s.myTasks))
	mux.Handle("GET /api/v1/deals", s.member(s.myDeals))
	mux.Handle("GET /api/v1/handoffs", s.member(s.myHandoffs))
	mux.Handle("GET /api/v1/menu", s.member(s.myMenu))
	mux.Handle("GET /api/v1/reports/mine", s.member(s.myReport))
}

// filter is a query's condition with its values, numbered in the order they are added.
type filter struct {
	where string
	args  []any
}

func (f *filter) value(v any) string {
	f.args = append(f.args, v)
	return "$" + strconv.Itoa(len(f.args))
}

func (f *filter) and(condition string) { f.where += " AND " + condition }

// reach starts a filter from the leads (as l) the person sees.
func reach(sc scope) filter {
	visible, args := leadVisible(sc, "l", nil)
	if !strings.Contains(visible, "$") {
		args = nil // the whole workspace: the scope has no values of its own
	}
	return filter{visible, args}
}

// taskReach is taskVisible with the lead's own row (l, left joined) tested instead of a query for each task (t).
func taskReach(sc scope) filter {
	f := reach(sc)
	own := "TRUE"
	if !slices.Contains(sc.scopes, "organization") {
		own = "t.assignee_id = " + f.value(nullID(sc.userID)) + "::uuid"
	}
	f.where = "((t.lead_id IS NULL AND " + own + ") OR (" + f.where + "))"
	return f
}

// queryID reads an id from the address; what names it in the refusal.
func queryID(q *req, key, what string) (string, error) {
	id := q.r.URL.Query().Get(key)
	if id != "" && !validID(id) {
		return "", bad(key + " is " + what + " id.")
	}
	return id, nil
}

func queryRows(q *req) int {
	rows, _ := strconv.Atoi(q.r.URL.Query().Get("rows"))
	if rows < 1 {
		rows = pageRows
	}
	return min(rows, pageMaxRows)
}

// leadRecords are these leads as the snapshot sends them. The caller has already tested that the person sees them.
func leadRecords(ctx context.Context, tx pgx.Tx, sc scope, ids []string) ([]json.RawMessage, error) {
	records, err := queryJSON(ctx, tx, `SELECT to_jsonb(l) || jsonb_build_object('property', to_jsonb(p)) || `+readOnly(sc, "l")+` || `+leadTagsColumn("l")+` FROM leads l LEFT JOIN properties p ON p.id = l.property_id WHERE l.id = ANY($1::uuid[])`, uuidArray(ids))
	if err != nil {
		return nil, err
	}
	for i, raw := range records {
		if records[i], err = redactRaw(raw, sc); err != nil {
			return nil, err
		}
	}
	return records, nil
}

// myTasks is GET /api/v1/tasks?status=open|done|all&assignee=&lead_id=&q=&from=&to=&rows=: the Tasks page, and with from and to (the
// moments a month begins and ends) the Calendar. Open tasks and a calendar come earliest first, finished ones latest first.
func (s *server) myTasks(q *req) error {
	if q.sc.external() {
		return forbidden("A client sees the next steps shared with them.")
	}
	query := q.r.URL.Query()
	f := taskReach(q.sc)
	status, order := query.Get("status"), ` ORDER BY t.due_at DESC NULLS LAST, t.id`
	switch status {
	case "open":
		f.and(`t.done_at IS NULL`)
		order = ` ORDER BY t.due_at, t.id`
	case "done":
		f.and(`t.done_at IS NOT NULL`)
	case "", "all":
	default:
		return bad("status is open, done or all.")
	}
	for _, by := range []struct{ key, what, column string }{{"assignee", "a person's", "t.assignee_id"}, {"lead_id", "a lead's", "t.lead_id"}} {
		id, err := queryID(q, by.key, by.what)
		if err != nil {
			return err
		}
		if id != "" {
			f.and(by.column + " = " + f.value(id) + "::uuid")
		}
	}
	if term := strings.TrimSpace(query.Get("q")); term != "" {
		if len(term) > 100 {
			return bad("That search is too long.")
		}
		f.and(`strpos(lower(t.title), lower(` + f.value(term) + `)) > 0`)
	}
	for _, edge := range []struct{ key, test string }{{"from", "t.due_at >= "}, {"to", "t.due_at < "}} {
		given := query.Get(edge.key)
		if given == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, given)
		if err != nil {
			return bad(edge.key + " is a moment, like 2026-12-01T00:00:00Z.")
		}
		f.and(edge.test + f.value(at))
		order = ` ORDER BY t.due_at, t.id`
	}

	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	from := ` FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE ` + f.where
	var total int64
	if err = tx.QueryRow(ctx, `SELECT count(*)`+from, f.args...).Scan(&total); err != nil {
		return err
	}
	tasks, err := queryJSON(ctx, tx, `SELECT to_jsonb(t)`+from+order+` LIMIT `+strconv.Itoa(queryRows(q)), f.args...)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, idsOf(tasks, "lead_id"))
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"total": total, "sent": len(tasks), "records": map[string]any{"tasks": tasks, "leads": leads}})
	return nil
}

// myDeals is GET /api/v1/deals?team_id=&id=&rows=: the deals board, open deals first, with each stage's count, offers and fees; or one deal.
func (s *server) myDeals(q *req) error {
	if q.sc.external() || !q.sc.can("finance") {
		return forbidden("Deal financials are outside your role.")
	}
	f := reach(q.sc)
	f.and(`l.archived_at IS NULL`)
	for _, by := range []struct{ key, what, column string }{{"team_id", "a team's", "l.team_id"}, {"id", "a deal's", "d.id"}} {
		id, err := queryID(q, by.key, by.what)
		if err != nil {
			return err
		}
		if id != "" {
			f.and(by.column + " = " + f.value(id) + "::uuid")
		}
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	from := ` FROM deals d JOIN leads l ON l.id = d.lead_id WHERE ` + f.where
	stages, err := queryJSON(ctx, tx, `SELECT jsonb_build_object('stage', d.stage, 'count', count(*), 'amount', coalesce(sum(d.amount), 0), 'fee', coalesce(sum(d.fee), 0))`+from+` GROUP BY d.stage`, f.args...)
	if err != nil {
		return err
	}
	var total int64
	if err = tx.QueryRow(ctx, `SELECT count(*)`+from, f.args...).Scan(&total); err != nil {
		return err
	}
	deals, err := queryJSON(ctx, tx, `SELECT to_jsonb(d)`+from+` ORDER BY (d.stage LIKE 'Closed%'), d.close_date NULLS FIRST, d.id LIMIT `+strconv.Itoa(queryRows(q)), f.args...)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, idsOf(deals, "lead_id"))
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"total": total, "sent": len(deals), "stages": stages, "records": map[string]any{"deals": deals, "leads": leads}})
	return nil
}

// handoffReach starts a filter from the handoffs (h) of the leads (l) the person sees, of one team or all of them.
func handoffReach(sc scope, team string) filter {
	f := reach(sc)
	f.and(`l.archived_at IS NULL`)
	if team != "" {
		f.and(`l.team_id = ` + f.value(team) + `::uuid`)
	}
	return f
}

// myHandoffs is GET /api/v1/handoffs?status=Requested|Accepted|Declined&team_id=&rows=: the Handoffs page, those still waiting first, then
// the latest.
func (s *server) myHandoffs(q *req) error {
	if q.sc.external() {
		return forbidden("Handoffs are between the people of the agency.")
	}
	team, err := queryID(q, "team_id", "a team's")
	if err != nil {
		return err
	}
	f := handoffReach(q.sc, team)
	switch status := q.r.URL.Query().Get("status"); status {
	case "":
	case "Requested", "Accepted", "Declined":
		f.and(`h.status = ` + f.value(status))
	default:
		return bad("status is Requested, Accepted or Declined.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	from := ` FROM handoffs h JOIN leads l ON l.id = h.lead_id WHERE ` + f.where
	var total int64
	if err = tx.QueryRow(ctx, `SELECT count(*)`+from, f.args...).Scan(&total); err != nil {
		return err
	}
	handoffs, err := queryJSON(ctx, tx, `SELECT to_jsonb(h)`+from+` ORDER BY (h.status = 'Requested') DESC, h.created_at DESC, h.id LIMIT `+strconv.Itoa(queryRows(q)), f.args...)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, idsOf(handoffs, "lead_id"))
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"total": total, "sent": len(handoffs), "records": map[string]any{"handoffs": handoffs, "leads": leads}})
	return nil
}

// myMenu is GET /api/v1/menu?team_id=: how many open tasks and waiting handoffs the menu and the bell show, with the first few the bell
// lists. The team does not narrow tasks: it does not on the Tasks page either.
func (s *server) myMenu(q *req) error {
	if q.sc.external() {
		return forbidden("A client's menu counts what is shared with them.")
	}
	team, err := queryID(q, "team_id", "a team's")
	if err != nil {
		return err
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, dayEnd, _ := agencyDay(ctx, tx, s.now())

	t := taskReach(q.sc)
	t.and(`t.done_at IS NULL`)
	fromTasks := ` FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE ` + t.where
	tasks, err := queryJSON(ctx, tx, `SELECT to_jsonb(t)`+fromTasks+` ORDER BY t.due_at, t.id LIMIT 4`, t.args...)
	if err != nil {
		return err
	}
	var open, due, waiting int64
	end := t.value(dayEnd)
	if err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE t.due_at < `+end+`)`+fromTasks, t.args...).Scan(&open, &due); err != nil {
		return err
	}

	h := handoffReach(q.sc, team)
	h.and(`h.status = 'Requested'`)
	fromHandoffs := ` FROM handoffs h JOIN leads l ON l.id = h.lead_id WHERE ` + h.where
	if err = tx.QueryRow(ctx, `SELECT count(*)`+fromHandoffs, h.args...).Scan(&waiting); err != nil {
		return err
	}
	handoffs, err := queryJSON(ctx, tx, `SELECT to_jsonb(h)`+fromHandoffs+` ORDER BY h.created_at DESC, h.id LIMIT 2`, h.args...)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, append(idsOf(tasks, "lead_id"), idsOf(handoffs, "lead_id")...))
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"tasks": open, "tasks_due": due, "handoffs": waiting,
		"records": map[string]any{"tasks": tasks, "handoffs": handoffs, "leads": leads}})
	return nil
}

// myReport is GET /api/v1/reports/mine?team_id=: the Reports page's totals, and what each source brought (the 500 biggest).
func (s *server) myReport(q *req) error {
	if q.sc.external() {
		return forbidden("A client's report covers the records shared with them.")
	}
	team, err := queryID(q, "team_id", "a team's")
	if err != nil {
		return err
	}
	f := reach(q.sc)
	f.and(`l.archived_at IS NULL`)
	if team != "" {
		f.and(`l.team_id = ` + f.value(team) + `::uuid`)
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	type source struct {
		Source    string `json:"source"`
		Leads     int64  `json:"leads"`
		Ready     int64  `json:"ready"`
		Qualified int64  `json:"qualified"`
		Deals     int64  `json:"deals"`
	}
	sources, stages := map[string]*source{}, map[string]int64{}
	var total int64
	counted, err := tx.Query(ctx, `SELECT l.source, l.stage, count(*), count(*) FILTER (WHERE l.verdict = 'Ready to call' AND NOT l.do_not_call) FROM leads l WHERE `+f.where+` GROUP BY 1, 2`, f.args...)
	if err != nil {
		return err
	}
	for counted.Next() {
		var name, stage string
		var n, ready int64
		if err = counted.Scan(&name, &stage, &n, &ready); err != nil {
			counted.Close()
			return err
		}
		row := sources[name]
		if row == nil {
			row = &source{Source: name}
			sources[name] = row
		}
		row.Leads += n
		row.Ready += ready
		if stage == "Qualified" {
			row.Qualified += n
		}
		stages[stage] += n
		total += n
	}
	counted.Close()
	if err = counted.Err(); err != nil {
		return err
	}

	var pipeline float64
	if q.sc.can("finance") {
		deals, err := tx.Query(ctx, `SELECT l.source, count(*), coalesce(sum(d.amount), 0)::float8 FROM deals d JOIN leads l ON l.id = d.lead_id WHERE `+f.where+` GROUP BY 1`, f.args...)
		if err != nil {
			return err
		}
		for deals.Next() {
			var name string
			var n int64
			var amount float64
			if err = deals.Scan(&name, &n, &amount); err != nil {
				deals.Close()
				return err
			}
			if row := sources[name]; row != nil {
				row.Deals = n
			}
			pipeline += amount
		}
		deals.Close()
		if err = deals.Err(); err != nil {
			return err
		}
	}

	// The team does not narrow tasks: it does not on the Tasks page either.
	var open, done int64
	t := taskReach(q.sc)
	if err = tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE t.done_at IS NULL), count(*) FILTER (WHERE t.done_at IS NOT NULL) FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE `+t.where, t.args...).Scan(&open, &done); err != nil {
		return err
	}

	rows := make([]*source, 0, len(sources))
	for _, row := range sources {
		rows = append(rows, row)
	}
	slices.SortFunc(rows, func(a, b *source) int {
		if a.Leads != b.Leads {
			return int(b.Leads - a.Leads)
		}
		return strings.Compare(a.Source, b.Source)
	})
	writeJSON(q.w, http.StatusOK, map[string]any{"leads": map[string]any{"total": total, "stages": stages}, "sources": rows[:min(len(rows), 500)],
		"tasks": map[string]any{"open": open, "done": done}, "pipeline": pipeline})
	return nil
}
