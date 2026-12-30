package crm

// Giving leads to people, following the team tree:
//
//   - The agency owner (or anyone who sees the whole workspace) may give leads to any working member: a team manager, a caller,
//     a closer, themself.
//   - A team manager may give leads to themself and to the callers and closers of the teams they run, and only leads they see.
//   - Nobody gives leads to a client or to someone suspended.
//
// A lead given to a caller or closer moves into their team, so their manager sees it; a lead given to a manager who runs one team
// moves into that team. Bulk assignment (POST /api/v1/assignments) takes picked leads, or everything matching a filter, or the
// first N of it, for one person or shared evenly between several, and runs in batches in the background (assignment_runs).

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// assignBatch is the largest batch; a run starts at assignFirstBatch and doubles from there, so the first leads (and the count the
// dialog shows) arrive within moments and a big run still moves in large batches.
const (
	assignBatch      = 5000
	assignFirstBatch = 100
)

const noTeam = "00000000-0000-0000-0000-000000000000"

// assignTarget is a person who may receive leads from the asker, and the team those leads move into ("" for none).
type assignTarget struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	TeamID string `json:"team_id"`
}

// assignTargets lists who the asking person may give leads to.
func (s *server) assignTargets(ctx context.Context, sc scope, managed []string) (map[string]assignTarget, error) {
	members, err := s.rules.members(ctx, sc.orgID)
	if err != nil {
		return nil, err
	}
	teams, err := s.rules.teams(ctx, sc.orgID)
	if err != nil {
		return nil, err
	}
	runs := map[string][]string{}    // team lead -> teams they lead
	deputises := map[string]string{} // a deputy of a team the giver leads -> that team (D260)
	for _, t := range teams {
		for _, lead := range t.leads() {
			runs[lead] = append(runs[lead], t.TeamID)
		}
		if slices.Contains(managed, t.TeamID) {
			for _, d := range t.DeputyIDs {
				if _, ok := deputises[d]; !ok {
					deputises[d] = t.TeamID
				}
			}
		}
	}
	everyone := slices.Contains(sc.scopes, "organization")
	out := map[string]assignTarget{}
	for _, m := range members {
		if len(m.Roles) == 0 || m.SuspendedAt != nil || (len(m.Roles) == 1 && m.Roles[0] == "client") {
			continue
		}
		team := teamOf(m, managed) // a caller, closer or researcher: the giver's team of theirs, else their first
		if team == "" && len(runs[m.UserID]) == 1 {
			team = runs[m.UserID][0] // a team lead who leads one team
		}
		allowed := everyone || m.UserID == sc.userID || inTeams(m, managed)
		if d, ok := deputises[m.UserID]; ok && !allowed {
			allowed, team = true, d
		}
		if allowed {
			out[m.UserID] = assignTarget{UserID: m.UserID, TeamID: team}
		}
	}
	return out, nil
}

// targetsFor is assignTargets for a request: who the asker may give leads to.
func (s *server) targetsFor(ctx context.Context, q *req) (map[string]assignTarget, error) {
	return s.assignTargets(ctx, q.sc, q.grant.ManagedTeamIDs)
}

// listAssignTargets answers GET /api/v1/assignments/targets: the people the asker may give leads to, with their names.
func (s *server) listAssignTargets(q *req) error {
	if !q.sc.can("assign") {
		writeJSON(q.w, http.StatusOK, map[string]any{"targets": []assignTarget{}})
		return nil
	}
	ctx := q.r.Context()
	targets, err := s.targetsFor(ctx, q)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(targets))
	for id := range targets {
		ids = append(ids, id)
	}
	names := map[string]string{}
	if rows, err := s.st.db.Query(ctx, `SELECT user_id::text, name FROM people WHERE user_id = ANY($1::uuid[])`, ids); err == nil {
		for rows.Next() {
			var id, name string
			if rows.Scan(&id, &name) == nil {
				names[id] = name
			}
		}
		rows.Close()
	}
	out := make([]assignTarget, 0, len(targets))
	for _, t := range targets {
		if t.Name = names[t.UserID]; t.Name == "" {
			t.Name = "Member"
		}
		out = append(out, t)
	}
	slices.SortFunc(out, func(a, b assignTarget) int { return strings.Compare(a.Name, b.Name) })
	writeJSON(q.w, http.StatusOK, map[string]any{"targets": out})
	return nil
}

