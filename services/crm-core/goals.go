package crm

// Goals: a number to reach per day, week or month (calls made, people reached, leads qualified, callbacks, tasks done, leads worked)
// for the agency, a team or one person, and how far each person has come in the current period. A person's own goal comes before
// their team's, which comes before the agency's. Days, weeks (from Monday) and months are the workspace's own (orgs.timezone).
//
// Someone in more than one team gets the goal of the first of their teams that has one, the same whoever is looking. Each person
// sees only the goals that concern them or the people they may follow: the agency's, their own teams' and those people's.

import (
	"encoding/json"
	"net/http"
	"slices"
)

var goalMetrics = []string{"dials", "connects", "qualified", "callbacks", "tasks_done", "leads_worked"}
var goalPeriods = []string{"day", "week", "month"}

type goal struct {
	ID     int64  `json:"id"`
	TeamID string `json:"team_id,omitempty"`
	UserID string `json:"user_id,omitempty"`
	Metric string `json:"metric"`
	Period string `json:"period"`
	Target int    `json:"target"`
}

type goalProgress struct {
	Metric string `json:"metric"`
	Period string `json:"period"`
	Target int    `json:"target"`
	Value  int    `json:"value"`
	From   string `json:"from"` // person, team or agency: whose goal it is
}

func (s *server) goalRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/goals", s.member(s.listGoals))
	mux.Handle("PUT /api/v1/goals", s.member(s.putGoal))
}

