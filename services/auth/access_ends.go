package main

// Access that ends on a date (access_ends): set on a staff member or an agency member, or carried by an invitation (access_days)
// and started when it is accepted. Two days before, the person who set it and the person are emailed; on the day the access is
// taken away by itself, as the person who set it, and the access history records it.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	maxAccessDays   = 365
	accessReminder  = int64(2 * 24 * 60 * 60) // the email two days before
	accessEndsCheck = 5 * time.Minute
)

// setAccessEnd sets (or, with endsAt 0, clears) when someone's access ends. Setting it again starts the reminder over.
func (s *server) setAccessEnd(ctx context.Context, scope, org, user string, endsAt int64, by string) error {
	if endsAt == 0 {
		_, err := s.db.Exec(ctx, `DELETE FROM access_ends WHERE scope=$1 AND org_id=$2 AND user_id=$3`, scope, org, user)
		return err
	}
	_, err := s.db.Exec(ctx, `INSERT INTO access_ends (scope, org_id, user_id, ends_at, set_by, set_at) VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (scope, org_id, user_id) DO UPDATE SET ends_at=EXCLUDED.ends_at, set_by=EXCLUDED.set_by, set_at=EXCLUDED.set_at, reminded_at=NULL, ended_at=NULL, last_error=''`,
		scope, org, user, endsAt, by, now())
	return err
}

// accessEndsIn is when each person's access ends in one place, for those that have not ended yet.
func (s *server) accessEndsIn(ctx context.Context, scope, org string) (map[string]int64, error) {
	rows, err := s.db.Query(ctx, `SELECT user_id, ends_at FROM access_ends WHERE scope=$1 AND org_id=$2 AND ended_at IS NULL`, scope, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var user string
		var at int64
		if err := rows.Scan(&user, &at); err != nil {
			return nil, err
		}
		out[user] = at
	}
	return out, rows.Err()
}

type accessEndBody struct {
	// When the access ends (seconds), or Days from now; 0 for both keeps it with no end.
	EndsAt int64 `json:"ends_at"`
	Days   int   `json:"days"`
}

// endsAtFrom checks the asked-for end: from an hour to a year from now, or none.
func endsAtFrom(body accessEndBody) (int64, error) {
	if body.Days < 0 || body.Days > maxAccessDays {
		return 0, bad(fmt.Sprintf("Choose from 1 to %d days, or no end.", maxAccessDays))
	}
	at := body.EndsAt
	if body.Days > 0 {
		at = now() + int64(body.Days)*24*60*60
	}
	if at != 0 && (at < now()+60*60 || at > now()+int64(maxAccessDays+1)*24*60*60) {
		return 0, bad(fmt.Sprintf("The end must be between an hour and %d days from now.", maxAccessDays))
	}
	return at, nil
}

// putAdminAccessEnd is PUT /v1/admin/access-ends/{user}: when a staff role (never a founder's) ends. The owner and cofounder
// only, with a second step done just now, like changing the role itself.
func (s *server) putAdminAccessEnd(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	user := r.PathValue("user")
	if _, err := uuid.Parse(user); err != nil {
		return bad("Choose a valid person.")
	}
	var body accessEndBody
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	at, err := endsAtFrom(body)
	if err != nil {
		return err
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, user)
	if err != nil {
		return errAccessUnavailable
	}
	if !endableStaffRole(profile.PlatformRole) {
		return bad("Only a system admin's, support person's, viewer's or tester's role can end on a date.")
	}
	if err := s.setAccessEnd(r.Context(), "platform", "", user, at, c.Sub); err != nil {
		return err
	}
	s.logAccessEnd(r.Context(), "platform", "", c.Sub, user, at)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "access_ends_at": at})
	return nil
}