// assignSelection is which leads a bulk assignment takes.
type assignSelection struct {
	IDs       []string `json:"ids"`
	Stage     string   `json:"stage"`
	ProjectID string   `json:"project_id"`
	Assignee  string   `json:"assignee"` // "unassigned", a person's id, or "" for anyone
	TeamID    string   `json:"team_id"`
	Open      bool     `json:"open"`   // leave out Closed leads
	Phone     bool     `json:"phone"`  // only leads with a phone number
	Random    bool     `json:"random"` // pick and share the leads in a random order, not the order they are kept in
}

// check says what is wrong with a selection, if anything.
func (sel assignSelection) check() error {
	if len(sel.IDs) > 100000 {
		return bad("Pick at most 100,000 leads at once, or assign by filter.")
	}
	for _, id := range append(slices.Clone(sel.IDs), sel.ProjectID, sel.TeamID) {
		if id != "" && !validID(id) {
			return bad("A lead, list or team id is not valid.")
		}
	}
	if sel.Assignee != "" && sel.Assignee != "unassigned" && !validID(sel.Assignee) {
		return bad("Filter by a person, or by unassigned leads.")
	}
	if sel.Stage != "" && !slices.Contains(leadStages, sel.Stage) {
		return bad("That is not a lead stage.")
	}
	return nil
}

// where is the selection as SQL over leads l, after what the asker may see; holders leaves out who holds them, to count by holder.
func (sel assignSelection) where(sc scope, holders bool) ([]string, []any) {
	visible, args := leadVisible(sc, "l", nil)
	where := []string{visible, "l.archived_at IS NULL"}
	add := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if len(sel.IDs) > 0 {
		where = append(where, "l.id = ANY("+add(sel.IDs)+"::uuid[])")
	}
	if sel.Stage != "" {
		where = append(where, "l.stage = "+add(sel.Stage))
	}
	if sel.Open {
		where = append(where, "l.stage <> 'Closed'")
	}
	if sel.Phone {
		where = append(where, "l.phone <> ''")
	}
	if sel.ProjectID != "" {
		where = append(where, "l.project_id = "+add(sel.ProjectID)+"::uuid")
	}
	if sel.TeamID != "" {
		where = append(where, "l.team_id = "+add(sel.TeamID)+"::uuid")
	}
	switch {
	case holders || sel.Assignee == "":
	case sel.Assignee == "unassigned":
		where = append(where, "l.assignee_id IS NULL")
	default:
		where = append(where, "l.assignee_id = "+add(sel.Assignee)+"::uuid")
	}
	return where, args
}

