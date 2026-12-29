package crm

// Phone numbers past those the plan comes with, paid by the month (D441). Billing takes the money, through whatever provider it has, and
// the phone service buys the numbers; neither knows the other, and this goes between them. A number is only bought once billing says it is
// paid. What was paid for and did not arrive is chosen again within a day, or the money goes back.
//
//   POST /api/v1/phone-numbers/orders/{id}/pay {amount_minor}   the page to pay on, with a second step from the last 5 minutes
//   POST /api/v1/phone-numbers/orders/{id}/refund               the money back for paid numbers that did not arrive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// mostExtra is how many numbers an agency can pay for past its plan's.
const mostExtra = 25

func (s *server) numberPayingRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/v1/phone-numbers/orders/{id}/pay", s.member(s.payForPhoneNumbers))
	mux.Handle("POST /api/v1/phone-numbers/orders/{id}/refund", s.member(s.refundPhoneNumbers))
}

// paidOrder is an order in billing: numbers paid for, or about to be.
type paidOrder struct {
	ID          string  `json:"id"`
	State       string  `json:"state"` // awaiting_payment, paid, choosing, done, refunding, refunded, closed
	Quantity    int     `json:"quantity"`
	Target      int     `json:"target"` // how many numbers the agency has once all of it arrived
	AmountMinor int64   `json:"amount_minor"`
	Currency    string  `json:"currency"`
	URL         string  `json:"url"`
	PayerID     string  `json:"payer_id,omitempty"`
	Unused      int     `json:"unused"`
	RefundMinor int64   `json:"refund_minor"`
	ChooseUntil *string `json:"choose_until"`
}

// paidNumbers is what billing knows about an agency's extra numbers. The zero value: none, and none can be bought.
type paidNumbers struct {
	Open       bool   `json:"open"`
	PriceMinor int64  `json:"price_minor"` // one number, one month
	Currency   string `json:"currency"`
	Places     int    `json:"places"` // how many it pays for each month
	Status     string `json:"status"`
	Disputed   bool   `json:"disputed"`
	// The month that is paid, and how many it pays for from the next one on, when that is fewer.
	PeriodStart *time.Time `json:"period_start"`
	PeriodEnd   *time.Time `json:"period_end"`
	NextPlaces  *int       `json:"next_places"`
	NowMinor    int64      `json:"now_minor"` // what the quantity asked about costs today
	Order       *paidOrder `json:"order"`
}

type agencyNumber struct {
	Phone    string     `json:"phone_number"`
	Since    time.Time  `json:"since"`
	ByAgency bool       `json:"by_agency"` // the agency took it itself
	Default  bool       `json:"default"`
	Unpaid   bool       `json:"unpaid"`
	EndsAt   *time.Time `json:"ends_at"`
}

// agencyHas is what the phone service answers about an agency, as far as paying needs it.
type agencyHas struct {
	Numbers []agencyNumber `json:"numbers"`
	Order   *struct {
		ID      string     `json:"id"`
		State   string     `json:"state"`
		Phones  []string   `json:"phone_numbers"`
		Expires *time.Time `json:"expires_at"`
	} `json:"order"`
}

// billingNumbers makes one request about paid numbers to billing.
func (s *server) billingNumbers(ctx context.Context, method, path string, ask, into any) error {
	return s.askBilling(ctx, method, path, ask, into, "Paying is not available right now. Try again in a minute.")
}

// askBilling makes one request to billing. Its refusals keep their words; when it does not answer, the person reads whenAway.
func (s *server) askBilling(ctx context.Context, method, path string, ask, into any, whenAway string) error {
	away := &apiError{http.StatusServiceUnavailable, "billing_unavailable", whenAway}
	if s.cfg.billingURL == "" {
		return away
	}
	var body io.Reader
	if ask != nil {
		raw, _ := json.Marshal(ask)
		body = bytes.NewReader(raw)
	}
	r, err := http.NewRequestWithContext(ctx, method, s.cfg.billingURL+path, body)
	if err != nil {
		return away
	}
	r.Header.Set("Authorization", "Bearer "+s.cfg.billingToken)
	r.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 25 * time.Second}).Do(r)
	if err != nil {
		log.Printf("WARN billing did not answer: %v", err)
		return away
	}
	defer res.Body.Close()
	answer := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode == http.StatusOK {
		if answer.Decode(into) != nil {
			return away
		}
		return nil
	}
	var refused struct{ Error, Code string }
	_ = answer.Decode(&refused)
	if refused.Error == "" || res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		log.Printf("WARN billing answered %d %s", res.StatusCode, refused.Code)
		return away
	}
	return &apiError{res.StatusCode, refused.Code, refused.Error}
}

// paidNumbersOf asks billing. Without billing the agency has only its plan's numbers.
func (s *server) paidNumbersOf(ctx context.Context, org string, quantity int) (paidNumbers, error) {
	var p paidNumbers
	if s.cfg.billingURL == "" {
		return p, nil
	}
	err := s.billingNumbers(ctx, http.MethodGet, "/v1/orgs/"+url.PathEscape(org)+"/numbers?quantity="+strconv.Itoa(min(max(quantity, 1), 10)), nil, &p)
	return p, err
}

