package main

import (
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The Members page (website dashboard): every account that is not staff, searched, filtered, sorted and paged by the server, so
// the page reaches everyone rather than the newest 500 (GET /v1/admin/members?page=1, without page the old full list answers).

type memberSpace struct {
	OrgID string   `json:"org_id"`
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
	Owner bool     `json:"owner"`
	// OwnerName is who owns the workspace, so a caller's row says whose agency they work under.
	OwnerName string `json:"owner_name,omitempty"`
	// People is how many are in the workspace, filled for the person who owns it.
	People int `json:"people,omitempty"`
}

// memberShows are the filters the page can combine; each one narrows the list further.
var memberShows = map[string]string{
	"no_two_step":  "u.totp_secret IS NULL",
	"unconfirmed":  "u.email_verified_at IS NULL",
	"disabled":     "u.disabled_at IS NOT NULL",
	"inactive":     "COALESCE((SELECT MAX(s.last_seen_at) FROM sessions s WHERE s.user_id = u.id), 0) < {inactive}",
	"new":          "u.created_at >= {new}",
	"no_workspace": "", // needs each person's workspaces, so it is applied after the database
	"agency_owner": "", // the same: owns a workspace
}

var memberSorts = map[string]string{
	"name":      "lower(COALESCE(NULLIF(u.display_name, ''), u.email))",
	"email":     "lower(u.email)",
	"joined":    "u.created_at",
	"last_seen": "COALESCE((SELECT MAX(s.last_seen_at) FROM sessions s WHERE s.user_id = u.id), 0)",
}

const (
	memberPageSize    = 50
	memberPageMax     = 200
	memberScanLimit   = 5000 // the most people read for the "not in a workspace" filter
	memberInactiveFor = 30 * 24 * time.Hour
)

// monthStart is the first moment of this month, UTC: "new" members joined since then.
func monthStart(now time.Time) int64 {
	y, m, _ := now.UTC().Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Unix()
}

func (s *server) membersPage(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	per, _ := strconv.Atoi(q.Get("per"))
	if per < 1 {
		per = memberPageSize
	}
	if per > memberPageMax && !strings.HasSuffix(r.URL.Path, "/export") {
		per = memberPageMax
	}
	order, ok := memberSorts[q.Get("sort")]
	if !ok {
		order = memberSorts["joined"]
	}
	dir := "DESC"
	if q.Get("dir") == "asc" {
		dir = "ASC"
	}
	shows := []string{}
	after := []string{} // the filters that need each person's workspaces
	for _, name := range strings.Split(q.Get("show"), ",") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		where, known := memberShows[name]
		if !known {
			return newError(http.StatusBadRequest, "bad_filter", "Unknown filter: "+name)
		}
		if name == "no_workspace" || name == "agency_owner" {
			after = append(after, name)
		} else {
			shows = append(shows, where)
		}
	}

	staff, err := s.staffIDs(ctx)
	if err != nil {
		return err
	}
	staffIDs := make([]string, 0, len(staff))
	for id := range staff {
		staffIDs = append(staffIDs, id)
	}
	now := time.Now()
	inactiveBefore, newSince := now.Add(-memberInactiveFor).Unix(), monthStart(now)
	// Each query numbers its own arguments: Postgres refuses an argument that the query doesn't use.
	args := []any{staffIDs}
	arg := func(value any) string { args = append(args, value); return "$" + strconv.Itoa(len(args)) }
	fill := func(cond string) string {
		if strings.Contains(cond, "{inactive}") {
			cond = strings.ReplaceAll(cond, "{inactive}", arg(inactiveBefore))
		}
		if strings.Contains(cond, "{new}") {
			cond = strings.ReplaceAll(cond, "{new}", arg(newSince))
		}
		return cond
	}
	base := "FROM users u WHERE NOT (u.id::text = ANY($1::text[]))"

	// The cards over the list: everyone, new this month, not seen in 30 days, without two-step.
	var counts struct {
		Members   int `json:"members"`
		New       int `json:"new"`
		Inactive  int `json:"inactive"`
		NoTwoStep int `json:"no_two_step"`
	}
	countQuery := "SELECT count(*), count(*) FILTER (WHERE " + fill(memberShows["new"]) + "), count(*) FILTER (WHERE " + fill(memberShows["inactive"]) + "), count(*) FILTER (WHERE " + memberShows["no_two_step"] + ") " + base
	if err := s.db.QueryRow(ctx, countQuery, args...).
		Scan(&counts.Members, &counts.New, &counts.Inactive, &counts.NoTwoStep); err != nil {
		return err
	}

	args = []any{staffIDs}
	where := base
	if text := strings.ToLower(strings.TrimSpace(q.Get("q"))); text != "" {
		like := arg("%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(text) + "%")
		where += " AND (lower(u.display_name) LIKE " + like + " OR lower(u.email) LIKE " + like + ")"
	}
	for _, cond := range shows {
		where += " AND " + fill(cond)
	}
	// One agency: everyone in it, owner first when sorted by role.
	if org := strings.TrimSpace(q.Get("org")); org != "" {
		var listed struct {
			Members []struct {
				UserID string `json:"user_id"`
			} `json:"members"`
		}
		if _, err := s.authzCall(r, http.MethodGet, "/v1/orgs/"+url.PathEscape(org)+"/members", nil, &listed); err != nil {
			return err
		}
		ids := []string{}
		for _, m := range listed.Members {
			ids = append(ids, m.UserID)
		}
		where += " AND u.id::text = ANY(" + arg(ids) + "::text[])"
	}
	order = fill(order)
	columns := "SELECT u.id, u.email, u.display_name, u.created_at, (u.email_verified_at IS NOT NULL), (u.disabled_at IS NOT NULL), (u.totp_secret IS NOT NULL), " +
		"COALESCE((SELECT MAX(s.last_seen_at) FROM sessions s WHERE s.user_id = u.id), 0) " + where + " ORDER BY " + order + " " + dir + ", u.id"

	matched := 0
	var list []memberRow
	if len(after) > 0 {
		// Read everyone who matches the rest (up to memberScanLimit), keep those the workspace filters want, then take the page.
		all, err := s.memberRows(r, columns+" LIMIT "+strconv.Itoa(memberScanLimit), args)
		if err != nil {
			return err
		}
		s.fillSpaces(r, all, nil)
		kept := all[:0]
		for _, m := range all {
			if keepForSpaces(m, after) {
				kept = append(kept, m)
			}
		}
		matched = len(kept)
		from := min((page-1)*per, len(kept))
		list = kept[from:min(from+per, len(kept))]
	} else {
		if err := s.db.QueryRow(ctx, "SELECT count(*) "+where, args...).Scan(&matched); err != nil {
			return err
		}
		if list, err = s.memberRows(r, columns+" LIMIT "+strconv.Itoa(per)+" OFFSET "+strconv.Itoa((page-1)*per), args); err != nil {
			return err
		}
	}
	names, err := s.agencyNamesAndPlans(r)
	if err != nil {
		names = nil // names are a nicety: the list still answers without them
	}
	s.fillSpaces(r, list, names)
	writeJSON(w, http.StatusOK, map[string]any{"members": list, "matched": matched, "page": page, "per": per, "counts": counts, "total": counts.Members, "shown": len(list)})
	return nil
}

func (s *server) memberRows(r *http.Request, query string, args []any) ([]memberRow, error) {
	rows, err := s.db.Query(r.Context(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []memberRow{}
	for rows.Next() {
		var m memberRow
		if err := rows.Scan(&m.ID, &m.Email, &m.Name, &m.JoinedAt, &m.Verified, &m.Disabled, &m.TwoStep, &m.LastActive); err != nil {
			return nil, err
		}
		m.Roles, m.Spaces = []string{}, []memberSpace{}
		out = append(out, m)
	}
	return out, rows.Err()
}

type agencyLabel struct {
	name, plan, owner string
	people            int
}

// agencyNamesAndPlans is every agency's name and plan, in one call for the whole page.
func (s *server) agencyNamesAndPlans(r *http.Request) (map[string]agencyLabel, error) {
	list, err := s.readAgencies(r)
	if err != nil {
		return nil, err
	}
	out := make(map[string]agencyLabel, len(list.agencies))
	for _, a := range list.agencies {
		name := strings.TrimSpace(a.Name)
		if name == "" && a.OwnerName != "" {
			name = a.OwnerName + "'s workspace"
		}
		out[a.OrgID] = agencyLabel{name: name, plan: a.Plan, owner: a.OwnerName, people: a.Members}
	}
	return out, nil
}

// fillSpaces reads each person's workspaces, a few at a time (best effort: a slow answer leaves that person's blank).
func (s *server) fillSpaces(r *http.Request, list []memberRow, names map[string]agencyLabel) {
	var wg sync.WaitGroup
	gate := make(chan struct{}, 8)
	for i := range list {
		wg.Add(1)
		gate <- struct{}{}
		go func(m *memberRow) {
			defer wg.Done()
			defer func() { <-gate }()
			profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, m.ID)
			if err != nil {
				return
			}
			m.Workspaces, m.Roles, m.Spaces = len(profile.Workspaces), []string{}, []memberSpace{}
			seen := map[string]bool{}
			for _, space := range profile.Workspaces {
				label := names[space.OrgID]
				if label.name == "" {
					label.name = "Workspace"
				}
				one := memberSpace{OrgID: space.OrgID, Name: label.name, Roles: nonNilStrings(space.Roles), Owner: space.BusinessOwner, OwnerName: label.owner}
				if space.BusinessOwner {
					one.People = label.people
				}
				m.Spaces = append(m.Spaces, one)
				if space.BusinessOwner && m.Plan == "" {
					m.Plan = label.plan
				}
				for _, role := range space.Roles {
					if !seen[role] {
						seen[role] = true
						m.Roles = append(m.Roles, role)
					}
				}
			}
			sort.Strings(m.Roles)
		}(&list[i])
	}
	wg.Wait()
}

// keepForSpaces says whether a person passes the filters that need their workspaces.
func keepForSpaces(m memberRow, filters []string) bool {
	for _, f := range filters {
		switch f {
		case "no_workspace":
			if m.Workspaces != 0 {
				return false
			}
		case "agency_owner":
			owns := false
			for _, space := range m.Spaces {
				owns = owns || space.Owner
			}
			if !owns {
				return false
			}
		}
	}
	return true
}

// exportMembers is GET /v1/admin/members/export with the page's filters: everyone who matches (up to memberScanLimit), for the
// owner and cofounder only, as the page's own CSV. It is logged, since it takes people's details off the platform.
func (s *server) exportMembers(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	if mine, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub); err != nil {
		return errAccessUnavailable
	} else if !founderRole(mine.PlatformRole) {
		return forbidden("Only the owner or cofounder can export every member.")
	}
	q := r.URL.Query()
	q.Set("page", "1")
	q.Set("per", strconv.Itoa(memberScanLimit))
	r.URL.RawQuery = q.Encode()
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.members_exported", map[string]any{"filters": q.Get("show"), "search": q.Get("q") != ""})
	return s.membersPage(w, r)
}