// listHolders answers GET /api/v1/assignments/holders: who holds the leads matching the filters (the asker sees), and how many
// each, so "Held by" offers the people who hold some and the window knows how many match before anything is given.
func (s *server) listHolders(q *req) error {
	if !q.sc.can("assign") {
		return forbidden("Your role does not give leads to people.")
	}
	query := q.r.URL.Query()
	sel := assignSelection{Stage: query.Get("stage"), ProjectID: query.Get("project"), TeamID: query.Get("team"), Open: query.Get("open") == "1", Phone: query.Get("phone") == "1"}
	if err := sel.check(); err != nil {
		return err
	}
	ctx := q.r.Context()
	where, args := sel.where(q.sc, true)
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT coalesce(l.assignee_id::text, ''), count(*) FROM leads l WHERE `+strings.Join(where, " AND ")+` GROUP BY 1`, args...)
	if err != nil {
		return err
	}
	type holder struct {
		UserID string `json:"user_id"` // empty: nobody (unassigned)
		Name   string `json:"name"`
		Count  int64  `json:"count"`
	}
	holders, ids, total := []holder{}, []string{}, int64(0)
	for rows.Next() {
		var h holder
		if err := rows.Scan(&h.UserID, &h.Count); err != nil {
			rows.Close()
			return err
		}
		total += h.Count
		holders = append(holders, h)
		if h.UserID != "" {
			ids = append(ids, h.UserID)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	names := map[string]string{}
	if len(ids) > 0 {
		if rows, err := tx.Query(ctx, `SELECT user_id::text, name FROM people WHERE user_id = ANY($1::uuid[])`, ids); err == nil {
			for rows.Next() {
				var id, name string
				if rows.Scan(&id, &name) == nil {
					names[id] = name
				}
			}
			rows.Close()
		}
	}
	for i := range holders {
		if holders[i].UserID != "" {
			if holders[i].Name = names[holders[i].UserID]; holders[i].Name == "" {
				holders[i].Name = "A former member"
			}
		}
	}
	slices.SortFunc(holders, func(a, b holder) int {
		if (a.UserID == "") != (b.UserID == "") {
			if a.UserID == "" {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	writeJSON(q.w, http.StatusOK, map[string]any{"holders": holders, "total": total})
	return nil
}

type assignScope struct {
	UserID     string   `json:"user_id"`
	Scopes     []string `json:"scopes"`
	TeamIDs    []string `json:"team_ids"`
	SeeTeams   []string `json:"see_teams,omitempty"` // missing in runs queued before step 11: then team_ids
	ProjectIDs []string `json:"project_ids"`
	Caps       []string `json:"caps"`
}

// startAssignment answers POST /api/v1/assignments: it checks the request and starts a run.
func (s *server) startAssignment(q *req) error {
	if !q.sc.can("assign") {
		return forbidden("Your role does not give leads to people.")
	}
	var body struct {
		Selection assignSelection `json:"selection"`
		To        []string        `json:"to"` // empty: make the leads unassigned
		Limit     int64           `json:"limit"`
		// Whether the agents who get them see the whole numbers (D449); left out: as it is on each lead.
		ShowNumber *bool `json:"show_number"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	sel := body.Selection
	if err := sel.check(); err != nil {
		return err
	}
	if body.Limit < 0 || body.Limit > 10000000 {
		return bad("Choose how many leads to give, or all of them.")
	}
	if len(body.To) > 200 {
		return bad("Share the leads between at most 200 people.")
	}
	ctx := q.r.Context()
	allowed, err := s.targetsFor(ctx, q)
	if err != nil {
		return err
	}
	// The leads take their new holder's team: the workspace's teams (kept in authz) are copied here first, so each one exists.
	if list, err := s.rules.teams(ctx, q.sc.orgID); err == nil {
		if err = s.copyTeams(ctx, q.sc, list); err != nil {
			return err
		}
	}
	teams := make([]string, 0, len(body.To))
	seen := map[string]bool{}
	for _, id := range body.To {
		t, ok := allowed[id]
		if !ok || seen[id] {
			return forbidden("You can give leads only to the people you manage (and not twice to the same person).")
		}
		seen[id] = true
		team := t.TeamID
		if team == "" {
			team = noTeam
		}
		teams = append(teams, team)
	}
	if body.To == nil {
		body.To = []string{}
	}
	if len(sel.IDs) == 0 && sel.Assignee != "" && sel.Assignee != "unassigned" && len(body.To) == 1 && body.To[0] == sel.Assignee {
		return bad("Those leads are already theirs. Choose someone else to give them to.")
	}
	if len(sel.IDs) == 0 && sel.Assignee == "unassigned" && len(body.To) == 0 {
		return bad("Those leads are already in the pool. Choose who to give them to.")
	}
	selection, _ := json.Marshal(sel)
	actor, _ := json.Marshal(assignScope{UserID: q.sc.userID, Scopes: q.sc.scopes, TeamIDs: q.sc.teamIDs, SeeTeams: q.sc.visibleTeams(), ProjectIDs: q.sc.projectIDs, Caps: q.sc.caps})
	var limit any
	if body.Limit > 0 {
		limit = body.Limit
	}
	var id string
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := tx.QueryRow(ctx, `INSERT INTO assignment_runs (org_id, actor_id, actor_scope, selection, targets, target_teams, limit_n, show_number)
		VALUES (cw_org(), $1, $2, $3, $4::uuid[], $5::uuid[], $6, $7) RETURNING id::text`, q.sc.userID, actor, selection, body.To, teams, limit, body.ShowNumber).Scan(&id); err != nil {
		return err
	}
	if _, err := s.jobs.InsertTx(ctx, tx, assignArgs{Org: q.sc.orgID, Run: id}, nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.assignmentReply(q, id)
}

func (s *server) assignmentReply(q *req, id string) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := queryJSON(ctx, tx, `SELECT jsonb_build_object('id', id, 'status', status, 'assigned', assigned, 'limit', limit_n, 'error', error,
		'created_at', created_at, 'finished_at', finished_at) FROM assignment_runs WHERE id = $1 AND (actor_id = $2::uuid OR $3)`, id, q.sc.userID, slices.Contains(q.sc.scopes, "organization"))
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return notFound("No such assignment.")
	}
	q.w.Header().Set("Content-Type", "application/json")
	q.w.WriteHeader(http.StatusOK)
	_, _ = q.w.Write(rows[0])
	return nil
}

// getAssignment answers GET /api/v1/assignments/{id}: how far a run got.
func (s *server) getAssignment(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return bad("Choose an assignment.")
	}
	return s.assignmentReply(q, id)
}

// runAssignment moves the selected leads to their new people, a batch at a time, each batch in its own transaction, until the
// selection or the limit runs out. A restart continues from the last batch (resumeAssignments).
func (s *server) runAssignment(ctx context.Context, org, id string) {
	for s.assignSlice(ctx, org, id, 0) {
	}
}

