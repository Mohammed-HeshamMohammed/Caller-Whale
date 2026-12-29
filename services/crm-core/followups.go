package crm

// The agency's follow-up rules: what Caller Whale does by itself so a lead is not forgotten.
//   - After a voicemail or a call nobody answered, the next try is missed_call_days later (callRecord); 0 plans none.
//   - A handoff nobody decided for handoff_wait_hours becomes a task for the team's leads and deputies, or for the owner when the
//     team has none. Deciding the handoff closes that task. 0 is never.
//   - With qualified_task on, a lead that becomes qualified gets a task to start its deal.

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
)

type followUpRules struct {
	MissedCallDays   int  `json:"missed_call_days"`
	HandoffWaitHours int  `json:"handoff_wait_hours"`
	QualifiedTask    bool `json:"qualified_task"`
}

func readFollowUpRules(ctx context.Context, tx pgx.Tx) (followUpRules, error) {
	var f followUpRules
	err := tx.QueryRow(ctx, `SELECT missed_call_days, handoff_wait_hours, qualified_task FROM orgs WHERE id = cw_org()`).Scan(&f.MissedCallDays, &f.HandoffWaitHours, &f.QualifiedTask)
	return f, err
}

// followUps answers GET and PUT /api/v1/follow-up-rules. The agency's people read them; they hold for the whole agency, so someone
// who sets rules and sees all of it changes them (the owner or an admin, not one team's lead).
func (s *server) followUps(q *req) error {
	if q.sc.external() {
		return forbidden("Clients do not see the agency's rules.")
	}
	ctx := q.r.Context()
	canChange := q.sc.can("rules") && slices.Contains(q.sc.scopes, "organization")
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if q.r.Method == http.MethodPut {
		if !canChange {
			return forbidden("The owner or an admin sets the agency's follow-up rules.")
		}
		var body struct {
			MissedCallDays   *int  `json:"missed_call_days"`
			HandoffWaitHours *int  `json:"handoff_wait_hours"`
			QualifiedTask    *bool `json:"qualified_task"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		if d := body.MissedCallDays; d != nil && (*d < 0 || *d > 30) {
			return bad("Try a missed call again after 1 to 30 days, or 0 for no next try.")
		}
		if h := body.HandoffWaitHours; h != nil && (*h < 0 || *h > 336) {
			return bad("A handoff may wait 1 to 336 hours (two weeks), or 0 to tell nobody.")
		}
		if _, err := tx.Exec(ctx, `UPDATE orgs SET missed_call_days = coalesce($1, missed_call_days), handoff_wait_hours = coalesce($2, handoff_wait_hours),
			qualified_task = coalesce($3, qualified_task) WHERE id = cw_org()`, body.MissedCallDays, body.HandoffWaitHours, body.QualifiedTask); err != nil {
			return err
		}
	}
	rules, err := readFollowUpRules(ctx, tx)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"missed_call_days": rules.MissedCallDays, "handoff_wait_hours": rules.HandoffWaitHours,
		"qualified_task": rules.QualifiedTask, "can_change": canChange})
	return nil
}

// whoRuns are the people told about work left waiting in a team: its leads and deputies, without the ones left out. A lead with no
// team, or a team with nobody else, goes to the agency's owner.
func (s *server) whoRuns(ctx context.Context, org string, team *string, without ...string) ([]string, error) {
	var tell []string
	if team != nil {
		if teams, err := s.rules.teams(ctx, org); err == nil {
			for _, t := range teams {
				if t.TeamID == *team {
					tell = append(append(tell, t.leads()...), t.DeputyIDs...)
				}
			}
		}
	}
	tell = slices.DeleteFunc(tell, func(who string) bool { return slices.Contains(without, who) })
	if len(tell) == 0 {
		members, err := s.rules.members(ctx, org)
		if err != nil {
			return nil, err
		}
		for _, m := range members {
			if slices.Contains(m.Roles, "owner") || slices.Contains(m.Roles, "solo") {
				tell = append(tell, m.UserID)
			}
		}
	}
	slices.Sort(tell)
	return slices.Compact(tell), nil
}

// ownTask is a task Caller Whale itself makes, due now: the devices are told, with no person as its author.
func ownTask(ctx context.Context, tx pgx.Tx, lead, who, title string) (string, error) {
	var task string
	if err := tx.QueryRow(ctx, `INSERT INTO tasks (org_id, lead_id, assignee_id, title, type, priority, due_at) VALUES (cw_org(), $1, $2, $3, 'Task', 'High', now()) RETURNING id::text`,
		lead, who, title).Scan(&task); err != nil {
		return "", err
	}
	var seq int64
	if err := tx.QueryRow(ctx, `INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) VALUES (cw_org(), 'task', $1, $2, 'upsert') RETURNING seq`, task, lead).Scan(&seq); err != nil {
		return "", err
	}
	_, err := tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'task.created', 'entity', 'task', 'seq', $1::bigint)::text)`, seq)
	return task, err
}

