package main

// Paying for the agency's plan online. The owner opens the payment provider's own pages from their dashboard: one to buy a plan, one
// to move to a bigger one, one to change the card, read invoices or cancel. Billing makes the page and answers its address; auth checks who is asking and says who
// they are. Who pays and where the receipt goes come from the signed-in person, never from the request. Nothing changes here: the plan
// follows the provider's signed message to billing.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var errPayUnavailable = newError(http.StatusServiceUnavailable, "billing_unavailable", "Paying online is not available right now. Try again in a minute.")

// mostPeople is the largest team a payment page is opened for; a larger one is arranged with Caller Whale.
const mostPeople = 1000

// planForSale is a plan the owner can buy, with exactly what the payment page will charge each month before tax.
type planForSale struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	PriceMinor int64  `json:"price_minor"` // for one person when PerPerson, otherwise for everyone it covers
	Currency   string `json:"currency"`
	PerPerson  bool   `json:"per_person"`
	People     int    `json:"people"`  // how many it covers; when PerPerson, the fewest it is sold for
	Minutes    int64  `json:"minutes"` // calling minutes a month; for one person when PerPerson
}

// planPaidFor is the plan an agency pays for, and for how many people.
type planPaidFor struct {
	Plan   string `json:"plan"`
	People int    `json:"people"`
}

// askBilling makes a call to billing. Its refusals about the request keep their words; anything else is "not available", and logged.
func (s *server) askBilling(ctx context.Context, method, path string, body, out any) error {
	var raw io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		raw = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.cfg.billingURL+path, raw)
	if err != nil {
		return errPayUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.billingToken)
	req.Header.Set("Content-Type", "application/json")
	// Billing asks the payment provider a few things in turn before it answers.
	res, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		log.Printf("WARN billing did not answer %s %s: %v", method, path, err)
		return errPayUnavailable
	}
	defer res.Body.Close()
	answer := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode == http.StatusOK {
		if answer.Decode(out) != nil {
			return errPayUnavailable
		}
		return nil
	}
	var refused struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	_ = answer.Decode(&refused)
	if refused.Error == "" || res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		log.Printf("ERROR billing refused %s %s: %d %s", method, path, res.StatusCode, refused.Code)
		return errPayUnavailable
	}
	return newError(res.StatusCode, refused.Code, refused.Error)
}

// payingOwner is the agency's owner. Others cannot see or change how it is paid.
func (s *server) payingOwner(r *http.Request, org string) (claims, error) {
	if _, err := uuid.Parse(org); err != nil {
		return claims{}, bad("Choose a valid workspace.")
	}
	c, err := s.person(r)
	if err != nil {
		return claims{}, err
	}
	owner, _, err := s.ownerOf(r, org)
	if err != nil {
		return claims{}, err
	}
	if owner == "" || owner != c.Sub {
		return claims{}, forbidden("Only the agency's owner can pay for its plan.")
	}
	return c, nil
}

