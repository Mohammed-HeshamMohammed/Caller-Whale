package main

// One person on one page, for Caller Whale's staff: their account, second steps, devices signed in, agencies and what was done about
// them; and the three things staff do in an emergency: disable the account, enable it again, sign it out everywhere.

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// adminPerson is GET /v1/admin/people/{user}.
func (s *server) adminPerson(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	ctx, user := r.Context(), r.PathValue("user")
	if _, err := uuid.Parse(user); err != nil {
		return bad("Choose a valid person.")
	}
	var email, name, tag, terms, reason, disabledBy string
	var joined, termsAt int64
	var verified, disabled *int64
	err = s.db.QueryRow(ctx, `SELECT u.email, u.display_name, coalesce(u.tag, ''), u.created_at, u.email_verified_at, u.disabled_at, u.disabled_reason, coalesce(d.display_name, ''),
			u.terms_version, u.terms_accepted_at
		FROM users u LEFT JOIN users d ON d.id::text = u.disabled_by WHERE u.id = $1`, user).
		Scan(&email, &name, &tag, &joined, &verified, &disabled, &reason, &disabledBy, &terms, &termsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such person.")
	}
	if err != nil {
		return err
	}
	rows, err := s.db.Query(ctx, `SELECT kind, device, country, created_at, last_seen_at FROM sessions WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > $2 ORDER BY last_seen_at DESC LIMIT 50`, user, now())
	if err != nil {
		return err
	}
	sessions := []map[string]any{}
	for rows.Next() {
		var kind, device, country string
		var created, seen int64
		if err := rows.Scan(&kind, &device, &country, &created, &seen); err != nil {
			rows.Close()
			return err
		}
		sessions = append(sessions, map[string]any{"kind": kind, "device": device, "country": country, "created_at": created, "last_seen_at": seen})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	factors := []map[string]any{}
	rows, err = s.db.Query(ctx, `SELECT kind, created_at, coalesce(last_used_at, 0) FROM mfa_factors WHERE user_id = $1 ORDER BY created_at`, user)
	if err != nil {
		return err
	}
	for rows.Next() {
		var kind string
		var created, used int64
		if err := rows.Scan(&kind, &created, &used); err != nil {
			rows.Close()
			return err
		}
		factors = append(factors, map[string]any{"kind": kind, "created_at": created, "last_used_at": used})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	profile, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, user)
	if err != nil {
		return errAccessUnavailable
	}
	agencies := []map[string]any{}
	for _, space := range profile.Workspaces {
		agency, _ := s.agencyName(r, space.OrgID)
		agencies = append(agencies, map[string]any{"org_id": space.OrgID, "name": agency, "roles": space.Roles, "owner": space.BusinessOwner})
	}
	history, err := s.accessLogAbout(ctx, user)
	if err != nil {
		return err
	}
	s.logAccess(ctx, "platform", "", c.Sub, user, email, "staff.viewed_person", nil)
	writeJSON(w, http.StatusOK, map[string]any{"user_id": user, "email": email, "name": name, "tag": tag, "joined_at": joined, "email_verified": verified != nil,
		"disabled_at": disabled, "disabled_reason": reason, "disabled_by": disabledBy, "terms_version": terms, "terms_accepted_at": termsAt, "terms_current": termsVersion,
		"platform_role": profile.PlatformRole, "sessions": sessions, "factors": factors, "agencies": agencies, "history": history})
	return nil
}

// accessLogAbout is what was done to or by a person in the management's history, newest first.
func (s *server) accessLogAbout(ctx context.Context, user string) ([]accessEntry, error) {
	all, err := s.readAccessLog(ctx, "platform", "", "", 365)
	if err != nil {
		return nil, err
	}
	out := []accessEntry{}
	for _, e := range all {
		if (e.TargetID == user || e.ActorID == user) && e.Action != "staff.viewed_person" && len(out) < 50 {
			out = append(out, e)
		}
	}
	return out, nil
}

// personToActOn is the person an emergency action is for. Nobody acts on themself or on a founder, and only founders act on a system
// admin: one system admin cannot lock the others out.
func (s *server) personToActOn(r *http.Request) (actor claims, user, email string, err error) {
	return s.personToActOnAs(r, true)
}

// personToActOnAs is personToActOn for an action support may do too (manage false): helping a member back in, never locking them out.
// It still needs a second step done just now, and a viewer is refused by staffActor.
func (s *server) personToActOnAs(r *http.Request, manage bool) (actor claims, user, email string, err error) {
	if actor, err = s.staffActor(r, manage); err != nil {
		return
	}
	if problem := requireFreshSecondStep(actor, now()); problem != nil {
		return actor, "", "", problem
	}
	user = r.PathValue("user")
	if _, parse := uuid.Parse(user); parse != nil {
		return actor, "", "", bad("Choose a valid person.")
	}
	if user == actor.Sub {
		return actor, "", "", bad("You cannot do this to your own account.")
	}
	err = s.db.QueryRow(r.Context(), "SELECT email FROM users WHERE id = $1", user).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return actor, "", "", newError(http.StatusNotFound, "not_found", "No such person.")
	}
	if err != nil {
		return
	}
	theirs, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, user)
	if err != nil {
		return actor, "", "", errAccessUnavailable
	}
	if founderRole(theirs.PlatformRole) {
		return actor, "", "", forbidden("The platform owner's and cofounder's accounts cannot be changed here.")
	}
	if platformStaff(theirs.PlatformRole) {
		mine, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, actor.Sub)
		if err != nil {
			return actor, "", "", errAccessUnavailable
		}
		if !founderRole(mine.PlatformRole) {
			return actor, "", "", forbidden("Only the owner or cofounder can do this to a system admin.")
		}
	}
	return actor, user, email, nil
}

