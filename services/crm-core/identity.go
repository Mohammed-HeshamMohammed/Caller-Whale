package crm

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// me is who the person is here: their workspaces, what they may do in the one they are working in, and whether it is usable.
// It answers even when the workspace refuses them (second step, payment), so the app can tell them what to do.
func (s *server) me(q *req) error {
	ctx := q.r.Context()
	ppl, err := s.rules.people(ctx, q.c.Sub)
	if err != nil {
		return err
	}
	// Caller Whale's own owner, cofounder and system admins work in a workspace of their own, opened for them the first time (and
	// only after their second step), the way the old server did. Everyone else is given a workspace by an owner or by an invitation.
	if len(ppl.Workspaces) == 0 && q.c.SecondFactor && slices.Contains([]string{"owner", "cofounder", "system_admin"}, ppl.PlatformRole) {
		if err = s.rules.open(ctx, staffWorkspaceID(q.c.Sub), q.c.Sub, "owner"); err != nil {
			return err
		}
		if ppl, err = s.rules.people(ctx, q.c.Sub); err != nil {
			return err
		}
	}
	chosen := q.r.Header.Get("x-callerwhale-org")
	var lastOrg sql.NullString
	var lastAt sql.NullTime
	var current *workspaceRoles
	for i := range ppl.Workspaces {
		w := &ppl.Workspaces[i]
		s.remember(ctx, q.c, w.OrgID)
		if w.BusinessOwner {
			// A workspace nobody has named yet is called after the person who opened it.
			_, _ = s.st.db.Exec(ctx, `UPDATE orgs SET name = $2 WHERE id = $1 AND name = 'Workspace'`, w.OrgID, label(q.c)+"'s workspace")
		}
		if w.OrgID == chosen {
			current = w
		}
	}
	orgs := []map[string]any{}
	rows, err := s.st.db.Query(ctx, `SELECT id::text, name, timezone, missed_call_days FROM orgs WHERE id = ANY($1::uuid[]) ORDER BY name`, orgIDs(ppl.Workspaces))
	if err != nil {
		return err
	}
	defer rows.Close()
	owned := map[string]string{} // the agencies this person owns, by name, for invitations to name them
	for rows.Next() {
		var id, name, timezone string
		var missedCallDays int
		if err = rows.Scan(&id, &name, &timezone, &missedCallDays); err != nil {
			return err
		}
		orgs = append(orgs, map[string]any{"id": id, "name": name, "timezone": timezone, "missed_call_days": missedCallDays})
		for _, w := range ppl.Workspaces {
			if w.OrgID == id && w.BusinessOwner {
				owned[id] = name
			}
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for id, name := range owned {
		s.shareOrgName(ctx, id, name)
	}
	if err = s.st.db.QueryRow(ctx, `SELECT last_org_id::text, last_org_at FROM people WHERE user_id = $1`, q.c.Sub).Scan(&lastOrg, &lastAt); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if chosen == "" && lastOrg.Valid {
		chosen = lastOrg.String
		for i := range ppl.Workspaces {
			if ppl.Workspaces[i].OrgID == chosen {
				current = &ppl.Workspaces[i]
			}
		}
	}
	if current == nil && len(orgs) > 0 {
		first := orgs[0]["id"].(string)
		for i := range ppl.Workspaces {
			if ppl.Workspaces[i].OrgID == first {
				current = &ppl.Workspaces[i]
			}
		}
	}
	if current != nil && q.r.Header.Get("x-callerwhale-org") == current.OrgID {
		if _, err = s.st.db.Exec(ctx, `UPDATE people SET last_org_id = $2, last_org_at = now() WHERE user_id = $1`, q.c.Sub, current.OrgID); err != nil {
			return err
		}
		lastAt = sql.NullTime{Time: s.now(), Valid: true}
	}
	body := map[string]any{
		"user":              map[string]any{"id": q.c.Sub, "email": q.c.Email, "name": label(q.c), "sign_in": q.c.Provider},
		"organizations":     orgs,
		"last_workspace_at": nil,
		"platform_role":     nilIfEmpty(ppl.PlatformRole), "platform_admin": ppl.PlatformRole != "",
		"organization_id": nil, "roles": []string{}, "capabilities": []string{}, "scopes": []string{}, "team_ids": []string{}, "managed_team_ids": []string{},
		"access_revision": 0,
		"mfa":             map[string]any{"required": false, "enrolled": false, "passed": q.c.SecondFactor},
		"subscription":    map[string]any{"plan": "", "status": "active", "usable": true, "reason": nil},
	}
	if lastAt.Valid {
		body["last_workspace_at"] = lastAt.Time
	}
	if current != nil {
		g, err := s.rules.grant(ctx, q.c.Sub, current.OrgID, q.c.SecondFactor)
		if err != nil {
			return err
		}
		body["organization_id"], body["roles"] = current.OrgID, current.Roles
		body["carrier"] = s.carrierFor(ctx, current.OrgID) // texting and importing wait for the carriers, calling does not (D314, D431)
		switch {
		case g.Allowed:
			body["capabilities"], body["scopes"], body["team_ids"] = nonNil(g.Capabilities), nonNil(g.Scopes), nonNil(g.TeamIDs)
			body["managed_team_ids"] = nonNil(g.ManagedTeamIDs) // the teams this person leads: with team_ids, what the CRM's team switch offers (D114)
			body["access_revision"] = accessRevision(g)
		case g.Code == "second_step_required":
			body["mfa"] = map[string]any{"required": true, "enrolled": false, "passed": false}
		default: // suspended, payment_required, not_member: usable is false and the reason says why
			body["subscription"] = map[string]any{"plan": "", "status": g.Code, "usable": false, "reason": g.Reason}
		}
	}
	writeJSON(q.w, 200, body)
	return nil
}

func orgIDs(w []workspaceRoles) []string {
	ids := []string{}
	for _, x := range w {
		if validID(x.OrgID) {
			ids = append(ids, x.OrgID)
		}
	}
	return ids
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// account is the person's own record and whether their email is confirmed. Invitations, credits and downloads are not here.
func (s *server) account(q *req) error {
	writeJSON(q.w, 200, map[string]any{
		"person":       map[string]any{"id": q.c.Sub, "email": q.c.Email, "name": label(q.c), "email_verified": q.c.EmailVerified},
		"staff":        nil,
		"access":       nil,
		"can_download": false,
		"release":      nil,
	})
	return nil
}

// directory lists the workspace's people with their roles and teams. External clients see nobody.
func (s *server) directory(q *req) error {
	if q.sc.external() {
		writeJSON(q.w, 200, []any{})
		return nil
	}
	ctx := q.r.Context()
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	// Everyone in the agency sees who is in it, with roles and teams (D53, D54, D334). An email shows only to the owner and admins,
	// to the person's own team leads, and to the person (D371).
	everyone := slices.Contains(q.sc.scopes, "organization")
	names, avatars, emails, tags := map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}
	ids := make([]string, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.UserID)
	}
	rows, err := s.st.db.Query(ctx, `SELECT user_id::text, name, avatar, email, tag FROM people WHERE user_id = ANY($1::uuid[])`, onlyIDs(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, avatar, email, tag string
		if err = rows.Scan(&id, &name, &avatar, &email, &tag); err != nil {
			return err
		}
		names[id], avatars[id], emails[id], tags[id] = name, avatar, email, tag
	}
	out := make([]map[string]any, 0, len(members))
	for _, m := range members {
		name := names[m.UserID]
		if name == "" {
			name = "Member"
		}
		// The tag tells two people of the same name apart; the screens show it only when two names on screen are the same (D187).
		entry := map[string]any{"id": m.UserID, "name": name, "tag": tags[m.UserID], "avatar": avatars[m.UserID], "roles": nonNil(m.Roles), "team_ids": nonNil(m.TeamIDs), "sign_in": nil}
		if everyone || m.UserID == q.sc.userID || inTeams(m, q.grant.ManagedTeamIDs) {
			entry["email"] = emails[m.UserID]
		}
		out = append(out, entry)
	}
	slices.SortFunc(out, func(a, b map[string]any) int { return strings.Compare(a["name"].(string), b["name"].(string)) })
	writeJSON(q.w, 200, out)
	return nil
}

func onlyIDs(ids []string) []string {
	keep := []string{}
	for _, id := range ids {
		if validID(id) {
			keep = append(keep, id)
		}
	}
	return keep
}

// teams lists the workspace's teams. authz holds the tree (each team and its manager); the CRM keeps a copy of the names so its
// leads can point at a team, refreshed here from authz each time the list is read.
func (s *server) teams(q *req) error {
	if q.sc.external() { // a client's person sees the leads shared with them, not how the agency is organised
		writeJSON(q.w, 200, []any{})
		return nil
	}
	ctx := q.r.Context()
	managers := map[string]string{}
	if listed, err := s.rules.teams(ctx, q.sc.orgID); err == nil {
		if err := s.copyTeams(ctx, q.sc, listed); err != nil {
			return err
		}
		for _, t := range listed {
			if leads := t.leads(); len(leads) > 0 {
				managers[t.TeamID] = leads[0]
			}
		}
	} else {
		log.Printf("WARN reading the teams from authz: %v", err)
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := queryJSON(ctx, tx, `SELECT to_jsonb(t) || jsonb_build_object('manager_id', coalesce(($1::jsonb)->>(t.id::text), '')) FROM teams t ORDER BY name`, managers)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, rows)
	return nil
}

type named struct {
	Name                string   `json:"name"`
	QualificationFields []string `json:"qualification_fields"`
	// A list's client and who supplied it (D126); none: the agency's own business, supplied by the agency.
	ClientID   string `json:"client_id"`
	SuppliedBy string `json:"supplied_by"`
}

func (s *server) createTeam(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only an administrator creates teams.")
	}
	var body named
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || len(name) > 100 {
		return bad("Name the team (up to 100 characters).")
	}
	ctx := q.r.Context()
	// The team is made in authz first (it holds the tree), then copied here under the same id.
	id := randomID()
	if err := s.rules.putTeam(ctx, q.sc.orgID, id, name, q.sc.userID, q.c.SecondFactor); err != nil {
		return err
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rec, err := queryJSON(ctx, tx, `INSERT INTO teams (id, org_id, name) VALUES ($2, cw_org(), $1) ON CONFLICT (org_id, name) DO UPDATE SET name = EXCLUDED.name RETURNING to_jsonb(teams.*)`, name, id)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, rec[0])
	return nil
}

// projects lists the lists of work the person can see: all of them for an organization-wide role, otherwise their projects
// and the ones holding a lead they may see.
func (s *server) projects(q *req) error {
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if slices.Contains(q.sc.scopes, "organization") { // sees every list: none of the checks below apply, so none are planned
		rows, err := queryJSON(ctx, tx, `SELECT to_jsonb(p) FROM projects p WHERE p.deleted_at IS NULL ORDER BY p.name`)
		if err != nil {
			return err
		}
		writeJSON(q.w, 200, rows)
		return nil
	}
	// The same reach as cw_visible_lead, one indexed check per kind of reach: asking cw_visible_lead lead by lead read every lead of a
	// list a person could not see, which took longer than the app waits for a team leader in a large agency.
	rows, err := queryJSON(ctx, tx, `WITH me AS (
		  SELECT nullif(current_setting('cw.user_id', true), '')::uuid AS id,
		         string_to_array(coalesce(current_setting('cw.scopes', true), ''), ',') AS scopes)
		SELECT to_jsonb(p) FROM projects p, me
		WHERE p.deleted_at IS NULL AND (p.id = ANY(cw_uuids('cw.project_ids'))
		   OR ('team' = ANY(me.scopes) AND EXISTS (SELECT 1 FROM leads l
		        WHERE l.project_id = p.id AND l.deleted_at IS NULL AND l.team_id = ANY(cw_uuids('cw.team_ids'))))
		   OR ('own' = ANY(me.scopes) AND (
		        EXISTS (SELECT 1 FROM leads l WHERE l.project_id = p.id AND l.deleted_at IS NULL AND l.assignee_id = me.id)
		     OR EXISTS (SELECT 1 FROM handoffs h JOIN leads l ON l.id = h.lead_id
		        WHERE h.to_user = me.id AND h.status = 'Requested' AND l.project_id = p.id AND l.deleted_at IS NULL)))
		   OR ('shared' = ANY(me.scopes) AND (
		        EXISTS (SELECT 1 FROM lead_shares s JOIN leads l ON l.id = s.lead_id
		        WHERE s.user_id = me.id AND l.project_id = p.id AND l.deleted_at IS NULL)
		     OR EXISTS (SELECT 1 FROM client_members cm JOIN leads l ON l.client_id = cm.client_id
		        WHERE cm.user_id = me.id AND l.shared_with_client AND l.project_id = p.id AND l.deleted_at IS NULL))))
		ORDER BY p.name`)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, rows)
	return nil
}

