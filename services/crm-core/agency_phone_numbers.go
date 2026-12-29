package crm

// An agency's own phone numbers (D439). Its owner and admins see them and say who uses each: everyone, a team or one person. Only the
// owner puts one on hold. The agency is always the one the person is signed in to, and the phone service answers only about its numbers.

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
)

func (s *server) agencyPhoneRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/phone-numbers", s.member(s.myPhoneNumbers))
	mux.Handle("PUT /api/v1/phone-numbers/{phone}", s.member(s.usePhoneNumber))
	mux.Handle("PUT /api/v1/phone-numbers/{phone}/hold", s.member(s.holdPhoneNumber))
	mux.HandleFunc("POST /internal/v1/dialer/number-people", s.dialerNumberPeople)
}

func (s *server) runsNumbers(q *req) error {
	if !manages(q.sc) {
		return forbidden("Only the agency's owner and admins see its phone numbers.")
	}
	return nil
}

func (s *server) myPhoneNumbers(q *req) error {
	if err := s.runsNumbers(q); err != nil {
		return err
	}
	s.settleIfPaid(q.r.Context(), q.sc.orgID)
	status, out, err := s.phoneService(q, http.MethodGet, "/agency?org="+url.QueryEscape(q.sc.orgID), nil)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		writeJSON(q.w, status, out)
		return nil
	}
	writeJSON(q.w, status, withBuying(out, s.buyingWords(q.r.Context(), q.sc.orgID, out)))
	return nil
}

// ownerAmong is the agency's owner, or "" when the list does not name one.
func ownerAmong(members []member) string {
	for _, m := range members {
		if isOwner(scope{roles: m.Roles}) {
			return m.UserID
		}
	}
	return ""
}

// onlyClient is someone who only looks in from outside the agency: they never call from its numbers.
func onlyClient(m member) bool {
	return !slices.ContainsFunc(m.Roles, func(role string) bool { return role != "client" })
}

func (s *server) usePhoneNumber(q *req) error {
	if err := s.runsNumbers(q); err != nil {
		return err
	}
	var ask struct {
		AssignedTo string `json:"assigned_to"`
		TeamID     string `json:"team_id"`
		Default    bool   `json:"default"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	if ask.AssignedTo != "" && ask.TeamID != "" {
		return bad("Give the number to a team or to one person, not both.")
	}
	ctx := q.r.Context()
	members, err := s.rules.members(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	// Who takes a call in from someone who is no lead: the person, the team's lead, or the owner.
	takes := ownerAmong(members)
	if ask.AssignedTo != "" {
		if !slices.ContainsFunc(members, func(m member) bool { return m.UserID == ask.AssignedTo && m.SuspendedAt == nil && !onlyClient(m) }) {
			return bad("That person does not work in your agency now.")
		}
		takes = ask.AssignedTo
	}
	if ask.TeamID != "" {
		teams, err := s.rules.teams(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		at := slices.IndexFunc(teams, func(t authzTeam) bool { return t.TeamID == ask.TeamID })
		if at < 0 {
			return bad("That team is not in your agency.")
		}
		if leads := teams[at].leads(); len(leads) > 0 && leads[0] != "" {
			takes = leads[0]
		}
	}
	return s.askPhoneNumbers(q, http.MethodPut, "/"+url.PathEscape(q.r.PathValue("phone"))+"/use", map[string]any{"org_id": q.sc.orgID, "staff": label(q.c),
		"user_id": takes, "assigned_to": ask.AssignedTo, "team_id": ask.TeamID, "default": ask.Default})
}

func (s *server) holdPhoneNumber(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return forbidden("Only the agency's owner puts a number on hold or uses it again.")
	}
	var ask struct {
		On bool `json:"on"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	return s.askPhoneNumbers(q, http.MethodPut, "/"+url.PathEscape(q.r.PathValue("phone"))+"/hold", map[string]any{"org_id": q.sc.orgID, "staff": label(q.c), "by_agency": true, "on": ask.On})
}

// lockPhoneNumber is PUT /api/v1/platform/agencies/{org}/phone-numbers/{phone}/lock {on, reason}: Caller Whale's staff stop a number that
// breaks the rules, and the agency's owner is told why.
func (s *server) lockPhoneNumber(q *req) error {
	if err := s.numberStaff(q, s.crossAgencyStaff); err != nil {
		return err
	}
	var ask struct {
		On     bool   `json:"on"`
		Reason string `json:"reason"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	org, phone := q.r.PathValue("org"), q.r.PathValue("phone")
	status, out, err := s.phoneService(q, http.MethodPut, "/"+url.PathEscape(phone)+"/lock", map[string]any{"org_id": org, "staff": label(q.c), "on": ask.On, "reason": ask.Reason})
	if err != nil {
		return err
	}
	var done struct {
		Changed bool `json:"changed"`
	}
	if _ = json.Unmarshal(out, &done); status == http.StatusOK && done.Changed {
		if ask.On {
			s.tellOwners(q.r.Context(), org, "Caller Whale locked your phone number "+phone+". Nothing goes out from it. Why: "+ask.Reason)
		} else {
			s.tellOwners(q.r.Context(), org, "Caller Whale unlocked your phone number "+phone+".")
		}
	}
	writeJSON(q.w, status, out)
	return nil
}

type numberPeople struct {
	Phone      string  `json:"phone_number"`
	UserID     string  `json:"user_id"`
	AssignedTo *string `json:"assigned_to"`
	TeamID     *string `json:"team_id"`
}

// dialerNumberPeople is POST /internal/v1/dialer/number-people {org_id, numbers}: the phone service asks who its numbers belong to now.
// The answer has those whose person or team is gone, given back to the whole agency; the owner is told.
func (s *server) dialerNumberPeople(w http.ResponseWriter, r *http.Request) {
	if s.cfg.dialerToken == "" || subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.dialerToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the dialer service may call this."})
		return
	}
	var ask struct {
		OrgID   string         `json:"org_id"`
		Numbers []numberPeople `json:"numbers"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		writeError(w, err)
		return
	}
	if !validID(ask.OrgID) {
		writeError(w, bad("org_id is required."))
		return
	}
	ctx := r.Context()
	members, err := s.rules.members(ctx, ask.OrgID)
	if err != nil {
		writeError(w, err)
		return
	}
	teams, err := s.rules.teams(ctx, ask.OrgID)
	if err != nil {
		writeError(w, err)
		return
	}
	changes := []numberPeople{}
	owner := ownerAmong(members)
	works := func(id string) bool {
		return slices.ContainsFunc(members, func(m member) bool { return m.UserID == id && !onlyClient(m) })
	}
	for _, n := range ask.Numbers {
		if owner == "" {
			break // a list without an owner is not to be trusted: nothing is taken from anyone
		}
		now, freed := n, ""
		if n.AssignedTo != nil && !works(*n.AssignedTo) {
			now.AssignedTo, now.UserID, freed = nil, owner, "the person it was given to has left"
		}
		if n.TeamID != nil && !slices.ContainsFunc(teams, func(t authzTeam) bool { return t.TeamID == *n.TeamID }) {
			now.TeamID, now.UserID, freed = nil, owner, "the team it was given to is gone"
		}
		if !works(now.UserID) {
			now.UserID = owner
		}
		if now != n {
			changes = append(changes, now)
		}
		if freed != "" {
			s.tellOwners(ctx, ask.OrgID, "Everyone in your agency can call from "+n.Phone+" again: "+freed+".")
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": changes})
}
