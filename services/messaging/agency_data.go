package main

// What a closed agency holds in its agency chats, counted and then deleted after its 30 days to reopen (D82, D206; CRM-05): the
// sign-in service counts (GET) and, when the owner's switch is on, deletes (POST .../delete).
// The sign-in service asks with the secret this service already shares with it (AUTH_TOKEN here, AUTH_MESSAGING_TOKEN there).
// Personal chats belong to people, not agencies, and are never counted or deleted with an agency (D42).

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5"
)

// agencyData answers GET /internal/v1/agency-data/{org}: every agency-chat table, with how many rows that agency has.
func (s *server) agencyData(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.authToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.authToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	org := strings.ToLower(r.PathValue("org"))
	if !validID(org) {
		writeError(w, bad("Name the agency."))
		return
	}
	ctx := r.Context()
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	setup := []string{`SET TRANSACTION READ ONLY`}
	if s.st.runAs != "" {
		setup = append(setup, `SET LOCAL ROLE `+s.st.runAs)
	}
	for _, stmt := range setup {
		if _, err = tx.Exec(ctx, stmt); err != nil {
			writeError(w, err)
			return
		}
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('cw.org_id', $1, true), set_config('cw.inventory', 'on', true)`, org); err != nil {
		writeError(w, err)
		return
	}
	rows, err := tx.Query(ctx, `SELECT c.relname, c.relrowsecurity, EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid AND p.polname = 'counted_for_deletion')
		FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition ORDER BY 1`)
	if err != nil {
		writeError(w, err)
		return
	}
	type table struct {
		name            string
		secured, counts bool
	}
	var list []table
	for rows.Next() {
		var t table
		if err = rows.Scan(&t.name, &t.secured, &t.counts); err != nil {
			rows.Close()
			writeError(w, err)
			return
		}
		list = append(list, t)
	}
	rows.Close()
	out := []map[string]any{}
	for _, t := range list {
		item := map[string]any{"table": s.st.schema + "." + t.name, "counted": false}
		if !t.secured || t.counts {
			var n int64
			if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{t.name}.Sanitize()+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
				writeError(w, err)
				return
			}
			item["counted"], item["rows"] = true, n
		}
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "messaging", "org_id": org, "tables": out})
}

// deleteAgencyData answers POST /internal/v1/agency-data/{org}/delete: every row of the agency in every agency-chat table is deleted in
// one transaction; the answer says how many each table had. Personal chats are people's and stay (D42).
func (s *server) deleteAgencyData(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.authToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.authToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	org := strings.ToLower(r.PathValue("org"))
	if !validID(org) {
		writeError(w, bad("Name the agency."))
		return
	}
	tables, err := s.deleteAgencyRows(r, org)
	if err != nil {
		writeError(w, err)
		return
	}
	log.Printf("INFO agency %s: its agency chats were deleted (closed and past its 30 days)", org)
	writeJSON(w, http.StatusOK, map[string]any{"service": "messaging", "org_id": org, "deleted": true, "tables": tables})
}

// deleteAgencyRows deletes the agency's rows table by table, in passes: a table whose rows another still points at is tried again after
// the rest. Each table is counted first, so rows that went with another table (a cascade) are reported where they were.
func (s *server) deleteAgencyRows(r *http.Request, org string) ([]map[string]any, error) {
	ctx := r.Context()
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if s.st.runAs != "" {
		if _, err = tx.Exec(ctx, `SET LOCAL ROLE `+s.st.runAs); err != nil {
			return nil, err
		}
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('cw.org_id', $1, true), set_config('cw.inventory', 'on', true), set_config('cw.deleting', 'on', true)`, org); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE c.relnamespace = current_schema()::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		names = append(names, name)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	count := func(t string) (n int64, err error) {
		err = tx.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{t}.Sanitize()+` WHERE org_id::text = $1`, org).Scan(&n)
		return n, err
	}
	counts := map[string]int64{}
	for _, t := range names {
		if counts[t], err = count(t); err != nil {
			return nil, err
		}
	}
	pending := names
	for len(pending) > 0 {
		var again []string
		for _, t := range pending {
			if _, err = tx.Exec(ctx, `SAVEPOINT one_table`); err != nil {
				return nil, err
			}
			_, err = tx.Exec(ctx, `DELETE FROM `+pgx.Identifier{t}.Sanitize()+` WHERE org_id::text = $1`, org)
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23503" {
				if _, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT one_table`); err != nil {
					return nil, err
				}
				again = append(again, t)
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("deleting from %s: %w", t, err)
			}
			if _, err = tx.Exec(ctx, `RELEASE SAVEPOINT one_table`); err != nil {
				return nil, err
			}
		}
		if len(again) == len(pending) {
			return nil, fmt.Errorf("these tables point at each other and could not be emptied: %v", again)
		}
		pending = again
	}
	for _, t := range names {
		n, err := count(t)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			return nil, fmt.Errorf("%s still holds %d of the agency's rows", t, n)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, t := range names {
		out = append(out, map[string]any{"table": s.st.schema + "." + t, "rows": counts[t]})
	}
	return out, nil
}
