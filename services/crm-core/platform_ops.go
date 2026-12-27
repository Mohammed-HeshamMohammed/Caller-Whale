package crm

// What Caller Whale's staff do across agencies in the CRM: stop an agency's calls or texts, cap how often one lead is called, hold an
// agency's data for a legal case, and find who called a number (a traceback). Each change is kept.

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *server) platformOpsRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/agencies/{org}/limits", s.user(s.staffLimits))
	mux.Handle("PUT /api/v1/platform/agencies/{org}/limits", s.user(s.staffSetLimits))
	mux.Handle("GET /api/v1/platform/limits", s.user(s.staffAllLimits))
	mux.Handle("GET /api/v1/platform/traceback", s.user(s.staffTraceback))
}

// agencyLimits is what staff set for one agency. Nothing set means everything is open.
type agencyLimits struct {
	CallsStopped   bool       `json:"calls_stopped"`
	TextsStopped   bool       `json:"texts_stopped"`
	StopReason     string     `json:"stop_reason"`
	CallsPerLead   int        `json:"calls_per_lead"` // to one lead in 24 hours; 0 for no cap
	CallsAtOnce    int        `json:"calls_at_once"`  // the dialer's calls in the air; 0 for no cap
	CallsPerDay    int        `json:"calls_per_day"`  // for the whole agency in 24 hours; 0 for no cap
	LegalHold      bool       `json:"legal_hold"`
	LegalHoldWhy   string     `json:"legal_hold_why"`
	UpdatedAt      *time.Time `json:"updated_at"`
	UpdatedByLabel string     `json:"updated_by"`
}

// limitsOf reads an agency's limits. An agency without a row has none.
func limitsOf(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, org string) (agencyLimits, error) {
	var l agencyLimits
	err := db.QueryRow(ctx, `SELECT calls_stopped, texts_stopped, stop_reason, calls_per_lead, calls_at_once, calls_per_day, legal_hold, legal_hold_why, updated_at, updated_by
		FROM agency_limits WHERE org_id = $1`, org).
		Scan(&l.CallsStopped, &l.TextsStopped, &l.StopReason, &l.CallsPerLead, &l.CallsAtOnce, &l.CallsPerDay, &l.LegalHold, &l.LegalHoldWhy, &l.UpdatedAt, &l.UpdatedByLabel)
	if err == pgx.ErrNoRows {
		return agencyLimits{}, nil
	}
	return l, err
}

