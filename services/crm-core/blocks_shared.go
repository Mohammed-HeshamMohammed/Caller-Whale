package crm

// Caller Whale's do-not-call database as a whole (blocks.go adds to it one number at a time): staff read, take out and add numbers, and a
// confirmed number is written onto every agency's leads, which stay in their lists, marked do-not-call. Registry numbers never go in
// (D363): each agency's registry access is its own.

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	sharedPage = 1000 // numbers in one answer
	sharedAdd  = 5000 // numbers staff add in one request
)

// spreadBlocks marks every agency's leads do-not-call for the numbers confirmed since the last pass, however they were confirmed. An
// agency only learnt of another's mark when it dialled; now its lists say so. A number is done once every agency is.
// ponytail: each agency's leads are read once a pass that has new numbers; index crm.phone_key(phone) if passes get slow.
func (s *server) spreadBlocks(ctx context.Context) error {
	rows, err := s.st.db.Query(ctx, `SELECT id::text, phone_key FROM shared_blocks WHERE confirmed_at IS NOT NULL AND removed_at IS NULL AND spread_at IS NULL LIMIT 5000`)
	if err != nil {
		return err
	}
	var ids, keys []string
	var id, key string
	if _, err = pgx.ForEachRow(rows, []any{&id, &key}, func() error {
		ids, keys = append(ids, id), append(keys, key)
		return nil
	}); err != nil || len(ids) == 0 {
		return err
	}
	_, err = s.eachAgency(ctx, func(tx pgx.Tx, org, _ string) ([]json.RawMessage, error) {
		if err := logLeads(ctx, tx, `UPDATE leads SET do_not_call = true, version = version + 1, updated_at = now()
			WHERE org_id = cw_org() AND deleted_at IS NULL AND NOT do_not_call AND crm.phone_key(phone) = ANY($1) RETURNING id::text`, keys); err != nil {
			return nil, err
		}
		return nil, tx.Commit(ctx)
	})
	if err != nil {
		return err
	}
	_, err = s.st.db.Exec(ctx, `UPDATE shared_blocks SET spread_at = now() WHERE id = ANY($1::uuid[])`, ids)
	return err
}

func (s *server) keepSpreadingBlocks(ctx context.Context, every time.Duration) {
	for {
		if err := s.spreadBlocks(ctx); err != nil && ctx.Err() == nil {
			log.Printf("WARN spreading the shared do-not-call list: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

// sharedStaff is staff who passed their second step: the whole database is people's phone numbers.
func (s *server) sharedStaff(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	if !q.c.SecondFactor {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	return nil
}

// staffNumbers is GET /api/v1/platform/do-not-call/numbers?q=&after=: every number in the database that was not removed, by number,
// sharedPage at a time; "next" is the after of the following page. q is digits found anywhere in the number.
func (s *server) staffNumbers(q *req) error {
	if err := s.sharedStaff(q); err != nil {
		return err
	}
	find := nonDigits.ReplaceAllString(q.r.URL.Query().Get("q"), "")
	rows, err := s.st.db.Query(q.r.Context(), `SELECT b.phone_key, jsonb_build_object('id', b.id, 'phone_key', b.phone_key, 'kind', b.kind, 'note', b.note,
			'created_at', b.created_at, 'confirmed_at', b.confirmed_at, 'confirmed_how', b.confirmed_how,
			'agencies', (SELECT count(DISTINCT org_id) FROM shared_block_marks m WHERE m.block_id = b.id))
		FROM shared_blocks b WHERE b.removed_at IS NULL AND b.phone_key > $1 AND strpos(b.phone_key, $2) > 0 ORDER BY b.phone_key LIMIT $3`,
		q.r.URL.Query().Get("after"), find, sharedPage)
	if err != nil {
		return err
	}
	numbers, next, key := []json.RawMessage{}, "", ""
	var raw json.RawMessage
	if _, err = pgx.ForEachRow(rows, []any{&key, &raw}, func() error {
		numbers, next = append(numbers, slices.Clone(raw)), key
		return nil
	}); err != nil {
		return err
	}
	if len(numbers) < sharedPage {
		next = ""
	}
	writeJSON(q.w, 200, map[string]any{"numbers": numbers, "next": next})
	return nil
}

// staffAddNumbers is POST /api/v1/platform/do-not-call/numbers {numbers, kind, note}: staff put numbers in, confirmed at once. A number
// already waiting is confirmed; one already in stays as it is. Never registry numbers (D363).
func (s *server) staffAddNumbers(q *req) error {
	if err := s.sharedStaff(q); err != nil {
		return err
	}
	var body struct {
		Numbers []string `json:"numbers"`
		Kind    string   `json:"kind"`
		Note    string   `json:"note"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	note := strings.TrimSpace(body.Note)
	kind := map[string]string{"anyone": "no_calls_anyone", "complainer": "complainer"}[body.Kind]
	if kind == "" {
		return bad("kind is anyone or complainer.")
	}
	if len(note) < 3 || len(note) > 500 {
		return bad("Say where these numbers come from (3 to 500 characters).")
	}
	if len(body.Numbers) == 0 || len(body.Numbers) > sharedAdd {
		return bad("Add 1 to 5,000 numbers at a time.")
	}
	keys, invalid := []string{}, 0
	for _, phone := range body.Numbers {
		if key := phoneKey(phone); len(key) == 10 {
			keys = append(keys, key)
		} else {
			invalid++
		}
	}
	slices.Sort(keys)
	keys = slices.Compact(keys)
	ctx := q.r.Context()
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	confirmed, err := tx.Exec(ctx, `UPDATE shared_blocks SET confirmed_at = now(), confirmed_how = 'staff', confirmed_by = $2, note = $3
		WHERE phone_key = ANY($1) AND confirmed_at IS NULL AND removed_at IS NULL`, keys, q.c.Sub, note)
	if err != nil {
		return err
	}
	added, err := tx.Exec(ctx, `INSERT INTO shared_blocks (phone_key, kind, confirmed_at, confirmed_how, confirmed_by, note)
		SELECT k, $2, now(), 'staff', $3, $4 FROM unnest($1::text[]) k ON CONFLICT (phone_key) WHERE removed_at IS NULL DO NOTHING`, keys, kind, q.c.Sub, note)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	total := added.RowsAffected() + confirmed.RowsAffected()
	writeJSON(q.w, 200, map[string]any{"added": total, "already": int64(len(keys)) - total, "invalid": invalid})
	return nil
}
