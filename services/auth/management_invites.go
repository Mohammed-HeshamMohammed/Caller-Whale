package main

// One link invites someone into the management, instead of waiting for them to sign up and then changing their role. A platform
// invitation gives a staff role (system admin, support, viewer or tester), and the owner or cofounder can make the same link also place the person
// in their own agency (with a role and a team, to test it for real) and give them an agency of their own (a trial or free plan).
// The link is keyed and bound to the invited address: it opens sign-up with that address locked, and only an account with that
// address, confirmed, can accept it. Everything it gives is applied together when they accept.

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"
)

const (
	managementValidDays = 7  // a management invitation works this long, and again from now when extended
	managementDailyCap  = 50 // management invitations sent in 24 hours, by everyone together
)

// agencyGift is the agency of their own a management invitation gives: its plan, trial or free, for how long, and the role they
// hold in it (agency owner or solo operator).
type agencyGift struct {
	Plan    string `json:"plan"`
	Payment string `json:"payment"`
	Role    string `json:"role"`
	Days    int    `json:"days,omitempty"`
	Months  int    `json:"months,omitempty"`
}

// managementExtras is what the invite form may add to a staff role.
type managementExtras struct {
	AgencyRoles   []string    `json:"agency_roles"`    // roles in the inviter's own agency; none: not placed there
	AgencyTeamIDs []string    `json:"agency_team_ids"` // the team a caller, closer or researcher joins there
	OwnAgency     *agencyGift `json:"own_agency"`      // an agency of their own; null: none
}

// managementPlan is what a management invitation gives besides the staff role, checked and ready to keep.
type managementPlan struct {
	orgID, orgName string
	roles, teamIDs []string
	gift           *agencyGift
}

func managementPlanOf(item invitation) managementPlan {
	return managementPlan{orgID: item.AgencyOrgID, orgName: item.AgencyName, roles: item.AgencyRoles, teamIDs: item.AgencyTeamIDs, gift: item.OwnAgency}
}

func (p managementPlan) empty() bool { return len(p.roles) == 0 && p.gift == nil }

// words is what the invitation gives, as its email and sign-up page say it: "Tester, plus Caller in Blue Door Homes, plus an agency
// of your own (Solo, 14-day trial)". Empty when it gives only a role (the role's own words are used then).
func (p managementPlan) words(role string) string {
	if p.empty() {
		return ""
	}
	parts := []string{}
	if role != "" {
		parts = append(parts, roleWords(role))
	}
	if len(p.roles) > 0 {
		names := []string{}
		for _, r := range p.roles {
			names = append(names, roleWords(r))
		}
		where := p.orgName
		if where == "" {
			where = "an agency"
		}
		parts = append(parts, strings.Join(names, " and ")+" in "+where)
	}
	if p.gift != nil {
		parts = append(parts, "an agency of your own ("+p.gift.words()+")")
	}
	return strings.Join(parts, ", plus ")
}

// words is the agency's plan and how long it costs nothing: "Solo, 14-day trial", "Team, free for 3 months".
func (g agencyGift) words() string {
	plan := strings.ReplaceAll(g.Plan, "_", " ")
	if plan != "" {
		plan = strings.ToUpper(plan[:1]) + plan[1:]
	}
	switch {
	case g.Payment == "trial":
		return fmt.Sprintf("%s, %d-day trial", plan, g.Days)
	case g.Months == 1:
		return plan + ", free for 1 month"
	}
	return fmt.Sprintf("%s, free for %d months", plan, g.Months)
}

func founderRole(platformRole string) bool {
	return platformRole == "owner" || platformRole == "cofounder"
}

