package telnyx

// Buying numbers (D436, D440). Telnyx's documents name no protection against ordering twice, so a purchase is written down before Telnyx
// is asked, carries our own id, and is looked up by it before Telnyx is ever asked again. What Telnyx has not answered yet is finished by
// a timer (finishPurchases), so nothing depends on the page staying open.
//
// An agency's owner takes the numbers the plan comes with; crm-core checks who asks and says how many those are (included):
//
//   GET  /internal/v1/numbers/for-agency?org=&…           local numbers at the normal price, without prices (number_search.go)
//   POST /internal/v1/numbers/reserve                      holds the numbers picked for 30 minutes; nothing is bought
//   POST /internal/v1/numbers/orders/{id}/buy              buys them and gives them to the agency; with paid, also past the plan and the 30 minutes
//   POST /internal/v1/numbers/orders/{id}/release          lets them go

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	mostByAgency = 10 // numbers in one purchase of an agency's own
	// The normal price of a US local number is $1 once and $1 a month. One that costs more than this is not offered to agencies.
	mostCost       = 1.50
	searchesAnHour = 60
	holdsAnHour    = 6
	// How long after asking Telnyx to sell, without an answer, it may be asked again: by then its list of orders has the first one.
	orderAgain  = 2 * time.Minute
	orderIsLate = 15 * time.Minute
)

func (s *server) purchaseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /internal/v1/numbers/for-agency", s.fromCRM(s.numbersForAgency))
	mux.HandleFunc("POST /internal/v1/numbers/reserve", s.fromCRM(s.reserveNumbers))
	mux.HandleFunc("POST /internal/v1/numbers/orders/{id}/buy", s.fromCRM(s.buyReserved))
	mux.HandleFunc("POST /internal/v1/numbers/orders/{id}/release", s.fromCRM(s.releaseReserved))
}

// ---- Telnyx ----

type numberOrder struct {
	ID     string `json:"id"`
	Status string `json:"status"` // pending, success or failure
	Phones []struct {
		Phone  string `json:"phone_number"`
		Status string `json:"status"`
	} `json:"phone_numbers"`
}

func phoneList(phones []string) []map[string]any {
	list := []map[string]any{}
	for _, p := range phones {
		list = append(list, map[string]any{"phone_number": p})
	}
	return list
}

// orderNumbers asks Telnyx to sell. Their calls and texts come here from the start.
func (t *telnyx) orderNumbers(ctx context.Context, phones []string, reference string) (numberOrder, error) {
	body := map[string]any{"phone_numbers": phoneList(phones), "connection_id": t.connectionID, "customer_reference": reference}
	if t.profileID != "" {
		body["messaging_profile_id"] = t.profileID
	}
	var out struct {
		Data numberOrder `json:"data"`
	}
	err := t.do(ctx, http.MethodPost, "/number_orders", body, "", &out)
	return out.Data, err
}

func (t *telnyx) numberOrder(ctx context.Context, id string) (numberOrder, error) {
	var out struct {
		Data numberOrder `json:"data"`
	}
	err := t.do(ctx, http.MethodGet, "/number_orders/"+url.PathEscape(id), nil, "", &out)
	return out.Data, err
}

