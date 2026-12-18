package main

// Debts on "Costs and income": what the company owes and what is owed to it, for the company as a whole or for one person (an owner,
// a cofounder or a staff member), with the payments made on each. Borrowing is not income and lending is not a cost: only the payments
// show in the months, on their own lines, and they do not change what is left.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type debtPayment struct {
	ID          string `json:"id"`
	AmountMinor int64  `json:"amount_minor"`
	Day         string `json:"day"`
	Note        string `json:"note"`
	CreatedAt   int64  `json:"created_at"`
}

type debtItem struct {
	ID          string        `json:"id"`
	Direction   string        `json:"direction"` // we_owe or owed_to_us
	PersonID    string        `json:"person_id"` // a staff account, or empty
	PartyName   string        `json:"party_name"`
	AmountMinor int64         `json:"amount_minor"`
	Currency    string        `json:"currency"`
	Reason      string        `json:"reason"`
	Started     string        `json:"started"`
	Due         string        `json:"due"`
	Note        string        `json:"note"`
	CreatedAt   int64         `json:"created_at"`
	Payments    []debtPayment `json:"payments"`
	PaidMinor   int64         `json:"paid_minor"`
	LeftMinor   int64         `json:"left_minor"`
	Status      string        `json:"status"` // open, overdue or paid
}

const (
	maxDebts        = 500
	maxDebtPayments = 200
)

// settle works out what is paid and left on a debt, and whether it is paid, overdue (past its due day with something left) or open.
func (d *debtItem) settle(today string) {
	d.PaidMinor = 0
	for _, p := range d.Payments {
		d.PaidMinor += p.AmountMinor
	}
	d.LeftMinor = max(d.AmountMinor-d.PaidMinor, 0)
	switch {
	case d.LeftMinor == 0:
		d.Status = "paid"
	case d.Due != "" && d.Due < today:
		d.Status = "overdue"
	default:
		d.Status = "open"
	}
}

func validDay(day string, at time.Time) bool {
	t, err := time.Parse("2006-01-02", day)
	return err == nil && t.Year() >= 2000 && !t.After(at.AddDate(10, 0, 0))
}

// debtPaymentsByMonth adds the payments on debts to the months: paid out on what the company owes, taken in on what is owed to it.
func debtPaymentsByMonth(out *moneyAnswer, debts []debtItem, fx *fxTable) {
	for i := range out.Months {
		m := &out.Months[i]
		for _, d := range debts {
			for _, p := range d.Payments {
				if len(p.Day) < 7 || p.Day[:7] != m.Month {
					continue
				}
				amount := p.AmountMinor
				if d.Currency != out.Currency {
					converted, ok := fx.convert(amount, d.Currency, out.Currency)
					if !ok {
						continue
					}
					amount = converted
				}
				if d.Direction == "we_owe" {
					m.DebtPaid += amount
				} else {
					m.DebtReceived += amount
				}
			}
		}
	}
}