// checkManagementInvite checks what a management invitation gives and who may give it: the owner and cofounder anything; a system
// admin only the tester role. A place in an agency is always in the inviter's own agency, with authz's rule for its seats and teams.
func (s *server) checkManagementInvite(r *http.Request, c claims, email, role string, extras managementExtras) (managementPlan, error) {
	plan := managementPlan{}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return plan, errAccessUnavailable
	}
	wantsMore := len(extras.AgencyRoles) > 0 || len(extras.AgencyTeamIDs) > 0 || extras.OwnAgency != nil
	if !founderRole(profile.PlatformRole) && (role != "tester" || wantsMore) {
		return plan, forbidden("System admins can invite testers only. A place in an agency, an agency of their own, and every other staff role are given by the owner or cofounder.")
	}
	if role == "" && !wantsMore {
		return plan, bad("Choose what the invitation gives: a staff role, a place in your agency, or an agency of their own.")
	}
	if len(extras.AgencyRoles) == 0 && len(extras.AgencyTeamIDs) > 0 {
		return plan, bad("Choose their role in your agency.")
	}
	if len(extras.AgencyRoles) > 0 {
		if len(extras.AgencyRoles) > 4 || len(extras.AgencyTeamIDs) > 5 {
			return plan, bad("Choose up to four roles and five teams in your agency.")
		}
		for _, id := range extras.AgencyTeamIDs {
			if _, err := uuid.Parse(id); err != nil {
				return plan, bad("Choose teams of your agency.")
			}
		}
		for _, space := range profile.Workspaces {
			if space.BusinessOwner {
				plan.orgID = space.OrgID
				break
			}
		}
		if plan.orgID == "" {
			return plan, bad("You have no agency of your own to add them to.")
		}
		roles := slices.Clone(extras.AgencyRoles)
		if err := s.checkWorkspaceInvite(r, plan.orgID, c, email, roles, extras.AgencyTeamIDs, nil, true); err != nil {
			return plan, err
		}
		plan.roles, plan.teamIDs = roles, nonNilStrings(extras.AgencyTeamIDs)
		if !slices.ContainsFunc(roles, isAgentRole) {
			plan.teamIDs = []string{}
		}
		if plan.orgName, err = s.agencyName(r, plan.orgID); err != nil {
			return plan, err
		}
	}
	if gift := extras.OwnAgency; gift != nil {
		body := membershipBody{UserID: uuid.NewString(), Plan: gift.Plan, Payment: gift.Payment, Role: gift.Role, Days: gift.Days, Months: gift.Months}
		if problem := checkMembership(&body); problem != nil {
			return plan, problem
		}
		if body.Payment == "manual" {
			return plan, bad("An agency given by invitation is a trial or free. Give a paid plan in Members once they have joined.")
		}
		if !s.billingConnected() {
			if _, ok := builtInPlan(body.Plan); !ok {
				return plan, bad(body.Plan + " is not a plan.")
			}
		}
		plan.gift = &agencyGift{Plan: body.Plan, Payment: body.Payment, Role: body.Role}
		if body.Payment == "trial" {
			plan.gift.Days = body.Days
		} else {
			plan.gift.Months = body.Months
		}
	}
	return plan, nil
}

func isAgentRole(role string) bool {
	return role == "caller" || role == "closer" || role == "researcher"
}

// agencyName is a workspace's name as authz keeps it, or its owner's name with "'s workspace".
func (s *server) agencyName(r *http.Request, org string) (string, error) {
	var about struct {
		OwnerID string `json:"owner_id"`
		Name    string `json:"name"`
	}
	if status, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+org, nil, &about); err != nil && status != http.StatusNotFound {
		return "", err
	}
	var owner string
	if strings.TrimSpace(about.Name) == "" && about.OwnerID != "" {
		_ = s.db.QueryRow(r.Context(), "SELECT display_name FROM users WHERE id=$1", about.OwnerID).Scan(&owner)
	}
	if name := workspaceName(about.Name, owner); name != "" {
		return name, nil
	}
	return "Workspace", nil
}

// workspaceName is what a workspace is called: its own name, or after its owner while it has none. Empty when neither is known.
func workspaceName(name, owner string) string {
	if name = strings.TrimSpace(name); name == "" && owner != "" {
		return owner + "'s workspace"
	}
	return name
}