// findOrder is the id of the order with our reference, "" when there is none.
func (t *telnyx) findOrder(ctx context.Context, reference string) (string, error) {
	var out struct {
		Data []struct {
			ID        string `json:"id"`
			Reference string `json:"customer_reference"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodGet, "/number_orders?"+url.Values{"filter[customer_reference]": {reference}}.Encode(), nil, "", &out); err != nil {
		return "", err
	}
	for _, o := range out.Data {
		if o.Reference == reference {
			return o.ID, nil
		}
	}
	return "", nil
}

// reserveNumbers holds numbers for us at Telnyx. gone are those somebody else has already.
func (t *telnyx) reserveNumbers(ctx context.Context, phones []string, reference string) (until time.Time, gone []string, err error) {
	var out struct {
		Data struct {
			Status string `json:"status"`
			Phones []struct {
				Phone   string    `json:"phone_number"`
				Status  string    `json:"status"`
				Expires time.Time `json:"expired_at"`
			} `json:"phone_numbers"`
		} `json:"data"`
	}
	if err = t.do(ctx, http.MethodPost, "/number_reservations", map[string]any{"phone_numbers": phoneList(phones), "customer_reference": reference}, "", &out); err != nil {
		return until, nil, err
	}
	for _, n := range out.Data.Phones {
		if n.Status == "failure" || n.Status == "failed" { // the schema says one, the guide the other
			gone = append(gone, n.Phone)
		} else if !n.Expires.IsZero() && (until.IsZero() || n.Expires.Before(until)) {
			until = n.Expires
		}
	}
	if out.Data.Status == "failure" && len(gone) == 0 {
		gone = phones
	}
	return until, gone, nil
}

// credit is what the account can still spend.
func (t *telnyx) credit(ctx context.Context) (float64, error) {
	var out struct {
		Data struct {
			Credit string `json:"available_credit"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodGet, "/balance", nil, "", &out); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(out.Data.Credit, 64)
}

// ---- finding and holding ----

func (s *server) numbersForAgency(w http.ResponseWriter, r *http.Request) error {
	org, ctx := r.URL.Query().Get("org"), r.Context()
	if !validID(org) {
		return bad("Name the agency.")
	}
	q, err := readNumberSearch(r)
	if err != nil {
		return err
	}
	if !searches.allow(org, s.now()) {
		return &apiError{http.StatusTooManyRequests, "too_many_searches", "That is a lot of searches for one hour. Try again a little later."}
	}
	q.reservable = true
	list, near, err := s.findNumbers(ctx, q, func(n forSale) bool {
		once, err1 := strconv.ParseFloat(n.Once, 64)
		monthly, err2 := strconv.ParseFloat(n.Monthly, 64)
		return err1 == nil && err2 == nil && once <= mostCost && monthly <= mostCost && northNumber.MatchString(n.Phone)
	})
	if err != nil {
		log.Printf("WARN looking for numbers for an agency: %v", err)
		return carrierErr(err, "The phone company did not say which numbers it has. Try again in a moment.")
	}
	type offer struct {
		Phone string `json:"phone_number"`
		Place string `json:"place"`
	}
	offers := []offer{}
	batch := &pgx.Batch{}
	batch.Queue(`DELETE FROM numbers_offered WHERE offered_at < now() - interval '1 hour'`)
	for _, n := range list {
		once, _ := strconv.ParseFloat(n.Once, 64)
		monthly, _ := strconv.ParseFloat(n.Monthly, 64)
		offers = append(offers, offer{n.Phone, n.Place})
		batch.Queue(`INSERT INTO numbers_offered (org_id, phone_number, cost) VALUES ($1, $2, $3) ON CONFLICT (org_id, phone_number) DO UPDATE SET cost = EXCLUDED.cost, offered_at = now()`, org, n.Phone, once+monthly)
	}
	if err := s.st.db.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": offers, "close": near})
	return nil
}

// room refuses more numbers than the plan comes with. Every number the agency has counts, whoever gave it.
func room(ctx context.Context, tx pgx.Tx, org string, included, more int) error {
	var has int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM numbers WHERE org_id = $1`, org).Scan(&has); err != nil {
		return err
	}
	if has+more > included {
		return &apiError{http.StatusConflict, "no_numbers_left", fmt.Sprintf("Your plan comes with %d phone numbers and your agency has %d, so it can take %d more.", included, has, max(included-has, 0))}
	}
	return nil
}

// oneInAgency makes one agency's purchases take turns.
func (s *server) oneInAgency(ctx context.Context, org string) (pgx.Tx, error) {
	tx, err := s.st.db.Begin(ctx)
	if err == nil {
		if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('numbers of ' || $1, 0))`, org); err != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
		}
	}
	return tx, err
}

// readPurchaseAsk reads who asks and how many numbers the plan comes with; crm-core says both.
func (s *server) readPurchaseAsk(w http.ResponseWriter, r *http.Request) (numberAsk, error) {
	ask, err := s.readNumberAsk(w, r)
	ask.byAgency = true
	ask.Default, ask.Resting, ask.DailyLimit, ask.Calls, ask.Texts, ask.TeamID, ask.AssignedTo = false, false, 100, nil, nil, "", ""
	return ask, err
}

