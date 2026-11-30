package main

// Open invitation links: a management invitation made without an email address, for someone whose address the sender does not
// have. The link carries a one-time key like any invitation link. Whoever opens it first, signed in already or signing up inside
// it, claims it: its email becomes theirs and its key is used up, so it works once and for one account. After that it is an
// ordinary invitation for that address: the address must be confirmed, and accepting gives what it names. Its sender opening it
// never uses it up, nor does anyone it cannot give its access to (someone who already has a platform role, for one).

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const openLinkSeconds = int64(24 * time.Hour / time.Second) // an open link nobody has claimed works this long: anyone holding it can use it

// claimOpenLink makes an open link this account's invitation: its address, its key used up, and from now the seven days of an
// invitation sent to an address (the person may still have to confirm theirs).
func (s *server) claimOpenLink(ctx context.Context, id, user, email string) error {
	at := now()
	tag, err := s.db.Exec(ctx, `UPDATE access_invitations SET email=$2, claimed_at=$3, link_key_hash=NULL, expires_at=GREATEST(expires_at, $4)
		WHERE id=$1 AND open_link AND email='' AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>$3`,
		id, strings.ToLower(email), at, invitationDeadline("platform", at, managementValidDays))
	if err != nil {
		if strings.Contains(err.Error(), "access_invitations_open") {
			return conflict("An invitation for your address is already waiting. Accept that one instead.")
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return newError(http.StatusGone, "used", "This invitation link was already used or has ended. Ask for a new one.")
	}
	return nil
}

// claimInvitation answers POST /v1/me/invitations/{id}/claim {key}: the invitation link was opened by someone signed in. An open
// link nobody has claimed becomes theirs, when it can give them what it names; any other invitation is left as it is (accepting
// it checks the address).
func (s *server) claimInvitation(w http.ResponseWriter, r *http.Request) error {
	c, err := s.person(r)
	if err != nil {
		return err
	}
	var body struct {
		Key string `json:"key"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return bad("Choose a valid invitation.")
	}
	var open bool
	var email, invitedBy string
	err = s.db.QueryRow(r.Context(), "SELECT open_link, email, invited_by FROM access_invitations WHERE id=$1", id).Scan(&open, &email, &invitedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "Invitation not found.")
	}
	if err != nil {
		return err
	}
	mine := strings.ToLower(c.Email)
	switch {
	case !open:
		writeJSON(w, http.StatusOK, map[string]any{"claimed": false})
		return nil
	case email == mine:
		writeJSON(w, http.StatusOK, map[string]any{"claimed": true})
		return nil
	case email != "":
		return newError(http.StatusGone, "used", "This invitation link was already used. Ask for a new one.")
	}
	inv, err := s.invitationByKey(r.Context(), id, body.Key)
	if err != nil {
		return err
	}
	if inv == nil {
		return forbidden("This invitation link has ended or was already used. Ask for a new invitation.")
	}
	if invitedBy == c.Sub {
		return newError(http.StatusConflict, "own_link", "This is your invitation link. Send it to the person you are inviting: opening it yourself does not use it.")
	}
	item, err := scanInvitation(s.db.QueryRow(r.Context(), `SELECT `+invitationColumns+invitationFrom+`WHERE i.id=$1`, id))
	if err != nil {
		return err
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return errAccessUnavailable
	}
	if founderRole(profile.PlatformRole) {
		return newError(http.StatusConflict, "own_link", "You run Caller Whale, so this link is not for you. Send it to the person you are inviting: opening it does not use it.")
	}
	if err := managementPlanOf(item).fitsAccount(item.Role, profile); err != nil {
		return err
	}
	if err := s.claimOpenLink(r.Context(), id, c.Sub, mine); err != nil {
		return err
	}
	s.logInvitation(r.Context(), item, c.Sub, c.Sub, "invitation.claimed", map[string]any{"email": mine})
	writeJSON(w, http.StatusOK, map[string]any{"claimed": true})
	return nil
}