// endSessions signs a person out everywhere: no session refreshes again, and this service refuses the access tokens at once.
func (s *server) endSessions(ctx context.Context, user string) (int64, error) {
	tag, err := s.db.Exec(ctx, `UPDATE sessions SET revoked_at = $1 WHERE user_id = $2 AND revoked_at IS NULL`, now(), user)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// disablePerson is POST /v1/admin/people/{user}/disable {reason}: no sign-in, no session and no connected app until enabled again.
func (s *server) disablePerson(w http.ResponseWriter, r *http.Request) error {
	c, user, email, err := s.personToActOn(r)
	if err != nil {
		return err
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	reason := strings.TrimSpace(body.Reason)
	if len(reason) < 5 || len(reason) > 500 {
		return bad("Say why (5 to 500 characters).")
	}
	ctx := r.Context()
	tag, err := s.db.Exec(ctx, `UPDATE users SET disabled_at = $2, disabled_by = $3, disabled_reason = $4 WHERE id = $1 AND disabled_at IS NULL`, user, now(), c.Sub, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("That account is already disabled.")
	}
	closed, err := s.endSessions(ctx, user)
	if err != nil {
		return err
	}
	s.logAccess(ctx, "platform", "", c.Sub, user, email, "staff.account_disabled", map[string]any{"reason": reason})
	s.tellAgencyOwners(ctx, user, true) // each agency owner is told the member is suspended, not why (D50)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "signed_out": closed})
	return nil
}

// enablePerson is POST /v1/admin/people/{user}/enable.
func (s *server) enablePerson(w http.ResponseWriter, r *http.Request) error {
	c, user, email, err := s.personToActOn(r)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE users SET disabled_at = NULL, disabled_by = '', disabled_reason = '' WHERE id = $1 AND disabled_at IS NOT NULL`, user)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("That account is not disabled.")
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, user, email, "staff.account_enabled", nil)
	s.tellAgencyOwners(r.Context(), user, false)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// signOutPerson is POST /v1/admin/people/{user}/sign-out.
func (s *server) signOutPerson(w http.ResponseWriter, r *http.Request) error {
	// Support may sign someone out too: it is what to do first when an account looks taken over.
	c, user, email, err := s.personToActOnAs(r, false)
	if err != nil {
		return err
	}
	closed, err := s.endSessions(r.Context(), user)
	if err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, user, email, "staff.signed_out", map[string]any{"sessions": closed})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "signed_out": closed})
	return nil
}

// ---- alerts ----

// alertWords are the staff actions the founders are emailed about as they happen, and how the email says it.
var alertWords = map[string]string{
	"staff.role_set": "A staff role was changed", "staff.approval_asked": "Something waits for your approval", "staff.account_disabled": "An account was disabled",
	"staff.account_enabled": "A disabled account was enabled", "staff.pause_set": "An agency was paused or unpaused", "staff.breach_notice": "Breach notices were sent",
	"membership.given": "A membership was given", "staff.approval_failed": "An approved action failed", "staff.limits_set": "An agency's calling limits were changed",
	"staff.takeover_approved": "An agency takeover was approved", "staff.access_review": "A staff access review was finished", "staff.legal_hold": "A legal hold was changed",
}

// alertFounders emails the founders, except whoever did it, about an action in alertWords. It never holds up or fails the action.
func (s *server) alertFounders(ctx context.Context, actor, targetEmail, action string, detail map[string]any) {
	words, ok := alertWords[action]
	if !ok || s.mail == nil || s.cfg.authzURL == "" {
		return
	}
	go func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		founders, err := s.founderEmails(ctx, actor)
		if err != nil {
			log.Printf("WARN staff alert %s: %v", action, err)
			return
		}
		var who string
		_ = s.db.QueryRow(ctx, "SELECT display_name FROM users WHERE id::text = $1", actor).Scan(&who)
		if who == "" {
			who = "Caller Whale"
		}
		lines := []string{words + ".", "By: " + who}
		if targetEmail != "" {
			lines = append(lines, "Account: "+targetEmail)
		}
		for _, k := range []string{"what", "role", "reason", "org_name", "plan"} {
			if v, _ := detail[k].(string); v != "" {
				lines = append(lines, strings.ToUpper(k[:1])+strings.ReplaceAll(k[1:], "_", " ")+": "+strings.ReplaceAll(v, "_", " "))
			}
		}
		for _, to := range founders {
			if err := s.mail.sendTemplate(ctx, "staff_alert", to, map[string]any{"title": "Caller Whale staff: " + words, "message": strings.Join(lines, "\n"), "link": s.cfg.landingURL + "/dashboard"}); err != nil {
				log.Printf("WARN staff alert %s: %v", action, err)
			}
		}
	}(context.WithoutCancel(ctx))
}

// founderEmails are the founders' addresses, without the one to leave out.
func (s *server) founderEmails(ctx context.Context, except string) ([]string, error) {
	var listed struct {
		Staff []adminStaffMember `json:"staff"`
	}
	if err := s.authzGet(ctx, "/v1/staff", &listed); err != nil {
		return nil, err
	}
	out := []string{}
	for _, m := range listed.Staff {
		if !founderRole(m.Role) || m.UserID == except {
			continue
		}
		var email string
		if s.db.QueryRow(ctx, "SELECT email FROM users WHERE id = $1 AND disabled_at IS NULL", m.UserID).Scan(&email) == nil && email != "" {
			out = append(out, email)
		}
	}
	return out, nil
}