func (s *server) createProject(q *req) error {
	if !q.sc.can("import") {
		return forbidden("Your role cannot create lists.")
	}
	var body named
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	name := strings.TrimSpace(body.Name)
	if name == "" || len(name) > 200 {
		return bad("Name the list (up to 200 characters).")
	}
	if body.QualificationFields == nil {
		body.QualificationFields = []string{}
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if body.SuppliedBy == "" {
		body.SuppliedBy = "agency"
	}
	if body.SuppliedBy != "agency" && body.SuppliedBy != "client" {
		return bad("A list is supplied by the agency or the client.")
	}
	if body.ClientID != "" {
		var own bool
		err := tx.QueryRow(ctx, `SELECT own_business FROM clients WHERE id = $1 AND org_id = cw_org() AND ended_at IS NULL`, body.ClientID).Scan(&own)
		if err != nil {
			return bad("Choose one of the agency's clients.")
		}
		if own {
			body.ClientID = "" // the agency's own business is kept as no client
		}
	}
	if body.ClientID == "" && body.SuppliedBy == "client" {
		return bad("A list the client supplied needs its client.")
	}
	rec, err := queryJSON(ctx, tx, `INSERT INTO projects (org_id, name, qualification_fields, client_id, supplied_by) VALUES (cw_org(), $1, $2, nullif($3, '')::uuid, $4) RETURNING to_jsonb(projects.*)`, name, body.QualificationFields, body.ClientID, body.SuppliedBy)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, rec[0])
	return nil
}

