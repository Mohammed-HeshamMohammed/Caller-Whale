package crm

// Calling rules by area code that the staff enter (a state's hours, days and calls in a day), and practice agencies: an agency with made-up
// leads whose calls and texts stay stopped, for learning the CRM.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the zones are inside the program, whatever the container has

	"github.com/jackc/pgx/v5"
)

func (s *server) platformRuleRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/calling-rules", s.user(s.staffRules))
	mux.Handle("POST /api/v1/platform/calling-rules", s.user(s.staffSaveRule))
	mux.Handle("PUT /api/v1/platform/calling-rules/{id}", s.user(s.staffSaveRule))
	mux.Handle("DELETE /api/v1/platform/calling-rules/{id}", s.user(s.staffDeleteRule))
	mux.Handle("GET /api/v1/platform/practice", s.user(s.staffPracticeList))
	mux.Handle("PUT /api/v1/platform/agencies/{org}/practice", s.user(s.staffPractice))
}

type callingRule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	AreaCodes []string  `json:"area_codes"`
	Zones     []string  `json:"zones"`
	Days      []int     `json:"days"`
	From      int       `json:"from_min"`
	Until     int       `json:"until_min"`
	PerDay    int       `json:"per_day"`
	Texts     bool      `json:"texts"`
	Source    string    `json:"source"`
	On        bool      `json:"on"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by"`
}

const ruleColumns = `id::text, name, area_codes, zones, days, from_min, until_min, per_day, texts, source, is_on, updated_at, updated_by`

func scanRule(row pgx.CollectableRow) (callingRule, error) {
	var r callingRule
	err := row.Scan(&r.ID, &r.Name, &r.AreaCodes, &r.Zones, &r.Days, &r.From, &r.Until, &r.PerDay, &r.Texts, &r.Source, &r.On, &r.UpdatedAt, &r.UpdatedBy)
	return r, err
}

var areaCode = regexp.MustCompile(`^[2-9][0-9]{2}$`)

func (r *callingRule) clean() error {
	r.Name, r.Source = strings.TrimSpace(r.Name), strings.TrimSpace(r.Source)
	if r.Name == "" || len(r.Name) > 100 || len(r.Source) < 5 || len(r.Source) > 1000 {
		return bad("Name the rule, and say where it comes from (5 to 1,000 characters).")
	}
	slices.Sort(r.AreaCodes)
	r.AreaCodes = slices.Compact(r.AreaCodes)
	if len(r.AreaCodes) == 0 || len(r.AreaCodes) > 400 || slices.ContainsFunc(r.AreaCodes, func(c string) bool { return !areaCode.MatchString(c) }) {
		return bad("Give the area codes, three digits each.")
	}
	if len(r.Zones) == 0 || len(r.Zones) > 6 {
		return bad("Give the time zones, like America/New_York.")
	}
	for _, z := range r.Zones {
		if _, err := time.LoadLocation(z); err != nil || z == "" || z == "Local" {
			return bad(z + " is not a time zone. Use a name like America/New_York.")
		}
	}
	slices.Sort(r.Days)
	r.Days = slices.Compact(r.Days)
	if len(r.Days) == 0 || r.Days[0] < 0 || r.Days[len(r.Days)-1] > 6 {
		return bad("Choose the days calls are allowed.")
	}
	if r.From < 0 || r.Until > 24*60 || r.Until <= r.From {
		return bad("The hours start before they end.")
	}
	if r.PerDay < 0 || r.PerDay > 1000 {
		return bad("Calls in a day are 0 (no cap) to 1,000.")
	}
	return nil
}

