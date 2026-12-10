package main

// A second approval for the dangerous staff actions: pausing an agency, giving a membership, sending breach notices, making someone a
// system admin, and a management invitation that gives system admin or an agency. The request is stored and answered 202; another founder (never the person who asked) approves or refuses it, and
// approving runs the stored action as the person who asked. With no other founder to ask, a founder's own request runs at once. The owner
// (the original founder, not a cofounder) is the last word: their own requests run at once, and they may decide any waiting request,
// their own included.

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const approvalDays = 7 // a request nobody decided lapses: what it was for may no longer be true

const (
	actionPause       = "pause_agency"
	actionMembership  = "give_membership"
	actionBreach      = "breach_notice"
	actionSystemAdmin = "system_admin"
	actionInvite      = "management_invite" // the invitation is kept, and its link does nothing until it is approved
)

// otherFounders is how many founders besides this person could approve, and whether the person is a founder.
func (s *server) otherFounders(r *http.Request, user string) (others int, founder bool, err error) {
	var listed struct {
		Staff []adminStaffMember `json:"staff"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/staff", nil, &listed); err != nil {
		return 0, false, err
	}
	for _, m := range listed.Staff {
		switch {
		case !founderRole(m.Role):
		case m.UserID == user:
			founder = true
		default:
			others++
		}
	}
	return others, founder, nil
}

// askApproval stores a dangerous action for another founder and answers 202 {approval_id}. It returns false when the action should run
// now: the person asking is the only founder. Asking twice for the same thing gives the same request.
func (s *server) askApproval(w http.ResponseWriter, r *http.Request, c claims, action, summary string, payload any) (bool, error) {
	if needed, err := s.needsApproval(r, c); err != nil || !needed {
		return false, err
	}
	id, err := s.storeApproval(r, c, action, summary, payload)
	if err != nil {
		return false, err
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"approval_id": id, "waiting": true, "summary": summary})
	return true, nil
}

// isOwner is whether the person holds the owner role: the original founder, above the cofounders.
func (s *server) isOwner(r *http.Request, user string) (bool, error) {
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, user)
	if err != nil {
		return false, errAccessUnavailable
	}
	return profile.PlatformRole == "owner", nil
}

// needsApproval is whether there is another founder to ask; the owner's own requests and the only founder's are not.
func (s *server) needsApproval(r *http.Request, c claims) (bool, error) {
	if owner, err := s.isOwner(r, c.Sub); err != nil || owner {
		return false, err
	}
	others, founder, err := s.otherFounders(r, c.Sub)
	if err != nil {
		return false, err
	}
	if others == 0 && !founder {
		return false, forbidden("This needs a founder's approval, and there is no founder to ask.")
	}
	return others > 0, nil
}

// storeApproval keeps a request for another founder and gives its id.
func (s *server) storeApproval(r *http.Request, c claims, action, summary string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	ctx, t := r.Context(), now()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// The same request asked twice at once (a double click) waits for the first, so it finds that one: two requests could be approved
	// twice and run the action twice.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('approval:' || $1 || ':' || $2 || ':' || $3, 0))`, action, c.Sub, string(raw)); err != nil {
		return "", err
	}
	var id string
	err = tx.QueryRow(ctx, `SELECT id FROM staff_approvals WHERE action = $1 AND asked_by = $2 AND payload = $3::jsonb AND decided_at IS NULL AND asked_at > $4`,
		action, c.Sub, string(raw), t-approvalDays*86_400).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		id = uuid.NewString()
		if _, err = tx.Exec(ctx, `INSERT INTO staff_approvals (id, action, payload, summary, asked_by, asked_at) VALUES ($1, $2, $3::jsonb, $4, $5, $6)`,
			id, action, string(raw), summary, c.Sub, t); err != nil {
			return "", err
		}
		if err = tx.Commit(ctx); err == nil {
			s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.approval_asked", map[string]any{"approval_id": id, "what": summary})
		}
	}
	return id, err
}

// staffApprovals is GET /v1/admin/approvals: what waits first, then what was decided lately.
func (s *server) staffApprovals(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	_, founder, err := s.otherFounders(r, c.Sub)
	if err != nil {
		return err
	}
	owner, err := s.isOwner(r, c.Sub)
	if err != nil {
		return err
	}
	rows, err := s.db.Query(r.Context(), `SELECT a.id, a.action, a.payload, a.summary, a.asked_by, coalesce(u.display_name, ''), a.asked_at, coalesce(d.display_name, ''), coalesce(a.decided_at, 0), a.decision, a.failure
		FROM staff_approvals a LEFT JOIN users u ON u.id::text = a.asked_by LEFT JOIN users d ON d.id::text = a.decided_by
		WHERE a.asked_at > $1 OR a.decided_at IS NOT NULL ORDER BY (a.decided_at IS NULL) DESC, a.asked_at DESC LIMIT 100`, now()-approvalDays*86_400)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, action, summary, askedBy, askedName, decidedName, decision, failure string
		var payload json.RawMessage
		var asked, decided int64
		if err := rows.Scan(&id, &action, &payload, &summary, &askedBy, &askedName, &asked, &decidedName, &decided, &decision, &failure); err != nil {
			return err
		}
		out = append(out, map[string]any{"id": id, "action": action, "payload": payload, "summary": summary, "asked_by": askedBy, "asked_name": askedName, "asked_at": asked,
			"ends_at": asked + approvalDays*86_400, "decided_name": decidedName, "decided_at": decided, "decision": decision, "failure": failure,
			"can_approve": decided == 0 && founder && (askedBy != c.Sub || owner), "can_refuse": decided == 0 && (founder || askedBy == c.Sub)})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": out})
	return nil
}