// checkHandoffWaits tells about the handoffs that waited longer than their agency allows, each once.
func (s *server) checkHandoffWaits(ctx context.Context) error {
	rows, err := s.st.db.Query(ctx, `SELECT w.handoff_id::text, w.org_id::text FROM handoff_waits w JOIN orgs o ON o.id = w.org_id
		WHERE w.told_at IS NULL AND o.handoff_wait_hours > 0 AND w.asked_at <= now() - make_interval(hours => o.handoff_wait_hours) ORDER BY w.asked_at LIMIT 500`)
	if err != nil {
		return err
	}
	type due struct{ ID, Org string }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[due])
	if err != nil {
		return err
	}
	for _, d := range list {
		if err := s.tellAboutHandoff(ctx, d.Org, d.ID); err != nil {
			log.Printf("WARN handoff %s waiting: %v (tried again at the next turn)", d.ID, err)
		}
	}
	return nil
}

func (s *server) tellAboutHandoff(ctx context.Context, org, id string) error {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var lead, name, to string
	var team *string
	// Held until the tasks are in, so a decision made meanwhile finds them and closes them.
	err = tx.QueryRow(ctx, `SELECT h.lead_id::text, l.name, l.team_id::text, h.to_user::text FROM handoffs h JOIN leads l ON l.id = h.lead_id
		WHERE h.id = $1 AND h.status = 'Requested' AND l.deleted_at IS NULL FOR UPDATE OF h`, id).Scan(&lead, &name, &team, &to)
	if errors.Is(err, pgx.ErrNoRows) { // decided, or its lead is gone
		if _, err := tx.Exec(ctx, `DELETE FROM handoff_waits WHERE handoff_id = $1`, id); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if err != nil {
		return err
	}
	tell, err := s.whoRuns(ctx, org, team, to) // the one it waits for already has it
	if err != nil {
		return err
	}
	tasks := []string{}
	for _, who := range tell {
		task, err := ownTask(ctx, tx, lead, who, "The handoff of "+name+" is still waiting")
		if err != nil {
			return err
		}
		tasks = append(tasks, task)
	}
	if _, err := tx.Exec(ctx, `UPDATE handoff_waits SET told_at = now(), tasks = $2::uuid[] WHERE handoff_id = $1`, id, tasks); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// handoffDecided ends a handoff's wait and closes the tasks it made, before the lead's open tasks move to whoever accepted it.
func (r *run) handoffDecided(id, lead string) error {
	var tasks []string
	err := r.tx.QueryRow(r.ctx, `DELETE FROM handoff_waits WHERE handoff_id = $1 RETURNING tasks::text[]`, id).Scan(&tasks)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	for _, task := range tasks {
		tag, err := r.tx.Exec(r.ctx, `UPDATE tasks SET done_at = now(), version = version + 1 WHERE id = $1 AND done_at IS NULL`, task)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if err := r.record(change{entity: "task", kind: "task.completed", id: task, leadID: lead}); err != nil {
				return err
			}
		}
	}
	return nil
}

// qualified gives a lead that has just become qualified a task to start its deal, when the agency has that rule on.
func (r *run) qualified(c change) error {
	before, _ := c.before.(map[string]any)
	after, _ := c.after.(map[string]any)
	if before == nil || after["stage"] != "Qualified" || before["stage"] == "Qualified" {
		return nil
	}
	rules, err := readFollowUpRules(r.ctx, r.tx)
	if err != nil || !rules.QualifiedTask {
		return err
	}
	title := "Start the deal: " + asString(after["name"])
	var task string
	err = r.tx.QueryRow(r.ctx, `INSERT INTO tasks (org_id, lead_id, assignee_id, title, type, priority, due_at)
		SELECT cw_org(), $1, nullif($2, '')::uuid, $3, 'Task', 'High', now()
		WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE lead_id = $1 AND title = $3 AND done_at IS NULL) RETURNING id::text`, c.id, asString(after["assignee_id"]), title).Scan(&task)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // it still has the one from before
	}
	if err != nil {
		return err
	}
	return r.record(change{entity: "task", kind: "task.created", id: task, leadID: c.id})
}