// fitsAccount says, for an address that already has an account, whether the invitation can still give everything it names. The words
// are for whoever sends it.
func (p managementPlan) fitsAccount(role string, profile accessProfile) error {
	switch p.alreadyHas(role, profile) {
	case "staff":
		return conflict("This person already has a platform role. Change it in the staff directory.")
	case "member":
		return conflict("This person is already in your agency. Change their role in the member list.")
	case "agency":
		return conflict("This person already runs an agency, so they cannot be given another one.")
	}
	return nil
}

// fitsOpener is fitsAccount for the person who opened an open link themself: the words are for them, and the link is not used up.
func (p managementPlan) fitsOpener(role string, profile accessProfile) error {
	switch p.alreadyHas(role, profile) {
	case "staff":
		return newError(http.StatusConflict, "not_needed", "You are already on Caller Whale's team, so this link was not used. It still works for the person it was meant for.")
	case "member":
		return newError(http.StatusConflict, "not_needed", "You are already in this agency, so this link was not used. It still works for the person it was meant for.")
	case "agency":
		return newError(http.StatusConflict, "not_needed", "You already run an agency, and this link opens a new one, so it was not used. It still works for the person it was meant for.")
	}
	return nil
}

// alreadyHas names what the account has that the invitation would give again: "staff", "member", "agency", or "" for nothing.
func (p managementPlan) alreadyHas(role string, profile accessProfile) string {
	if role != "" && profile.PlatformRole != "" {
		return "staff"
	}
	for _, space := range profile.Workspaces {
		if p.orgID != "" && space.OrgID == p.orgID {
			return "member"
		}
		if p.gift != nil && space.BusinessOwner {
			return "agency"
		}
	}
	return ""
}

// mayHandleManagementInvite lets the owner and cofounder act on any management invitation (resend, extend, withdraw), and a system
// admin on the ones they sent.
func (s *server) mayHandleManagementInvite(r *http.Request, invitedBy string) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	return s.founderOrSender(r, c, invitedBy)
}

func (s *server) founderOrSender(r *http.Request, c claims, invitedBy string) error {
	if c.Sub == invitedBy {
		return nil
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return errAccessUnavailable
	}
	if !founderRole(profile.PlatformRole) {
		return forbidden("A system admin handles the invitations they sent.")
	}
	return nil
}

// giveManagementExtras applies what a management invitation gives besides the staff role, as its inviter: the place in their agency
// and the agency of the person's own. Each part that is already in place is left as it is, so accepting again after a part failed
// finishes the rest. The inviter must still be the owner or cofounder. It returns the person's own agency, when one was given.
func (s *server) giveManagementExtras(r *http.Request, item invitation, user string, profile accessProfile) (string, error) {
	plan := managementPlanOf(item)
	if item.Scope != "platform" || plan.empty() {
		return "", nil
	}
	inviter, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, item.InvitedBy)
	if err != nil {
		return "", errAccessUnavailable
	}
	if !founderRole(inviter.PlatformRole) {
		return "", forbidden("The person who invited you can no longer give this. Ask Caller Whale for a new invitation.")
	}
	if len(plan.roles) > 0 && !slices.ContainsFunc(profile.Workspaces, func(space workspaceAccess) bool { return space.OrgID == plan.orgID }) {
		change := map[string]any{"actor_id": item.InvitedBy, "actor_second_step": true, "roles": plan.roles}
		if len(plan.teamIDs) > 0 {
			change["team_ids"] = plan.teamIDs
		}
		if _, err := s.authzCall(r, http.MethodPut, "/v1/orgs/"+plan.orgID+"/members/"+user, change, nil); err != nil {
			return "", err
		}
	}
	if plan.gift == nil {
		return "", nil
	}
	var givenBy string
	_ = s.db.QueryRow(r.Context(), "SELECT email FROM users WHERE id=$1", item.InvitedBy).Scan(&givenBy)
	body := membershipBody{UserID: user, Plan: plan.gift.Plan, Payment: plan.gift.Payment, Role: plan.gift.Role, Days: plan.gift.Days, Months: plan.gift.Months}
	if problem := checkMembership(&body); problem != nil {
		return "", problem
	}
	org, _, _, err := s.openAgency(r, body, givenBy)
	return org, err
}
