package crm

// Restoring one agency from a backup without touching any other (D297, D370).
//
// Staff restore a backup of the CRM database into a separate database, the restore copy (RESTORE_COPY_URL), with pg_restore. Then
// staff ask here; the agency's owner confirms with their second step; staff run it. The run brings the copy up to this version
// (the same migrations), and in one transaction replaces the agency's rows in every agency table with the copy's. Row security
// keeps both sides to that one agency. What never goes backwards: the agency's block list (numbers blocked since the backup stay
// blocked), its email unsubscribes, its data requests, and the people deleted on request (deleted again). Every device of the agency starts over afterwards.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Tables that are not the agency's data to restore: the sync log and operation records stay as they are, and lead_numbers fills itself
// as the leads come back (0082).
var restoreSkip = []string{"change_log", "lead_numbers", "operations", "org_resets", "schema_migrations", "workspace_export_chunks"}

const restoreBatch = 2000

func (s *server) restoreRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/restores", s.user(s.staffRestores))
	mux.Handle("POST /api/v1/platform/restores", s.user(s.staffRestores))
	mux.Handle("POST /api/v1/platform/restores/{id}/run", s.user(s.staffRunRestore))
	mux.Handle("POST /api/v1/platform/restores/{id}/cancel", s.user(s.staffCancelRestore))
	mux.Handle("GET /api/v1/restores", s.member(s.ownerRestores))
	mux.Handle("POST /api/v1/restores", s.member(s.ownerAskRestore))
	mux.Handle("POST /api/v1/restores/{id}/confirm", s.member(s.ownerConfirmRestore))
}

// staffRestores is GET (every request) and POST {org_id, backup_date, reason} (ask the owner) on /api/v1/platform/restores.
func (s *server) staffRestores(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	if q.r.Method == http.MethodPost {
		var body struct {
			OrgID      string `json:"org_id"`
			BackupDate string `json:"backup_date"`
			Reason     string `json:"reason"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		day, err := time.Parse("2006-01-02", body.BackupDate)
		reason := strings.TrimSpace(body.Reason)
		if !validID(body.OrgID) || err != nil || day.After(s.now()) || len(reason) < 5 || len(reason) > 1000 {
			return bad("Give the agency (org_id), the backup's day (backup_date, like 2026-11-17) and why (5 to 1,000 characters).")
		}
		var id string
		if err := s.st.db.QueryRow(ctx, `INSERT INTO agency_restores (org_id, backup_date, reason, requested_by) VALUES ($1, $2, $3, $4) RETURNING id::text`,
			body.OrgID, day, reason, q.c.Sub).Scan(&id); err != nil {
			return err
		}
		s.tellOwners(ctx, body.OrgID, "Caller Whale asks to restore your agency from the backup of "+body.BackupDate+": "+reason+
			". Everything since then would be replaced. Confirm or ignore it under Settings → Restores.")
		writeJSON(q.w, http.StatusCreated, map[string]any{"id": id, "status": "waiting_owner"})
		return nil
	}
	rows, err := s.st.db.Query(ctx, `SELECT jsonb_build_object('id', r.id, 'org_id', r.org_id, 'agency', coalesce(o.name, ''), 'backup_date', r.backup_date, 'reason', r.reason,
			'status', r.status, 'asked_by', r.asked_by, 'requested_at', r.requested_at, 'confirmed_at', r.confirmed_at, 'ran_at', r.ran_at, 'report', r.report)
		FROM agency_restores r LEFT JOIN orgs o ON o.id = r.org_id ORDER BY r.requested_at DESC LIMIT 200`)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"restores": list})
	return nil
}

// ownerRestores is GET /api/v1/restores: the agency's restore requests, for its owner and admins.
func (s *server) ownerRestores(q *req) error {
	if !manages(q.sc) {
		return forbidden("The owner and admins see restore requests.")
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('id', id, 'backup_date', backup_date, 'reason', reason, 'status', status,
			'asked_by', asked_by, 'requested_at', requested_at, 'confirmed_at', confirmed_at, 'ran_at', ran_at)
		FROM agency_restores WHERE org_id = $1 ORDER BY requested_at DESC LIMIT 50`, q.sc.orgID)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"restores": list})
	return nil
}

// restoreDays is how far back the owner may go: the daily backups kept (D296).
const restoreDays = 30