// putWorkspaceAccessEnd is PUT /v1/orgs/{org}/access-ends/{user}: when a member's place in the agency ends. Whoever may manage
// the agency's people may set it, never on themself or on the owner.
func (s *server) putWorkspaceAccessEnd(w http.ResponseWriter, r *http.Request) error {
	org, user := r.PathValue("org"), r.PathValue("user")
	c, err := s.workspaceActor(r, org)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(user); err != nil {
		return bad("Choose a valid member.")
	}
	if user == c.Sub {
		return bad("You cannot set an end to your own access.")
	}
	var body accessEndBody
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	at, err := endsAtFrom(body)
	if err != nil {
		return err
	}
	var listed struct {
		Members []member `json:"members"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+org+"/members", nil, &listed); err != nil {
		return err
	}
	found := false
	for _, m := range listed.Members {
		if m.UserID == user {
			found = true
			for _, role := range m.Roles {
				if role == "owner" || role == "solo" {
					return bad("The owner's access does not end.")
				}
			}
		}
	}
	if !found {
		return newError(http.StatusNotFound, "not_found", "That person is not a member of this workspace.")
	}
	if err := s.setAccessEnd(r.Context(), "workspace", org, user, at, c.Sub); err != nil {
		return err
	}
	s.logAccessEnd(r.Context(), "workspace", org, c.Sub, user, at)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "access_ends_at": at})
	return nil
}

func (s *server) logAccessEnd(ctx context.Context, scope, org, actor, user string, at int64) {
	if at == 0 {
		s.logAccess(ctx, scope, org, actor, user, "", "access.end_cleared", nil)
		return
	}
	s.logAccess(ctx, scope, org, actor, user, "", "access.end_set", map[string]any{"ends_at": at})
}

// startInvitedAccessEnd starts the end an accepted invitation carries, as the person who sent it. When the access it gives is new, an
// end left from an earlier place there (removed outside this service, then invited back) is replaced, or cleared when it has none.
// When they held the access already (held), an end set on it stays as it is: the invitation only adds its own where there is none.
func (s *server) startInvitedAccessEnd(ctx context.Context, item invitation, user string, held bool) {
	var days int
	if err := s.db.QueryRow(ctx, `SELECT access_days FROM access_invitations WHERE id=$1`, item.ID).Scan(&days); err != nil {
		return
	}
	if held {
		var set bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM access_ends WHERE scope=$1 AND org_id=$2 AND user_id=$3 AND ended_at IS NULL)`, item.Scope, item.OrgID, user).Scan(&set); err != nil || set || days <= 0 {
			return
		}
	}
	if days <= 0 {
		if err := s.setAccessEnd(ctx, item.Scope, item.OrgID, user, 0, item.InvitedBy); err != nil {
			log.Printf("WARN could not clear an earlier access end (%s): %v", item.ID, err)
		}
		return
	}
	at := now() + int64(days)*24*60*60
	if err := s.setAccessEnd(ctx, item.Scope, item.OrgID, user, at, item.InvitedBy); err != nil {
		log.Printf("WARN could not start the end of invited access (%s): %v", item.ID, err)
		return
	}
	s.logAccess(ctx, item.Scope, item.OrgID, item.InvitedBy, user, item.Email, "access.end_set", map[string]any{"ends_at": at, "invitation_id": item.ID})
}

