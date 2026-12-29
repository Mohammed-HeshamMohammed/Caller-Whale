package main

// Management invitations that give system admin or an agency: a founder approves them, unless a founder sends them (approvals.go). Until then the invitation is
// kept awaiting_approval: its link does nothing, it is not emailed, and the invited person neither sees nor accepts it.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type inviteApproval struct {
	InvitationID string `json:"invitation_id"`
}

// inviteWords is what a management invitation gives, for the founder who decides.
func inviteWords(plan managementPlan, role string) string {
	words := plan.words(role)
	if words == "" {
		words = roleWords(role)
	}
	if g := plan.gift; g != nil {
		words += " (" + g.Plan + ", " + g.Payment + ")"
	}
	return words
}

// sendApprovedInvite lets an approved management invitation go: its link works from now, for its full time, and it is emailed when it
// has an address.
func (s *server) sendApprovedInvite(r *http.Request, asker claims, b inviteApproval) error {
	ctx := r.Context()
	profile, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, asker.Sub)
	if err != nil {
		return errAccessUnavailable
	}
	if !founderRole(profile.PlatformRole) {
		return conflict("The person who sent this is no longer the owner or a cofounder.")
	}
	item, err := scanInvitation(s.db.QueryRow(ctx, `SELECT `+invitationColumns+invitationFrom+`WHERE i.id=$1 AND i.scope='platform'`, b.InvitationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return conflict("That invitation is gone.")
	}
	if err != nil {
		return err
	}
	open := item.OpenLink && item.Email == ""
	expires := invitationDeadline("platform", now(), managementValidDays)
	if open {
		expires = now() + openLinkSeconds
	}
	tag, err := s.db.Exec(ctx, `UPDATE access_invitations SET awaiting_approval=false, expires_at=$1, delivery_state='link' WHERE id=$2 AND awaiting_approval AND revoked_at IS NULL AND accepted_at IS NULL`, expires, item.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("That invitation was withdrawn or has ended.")
	}
	if !open {
		if _, err := s.emailInvitation(ctx, item.ID, item.InvitedBy, item.Email, item.OrgName, item.Role, item.Scope, managementValidDays, managementPlanOf(item).words(item.Role), ""); err != nil {
			return err
		}
	}
	s.logInvitation(ctx, item, asker.Sub, "", "invitation.sent", map[string]any{"approved": true})
	return nil
}

// closeInviteApproval ends the approval request of a management invitation that was withdrawn while it waited: there is nothing left
// to approve, so no founder approves it only to be told it failed. It shows as refused, by the person who withdrew it.
func (s *server) closeInviteApproval(ctx context.Context, invitationID, by string) {
	if _, err := s.db.Exec(ctx, `UPDATE staff_approvals SET decided_by=$1, decided_at=$2, decision='refused', failure='The invitation was withdrawn.'
		WHERE action=$3 AND payload->>'invitation_id'=$4 AND decided_at IS NULL`, by, now(), actionInvite, invitationID); err != nil {
		log.Printf("WARN the approval of withdrawn invitation %s was not closed: %v", invitationID, err)
	}
}

// refuseManagementInvite ends an invitation whose approval was refused or taken back. One already withdrawn stays so.
func (s *server) refuseManagementInvite(r *http.Request, c claims, payload json.RawMessage) error {
	var b inviteApproval
	if err := json.Unmarshal(payload, &b); err != nil {
		return err
	}
	item, err := scanInvitation(s.db.QueryRow(r.Context(), `SELECT `+invitationColumns+invitationFrom+`WHERE i.id=$1 AND i.scope='platform'`, b.InvitationID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE access_invitations SET revoked_at=$1, revoked_reason='denied', link_key_hash=NULL, link_name=NULL WHERE id=$2 AND awaiting_approval AND revoked_at IS NULL AND accepted_at IS NULL`, now(), item.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		s.logInvitation(r.Context(), item, c.Sub, "", "invitation.denied", map[string]any{"sent_by": item.InvitedBy})
	}
	return nil
}
