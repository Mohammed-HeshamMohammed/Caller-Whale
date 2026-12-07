package main

// Agencies for Caller Whale's staff: the list of every agency, and one agency on one page (its owner, plan, people with when they
// were last active, teams, standing, support, invitations waiting and its access history), so staff look in one place.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"
)

type staffAgency struct {
	OrgID       string   `json:"org_id"`
	OwnerID     string   `json:"owner_id"`
	Name        string   `json:"name"`
	Features    []string `json:"features"`
	Members     int      `json:"members"`
	Paused      bool     `json:"paused"`
	UnpaidSince *int64   `json:"unpaid_since"`
	ClosedAt    *int64   `json:"closed_at"`
	OwnerName   string   `json:"owner_name"`
	OwnerEmail  string   `json:"owner_email"`
	OwnerActive int64    `json:"owner_last_active"`
	Plan        string   `json:"plan"`
	PlanStatus  string   `json:"plan_status"`
	PeriodEnd   int64    `json:"period_end"`
	CreatedAt   int64    `json:"created_at"`
}

// readAgencies is every agency from authorization, with its owner and plan from here.
// The second list is the switches that are on for every agency by authorization's own settings.
func (s *server) readAgencies(r *http.Request) ([]staffAgency, []string, error) {
	var listed struct {
		Agencies   []staffAgency `json:"agencies"`
		Everywhere []string      `json:"everywhere"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs", nil, &listed); err != nil {
		return nil, nil, err
	}
	// Owners and plans in two queries for the whole list, not two for each agency: the list is every agency there is.
	ctx := r.Context()
	owners, orgs := []string{}, []string{}
	for _, a := range listed.Agencies {
		owners, orgs = append(owners, a.OwnerID), append(orgs, a.OrgID)
	}
	type ownerRow struct {
		name, email      string
		created, lastSaw int64
	}
	ownerOf := map[string]ownerRow{}
	rows, err := s.db.Query(ctx, `SELECT u.id::text, u.display_name, u.email, u.created_at, COALESCE((SELECT MAX(s.last_seen_at) FROM sessions s WHERE s.user_id = u.id), 0)
		FROM users u WHERE u.id::text = ANY($1::text[])`, owners)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var id string
		var o ownerRow
		if err := rows.Scan(&id, &o.name, &o.email, &o.created, &o.lastSaw); err != nil {
			rows.Close()
			return nil, nil, err
		}
		ownerOf[id] = o
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	type planRow struct {
		plan, status string
		end          int64
	}
	planOf := map[string]planRow{}
	rows, err = s.db.Query(ctx, `SELECT org_id::text, plan, status, period_end FROM workspace_memberships WHERE org_id::text = ANY($1::text[])`, orgs)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var org string
		var p planRow
		if err := rows.Scan(&org, &p.plan, &p.status, &p.end); err != nil {
			rows.Close()
			return nil, nil, err
		}
		planOf[org] = p
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	for i := range listed.Agencies {
		a := &listed.Agencies[i]
		o := ownerOf[a.OwnerID]
		a.OwnerName, a.OwnerEmail, a.CreatedAt, a.OwnerActive = o.name, o.email, o.created, o.lastSaw
		p := planOf[a.OrgID]
		a.Plan, a.PlanStatus, a.PeriodEnd = p.plan, p.status, p.end
		if a.Features == nil {
			a.Features = []string{}
		}
	}
	return listed.Agencies, nonNilStrings(listed.Everywhere), nil
}

// adminAgencies answers GET /v1/admin/agencies: every agency, for staff.
func (s *server) adminAgencies(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	list, everywhere, err := s.readAgencies(r)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agencies": list, "everywhere": everywhere})
	return nil
}

// adminAgency answers GET /v1/admin/agencies/{org}: one agency on one page.
func (s *server) adminAgency(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	org := r.PathValue("org")
	if _, err := uuid.Parse(org); err != nil {
		return bad("Choose a valid agency.")
	}
	ctx := r.Context()
	var about struct {
		OwnerID  string   `json:"owner_id"`
		Name     string   `json:"name"`
		Features []string `json:"features"`
	}
	if status, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+org, nil, &about); err != nil {
		if status == http.StatusNotFound {
			return newError(http.StatusNotFound, "not_found", "No such agency.")
		}
		return err
	}
	var listed struct {
		Members []member `json:"members"`
		Teams   []team   `json:"teams"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/members", nil, &listed); err != nil {
		return err
	}
	ids := []string{}
	for _, m := range listed.Members {
		ids = append(ids, m.UserID)
	}
	seen, err := s.lastActive(ctx, ids)
	if err != nil {
		return err
	}
	people := []map[string]any{}
	for _, m := range listed.Members {
		var name, email string
		_ = s.db.QueryRow(ctx, `SELECT display_name, email FROM users WHERE id = $1`, m.UserID).Scan(&name, &email)
		people = append(people, map[string]any{"user_id": m.UserID, "name": name, "email": email, "roles": m.Roles, "team_ids": m.TeamIDs,
			"suspended_at": m.SuspendedAt, "last_active_at": seen[m.UserID]})
	}
	var standing map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/plan-stage", nil, &standing)
	var support map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/support", nil, &support)
	var seats map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/seats", nil, &seats)
	plan := map[string]any{}
	var p struct {
		Plan, Payment, Status string
		Start, End            int64
		GivenBy               string
		GivenAt               int64
	}
	if err := s.db.QueryRow(ctx, `SELECT plan, payment, status, period_start, period_end, given_by, given_at FROM workspace_memberships WHERE org_id = $1`, org).
		Scan(&p.Plan, &p.Payment, &p.Status, &p.Start, &p.End, &p.GivenBy, &p.GivenAt); err == nil {
		plan = map[string]any{"plan": p.Plan, "payment": p.Payment, "status": p.Status, "period_start": p.Start, "period_end": p.End, "given_by": p.GivenBy, "given_at": p.GivenAt}
	}
	var waiting int
	_ = s.db.QueryRow(ctx, `SELECT count(*) FROM access_invitations WHERE scope='workspace' AND org_id=$1 AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>$2`, org, now()).Scan(&waiting)
	threads := []json.RawMessage{}
	if rows, err := s.db.Query(ctx, `SELECT jsonb_build_object('id', id, 'subject', subject, 'status', status, 'waiting_on', waiting_on, 'updated_at', updated_at)
		FROM support_threads WHERE org_id = $1 ORDER BY updated_at DESC LIMIT 20`, org); err == nil {
		for rows.Next() {
			var raw json.RawMessage
			if rows.Scan(&raw) == nil {
				threads = append(threads, raw)
			}
		}
		rows.Close()
	}
	// The agency's history: its people changes from authorization, and its invitations from here.
	history := []map[string]any{}
	var logged struct {
		Entries []map[string]any `json:"entries"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/people-log?viewer="+url.QueryEscape(c.Sub)+"&days=90", nil, &logged); err == nil {
		history = append(history, logged.Entries...)
	}
	if invites, err := s.readAccessLog(ctx, "workspace", org, "", 90); err == nil {
		for _, e := range invites {
			history = append(history, map[string]any{"id": e.ID, "at": e.At, "actor_id": e.ActorID, "actor_name": e.ActorName, "target_id": e.TargetID,
				"target_name": e.TargetName, "target_email": e.TargetEmail, "action": e.Action, "detail": e.Detail})
		}
	}
	names := map[string]string{}
	for _, e := range history {
		for _, k := range []string{"actor_id", "target_id"} {
			if id, _ := e[k].(string); id != "" && names[id] == "" {
				var name string
				_ = s.db.QueryRow(ctx, `SELECT display_name FROM users WHERE id = $1`, id).Scan(&name)
				names[id] = name
			}
		}
	}
	for _, e := range history {
		if id, _ := e["actor_id"].(string); id != "" && e["actor_name"] == nil {
			e["actor_name"] = names[id]
		}
		if id, _ := e["target_id"].(string); id != "" && e["target_name"] == nil {
			e["target_name"] = names[id]
		}
	}
	sortByAt(history)
	if len(history) > 100 {
		history = history[:100]
	}
	var owner struct{ Name, Email string }
	_ = s.db.QueryRow(ctx, `SELECT display_name, email FROM users WHERE id = $1`, about.OwnerID).Scan(&owner.Name, &owner.Email)
	if about.Features == nil {
		about.Features = []string{}
	}
	if listed.Teams == nil {
		listed.Teams = []team{}
	}
	s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.viewed_agency", map[string]any{"org_id": org})
	writeJSON(w, http.StatusOK, map[string]any{"org_id": org, "name": about.Name, "owner": map[string]any{"user_id": about.OwnerID, "name": owner.Name, "email": owner.Email},
		"features": about.Features, "people": people, "teams": listed.Teams, "standing": standing, "support": support, "seats": seats, "plan": plan,
		"invitations_waiting": waiting, "support_threads": threads, "history": history, "at": time.Now().Unix()})
	return nil
}

func sortByAt(list []map[string]any) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && entryAt(list[j]) > entryAt(list[j-1]); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}
