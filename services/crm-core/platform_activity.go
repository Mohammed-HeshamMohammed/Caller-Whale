package crm

// How much each agency works in the CRM, and the keys and hooks it gave other tools: agency-level facts for Caller Whale's staff.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (s *server) platformActivityRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/activity", s.user(s.staffActivity))
	mux.Handle("GET /api/v1/platform/keys", s.user(s.staffKeys))
	mux.Handle("POST /api/v1/platform/agencies/{org}/{what}/{id}/off", s.user(s.staffKeyOff))
}

// eachAgency runs one question in every agency, as that agency, and gathers the answers. A failure in one agency fails the whole: a list
// that silently leaves an agency out would be read as complete.
func (s *server) eachAgency(ctx context.Context, ask func(tx pgx.Tx, org, name string) ([]json.RawMessage, error)) ([]json.RawMessage, error) {
	rows, err := s.st.db.Query(ctx, `SELECT id::text, name FROM orgs ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	type agency struct{ ID, Name string }
	agencies, err := pgx.CollectRows(rows, pgx.RowToStructByPos[agency])
	if err != nil {
		return nil, err
	}
	out := []json.RawMessage{}
	for _, a := range agencies {
		found, err := func() ([]json.RawMessage, error) {
			tx, err := s.st.begin(ctx, scope{orgID: a.ID})
			if err != nil {
				return nil, err
			}
			defer tx.Rollback(ctx)
			return ask(tx, a.ID, a.Name)
		}()
		if err != nil {
			return nil, err
		}
		out = append(out, found...)
	}
	return out, nil
}

// staffActivity is GET /api/v1/platform/activity: for each agency its calls in the last 30 days and the 30 before, its callers, and the
// first and last call. Leads are only whether there is any: counting millions for a list is not worth it.
// They are asked for in an index's order (leads_recent): for an agency with none, every agency's leads were read to find that out.
func (s *server) staffActivity(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	if !q.c.SecondFactor {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	ctx := q.r.Context()
	list, err := s.eachAgency(ctx, func(tx pgx.Tx, org, name string) ([]json.RawMessage, error) {
		rows, err := tx.Query(ctx, `SELECT jsonb_build_object('org_id', $1::text, 'agency', $2::text,
				'has_leads', coalesce((SELECT true FROM leads WHERE org_id = cw_org() AND deleted_at IS NULL ORDER BY updated_at DESC, id DESC LIMIT 1), false),
				'calls', count(*) FILTER (WHERE occurred_at > now() - interval '30 days'), 'calls_before', count(*) FILTER (WHERE occurred_at <= now() - interval '30 days'),
				'reached', count(*) FILTER (WHERE occurred_at > now() - interval '30 days' AND meaning = 'reached'),
				'callers', count(DISTINCT agent_id) FILTER (WHERE occurred_at > now() - interval '30 days'),
				'first_call', (SELECT min(occurred_at) FROM call_events WHERE org_id = cw_org()), 'last_call', (SELECT max(occurred_at) FROM call_events WHERE org_id = cw_org()))
			FROM call_events WHERE org_id = cw_org() AND occurred_at > now() - interval '60 days' AND occurred_at <= now()`, org, name)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	})
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"agencies": list})
	return nil
}

// staffKeys is GET /api/v1/platform/keys: every key and hook that is on, in every agency, with what waits or failed on the hooks. Never
// the keys or secrets themselves.
func (s *server) staffKeys(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	keys, err := s.eachAgency(ctx, func(tx pgx.Tx, org, name string) ([]json.RawMessage, error) {
		rows, err := tx.Query(ctx, `SELECT jsonb_build_object('id', k.id, 'what', 'keys', 'org_id', $1::text, 'agency', $2::text, 'name', k.name, 'scopes', k.scopes, 'made_by', coalesce(nullif(p.name, ''), p.email, ''),
				'created_at', k.created_at, 'last_used_at', k.last_used_at, 'uses', k.uses) FROM api_keys k LEFT JOIN people p ON p.user_id = k.created_by WHERE k.org_id = cw_org() AND k.off_at IS NULL ORDER BY k.created_at DESC`, org, name)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	})
	if err != nil {
		return err
	}
	hooks, err := s.eachAgency(ctx, func(tx pgx.Tx, org, name string) ([]json.RawMessage, error) {
		rows, err := tx.Query(ctx, `SELECT jsonb_build_object('id', h.id, 'what', 'hooks', 'org_id', $1::text, 'agency', $2::text, 'host', split_part(split_part(h.url, '://', 2), '/', 1), 'events', h.events,
				'made_by', coalesce(nullif(p.name, ''), p.email, ''), 'created_at', h.created_at,
				'tried_and_waiting', (SELECT count(*) FROM event_deliveries d WHERE d.hook_id = h.id AND d.attempts > 0 AND d.delivered_at IS NULL))
			FROM event_hooks h LEFT JOIN people p ON p.user_id = h.created_by WHERE h.org_id = cw_org() AND h.off_at IS NULL ORDER BY h.created_at DESC`, org, name)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	})
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"keys": keys, "hooks": hooks})
	return nil
}

// staffKeyOff is POST /api/v1/platform/agencies/{org}/{keys|hooks}/{id}/off {why}: it stops at once; the owner is told and may switch a key
// on again.
func (s *server) staffKeyOff(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	org, id := q.r.PathValue("org"), q.r.PathValue("id")
	table := map[string]string{"keys": "api_keys", "hooks": "event_hooks"}[q.r.PathValue("what")]
	if table == "" || !validID(org) || !validID(id) {
		return notFound("No such key or hook.")
	}
	var body struct {
		Why string `json:"why"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if len(body.Why) < 5 || len(body.Why) > 500 {
		return bad("Say why (5 to 500 characters).")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var found string
	err = tx.QueryRow(ctx, `UPDATE `+table+` SET off_at = now() WHERE id = $1 AND org_id = cw_org() AND off_at IS NULL RETURNING id::text`, id).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("It is already off.")
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("INFO %s %s of agency %s switched off by %s: %s", table, id, org, q.c.Sub, body.Why)
	s.tellOwners(ctx, org, "Caller Whale switched off one of your agency's connections to another tool: "+body.Why)
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
