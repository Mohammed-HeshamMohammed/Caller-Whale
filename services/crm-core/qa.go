package crm

// QA scorecards: checklists to score calls against, and the reviews of calls with them. The owner or an admin makes the agency's
// scorecards and a team's leads their team's; whoever manages a caller reviews their calls (the people whoMayIWatch lists, never
// themself); each caller sees their own reviews and marks them seen. A call is scored with the agency's scorecards or those of a team
// its caller works in, and a review keeps the items it was scored against, so changing a scorecard later never rewrites old reviews.

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type qaItem struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Points int    `json:"points"`
}

func (s *server) qaRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/qa/scorecards", s.member(s.listScorecards))
	mux.Handle("POST /api/v1/qa/scorecards", s.member(s.saveScorecard))
	mux.Handle("PUT /api/v1/qa/scorecards/{id}", s.member(s.saveScorecard))
	mux.Handle("DELETE /api/v1/qa/scorecards/{id}", s.member(s.archiveScorecard))
	mux.Handle("GET /api/v1/qa/calls", s.member(s.callsToReview))
	mux.Handle("GET /api/v1/qa/reviews", s.member(s.listReviews))
	mux.Handle("POST /api/v1/qa/reviews", s.member(s.addReview))
	mux.Handle("POST /api/v1/qa/reviews/{id}/seen", s.member(s.seeReview))
}

// mayManageScorecard is whether this person may make or change a scorecard for this team ("" for the agency's).
func mayManageScorecard(q *req, team string) bool {
	if team == "" {
		return slices.Contains(q.sc.scopes, "organization")
	}
	return runsTeam(q.sc, q.grant, team)
}

func (s *server) listScorecards(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	cards, err := queryJSON(ctx, tx, `SELECT jsonb_build_object('id', id, 'team_id', team_id, 'name', name, 'items', items, 'created_at', created_at)
		FROM qa_scorecards WHERE archived_at IS NULL ORDER BY team_id NULLS FIRST, name`)
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"scorecards": cards, "can_make_agency": slices.Contains(q.sc.scopes, "organization"), "managed_team_ids": nonNil(q.grant.ManagedTeamIDs)})
	return nil
}

