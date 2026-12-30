package crm

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

const historyMost = 200 // the changes one lead's page shows

// historyFields are what the history tells the old and the new of. Of a lead's other fields it only names the ones that changed
// (leadEditable), so a phone number a person sees masked is never told here.
var historyFields = map[string][]string{
	"lead":    {"stage", "assignee_id", "priority", "do_not_call", "archived_at"},
	"deal":    {"stage", "amount", "fee", "currency", "close_date", "outcome_reason"},
	"handoff": {"from_user", "to_user", "status"},
}

// differs compares two values of a stored record, whatever they are.
func differs(a, b any) bool { return !reflect.DeepEqual(a, b) && !sameValue(a, b) }

// leadHistory is GET /api/v1/leads/{id}/history: what was changed on a lead, its deal and its handoffs, newest first, with who changed it,
// when, and what it went from and to. Calls and notes are records of their own, which the page already has. Deals are told only to those
// who may see money; people from outside get nothing, as with handoffs.
func (s *server) leadHistory(q *req) error {
	ctx := q.r.Context()
	id := q.r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		return notFound("That lead does not exist.")
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var visible bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM leads l WHERE l.id = $1 AND cw_seen_lead(l.id))`, id).Scan(&visible); err != nil {
		return err
	}
	if !visible {
		return notFound("That lead does not exist.")
	}
	type event struct {
		ID      int64          `json:"id"`
		At      time.Time      `json:"at"`
		ActorID *string        `json:"actor_id"`
		Actor   string         `json:"actor"`
		Entity  string         `json:"entity"`
		Action  string         `json:"action"`
		Was     map[string]any `json:"was"`
		Now     map[string]any `json:"now"`
		Changed []string       `json:"changed"` // a lead's other fields that changed, by name
	}
	events := []event{}
	if !q.sc.external() {
		kinds := []string{"lead", "handoff"}
		if q.sc.can("finance") {
			kinds = append(kinds, "deal")
		}
		rows, _ := tx.Query(ctx, `SELECT e.id, coalesce(e.occurred_at, e.at), e.actor_id::text, e.actor_label, e.entity, e.action, e.before, e.after
			FROM audit_events e WHERE e.org_id = cw_org() AND e.entity = ANY($2) AND e.entity_id = ANY(ARRAY(
				SELECT $1::uuid UNION ALL SELECT h.id FROM handoffs h WHERE h.lead_id = $1 UNION ALL SELECT d.id FROM deals d WHERE d.lead_id = $1))
			ORDER BY e.id DESC LIMIT $3`, id, kinds, historyMost)
		events, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (event, error) {
			var e event
			var before, after json.RawMessage
			if err := row.Scan(&e.ID, &e.At, &e.ActorID, &e.Actor, &e.Entity, &e.Action, &before, &after); err != nil {
				return e, err
			}
			var was, now map[string]any
			for raw, into := range map[*json.RawMessage]*map[string]any{&before: &was, &after: &now} {
				if len(*raw) > 0 {
					if err := json.Unmarshal(*raw, into); err != nil {
						return e, err
					}
				}
			}
			e.Was, e.Now, e.Changed = map[string]any{}, map[string]any{}, []string{}
			for _, field := range historyFields[e.Entity] {
				if was == nil || differs(was[field], now[field]) {
					e.Was[field], e.Now[field] = was[field], now[field]
				}
			}
			if e.Entity == "lead" && was != nil && now != nil {
				for _, field := range leadEditable {
					hidden := (field == "value_amount" || field == "value_currency") && !q.sc.can("finance")
					if !hidden && !slices.Contains(historyFields["lead"], field) && differs(was[field], now[field]) {
						e.Changed = append(e.Changed, field)
					}
				}
			}
			return e, nil
		})
		if err != nil {
			return err
		}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"events": events})
	return nil
}