func (s *server) reserveNumbers(w http.ResponseWriter, r *http.Request) error {
	ask, err := s.readPurchaseAsk(w, r)
	if err != nil {
		return err
	}
	slices.Sort(ask.Phones)
	ask.Phones = slices.Compact(ask.Phones)
	if len(ask.Phones) == 0 || len(ask.Phones) > mostByAgency {
		return bad(fmt.Sprintf("Choose between 1 and %d numbers.", mostByAgency))
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 45*time.Second)
	defer cancel()
	tx, err := s.oneInAgency(ctx, ask.OrgID)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if _, err := tx.Exec(ctx, `UPDATE number_purchases SET state = 'released' WHERE org_id = $1 AND state = 'reserved' AND expires_at <= $2`, ask.OrgID, s.now()); err != nil {
		return err
	}
	var open bool
	var lately, offered int
	var cost float64
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM number_purchases WHERE org_id = $1 AND by_agency AND state IN ('reserved', 'buying')),
			(SELECT count(*) FROM number_purchases WHERE org_id = $1 AND by_agency AND created_at > now() - interval '1 hour'), count(*), coalesce(sum(cost), 0)::float8
		FROM numbers_offered WHERE org_id = $1 AND phone_number = ANY ($2) AND offered_at > now() - interval '1 hour'`, ask.OrgID, ask.Phones).Scan(&open, &lately, &offered, &cost); err != nil {
		return err
	}
	switch {
	case open:
		return conflictErr("Your agency is already taking numbers. Finish that first, or let them go.")
	case lately >= holdsAnHour:
		return &apiError{http.StatusTooManyRequests, "too_many_holds", "That is a lot of numbers held for one hour. Try again a little later."}
	case offered != len(ask.Phones):
		return conflictErr("Search again: one of these numbers is not on offer to your agency now.")
	}
	if err := room(ctx, tx, ask.OrgID, ask.Included, len(ask.Phones)); err != nil {
		return err
	}
	later := &apiError{http.StatusServiceUnavailable, "numbers_unavailable", "New numbers cannot be taken right now. Nothing was taken. Try again later."}
	if credit, err := s.carrier.credit(ctx); err != nil {
		log.Printf("WARN reading the Telnyx balance: %v", err)
		return later
	} else if credit < cost {
		log.Printf("WARN number_purchase_stuck: the Telnyx balance is too low to buy an agency's numbers")
		return later
	}
	id := newUUID()
	until, gone, err := s.carrier.reserveNumbers(ctx, ask.Phones, id)
	var no *refusal
	if errors.As(err, &no) && no.status == http.StatusUnprocessableEntity {
		log.Printf("WARN reserving numbers: %v", err)
		return conflictErr("The phone company could not hold these numbers: one may just have been taken. Search again and pick others.")
	}
	if err != nil {
		log.Printf("WARN reserving numbers: %v", err)
		return later
	}
	if len(gone) > 0 {
		_, _ = s.st.db.Exec(ctx, `DELETE FROM numbers_offered WHERE phone_number = ANY ($1)`, gone)
		return conflictErr("Somebody else just took " + strings.Join(gone, ", ") + ". Pick another.")
	}
	if last := s.now().Add(30 * time.Minute); until.IsZero() || until.After(last) {
		until = last
	}
	kept, _ := json.Marshal(ask)
	if _, err := tx.Exec(ctx, `INSERT INTO number_purchases (id, org_id, by_agency, phones, ask, state, expires_at) VALUES ($1, $2, true, $3, $4, 'reserved', $5)`, id, ask.OrgID, ask.Phones, kept, until); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.answerPurchase(ctx, w, ask.OrgID)
}

// letGo marks what the owner let go, apart from what ran out of time: that is still bought when the money for it came in at the last moment.
const letGo = "let go"

func (s *server) releaseReserved(w http.ResponseWriter, r *http.Request) error {
	var ask struct {
		OrgID string `json:"org_id"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		return err
	}
	if !validID(ask.OrgID) || !validID(r.PathValue("id")) {
		return bad("Name the agency and the order.")
	}
	// Telnyx has no way to end its hold early: it runs out by itself.
	if _, err := s.st.db.Exec(r.Context(), `UPDATE number_purchases SET state = 'released', note = $3 WHERE id = $1 AND org_id = $2 AND by_agency AND state = 'reserved'`, r.PathValue("id"), ask.OrgID, letGo); err != nil {
		return err
	}
	return s.answerPurchase(r.Context(), w, ask.OrgID)
}

