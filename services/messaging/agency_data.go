package main

// What a closed agency holds in its agency chats, counted before it is deleted (D82, D206; CRM-05). A dry run: the route only counts.
// The sign-in service asks with the secret this service already shares with it (AUTH_TOKEN here, AUTH_MESSAGING_TOKEN there).
// Personal chats belong to people, not agencies, and are never counted or deleted with an agency (D42).

import (
	"crypto/subtle"
	"net/http"
	"strings"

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