// staffLimits is GET /api/v1/platform/agencies/{org}/limits: the limits and their history.
func (s *server) staffLimits(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	org := q.r.PathValue("org")
	if !validID(org) {
		return bad("Choose a valid agency.")
	}
	l, err := limitsOf(q.r.Context(), s.st.db, org)
	if err != nil {
		return err
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('at', at, 'by', by_label, 'limits', limits, 'why', why) FROM agency_limit_changes WHERE org_id = $1 ORDER BY at DESC LIMIT 50`, org)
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
	writeJSON(q.w, http.StatusOK, map[string]any{"limits": l, "changes": list})
	return nil
}

// staffAllLimits is GET /api/v1/platform/limits: every agency that has any.
func (s *server) staffAllLimits(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT to_jsonb(l) || jsonb_build_object('agency', coalesce(o.name, '')) FROM agency_limits l LEFT JOIN orgs o ON o.id = l.org_id
		ORDER BY (l.calls_stopped OR l.texts_stopped) DESC, l.legal_hold DESC, l.updated_at DESC LIMIT 1000`)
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

// staffSetLimits is PUT /api/v1/platform/agencies/{org}/limits {…, why}: it works from the next call or text. The owner is told when
// calls or texts are stopped or open again.
func (s *server) staffSetLimits(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	org := q.r.PathValue("org")
	if !validID(org) {
		return bad("Choose a valid agency.")
	}
	var body struct {
		agencyLimits
		Why string `json:"why"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	why := strings.TrimSpace(body.Why)
	if len(why) < 5 || len(why) > 1000 {
		return bad("Say why (5 to 1,000 characters).")
	}
	l := body.agencyLimits
	for _, n := range []int{l.CallsPerLead, l.CallsAtOnce, l.CallsPerDay} {
		if n < 0 || n > 1_000_000 {
			return bad("A cap is 0 (none) or more.")
		}
	}
	ctx := q.r.Context()
	before, err := limitsOf(ctx, s.st.db, org)
	if err != nil {
		return err
	}
	l.StopReason, l.LegalHoldWhy = "", ""
	if l.CallsStopped || l.TextsStopped {
		l.StopReason = why
		if before.CallsStopped == l.CallsStopped && before.TextsStopped == l.TextsStopped && before.StopReason != "" {
			l.StopReason = before.StopReason // another limit changed: the stop keeps its own reason
		}
	}
	if l.LegalHold {
		l.LegalHoldWhy = why
		if before.LegalHold && before.LegalHoldWhy != "" {
			l.LegalHoldWhy = before.LegalHoldWhy
		}
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// A hold waits for a deletion that has already looked for one, and a deletion that starts now sees the hold (holdLock).
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('hold:' || $1, 0))`, org); err != nil {
		return err
	}
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orgs WHERE id = $1)`, org).Scan(&known); err != nil {
		return err
	}
	if !known {
		return notFound("No such agency in the CRM yet.")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO agency_limits (org_id, calls_stopped, texts_stopped, stop_reason, calls_per_lead, calls_at_once, calls_per_day, legal_hold, legal_hold_why, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), $10)
		ON CONFLICT (org_id) DO UPDATE SET calls_stopped = $2, texts_stopped = $3, stop_reason = $4, calls_per_lead = $5, calls_at_once = $6, calls_per_day = $7, legal_hold = $8, legal_hold_why = $9, updated_at = now(), updated_by = $10`,
		org, l.CallsStopped, l.TextsStopped, l.StopReason, l.CallsPerLead, l.CallsAtOnce, l.CallsPerDay, l.LegalHold, l.LegalHoldWhy, label(q.c)); err != nil {
		return err
	}
	raw, _ := json.Marshal(l)
	if _, err := tx.Exec(ctx, `INSERT INTO agency_limit_changes (org_id, by_id, by_label, limits, why) VALUES ($1, $2, $3, $4, $5)`, org, q.c.Sub, label(q.c), raw, why); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("INFO agency %s limits set by %s: %s", org, q.c.Sub, raw)
	if before.CallsStopped != l.CallsStopped || before.TextsStopped != l.TextsStopped {
		words := "Caller Whale opened your agency's calls and texts again."
		switch {
		case l.CallsStopped && l.TextsStopped:
			words = "Caller Whale stopped your agency's calls and texts: " + why
		case l.CallsStopped:
			words = "Caller Whale stopped your agency's calls: " + why
		case l.TextsStopped:
			words = "Caller Whale stopped your agency's texts: " + why
		}
		s.tellOwners(ctx, org, words)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"limits": l})
	return nil
}