// saveScorecard answers POST /api/v1/qa/scorecards and PUT .../{id} {name, team_id, items: [{label, points}]}.
func (s *server) saveScorecard(q *req) error {
	var body struct {
		Name   string   `json:"name"`
		TeamID string   `json:"team_id"`
		Items  []qaItem `json:"items"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || len(body.Name) > 120 {
		return bad("Give the scorecard a name of up to 120 characters.")
	}
	if body.TeamID != "" && !validID(body.TeamID) {
		return bad("Choose a team.")
	}
	if len(body.Items) == 0 || len(body.Items) > 30 {
		return bad("A scorecard has from 1 to 30 items.")
	}
	for i := range body.Items {
		body.Items[i].Label = strings.TrimSpace(body.Items[i].Label)
		if body.Items[i].Label == "" || len(body.Items[i].Label) > 200 || body.Items[i].Points < 1 || body.Items[i].Points > 100 {
			return bad("Each item needs words (up to 200 characters) and 1 to 100 points.")
		}
		body.Items[i].Key = "i" + strconv.Itoa(i+1)
	}
	if !mayManageScorecard(q, body.TeamID) {
		return forbidden("The owner or an admin makes the agency's scorecards; a team's leads make their team's.")
	}
	ctx := q.r.Context()
	if body.TeamID != "" {
		teams, err := s.rules.teams(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(teams, func(t authzTeam) bool { return t.TeamID == body.TeamID }) {
			return notFound("That team is not in this workspace.")
		}
	}
	items, _ := json.Marshal(body.Items)
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	id := q.r.PathValue("id")
	if id == "" {
		if err := tx.QueryRow(ctx, `INSERT INTO qa_scorecards (org_id, team_id, name, items, created_by) VALUES (cw_org(), nullif($1, '')::uuid, $2, $3, $4) RETURNING id::text`,
			body.TeamID, body.Name, items, q.sc.userID).Scan(&id); err != nil {
			return err
		}
	} else {
		if !validID(id) {
			return bad("Choose a scorecard.")
		}
		var team string
		err := tx.QueryRow(ctx, `SELECT coalesce(team_id::text, '') FROM qa_scorecards WHERE id = $1 AND archived_at IS NULL`, id).Scan(&team)
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("That scorecard is not here.")
		}
		if err != nil {
			return err
		}
		if !mayManageScorecard(q, team) {
			return forbidden("You cannot change this scorecard.")
		}
		if _, err := tx.Exec(ctx, `UPDATE qa_scorecards SET name = $2, items = $3, team_id = nullif($4, '')::uuid WHERE id = $1`, id, body.Name, items, body.TeamID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"id": id})
	return nil
}

func (s *server) archiveScorecard(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return bad("Choose a scorecard.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var team string
	err = tx.QueryRow(ctx, `SELECT coalesce(team_id::text, '') FROM qa_scorecards WHERE id = $1 AND archived_at IS NULL`, id).Scan(&team)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That scorecard is not here.")
	}
	if err != nil {
		return err
	}
	if !mayManageScorecard(q, team) {
		return forbidden("You cannot remove this scorecard.")
	}
	if _, err := tx.Exec(ctx, `UPDATE qa_scorecards SET archived_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// reviewable is the people whose calls this person may review: those they manage, never themself.
func (s *server) reviewable(q *req) ([]string, error) {
	people, err := s.whoMayIWatch(q.r.Context(), q, nil)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, p := range people {
		if p.UserID != q.sc.userID {
			out = append(out, p.UserID)
		}
	}
	return out, nil
}

// recordingID is the dialer's own id of a call c that has a recording, "" when it has none: the page asks the dialer for a link that
// plays it, because the one kept with the call stopped working ten minutes after the call.
const recordingID = `CASE WHEN coalesce(c.details->>'recording_url', '') <> '' THEN c.operation_id::text ELSE '' END`

// callsToReview answers GET /api/v1/qa/calls?agent=&reached=1&unreviewed=1: the recent calls of the people this person manages,
// newest first, with their recording when there is one and whether this person reviewed them.
func (s *server) callsToReview(q *req) error {
	ids, err := s.reviewable(q)
	if err != nil {
		return err
	}
	if agent := q.r.URL.Query().Get("agent"); agent != "" {
		if !slices.Contains(ids, agent) {
			return forbidden("You review the calls of the people you manage.")
		}
		ids = []string{agent}
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Only calls on leads this person may read: managing a caller is no way into the leads of a team they do not run.
	args := []any{ids, q.sc.userID, q.r.URL.Query().Get("reached"), q.r.URL.Query().Get("unreviewed")}
	seen, args := leadSeen(q.sc, "l", args)
	calls, err := queryJSON(ctx, tx, `
		SELECT jsonb_build_object('id', c.id, 'lead_id', c.lead_id, 'lead_name', l.name, 'agent_id', c.agent_id, 'outcome', c.outcome, 'meaning', c.meaning,
			'occurred_at', c.occurred_at, 'recording_id', `+recordingID+`, 'talk_seconds', c.details->'talk_seconds',
			'reviewed', EXISTS (SELECT 1 FROM qa_reviews r WHERE r.call_id = c.id AND r.reviewer_id = $2::uuid))
		FROM call_events c JOIN leads l ON l.id = c.lead_id
		WHERE c.org_id = cw_org() AND c.agent_id = ANY($1::uuid[]) AND c.import_job_id IS NULL
		  AND ($3 = '' OR c.meaning = 'reached') AND ($4 = '' OR NOT EXISTS (SELECT 1 FROM qa_reviews r WHERE r.call_id = c.id))
		  AND c.occurred_at > now() - interval '30 days' AND `+seen+`
		ORDER BY c.occurred_at DESC LIMIT 100`, args...)
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"calls": calls})
	return nil
}

// addReview answers POST /api/v1/qa/reviews {call_id, scorecard_id, answers: {key: true}, comment}.
func (s *server) addReview(q *req) error {
	var body struct {
		CallID      string          `json:"call_id"`
		ScorecardID string          `json:"scorecard_id"`
		Answers     map[string]bool `json:"answers"`
		Comment     string          `json:"comment"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if !validID(body.CallID) || !validID(body.ScorecardID) {
		return bad("Choose a call and a scorecard.")
	}
	body.Comment = strings.TrimSpace(body.Comment)
	if len(body.Comment) > 4000 {
		return bad("Keep the comment under 4000 characters.")
	}
	ids, err := s.reviewable(q)
	if err != nil {
		return err
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var agent string
	var readable bool
	seen, args := leadSeen(q.sc, "l", []any{body.CallID})
	// The lead is held until the review is saved, so a change of who may read it waits for the review, or the review sees it.
	err = tx.QueryRow(ctx, `SELECT coalesce(c.agent_id::text, ''), coalesce(`+seen+`, false) FROM call_events c JOIN leads l ON l.id = c.lead_id
		WHERE c.id = $1 AND c.import_job_id IS NULL FOR SHARE OF l`, args...).Scan(&agent, &readable)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That call is not here.")
	}
	if err != nil {
		return err
	}
	if !slices.Contains(ids, agent) {
		return forbidden("You review the calls of the people you manage.")
	}
	if !readable { // a call on a lead this person may not read, as callsToReview never lists it
		return notFound("That call is not here.")
	}
	var raw []byte
	var cardTeam string
	err = tx.QueryRow(ctx, `SELECT items, coalesce(team_id::text, '') FROM qa_scorecards WHERE id = $1 AND archived_at IS NULL`, body.ScorecardID).Scan(&raw, &cardTeam)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That scorecard is not here.")
	}
	if err != nil {
		return err
	}
	if cardTeam != "" {
		members, err := s.rules.members(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(members, func(m member) bool { return m.UserID == agent })
		if i < 0 || !slices.Contains(members[i].TeamIDs, cardTeam) {
			return bad("Score this call with the agency's scorecard or one of its caller's team.")
		}
	}
	var items []qaItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return err
	}
	score, max := 0, 0
	answers := map[string]bool{}
	for _, item := range items {
		max += item.Points
		answers[item.Key] = body.Answers[item.Key]
		if body.Answers[item.Key] {
			score += item.Points
		}
	}
	stored, _ := json.Marshal(answers)
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO qa_reviews (org_id, call_id, agent_id, reviewer_id, scorecard_id, answers, score, max_score, comment, items)
		VALUES (cw_org(), $1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (call_id, reviewer_id) DO UPDATE SET scorecard_id = EXCLUDED.scorecard_id, answers = EXCLUDED.answers, score = EXCLUDED.score,
			max_score = EXCLUDED.max_score, comment = EXCLUDED.comment, items = EXCLUDED.items, created_at = now(), seen_at = NULL
		RETURNING id::text`, body.CallID, agent, q.sc.userID, body.ScorecardID, stored, score, max, body.Comment, raw).Scan(&id); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"id": id, "score": score, "max_score": max})
	return nil
}