// buyReserved buys what is held. Asking again, from another tab or after no answer, changes nothing and answers how it stands.
func (s *server) buyReserved(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	ask, err := s.readPurchaseAsk(w, r)
	if err != nil {
		return err
	}
	if !validID(id) {
		return bad("Name the order.")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 45*time.Second)
	defer cancel()
	tx, err := s.oneInAgency(ctx, ask.OrgID)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	p, err := loadPurchase(ctx, tx, `id = $1 AND org_id = $2 AND by_agency`, id, ask.OrgID)
	if err != nil {
		return err
	}
	if p == nil {
		return notFound("Your agency has no such order.")
	}
	inTime := p.State == "reserved" && (ask.Paid || p.Expires.After(s.now())) || p.State == "released" && ask.Paid && p.Note != letGo
	if !inTime && (p.State == "released" || p.State == "reserved") {
		return conflictErr("The 30 minutes are over, so these numbers are no longer held. Nothing was taken. Search again.")
	}
	if inTime {
		if !ask.Paid {
			if err := room(ctx, tx, ask.OrgID, ask.Included, len(p.Phones)); err != nil {
				return err
			}
		} else {
			var other bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM number_purchases WHERE org_id = $1 AND id <> $2 AND by_agency AND state IN ('reserved', 'buying'))`, ask.OrgID, id).Scan(&other); err != nil {
				return err
			}
			if other {
				return conflictErr("Your agency is already taking other numbers.")
			}
		}
		ask.Phones = nil
		kept, _ := json.Marshal(ask)
		if _, err := tx.Exec(ctx, `UPDATE number_purchases SET state = 'buying', buying_at = $2, ask = $3 WHERE id = $1`, id, s.now(), kept); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if err := s.finishPurchase(ctx, id); err != nil {
		log.Printf("WARN buying numbers, tried again by itself: %v", err)
	}
	return s.answerPurchase(ctx, w, ask.OrgID)
}

// agencyOrder is a purchase as the agency reads it.
type agencyOrder struct {
	ID      string     `json:"id"`
	State   string     `json:"state"`
	Phones  []string   `json:"phone_numbers"`
	Missed  []string   `json:"missed"`
	Expires *time.Time `json:"expires_at"`
}

// lastOrder is the agency's open purchase, else how its last one of the day ended.
func (s *server) lastOrder(ctx context.Context, org string) (*agencyOrder, error) {
	p, err := loadPurchase(ctx, s.st.db, `org_id = $1 AND by_agency AND (created_at > now() - interval '1 day' OR state IN ('reserved', 'buying')) ORDER BY state IN ('reserved', 'buying') DESC, created_at DESC LIMIT 1`, org)
	if p == nil || err != nil {
		return nil, err
	}
	if p.State == "reserved" && !p.Expires.After(s.now()) {
		p.State = "released"
	}
	return &agencyOrder{p.ID, p.State, p.Phones, p.Missed, p.Expires}, nil
}

func (s *server) answerPurchase(ctx context.Context, w http.ResponseWriter, org string) error {
	order, err := s.lastOrder(ctx, org)
	if err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"order": order})
	}
	return err
}

// ---- buying ----

type purchase struct {
	ID, Org, State string
	ByAgency       bool
	Phones, Missed []string
	Ask            json.RawMessage
	Expires        *time.Time
	OrderedAt      *time.Time
	Order, Note    string
	BuyingAt       *time.Time
}

func loadPurchase(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, where string, args ...any) (*purchase, error) {
	var p purchase
	err := db.QueryRow(ctx, `SELECT id::text, org_id::text, state, by_agency, phones, missed, ask, expires_at, ordered_at, telnyx_order, note, buying_at FROM number_purchases WHERE `+where, args...).
		Scan(&p.ID, &p.Org, &p.State, &p.ByAgency, &p.Phones, &p.Missed, &p.Ask, &p.Expires, &p.OrderedAt, &p.Order, &p.Note, &p.BuyingAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// finishPurchase takes a purchase as far as Telnyx's answers allow. No error and still "buying" means Telnyx has not decided; it is asked
// again later. Only one copy works on a purchase at a time.
func (s *server) finishPurchase(ctx context.Context, id string) error {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	var mine bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended('purchase ' || $1, 0))`, id).Scan(&mine); err != nil || !mine {
		return err
	}
	p, err := loadPurchase(ctx, tx, `id = $1`, id)
	if err != nil || p == nil || p.State != "buying" {
		return err
	}
	order, err := s.orderOf(ctx, p)
	var no *refusal
	if errors.As(err, &no) && refusedForGood(no) {
		return s.endPurchase(ctx, tx, p, nil, no.reason)
	}
	if err != nil || order == nil || order.Status == "pending" {
		return err
	}
	sold := []string{}
	for _, phone := range p.Phones {
		said := ""
		for _, n := range order.Phones {
			if n.Phone == phone {
				said = n.Status
			}
		}
		if said == "success" || said == "" && order.Status == "success" {
			sold = append(sold, phone)
		}
	}
	return s.endPurchase(ctx, tx, p, sold, "Telnyx's order "+order.ID+" says "+order.Status)
}

