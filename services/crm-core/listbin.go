package crm

// The recycle bin for deleted lists (CRM-38). A deleted list waits here 30 days with its leads set aside (deleteProject). Whoever may
// delete a list sees the bin and puts a list back with its leads; the owner or an admin deletes one for good sooner, with a
// confirmation. After 30 days the queue deletes it for good (purgeList), with its learned copy.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

const listBinDays = 30

func (s *server) listBinRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/projects/bin", s.member(s.listBin))
	mux.Handle("POST /api/v1/projects/{id}/restore", s.member(s.restoreList))
	mux.Handle("POST /api/v1/projects/{id}/delete-forever", s.member(s.deleteListForever))
}

// listBin is GET /api/v1/projects/bin: the lists in the bin, newest first, with when each is deleted for good.
func (s *server) listBin(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only a workspace administrator sees deleted lists.")
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT jsonb_build_object('id', p.id, 'name', p.name, 'deleted_at', p.deleted_at, 'deleted_by', p.deleted_by,
			'deleted_by_label', p.deleted_label, 'delete_for_good_at', p.deleted_at + make_interval(days => $1),
			'leads', (SELECT count(*) FROM leads l WHERE l.binned_with = p.id))
		FROM projects p WHERE p.deleted_at IS NOT NULL ORDER BY p.deleted_at DESC`, listBinDays)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"lists": list})
	return nil
}

// errListInBin refuses leads for a list in the bin (CRM-38 review): they would stay in sight in a deleted list, not come back with
// it, and be deleted for good with it 30 days later.
var errListInBin = &apiError{http.StatusConflict, "list_in_bin", "That list is in the bin: put it back before adding leads to it."}

var errNoList = &apiError{http.StatusNotFound, "not_found", "That source list does not exist."}

// liveList holds a list that is not in the bin for the caller's transaction, so it cannot be deleted before the transaction ends (a
// deletion waits for it), or refuses it. A lead with no list passes.
func liveList(ctx context.Context, tx pgx.Tx, project *string) error {
	if project == nil || *project == "" {
		return nil
	}
	var live bool
	err := tx.QueryRow(ctx, `SELECT deleted_at IS NULL FROM projects WHERE id = $1 FOR KEY SHARE`, nullID(*project)).Scan(&live)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoList
	}
	if err == nil && !live {
		return errListInBin
	}
	return err
}

// binnedList locks a list in the bin for the caller's transaction.
func binnedList(ctx context.Context, tx pgx.Tx, id string) error {
	var found string
	err := tx.QueryRow(ctx, `SELECT id::text FROM projects WHERE id = $1 AND deleted_at IS NOT NULL FOR UPDATE`, nullID(id)).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("That list is not in the bin.")
	}
	return err
}

// restoreList is POST /api/v1/projects/{id}/restore: the list and the leads that went with it come back, on every device.
func (s *server) restoreList(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only a workspace administrator puts deleted lists back.")
	}
	id := q.r.PathValue("id")
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := binnedList(ctx, tx, id); err != nil {
		return err
	}
	var back int64
	if err := tx.QueryRow(ctx, `WITH back AS (UPDATE leads SET deleted_at = NULL, binned_with = NULL, version = version + 1, updated_at = now()
			WHERE binned_with = $1 AND project_id = $1 RETURNING id),
		logged AS (INSERT INTO change_log (org_id, entity, entity_id, lead_id, op) SELECT cw_org(), 'lead', id, id, 'upsert' FROM back RETURNING 1)
		SELECT count(*) FROM logged`, id).Scan(&back); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE projects SET deleted_at = NULL, deleted_by = NULL, deleted_label = '' WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM list_bin WHERE project_id = $1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_notify('cw_events', jsonb_build_object('org_id', cw_org(), 'kind', 'project.changed')::text)`); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"restored": id, "leads": back})
	return nil
}

// deleteListForever is POST /api/v1/projects/{id}/delete-forever {confirm: true}: a list in the bin is deleted for good now.
func (s *server) deleteListForever(q *req) error {
	if !q.sc.can("admin") {
		return forbidden("Only the owner or an admin deletes a list for good.")
	}
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if !body.Confirm {
		return bad("Deleting a list for good cannot be undone: send confirm: true.")
	}
	id := q.r.PathValue("id")
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := binnedList(ctx, tx, id); err != nil {
		return err
	}
	n, err := purgeList(ctx, tx, id)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.eraseLearnedList(ctx, q.sc.orgID, id)
	writeJSON(q.w, http.StatusOK, map[string]any{"deleted_for_good": id, "deleted_leads": n})
	return nil
}

// emptyListBin is the queue's hourly task: lists in the bin for 30 days are deleted for good, a few at a time.
func (s *server) emptyListBin(ctx context.Context) error {
	// A list of an agency under a legal hold waits in the bin until the hold is lifted, and never holds up the other agencies' lists.
	rows, err := s.st.db.Query(ctx, `SELECT project_id::text, org_id::text FROM list_bin b WHERE deleted_at < now() - make_interval(days => $1)
			AND NOT EXISTS (SELECT 1 FROM agency_limits l WHERE l.org_id = b.org_id AND l.legal_hold)
		ORDER BY deleted_at LIMIT 20`, listBinDays)
	if err != nil {
		return err
	}
	type due struct{ id, org string }
	var list []due
	for rows.Next() {
		var d due
		if err := rows.Scan(&d.id, &d.org); err != nil {
			rows.Close()
			return err
		}
		list = append(list, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, d := range list {
		n, err := s.purgeBinned(ctx, d.id, d.org)
		if err != nil {
			return err
		}
		if n >= 0 {
			log.Printf("INFO deleted a list for good after %d days in the bin (%d leads)", listBinDays, n)
		}
	}
	return nil
}

// purgeBinned deletes one binned list for good; -1 when it was no longer in the bin (its bin row goes).
func (s *server) purgeBinned(ctx context.Context, id, org string) (int64, error) {
	tx, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if err := binnedList(ctx, tx, id); err != nil {
		var api *apiError
		if !errors.As(err, &api) {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM list_bin WHERE project_id = $1`, id); err != nil {
			return 0, err
		}
		return -1, tx.Commit(ctx)
	}
	n, err := purgeList(ctx, tx, id)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	s.eraseLearnedList(ctx, org, id)
	return n, nil
}
