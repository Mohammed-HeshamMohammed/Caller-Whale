package telnyx

// What an agency does with its own phone numbers (D439), and the two switches that stop one: the owner's hold and the staff's lock.
// crm-core has checked who asks. Every query here names the agency, so nobody reaches another's number, nor one that no agency has.
//
//   GET /internal/v1/numbers/agency?org=      its numbers and what was done with them, without the names of Caller Whale's staff
//   PUT /internal/v1/numbers/{phone}/use      who uses it, and whether it is the default
//   PUT /internal/v1/numbers/{phone}/hold     nothing goes out from it, or it is used again
//   PUT /internal/v1/numbers/{phone}/lock     the same by staff, with a reason; the agency cannot lift it

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *server) agencyNumbers(w http.ResponseWriter, r *http.Request) error {
	org := r.URL.Query().Get("org")
	if !validID(org) {
		return bad("Name the agency.")
	}
	numbers, history, err := s.numbersOf(r.Context(), org)
	if err != nil {
		return err
	}
	for i := range history {
		if history[i].By != "agency" {
			history[i].Staff = "Caller Whale"
		}
	}
	order, err := s.lastOrder(r.Context(), org)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": numbers, "history": history, "health_days": healthDays, "simulated": s.cfg.simulate, "order": order})
	return nil
}

var errNotTheirNumber = notFound("Your agency does not have that number.")

func (s *server) useNumber(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	ask, err := s.readNumberAsk(w, r)
	if err != nil {
		return err
	}
	tx, err := s.oneAtATime(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// What only staff set stays as it is; a default stays one until another number is made it.
	var isDefault bool
	err = tx.QueryRow(ctx, `SELECT resting, daily_limit, is_default FROM numbers WHERE phone_number = $1 AND org_id = $2`, phone, ask.OrgID).Scan(&ask.Resting, &ask.DailyLimit, &isDefault)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotTheirNumber
	}
	if err != nil {
		return err
	}
	ask.Default, ask.Calls, ask.Texts, ask.byAgency = ask.Default || isDefault, nil, nil, true
	if err := saveGiven(ctx, tx, phone, ask, "changed"); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone})
	return nil
}

func (s *server) holdNumber(w http.ResponseWriter, r *http.Request) error {
	return s.stopNumber(w, r, "held_at", "held", "released")
}

func (s *server) lockNumber(w http.ResponseWriter, r *http.Request) error {
	return s.stopNumber(w, r, "locked_at", "locked", "unlocked")
}

// stopNumber turns one of the two switches. Turning it to what it is already changes nothing, and adds nothing to the history.
func (s *server) stopNumber(w http.ResponseWriter, r *http.Request, column, on, off string) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	var ask struct {
		OrgID    string `json:"org_id"`
		On       bool   `json:"on"`
		Reason   string `json:"reason"`
		Staff    string `json:"staff"`
		ByAgency bool   `json:"by_agency"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		return err
	}
	ask.Reason = strings.TrimSpace(ask.Reason)
	if phone == "" || !validID(ask.OrgID) || strings.TrimSpace(ask.Staff) == "" {
		return bad("Name the number, the agency and who asks.")
	}
	action, lock := off, column == "locked_at"
	if ask.On {
		action = on
	}
	switch {
	case !lock || !ask.On:
		ask.Reason = ""
	case ask.Reason == "" || len([]rune(ask.Reason)) > 300:
		return bad("Say why, in up to 300 letters: the agency's owner reads it.")
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var was bool
	var reason string
	err = tx.QueryRow(ctx, `SELECT `+column+` IS NOT NULL, lock_reason FROM numbers WHERE phone_number = $1 AND org_id = $2 FOR UPDATE`, phone, ask.OrgID).Scan(&was, &reason)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNotTheirNumber
	}
	if err != nil {
		return err
	}
	changed := was != ask.On || lock && ask.On && reason != ask.Reason
	if changed {
		if _, err := tx.Exec(ctx, `UPDATE numbers SET `+column+` = CASE WHEN $3 THEN now() END, lock_reason = CASE WHEN $5 THEN $4 ELSE lock_reason END
			WHERE phone_number = $1 AND org_id = $2`, phone, ask.OrgID, ask.On, ask.Reason, lock); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff, by_agency, note) VALUES ($1, $2, $3, $4, $5, $6)`, phone, ask.OrgID, action, ask.Staff, ask.ByAgency, ask.Reason); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone, "changed": changed})
	return nil
}

// ---- people who left, and teams that are gone ----

// numberPeople is who a number belongs to inside its agency.
type numberPeople struct {
	Phone      string  `json:"phone_number"`
	UserID     string  `json:"user_id"`
	AssignedTo *string `json:"assigned_to"`
	TeamID     *string `json:"team_id"`
}

// freeNumbersOfTheGone gives a number back to the whole agency when the person or team it was given to is no longer there: otherwise
// nobody could call from it. The CRM knows who is there, answers what to change, and tells the owner.
func (s *server) freeNumbersOfTheGone(ctx context.Context) error {
	rows, _ := s.st.db.Query(ctx, `SELECT DISTINCT org_id::text FROM numbers ORDER BY 1`)
	orgs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, org := range orgs {
		if err := s.freeIn(ctx, org); err != nil {
			log.Printf("WARN looking for numbers of people who left %s: %v", org, err)
		}
	}
	return ctx.Err()
}

func (s *server) freeIn(ctx context.Context, org string) error {
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number, user_id::text, assigned_to::text, team_id::text FROM numbers WHERE org_id = $1 ORDER BY 1`, org)
	has, err := pgx.CollectRows(rows, pgx.RowToStructByPos[numberPeople])
	if err != nil || len(has) == 0 {
		return err
	}
	changes, err := s.crm.numberPeople(ctx, org, has)
	if err != nil {
		return err
	}
	for _, now := range changes {
		for _, was := range has {
			if was.Phone != now.Phone {
				continue
			}
			// Only when nobody changed it meanwhile.
			tag, err := s.st.db.Exec(ctx, `UPDATE numbers SET user_id = $3, assigned_to = $4, team_id = $5
				WHERE phone_number = $1 AND org_id = $2 AND user_id = $6 AND assigned_to IS NOT DISTINCT FROM $7::uuid AND team_id IS NOT DISTINCT FROM $8::uuid`,
				now.Phone, org, now.UserID, now.AssignedTo, now.TeamID, was.UserID, was.AssignedTo, was.TeamID)
			if err != nil {
				return err
			}
			opened := (was.AssignedTo != nil && now.AssignedTo == nil) || (was.TeamID != nil && now.TeamID == nil)
			if tag.RowsAffected() == 0 || !opened {
				continue
			}
			if _, err := s.st.db.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff) VALUES ($1, $2, 'freed', 'Caller Whale')`, now.Phone, org); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *server) freeNumbersPeriodically(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.onlyOne(ctx, "number_people", func(ctx context.Context) {
				if err := s.freeNumbersOfTheGone(ctx); err != nil {
					log.Printf("WARN numbers of people who left: %v", err)
				}
			})
		}
	}
}