// closed is why a call may not go now, or "". It must fit the hours and days in every one of the rule's time zones.
func (r callingRule) closed(now time.Time) string {
	for _, name := range r.Zones {
		zone, err := time.LoadLocation(name)
		if err != nil {
			return r.Name + ": its time zone is not known, so nothing goes." // checked when it was saved
		}
		t := now.In(zone)
		if minute := t.Hour()*60 + t.Minute(); !slices.Contains(r.Days, int(t.Weekday())) || minute < r.From || minute >= r.Until {
			return fmt.Sprintf("%s: not allowed at this time there (%02d:%02d to %02d:%02d on its days).", r.Name, r.From/60, r.From%60, r.Until/60, r.Until%60)
		}
	}
	return ""
}

// ruleLead adds the calling rules of the lead's area code to what the dialer is told: a call is refused, and a text has to wait where the
// rule covers texts.
func ruleLead(ctx context.Context, tx pgx.Tx, phone string, reply map[string]any, now time.Time) error {
	rows, err := tx.Query(ctx, `SELECT `+ruleColumns+` FROM calling_rules WHERE is_on AND length(crm.phone_key($1)) = 10 AND left(crm.phone_key($1), 3) = ANY(area_codes)`, phone)
	if err != nil {
		return err
	}
	rules, err := pgx.CollectRows(rows, scanRule)
	if err != nil {
		return err
	}
	for _, r := range rules {
		why := r.closed(now)
		if why != "" && r.Texts && reply["texts_wait"] == nil {
			reply["texts_wait"] = why
		}
		if why == "" && r.PerDay > 0 {
			var made int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM call_events WHERE org_id = cw_org() AND crm.phone_key(phone) = crm.phone_key($1) AND occurred_at > $2::timestamptz - interval '24 hours'`, phone, now).Scan(&made); err != nil {
				return err
			}
			leaves(reply, "calls_left_number", r.PerDay-made)
			if made >= r.PerDay {
				why = fmt.Sprintf("%s: this number was called as often as allowed in 24 hours.", r.Name)
			}
		}
		if why != "" && reply["may_call"] == true {
			reply["may_call"], reply["reason"] = false, why
		}
	}
	return nil
}

// staffRules is GET /api/v1/platform/calling-rules.
func (s *server) staffRules(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT `+ruleColumns+` FROM calling_rules ORDER BY name`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, scanRule)
	if err != nil {
		return err
	}
	if list == nil {
		list = []callingRule{}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"rules": list})
	return nil
}

// staffSaveRule is POST (a new one) and PUT /api/v1/platform/calling-rules/{id}. It works from the next call.
func (s *server) staffSaveRule(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	var r callingRule
	if err := readJSON(q.w, q.r, &r); err != nil {
		return err
	}
	if err := r.clean(); err != nil {
		return err
	}
	ctx, id := q.r.Context(), q.r.PathValue("id")
	var err error
	if id == "" {
		err = s.st.db.QueryRow(ctx, `INSERT INTO calling_rules (name, area_codes, zones, days, from_min, until_min, per_day, texts, source, is_on, updated_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id::text`, r.Name, r.AreaCodes, r.Zones, r.Days, r.From, r.Until, r.PerDay, r.Texts, r.Source, r.On, label(q.c)).Scan(&id)
	} else if !validID(id) {
		return notFound("No such rule.")
	} else {
		err = s.st.db.QueryRow(ctx, `UPDATE calling_rules SET name = $2, area_codes = $3, zones = $4, days = $5, from_min = $6, until_min = $7, per_day = $8, texts = $9, source = $10, is_on = $11,
			updated_by = $12, updated_at = now() WHERE id = $1 RETURNING id::text`, id, r.Name, r.AreaCodes, r.Zones, r.Days, r.From, r.Until, r.PerDay, r.Texts, r.Source, r.On, label(q.c)).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("No such rule.")
	}
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(r)
	log.Printf("INFO calling rule %s saved by %s: %s", id, q.c.Sub, raw)
	writeJSON(q.w, http.StatusOK, map[string]any{"id": id})
	return nil
}

