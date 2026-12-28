package telnyx

// What a closed agency holds in the calls and texts, counted and deleted after its 30 days to reopen (D82, D206; CRM-05). crm-core asks
// with the secret it already shares with this service (its DIALER_TOKEN, CRM_TOKEN here), as part of its own count and deletion, which
// the sign-in service runs. Kept: the agency's phone numbers and its carrier registrations, which staff release with the carrier, not by
// deleting a row here, and what the carrier charged for it (amounts by day, no call or person); the report names them as kept.

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// keptWithAgency are the tables an agency's rows stay in when it is deleted, with why.
var keptWithAgency = map[string]string{
	"numbers":               "Phone numbers are released with the carrier by staff.",
	"number_log":            "Which numbers staff bought for it and took back stays in Caller Whale's own accounts.",
	"carrier_registrations": "The carrier registration is closed with the carrier by staff.",
	"carrier_costs":         "What its calls and texts cost, by day, stays in Caller Whale's own accounts.",
}

func (s *server) agencyDataAllowed(w http.ResponseWriter, r *http.Request) (string, bool) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.crmToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.crmToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the CRM may ask this."})
		return "", false
	}
	org := strings.ToLower(r.PathValue("org"))
	if !validID(org) {
		writeError(w, bad("Name the agency."))
		return "", false
	}
	return org, true
}

// agencyTables are this service's tables that carry org_id.
func agencyTables(ctx context.Context, tx pgx.Tx) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT c.relname FROM pg_class c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE c.relnamespace = 'dialer_sms'::regnamespace AND c.relkind IN ('r', 'p') AND NOT c.relispartition ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// agencyData answers GET /internal/v1/agency-data/{org}: every table here that carries org_id, with the agency's rows, and which are kept.
func (s *server) agencyData(w http.ResponseWriter, r *http.Request) {
	org, ok := s.agencyDataAllowed(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	tables, err := agencyTables(ctx, tx)
	if err != nil {
		writeError(w, err)
		return
	}
	out := []map[string]any{}
	for _, t := range tables {
		var n int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{t}.Sanitize()+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
			writeError(w, err)
			return
		}
		item := map[string]any{"table": "dialer_sms." + t, "counted": true, "rows": n}
		if why, kept := keptWithAgency[t]; kept {
			item["kept"] = why
		}
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "dialer", "org_id": org, "tables": out})
}

// deleteAgencyData answers POST /internal/v1/agency-data/{org}/delete: the agency's rows in every table here but the kept ones, in one
// transaction, in passes (a table another still points at goes after the rest).
func (s *server) deleteAgencyData(w http.ResponseWriter, r *http.Request) {
	org, ok := s.agencyDataAllowed(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	all, err := agencyTables(ctx, tx)
	if err != nil {
		writeError(w, err)
		return
	}
	names := slices.DeleteFunc(slices.Clone(all), func(t string) bool { _, kept := keptWithAgency[t]; return kept })
	counts := map[string]int64{}
	for _, t := range names {
		var n int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+pgx.Identifier{t}.Sanitize()+` WHERE org_id::text = $1`, org).Scan(&n); err != nil {
			writeError(w, err)
			return
		}
		counts[t] = n
	}
	pending := names
	for len(pending) > 0 {
		var again []string
		for _, t := range pending {
			if _, err = tx.Exec(ctx, `SAVEPOINT one_table`); err != nil {
				writeError(w, err)
				return
			}
			_, err = tx.Exec(ctx, `DELETE FROM `+pgx.Identifier{t}.Sanitize()+` WHERE org_id::text = $1`, org)
			var pg *pgconn.PgError
			if errors.As(err, &pg) && pg.Code == "23503" {
				if _, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT one_table`); err != nil {
					writeError(w, err)
					return
				}
				again = append(again, t)
				continue
			}
			if err != nil {
				writeError(w, fmt.Errorf("deleting from %s: %w", t, err))
				return
			}
			if _, err = tx.Exec(ctx, `RELEASE SAVEPOINT one_table`); err != nil {
				writeError(w, err)
				return
			}
		}
		if len(again) == len(pending) {
			writeError(w, fmt.Errorf("these tables point at each other and could not be emptied: %v", again))
			return
		}
		pending = again
	}
	if err = tx.Commit(ctx); err != nil {
		writeError(w, err)
		return
	}
	out := []map[string]any{}
	for _, t := range all {
		item := map[string]any{"table": "dialer_sms." + t, "rows": counts[t]}
		if why, kept := keptWithAgency[t]; kept {
			item["kept"] = why
			delete(item, "rows")
		}
		out = append(out, item)
	}
	log.Printf("INFO agency %s: its calls and texts were deleted (closed and past its 30 days)", org)
	writeJSON(w, http.StatusOK, map[string]any{"service": "dialer", "org_id": org, "deleted": true, "tables": out})
}
