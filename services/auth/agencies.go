package main

// Agencies for Caller Whale's staff: the list of every agency, and one agency on one page (its owner, plan, people with when they
// were last active, teams, standing, support, invitations waiting and its access history), so staff look in one place.

import (
	"context"
	"encoding/json"
	"log"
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

// agencyPlan is the plan one agency has. Payment is how it is paid for: trial, free, manual, or the payment provider.
type agencyPlan struct {
	OrgID       string `json:"org_id"`
	Plan        string `json:"plan"`
	Payment     string `json:"payment"`
	Status      string `json:"status"`
	PeriodStart int64  `json:"period_start"`
	PeriodEnd   int64  `json:"period_end"`
}

// agencyPlans is every agency's plan, from whoever keeps it: billing, or this service while billing is not connected (membership_local.go).
func (s *server) agencyPlans(ctx context.Context) (map[string]agencyPlan, error) {
	out := map[string]agencyPlan{}
	if s.billingConnected() {
		var answer struct {
			Plans []agencyPlan `json:"plans"`
		}
		if err := s.askBilling(ctx, http.MethodGet, "/v1/admin/agency-plans", nil, &answer); err != nil {
			return nil, err
		}
		for _, p := range answer.Plans {
			out[p.OrgID] = p
		}
		return out, nil
	}
	rows, err := s.db.Query(ctx, `SELECT org_id::text, plan, payment, status, period_start, period_end FROM workspace_memberships`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p agencyPlan
		if err := rows.Scan(&p.OrgID, &p.Plan, &p.Payment, &p.Status, &p.PeriodStart, &p.PeriodEnd); err != nil {
			return nil, err
		}
		out[p.OrgID] = p
	}
	return out, rows.Err()
}

// agencyList is every agency, for staff. everywhere: the switches that are on for every agency by authorization's own settings.
// plansMissing: billing did not answer, so the plans are left out rather than guessed.
type agencyList struct {
	agencies     []staffAgency
	everywhere   []string
	plansMissing bool
}

// readAgencies is every agency from authorization, with its owner from here and its plan from billing.
func (s *server) readAgencies(r *http.Request) (*agencyList, error) {
	var listed struct {
		Agencies   []staffAgency `json:"agencies"`
		Everywhere []string      `json:"everywhere"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs", nil, &listed); err != nil {
		return nil, err
	}
	// Owners and plans are each asked for once for the whole list, not for each agency: the list is every agency there is.
	ctx := r.Context()
	owners := []string{}
	for _, a := range listed.Agencies {
		owners = append(owners, a.OwnerID)
	}
	type ownerRow struct {
		name, email      string
		created, lastSaw int64
	}
	ownerOf := map[string]ownerRow{}
	rows, err := s.db.Query(ctx, `SELECT u.id::text, u.display_name, u.email, u.created_at, COALESCE((SELECT MAX(s.last_seen_at) FROM sessions s WHERE s.user_id = u.id), 0)
		FROM users u WHERE u.id::text = ANY($1::text[])`, owners)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var o ownerRow
		if err := rows.Scan(&id, &o.name, &o.email, &o.created, &o.lastSaw); err != nil {
			rows.Close()
			return nil, err
		}
		ownerOf[id] = o
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	planOf, noPlans := s.agencyPlans(ctx)
	if noPlans != nil {
		log.Printf("WARN the agencies are listed without their plans: %v", noPlans)
	}
	for i := range listed.Agencies {
		a := &listed.Agencies[i]
		o := ownerOf[a.OwnerID]
		a.Name, a.OwnerName, a.OwnerEmail, a.CreatedAt, a.OwnerActive = workspaceName(a.Name, o.name), o.name, o.email, o.created, o.lastSaw
		p := planOf[a.OrgID]
		a.Plan, a.PlanStatus, a.PeriodEnd = p.Plan, p.Status, p.PeriodEnd
		if a.Features == nil {
			a.Features = []string{}
		}
	}
	return &agencyList{listed.Agencies, nonNilStrings(listed.Everywhere), noPlans != nil}, nil
}

// adminAgencies answers GET /v1/admin/agencies: every agency, for staff.
func (s *server) adminAgencies(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	list, err := s.readAgencies(r)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agencies": list.agencies, "everywhere": list.everywhere, "plans_missing": list.plansMissing})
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
	accounts, err := s.accounts(ctx, ids)
	if err != nil {
		return err
	}
	people := []map[string]any{}
	for _, m := range listed.Members {
		who := accounts[m.UserID]
		people = append(people, map[string]any{"user_id": m.UserID, "name": who.Name, "email": who.Email, "roles": m.Roles, "team_ids": m.TeamIDs,
			"suspended_at": m.SuspendedAt, "last_active_at": seen[m.UserID]})
	}
	var standing map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/plan-stage", nil, &standing)
	var support map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/support", nil, &support)
	var seats map[string]any
	_, _ = s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/seats", nil, &seats)
	// The agency's plan; null when billing did not answer, which is not the same as having none.
	var plan any = map[string]any{}
	if plans, err := s.agencyPlans(ctx); err != nil {
		log.Printf("WARN the agency %s is shown without its plan: %v", org, err)
		plan = nil
	} else if p, ok := plans[org]; ok {
		plan = p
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
	named := []string{}
	for _, e := range history {
		for _, k := range []string{"actor_id", "target_id"} {
			if id, _ := e[k].(string); id != "" {
				named = append(named, id)
			}
		}
	}
	if accounts, err = s.accounts(ctx, named); err != nil {
		return err
	}
	for _, e := range history {
		if id, _ := e["actor_id"].(string); id != "" && e["actor_name"] == nil {
			e["actor_name"] = accounts[id].Name
		}
		if id, _ := e["target_id"].(string); id != "" && e["target_name"] == nil {
			e["target_name"] = accounts[id].Name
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
	writeJSON(w, http.StatusOK, map[string]any{"org_id": org, "name": workspaceName(about.Name, owner.Name), "owner": map[string]any{"user_id": about.OwnerID, "name": owner.Name, "email": owner.Email},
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