// staffDeleteRule is DELETE /api/v1/platform/calling-rules/{id}.
func (s *server) staffDeleteRule(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("No such rule.")
	}
	tag, err := s.st.db.Exec(q.r.Context(), `DELETE FROM calling_rules WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("No such rule.")
	}
	log.Printf("INFO calling rule %s removed by %s", id, q.c.Sub)
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// ---- practice agencies ----

const practiceSource = "Practice (made up)"

// staffPracticeList is GET /api/v1/platform/practice.
func (s *server) staffPracticeList(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('org_id', p.org_id, 'agency', coalesce(o.name, ''), 'at', p.at, 'by', p.by_label) FROM practice_agencies p LEFT JOIN orgs o ON o.id = p.org_id ORDER BY p.at`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	if list == nil {
		list = []json.RawMessage{}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"agencies": list})
	return nil
}

// staffPractice is PUT /api/v1/platform/agencies/{org}/practice {on}. On: 24 made-up leads come in and the agency's calls and texts stop.
// Off: exactly those leads go; the stop stays until someone lifts it. An agency that has any lead of its own never becomes one.
func (s *server) staffPractice(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	org := q.r.PathValue("org")
	if !validID(org) {
		return bad("Choose a valid agency.")
	}
	var body struct {
		On bool `json:"on"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var known, practice, hasLeads bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orgs WHERE id = cw_org()), EXISTS (SELECT 1 FROM practice_agencies WHERE org_id = cw_org()), EXISTS (SELECT 1 FROM leads WHERE org_id = cw_org() AND deleted_at IS NULL)`).
		Scan(&known, &practice, &hasLeads); err != nil {
		return err
	}
	switch {
	case !known:
		return notFound("No such agency in the CRM yet. Its owner opens the CRM once first.")
	case body.On == practice:
		return &apiError{http.StatusConflict, "conflict", "It already is as you asked."}
	case body.On && hasLeads:
		return &apiError{http.StatusConflict, "conflict", "This agency has leads of its own. Choose one without any."}
	}
	if body.On {
		const why = "Practice agency: its leads are made up."
		if _, err := tx.Exec(ctx, `INSERT INTO practice_agencies (org_id, by_label) VALUES (cw_org(), $1)`, label(q.c)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO agency_limits (org_id, calls_stopped, texts_stopped, stop_reason, updated_by) VALUES (cw_org(), true, true, $1, $2)
			ON CONFLICT (org_id) DO UPDATE SET calls_stopped = true, texts_stopped = true, stop_reason = $1, updated_by = $2, updated_at = now()`, why, label(q.c)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO agency_limit_changes (org_id, by_id, by_label, limits, why) VALUES (cw_org(), $1, $2, '{"calls_stopped": true, "texts_stopped": true}', $3)`, q.c.Sub, label(q.c), why); err != nil {
			return err
		}
		// The numbers end in 555-01xx, which the North American plan keeps for made-up ones.
		if _, err := tx.Exec(ctx, `WITH made AS (
			INSERT INTO leads (org_id, name, phone, email, source, stage)
			SELECT cw_org(), (ARRAY['Dana','Luis','Priya','Marcus','Helen','Omar','Grace','Victor'])[1 + i % 8] || ' ' || (ARRAY['Example','Sample','Practice'])[1 + i % 3] || ' ' || (i + 1),
				'512555' || lpad((100 + i)::text, 4, '0'), 'lead' || (i + 1) || '@example.com', $1, 'New' FROM generate_series(0, 23) i RETURNING id)
			INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'lead', id, id, 'upsert' FROM made`, practiceSource); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `WITH gone AS (UPDATE leads SET deleted_at = now(), version = version + 1, updated_at = now() WHERE org_id = cw_org() AND source = $1 AND deleted_at IS NULL RETURNING id)
			INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'lead', id, id, 'delete' FROM gone`, practiceSource); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM practice_agencies WHERE org_id = cw_org()`); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("INFO agency %s practice %v by %s", org, body.On, q.c.Sub)
	writeJSON(q.w, http.StatusOK, map[string]any{"on": body.On})
	return nil
}
