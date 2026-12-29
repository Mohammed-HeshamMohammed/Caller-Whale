package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type adminStaffMember struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

func (s *server) staffActor(r *http.Request, manage bool) (claims, error) {
	c, err := s.person(r)
	if err != nil {
		return claims{}, err
	}
	if !c.MFA {
		return claims{}, newError(http.StatusForbidden, "mfa_required", "This sign-in has not passed your second step. Enter your authenticator code first.")
	}
	if s.cfg.authzURL == "" || s.cfg.authzToken == "" {
		return claims{}, errAccessUnavailable
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return claims{}, errAccessUnavailable
	}
	// A viewer looks and never changes anything, whatever a route asks for; support works in the dashboard but does not manage it.
	if profile.PlatformRole == "viewer" && r.Method != http.MethodGet && r.Method != http.MethodHead {
		return claims{}, newError(http.StatusForbidden, "read_only", "Your account has the viewer role: it is read-only.")
	}
	if !manage && dashboardStaff(profile.PlatformRole) {
		return c, nil
	}
	if !platformStaff(profile.PlatformRole) {
		held := "no staff role"
		if profile.PlatformRole != "" {
			held = "the " + strings.ToLower(roleWords(profile.PlatformRole)) + " role"
		}
		if manage {
			return claims{}, newError(http.StatusForbidden, "not_staff", "Only the platform owner, cofounder and system admins can manage staff. Your account has "+held+".")
		}
		return claims{}, newError(http.StatusForbidden, "not_staff", "This dashboard is for Caller Whale staff. Your account has "+held+".")
	}
	return c, nil
}

func (s *server) adminStaff(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, false); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.cfg.authzURL+"/v1/staff", nil)
	if err != nil {
		return errAccessUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.authzToken)
	res, err := (&http.Client{Timeout: 4 * time.Second}).Do(req)
	if err != nil {
		return errAccessUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errAccessUnavailable
	}
	var listed struct {
		Staff []adminStaffMember `json:"staff"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&listed); err != nil {
		return errAccessUnavailable
	}
	ends, err := s.accessEndsIn(r.Context(), "platform", "")
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(listed.Staff))
	for _, member := range listed.Staff {
		ids = append(ids, member.UserID)
	}
	seen, err := s.lastActive(r.Context(), ids)
	if err != nil {
		return err
	}
	staff := []map[string]any{}
	for _, member := range listed.Staff {
		var email, name string
		if err := s.db.QueryRow(r.Context(), "SELECT email, display_name FROM users WHERE id = $1", member.UserID).Scan(&email, &name); errors.Is(err, pgx.ErrNoRows) {
			// Bootstrap roles can refer to an account that has not yet signed in here.
			staff = append(staff, map[string]any{"role": member.Role, "name": "Account not found in auth"})
			continue
		} else if err != nil {
			return err
		}
		person := map[string]any{"role": member.Role, "name": name, "email": email, "user_id": member.UserID, "last_active_at": seen[member.UserID]}
		if at := ends[member.UserID]; at > 0 {
			person["access_ends_at"] = at
		}
		staff = append(staff, person)
	}
	writeJSON(w, http.StatusOK, map[string]any{"staff": staff})
	return nil
}

func (s *server) assignStaff(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	var body staffRoleBody
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	// System admins (back, D391), support, viewers and testers; the owner and cofounder are permanent and never given here.
	if body.Email == "" || !assignableStaffRole(body.Role) {
		return bad("Choose an account email and a staff role: system admin, support, viewer, tester, or none.")
	}
	if _, err := s.staffTarget(r, body.Email); err != nil {
		return err
	}
	// Making someone a system admin gives them nearly everything: a founder approves it first, unless a founder is asking.
	if body.Role == "system_admin" {
		if asked, err := s.askApproval(w, r, c, actionSystemAdmin, "Make "+body.Email+" a system admin", body); err != nil || asked {
			return err
		}
	}
	done, err := s.setStaffRole(r, c, body)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, done)
	return nil
}

type staffRoleBody struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

// staffTarget is the working account of an email.
func (s *server) staffTarget(r *http.Request, email string) (string, error) {
	var target string
	err := s.db.QueryRow(r.Context(), "SELECT id FROM users WHERE email = $1 AND disabled_at IS NULL", email).Scan(&target)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", newError(http.StatusNotFound, "account_not_found", "That account has not signed in to Caller Whale yet.")
	}
	return target, err
}

// setStaffRole gives or takes a staff role as one person (checked by the caller), and records it.
func (s *server) setStaffRole(r *http.Request, c claims, body staffRoleBody) (map[string]any, error) {
	target, err := s.staffTarget(r, body.Email)
	if err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(map[string]any{"actor_id": c.Sub, "actor_second_step": c.MFA, "role": body.Role})
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPut, s.cfg.authzURL+"/v1/staff/"+target, bytes.NewReader(payload))
	if err != nil {
		return nil, errAccessUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.authzToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 4 * time.Second}).Do(req)
	if err != nil {
		return nil, errAccessUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		// The roles service says exactly why (not staff, the founders cannot change, a role it refuses): pass its words on, so the
		// person sees the real reason, not one sentence for every refusal.
		var refused struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&refused)
		if res.StatusCode >= 500 || refused.Error == "" {
			return nil, errAccessUnavailable
		}
		code := map[int]string{http.StatusForbidden: "staff_refused", http.StatusBadRequest: "bad_request", http.StatusNotFound: "not_found", http.StatusConflict: "conflict"}[res.StatusCode]
		if code == "" {
			code = "staff_refused"
		}
		return nil, newError(res.StatusCode, code, refused.Error)
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, target, body.Email, "staff.role_set", map[string]any{"role": body.Role})
	if body.Role == "" {
		_ = s.setAccessEnd(r.Context(), "platform", "", target, 0, c.Sub)
	}
	return map[string]any{"ok": true}, nil
}

// assignableStaffRole is a staff role the dashboard may give or take: system admin, support, viewer, tester, or "" to take it away.
func assignableStaffRole(role string) bool { return role == "" || endableStaffRole(role) }

// endableStaffRole is a staff role that can end on a date: every one but the owner's and cofounder's, which are permanent.
func endableStaffRole(role string) bool {
	return role == "system_admin" || role == "support" || role == "viewer" || role == "tester"
}

// dashboardStaff may open the staff dashboard: platformStaff, support (works there, manages nothing) and viewers (read only).
func dashboardStaff(role string) bool { return platformStaff(role) || role == "support" || role == "viewer" }