// Deleting a source list puts it in the bin for 30 days (CRM-38): the list is hidden and its leads are set aside, so they leave every
// device; an import still running into it is stopped. It can be put back with its leads until it is deleted for good (purgeList).
func (s *server) deleteProject(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only a workspace administrator can delete source lists.")
	}
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("That source list does not exist.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var found string
	if err = tx.QueryRow(ctx, `SELECT id::text FROM projects WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&found); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return notFound("That source list does not exist.")
		}
		return err
	}
	// A statement that holds the rows for too long makes this wait ten seconds, then say so.
	if _, err = tx.Exec(ctx, `SET LOCAL lock_timeout = '10s'`); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE importing.jobs SET cancel_requested = true, status = 'cancelled', error = 'The list was deleted while it was being imported.', updated_at = now() WHERE project_id = $1 AND status NOT IN ('failed', 'cancelled', 'done')`, id); err != nil {
		return busyOrErr(err)
	}
	var binned int64
	if err = tx.QueryRow(ctx, `WITH gone AS (UPDATE leads SET deleted_at = now(), binned_with = $1, version = version + 1, updated_at = now()
			WHERE project_id = $1 AND deleted_at IS NULL RETURNING id),
		logged AS (INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'lead', id, id, 'delete' FROM gone RETURNING 1)
		SELECT count(*) FROM logged`, id).Scan(&binned); err != nil {
		return busyOrErr(err)
	}
	if _, err = tx.Exec(ctx, `UPDATE projects SET deleted_at = now(), deleted_by = $2, deleted_label = $3 WHERE id = $1`, id, nullID(q.sc.userID), q.sc.label); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO list_bin (project_id, org_id) VALUES ($1, cw_org()) ON CONFLICT (project_id) DO UPDATE SET deleted_at = now()`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'project.changed')::text)`); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"removed": id, "deleted_leads": binned, "in_bin": true, "delete_for_good_at": s.now().Add(listBinDays * 24 * time.Hour).UTC()})
	return nil
}

