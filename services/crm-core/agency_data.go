package crm

// What a closed agency holds here, counted before it is deleted (D82, D206; CRM-05). This is a dry run: the route only counts rows.
// The sign-in service asks once a day about agencies whose 30 days to reopen are over, and keeps the answer for staff. Nothing is
// deleted until the lawyer's list of what must be kept (LAW-12) exists and the owner turns deletion on.

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (s *server) agencyDataRoutes(mux *http.ServeMux) {
	if s.cfg.agencyDataToken == "" {
		return
	}
	mux.HandleFunc("GET /internal/v1/agency-data/{org}", s.agencyData)
	mux.HandleFunc("GET /internal/v1/settings-check", s.settingsCheck) // settings_check.go
}

// agencyData answers GET /internal/v1/agency-data/{org}: every table here that carries org_id, with how many rows that agency has.
func (s *server) agencyData(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.agencyDataToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	org := r.PathValue("org")
	if !validID(org) {
		writeError(w, bad("Name the agency."))
		return
	}
	tables, err := countAgencyRows(r, s.st.db.Begin, org, []string{"crm", "importing"})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "crm-core", "org_id": org, "tables": tables})
}

// countAgencyRows counts, in one read-only transaction, the agency's rows in every table of these schemas that carries org_id.
func countAgencyRows(r *http.Request, begin func(ctx context.Context) (pgx.Tx, error), org string, schemas []string) ([]map[string]any, error) {
	ctx := r.Context()
	tx, err := begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('cw.org_id', $1, true), set_config('cw.inventory', 'on', true)`, org); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT n.nspname, c.relname, c.relrowsecurity,
			EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid AND p.polname = 'counted_for_deletion')
		FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE n.nspname = ANY ($1) AND c.relkind IN ('r', 'p') AND NOT c.relispartition ORDER BY 1, 2`, schemas)
	if err != nil {
		return nil, err
	}
	type table struct {
		schema, name    string
		secured, counts bool
	}
	var list []table
	for rows.Next() {
		var t table
		if err = rows.Scan(&t.schema, &t.name, &t.secured, &t.counts); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, t)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, t := range list {
		item := map[string]any{"table": t.schema + "." + t.name, "counted": false}
		if !t.secured || t.counts {
			var n int64
			if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{t.schema, t.name}.Sanitize()+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
				return nil, err
			}
			item["counted"], item["rows"] = true, n
		}
		out = append(out, item)
	}
	return out, nil
}
