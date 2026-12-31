package crm

// What the Tasks, Calendar, Calls, Deals, Handoffs and Reports pages and the menu's counts show, asked for a page at a time. Like the Overview (overview_mine.go), they used to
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
	mux.Handle("GET /api/v1/calls", s.member(s.myCalls))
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

// between keeps what falls from the moment in the address's from to the one in its to, and tells whether either was given.
func (f *filter) between(q *req, column string) (bool, error) {
	dated := false
	for _, edge := range []struct{ key, test string }{{"from", " >= "}, {"to", " < "}} {
		given := q.r.URL.Query().Get(edge.key)
		if given == "" {
			continue
		}
		at, err := time.Parse(time.RFC3339, given)
		if err != nil {
			return false, bad(edge.key + " is a moment, like 2026-12-01T00:00:00Z.")
		}
		f.and(column + edge.test + f.value(at))
		dated = true
	}
	return dated, nil
}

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
	dated, err := f.between(q, "t.due_at")
	if err != nil {
		return err
	}
	if dated {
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

// myCalls is GET /api/v1/calls?from=&to=&outcome=&agent=&direction=incoming|outgoing&q=&rows=: the Calls page's log, latest first, of
// every lead the person works with. agent is a person's id, or the name on calls that came with a name alone (an imported history).
// With the calls come how many reached a person, the outcomes and people to choose from, and, when there are more calls than were sent, the moment of the oldest one
// sent: what the page holds from before then may have gaps, so it lists nothing older.
func (s *server) myCalls(q *req) error {
	if q.sc.external() {
		return forbidden("A client sees the calls shared with them on their leads.")
	}
	query := q.r.URL.Query()
	f := reach(q.sc)
	f.and(`l.archived_at IS NULL`)
	everything, args := f.where, slices.Clone(f.args)
	dated, err := f.between(q, "c.occurred_at")
	if err != nil {
		return err
	}
	outcome, agent, direction, term := query.Get("outcome"), query.Get("agent"), query.Get("direction"), strings.TrimSpace(query.Get("q"))
	if len(outcome) > 100 || len(agent) > 200 || len(term) > 100 {
		return bad("That search is too long.")
	}
	if outcome != "" {
		f.and(`c.outcome = ` + f.value(outcome))
	}
	if validID(agent) {
		f.and(`c.agent_id = ` + f.value(agent) + `::uuid`)
	} else if agent != "" {
		f.and(`c.agent_id IS NULL AND c.agent_label = ` + f.value(agent))
	}
	switch direction {
	case "":
	case "incoming", "outgoing":
		f.and(`c.details->>'direction' = ` + f.value(direction))
	default:
		return bad("direction is incoming or outgoing.")
	}
	const phone = `cw_phone_for(c.phone, ` + joinedLead + `)` // as the person may see it: a search must not find out a number that is hidden from them
	if term != "" {
		found := `strpos(lower(concat_ws(' ', l.name, ` + phone + `, c.outcome, c.notes)), lower(` + f.value(term) + `)) > 0`
		if digits := phoneDigits(term); digits != "" {
			found += ` OR strpos(regexp_replace(` + phone + `, '\D', '', 'g'), ` + f.value(digits) + `) > 0`
		}
		f.and(`(` + found + `)`)
	}

	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// One pass over all of them gives what there is to choose from, and the total when nothing was chosen.
	groups, err := tx.Query(ctx, `SELECT c.outcome, coalesce(c.agent_id::text, ''), max(c.agent_label), count(*), count(*) FILTER (WHERE c.meaning = 'reached')
		FROM call_events c JOIN leads l ON l.id = c.lead_id WHERE `+everything+`
		GROUP BY c.outcome, c.agent_id, CASE WHEN c.agent_id IS NULL THEN c.agent_label END ORDER BY 3, 2`, args...)
	if err != nil {
		return err
	}
	var total, reached int64
	outcomes, callers, listed := []string{}, []map[string]string{}, map[string]bool{}
	for groups.Next() {
		var was, id, name string
		var n, spoke int64
		if err = groups.Scan(&was, &id, &name, &n, &spoke); err != nil {
			groups.Close()
			return err
		}
		total, reached = total+n, reached+spoke
		if was != "" && !slices.Contains(outcomes, was) {
			outcomes = append(outcomes, was)
		}
		if id == "" {
			id = name
		}
		if id != "" && !listed[id] {
			listed[id] = true
			callers = append(callers, map[string]string{"id": id, "name": name})
		}
	}
	groups.Close()
	if err = groups.Err(); err != nil {
		return err
	}
	slices.Sort(outcomes)

	from := ` FROM call_events c JOIN leads l ON l.id = c.lead_id WHERE ` + f.where
	if dated || outcome != "" || agent != "" || direction != "" || term != "" {
		if err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE c.meaning = 'reached')`+from, f.args...).Scan(&total, &reached); err != nil {
			return err
		}
	}
	calls, err := queryJSON(ctx, tx, `SELECT `+callAs(joinedLead)+from+`
		ORDER BY c.occurred_at DESC, c.id LIMIT `+strconv.Itoa(queryRows(q)), f.args...)
	if err != nil {
		return err
	}
	leads, err := leadRecords(ctx, tx, q.sc, idsOf(calls, "lead_id"))
	if err != nil {
		return err
	}
	answer := map[string]any{"total": total, "reached": reached, "sent": len(calls), "outcomes": outcomes, "callers": callers, "records": map[string]any{"calls": calls, "leads": leads}}
	if n := len(calls); int64(n) < total && n > 0 {
		var last struct {
			At time.Time `json:"occurred_at"`
		}
		if err = json.Unmarshal(calls[n-1], &last); err != nil {
			return err
		}
		answer["oldest"] = last.At
	}
	writeJSON(q.w, http.StatusOK, answer)
	return nil
}

// phoneDigits are the digits of a search that can be part of a phone number, however it was typed, or "" when it is not one.
func phoneDigits(term string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, term)
	if len(digits) < 3 || strings.Trim(term, "0123456789+()-. ") != "" {
		return ""
	}
	return digits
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

// callTalk is how long the two sides of a call (c) talked, in seconds, where the dialer measured it.
const callTalk = `CASE WHEN c.details->>'talk_seconds' ~ '^[0-9]+(\.[0-9]+)?$' AND c.details->>'answered' IS DISTINCT FROM 'false' THEN (c.details->>'talk_seconds')::numeric ELSE 0 END`

// myReport is GET /api/v1/reports/mine?team_id=&from=&to=: the Reports page's totals, what each source brought (the 500 biggest), and the
// calls, minutes and new leads from one moment to another (all of them without). The calls are those the Calls page lists.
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
	called, added := filter{f.where, slices.Clone(f.args)}, filter{f.where, slices.Clone(f.args)}
	if _, err = called.between(q, "c.occurred_at"); err == nil {
		_, err = added.between(q, "l.created_at")
	}
	if err != nil {
		return err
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
		Calls     int64  `json:"calls"` // these three in the period
		Reached   int64  `json:"reached"`
		Seconds   int64  `json:"seconds"`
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
		deals, err := tx.Query(ctx, `SELECT l.source, count(*), coalesce(sum(d.amount) FILTER (WHERE d.stage NOT LIKE 'Closed%'), 0)::float8 FROM deals d JOIN leads l ON l.id = d.lead_id WHERE `+f.where+` GROUP BY 1`, f.args...)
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

	var period struct {
		Calls    int64 `json:"calls"`
		Reached  int64 `json:"reached"`
		Missed   int64 `json:"missed"`
		Seconds  int64 `json:"seconds"`
		NewLeads int64 `json:"new_leads"`
	}
	worked, err := tx.Query(ctx, `SELECT l.source, count(*) FILTER (WHERE c.outcome <> 'Missed call'), count(*) FILTER (WHERE c.meaning = 'reached'),
		count(*) FILTER (WHERE c.outcome = 'Missed call'), round(sum(`+callTalk+`))::bigint
		FROM call_events c JOIN leads l ON l.id = c.lead_id WHERE `+called.where+` GROUP BY 1`, called.args...)
	if err != nil {
		return err
	}
	for worked.Next() {
		var name string
		var calls, reached, missed, seconds int64
		if err = worked.Scan(&name, &calls, &reached, &missed, &seconds); err != nil {
			worked.Close()
			return err
		}
		if row := sources[name]; row != nil {
			row.Calls, row.Reached, row.Seconds = calls, reached, seconds
		}
		period.Calls, period.Reached = period.Calls+calls, period.Reached+reached
		period.Missed, period.Seconds = period.Missed+missed, period.Seconds+seconds
	}
	worked.Close()
	if err = worked.Err(); err != nil {
		return err
	}
	if period.NewLeads = total; added.where != f.where { // without dates, every lead counted above
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM leads l WHERE `+added.where, added.args...).Scan(&period.NewLeads); err != nil {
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
		"tasks": map[string]any{"open": open, "done": done}, "pipeline": pipeline, "period": period})
	return nil
}