// free is how many numbers the agency may have without paying anything more: the plan's and those it pays for. An agency that staff gave
// more than that keeps them, and still gets each number it paid for and is waiting for.
func (p paidNumbers) free(included, has int) int {
	free := included + p.Places
	if p.Order != nil && p.Order.State == "choosing" {
		free = max(free, has+p.Order.Unused)
	}
	return free
}

// extra is how many of `more` numbers have to be paid for.
func (p paidNumbers) extra(included, has, more int) int {
	return min(max(has+more-p.free(included, has), 0), more)
}

func (s *server) agencyHas(ctx context.Context, org string) (agencyHas, error) {
	var has agencyHas
	status, out, err := s.askPhoneService(ctx, http.MethodGet, "/agency?org="+url.QueryEscape(org), nil)
	if err == nil && (status != http.StatusOK || json.Unmarshal(out, &has) != nil) {
		err = &apiError{http.StatusServiceUnavailable, "dialer_unavailable", "The phone service cannot be reached. Try again in a moment."}
	}
	return has, err
}

// freshCode is the same rule as for plans (services/auth, requireFreshSecondStep): the page turns this answer into a code box, then asks again.
func (s *server) freshCode(q *req) error {
	if at := s.now().Unix(); !q.c.SecondFactor || q.c.AuthTime <= 0 || at-q.c.AuthTime > 5*60 || q.c.AuthTime > at+60 {
		return &apiError{http.StatusForbidden, "step_up_required", "This needs a code from the last 5 minutes. Enter it to continue."}
	}
	return nil
}

func (s *server) payForPhoneNumbers(q *req) error {
	included, err := s.mayTakeNumbers(q)
	if err != nil {
		return err
	}
	if err := s.freshCode(q); err != nil {
		return err
	}
	var ask struct {
		AmountMinor int64 `json:"amount_minor"` // what the owner was shown; billing works out the real one and refuses if it is not this
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	ctx, org, id := q.r.Context(), q.sc.orgID, q.r.PathValue("id")
	has, err := s.agencyHas(ctx, org)
	if err != nil {
		return err
	}
	if has.Order == nil || has.Order.ID != id || has.Order.State != "reserved" || has.Order.Expires == nil {
		return conflictErr("These numbers are no longer held. Nothing was paid. Search again.")
	}
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return err
	}
	more := len(has.Order.Phones)
	extra := paid.extra(included, len(has.Numbers), more)
	if extra == 0 {
		return conflictErr("These numbers cost nothing more. Take them.")
	}
	if paid.Places+extra > mostExtra {
		return conflictErr("An agency can pay for up to " + strconv.Itoa(mostExtra) + " more numbers. Write to us under Support for more.")
	}
	return s.openPayment(q, id, extra, len(has.Numbers)+more, ask.AmountMinor, *has.Order.Expires)
}

// openPayment opens an order in billing and answers the page to pay on. target is how many numbers the agency has once all of it arrived.
func (s *server) openPayment(q *req, id string, quantity, target int, amount int64, expires time.Time) error {
	ctx, org := q.r.Context(), q.sc.orgID
	var order paidOrder
	if err := s.billingNumbers(ctx, http.MethodPost, "/v1/orgs/"+url.PathEscape(org)+"/number-orders", map[string]any{"order_id": id, "payer_id": q.sc.userID, "email": q.c.Email,
		"quantity": quantity, "target": target, "amount_minor": amount, "expires_at": expires}, &order); err != nil {
		return err
	}
	log.Printf("INFO paying for %d phone numbers of %s: %s, by %s", quantity, org, order.State, q.sc.userID)
	if order.State != "awaiting_payment" { // paid at once, on the card kept from before
		if err := s.settleNumbers(ctx, org, false); err != nil {
			log.Printf("WARN buying paid numbers for %s, tried again by itself: %v", org, err)
		}
		writeJSON(q.w, http.StatusOK, map[string]any{"state": order.State})
		return nil
	}
	if !strings.HasPrefix(order.URL, "https://") {
		return &apiError{http.StatusServiceUnavailable, "billing_unavailable", "Paying is not available right now. Try again in a minute."}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"state": order.State, "url": order.URL})
	return nil
}

// refundPhoneNumbers gives the money back now, without waiting for the day to choose others to end. Also when taking numbers is stopped.
func (s *server) refundPhoneNumbers(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return forbidden("Only the agency's owner asks for money back.")
	}
	paid, err := s.paidNumbersOf(q.r.Context(), q.sc.orgID, 1)
	if err != nil {
		return err
	}
	if paid.Order == nil || paid.Order.ID != q.r.PathValue("id") || paid.Order.State != "choosing" {
		return conflictErr("There is nothing to give back for this order.")
	}
	if err := s.settleNumbers(q.r.Context(), q.sc.orgID, true); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// settleNumbers takes an agency's paid order as far as it goes: buys what is paid, and tells billing how many did not arrive. Asking again