// limitLead adds the staff's limits to what the dialer is told about a lead: stops and caps refuse here, so the dialer needs no copy of
// them. calls_at_once is the dialer's own to count. The cap on one lead counts the calls to the lead and to its number, so a second
// record of the same person is not a way around it. lead is "" for a number that is not one. How many calls each cap leaves is told too:
// the dialer counts its calls to numbers that are not leads, which the CRM has no record of.
func limitLead(ctx context.Context, tx pgx.Tx, org, lead, phone string, reply map[string]any) error {
	l, err := limitsOf(ctx, tx, org)
	if err != nil {
		return err
	}
	refuse := func(why string) {
		if reply["may_call"] == true {
			reply["may_call"], reply["reason"] = false, why
		}
	}
	if l.CallsStopped {
		refuse("Caller Whale stopped this agency's calls. The owner has the reason.")
	}
	if l.TextsStopped {
		reply["blocked_texts"] = true
		if reply["block_reason"] == "" {
			reply["block_reason"] = "Caller Whale stopped this agency's texts. The owner has the reason."
		}
	}
	if l.CallsPerLead > 0 || l.CallsPerDay > 0 {
		var toLead, all int
		if err := tx.QueryRow(ctx, `SELECT count(*) FILTER (WHERE lead_id = $1 OR ($2 <> '' AND (crm.phone_key(phone) = crm.phone_key($2)
				OR lead_id IN (SELECT id FROM leads WHERE org_id = cw_org() AND crm.phone_key(phone) = crm.phone_key($2))))), count(*)
			FROM call_events WHERE org_id = cw_org() AND occurred_at > now() - interval '24 hours'`, nullID(lead), phone).Scan(&toLead, &all); err != nil {
			return err
		}
		if l.CallsPerLead > 0 && toLead >= l.CallsPerLead {
			refuse("This lead was called as often as allowed in 24 hours.")
		}
		if l.CallsPerLead > 0 {
			leaves(reply, "calls_left_number", l.CallsPerLead-toLead)
		}
		if l.CallsPerDay > 0 {
			leaves(reply, "calls_left_today", l.CallsPerDay-all)
		}
		if l.CallsPerDay > 0 && all >= l.CallsPerDay {
			refuse("This agency made as many calls as allowed in 24 hours.")
		}
	}
	reply["calls_at_once"] = l.CallsAtOnce
	return nil
}

// leaves keeps the smallest number of calls that any limit still allows.
func leaves(reply map[string]any, key string, left int) {
	if had, ok := reply[key].(int); !ok || left < had {
		reply[key] = left
	}
}

// held is whether an agency's data is under a legal hold: nothing of it is deleted until staff lift it.
// holdLock keeps staff from putting the agency under a legal hold until the caller's transaction ends, so a deletion that found no hold
// finishes before one begins.
func holdLock(ctx context.Context, tx pgx.Tx, org string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended('hold:' || $1, 0))`, org)
	return err
}

func held(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, org string) (bool, error) {
	l, err := limitsOf(ctx, db, org)
	return l.LegalHold, err
}

// staffTraceback is GET /api/v1/platform/traceback?phone=&at=: the calls to a number within a day of a time, in every agency.
func (s *server) staffTraceback(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	at, err := time.Parse(time.RFC3339, q.r.URL.Query().Get("at"))
	if err != nil {
		return bad("Give the time (at), like 2026-11-30T15:04:05Z.")
	}
	var key string
	if err := s.st.db.QueryRow(ctx, `SELECT crm.phone_key($1)`, q.r.URL.Query().Get("phone")).Scan(&key); err != nil || key == "" {
		return bad("Give the number called.")
	}
	rows, err := s.st.db.Query(ctx, `SELECT id::text, name FROM orgs ORDER BY id`)
	if err != nil {
		return err
	}
	type agency struct{ ID, Name string }
	agencies, err := pgx.CollectRows(rows, pgx.RowToStructByPos[agency])
	if err != nil {
		return err
	}
	out := []json.RawMessage{}
	for _, a := range agencies {
		found, err := func() ([]json.RawMessage, error) {
			tx, err := s.st.begin(ctx, scope{orgID: a.ID})
			if err != nil {
				return nil, err
			}
			defer tx.Rollback(ctx)
			rows, err := tx.Query(ctx, `SELECT jsonb_build_object('at', c.occurred_at, 'org_id', c.org_id, 'agency', $4::text, 'caller', coalesce(nullif(p.name, ''), p.email, c.agent_label),
					'outcome', c.outcome, 'source', c.source) FROM call_events c LEFT JOIN people p ON p.user_id = c.agent_id
				WHERE c.org_id = cw_org() AND crm.phone_key(c.phone) = $1 AND c.occurred_at BETWEEN $2 AND $3 ORDER BY c.occurred_at LIMIT 100`, key, at.Add(-24*time.Hour), at.Add(24*time.Hour), a.Name)
			if err != nil {
				return nil, err
			}
			return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
		}()
		if err != nil {
			return err
		}
		out = append(out, found...)
	}
	log.Printf("INFO traceback search by %s: %d calls", q.c.Sub, len(out))
	writeJSON(q.w, http.StatusOK, map[string]any{"calls": out})
	return nil
}
