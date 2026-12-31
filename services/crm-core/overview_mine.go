package crm

// The Overview page in one request. The page used to work its numbers out from the leads the device had downloaded, which in a big
// workspace is a small part of them: callbacks, handoffs and deals of the others were missing from it. Here they are counted over every
// lead the person sees, and only the records the page shows are sent.

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

const (
	overviewRows    = 20  // "Needs you today" rows of each kind sent unless more are asked for
	overviewMaxRows = 500 // and the most that can be asked for
)

// idsOf are the records' values under a key, in order.
func idsOf(records []json.RawMessage, key string) []string {
	out := []string{}
	for _, raw := range records {
		var m map[string]json.RawMessage
		var id string
		if json.Unmarshal(raw, &m) == nil && json.Unmarshal(m[key], &id) == nil && id != "" {
			out = append(out, id)
		}
	}
	return out
}

// myOverview is GET /api/v1/overview/mine?team_id=&rows=: what the Overview page shows this person, for all their teams or one of them.
func (s *server) myOverview(q *req) error {
	if q.sc.external() {
		return forbidden("A client's overview shows the records shared with them.")
	}
	team := q.r.URL.Query().Get("team_id")
	if team != "" && !validID(team) {
		return bad("team_id is a team's id.")
	}
	rows, _ := strconv.Atoi(q.r.URL.Query().Get("rows"))
	if rows < 1 {
		rows = overviewRows
	}
	rows = min(rows, overviewMaxRows)

	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, dayEnd, zone := agencyDay(ctx, tx, s.now())

	// $1 the person, $2 whether they see the whole workspace, $3 the end of today, $4 the team or null, then the scope's own.
	wide := slices.Contains(q.sc.scopes, "organization")
	visible, args := leadVisible(q.sc, "l", []any{nullID(q.sc.userID), wide, dayEnd, nullID(team)})
	if !strings.Contains(visible, "$") {
		args = args[:4] // the whole workspace: the scope has no values of its own
	}
	// One list of values serves every query, so every query names them all.
	const named = `($1::uuid IS NULL OR true) AND ($2::boolean IS NOT NULL) AND ($3::timestamptz IS NOT NULL) AND ($4::uuid IS NULL OR true)`
	lead := named + ` AND ` + visible + ` AND l.archived_at IS NULL AND ($4::uuid IS NULL OR l.team_id = $4)`
	open := lead + ` AND l.stage <> 'Closed'`
	reach := open + ` AND NOT l.do_not_call AND l.phone <> '' AND l.verdict NOT IN ('Wrong number', 'Do not call')`
	// The same reach as taskVisible, with the lead's own row tested instead of a query for each task. The team does not narrow tasks: it
	// does not on the Tasks page either.
	task := named + ` AND t.done_at IS NULL AND ((t.lead_id IS NULL AND (t.assignee_id = $1 OR $2)) OR (` + visible + `))`
	callback := open + ` AND NOT l.do_not_call AND l.verdict NOT IN ('Wrong number', 'Do not call') AND l.next_action_at < $3 AND NOT EXISTS (SELECT 1 FROM tasks d WHERE d.lead_id = l.id AND d.type = 'Callback' AND d.done_at IS NULL AND d.due_at < $3)`
	handoff := lead + ` AND h.status = 'Requested'`
	// A handoff waits on whoever it was sent to and on those who run the team or the agency, if they may accept one.
	mine := `false`
	if q.sc.can("accept") {
		mine = `(h.to_user = $1 OR ` + strconv.FormatBool(wide || slices.Contains(q.sc.scopes, "team")) + `)`
	}

	stages, verdicts := map[string]int64{}, map[string]int64{}
	var total int64
	counted, err := tx.Query(ctx, `SELECT l.stage, CASE WHEN l.do_not_call THEN 'Do not call' ELSE l.verdict END, count(*) FROM leads l WHERE `+lead+` GROUP BY 1, 2`, args...)
	if err != nil {
		return err
	}
	for counted.Next() {
		var stage, verdict string
		var n int64
		if err = counted.Scan(&stage, &verdict, &n); err != nil {
			counted.Close()
			return err
		}
		stages[stage] += n
		verdicts[verdict] += n
		total += n
	}
	counted.Close()
	if err = counted.Err(); err != nil {
		return err
	}

	var tasksOpen, tasksDue, callbacksDue, handoffsOpen, handoffsMine, callsTotal, dealsOpen int64
	var dealsValue float64
	for _, count := range []struct {
		sql string
		to  []any
	}{
		{`SELECT count(*), count(*) FILTER (WHERE t.due_at < $3) FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE ` + task, []any{&tasksOpen, &tasksDue}},
		{`SELECT count(*) FROM leads l WHERE ` + callback, []any{&callbacksDue}},
		{`SELECT count(*), count(*) FILTER (WHERE ` + mine + `) FROM handoffs h JOIN leads l ON l.id = h.lead_id WHERE ` + handoff, []any{&handoffsOpen, &handoffsMine}},
		{`SELECT count(*) FROM call_events c JOIN leads l ON l.id = c.lead_id WHERE ` + lead, []any{&callsTotal}},
	} {
		if err = tx.QueryRow(ctx, count.sql, args...).Scan(count.to...); err != nil {
			return err
		}
	}

	limit := ` LIMIT ` + strconv.Itoa(rows)
	found := map[string][]json.RawMessage{"deals": {}}
	for name, sql := range map[string]string{
		"due":       `SELECT to_jsonb(t) FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE ` + task + ` AND t.due_at < $3 ORDER BY t.due_at, t.id` + limit,
		"upcoming":  `SELECT to_jsonb(t) FROM tasks t LEFT JOIN leads l ON l.id = t.lead_id WHERE ` + task + ` AND t.due_at >= $3 ORDER BY t.due_at, t.id LIMIT 4`,
		"callbacks": `SELECT jsonb_build_object('id', l.id) FROM leads l WHERE ` + callback + ` ORDER BY l.next_action_at, l.id` + limit,
		"handoffs":  `SELECT to_jsonb(h) FROM handoffs h JOIN leads l ON l.id = h.lead_id WHERE ` + handoff + ` AND ` + mine + ` ORDER BY h.created_at, h.id` + limit,
		"calls":     `SELECT ` + callAs(joinedLead) + ` FROM call_events c JOIN leads l ON l.id = c.lead_id WHERE ` + lead + ` ORDER BY c.occurred_at DESC LIMIT 4`,
		"notes":     `SELECT to_jsonb(n) FROM notes n JOIN leads l ON l.id = n.lead_id WHERE ` + lead + ` AND cw_note_seen(n.visibility) ORDER BY n.occurred_at DESC LIMIT 4`,
		// "A good next conversation", in the Calls queue's order (apps/crm/src/call-queue.ts): the earliest callback whose time has come, else
		// somebody never called, the person's own first, else their or anyone's latest lead without a date, else the first callback still to
		// come. Only leads that can be called. Who was never called is looked for among the latest leads, not in all of them.
		"next": `SELECT jsonb_build_object('id', id) FROM (
			(SELECT l.id, 1 AS pick FROM leads l WHERE ` + reach + ` AND l.next_action_at <= now() ORDER BY l.next_action_at, l.id LIMIT 1)
			UNION ALL (SELECT id, 2 FROM (SELECT l.id, l.updated_at FROM leads l WHERE ` + reach + ` AND l.next_action_at IS NULL AND l.assignee_id = $1 ORDER BY l.updated_at DESC, l.id DESC LIMIT 200) o
				WHERE NOT EXISTS (SELECT 1 FROM call_events c WHERE c.lead_id = o.id) ORDER BY o.updated_at DESC, o.id DESC LIMIT 1)
			UNION ALL (SELECT id, 3 FROM (SELECT l.id, l.updated_at FROM leads l WHERE ` + reach + ` AND l.next_action_at IS NULL ORDER BY l.updated_at DESC, l.id DESC LIMIT 200) o
				WHERE NOT EXISTS (SELECT 1 FROM call_events c WHERE c.lead_id = o.id) ORDER BY o.updated_at DESC, o.id DESC LIMIT 1)
			UNION ALL (SELECT l.id, 4 FROM leads l WHERE ` + reach + ` AND l.next_action_at IS NULL AND l.assignee_id = $1 ORDER BY l.updated_at DESC, l.id DESC LIMIT 1)
			UNION ALL (SELECT l.id, 5 FROM leads l WHERE ` + reach + ` AND l.next_action_at IS NULL ORDER BY l.updated_at DESC, l.id DESC LIMIT 1)
			UNION ALL (SELECT l.id, 6 FROM leads l WHERE ` + reach + ` AND l.next_action_at > now() ORDER BY l.next_action_at, l.id LIMIT 1)
		) picks ORDER BY pick LIMIT 1`,
	} {
		if found[name], err = queryJSON(ctx, tx, sql, args...); err != nil {
			return err
		}
	}
	if q.sc.can("finance") {
		deal := lead + ` AND d.stage NOT LIKE 'Closed%'`
		if err = tx.QueryRow(ctx, `SELECT count(*), coalesce(sum(d.amount), 0)::float8 FROM deals d JOIN leads l ON l.id = d.lead_id WHERE `+deal, args...).Scan(&dealsOpen, &dealsValue); err != nil {
			return err
		}
		if found["deals"], err = queryJSON(ctx, tx, `SELECT to_jsonb(d) FROM deals d JOIN leads l ON l.id = d.lead_id WHERE `+deal+` ORDER BY d.close_date NULLS FIRST, d.id LIMIT 4`, args...); err != nil {
			return err
		}
	}

	// The leads the rows above name, as the snapshot sends them.
	wanted := append(idsOf(found["callbacks"], "id"), idsOf(found["next"], "id")...)
	for _, name := range []string{"due", "upcoming", "handoffs", "deals", "calls", "notes"} {
		wanted = append(wanted, idsOf(found[name], "lead_id")...)
	}
	records, err := leadRecords(ctx, tx, q.sc, wanted)
	if err != nil {
		return err
	}
	next := ""
	if ids := idsOf(found["next"], "id"); len(ids) > 0 {
		next = ids[0]
	}
	writeJSON(q.w, http.StatusOK, map[string]any{
		"team_id": team, "time_zone": zone.String(), "rows": rows,
		"leads": map[string]any{"total": total, "active": total - stages["Closed"], "stages": stages, "verdicts": verdicts},
		"needs": map[string]any{"total": tasksDue + callbacksDue + handoffsMine, "tasks": idsOf(found["due"], "id"),
			"callbacks": idsOf(found["callbacks"], "id"), "handoffs": idsOf(found["handoffs"], "id")},
		"tasks_open": tasksOpen, "upcoming": idsOf(found["upcoming"], "id"), "handoffs_open": handoffsOpen, "calls_total": callsTotal,
		"deals":     map[string]any{"open": dealsOpen, "value": dealsValue, "closing": idsOf(found["deals"], "id")},
		"next_lead": next,
		"records": map[string]any{"leads": records, "tasks": append(found["due"], found["upcoming"]...), "handoffs": found["handoffs"],
			"deals": found["deals"], "calls": found["calls"], "notes": found["notes"]},
	})
	return nil
}