// watchAccessEnds sends the reminders and ends the access that is due, every few minutes until ctx ends.
func (s *server) watchAccessEnds(ctx context.Context) {
	tick := time.NewTicker(accessEndsCheck)
	defer tick.Stop()
	for {
		s.remindAccessEnds(ctx)
		s.endDueAccess(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

type dueAccess struct {
	scope, org, user, by string
	endsAt               int64
}

func (s *server) dueAccess(ctx context.Context, where string, args ...any) []dueAccess {
	rows, err := s.db.Query(ctx, `SELECT scope, org_id, user_id, set_by, ends_at FROM access_ends WHERE ended_at IS NULL AND `+where+` ORDER BY last_error <> '', ends_at LIMIT 100`, args...)
	if err != nil {
		log.Printf("WARN looking for access that ends: %v", err)
		return nil
	}
	defer rows.Close()
	out := []dueAccess{}
	for rows.Next() {
		var d dueAccess
		if rows.Scan(&d.scope, &d.org, &d.user, &d.by, &d.endsAt) == nil {
			out = append(out, d)
		}
	}
	return out
}

func (s *server) remindAccessEnds(ctx context.Context) {
	for _, d := range s.dueAccess(ctx, `reminded_at IS NULL AND ends_at > $1 AND ends_at <= $2`, now(), now()+accessReminder) {
		if s.mail != nil {
			var person, personEmail, setterEmail string
			_ = s.db.QueryRow(ctx, `SELECT display_name, email FROM users WHERE id::text=$1`, d.user).Scan(&person, &personEmail)
			_ = s.db.QueryRow(ctx, `SELECT email FROM users WHERE id::text=$1`, d.by).Scan(&setterEmail)
			where := "Caller Whale's management"
			if d.scope == "workspace" {
				where = "the agency"
			}
			when := time.Unix(d.endsAt, 0).UTC().Format("2 January 2006, 15:04 UTC")
			link := strings.TrimRight(s.cfg.landingURL, "/") + "/dashboard"
			if setterEmail != "" {
				name := person
				if name == "" {
					name = personEmail
				}
				s.sendAccessEmail(ctx, setterEmail, name+"'s access ends in two days", name+"'s access to "+where+" ends on "+when+". Extend it or remove the end in the dashboard to keep it.", link)
			}
			if personEmail != "" && personEmail != setterEmail {
				s.sendAccessEmail(ctx, personEmail, "Your Caller Whale access ends in two days", "Your access to "+where+" ends on "+when+". Ask the person who gave it to you if you need it longer.", link)
			}
		}
		if _, err := s.db.Exec(ctx, `UPDATE access_ends SET reminded_at=$1 WHERE scope=$2 AND org_id=$3 AND user_id=$4`, now(), d.scope, d.org, d.user); err != nil {
			log.Printf("WARN marking an access reminder: %v", err)
		}
	}
}

func (s *server) sendAccessEmail(ctx context.Context, to, title, message, link string) {
	if err := s.mail.sendTemplate(ctx, "access_ending", to, map[string]any{"title": title, "message": message, "link": link}); err != nil {
		log.Printf("WARN access ending email: %v", err)
	}
}

func (s *server) endDueAccess(ctx context.Context) {
	for _, d := range s.dueAccess(ctx, `ends_at <= $1`, now()) {
		actor, err := s.takeAccessAway(ctx, d)
		if err != nil {
			log.Printf("WARN could not end %s access of %s: %v", d.scope, d.user, err)
			_, _ = s.db.Exec(ctx, `UPDATE access_ends SET last_error=$1 WHERE scope=$2 AND org_id=$3 AND user_id=$4`, err.Error(), d.scope, d.org, d.user)
			continue
		}
		if _, err := s.db.Exec(ctx, `UPDATE access_ends SET ended_at=$1, last_error='' WHERE scope=$2 AND org_id=$3 AND user_id=$4`, now(), d.scope, d.org, d.user); err != nil {
			log.Printf("WARN marking ended access: %v", err)
		}
		ended := map[string]any{"ends_at": d.endsAt}
		if actor != d.by {
			ended["set_by"] = d.by // its setter could no longer remove it: the owner's standing did
		}
		s.logAccess(ctx, d.scope, d.org, actor, d.user, "", "access.ended", ended)
		if d.scope == "workspace" {
			s.cancelInvitationsBy(ctx, d.org, d.user)
		}
	}
}

// takeAccessAway removes the staff role, or the place in the agency, as the person who set the end. When they can no longer
// remove it (they left the agency, or lost the role that let them set it), it is removed as the agency's owner, or as Caller
// Whale's owner for a staff role, so an end once set always happens. It answers who it acted as.
func (s *server) takeAccessAway(ctx context.Context, d dueAccess) (string, error) {
	err := s.removeAccess(ctx, d, d.by)
	if err == nil || !strings.Contains(err.Error(), "answered 403") {
		return d.by, err
	}
	stand, findErr := s.endingActor(ctx, d)
	if findErr != nil || stand == "" || stand == d.by {
		return d.by, err
	}
	return stand, s.removeAccess(ctx, d, stand)
}

func (s *server) removeAccess(ctx context.Context, d dueAccess, actor string) error {
	if d.scope == "platform" {
		profile, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, d.user)
		if err != nil {
			return err
		}
		if profile.PlatformRole == "" {
			return nil // already taken away by hand
		}
		if !endableStaffRole(profile.PlatformRole) {
			return fmt.Errorf("the role %s does not end", profile.PlatformRole)
		}
		return s.authzDo(ctx, http.MethodPut, "/v1/staff/"+d.user, map[string]any{"actor_id": actor, "actor_second_step": true, "role": ""})
	}
	err := s.authzDo(ctx, http.MethodDelete, "/v1/orgs/"+d.org+"/members/"+d.user, map[string]any{"actor_id": actor, "actor_second_step": true,
		"reason": "Their access was set to end on " + time.Unix(d.endsAt, 0).UTC().Format("2 January 2006") + "."})
	if err != nil && strings.Contains(err.Error(), "404") {
		return nil // no longer a member
	}
	return err
}

// endingActor is who an end acts as when its setter cannot: the agency's owner, or Caller Whale's owner.
func (s *server) endingActor(ctx context.Context, d dueAccess) (string, error) {
	if d.scope == "workspace" {
		var about struct {
			OwnerID string `json:"owner_id"`
		}
		err := s.authzGet(ctx, "/v1/orgs/"+d.org, &about)
		return about.OwnerID, err
	}
	var listed struct {
		Staff []struct {
			UserID string `json:"user_id"`
			Role   string `json:"role"`
		} `json:"staff"`
	}
	if err := s.authzGet(ctx, "/v1/staff", &listed); err != nil {
		return "", err
	}
	for _, member := range listed.Staff {
		if member.Role == "owner" {
			return member.UserID, nil
		}
	}
	return "", nil
}

// authzGet reads one of authorization's answers outside a request.
func (s *server) authzGet(ctx context.Context, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.authzURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.authzToken)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("authorization answered %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(into)
}

// authzDo is one call to authorization outside a request.
func (s *server) authzDo(ctx context.Context, method, path string, body any) error {
	if s.cfg.authzURL == "" || s.cfg.authzToken == "" {
		return errAccessUnavailable
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, method, s.cfg.authzURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.authzToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("authorization answered %d: %s", res.StatusCode, strings.TrimSpace(string(answer)))
	}
	return nil
}
