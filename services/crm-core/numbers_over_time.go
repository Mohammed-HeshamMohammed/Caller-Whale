package crm

// Phone numbers over time (D442). A number given back works to the end of the time it is paid for, and then leaves. When an agency has more
// numbers it took itself than its plan and its payments cover, because a month was not paid, its plan got smaller or it stopped paying, the
// owner is told; after 7 days the newest go on payment hold, and 30 days later they leave. Paying, or giving others back, ends it at any
// time. A number staff gave is never stopped for money, and nothing is done when billing does not say what the plan has.
//
//   PUT  /api/v1/phone-numbers/{phone}/give-back {on}   the owner, with a second step from the last 5 minutes; off: keep it after all
//   POST /api/v1/phone-numbers/pay-to-keep {amount_minor}   the page to pay for numbers that are not covered
//   POST /api/v1/phone-numbers/payment-page   the provider's page to pay what is due or change the card

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	untilPaymentHold = 7 * 24 * time.Hour
	remindBefore     = 2 * 24 * time.Hour
	untilGivenUp     = 30 * 24 * time.Hour // after the payment hold
	// Months are not the same length, so a number that ends with a month may be a few days off it.
	monthsDiffer = 4 * 24 * time.Hour
)

func (s *server) numbersOverTimeRoutes(mux *http.ServeMux) {
	mux.Handle("PUT /api/v1/phone-numbers/{phone}/give-back", s.member(s.giveBackPhoneNumber))
	mux.Handle("POST /api/v1/phone-numbers/pay-to-keep", s.member(s.payToKeepNumbers))
	mux.Handle("POST /api/v1/phone-numbers/payment-page", s.member(s.numberPaymentPage))
}

// ---- which numbers are covered ----

// staying are the agency's numbers without those given back that leave within days: they are not worth a warning, and count again only if
// they were stopped already.
func (s *server) staying(has []agencyNumber) []agencyNumber {
	soon := s.now().Add(monthsDiffer)
	return slices.DeleteFunc(slices.Clone(has), func(n agencyNumber) bool { return n.EndsAt != nil && n.EndsAt.Before(soon) && !n.Unpaid })
}

// numbersToCover are how many of the agency's own numbers nothing covers. Those staff gave past the plan are theirs to decide about.
func numbersToCover(has []agencyNumber, free int) int {
	own := 0
	for _, n := range has {
		if n.ByAgency {
			own++
		}
	}
	return min(max(len(has)-free, 0), own)
}

// payNextMonth is how many numbers the agency should pay for from its next month on: not those it gives back by then, nor those its plan
// covers now, and never more than today.
func payNextMonth(has []agencyNumber, included, places int, monthEnds time.Time) int {
	ending := 0
	for _, n := range has {
		if n.EndsAt != nil && !n.EndsAt.After(monthEnds.Add(monthsDiffer)) {
			ending++
		}
	}
	return max(min(len(has)-ending-included, places-ending), 0)
}

// stopFirst puts the numbers in the order they go on payment hold: those given back, then the newest. Of several
// taken at once, the agency's default one goes last.
func stopFirst(has []agencyNumber) []string {
	own := slices.DeleteFunc(slices.Clone(has), func(n agencyNumber) bool { return !n.ByAgency })
	slices.SortStableFunc(own, func(a, b agencyNumber) int {
		if (a.EndsAt == nil) != (b.EndsAt == nil) {
			if a.EndsAt != nil {
				return -1
			}
			return 1
		}
		if a.Default != b.Default && a.Since.Equal(b.Since) {
			if b.Default {
				return -1
			}
			return 1
		}
		return cmp.Or(b.Since.Compare(a.Since), strings.Compare(b.Phone, a.Phone))
	})
	phones := []string{}
	for _, n := range own {
		phones = append(phones, n.Phone)
	}
	return phones
}

// includedKnown is how many numbers the agency's plan comes with; false when billing does not say, or it has no plan at all.
func (s *server) includedKnown(ctx context.Context, org string) (int, bool, error) {
	b, err := s.numberBuyingOf(ctx, org)
	if err != nil {
		return 0, false, err
	}
	if b.Included != nil {
		return *b.Included, true, nil
	}
	return s.planNumbersKnown(ctx, org)
}

