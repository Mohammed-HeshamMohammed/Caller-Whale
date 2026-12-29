package telnyx

// Numbers over time (D442). crm-core says which numbers nobody covers any more and when one given back leaves; this keeps it and does it.
//
//   GET /internal/v1/numbers/agencies        the agencies that took numbers themselves
//   PUT /internal/v1/numbers/unpaid          exactly these of the agency's numbers are on payment hold, and no others
//   PUT /internal/v1/numbers/{phone}/ending  given back: it leaves the agency then; without a time it stays after all

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *server) numbersOverTimeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /internal/v1/numbers/agencies", s.fromCRM(s.agenciesWithNumbers))
	mux.HandleFunc("PUT /internal/v1/numbers/unpaid", s.fromCRM(s.setUnpaid))
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}/ending", s.fromCRM(s.setEnding))
}

func (s *server) agenciesWithNumbers(w http.ResponseWriter, r *http.Request) error {
	rows, _ := s.st.db.Query(r.Context(), `SELECT DISTINCT org_id::text FROM numbers WHERE by_agency ORDER BY 1`)
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"orgs": append([]string{}, orgs...)})
	return nil
}

func (s *server) setUnpaid(w http.ResponseWriter, r *http.Request) error {
	var ask struct {
		OrgID  string   `json:"org_id"`
		Phones []string `json:"phone_numbers"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		return err
	}
	if !validID(ask.OrgID) {
		return bad("Name the agency.")
	}
	// Whatever is asked, one that staff gave is never stopped for money.
	if _, err := s.st.db.Exec(r.Context(), `WITH changed AS (
			UPDATE numbers SET unpaid_at = CASE WHEN phone_number = ANY ($2) AND by_agency THEN now() END
			WHERE org_id = $1 AND (unpaid_at IS NOT NULL) <> (phone_number = ANY ($2) AND by_agency) RETURNING phone_number, unpaid_at IS NOT NULL AS stopped)
		INSERT INTO number_log (phone_number, org_id, action, staff) SELECT phone_number, $1, CASE WHEN stopped THEN 'unpaid' ELSE 'covered' END, 'Caller Whale' FROM changed`,
		ask.OrgID, append([]string{}, ask.Phones...)); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

func (s *server) setEnding(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	var ask struct {
		OrgID    string     `json:"org_id"`
		Staff    string     `json:"staff"`
		ByAgency bool       `json:"by_agency"`
		EndsAt   *time.Time `json:"ends_at"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		return err
	}
	if phone == "" || !validID(ask.OrgID) || strings.TrimSpace(ask.Staff) == "" {
		return bad("Name the number, the agency and who asks.")
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var was *time.Time
	err = tx.QueryRow(ctx, `SELECT ends_at FROM numbers WHERE phone_number = $1 AND org_id = $2 FOR UPDATE`, phone, ask.OrgID).Scan(&was)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotTheirNumber
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE numbers SET ends_at = $3 WHERE phone_number = $1 AND org_id = $2`, phone, ask.OrgID, ask.EndsAt); err != nil {
		return err
	}
	if (was == nil) != (ask.EndsAt == nil) {
		action := "kept"
		if ask.EndsAt != nil {
			action = "giving_back"
		}
		if _, err := tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff, by_agency) VALUES ($1, $2, $3, $4, $5)`, phone, ask.OrgID, action, ask.Staff, ask.ByAgency); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone, "ends_at": ask.EndsAt})
	return nil
}

// endNumbers takes the numbers given back whose time has come. One the carriers still have on the agency's texting registration goes at a
// later turn, once it is off.
func (s *server) endNumbers(ctx context.Context) error {
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number, org_id::text FROM numbers WHERE ends_at <= $1 ORDER BY ends_at LIMIT 50`, s.now())
	type over struct{ Phone, Org string }
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[over])
	if err != nil {
		return err
	}
	for _, n := range list {
		if err := s.leaveAgency(ctx, n.Phone, n.Org, "Caller Whale", "given_back", true); err != nil {
			log.Printf("WARN a number given back has not left %s yet: %v", n.Org, err)
		}
	}
	return ctx.Err()
}

// restingFrom are those of these numbers that this agency cannot have yet, because another had them lately.
func (s *server) restingFrom(ctx context.Context, phones []string, org string) ([]string, error) {
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number FROM number_rests WHERE phone_number = ANY ($1) AND last_org::text <> $2 AND until > $3`, phones, org, s.now())
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// notResting leaves out of the numbers no agency has those that rest, and says how many do.
func (s *server) notResting(ctx context.Context, free []string, org string) ([]string, int, error) {
	rest, err := s.restingFrom(ctx, free, org)
	return slices.DeleteFunc(free, func(p string) bool { return slices.Contains(rest, p) }), len(rest), err
}
