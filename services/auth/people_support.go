package main

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// What support may do for one member (the Members page): help them back in, and note what was done. None of it locks anyone out.

// resendPersonConfirmation is POST /v1/admin/people/{user}/confirmation: a new confirmation link to the person's own email.
func (s *server) resendPersonConfirmation(w http.ResponseWriter, r *http.Request) error {
	c, user, email, err := s.personToActOnAs(r, false)
	if err != nil {
		return err
	}
	ctx := r.Context()
	var name string
	var verified bool
	if err := s.db.QueryRow(ctx, "SELECT display_name, email_verified_at IS NOT NULL FROM users WHERE id = $1", user).Scan(&name, &verified); err != nil {
		return err
	}
	if verified {
		return conflict("This email is already confirmed.")
	}
	if s.mail == nil {
		return newError(http.StatusServiceUnavailable, "mail_off", "Emails can't be sent from here right now.")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	token, err := newVerification(ctx, tx, user)
	if err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if !s.sendConfirmation(ctx, email, name, token) {
		// 503, not 502: Cloudflare puts its own page in place of a 502, and the browser never sees these words.
		return newError(http.StatusServiceUnavailable, "not_sent", "The email could not be sent. Try again in a moment.")
	}
	s.logAccess(ctx, "platform", "", c.Sub, user, email, "staff.confirmation_sent", nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// sendPersonReset is POST /v1/admin/people/{user}/password-reset: a password-reset link to the person's own email. Staff never see
// the link, and the same limit as "Forgot password" applies.
func (s *server) sendPersonReset(w http.ResponseWriter, r *http.Request) error {
	c, user, email, err := s.personToActOnAs(r, false)
	if err != nil {
		return err
	}
	if !s.resets.allow(email, clock()) {
		return newError(http.StatusTooManyRequests, "too_many", "A reset link was sent to this person a moment ago. Wait a few minutes.")
	}
	if err := s.fb.sendPasswordReset(r.Context(), email); err != nil {
		return newError(http.StatusServiceUnavailable, "not_sent", "The email could not be sent. Try again in a moment.")
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, user, email, "staff.reset_sent", nil)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

type personNote struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Note      string `json:"note"`
	CreatedAt int64  `json:"created_at"`
}

// personNotes is GET /v1/admin/people/{user}/notes, newest first, for anyone in the staff dashboard.
func (s *server) personNotes(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	user := r.PathValue("user")
	if _, err := uuid.Parse(user); err != nil {
		return bad("Choose a valid person.")
	}
	rows, err := s.db.Query(r.Context(), "SELECT id::text, author_name, note, created_at FROM person_notes WHERE user_id = $1 ORDER BY created_at DESC, id LIMIT 200", user)
	if err != nil {
		return err
	}
	defer rows.Close()
	notes := []personNote{}
	for rows.Next() {
		var n personNote
		if err := rows.Scan(&n.ID, &n.Author, &n.Note, &n.CreatedAt); err != nil {
			return err
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"notes": notes})
	return nil
}

// addPersonNote is POST /v1/admin/people/{user}/notes {note}: support and up; a viewer is refused by staffActor.
func (s *server) addPersonNote(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	user := r.PathValue("user")
	if _, err := uuid.Parse(user); err != nil {
		return bad("Choose a valid person.")
	}
	var body struct {
		Note string `json:"note"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	note := strings.TrimSpace(body.Note)
	if note == "" {
		return bad("Write the note.")
	}
	if utf8.RuneCountInString(note) > 2000 {
		return bad("Keep the note under 2,000 characters.")
	}
	ctx := r.Context()
	var email, author string
	if err := s.db.QueryRow(ctx, "SELECT email FROM users WHERE id = $1", user).Scan(&email); err != nil {
		return newError(http.StatusNotFound, "not_found", "No such person.")
	}
	_ = s.db.QueryRow(ctx, "SELECT display_name FROM users WHERE id::text = $1", c.Sub).Scan(&author)
	var n personNote
	if err := s.db.QueryRow(ctx, "INSERT INTO person_notes (user_id, author_id, author_name, note, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING id::text, author_name, note, created_at",
		user, c.Sub, author, note, now()).Scan(&n.ID, &n.Author, &n.Note, &n.CreatedAt); err != nil {
		return err
	}
	s.logAccess(ctx, "platform", "", c.Sub, user, email, "staff.person_note", nil)
	writeJSON(w, http.StatusOK, n)
	return nil
}