type notCovered struct {
	Since   time.Time
	HowMany int
	Told    int
}

func (s *server) notCoveredOf(ctx context.Context, org string) (*notCovered, error) {
	var c notCovered
	err := s.st.db.QueryRow(ctx, `SELECT since, how_many, told FROM numbers_not_covered WHERE org_id = $1`, org).Scan(&c.Since, &c.HowMany, &c.Told)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

// tellOnce tells the owner about a step of numbers_not_covered, once, whichever container gets there first.
func (s *server) tellOnce(ctx context.Context, org string, step int, words string) error {
	tag, err := s.st.db.Exec(ctx, `UPDATE numbers_not_covered SET told = $2 WHERE org_id = $1 AND told < $2`, org, step)
	if err == nil && tag.RowsAffected() > 0 {
		log.Printf("INFO phone numbers of %s not covered: step %d", org, step)
		s.tellOwners(ctx, org, words)
	}
	return err
}

func numberCount(n int) string {
	if n == 1 {
		return "1 phone number"
	}
	return strconv.Itoa(n) + " phone numbers"
}

// stepNumbers brings an agency's numbers in line with what covers them now. Said again it changes nothing.
func (s *server) stepNumbers(ctx context.Context, org string) error {
	included, known, err := s.includedKnown(ctx, org)
	if err != nil || !known {
		return err
	}
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return err
	}
	if o := paid.Order; o != nil && (o.State == "paid" || o.State == "choosing" || o.State == "refunding") {
		return nil // settleNumbers has it, and comes back here
	}
	has, err := s.agencyHas(ctx, org)
	if err != nil {
		return err
	}
	if has.Order != nil && has.Order.State == "buying" {
		return nil
	}
	if paid.Status == "active" && paid.PeriodEnd != nil {
		next := payNextMonth(has.Numbers, included, paid.Places, *paid.PeriodEnd)
		now := paid.Places
		if paid.NextPlaces != nil {
			now = *paid.NextPlaces
		}
		if next != now {
			if err := s.billingNumbers(ctx, http.MethodPut, "/v1/orgs/"+url.PathEscape(org)+"/numbers/next", map[string]any{"places": next}, &struct{}{}); err != nil {
				return err
			}
			log.Printf("INFO phone numbers of %s: pays for %d from the next month on, not %d", org, next, now)
		}
	}

	stay := s.staying(has.Numbers)
	over := numbersToCover(stay, included+paid.Places)
	was, err := s.notCoveredOf(ctx, org)
	if err != nil {
		return err
	}
	stopped := []string{}
	for _, n := range has.Numbers {
		if n.Unpaid {
			stopped = append(stopped, n.Phone)
		}
	}
	if over == 0 {
		if err := s.setUnpaidNumbers(ctx, org, stopped, nil); err != nil {
			return err
		}
		tag, err := s.st.db.Exec(ctx, `DELETE FROM numbers_not_covered WHERE org_id = $1`, org)
		if err == nil && tag.RowsAffected() > 0 && len(stopped) > 0 {
			s.tellOwners(ctx, org, "All of your agency's phone numbers are covered. Those that were stopped are in use again.")
		}
		return err
	}
	now := s.now()
	if was == nil || over > was.HowMany {
		// More than before: these get their own days, and those stopped already stay stopped.
		if _, err := s.st.db.Exec(ctx, `INSERT INTO numbers_not_covered (org_id, since, how_many) VALUES ($1, $2, $3)
			ON CONFLICT (org_id) DO UPDATE SET since = $2, how_many = $3, told = 0 WHERE numbers_not_covered.how_many < $3`, org, now, over); err != nil {
			return err
		}
		was = &notCovered{Since: now, HowMany: over}
	} else if over < was.HowMany {
		if _, err := s.st.db.Exec(ctx, `UPDATE numbers_not_covered SET how_many = $2 WHERE org_id = $1`, org, over); err != nil {
			return err
		}
	}
	first := stopFirst(stay)
	hold := was.Since.Add(untilPaymentHold)
	if now.Before(hold) {
		keep := slices.DeleteFunc(slices.Clone(first), func(p string) bool { return !slices.Contains(stopped, p) })
		if err := s.setUnpaidNumbers(ctx, org, stopped, keep[:min(len(keep), over)]); err != nil {
			return err
		}
		words := numberCount(over) + " of your agency will stop on " + hold.UTC().Format("January 2") + ": your plan and payments no longer cover "
		if over == 1 {
			words += "it"
		} else {
			words += "them"
		}
		words += ". Pay, or give back the ones you don't need, under Phone numbers in your dashboard."
		step := 1
		if !now.Before(hold.Add(-remindBefore)) {
			step = 2
		}
		return s.tellOnce(ctx, org, step, words)
	}
	unpaid := first[:over]
	if err := s.setUnpaidNumbers(ctx, org, stopped, unpaid); err != nil {
		return err
	}
	leave := hold.Add(untilGivenUp)
	if now.Before(leave) {
		return s.tellOnce(ctx, org, 3, numberCount(over)+" of your agency stopped: no call or text goes out. Pay by "+leave.UTC().Format("January 2")+" to keep what is yours; after that it leaves your agency for good.")
	}
	for _, phone := range unpaid {
		if err := s.setNumberEnding(ctx, org, phone, "Caller Whale", false, &now); err != nil {
			return err
		}
	}
	return s.tellOnce(ctx, org, 4, numberCount(over)+" left your agency, because nothing covered it for over a month.")
}