// listReviews answers GET /api/v1/qa/reviews?agent=: a caller's own reviews, or (for whoever manages them) their people's, with
// each person's average.
func (s *server) listReviews(q *req) error {
	ids, err := s.reviewable(q)
	if err != nil {
		return err
	}
	ids = append(ids, q.sc.userID)
	// Besides those reviews, everyone sees the reviews they wrote, also of someone they no longer manage.
	agent := q.r.URL.Query().Get("agent")
	if agent != "" {
		if !validID(agent) {
			return bad("Choose a person.")
		}
		if slices.Contains(ids, agent) {
			ids = []string{agent}
		} else {
			ids = []string{} // only the reviews this person wrote of them, if any
		}
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if agent != "" && len(ids) == 0 {
		var wrote bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM qa_reviews WHERE agent_id = $1 AND reviewer_id = $2)`, agent, q.sc.userID).Scan(&wrote); err != nil {
			return err
		}
		if !wrote {
			return forbidden("You see your own reviews, those of the people you manage and those you wrote.")
		}
	}
	// The lead's name and the recording are shown to whoever may read the lead, and to the caller and the reviewer of that call, who
	// heard it; another manager of the caller sees the score and the comment of a call on a lead they may not read, not the lead.
	seen, args := leadSeen(q.sc, "l", []any{ids, q.sc.userID, agent})
	open := `(coalesce(` + seen + `, false) OR r.agent_id = $2::uuid OR r.reviewer_id = $2::uuid)`
	reviews, err := queryJSON(ctx, tx, `
		SELECT jsonb_build_object('id', r.id, 'call_id', r.call_id, 'agent_id', r.agent_id, 'reviewer_id', r.reviewer_id, 'reviewer_name', coalesce(p.name, ''), 'agent_name', coalesce(a.name, ''),
			'scorecard_id', r.scorecard_id, 'scorecard_name', s.name, 'items', coalesce(r.items, s.items), 'answers', r.answers, 'score', r.score, 'max_score', r.max_score,
			'comment', r.comment, 'created_at', r.created_at, 'seen_at', r.seen_at, 'outcome', c.outcome, 'occurred_at', c.occurred_at,
			'lead_id', CASE WHEN `+open+` THEN c.lead_id END, 'lead_name', CASE WHEN `+open+` THEN l.name ELSE '' END,
			'recording_id', CASE WHEN `+open+` THEN `+recordingID+` ELSE '' END)
		FROM qa_reviews r JOIN qa_scorecards s ON s.id = r.scorecard_id JOIN call_events c ON c.id = r.call_id JOIN leads l ON l.id = c.lead_id
		LEFT JOIN people p ON p.user_id = r.reviewer_id LEFT JOIN people a ON a.user_id = r.agent_id
		WHERE (r.agent_id = ANY($1::uuid[]) OR r.reviewer_id = $2::uuid) AND ($3 = '' OR r.agent_id::text = $3)
		ORDER BY r.created_at DESC LIMIT 200`, args...)
	if err != nil {
		return err
	}
	averages, err := queryJSON(ctx, tx, `
		SELECT jsonb_build_object('agent_id', agent_id, 'reviews', count(*), 'percent', round(100.0 * sum(score) / nullif(sum(max_score), 0)))
		FROM qa_reviews WHERE agent_id = ANY($1::uuid[]) AND created_at > now() - interval '30 days' GROUP BY agent_id`, ids)
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"reviews": reviews, "averages": averages})
	return nil
}

// seeReview answers POST /api/v1/qa/reviews/{id}/seen: the caller read their review.
func (s *server) seeReview(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return bad("Choose a review.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE qa_reviews SET seen_at = coalesce(seen_at, now()) WHERE id = $1 AND agent_id = $2::uuid`, id, q.sc.userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("That review is not yours.")
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
