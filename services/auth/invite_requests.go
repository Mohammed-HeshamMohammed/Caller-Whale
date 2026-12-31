package main

// Invite requests: unless an agency's owner turns off "team leads' invitations need my approval", an invitation a team lead sends
// waits (awaiting_approval): it is not emailed, and the invited person cannot open or accept it. The owner approves it, which
// sends it with its full validity from then, or denies it, which ends it. Both are in the access history.

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// waitingRequest reads an invitation that waits for approval, for the agency's owner or an admin.
func (s *server) waitingRequest(r *http.Request) (invitation, claims, error) {
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return invitation{}, claims{}, bad("Choose a valid invitation.")
	}
	item, err := scanInvitation(s.db.QueryRow(r.Context(), `SELECT `+invitationColumns+invitationFrom+`WHERE i.id=$1 AND i.scope='workspace' AND i.awaiting_approval AND i.accepted_at IS NULL AND i.revoked_at IS NULL`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return invitation{}, claims{}, newError(http.StatusNotFound, "not_found", "No invitation waits for approval here. It may have been approved, denied or withdrawn.")
	}
	if err != nil {
		return invitation{}, claims{}, err
	}
	c, err := s.workspaceActor(r, item.OrgID)
	if err != nil {
		return invitation{}, claims{}, err
	}
	return item, c, nil
}

// approveInvitation is POST /v1/invitations/{id}/approve: the owner lets a team lead's invitation go. It is emailed now and lasts
// the agency's full validity from now.
func (s *server) approveInvitation(w http.ResponseWriter, r *http.Request) error {
	item, c, err := s.waitingRequest(r)
	if err != nil {
		return err
	}
	settings, err := s.invitationSettings(r.Context(), item.OrgID)
	if err != nil {
		return err
	}
	expires := invitationDeadline(item.Scope, now(), settings.ValidDays)
	tag, err := s.db.Exec(r.Context(), `UPDATE access_invitations SET awaiting_approval=false, expires_at=$1 WHERE id=$2 AND awaiting_approval AND revoked_at IS NULL AND accepted_at IS NULL`, expires, item.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("This invitation just changed. Look again.")
	}
	state, err := s.emailInvitation(r.Context(), item.ID, item.InvitedBy, item.Email, item.OrgName, item.Role, item.Scope, settings.ValidDays, "", "")
	if err != nil {
		return err
	}
	s.logInvitation(r.Context(), item, c.Sub, "", "invitation.approved", map[string]any{"sent_by": item.InvitedBy})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "delivery_state": state, "expires_at": expires})
	return nil
}

// denyInvitation is POST /v1/invitations/{id}/deny: the owner says no; the team lead sees it was not approved.
func (s *server) denyInvitation(w http.ResponseWriter, r *http.Request) error {
	item, c, err := s.waitingRequest(r)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE access_invitations SET revoked_at=$1, revoked_reason='denied', link_key_hash=NULL WHERE id=$2 AND awaiting_approval AND revoked_at IS NULL AND accepted_at IS NULL`, now(), item.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("This invitation just changed. Look again.")
	}
	s.logInvitation(r.Context(), item, c.Sub, "", "invitation.denied", map[string]any{"sent_by": item.InvitedBy})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