// decideApproval is POST /v1/admin/approvals/{id}/{approve|refuse}, with a second step done just now: another founder approves, which
// runs the action as the person who asked; a founder refuses, or the person who asked takes it back.
func (s *server) decideApproval(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	decision := map[string]string{"approve": "approved", "refuse": "refused"}[r.PathValue("decision")]
	if decision == "" {
		return bad("approve or refuse.")
	}
	ctx, id, t := r.Context(), r.PathValue("id"), now()
	var action, summary, askedBy string
	var payload json.RawMessage
	err = s.db.QueryRow(ctx, `SELECT action, payload, summary, asked_by FROM staff_approvals WHERE id = $1 AND decided_at IS NULL AND asked_at > $2`, id, t-approvalDays*86_400).
		Scan(&action, &payload, &summary, &askedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No waiting request under that id: it was decided or it lapsed.")
	}
	if err != nil {
		return err
	}
	_, founder, err := s.otherFounders(r, c.Sub)
	if err != nil {
		return err
	}
	owner, err := s.isOwner(r, c.Sub)
	if err != nil {
		return err
	}
	switch {
	case decision == "approved" && askedBy == c.Sub && !owner:
		return forbidden("Someone else approves what you asked for.")
	case !founder && askedBy != c.Sub:
		return forbidden("Only the owner or cofounder decides this.")
	}
	var asker claims
	if decision == "approved" {
		// What they asked for runs as them, so they must still be staff who may ask for it, with an account that still works.
		if err := s.db.QueryRow(ctx, `SELECT id::text, email FROM users WHERE id::text = $1 AND disabled_at IS NULL`, askedBy).Scan(&asker.Sub, &asker.Email); errors.Is(err, pgx.ErrNoRows) {
			return conflict("The account that asked for this no longer works. Refuse it.")
		} else if err != nil {
			return err
		}
		profile, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, askedBy)
		if err != nil {
			return errAccessUnavailable
		}
		if !platformStaff(profile.PlatformRole) {
			return conflict("The person who asked for this no longer manages staff. Refuse it.")
		}
		asker.MFA = true // they passed it when they asked: nothing is stored without it
	}
	// Claimed before it runs, so two founders (or two clicks) never run it twice.
	tag, err := s.db.Exec(ctx, `UPDATE staff_approvals SET decided_by = $2, decided_at = $3, decision = $4 WHERE id = $1 AND decided_at IS NULL`, id, c.Sub, t, decision)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("Someone else just decided this.")
	}
	s.logAccess(ctx, "platform", "", c.Sub, askedBy, "", "staff.approval_"+decision, map[string]any{"approval_id": id, "what": summary})
	if decision == "approved" {
		if err := s.runApproved(r, asker, action, payload); err != nil {
			why := "It could not be done."
			var api *apiError
			if errors.As(err, &api) {
				why = api.message
			}
			if _, dbErr := s.db.Exec(ctx, `UPDATE staff_approvals SET decision = 'failed', failure = $2 WHERE id = $1`, id, why); dbErr != nil {
				log.Printf("WARN approval %s failed and could not be marked: %v", id, dbErr)
			}
			s.logAccess(ctx, "platform", "", c.Sub, askedBy, "", "staff.approval_failed", map[string]any{"approval_id": id, "what": summary, "reason": why})
			return err
		}
	}
	if decision == "refused" && action == actionInvite {
		if err := s.refuseManagementInvite(r, c, payload); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "decision": decision})
	return nil
}

// runApproved does a stored action as the person who asked for it.
func (s *server) runApproved(r *http.Request, asker claims, action string, payload json.RawMessage) error {
	var err error
	switch action {
	case actionPause:
		var b pauseBody
		if err = json.Unmarshal(payload, &b); err == nil {
			_, err = s.setPaused(r, asker, b)
		}
	case actionMembership:
		var b membershipBody
		if err = json.Unmarshal(payload, &b); err == nil {
			_, err = s.membershipGiven(r, asker, b)
		}
	case actionBreach:
		var b breachBody
		if err = json.Unmarshal(payload, &b); err == nil {
			_, err = s.breachSent(r, asker, b)
		}
	case actionSystemAdmin:
		var b staffRoleBody
		if err = json.Unmarshal(payload, &b); err == nil {
			_, err = s.setStaffRole(r, asker, b)
		}
	case actionInvite:
		var b inviteApproval
		if err = json.Unmarshal(payload, &b); err == nil {
			err = s.sendApprovedInvite(r, asker, b)
		}
	default:
		err = bad("That action is not known any more.")
	}
	return err
}