// assignSlice is runAssignment for the job queue: after budget (0: no limit) it stops between batches and says more is left.
func (s *server) assignSlice(ctx context.Context, org, id string, budget time.Duration) (more bool) {
	started := time.Now()
	// assignment_runs forces row security: every read and update of the run happens in a transaction set to its workspace.
	inOrg := func(sql string, args ...any) error {
		tx, err := s.st.begin(ctx, scope{orgID: org})
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		if _, err = tx.Exec(ctx, sql, args...); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	fail := func(err error) {
		if ctx.Err() != nil {
			return // the process is stopping, not failing: the work stays going and is queued again (adoptWork)
		}
		log.Printf("ERROR assignment %s: %v", id, err)
		if err := inOrg(`UPDATE assignment_runs SET status = 'failed', error = 'The leads could not all be given. Those already given stay given; try again.', finished_at = now() WHERE id = $1`, id); err != nil {
			log.Printf("ERROR marking assignment %s failed: %v", id, err)
		}
	}
	var actorRaw, selRaw []byte
	var targets, teams []string
	var limit *int64
	var assigned int64
	var cursor, cursorKey *string
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		fail(err)
		return false
	}
	err = tx.QueryRow(ctx, `SELECT actor_scope, selection, targets::text[], target_teams::text[], limit_n, assigned, cursor_id::text, cursor_key
		FROM assignment_runs WHERE id = $1 AND org_id = $2 AND status = 'running'`, id, org).Scan(&actorRaw, &selRaw, &targets, &teams, &limit, &assigned, &cursor, &cursorKey)
	tx.Rollback(ctx)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			fail(err)
		}
		return false
	}
	var actor assignScope
	var sel assignSelection
	_ = json.Unmarshal(actorRaw, &actor)
	_ = json.Unmarshal(selRaw, &sel)
	sc := scope{userID: actor.UserID, orgID: org, scopes: actor.Scopes, teamIDs: actor.TeamIDs, seeTeams: actor.SeeTeams, projectIDs: actor.ProjectIDs, caps: actor.Caps}
	after := ""
	if cursor != nil {
		after = *cursor
	}
	if sel.Random {
		after = ""
		if cursorKey != nil {
			after = *cursorKey
		}
	}
	for {
		n := min(int64(assignBatch), max(int64(assignFirstBatch), assigned))
		if limit != nil {
			if assigned >= *limit {
				break
			}
			n = min(n, *limit-assigned)
		}
		done, last, err := s.assignBatch(ctx, sc, id, sel, targets, teams, assigned, after, n)
		if err != nil {
			fail(err)
			return false
		}
		if done == 0 {
			break
		}
		assigned += done
		after = last
		if budget > 0 && time.Since(started) > budget {
			return true
		}
	}
	if err := inOrg(`UPDATE assignment_runs SET status = 'done', finished_at = now() WHERE id = $1 AND status = 'running'`, id); err != nil {
		fail(err)
		return false
	}
	s.notify(ctx, org, "assignment.done", "lead")
	// The leads went round the targets in turn, so each one's share follows from how many were given.
	shares := map[string]int64{}
	for i, to := range targets {
		if n := (assigned + int64(len(targets)-1-i)) / int64(len(targets)); n > 0 {
			shares[to] = n
		}
	}
	s.tellGiven(ctx, sc, shares, "", id)
	return false
}

// tellGiven tells people that leads were given to them, how many each (not the one who gave them). Leads given one at a time read as one
// line, which one lead opens; a run (its id) is a line of its own.
func (s *server) tellGiven(ctx context.Context, sc scope, shares map[string]int64, lead, run string) {
	send := s.noticer
	if send == nil {
		send = s.sendNotice
	}
	for to, n := range shares {
		if to == "" || to == sc.userID {
			continue
		}
		notice := map[string]any{"user_ids": []string{to}, "category": "work", "org_id": sc.orgID, "kind": "lead.assigned",
			"text": "A lead was given to you.", "link": "work/leads"}
		if n > 1 {
			notice["text"] = strconv.FormatInt(n, 10) + " leads were given to you."
		}
		if run != "" || n > 1 {
			notice["group"] = run
			if run == "" {
				notice["group"] = "given:" + lead
			}
		} else {
			notice["text_many"], notice["link"], notice["link_many"] = "{n} leads were given to you.", "work/leads/"+lead, "work/leads"
		}
		if err := send(ctx, notice); err != nil {
			log.Printf("WARN telling a person of the leads given to them: %v", err)
		}
	}
}