// purgeList deletes a list for good, in the caller's transaction: its leads and their records (an import still running into it is
// stopped first), properties nobody else uses, its imports and the list. It answers how many leads went. The caller erases the
// learned copy after the commit (eraseLearnedList).
func purgeList(ctx context.Context, tx pgx.Tx, id string) (int64, error) {
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '10s'`); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE importing.jobs SET cancel_requested = true, status = 'cancelled', error = 'The list was deleted while it was being imported.', updated_at = now() WHERE project_id = $1 AND status NOT IN ('failed', 'cancelled', 'done')`, id); err != nil {
		return 0, busyOrErr(err)
	}
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE _project_leads ON COMMIT DROP AS SELECT id, property_id FROM leads WHERE project_id = $1`, id); err != nil {
		return 0, err
	}
	// The planner knows nothing of a table just made: without this it compares every property with every lead (20,000 leads took 35 seconds).
	if _, err := tx.Exec(ctx, `ANALYZE _project_leads`); err != nil {
		return 0, err
	}
	deleted, err := tx.Exec(ctx, `DELETE FROM leads WHERE id IN (SELECT id FROM _project_leads)`)
	if err != nil {
		return 0, busyOrErr(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO change_log (org_id, entity, entity_id, lead_id, op)
		SELECT cw_org(), 'lead', id, id, 'delete' FROM _project_leads`); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM properties p USING (SELECT DISTINCT property_id FROM _project_leads WHERE property_id IS NOT NULL) t
		WHERE p.id = t.property_id
		AND NOT EXISTS (SELECT 1 FROM leads l WHERE l.property_id = p.id)
		AND NOT EXISTS (SELECT 1 FROM deals d WHERE d.property_id = p.id)`); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM importing.jobs WHERE project_id = $1`, id); err != nil {
		return 0, busyOrErr(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM list_bin WHERE project_id = $1`, id); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'project.changed')::text)`); err != nil {
		return 0, err
	}
	return deleted.RowsAffected(), nil
}

