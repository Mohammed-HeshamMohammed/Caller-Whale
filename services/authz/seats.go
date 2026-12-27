package main

// Who takes a seat on the plan (D432): someone who works leads. Callers, closers, researchers and a solo operator always do. The
// people who run a workspace (its owner, admins and team leads) do only while they make calls themselves, so a plan for one caller
// also fits an agency with one caller and any number of people managing above them. Not making calls is the same restriction as any
// other ("call" taken away), so every service that places a call already refuses them. They still read, assign, coach and answer texts.

import (
	"net/http"
	"slices"
)

// managingRoles run a workspace. A client's place is counted on its own.
var managingRoles = []string{"owner", "admin", "manager"}

// onlyManages is true for someone whose every role runs the workspace: they take a seat only while they make calls.
func onlyManages(roles []string) bool {
	runs := false
	for _, r := range roles {
		if slices.Contains(managingRoles, r) {
			runs = true
		} else if r != "client" {
			return false
		}
	}
	return runs
}

// takesSeat is whether these roles, with these things taken away, use one of the plan's seats. A role the workspace made itself
// always does, whatever it may do, so naming a caller something else is no way around the plan.
func takesSeat(roles, restrictions []string) bool {
	if len(roles) == 0 || onlyClient(roles) {
		return false
	}
	return !onlyManages(roles) || !slices.Contains(restrictions, "call")
}

func (m membership) usesSeat() bool {
	return m.SuspendedAt == nil && takesSeat(m.Roles, m.Restrictions) // a suspended person keeps their place but not a seat (D81, D365)
}

// withoutCalls is what is taken away from someone being added: their calls, when they only manage and will not make any.
func withoutCalls(roles []string, calls *bool) []string {
	if calls != nil && !*calls && onlyManages(roles) {
		return []string{"call"}
	}
	return nil
}

// putCalls answers PUT /v1/orgs/{org}/members/{user}/calls {calls}: someone who runs the workspace starts making calls, which takes
// a seat, or stops, which frees it. The owner changes anyone, themselves included; an admin themselves and the team leads.
func (s *server) putCalls(w http.ResponseWriter, r *http.Request) error {
	org, err := s.workspace(r)
	if err != nil {
		return err
	}
	user := r.PathValue("user")
	if !validID(user) {
		return bad("That is not a person's id.")
	}
	var body struct {
		actor
		Calls *bool `json:"calls"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	if body.Calls == nil {
		return bad("Send calls: true or false.")
	}
	ctx := r.Context()
	a, err := s.placeOf(ctx, org, body.actor)
	if err != nil {
		return err
	}
	target, ok, err := s.rules.membership(ctx, org, user)
	if err != nil {
		return store(err)
	}
	if !ok {
		return newError(http.StatusNotFound, "not_found", "That person is not a member of this workspace.")
	}
	if slices.Contains(target.Roles, "solo") {
		return newError(http.StatusConflict, "conflict", "This workspace is set up for one person, who makes the calls. Make it an agency in the CRM first.")
	}
	runsPeople := staffBoss(a.Staff) || slices.Contains(a.Roles, "owner")
	if !runsPeople && a.NewTeam && slices.Contains(a.Roles, "admin") {
		runsPeople = user == a.UserID || !slices.ContainsFunc(target.Roles, func(rl string) bool { return rl == "owner" || rl == "admin" })
	}
	if !runsPeople {
		return forbidden("Only the agency owner or an admin decides which managers make calls.")
	}
	if !onlyManages(target.Roles) {
		return newError(http.StatusConflict, "conflict", "Callers, closers and researchers always take a seat. Only the owner, admins and team leads can go without one.")
	}
	calling := !slices.Contains(target.Restrictions, "call")
	if calling == *body.Calls {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "calls": calling, "access_changed": false})
		return nil
	}
	if *body.Calls {
		if target.SuspendedAt == nil {
			if err := s.seatsFree(ctx, org, target.Roles, nil, 0); err != nil {
				return err
			}
		}
		target.Restrictions = slices.DeleteFunc(slices.Clone(target.Restrictions), func(x string) bool { return x == "call" })
	} else {
		target.Restrictions = sortedCopy(append(slices.Clone(target.Restrictions), "call"))
	}
	if err := store(s.rules.setMembership(ctx, org, target)); err != nil {
		return err
	}
	s.record(ctx, org, a.UserID, user, map[bool]string{true: "calls_on", false: "calls_off"}[*body.Calls], target.TeamIDs, map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "calls": *body.Calls, "access_changed": true})
	return nil
}