// ownerAskRestore is POST /api/v1/restores {backup_date, reason}: the owner, with their second step, asks to restore the agency to one
// of the last 30 daily backups (CRM-38). Asking is the owner's confirmation; staff put that day's backup in the restore copy and run it.
// One request waits at a time.
func (s *server) ownerAskRestore(q *req) error {
	if !isOwner(q.sc) {
		return forbidden("Only the owner asks for a restore.")
	}
	if !q.sc.secondStep {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	var body struct {
		BackupDate string `json:"backup_date"`
		Reason     string `json:"reason"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	// A restore replaces what was added since the backup: under a legal hold nothing may go, so it is refused before it is asked.
	if onHold, err := held(q.r.Context(), s.st.db, q.sc.orgID); err != nil {
		return err
	} else if onHold {
		return conflictErr("This agency's records are under a legal hold: it cannot be restored until Caller Whale lifts it.")
	}
	now := s.now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	day, err := time.Parse("2006-01-02", body.BackupDate)
	reason := strings.TrimSpace(body.Reason)
	if err != nil || day.After(today) || day.Before(today.AddDate(0, 0, -restoreDays)) {
		return bad(fmt.Sprintf("Choose the day to go back to (backup_date, like 2026-11-17), within the last %d days.", restoreDays))
	}
	if len(reason) < 5 || len(reason) > 1000 {
		return bad("Say why (5 to 1,000 characters).")
	}
	ctx := q.r.Context()
	var id string
	err = s.st.db.QueryRow(ctx, `INSERT INTO agency_restores (org_id, backup_date, reason, requested_by, status, confirmed_by, confirmed_at, asked_by)
		SELECT $1, $2, $3, $4, 'confirmed', $4, now(), 'owner'
		WHERE NOT EXISTS (SELECT 1 FROM agency_restores WHERE org_id = $1 AND status IN ('waiting_owner', 'confirmed'))
		RETURNING id::text`, q.sc.orgID, day, reason, q.sc.userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return &apiError{http.StatusConflict, "restore_waiting", "A restore is already waiting. Caller Whale runs it, or cancels it if you ask."}
	}
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusCreated, map[string]any{"id": id, "status": "confirmed"})
	return nil
}

// ownerConfirmRestore is POST /api/v1/restores/{id}/confirm: the owner agrees, with their second step.
func (s *server) ownerConfirmRestore(q *req) error {
	if !isOwner(q.sc) {
		return forbidden("Only the owner confirms a restore.")
	}
	if !q.sc.secondStep {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	tag, err := s.st.db.Exec(q.r.Context(), `UPDATE agency_restores SET status = 'confirmed', confirmed_by = $3, confirmed_at = now()
		WHERE id = $1 AND org_id = $2 AND status = 'waiting_owner'`, nullID(q.r.PathValue("id")), q.sc.orgID, q.sc.userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("No restore waits for your confirmation.")
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"status": "confirmed"})
	return nil
}

func (s *server) staffCancelRestore(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	tag, err := s.st.db.Exec(q.r.Context(), `UPDATE agency_restores SET status = 'cancelled' WHERE id = $1 AND status IN ('waiting_owner', 'confirmed')`, nullID(q.r.PathValue("id")))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("No such restore waiting.")
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"status": "cancelled"})
	return nil
}

// staffRunRestore is POST /api/v1/platform/restores/{id}/run: once the owner confirmed, the agency's data is replaced with the copy's.
func (s *server) staffRunRestore(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	if s.cfg.restoreCopyURL == "" {
		return &apiError{http.StatusServiceUnavailable, "no_copy", "Set RESTORE_COPY_URL to the database the backup was restored into first."}
	}
	ctx := q.r.Context()
	id := q.r.PathValue("id")
	var heldOrg bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM agency_restores r JOIN agency_limits l ON l.org_id = r.org_id WHERE r.id = $1 AND l.legal_hold)`,
		nullID(id)).Scan(&heldOrg); err != nil {
		return err
	}
	if heldOrg {
		return conflictErr("This agency's records are under a legal hold: lift it before running the restore.")
	}
	var org string
	err := s.st.db.QueryRow(ctx, `UPDATE agency_restores SET status = 'failed', ran_by = $2, ran_at = now(), report = '{"error": "running"}'
		WHERE id = $1 AND status = 'confirmed' RETURNING org_id::text`, nullID(id), q.c.Sub).Scan(&org)
	if errors.Is(err, pgx.ErrNoRows) {
		return conflictErr("Only a restore the owner confirmed can run.")
	}
	if err != nil {
		return err
	}
	report, runErr := s.restoreAgency(ctx, org, id)
	status := "done"
	if runErr != nil {
		status = "failed"
		report = map[string]any{"error": runErr.Error()}
		log.Printf("ERROR restoring agency %s: %v", org, runErr)
	}
	raw, _ := json.Marshal(report)
	if _, err := s.st.db.Exec(ctx, `UPDATE agency_restores SET status = $2, report = $3 WHERE id = $1`, id, status, raw); err != nil {
		return err
	}
	if runErr != nil {
		return &apiError{http.StatusInternalServerError, "restore_failed", "The restore did not run, and nothing changed: " + runErr.Error()}
	}
	s.tellOwners(ctx, org, "Your agency was restored from a backup by Caller Whale. Every device starts over with a fresh copy.")
	writeJSON(q.w, http.StatusOK, map[string]any{"status": status, "report": report})
	return nil
}

// agencyTables are the CRM's tables holding one agency's rows (an org_id column under row security), parents before children.
func agencyTables(ctx context.Context, tx pgx.Tx) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'crm' AND c.relkind = 'r' AND c.relrowsecurity
			AND EXISTS (SELECT 1 FROM pg_attribute a WHERE a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped)
		ORDER BY c.relname`)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(restoreSkip, n) })
	rows, err = tx.Query(ctx, `SELECT c.relname, p.relname FROM pg_constraint k JOIN pg_class c ON c.oid = k.conrelid JOIN pg_class p ON p.oid = k.confrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace WHERE k.contype = 'f' AND n.nspname = 'crm' AND c.oid <> p.oid`)
	if err != nil {
		return nil, err
	}
	parents := map[string][]string{}
	for rows.Next() {
		var child, parent string
		if err := rows.Scan(&child, &parent); err != nil {
			rows.Close()
			return nil, err
		}
		parents[child] = append(parents[child], parent)
	}
	rows.Close()
	// Parents first: a depth-first walk over the foreign keys.
	ordered, seen := []string{}, map[string]int{}
	var visit func(string) error
	visit = func(t string) error {
		switch seen[t] {
		case 1:
			return fmt.Errorf("the tables' foreign keys loop through %s", t)
		case 2:
			return nil
		}
		seen[t] = 1
		for _, p := range parents[t] {
			if slices.Contains(names, p) {
				if err := visit(p); err != nil {
					return err
				}
			}
		}
		seen[t] = 2
		ordered = append(ordered, t)
		return nil
	}
	for _, t := range names {
		if err := visit(t); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}

// restoreAgency replaces the agency's rows with the copy's, in one transaction, and answers how many rows each table holds now.
func (s *server) restoreAgency(ctx context.Context, org, restoreID string) (map[string]any, error) {
	copyStore, err := openStore(ctx, s.cfg.restoreCopyURL) // brings the copy up to this version first
	if err != nil {
		return nil, fmt.Errorf("the restore copy: %w", err)
	}
	defer copyStore.close()
	src, err := copyStore.begin(ctx, scope{orgID: org})
	if err != nil {
		return nil, err
	}
	defer src.Rollback(ctx)
	live, err := s.st.begin(ctx, scope{orgID: org})
	if err != nil {
		return nil, err
	}
	defer live.Rollback(ctx)
	// Nothing may change what never goes backwards between reading it here and putting it back: a block, unsubscribe or data request
	// written meanwhile would be lost (CRM-31 review). The lock holds until the restore commits; a restore is rare and short.
	if _, err := live.Exec(ctx, `LOCK TABLE crm.number_blocks, crm.email_unsubscribes, crm.data_requests IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return nil, err
	}
	tables, err := agencyTables(ctx, live)
	if err != nil {
		return nil, err
	}
	// What never goes backwards is kept to put back: today's blocks, unsubscribes and data requests.
	kept := map[string][]json.RawMessage{}
	for _, t := range restoreKeep {
		if kept[t], err = queryJSON(ctx, live, `SELECT to_jsonb(x) FROM crm.`+pgx.Identifier{t}.Sanitize()+` x`); err != nil {
			return nil, err
		}
	}
	for i := len(tables) - 1; i >= 0; i-- {
		if _, err := live.Exec(ctx, `DELETE FROM crm.`+pgx.Identifier{tables[i]}.Sanitize()); err != nil {
			return nil, fmt.Errorf("clearing %s: %w", tables[i], err)
		}
	}
	report := map[string]any{}
	for _, t := range tables {
		cols, err := insertableColumns(ctx, live, t)
		if err != nil {
			return nil, err
		}
		n, err := copyTable(ctx, src, live, t, cols)
		if err != nil {
			return nil, fmt.Errorf("restoring %s: %w", t, err)
		}
		report[t] = n
	}
	// Blocks, unsubscribes and data requests made since the backup come back (a request as it is today), and the people deleted on
	// request go again: the leads of numbers blocked as deleted on request, and everything every carried-out request found (D370, CRM-31
	// review).
	for _, t := range restoreKeep {
		if err := putBack(ctx, live, t, kept[t]); err != nil {
			return nil, fmt.Errorf("keeping %s: %w", t, err)
		}
	}
	// Every carried-out request, and every number blocked as deleted on request that no such request names, goes again with the deletion's
	// own steps, so the history and operations that came back with the backup are emptied as well (CRM-31 review).
	rows, err := live.Query(ctx, `SELECT id::text, kind, name, phone_key, email, status FROM data_requests WHERE status = 'deleted'
		UNION ALL SELECT DISTINCT '', 'delete', '', b.phone_key, '', 'deleted' FROM number_blocks b WHERE b.reason = 'deleted_on_request'
			AND b.phone_key <> '' AND NOT EXISTS (SELECT 1 FROM data_requests d WHERE d.status = 'deleted' AND d.phone_key = b.phone_key)`)
	if err != nil {
		return nil, err
	}
	var deleted []dataRequest
	for rows.Next() {
		var d dataRequest
		if err := rows.Scan(&d.ID, &d.Kind, &d.Name, &d.PhoneKey, &d.Email, &d.Status); err != nil {
			rows.Close()
			return nil, err
		}
		deleted = append(deleted, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var again int64
	for i := range deleted {
		leads, err := matchingLeads(ctx, live, deleted[i].PhoneKey, deleted[i].Email)
		if err != nil {
			return nil, err
		}
		if err := eraseLeads(ctx, live, &deleted[i], leads, nil); err != nil {
			return nil, fmt.Errorf("deleting again on request: %w", err)
		}
		again += int64(len(leads))
	}
	report["deleted_again_on_request"] = again
	// Every device starts over.
	var seq int64
	if err := live.QueryRow(ctx, `INSERT INTO change_log (org_id, entity, entity_id, op) VALUES (cw_org(), 'restore', $1, 'upsert') RETURNING seq`, restoreID).Scan(&seq); err != nil {
		return nil, err
	}
	if _, err := live.Exec(ctx, `INSERT INTO org_resets (org_id, seq) VALUES (cw_org(), $1)`, seq); err != nil {
		return nil, err
	}
	if err := live.Commit(ctx); err != nil {
		return nil, err
	}
	// The learning store may have learned them again since (CRM-31 review): it is asked to forget each of them once more, best effort.
	for _, d := range deleted {
		s.eraseLearnedPerson(ctx, org, d.PhoneKey, d.Email)
	}
	return report, nil
}

// restoreKeep are the tables whose rows today are put back over the backup's: a number blocked, an address unsubscribed or a person's
// data request since the backup is not undone by it.
var restoreKeep = []string{"number_blocks", "email_unsubscribes", "data_requests"}

// putBack puts today's rows of a kept table back. A block or unsubscribe the backup has too stays; a data request takes today's state.
func putBack(ctx context.Context, live pgx.Tx, table string, rows []json.RawMessage) error {
	if len(rows) == 0 {
		return nil
	}
	cols, err := insertableColumns(ctx, live, table)
	if err != nil {
		return err
	}
	name, names := `crm.`+pgx.Identifier{table}.Sanitize(), quoteAll(cols)
	conflict := `ON CONFLICT DO NOTHING`
	if table == "data_requests" {
		set := make([]string, 0, len(cols))
		for _, c := range cols {
			if c != "id" {
				q := pgx.Identifier{c}.Sanitize()
				set = append(set, q+` = EXCLUDED.`+q)
			}
		}
		conflict = `ON CONFLICT (id) DO UPDATE SET ` + strings.Join(set, ", ")
	}
	raw, _ := json.Marshal(rows)
	_, err = live.Exec(ctx, `INSERT INTO `+name+` (`+names+`) SELECT `+names+` FROM jsonb_populate_recordset(NULL::`+name+`, $1) `+conflict, string(raw))
	return err
}

func insertableColumns(ctx context.Context, tx pgx.Tx, table string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema = 'crm' AND table_name = $1
		AND is_generated = 'NEVER' ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func quoteAll(cols []string) string {
	q := make([]string, len(cols))
	for i, c := range cols {
		q[i] = pgx.Identifier{c}.Sanitize()
	}
	return strings.Join(q, ", ")
}

// copyTable moves one table's rows of the agency from the copy to the live database, in batches.
func copyTable(ctx context.Context, src, live pgx.Tx, table string, cols []string) (int, error) {
	name := `crm.` + pgx.Identifier{table}.Sanitize()
	names := quoteAll(cols)
	rows, err := src.Query(ctx, `SELECT to_jsonb(t) FROM `+name+` t`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	total := 0
	batch := []json.RawMessage{}
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		raw, _ := json.Marshal(batch)
		if _, err := live.Exec(ctx, `INSERT INTO `+name+` (`+names+`) SELECT `+names+` FROM jsonb_populate_recordset(NULL::`+name+`, $1)`, string(raw)); err != nil {
			return err
		}
		total += len(batch)
		batch = batch[:0]
		return nil
	}
	var all []json.RawMessage
	for rows.Next() {
		var r json.RawMessage
		if err := rows.Scan(&r); err != nil {
			return 0, err
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	for _, r := range all {
		batch = append(batch, r)
		if len(batch) == restoreBatch {
			if err := flush(); err != nil {
				return 0, err
			}
		}
	}
	return total, flush()
}