// busyOrErr turns "could not get a lock in time" into a plain answer: the import is still stopping.
func busyOrErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "55P03" {
		return &apiError{http.StatusConflict, "busy", "An import into this list is still stopping. Wait a minute and delete it again."}
	}
	return err
}

// changeOrg is PATCH /api/v1/organization {name, timezone}: what is left out stays. The time zone is where the agency's days, weeks and
// months start: its goals, reports, attendance and shifts.
func (s *server) changeOrg(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only an administrator changes the workspace's details.")
	}
	var body struct {
		Name     *string `json:"name"`
		Timezone *string `json:"timezone"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Name == nil && body.Timezone == nil {
		return bad("Send a name or a timezone.")
	}
	ctx := q.r.Context()
	if body.Name != nil {
		name := strings.TrimSpace(*body.Name)
		if name == "" || len(name) > 200 || strings.ContainsAny(name, "\r\n") {
			return bad("Name the workspace (up to 200 characters, on one line).")
		}
		body.Name = &name
	}
	if body.Timezone != nil {
		// Both this program and the database work out days in it. "Local" is Go's word for the server's own zone.
		_, err := time.LoadLocation(*body.Timezone)
		known := err == nil && *body.Timezone != "" && *body.Timezone != "Local"
		if known {
			if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_timezone_names WHERE name = $1)`, *body.Timezone).Scan(&known); err != nil {
				return err
			}
		}
		if !known {
			return bad("Choose a time zone from the list.")
		}
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var name, timezone, before string
	if err := tx.QueryRow(ctx, `UPDATE orgs o SET name = coalesce($1, o.name), timezone = coalesce($2, o.timezone)
		FROM (SELECT id, timezone FROM orgs WHERE id = cw_org() FOR UPDATE) was WHERE o.id = was.id RETURNING o.name, o.timezone, was.timezone`, body.Name, body.Timezone).Scan(&name, &timezone, &before); err != nil {
		return err
	}
	if timezone != before {
		if err := s.moveReports(ctx, tx); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.shareOrgName(ctx, q.sc.orgID, name)
	writeJSON(q.w, 200, map[string]any{"id": q.sc.orgID, "name": name, "timezone": timezone})
	return nil
}

// copyTeams brings the CRM's copy of the team names up to date with authz. A team is never deleted here: leads may still point at
// it. A name already used by an older team of this workspace is left as it is.
func (s *server) copyTeams(ctx context.Context, sc scope, teams []authzTeam) error {
	if len(teams) == 0 {
		return nil
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, t := range teams {
		if !validID(t.TeamID) {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE teams SET name = $2 WHERE id = $1 AND name <> $2 AND NOT EXISTS (SELECT 1 FROM teams o WHERE o.org_id = cw_org() AND o.name = $2 AND o.id <> $1)`, t.TeamID, t.Name); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO teams (id, org_id, name) VALUES ($1, cw_org(), $2) ON CONFLICT DO NOTHING`, t.TeamID, t.Name); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// randomID is a random (version 4) UUID.
func randomID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// isPicture is a data address that holds what it says: a PNG, JPEG or WebP image.
func isPicture(address string) bool {
	kind, encoded, ok := strings.Cut(address, ";base64,")
	image, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || err != nil {
		return false
	}
	switch kind {
	case "data:image/png":
		return bytes.HasPrefix(image, []byte("\x89PNG\r\n\x1a\n"))
	case "data:image/jpeg":
		return bytes.HasPrefix(image, []byte("\xff\xd8\xff"))
	case "data:image/webp":
		return len(image) > 12 && string(image[:4]) == "RIFF" && string(image[8:12]) == "WEBP"
	}
	return false
}

// setPicture answers PUT /api/v1/me/picture: the person's CRM sends the picture their account has, so the team sees the same face. A
// small PNG, JPEG or WebP image as a data address, at most 300 KB; an empty one removes it. Never an address elsewhere: everyone who saw
// the person would load it, and whoever runs that address would know who looked and from where.
func (s *server) setPicture(q *req) error {
	var body struct {
		Avatar string `json:"avatar"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	avatar := strings.TrimSpace(body.Avatar)
	if len(avatar) > 400_000 {
		return bad("That picture is too big.")
	}
	if avatar != "" && !isPicture(avatar) {
		return bad("A picture is a PNG, JPEG or WebP image.")
	}
	if _, err := s.st.db.Exec(q.r.Context(), `INSERT INTO people (user_id, name, email, avatar) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET avatar = EXCLUDED.avatar`, q.c.Sub, label(q.c), q.c.Email, avatar); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