// bulkReason marks what a run gave in the leads' assignments; their history tells it from there (lead_history.go).
const bulkReason = "Bulk assignment"

// assignBatch gives up to n leads after the cursor, sharing them between the targets in turn (counting from `given`, so the
// shares stay even across batches). It returns how many it gave and the cursor: the last lead's id, or for a random run the last
// lead's key (md5 of its id and the run's id: a fixed random order, so a restart continues where it stopped).
func (s *server) assignBatch(ctx context.Context, sc scope, id string, sel assignSelection, targets, teams []string, given int64, after string, n int64) (int64, string, error) {
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback(ctx)
	where, args := sel.where(sc, false)
	add := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	key := "l.id::text"
	if sel.Random {
		key = "md5(l.id::text || " + add(id) + ")"
	}
	if after != "" {
		where = append(where, key+" > "+add(after))
	}
	rows, err := tx.Query(ctx, `SELECT l.id::text, coalesce(l.assignee_id::text, ''), `+key+` FROM leads l WHERE `+strings.Join(where, " AND ")+
		` ORDER BY `+key+` LIMIT `+add(n)+` FOR UPDATE OF l SKIP LOCKED`, args...)
	if err != nil {
		return 0, "", err
	}
	var ids, from, to, team []string
	last := ""
	for rows.Next() {
		var lead, was string
		if err := rows.Scan(&lead, &was, &last); err != nil {
			rows.Close()
			return 0, "", err
		}
		k := given + int64(len(ids))
		ids, from = append(ids, lead), append(from, was)
		if len(targets) == 0 {
			to, team = append(to, ""), append(team, "")
		} else {
			to, team = append(to, targets[k%int64(len(targets))]), append(team, teams[k%int64(len(targets))])
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, "", err
	}
	if len(ids) == 0 {
		return 0, "", tx.Commit(ctx)
	}
	// One statement each: the leads, their history, their open tasks, and the change feed every device pulls.
	if _, err := tx.Exec(ctx, `UPDATE leads l SET assignee_id = nullif(t.to_user, '')::uuid,
			team_id = CASE WHEN t.team = '' OR t.team = $4 OR NOT EXISTS (SELECT 1 FROM teams k WHERE k.id = t.team::uuid) THEN l.team_id ELSE t.team::uuid END,
			show_number = coalesce((SELECT show_number FROM assignment_runs WHERE id = $5), l.show_number), version = l.version + 1, updated_at = now()
		FROM unnest($1::text[], $2::text[], $3::text[]) AS t(id, to_user, team) WHERE l.id = t.id::uuid AND l.org_id = cw_org()`, ids, to, team, noTeam, id); err != nil {
		return 0, "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO assignments (org_id, lead_id, from_user, to_user, reason, actor_id)
		SELECT cw_org(), t.id::uuid, nullif(t.was, '')::uuid, nullif(t.to_user, '')::uuid, $5, $4::uuid
		FROM unnest($1::text[], $2::text[], $3::text[]) AS t(id, was, to_user)`, ids, from, to, sc.userID, bulkReason); err != nil {
		return 0, "", err
	}
	if _, err := tx.Exec(ctx, `WITH moved AS (
			UPDATE tasks k SET assignee_id = nullif(t.to_user, '')::uuid, version = k.version + 1
			FROM unnest($1::text[], $2::text[], $3::text[]) AS t(id, was, to_user)
			WHERE k.lead_id = t.id::uuid AND k.done_at IS NULL AND k.assignee_id IS NOT DISTINCT FROM nullif(t.was, '')::uuid RETURNING k.id, k.lead_id)
		INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'task', id, lead_id, 'upsert' FROM moved`, ids, from, to); err != nil {
		return 0, "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'lead', x::uuid, x::uuid, 'upsert' FROM unnest($1::text[]) AS x`, ids); err != nil {
		return 0, "", err
	}
	if sel.Random {
		if _, err := tx.Exec(ctx, `UPDATE assignment_runs SET assigned = assigned + $2, cursor_key = $3 WHERE id = $1`, id, len(ids), last); err != nil {
			return 0, "", err
		}
	} else if _, err := tx.Exec(ctx, `UPDATE assignment_runs SET assigned = assigned + $2, cursor_id = $3::uuid WHERE id = $1`, id, len(ids), last); err != nil {
		return 0, "", err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'assignment.batch', 'entity', 'lead', 'seq', 0)::text)`); err != nil {
		return 0, "", err
	}
	return int64(len(ids)), last, tx.Commit(ctx)
}