// listGoals answers GET /api/v1/goals: the goals set, and each person this person may follow with their progress this period.
func (s *server) listGoals(q *req) error {
	ctx := q.r.Context()
	people, err := s.whoMayIWatch(ctx, q, nil)
	if err != nil {
		return err
	}
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	teams, err := s.rules.teams(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	teamsOf := map[string][]string{}
	for _, m := range members {
		teamsOf[m.UserID] = m.TeamIDs
	}
	teamExists := map[string]bool{}
	for _, t := range teams {
		teamExists[t.TeamID] = true
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id, coalesce(team_id::text, ''), coalesce(user_id::text, ''), metric, period, target FROM goals ORDER BY id`)
	if err != nil {
		return err
	}
	goals := []goal{}
	for rows.Next() {
		var g goal
		if err := rows.Scan(&g.ID, &g.TeamID, &g.UserID, &g.Metric, &g.Period, &g.Target); err != nil {
			rows.Close()
			return err
		}
		goals = append(goals, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// Only the goals this person may see, and none left behind by someone who left or a team that was removed.
	everyone := slices.Contains(q.sc.scopes, "organization")
	followed, myTeams := map[string]bool{}, map[string]bool{}
	for _, p := range people {
		followed[p.UserID] = true
		for _, t := range teamsOf[p.UserID] {
			myTeams[t] = true
		}
	}
	for _, t := range q.grant.ManagedTeamIDs {
		myTeams[t] = true
	}
	shown := goals[:0]
	for _, g := range goals {
		switch {
		case g.UserID != "":
			if _, member := teamsOf[g.UserID]; !member || !followed[g.UserID] {
				continue
			}
		case g.TeamID != "":
			if !teamExists[g.TeamID] || (!everyone && !myTeams[g.TeamID]) {
				continue
			}
		}
		shown = append(shown, g)
	}
	goals = shown

	ids := make([]string, 0, len(people))
	for _, p := range people {
		ids = append(ids, p.UserID)
	}
	// Each period's numbers so far, per person.
	values := map[string]map[string]map[string]int{} // period -> user -> metric -> value
	for _, period := range goalPeriods {
		values[period] = map[string]map[string]int{}
		if len(ids) == 0 || !slices.ContainsFunc(goals, func(g goal) bool { return g.Period == period }) {
			continue
		}
		counted, err := queryJSON(ctx, tx, `
			WITH tz AS (SELECT coalesce((SELECT timezone FROM orgs WHERE id = cw_org()), 'UTC') AS name),
			bounds AS (SELECT date_trunc($2, now() AT TIME ZONE tz.name) AT TIME ZONE tz.name AS a FROM tz),
			who AS (SELECT unnest($1::uuid[]) AS u),
			calls AS (
				SELECT c.agent_id AS u, count(*) AS dials, count(*) FILTER (WHERE c.meaning = 'reached') AS connects,
					count(*) FILTER (WHERE c.outcome = 'Callback') AS callbacks, count(DISTINCT c.lead_id) AS leads_worked
				FROM call_events c, bounds
				WHERE c.org_id = cw_org() AND c.agent_id = ANY($1::uuid[]) AND c.import_job_id IS NULL AND c.outcome <> 'Missed call' AND c.occurred_at >= bounds.a
				GROUP BY c.agent_id),
			qualified AS (
				-- A lead qualified by accepting a handoff counts for whoever handed it off, not for who accepted it (CRM-40 review). The accept
				-- and its lead change are written in one transaction, so they share the database's time.
				SELECT q.u, count(DISTINCT q.lead) AS qualified FROM (
					SELECT e.actor_id AS u, e.entity_id AS lead FROM audit_events e, bounds
					WHERE e.org_id = cw_org() AND e.actor_id = ANY($1::uuid[]) AND e.entity = 'lead' AND e.at >= bounds.a
					  AND e.after->>'stage' = 'Qualified' AND coalesce(e.before->>'stage', '') <> 'Qualified'
					  AND NOT (e.action = 'lead.assigned' AND EXISTS (SELECT 1 FROM handoffs h
						WHERE h.lead_id IN (SELECT cw_lead_family(e.entity_id)) AND h.status = 'Accepted' AND h.decided_at = e.at))
					UNION ALL
					SELECT h.from_user, h.lead_id FROM handoffs h, bounds
					WHERE h.org_id = cw_org() AND h.from_user = ANY($1::uuid[]) AND h.status = 'Accepted' AND h.decided_at >= bounds.a
					  AND EXISTS (SELECT 1 FROM audit_events e WHERE e.org_id = cw_org() AND e.entity = 'lead' AND e.entity_id IN (SELECT cw_lead_family(h.lead_id))
						AND e.action = 'lead.assigned' AND e.at = h.decided_at
						AND e.after->>'stage' = 'Qualified' AND coalesce(e.before->>'stage', '') <> 'Qualified')) q
				GROUP BY q.u),
			done AS (
				SELECT t.assignee_id AS u, count(*) AS tasks_done FROM tasks t, bounds
				WHERE t.org_id = cw_org() AND t.assignee_id = ANY($1::uuid[]) AND t.done_at >= bounds.a
				GROUP BY t.assignee_id)
			SELECT jsonb_build_object('user_id', who.u, 'dials', coalesce(calls.dials, 0), 'connects', coalesce(calls.connects, 0),
				'callbacks', coalesce(calls.callbacks, 0), 'leads_worked', coalesce(calls.leads_worked, 0),
				'qualified', coalesce(qualified.qualified, 0), 'tasks_done', coalesce(done.tasks_done, 0))
			FROM who LEFT JOIN calls ON calls.u = who.u LEFT JOIN qualified ON qualified.u = who.u LEFT JOIN done ON done.u = who.u`, ids, period)
		if err != nil {
			return err
		}
		for _, raw := range counted {
			var row map[string]any
			if err := json.Unmarshal(raw, &row); err != nil {
				return err
			}
			user, _ := row["user_id"].(string)
			values[period][user] = map[string]int{}
			for _, m := range goalMetrics {
				n, _ := row[m].(float64)
				values[period][user][m] = int(n)
			}
		}
	}

	type personGoals struct {
		watched
		Goals []goalProgress `json:"goals"`
	}
	out := []personGoals{}
	for _, p := range people {
		pg := personGoals{watched: p, Goals: []goalProgress{}}
		for _, period := range goalPeriods {
			for _, metric := range goalMetrics {
				chosen, from := pickGoal(goals, p.UserID, teamsOf[p.UserID], metric, period)
				if chosen != nil {
					pg.Goals = append(pg.Goals, goalProgress{Metric: metric, Period: period, Target: chosen.Target, Value: values[period][p.UserID][metric], From: from})
				}
			}
		}
		out = append(out, pg)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"goals": goals, "people": out, "metrics": goalMetrics, "periods": goalPeriods,
		"can_set_agency": slices.Contains(q.sc.scopes, "organization"), "managed_team_ids": nonNil(q.grant.ManagedTeamIDs)})
	return nil
}

// pickGoal is the goal that counts for one person: their own, else the first of their teams' (in their teams' order), else the
// agency's. from says whose it is.
func pickGoal(goals []goal, user string, teams []string, metric, period string) (*goal, string) {
	var agency *goal
	teamGoal := map[string]*goal{}
	for i := range goals {
		g := &goals[i]
		if g.Metric != metric || g.Period != period {
			continue
		}
		switch {
		case g.UserID == user:
			return g, "person"
		case g.UserID == "" && g.TeamID != "":
			teamGoal[g.TeamID] = g
		case g.UserID == "" && g.TeamID == "":
			agency = g
		}
	}
	for _, t := range teams {
		if g := teamGoal[t]; g != nil {
			return g, "team"
		}
	}
	if agency != nil {
		return agency, "agency"
	}
	return nil, ""
}

// putGoal answers PUT /api/v1/goals {team_id | user_id | neither, metric, period, target}: sets a goal, or with target 0 removes it.
func (s *server) putGoal(q *req) error {
	var body struct {
		TeamID string `json:"team_id"`
		UserID string `json:"user_id"`
		Metric string `json:"metric"`
		Period string `json:"period"`
		Target int    `json:"target"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if !slices.Contains(goalMetrics, body.Metric) || !slices.Contains(goalPeriods, body.Period) {
		return bad("Choose what to count (calls, reached, qualified, callbacks, tasks done or leads worked) and a day, week or month.")
	}
	if body.Target < 0 || body.Target > 100000 {
		return bad("Choose a goal from 1 to 100000, or 0 to remove it.")
	}
	if body.TeamID != "" && body.UserID != "" {
		return bad("A goal is for the agency, one team or one person.")
	}
	ctx := q.r.Context()
	everyone := slices.Contains(q.sc.scopes, "organization")
	switch {
	case body.UserID != "":
		if !validID(body.UserID) {
			return bad("Choose a person.")
		}
		members, err := s.rules.members(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(members, func(m member) bool { return m.UserID == body.UserID })
		if i < 0 {
			return notFound("That person is not in this workspace.")
		}
		if roles := members[i].Roles; len(roles) == 0 || (len(roles) == 1 && roles[0] == "client") {
			return bad("A client has no goals: they make no calls here.")
		}
		if !everyone && !inTeams(members[i], q.grant.ManagedTeamIDs) {
			return forbidden("A team's leads set goals for their own people; the owner or an admin for anyone.")
		}
	case body.TeamID != "":
		if !validID(body.TeamID) {
			return bad("Choose a team.")
		}
		if !runsTeam(q.sc, q.grant, body.TeamID) {
			return forbidden("A team's leads, an admin or the owner set its goals.")
		}
		teams, err := s.rules.teams(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(teams, func(t authzTeam) bool { return t.TeamID == body.TeamID }) {
			return notFound("That team is not in this workspace.")
		}
	default:
		if !everyone {
			return forbidden("Only the owner or an admin sets the agency's goals.")
		}
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if body.Target == 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM goals WHERE coalesce(team_id::text, '') = $1 AND coalesce(user_id::text, '') = $2 AND metric = $3 AND period = $4`,
			body.TeamID, body.UserID, body.Metric, body.Period); err != nil {
			return err
		}
	} else if _, err := tx.Exec(ctx, `-- Two people setting the same goal at once: one waits for the other, and the last one stays.
		INSERT INTO goals (org_id, team_id, user_id, metric, period, target, set_by) VALUES (cw_org(), nullif($1, '')::uuid, nullif($2, '')::uuid, $3, $4, $5, $6)
		ON CONFLICT (org_id, coalesce(team_id::text, ''), coalesce(user_id::text, ''), metric, period) DO UPDATE SET target = EXCLUDED.target, set_by = EXCLUDED.set_by, set_at = now()`,
		body.TeamID, body.UserID, body.Metric, body.Period, body.Target, q.sc.userID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