func (s *server) readDebts(ctx context.Context) ([]debtItem, error) {
	rows, err := s.db.Query(ctx, "SELECT id, direction, person_id, party_name, amount_minor, currency, reason, started, due, note, created_at FROM platform_debts ORDER BY created_at, id")
	if err != nil {
		return nil, err
	}
	debts, index := []debtItem{}, map[string]int{}
	for rows.Next() {
		var d debtItem
		if err := rows.Scan(&d.ID, &d.Direction, &d.PersonID, &d.PartyName, &d.AmountMinor, &d.Currency, &d.Reason, &d.Started, &d.Due, &d.Note, &d.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		d.Payments = []debtPayment{}
		index[d.ID] = len(debts)
		debts = append(debts, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = s.db.Query(ctx, "SELECT id, debt_id, amount_minor, day, note, created_at FROM platform_debt_payments ORDER BY day, created_at, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p debtPayment
		var debt string
		if err := rows.Scan(&p.ID, &debt, &p.AmountMinor, &p.Day, &p.Note, &p.CreatedAt); err != nil {
			return nil, err
		}
		if i, ok := index[debt]; ok {
			debts[i].Payments = append(debts[i].Payments, p)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	today := time.Unix(now(), 0).UTC().Format("2006-01-02")
	for i := range debts {
		debts[i].settle(today)
	}
	return debts, nil
}

func (s *server) listDebts(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	debts, err := s.readDebts(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"debts": debts})
	return nil
}

func (s *server) addDebt(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	var body debtItem
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	body.PersonID = strings.TrimSpace(body.PersonID)
	body.PartyName = strings.TrimSpace(body.PartyName)
	body.Reason = strings.TrimSpace(body.Reason)
	body.Note = strings.TrimSpace(body.Note)
	body.Currency = strings.ToUpper(strings.TrimSpace(body.Currency))
	at := time.Unix(now(), 0).UTC()
	if body.Started == "" {
		body.Started = at.Format("2006-01-02")
	}
	if body.PersonID != "" {
		if _, err := uuid.Parse(body.PersonID); err != nil {
			return bad("That person is not valid.")
		}
		var name, email string
		if err := s.db.QueryRow(r.Context(), "SELECT display_name, email FROM users WHERE id = $1", body.PersonID).Scan(&name, &email); errors.Is(err, pgx.ErrNoRows) {
			return bad("That person has no account here.")
		} else if err != nil {
			return err
		}
		if body.PartyName = strings.TrimSpace(name); body.PartyName == "" {
			body.PartyName = email
		}
	}
	switch {
	case body.Direction != "we_owe" && body.Direction != "owed_to_us":
		return bad("Say whether the company owes it or it is owed to the company.")
	case body.PartyName == "" || len(body.PartyName) > 80:
		return bad("Choose a person, or type who it is with in up to 80 characters.")
	case body.Reason == "" || len(body.Reason) > 120:
		return bad("Give the reason in up to 120 characters.")
	case body.AmountMinor <= 0 || body.AmountMinor > 1_000_000_000_000:
		return bad("The amount must be more than zero.")
	case !currencyCode.MatchString(body.Currency):
		return bad("Use a three-letter currency code, like USD.")
	case !validDay(body.Started, at) || body.Started > at.Format("2006-01-02"):
		return bad("Choose a real day it started, not in the future.")
	case body.Due != "" && (!validDay(body.Due, at) || body.Due < body.Started):
		return bad("Choose a real due day, on or after the day it started.")
	case len(body.Note) > 200:
		return bad("The note can be up to 200 characters.")
	}
	var count int
	if err := s.db.QueryRow(r.Context(), "SELECT count(*) FROM platform_debts").Scan(&count); err != nil {
		return err
	}
	if count >= maxDebts {
		return bad("That is the most debts that can be kept. Remove one you no longer need.")
	}
	body.ID, body.CreatedAt, body.Payments = uuid.NewString(), now(), []debtPayment{}
	if _, err := s.db.Exec(r.Context(), "INSERT INTO platform_debts (id, direction, person_id, party_name, amount_minor, currency, reason, started, due, note, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)",
		body.ID, body.Direction, body.PersonID, body.PartyName, body.AmountMinor, body.Currency, body.Reason, body.Started, body.Due, body.Note, c.Sub, body.CreatedAt); err != nil {
		return err
	}
	body.settle(at.Format("2006-01-02"))
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.debt_added", map[string]any{"party": body.PartyName, "reason": body.Reason})
	writeJSON(w, http.StatusCreated, body)
	return nil
}

func (s *server) payDebt(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return bad("That debt is not valid.")
	}
	var body debtPayment
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	body.Note = strings.TrimSpace(body.Note)
	at := time.Unix(now(), 0).UTC()
	today := at.Format("2006-01-02")
	if body.Day == "" {
		body.Day = today
	}
	var amount int64
	var started, party string
	if err := s.db.QueryRow(r.Context(), "SELECT amount_minor, started, party_name FROM platform_debts WHERE id = $1", id).Scan(&amount, &started, &party); errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "That debt was removed.")
	} else if err != nil {
		return err
	}
	var paid int64
	var count int
	if err := s.db.QueryRow(r.Context(), "SELECT coalesce(sum(amount_minor), 0), count(*) FROM platform_debt_payments WHERE debt_id = $1", id).Scan(&paid, &count); err != nil {
		return err
	}
	switch {
	case paid >= amount:
		return bad("This debt is already paid.")
	case body.AmountMinor <= 0:
		return bad("The payment must be more than zero.")
	case body.AmountMinor > amount-paid:
		return bad("That is more than what is left on this debt.")
	case !validDay(body.Day, at) || body.Day > today || body.Day < started:
		return bad("Choose the day it was paid: not before the debt started and not in the future.")
	case len(body.Note) > 200:
		return bad("The note can be up to 200 characters.")
	case count >= maxDebtPayments:
		return bad("That is the most payments one debt can keep.")
	}
	body.ID, body.CreatedAt = uuid.NewString(), now()
	if _, err := s.db.Exec(r.Context(), "INSERT INTO platform_debt_payments (id, debt_id, amount_minor, day, note, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
		body.ID, id, body.AmountMinor, body.Day, body.Note, body.CreatedAt); err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.debt_paid", map[string]any{"party": party})
	writeJSON(w, http.StatusCreated, body)
	return nil
}

func (s *server) deleteDebtPayment(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	id, payment := r.PathValue("id"), r.PathValue("payment")
	if _, err := uuid.Parse(id); err != nil {
		return bad("That debt is not valid.")
	}
	if _, err := uuid.Parse(payment); err != nil {
		return bad("That payment is not valid.")
	}
	tag, err := s.db.Exec(r.Context(), "DELETE FROM platform_debt_payments WHERE id = $1 AND debt_id = $2", payment, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.debt_payment_removed", map[string]any{})
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": true})
	return nil
}

func (s *server) deleteDebt(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	id := r.PathValue("id")
	if _, err := uuid.Parse(id); err != nil {
		return bad("That debt is not valid.")
	}
	var party, reason string
	err = s.db.QueryRow(r.Context(), "DELETE FROM platform_debts WHERE id = $1 RETURNING party_name, reason", id).Scan(&party, &reason)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.debt_removed", map[string]any{"party": party, "reason": reason})
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": true})
	return nil
}
