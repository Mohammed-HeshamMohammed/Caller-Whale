package crm

// What a closed agency holds here, counted and then deleted after its 30 days to reopen (D82, D206; CRM-05). The sign-in service asks
// once a day about agencies past their day: it counts what each holds (GET), and, when the owner's switch is on, deletes it (POST
// .../delete). An agency under a legal hold is refused whole, and nothing of it is deleted.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *server) agencyDataRoutes(mux *http.ServeMux) {
	if s.cfg.agencyDataToken == "" {
		return
	}
	mux.HandleFunc("GET /internal/v1/agency-data/{org}", s.agencyData)
	mux.HandleFunc("POST /internal/v1/agency-data/{org}/delete", s.deleteAgencyData)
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
	dialer, err := s.askDialer(r.Context(), http.MethodGet, org)
	if err != nil {
		writeError(w, err)
		return
	}
	tables = append(tables, dialer...)
	writeJSON(w, http.StatusOK, map[string]any{"service": "crm-core", "org_id": org, "tables": tables, "dialer_asked": s.cfg.dialerURL != "" && s.cfg.dialerToken != ""})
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

// deleteAgencyData answers POST /internal/v1/agency-data/{org}/delete: every row of the agency in every table here that carries org_id
// is deleted in one transaction, and the agency itself; the answer says how many rows each table had. Under a legal hold: 409, nothing.
func (s *server) deleteAgencyData(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.agencyDataToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	org := r.PathValue("org")
	if !validID(org) {
		writeError(w, bad("Name the agency."))
		return
	}
	ctx := r.Context()
	var held bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM agency_limits WHERE org_id = $1 AND legal_hold)`, org).Scan(&held); err != nil {
		writeError(w, err)
		return
	}
	if held {
		writeError(w, &apiError{http.StatusConflict, "legal_hold", "This agency is under a legal hold: nothing of it is deleted until Caller Whale lifts it."})
		return
	}
	// The calls and texts go first: if the dialer cannot be reached, nothing here is deleted and the next day's run asks again.
	dialer, err := s.askDialer(ctx, http.MethodPost, org)
	if err != nil {
		writeError(w, err)
		return
	}
	tables, err := deleteAgencyRows(ctx, s.st.db.Begin, org, []string{"crm", "importing"}, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM orgs WHERE id = $1`, org)
		return err
	})
	if err != nil {
		var pg *pgconn.PgError
		if errors.As(err, &pg) && pg.Code == "CWH01" {
			writeError(w, &apiError{http.StatusConflict, "legal_hold", pg.Message})
			return
		}
		writeError(w, err)
		return
	}
	tables = append(tables, dialer...)
	s.seenOrgs.Delete(org)
	log.Printf("INFO agency %s: its CRM data was deleted (closed and past its 30 days)", org)
	writeJSON(w, http.StatusOK, map[string]any{"service": "crm-core", "org_id": org, "deleted": true, "tables": tables,
		"dialer_asked": s.cfg.dialerURL != "" && s.cfg.dialerToken != ""})
}

// askDialer counts (GET) or deletes (POST) the agency's calls and texts in the dialer, with the secret the two already share, and gives
// its tables. Without DIALER_URL the dialer is not asked, and the answer says so (dialer_asked).
func (s *server) askDialer(ctx context.Context, method, org string) ([]map[string]any, error) {
	if s.cfg.dialerURL == "" || s.cfg.dialerToken == "" {
		return nil, nil
	}
	url := s.cfg.dialerURL + "/internal/v1/agency-data/" + org
	if method == http.MethodPost {
		url += "/delete"
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.dialerToken)
	res, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("the dialer could not be reached: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the dialer answered %d", res.StatusCode)
	}
	var out struct {
		Tables []map[string]any `json:"tables"`
	}
	if err = json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("the dialer's answer: %w", err)
	}
	return out.Tables, nil
}

// deleteAgencyRows deletes, in one transaction, the agency's rows in every table of these schemas that carries org_id, and then runs
// last (the agency's own row). Tables are taken in passes: one whose rows another table still points at is tried again after the
// rest. Each table's count is taken first, so rows that went with another table (a cascade) are still reported where they were.
func deleteAgencyRows(ctx context.Context, begin func(ctx context.Context) (pgx.Tx, error), org string, schemas []string, last func(context.Context, pgx.Tx) error) ([]map[string]any, error) {
	tx, err := begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT set_config('cw.org_id', $1, true), set_config('cw.inventory', 'on', true), set_config('cw.deleting', 'on', true)`, org); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT n.nspname, c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE n.nspname = ANY ($1) AND c.relkind IN ('r', 'p') AND NOT c.relispartition ORDER BY 1, 2`, schemas)
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var schema, name string
		if err = rows.Scan(&schema, &name); err != nil {
			rows.Close()
			return nil, err
		}
		names = append(names, pgx.Identifier{schema, name}.Sanitize())
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	counts := map[string]int64{}
	for _, t := range names {
		var n int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+t+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
			return nil, err
		}
		counts[t] = n
	}
	pending := names
	for len(pending) > 0 {
		var again []string
		for _, t := range pending {
			if _, err = tx.Exec(ctx, `SAVEPOINT one_table`); err != nil {
				return nil, err
			}
			_, err = tx.Exec(ctx, `DELETE FROM `+t+` WHERE org_id::text = $1`, org)
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23503" { // another table still points at these rows: after the rest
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
	// Nothing of the agency may be left: a rule that hides rows from this transaction would otherwise leave them silently.
	for _, t := range names {
		var n int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+t+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
			return nil, err
		}
		if n > 0 {
			return nil, fmt.Errorf("%s still holds %d of the agency's rows", t, n)
		}
	}
	if last != nil {
		if err = last(ctx, tx); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, t := range names {
		out = append(out, map[string]any{"table": t, "rows": counts[t]})
	}
	return out, nil
}