// refusedForGood: Telnyx read the order and will not sell. Anything about our key, its load or its own troubles is tried again.
func refusedForGood(no *refusal) bool {
	return no.status == http.StatusBadRequest || no.status == http.StatusPaymentRequired || no.status == http.StatusConflict || no.status == http.StatusUnprocessableEntity
}

// orderOf is the purchase's order at Telnyx, placed now if it was not. nil: Telnyx never answered whether it took the order, and it is
// too soon to ask it to sell again.
func (s *server) orderOf(ctx context.Context, p *purchase) (*numberOrder, error) {
	id := p.Order
	if id == "" && p.OrderedAt != nil {
		var err error
		if id, err = s.carrier.findOrder(ctx, p.ID); err != nil {
			return nil, err
		}
	}
	if id != "" {
		order, err := s.carrier.numberOrder(ctx, id)
		if err == nil && p.Order == "" {
			_, err = s.st.db.Exec(ctx, `UPDATE number_purchases SET telnyx_order = $2 WHERE id = $1`, p.ID, id)
		}
		return &order, err
	}
	if p.OrderedAt != nil {
		own, err := s.carrier.ownNumbers(ctx)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(p.Phones, func(phone string) bool { return slices.Contains(own, phone) }) {
			// It was sold after all, though the list of orders does not say so.
			order := numberOrder{ID: "not listed", Status: "failure"}
			for _, phone := range p.Phones {
				status := "failure"
				if slices.Contains(own, phone) {
					status = "success"
				}
				order.Phones = append(order.Phones, struct {
					Phone  string `json:"phone_number"`
					Status string `json:"status"`
				}{phone, status})
			}
			return &order, nil
		}
		if s.now().Sub(*p.OrderedAt) < orderAgain {
			return nil, nil
		}
	}
	// Written down before asking: whatever happens next, it is looked up before Telnyx is asked to sell again.
	if _, err := s.st.db.Exec(ctx, `UPDATE number_purchases SET ordered_at = $2 WHERE id = $1`, p.ID, s.now()); err != nil {
		return nil, err
	}
	order, err := s.carrier.orderNumbers(ctx, p.Phones, p.ID)
	if err != nil {
		return nil, err
	}
	_, err = s.st.db.Exec(ctx, `UPDATE number_purchases SET telnyx_order = $2 WHERE id = $1`, p.ID, order.ID)
	return &order, err
}