func (s *server) setUnpaidNumbers(ctx context.Context, org string, now, want []string) error {
	now, want = slices.Clone(now), append([]string{}, want...)
	slices.Sort(now)
	sorted := slices.Sorted(slices.Values(want))
	if slices.Equal(now, sorted) {
		return nil
	}
	return s.phoneServiceDoes(ctx, http.MethodPut, "/unpaid", map[string]any{"org_id": org, "phone_numbers": want})
}

func (s *server) setNumberEnding(ctx context.Context, org, phone, who string, byAgency bool, at *time.Time) error {
	return s.phoneServiceDoes(ctx, http.MethodPut, "/"+url.PathEscape(phone)+"/ending", map[string]any{"org_id": org, "staff": who, "by_agency": byAgency, "ends_at": at})
}

func (s *server) phoneServiceDoes(ctx context.Context, method, path string, ask map[string]any) error {
	status, out, err := s.askPhoneService(ctx, method, path, ask)
	if err != nil || status == http.StatusOK {
		return err
	}
	var said struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	if _ = json.Unmarshal(out, &said); said.Error.Message == "" {
		said.Error.Code, said.Error.Message = "dialer_unavailable", "The phone service could not do that. Try again in a moment."
	}
	return &apiError{status, said.Error.Code, said.Error.Message}
}

// stepAllNumbers looks at every agency that took numbers itself.
func (s *server) stepAllNumbers(ctx context.Context) error {
	status, out, err := s.askPhoneService(ctx, http.MethodGet, "/agencies", nil)
	var list struct {
		Orgs []string `json:"orgs"`
	}
	if err != nil || status != http.StatusOK || json.Unmarshal(out, &list) != nil {
		return errors.Join(errors.New("the phone service did not say which agencies took numbers"), err)
	}
	for _, org := range list.Orgs {
		if err := s.stepNumbers(ctx, org); err != nil {
			log.Printf("WARN phone numbers of %s, tried again by itself: %v", org, err)
		}
	}
	return ctx.Err()
}

// ---- what the owner asks ----

func (s *server) ownsNumbers(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return forbidden("Only the agency's owner pays for numbers or gives them back.")
	}
	return nil
}