// changes nothing that is done. An error: the order stays as it is and is tried again.
func (s *server) settleNumbers(ctx context.Context, org string, giveBack bool) error {
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return err
	}
	buying, err := s.numberBuyingOf(ctx, org)
	if err != nil {
		return err
	}
	at := "/v1/orgs/" + url.PathEscape(org)
	if paid.Disputed {
		if !buying.Stopped {
			reason := "A bank is asking about a payment for your numbers. Write to us under Support."
			if _, err := s.st.db.Exec(ctx, `INSERT INTO number_buying (org_id, stopped, reason, updated_by) VALUES ($1, true, $2, 'Billing')
				ON CONFLICT (org_id) DO UPDATE SET stopped = true, reason = $2, updated_at = now(), updated_by = 'Billing'`, org, reason); err != nil {
				return err
			}
			buying.Stopped = true
			s.tellOwners(ctx, org, "Caller Whale stopped new phone numbers for your agency. Those you have go on working. Why: "+reason)
		}
		if err := s.billingNumbers(ctx, http.MethodPost, at+"/numbers/dispute-seen", nil, &struct{}{}); err != nil {
			return err
		}
	}
	order := paid.Order
	if order == nil || order.State != "paid" && order.State != "choosing" && order.State != "refunding" {
		return nil
	}
	has, err := s.agencyHas(ctx, org)
	if err != nil {
		return err
	}
	held := "/orders/" + url.PathEscape(order.ID)
	// An order to keep numbers the agency has (payToKeepNumbers) has nothing to buy.
	if order.State == "paid" && !buying.Stopped && (len(has.Numbers) < order.Target || has.Order != nil && has.Order.ID == order.ID) {
		status, out, err := s.askPhoneService(ctx, http.MethodPost, held+"/buy", map[string]any{"org_id": org, "user_id": order.PayerID, "staff": "The agency's owner", "paid": true})
		if err != nil {
			return err
		}
		switch status {
		case http.StatusOK:
		case http.StatusBadRequest, http.StatusNotFound, http.StatusConflict: // it cannot be bought any more: the owner chooses again
			log.Printf("WARN paid numbers of %s could not be bought: %s", org, out)
		default:
			return errors.New("the phone service answered " + strconv.Itoa(status))
		}
	}
	if has, err = s.agencyHas(ctx, org); err != nil {
		return err
	}
	if has.Order != nil && has.Order.State == "reserved" && buying.Stopped {
		if _, _, err := s.askPhoneService(ctx, http.MethodPost, "/orders/"+url.PathEscape(has.Order.ID)+"/release", map[string]any{"org_id": org}); err != nil {
			return err
		}
	} else if has.Order != nil && (has.Order.State == "buying" || has.Order.State == "reserved") {
		if giveBack {
			return conflictErr("Let go of the numbers you hold first, or take them in place of the ones that were gone.")
		}
		return nil // Telnyx has not decided, or the owner holds others in their place
	}
	unused := min(max(order.Target-len(has.Numbers), 0), order.Quantity)
	var now paidOrder
	if err := s.billingNumbers(ctx, http.MethodPut, at+"/number-orders/"+url.PathEscape(order.ID)+"/outcome", map[string]any{"unused": unused, "give_back": giveBack || buying.Stopped}, &now); err != nil {
		return err
	}
	if now.State != order.State {
		log.Printf("INFO paid numbers of %s: order %s is %s, %d did not arrive", org, order.ID, now.State, now.Unused)
		switch now.State {
		case "choosing":
			s.tellOwners(ctx, org, "The phone company could not give you every number you paid for. Pick another within 24 hours, or the money goes back to your card.")
		case "refunded":
			s.tellOwners(ctx, org, "The money for phone numbers you did not get is on its way back to your card.")
		}
	}
	if now.State == "done" || now.State == "refunded" {
		if err := s.stepNumbers(ctx, org); err != nil {
			log.Printf("WARN phone numbers of %s, tried again by itself: %v", org, err)
		}
	}
	return nil
}

// keepSettlingNumbers finishes paid orders whether or not anyone has the page open. Every container may do it: each step happens once.
func (s *server) keepSettlingNumbers(ctx context.Context, every time.Duration) {
	for turn := 0; s.cfg.billingURL != ""; turn++ {
		if err := s.settleAllNumbers(ctx); err != nil && ctx.Err() == nil {
			log.Printf("WARN paid numbers: %v", err)
		}
		if turn%30 == 1 { // every quarter of an hour: these go by days
			if err := s.stepAllNumbers(ctx); err != nil && ctx.Err() == nil {
				log.Printf("WARN numbers over time: %v", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
	}
}

func (s *server) settleAllNumbers(ctx context.Context) error {
	var due struct {
		Orgs []string `json:"orgs"`
	}
	if err := s.billingNumbers(ctx, http.MethodPost, "/v1/number-orders/tend", nil, &due); err != nil {
		return err
	}
	for _, org := range due.Orgs {
		if err := s.settleNumbers(ctx, org, false); err != nil {
			log.Printf("WARN paid numbers of %s, tried again by itself: %v", org, err)
		}
	}
	return ctx.Err()
}
