package crm

// An agency's owner takes the phone numbers its plan comes with (D440), and staff say how many or stop it. The phone service finds, holds
// and buys them; this says who may and how many, from the person's own sign-in, the plan in billing and what staff set.
//
//   GET    /api/v1/phone-numbers/for-sale?area_code=      the owner looks for numbers
//   POST   /api/v1/phone-numbers/orders {phone_numbers}   holds them for 30 minutes
//   POST   /api/v1/phone-numbers/orders/{id}/buy          takes them, with a second step from the last 5 minutes
//   DELETE /api/v1/phone-numbers/orders/{id}              lets them go
//   GET, PUT /api/v1/platform/agencies/{org}/number-buying {stopped, reason, included}   staff

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var agencyID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// takingOpen is the lock over all agencies (D443): closed until Caller Whale opens it for one, or for all. It stops only new numbers.
func (s *server) takingOpen(org string) bool {
	return slices.Contains(s.cfg.numbersOpenTo, "all") || slices.Contains(s.cfg.numbersOpenTo, strings.ToLower(org))
}

// noLimitIs how many numbers an agency gets when staff gave its membership no limit on them.
const noLimitIs = 25

func (s *server) numberBuyingRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/phone-numbers/for-sale", s.member(s.findPhoneNumbers))
	mux.Handle("POST /api/v1/phone-numbers/orders", s.member(s.holdPhoneNumbers))
	mux.Handle("POST /api/v1/phone-numbers/orders/{id}/buy", s.member(s.takePhoneNumbers))
	mux.Handle("DELETE /api/v1/phone-numbers/orders/{id}", s.member(s.letPhoneNumbersGo))
	mux.Handle("GET /api/v1/platform/agencies/{org}/number-buying", s.user(s.staffNumberBuying))
	mux.Handle("PUT /api/v1/platform/agencies/{org}/number-buying", s.user(s.staffSetNumberBuying))
}

type numberBuying struct {
	Stopped   bool       `json:"stopped"`
	Reason    string     `json:"reason"`
	Included  *int       `json:"included"` // what staff set; nil: the plan's
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy string     `json:"updated_by"`
}