func (s *server) giveBackPhoneNumber(q *req) error {
	if err := s.ownsNumbers(q); err != nil {
		return err
	}
	var ask struct {
		On bool `json:"on"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	ctx, org, phone := q.r.Context(), q.sc.orgID, q.r.PathValue("phone")
	var at *time.Time
	if ask.On {
		if err := s.freshCode(q); err != nil {
			return err
		}
		has, err := s.agencyHas(ctx, org)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(has.Numbers, func(n agencyNumber) bool { return n.Phone == phone })
		if i < 0 {
			return notFound("Your agency does not have that number.")
		}
		paid, err := s.paidNumbersOf(ctx, org, 1)
		if err != nil {
			return err
		}
		ends := s.numberEnds(ctx, org, has.Numbers, i, paid)
		at = &ends
	}
	if err := s.setNumberEnding(ctx, org, phone, label(q.c), true, at); err != nil {
		return err
	}
	if err := s.stepNumbers(ctx, org); err != nil {
		log.Printf("WARN phone numbers of %s, tried again by itself: %v", org, err)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"phone_number": phone, "ends_at": at})
	return nil
}

// numberEnds is when a number given back now leaves. While the agency pays for numbers, with the month it paid; one it took during this
// month stays through a full one. Otherwise with the plan's month, so that its free place does not open the same day: a new number costs
// Caller Whale more than a month of an old one.
func (s *server) numberEnds(ctx context.Context, org string, has []agencyNumber, i int, paid paidNumbers) time.Time {
	now := s.now()
	ending := 0
	for j, n := range has {
		if j != i && n.EndsAt != nil {
			ending++
		}
	}
	if paid.Status == "active" && paid.PeriodStart != nil && paid.PeriodEnd != nil && paid.PeriodEnd.After(now) && ending < paid.Places {
		if has[i].ByAgency && has[i].Since.After(paid.PeriodStart.Add(48*time.Hour)) {
			return paid.PeriodEnd.AddDate(0, 0, 31)
		}
		return *paid.PeriodEnd
	}
	last := now.AddDate(0, 0, 30)
	var plan struct {
		PeriodEnd *time.Time `json:"period_end"`
	}
	if err := s.billingNumbers(ctx, http.MethodGet, "/v1/orgs/"+url.PathEscape(org)+"/standing", nil, &plan); err == nil && plan.PeriodEnd != nil && plan.PeriodEnd.After(now) && plan.PeriodEnd.Before(last) {
		return *plan.PeriodEnd
	}
	return last
}

func (s *server) payToKeepNumbers(q *req) error {
	if err := s.ownsNumbers(q); err != nil {
		return err
	}
	if err := s.freshCode(q); err != nil {
		return err
	}
	var ask struct {
		AmountMinor int64 `json:"amount_minor"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	ctx, org := q.r.Context(), q.sc.orgID
	included, known, err := s.includedKnown(ctx, org)
	if err != nil {
		return err
	}
	paid, err := s.paidNumbersOf(ctx, org, 1)
	if err != nil {
		return err
	}
	has, err := s.agencyHas(ctx, org)
	if err != nil {
		return err
	}
	over := min(numbersToCover(s.staying(has.Numbers), included+paid.Places), 10)
	if !known || over == 0 {
		return conflictErr("All of your agency's numbers are covered. There is nothing to pay.")
	}
	if has.Order != nil && (has.Order.State == "reserved" || has.Order.State == "buying") {
		return conflictErr("Finish the numbers you hold first, or let them go.")
	}
	if paid.Places+over > mostExtra {
		return conflictErr("An agency can pay for up to " + strconv.Itoa(mostExtra) + " more numbers. Write to us under Support for more.")
	}
	id := newUUIDString()
	if o := paid.Order; o != nil && o.State == "awaiting_payment" && o.Quantity == over && o.Target == len(has.Numbers) {
		id = o.ID // the page is open already
	}
	return s.openPayment(q, id, over, len(has.Numbers), ask.AmountMinor, s.now().Add(30*time.Minute))
}

func (s *server) numberPaymentPage(q *req) error {
	if err := s.ownsNumbers(q); err != nil {
		return err
	}
	if err := s.freshCode(q); err != nil {
		return err
	}
	var page struct {
		URL string `json:"url"`
	}
	if err := s.billingNumbers(q.r.Context(), http.MethodPost, "/v1/orgs/"+url.PathEscape(q.sc.orgID)+"/numbers/page", nil, &page); err != nil {
		return err
	}
	if !strings.HasPrefix(page.URL, "https://") {
		return &apiError{http.StatusServiceUnavailable, "billing_unavailable", "Paying is not available right now. Try again in a minute."}
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"url": page.URL})
	return nil
}
