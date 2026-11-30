package main

// The access history: every change to who can get in that the sign-in service makes (invitations, staff roles, memberships), so
// the owner can look back at who did what and when. A failure to write it is logged, never fatal: the change already happened.

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const accessLogDays = 730

type accessEntry struct {
	ID          string         `json:"id"`
	At          int64          `json:"at"`
	ActorID     string         `json:"actor_id"`
	ActorName   string         `json:"actor_name"`
	TargetID    string         `json:"target_id"`
	TargetName  string         `json:"target_name"`
	TargetEmail string         `json:"target_email"`
	Action      string         `json:"action"`
	Detail      map[string]any `json:"detail"`
}

// logAccess writes one change: scope "platform" (the management) or "workspace" with its org.
func (s *server) logAccess(ctx context.Context, scope, org, actor, targetID, targetEmail, action string, detail map[string]any) {
	if detail == nil {
		detail = map[string]any{}
	}
	at := now()
	if _, err := s.db.Exec(ctx, `INSERT INTO access_log (scope, org_id, at, actor_id, target_id, target_email, action, detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		scope, org, at, actor, targetID, targetEmail, action, detail); err != nil {
		log.Printf("WARN the access history (%s %s): %v", scope, action, err)
		return
	}
	if scope == "platform" {
		s.alertFounders(ctx, actor, targetEmail, action, detail)
	}
	if _, err := s.db.Exec(ctx, `DELETE FROM access_log WHERE at < $1`, at-int64(accessLogDays*24*3600)); err != nil {
		log.Printf("WARN trimming the access history: %v", err)
	}
}

// logInvitation writes a change to one invitation.
func (s *server) logInvitation(ctx context.Context, item invitation, actor, targetID, action string, detail map[string]any) {
	if detail == nil {
		detail = map[string]any{}
	}
	detail["invitation_id"] = item.ID
	if item.Role != "" {
		detail["role"] = item.Role
	}
	if len(item.Roles) > 0 {
		detail["roles"] = item.Roles
	}
	if item.OpenLink && item.Email == "" {
		detail["open_link"] = true
	}
	if item.LinkName != "" {
		detail["link_name"] = item.LinkName
	}
	s.logAccess(ctx, item.Scope, item.OrgID, actor, targetID, item.Email, action, detail)
}

// readAccessLog is the newest entries of one scope (and org) from the last days, names filled in; with actions, only those.
func (s *server) readAccessLog(ctx context.Context, scope, org, onlyActor string, days int, actions ...string) ([]accessEntry, error) {
	if days < 1 || days > accessLogDays {
		days = 90
	}
	since := now() - int64(days)*int64(24*time.Hour/time.Second)
	rows, err := s.db.Query(ctx, `SELECT l.id, l.at, l.actor_id, coalesce(a.display_name, ''), l.target_id, coalesce(t.display_name, ''), l.target_email, l.action, l.detail
		FROM access_log l LEFT JOIN users a ON a.id::text = l.actor_id LEFT JOIN users t ON t.id::text = l.target_id
		WHERE l.scope = $1 AND l.org_id = $2 AND l.at >= $3 AND ($4 = '' OR l.actor_id = $4) AND (cardinality($5::text[]) = 0 OR l.action = ANY($5)) ORDER BY l.at DESC, l.id DESC LIMIT 500`, scope, org, since, onlyActor, nonNilStrings(actions))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []accessEntry{}
	for rows.Next() {
		var e accessEntry
		var id int64
		if err := rows.Scan(&id, &e.At, &e.ActorID, &e.ActorName, &e.TargetID, &e.TargetName, &e.TargetEmail, &e.Action, &e.Detail); err != nil {
			return nil, err
		}
		e.ID = "a" + strconv.FormatInt(id, 10)
		out = append(out, e)
	}
	return out, rows.Err()
}

// adminAccessLog answers GET /v1/admin/access-log?days=&action=one,two: the management's access history, for the owner, cofounder and system admins.
func (s *server) adminAccessLog(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	var actions []string
	if only := r.URL.Query().Get("action"); only != "" {
		actions = strings.Split(only, ",")
	}
	entries, err := s.readAccessLog(r.Context(), "platform", "", "", days, actions...)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
	return nil
}