// endPurchase gives the agency what was sold and closes the purchase.
func (s *server) endPurchase(ctx context.Context, tx pgx.Tx, p *purchase, sold []string, note string) error {
	var ask numberAsk
	if err := json.Unmarshal(p.Ask, &ask); err != nil {
		return err
	}
	ask.byAgency = p.ByAgency
	missed := []string{}
	for _, phone := range p.Phones {
		if !slices.Contains(sold, phone) {
			missed = append(missed, phone)
			continue
		}
		err := saveGiven(ctx, tx, phone, ask, "bought")
		var taken *apiError
		if errors.As(err, &taken) {
			log.Printf("WARN number_purchase_stuck: %s was bought for %s and another agency has it", maskNumber(phone), p.Org)
			missed = append(missed, phone)
		} else if err != nil {
			return err
		} else if _, err := tx.Exec(ctx, `UPDATE numbers SET by_agency = $2 WHERE phone_number = $1`, phone, p.ByAgency); err != nil {
			return err
		}
	}
	state := "done"
	if len(missed) == len(p.Phones) {
		state = "failed"
	}
	if _, err := tx.Exec(ctx, `UPDATE number_purchases SET state = $2, missed = $3, note = $4 WHERE id = $1`, p.ID, state, missed, note); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Printf("INFO purchase %s for %s: %d numbers bought, %d not. %s", p.ID, p.Org, len(p.Phones)-len(missed), len(missed), note)
	if state == "done" {
		s.registerNumber(ctx, p.Org)
	}
	return nil
}

// openForStaff writes down a purchase staff make: finishPurchase buys it at once. The caller commits.
func (s *server) openForStaff(ctx context.Context, tx pgx.Tx, ask numberAsk) (string, error) {
	id, phones := newUUID(), ask.Phones
	var already bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM number_purchases WHERE state = 'buying' AND phones && $1)`, phones).Scan(&already); err != nil {
		return "", err
	}
	if already {
		return "", conflictErr("One of these numbers is being bought right now. Nothing more was bought.")
	}
	ask.Phones = nil
	kept, _ := json.Marshal(ask)
	_, err := tx.Exec(ctx, `INSERT INTO number_purchases (id, org_id, by_agency, phones, ask, state, buying_at) VALUES ($1, $2, false, $3, $4, 'buying', $5)`, id, ask.OrgID, phones, kept, s.now())
	return id, err
}

// finishPurchases goes on with every purchase Telnyx has not decided, and lets go what was held too long.
func (s *server) finishPurchases(ctx context.Context) error {
	if _, err := s.st.db.Exec(ctx, `UPDATE number_purchases SET state = 'released' WHERE state = 'reserved' AND expires_at <= $1`, s.now()); err != nil {
		return err
	}
	rows, _ := s.st.db.Query(ctx, `SELECT id::text, buying_at FROM number_purchases WHERE state = 'buying' ORDER BY buying_at`)
	type open struct {
		ID string
		At time.Time
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[open])
	if err != nil {
		return err
	}
	for _, p := range list {
		if s.now().Sub(p.At) > orderIsLate {
			log.Printf("WARN number_purchase_stuck: purchase %s waits since %s for Telnyx's answer", p.ID, p.At.UTC().Format(time.RFC3339))
		}
		if err := s.finishPurchase(ctx, p.ID); err != nil {
			log.Printf("WARN buying numbers, tried again by itself: %v", err)
		}
	}
	return ctx.Err()
}

func (s *server) finishPurchasesPeriodically(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.onlyOne(ctx, "number_purchases", func(ctx context.Context) {
				if err := s.finishPurchases(ctx); err != nil {
					log.Printf("WARN buying numbers: %v", err)
				}
				if err := s.endNumbers(ctx); err != nil {
					log.Printf("WARN numbers given back: %v", err)
				}
				if err := s.finishMoves(ctx); err != nil {
					log.Printf("WARN numbers moving to another agency: %v", err)
				}
			})
		}
	}
}

// searches counts each agency's searches in the past hour, on this container.
var searches perHour

type perHour struct {
	mu   sync.Mutex
	done map[string][]time.Time
}

func (l *perHour) allow(who string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, at := range l.done {
		if at = slices.DeleteFunc(at, func(t time.Time) bool { return now.Sub(t) >= time.Hour }); len(at) == 0 {
			delete(l.done, id)
		} else {
			l.done[id] = at
		}
	}
	if len(l.done[who]) >= searchesAnHour {
		return false
	}
	if l.done == nil {
		l.done = map[string][]time.Time{}
	}
	l.done[who] = append(l.done[who], now)
	return true
}