// workspaceBilling answers GET /v1/orgs/{org}/billing: whether paying online is open, the plans on sale, and what the owner can do now.
func (s *server) workspaceBilling(w http.ResponseWriter, r *http.Request) error {
	org := r.PathValue("org")
	if _, err := s.payingOwner(r, org); err != nil {
		return err
	}
	out := struct {
		Open   bool `json:"open"`   // some plan can be bought online
		Buy    bool `json:"buy"`    // this workspace can buy one: it does not pay through a provider already
		Manage bool `json:"manage"` // it pays, or paid, through Stripe: its page can be opened
		// The plan it pays for through Stripe, which it can move up from (billing refuses anything not bigger); left out otherwise.
		Has   *planPaidFor  `json:"has,omitempty"`
		Plans []planForSale `json:"plans"`
	}{Plans: []planForSale{}}
	if !s.billingConnected() { // plans are kept here, and staff give them (membership_local.go)
		writeJSON(w, http.StatusOK, out)
		return nil
	}
	var standing struct {
		Provider     string `json:"provider"`
		ProviderPaid bool   `json:"provider_paid"`
		Plan         string `json:"plan"`
		People       int    `json:"people"`
		Status       string `json:"status"`
	}
	if err := s.askBilling(r.Context(), http.MethodGet, "/v1/orgs/"+org+"/standing", nil, &standing); err != nil {
		return err
	}
	var listed struct {
		Plans []struct {
			offeredPlan
			OnSale bool `json:"on_sale"`
		} `json:"plans"`
	}
	if err := s.askBilling(r.Context(), http.MethodGet, "/api/v1/plans", nil, &listed); err != nil {
		return err
	}
	for _, p := range listed.Plans {
		if !p.OnSale || p.Seats < 1 {
			continue
		}
		sold := planForSale{Key: p.Key, Name: p.Name, PriceMinor: p.PriceMinor, Currency: p.Currency, PerPerson: p.PerPerson, People: p.Seats, Minutes: p.Minutes}
		if p.PerPerson {
			sold.PriceMinor, sold.Minutes = p.PriceMinor/int64(p.Seats), p.Minutes/int64(p.Seats)
		}
		out.Plans = append(out.Plans, sold)
	}
	paysOnline := standing.ProviderPaid && (standing.Provider == "stripe" || standing.Provider == "paddle")
	out.Open, out.Buy, out.Manage = len(out.Plans) > 0, !paysOnline, standing.Provider == "stripe"
	if out.Manage && paysOnline && (standing.Status == "active" || standing.Status == "trialing") {
		out.Has = &planPaidFor{Plan: standing.Plan, People: standing.People}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// openPayPage asks billing for one of the provider's pages and passes on its address. Opening one needs a second step done just now, as
// everything about money does: the page shows invoices and can cancel the plan.
func (s *server) openPayPage(w http.ResponseWriter, r *http.Request, page string, body func(claims) (any, error)) error {
	org := r.PathValue("org")
	c, err := s.payingOwner(r, org)
	if err != nil {
		return err
	}
	if problem := requireFreshSecondStep(c, now()); problem != nil {
		return problem
	}
	asked, err := body(c)
	if err != nil {
		return err
	}
	if !s.billingConnected() {
		return newError(http.StatusServiceUnavailable, "payments_off", "Paying online is not open yet.")
	}
	var made struct {
		URL string `json:"url"`
	}
	if err := s.askBilling(r.Context(), http.MethodPost, "/v1/orgs/"+org+"/"+page, asked, &made); err != nil {
		return err
	}
	if !strings.HasPrefix(made.URL, "https://") {
		log.Printf("ERROR billing answered no address for %s", page)
		return errPayUnavailable
	}
	log.Printf("INFO workspace %s: %s opened by %s", org, page, c.Sub)
	writeJSON(w, http.StatusOK, map[string]string{"url": made.URL})
	return nil
}

// openCheckout answers POST /v1/orgs/{org}/checkout {plan, people}: the address of the page where the owner pays for that plan.
func (s *server) openCheckout(w http.ResponseWriter, r *http.Request) error {
	return s.openPayPage(w, r, "checkout", func(c claims) (any, error) {
		asked, err := chosenPlan(w, r)
		if err != nil {
			return nil, err
		}
		asked["payer_id"], asked["email"] = c.Sub, c.Email
		return asked, nil
	})
}

// openUpgrade answers POST /v1/orgs/{org}/plan-upgrade {plan, people}: the address of the page that shows what moving to that bigger
// plan, or to more people on the same one, costs now, and does it once the owner agrees.
func (s *server) openUpgrade(w http.ResponseWriter, r *http.Request) error {
	return s.openPayPage(w, r, "plan-upgrade", func(claims) (any, error) { return chosenPlan(w, r) })
}

// chosenPlan reads the plan the owner chose, and for how many people on a plan sold per person; left out, the fewest it is sold for.
func chosenPlan(w http.ResponseWriter, r *http.Request) (map[string]any, error) {
	var body struct {
		Plan   string `json:"plan"`
		People int    `json:"people"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return nil, err
	}
	if body.Plan = strings.TrimSpace(body.Plan); body.Plan == "" || len(body.Plan) > 40 {
		return nil, bad("Choose a plan.")
	}
	if body.People < 0 || body.People > mostPeople {
		return nil, bad("For more than 1,000 people, contact Caller Whale.")
	}
	asked := map[string]any{"plan": body.Plan}
	if body.People > 0 {
		asked["people"] = body.People
	}
	return asked, nil
}

// openBillingPortal answers POST /v1/orgs/{org}/billing-portal: the address of the page to change the card, read invoices or cancel.
func (s *server) openBillingPortal(w http.ResponseWriter, r *http.Request) error {
	return s.openPayPage(w, r, "billing-portal", func(claims) (any, error) { return nil, nil })
}