func (s *server) numberBuyingOf(ctx context.Context, org string) (numberBuying, error) {
	var b numberBuying
	err := s.st.db.QueryRow(ctx, `SELECT stopped, reason, included, updated_at, updated_by FROM number_buying WHERE org_id = $1`, org).Scan(&b.Stopped, &b.Reason, &b.Included, &b.UpdatedAt, &b.UpdatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return b, err
}

// planNumbers is how many phone numbers the agency's plan comes with. A plan that does not say comes with none: staff decide then.
func (s *server) planNumbers(ctx context.Context, org string) (int, error) {
	n, _, err := s.planNumbersKnown(ctx, org)
	return n, err
}

// planNumbersKnown also says whether that is certain: not without a plan, nor when billing does not name a number.
func (s *server) planNumbersKnown(ctx context.Context, org string) (int, bool, error) {
	if s.planNumbersFn != nil {
		n, err := s.planNumbersFn(ctx, org)
		return n, err == nil, err
	}
	if s.cfg.billingURL == "" {
		return 0, false, errors.New("BILLING_URL is not set")
	}
	var out struct {
		Plan      *string         `json:"plan"`
		Limits    map[string]*int `json:"limits"`
		Overrides map[string]*int `json:"overrides"`
	}
	if err := getJSON(ctx, s.cfg.billingURL+"/v1/orgs/"+url.PathEscape(org)+"/entitlements", s.cfg.billingToken, &out); err != nil {
		return 0, false, err
	}
	if n := out.Limits["phone_numbers"]; n != nil {
		return *n, out.Plan != nil, nil
	}
	if _, given := out.Overrides["phone_numbers"]; given {
		return noLimitIs, out.Plan != nil, nil
	}
	return 0, false, nil
}

// numbersIncluded is how many numbers the agency may have without paying: what staff set, else the plan's.
func (s *server) numbersIncluded(ctx context.Context, org string, b numberBuying) (int, error) {
	if b.Included != nil {
		return *b.Included, nil
	}
	n, err := s.planNumbers(ctx, org)
	if err != nil {
		log.Printf("WARN reading how many phone numbers the plan of %s has: %v", org, err)
		return 0, &apiError{http.StatusServiceUnavailable, "unavailable", "Your plan can't be checked right now. Try again in a moment."}
	}
	return n, nil
}

// mayTakeNumbers is whether this person may take numbers for the agency now, and how many the agency may have.
func (s *server) mayTakeNumbers(q *req) (int, error) {
	if !manages(q.sc) || !isOwner(q.sc) {
		return 0, forbidden("Only the agency's owner takes new phone numbers.")
	}
	if !s.takingOpen(q.sc.orgID) {
		return 0, forbidden("Taking numbers yourself is not open yet. Write to us under Support and we give you yours.")
	}
	b, err := s.numberBuyingOf(q.r.Context(), q.sc.orgID)
	if err != nil {
		return 0, err
	}
	if b.Stopped {
		return 0, forbidden("Caller Whale stopped new phone numbers for your agency: " + b.Reason)
	}
	return s.numbersIncluded(q.r.Context(), q.sc.orgID, b)
}

func (s *server) findPhoneNumbers(q *req) error {
	if _, err := s.mayTakeNumbers(q); err != nil {
		return err
	}
	return s.askPhoneNumbers(q, http.MethodGet, "/for-agency?"+url.Values{"org": {q.sc.orgID}, "area_code": {q.r.URL.Query().Get("area_code")}}.Encode(), nil)
}

func (s *server) holdPhoneNumbers(q *req) error {
	included, err := s.mayTakeNumbers(q)
	if err != nil {
		return err
	}
	var ask struct {
		Phones []string `json:"phone_numbers"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	most, err := s.mostNumbers(q.r.Context(), q.sc.orgID, included, true)
	if err != nil {
		return err
	}
	return s.askPhoneNumbers(q, http.MethodPost, "/reserve", map[string]any{"org_id": q.sc.orgID, "user_id": q.sc.userID, "staff": label(q.c), "included": most, "phone_numbers": ask.Phones})
}

// mostNumbers is how many numbers the agency may have: without paying more, or (toHold) also those it could pay for before they are bought.
func (s *server) mostNumbers(ctx context.Context, org string, included int, toHold bool) (int, error) {
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return 0, err
	}
	if o := paid.Order; toHold && o != nil && (o.State == "awaiting_payment" || o.State == "paid" || o.State == "refunding") {
		return 0, conflictErr("Your agency has an order for numbers open. Finish that first, or let it go.")
	}
	if !paid.Open && paid.Order == nil {
		return included + paid.Places, nil
	}
	has, err := s.agencyHas(ctx, org)
	if err != nil {
		return 0, err
	}
	most := paid.free(included, len(has.Numbers))
	if toHold && paid.Open && (paid.Order == nil || paid.Order.State != "choosing") {
		most = max(most, len(has.Numbers)) + max(mostExtra-paid.Places, 0)
	}
	return most, nil
}

func (s *server) takePhoneNumbers(q *req) error {
	included, err := s.mayTakeNumbers(q)
	if err != nil {
		return err
	}
	if err := s.freshCode(q); err != nil {
		return err
	}
	if included, err = s.mostNumbers(q.r.Context(), q.sc.orgID, included, false); err != nil {
		return err
	}
	return s.askPhoneNumbers(q, http.MethodPost, "/orders/"+url.PathEscape(q.r.PathValue("id"))+"/buy", map[string]any{"org_id": q.sc.orgID, "user_id": q.sc.userID, "staff": label(q.c), "included": included})
}

func (s *server) letPhoneNumbersGo(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return forbidden("Only the agency's owner takes new phone numbers.")
	}
	// Its payment page is closed first, so nobody pays for what was let go. When billing is away it goes on: a payment that still comes in is
	// paid back.
	if s.cfg.billingURL != "" {
		err := s.billingNumbers(q.r.Context(), http.MethodPost, "/v1/orgs/"+url.PathEscape(q.sc.orgID)+"/number-orders/"+url.PathEscape(q.r.PathValue("id"))+"/close", nil, &struct{}{})
		var no *apiError
		if errors.As(err, &no) && no.code == "being_paid" {
			return err
		}
	}
	return s.askPhoneNumbers(q, http.MethodPost, "/orders/"+url.PathEscape(q.r.PathValue("id"))+"/release", map[string]any{"org_id": q.sc.orgID})
}

// buyingWords is what the numbers page is told about taking more: how many the agency may have, or why it cannot now.
func (s *server) buyingWords(ctx context.Context, org string, answer json.RawMessage) map[string]any {
	b, err := s.numberBuyingOf(ctx, org)
	if err != nil {
		return map[string]any{"unavailable": true}
	}
	words := map[string]any{}
	if !s.takingOpen(org) {
		words["closed"] = true
	}
	if b.Stopped {
		words["stopped"], words["reason"] = true, b.Reason
	}
	included, err := s.numbersIncluded(ctx, org, b)
	if err != nil {
		words["unavailable"] = true
		return words
	}
	words["included"] = included
	var has agencyHas
	if s.cfg.billingURL == "" || json.Unmarshal(answer, &has) != nil {
		return words
	}
	// A held order costs what billing says about the part of it past the plan.
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return words
	}
	words["free"] = paid.free(included, len(has.Numbers))
	if has.Order != nil && has.Order.State == "reserved" {
		if extra := paid.extra(included, len(has.Numbers), len(has.Order.Phones)); extra > 0 {
			if paid, err = s.paidNumbersOf(ctx, org, extra); err != nil {
				return map[string]any{"unavailable": true}
			}
			words["to_pay"] = map[string]any{"quantity": extra, "now_minor": paid.NowMinor}
		}
	}
	if over := numbersToCover(s.staying(has.Numbers), included+paid.Places); over > 0 && (has.Order == nil || has.Order.State != "reserved") {
		c, err := s.notCoveredOf(ctx, org)
		if quote, billErr := s.paidNumbersOf(ctx, org, min(over, 10)); err == nil && billErr == nil && c != nil {
			hold := c.Since.Add(untilPaymentHold)
			words["not_covered"] = map[string]any{"how_many": over, "stops_at": hold, "leaves_at": hold.Add(untilGivenUp), "pay_for": min(over, 10), "now_minor": quote.NowMinor}
		}
	}
	if paid.Order != nil {
		paid.Order.PayerID = ""
	}
	words["paid"] = map[string]any{"open": paid.Open, "price_minor": paid.PriceMinor, "currency": paid.Currency, "places": paid.Places, "most": mostExtra,
		"status": paid.Status, "order": paid.Order, "next_places": paid.NextPlaces, "period_end": paid.PeriodEnd}
	return words
}

// settleIfPaid buys what was just paid for while the owner's page waits, instead of at the next turn of the timer.
func (s *server) settleIfPaid(ctx context.Context, org string) {
	if s.cfg.billingURL == "" {
		return
	}
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err == nil && paid.Order != nil && paid.Order.State == "paid" {
		err = s.settleNumbers(ctx, org, false)
	}
	if err != nil {
		log.Printf("WARN paid numbers of %s, tried again by itself: %v", org, err)
	}
}

// ---- staff ----

func (s *server) staffNumberBuying(q *req) error {
	if err := s.numberStaff(q, s.staff); err != nil {
		return err
	}
	return s.answerNumberBuying(q, q.r.PathValue("org"))
}

func (s *server) answerNumberBuying(q *req, org string) error {
	b, err := s.numberBuyingOf(q.r.Context(), org)
	if err != nil {
		return err
	}
	out := map[string]any{"buying": b, "plan_included": nil, "open": s.takingOpen(org)}
	if n, err := s.planNumbers(q.r.Context(), org); err == nil {
		out["plan_included"] = n
	}
	if paid, err := s.paidNumbersOf(q.r.Context(), org, 1); err == nil {
		out["paid_places"], out["paid_status"] = paid.Places, paid.Status
	}
	writeJSON(q.w, http.StatusOK, out)
	return nil
}

func (s *server) staffSetNumberBuying(q *req) error {
	if err := s.numberStaff(q, s.crossAgencyStaff); err != nil {
		return err
	}
	var ask struct {
		Stopped  bool   `json:"stopped"`
		Reason   string `json:"reason"`
		Included *int   `json:"included"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	ask.Reason = strings.TrimSpace(ask.Reason)
	if !ask.Stopped {
		ask.Reason = ""
	} else if ask.Reason == "" || len([]rune(ask.Reason)) > 300 {
		return bad("Say why, in up to 300 letters: the agency's owner reads it.")
	}
	if ask.Included != nil && (*ask.Included < 0 || *ask.Included > 200) {
		return bad("The numbers an agency may have are between 0 and 200.")
	}
	org, ctx := q.r.PathValue("org"), q.r.Context()
	before, err := s.numberBuyingOf(ctx, org)
	if err != nil {
		return err
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO number_buying (org_id, stopped, reason, included, updated_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (org_id) DO UPDATE SET stopped = $2, reason = $3, included = $4, updated_at = now(), updated_by = $5`, org, ask.Stopped, ask.Reason, ask.Included, label(q.c)); err != nil {
		return err
	}
	log.Printf("INFO phone numbers: taking them set for %s by %s: stopped %v, included changed %v", org, q.c.Sub, ask.Stopped, ask.Included != nil)
	if before.Stopped != ask.Stopped {
		words := "Your agency can take new phone numbers again."
		if ask.Stopped {
			words = "Caller Whale stopped new phone numbers for your agency. Those you have go on working. Why: " + ask.Reason
		}
		s.tellOwners(ctx, org, words)
	}
	return s.answerNumberBuying(q, org)
}

// withBuying adds buyingWords to the phone service's answer.
func withBuying(raw json.RawMessage, buying map[string]any) any {
	var out map[string]json.RawMessage
	if json.Unmarshal(raw, &out) != nil || out == nil {
		return raw
	}
	out["buying"], _ = json.Marshal(buying)
	return out
}
