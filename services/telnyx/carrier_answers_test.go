package telnyx

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// deaf passes each request on and loses Telnyx's answer to those named, as a timeout does. It counts what was asked.
type deaf struct {
	registrar
	mu    sync.Mutex
	lose  map[string]bool
	asked map[string]int
	late  bool // what was made does not show in Telnyx's lists yet
	taken bool // Telnyx refuses another brand or campaign, as it does for an EIN it has: the one it made shows from then on
	slow  bool // a number taken off its campaign is still on it for now
}

var errNoAnswer = errors.New("telnyx: context deadline exceeded")

func (d *deaf) hears(what string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.asked[what]++
	return !d.lose[what]
}

func (d *deaf) refuses() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.taken {
		d.late = false
	}
	return d.taken
}

func (d *deaf) newestBrands(ctx context.Context, entity string) ([]map[string]any, error) {
	if d.late {
		return nil, nil
	}
	return d.registrar.newestBrands(ctx, entity)
}

func (d *deaf) campaignsOf(ctx context.Context, brand string) ([]map[string]any, error) {
	if d.late {
		return nil, nil
	}
	return d.registrar.campaignsOf(ctx, brand)
}

func (d *deaf) releaseNumber(ctx context.Context, phone string) (string, error) {
	switch {
	case !d.hears("release"):
		return "", errNoAnswer
	case d.slow:
		return "PENDING_UNASSIGNMENT", nil
	}
	return d.registrar.releaseNumber(ctx, phone)
}

func (d *deaf) createBrand(ctx context.Context, body map[string]any) (map[string]any, error) {
	if d.refuses() {
		return nil, &refusal{400, "POST /10dlc/brand", "EIN already registered"}
	}
	out, err := d.registrar.createBrand(ctx, body)
	if !d.hears("brand") {
		return nil, errNoAnswer
	}
	return out, err
}

func (d *deaf) createCampaign(ctx context.Context, body map[string]any) (map[string]any, error) {
	if d.refuses() {
		return nil, &refusal{400, "POST /10dlc/campaignBuilder", "one active campaign"}
	}
	out, err := d.registrar.createCampaign(ctx, body)
	if !d.hears("campaign") {
		return nil, errNoAnswer
	}
	return out, err
}

func (d *deaf) confirmCode(ctx context.Context, brand, code string) error {
	err := d.registrar.confirmCode(ctx, brand, code)
	if !d.hears("code") {
		return errNoAnswer
	}
	return err
}

func (d *deaf) endCampaign(ctx context.Context, id string) error {
	err := d.registrar.endCampaign(ctx, id)
	if !d.hears("end") {
		return errNoAnswer
	}
	return err
}

func (d *deaf) assignNumber(ctx context.Context, phone, campaign string) (string, string, error) {
	on, status, err := d.registrar.assignNumber(ctx, phone, campaign)
	if !d.hears("number") {
		return "", "", errNoAnswer
	}
	return on, status, err
}

func loseAnswers(e *env, what ...string) *deaf {
	d := &deaf{registrar: e.s.reg, lose: map[string]bool{}, asked: map[string]int{}}
	for _, w := range what {
		d.lose[w] = true
	}
	e.s.reg = d
	return d
}

func (d *deaf) hear(what string) { d.mu.Lock(); d.lose[what] = false; d.mu.Unlock() }

func (e *env) carrierState() string {
	e.t.Helper()
	status, out := e.call("GET", "/api/v1/carrier", nil)
	if status != 200 {
		e.t.Fatalf("the registration: %d %v", status, out)
	}
	return out["state"].(string)
}

func (e *env) check() {
	e.t.Helper()
	if err := e.s.advanceRegistration(context.Background(), e.org); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) simCounts() (brands, campaigns int) {
	e.sim.mu.Lock()
	defer e.sim.mu.Unlock()
	return len(e.sim.brands), len(e.sim.campaigns)
}

// Each brand and campaign costs a fee: when Telnyx's answer is lost, the one it made is taken up and none is made twice.
func TestALostAnswerNeverPaysTwice(t *testing.T) {
	for _, business := range []map[string]any{person(), company()} {
		t.Run(business["entity_type"].(string), func(t *testing.T) {
			e := newEnv(t)
			asOwner(e)
			d := loseAnswers(e, "brand", "campaign", "code")
			submit := func() (int, map[string]any) {
				return e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": business})
			}
			if status, out := submit(); status != 503 || e.carrierState() != "not_submitted" {
				t.Fatalf("no answer to the brand: %d %v", status, out)
			}
			d.hear("brand")
			if status, out := submit(); status != 200 {
				t.Fatalf("submitted again: %d %v", status, out)
			}
			if business["entity_type"] == individual {
				// The right code was taken, and its answer lost: the brand says so, and the campaign follows at once.
				if status, out := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": practiceCode}); status != 200 || out["state"] != "campaign_pending" {
					t.Fatalf("no answer to the code: %d %v", status, out)
				}
			}
			if e.carrierState() != "campaign_pending" {
				t.Fatalf("no answer to the campaign: %s", e.carrierState())
			}
			if err := e.s.advanceRegistration(t.Context(), e.org); err != nil {
				t.Fatal(err)
			}
			e.check()
			if brands, campaigns := e.simCounts(); e.carrierState() != "approved" || brands != 1 || campaigns != 1 || d.asked["brand"] != 1 || d.asked["campaign"] != 1 {
				t.Fatalf("%s with %d brands and %d campaigns: %v", e.carrierState(), brands, campaigns, d.asked)
			}
		})
	}
}

// What a lost request made can take a while to show at Telnyx. Until then nothing more is asked for, and a refusal, which may be about
// that very one, makes us look again.
func TestALateAnswerNeverPaysTwice(t *testing.T) {
	submit := func(e *env) (int, map[string]any) {
		return e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	}
	t.Run("a brand that Telnyx then refuses to make again", func(t *testing.T) {
		e := newEnv(t)
		asOwner(e)
		d := loseAnswers(e, "brand")
		d.late = true
		submit(e)
		d.hear("brand")
		if status, _ := submit(e); status != 503 || d.asked["brand"] != 1 {
			t.Fatalf("at once: %d, asked for %d", status, d.asked["brand"])
		}
		e.advance(3 * time.Minute)
		d.taken = true
		if status, out := submit(e); status != 200 || out["state"] == "not_submitted" {
			t.Fatalf("refused as a double: %d %v", status, out)
		}
		if brands, _ := e.simCounts(); brands != 1 {
			t.Fatalf("%d brands", brands)
		}
	})
	t.Run("a brand whose double fails later", func(t *testing.T) {
		e := newEnv(t)
		asOwner(e)
		d := loseAnswers(e, "brand")
		d.late = true
		submit(e)
		d.hear("brand")
		first := ""
		e.sim.mu.Lock()
		for id := range e.sim.brands {
			first = id
		}
		e.sim.mu.Unlock()
		e.advance(3 * time.Minute)
		if status, out := submit(e); status != 200 {
			t.Fatalf("the second: %d %v", status, out)
		}
		e.s.st.db.Exec(t.Context(), `UPDATE carrier_registrations SET brand_status = 'REGISTRATION_FAILED', brand_identity = 'UNVERIFIED', brand_failure = 'EIN already registered', campaign_id = NULL, campaign_status = ''`)
		d.late = false
		if status, out := submit(e); status != 200 {
			t.Fatalf("after its refusal: %d %v", status, out)
		}
		if r, _ := e.s.loadRegistration(t.Context(), e.org); *r.BrandID != first || d.asked["brand"] != 2 || r.askedAt != nil {
			t.Fatalf("on %s, not %s; asked for %d", *r.BrandID, first, d.asked["brand"])
		}
	})
	t.Run("a campaign", func(t *testing.T) {
		e := newEnv(t)
		asOwner(e)
		d := loseAnswers(e, "campaign")
		d.late = true
		submit(e)
		d.hear("campaign")
		for range 3 {
			e.check()
		}
		if e.carrierState() != "campaign_pending" || d.asked["campaign"] != 1 {
			t.Fatalf("%s, asked for %d", e.carrierState(), d.asked["campaign"])
		}
		e.advance(11 * time.Minute)
		d.taken = true
		e.check()
		e.check()
		if _, campaigns := e.simCounts(); e.carrierState() != "approved" || campaigns != 1 {
			t.Fatalf("%s with %d campaigns", e.carrierState(), campaigns)
		}
	})
}

// A company that registers as an individual instead and later as the same company gets its first brand back: its EIN takes no other.
func TestACompanyComesBackToItsBrand(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	d := loseAnswers(e)
	unmatched := company()
	unmatched["display_name"] = "Unmatched Homes"
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": unmatched})
	first, _ := e.s.loadRegistration(t.Context(), e.org)
	e.s.st.db.Exec(t.Context(), `UPDATE carrier_registrations SET submitted_at = now() - interval '1 hour'`)
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()}); status != 200 || out["state"] != "code_needed" {
		t.Fatalf("as an individual: %d %v", status, out)
	}
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()}); status != 200 || out["state"] != "campaign_pending" {
		t.Fatalf("the company again: %d %v", status, out)
	}
	if r, _ := e.s.loadRegistration(t.Context(), e.org); *r.BrandID != *first.BrandID || d.asked["brand"] != 2 {
		t.Fatalf("on %s, not %s; asked for %d", *r.BrandID, *first.BrandID, d.asked["brand"])
	}
	// Another EIN is another company.
	other := company()
	other["ein"] = "98-7654321"
	e.s.st.db.Exec(t.Context(), `UPDATE carrier_registrations SET brand_status = 'REGISTRATION_FAILED', brand_identity = 'UNVERIFIED', campaign_id = NULL, campaign_status = ''`)
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": other}); status != 200 || d.asked["brand"] != 3 {
		t.Fatalf("another company: %d %v, asked for %d", status, out, d.asked["brand"])
	}
}

// Only the brand our own request made is taken up: not one from another time, another business or another agency here.
func TestNobodyElsesBrandIsTakenUp(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	ctx := t.Context()
	add := func(b simBrand) {
		e.sim.mu.Lock()
		if e.sim.brands == nil {
			e.sim.brands = map[string]*simBrand{}
		}
		e.sim.brands["B"+newUUID()[:6]] = &b
		e.sim.mu.Unlock()
	}
	add(simBrand{name: "Hill Homes", entity: "PRIVATE_PROFIT", ein: "123456789", made: e.now().Add(-time.Hour)})
	add(simBrand{name: "Hill Homes", entity: "PRIVATE_PROFIT", ein: "987654321", made: e.now()})
	taken := simBrand{name: "Hill Homes", entity: "PRIVATE_PROFIT", ein: "123456789", made: e.now()}
	e.sim.mu.Lock()
	e.sim.brands["BTAKEN"] = &taken
	e.sim.mu.Unlock()
	e.s.st.db.Exec(ctx, `INSERT INTO carrier_registrations (org_id, brand_id) VALUES ($1, 'BTAKEN')`, newUUID())
	r := &registration{Business: business{EntityType: "PRIVATE_PROFIT", EIN: "12-3456789"}, askedAt: ptr(e.now())}
	if b, err := e.s.lostBrand(ctx, r); err != nil || b != nil {
		t.Fatalf("took up %v (%v)", b, err)
	}
	add(simBrand{name: "Hill Homes", entity: "PRIVATE_PROFIT", ein: "123456789", made: e.now().Add(3 * time.Second)})
	if b, err := e.s.lostBrand(ctx, r); err != nil || b == nil {
		t.Fatalf("our own was not found (%v)", err)
	}
	// An individual's brand that is already confirmed is never handed to someone who did not enter its code.
	add(simBrand{name: "Sam", entity: individual, mobile: "+15125550177", made: e.now(), right: true})
	r = &registration{Business: business{EntityType: individual, Phone: "512-555-0177"}, askedAt: ptr(e.now())}
	if b, err := e.s.lostBrand(ctx, r); err != nil || b != nil {
		t.Fatalf("took up a confirmed individual: %v (%v)", b, err)
	}
}

// A campaign that was turned down is ended before the next one: an individual may have only one, and each is paid for.
func TestATurnedDownCampaignMakesRoomForTheNext(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	d := loseAnswers(e)
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()})
	e.call("POST", "/api/v1/carrier/code", map[string]any{"code": practiceCode})
	refuse := func() string {
		r, err := e.s.loadRegistration(t.Context(), e.org)
		if err != nil || r.CampaignID == nil {
			t.Fatalf("no campaign: %v", err)
		}
		e.sim.mu.Lock()
		e.sim.campaignSaid = map[string]string{*r.CampaignID: "MNO_REJECTED"}
		e.sim.mu.Unlock()
		e.check()
		return *r.CampaignID
	}
	refuse()
	words := map[string]any{"campaign": map[string]any{"description": "Replies to people who asked about selling their home."}}
	if e.carrierState() != "campaign_failed" {
		t.Fatal(e.carrierState())
	}
	d.lose["end"] = true
	if status, _ := e.call("POST", "/api/v1/carrier/submit", words); status != 503 || e.carrierState() != "campaign_failed" {
		t.Fatalf("the old one's end is not known: %d", status)
	}
	d.hear("end")
	if status, out := e.call("POST", "/api/v1/carrier/submit", words); status != 200 || out["state"] != "campaign_pending" {
		t.Fatalf("submitted again: %d %v", status, out)
	}
	if _, campaigns := e.simCounts(); campaigns != 1 {
		t.Fatalf("%d campaigns", campaigns)
	}
	// One that was refused before its answer reached us does not stand in the way either.
	refused := refuse()
	e.s.st.db.Exec(t.Context(), `UPDATE carrier_registrations SET campaign_id = NULL, campaign_status = ''`)
	e.check()
	e.check()
	if r, _ := e.s.loadRegistration(t.Context(), e.org); r.state() != "approved" || *r.CampaignID == refused {
		t.Fatalf("%s on %v", r.state(), *r.CampaignID)
	}
}

// The carriers allow one brand per EIN: a company they could not match is corrected and checked again, never registered twice.
func TestACompanyIsCorrectedNotRegisteredAgain(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	ctx := t.Context()
	d := loseAnswers(e)
	unmatched := company()
	unmatched["display_name"] = "Unmatched Homes"
	if _, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": unmatched}); out["state"] != "brand_pending" {
		t.Fatalf("just submitted: %v", out)
	}
	e.s.st.db.Exec(ctx, `UPDATE carrier_registrations SET submitted_at = now() - interval '1 hour'`)
	if e.carrierState() != "brand_failed" {
		t.Fatal(e.carrierState())
	}
	before, _ := e.s.loadRegistration(ctx, e.org)
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()}); status != 200 || out["state"] != "campaign_pending" {
		t.Fatalf("corrected: %d %v", status, out)
	}
	after, _ := e.s.loadRegistration(ctx, e.org)
	if *before.BrandID != *after.BrandID || d.asked["brand"] != 1 || after.Business.DisplayName != "Hill Homes" {
		t.Fatalf("brand %s then %s, asked for %d", *before.BrandID, *after.BrandID, d.asked["brand"])
	}
}

// An individual who corrects their name with the same mobile keeps their brand (the carriers allow three per mobile).
func TestAnIndividualIsCorrectedNotRegisteredAgain(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	d := loseAnswers(e)
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()})
	corrected := person()
	corrected["display_name"] = "Hill and Daughter"
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": corrected}); status != 200 || out["state"] != "code_needed" {
		t.Fatalf("corrected: %d %v", status, out)
	}
	r, _ := e.s.loadRegistration(t.Context(), e.org)
	if d.asked["brand"] != 1 || r.Business.DisplayName != "Hill and Daughter" || r.code.sends != 1 {
		t.Fatalf("%d brands, %q, %d codes", d.asked["brand"], r.Business.DisplayName, r.code.sends)
	}
	// The brand is gone at the carriers (a practice service that restarted): the same details register a new one.
	e.sim.mu.Lock()
	e.sim.brands = nil
	e.sim.mu.Unlock()
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": corrected}); status != 200 || out["state"] != "code_needed" || d.asked["brand"] != 2 {
		t.Fatalf("after the brand was lost: %d %v", status, out)
	}
}

func approvedPerson(t *testing.T) (*env, string) {
	t.Helper()
	e := newEnv(t)
	asOwner(e)
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()})
	e.call("POST", "/api/v1/carrier/code", map[string]any{"code": practiceCode})
	e.check()
	campaign, status := e.numberOn(e.number)
	if e.carrierState() != "approved" || status != "ASSIGNED" {
		t.Fatalf("%s, the number %q", e.carrierState(), status)
	}
	return e, campaign
}

// An individual has one place on the campaign: a number whose texts are turned off frees it for another, also while a company is checked.
func TestAnIndividualSwitchesNumbers(t *testing.T) {
	e, campaign := approvedPerson(t)
	put := func(phone string, texts bool) {
		t.Helper()
		if status, out := e.giveNumber(phone, map[string]any{"user_id": e.user, "texts": texts}); status != 200 {
			t.Fatalf("%s: %d %v", phone, status, out)
		}
	}
	second := "+15125550222"
	put(second, true)
	if on, _ := e.numberOn(second); on != "" {
		t.Fatal("two numbers on an individual's campaign")
	}
	put(e.number, false)
	if on, status := e.numberOn(second); on != campaign || status != "ASSIGNED" {
		t.Fatalf("the second number: %q %q", on, status)
	}
	if on, status := e.numberOn(e.number); on != "" || status != "" {
		t.Fatalf("the first number: %q %q", on, status)
	}
	// Moving to a company the carriers cannot match keeps the old campaign, and the numbers can still be switched on it.
	unmatched := company()
	unmatched["display_name"] = "Unmatched Homes"
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": unmatched})
	put(e.number, true)
	put(second, false)
	if on, status := e.numberOn(e.number); on != campaign || status != "ASSIGNED" {
		t.Fatalf("while the company is checked: %q %q", on, status)
	}
	// The company is approved: the number whose texts are off does not keep the old campaign.
	e.s.st.db.Exec(t.Context(), `UPDATE carrier_registrations SET submitted_at = now() - interval '1 hour'`)
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()}); status != 200 {
		t.Fatalf("the company: %d %v", status, out)
	}
	e.check()
	if _, out := e.call("GET", "/api/v1/carrier", nil); out["state"] != "approved" || out["moving"] != false {
		t.Fatalf("moved: %v", out)
	}
	if _, campaigns := e.simCounts(); campaigns != 1 {
		t.Fatalf("%d campaigns", campaigns)
	}
}

// While the first number is still leaving the campaign, the second is not sent only to be refused; once it has left, it goes on at once.
func TestTheNextNumberWaitsForThePlace(t *testing.T) {
	second := "+15125550222"
	for _, how := range []string{"no answer", "leaving"} {
		t.Run(how, func(t *testing.T) {
			e, campaign := approvedPerson(t)
			d := loseAnswers(e)
			e.giveNumber(second, map[string]any{"user_id": e.user, "texts": true})
			d.lose["release"], d.slow = how == "no answer", how == "leaving"
			asked := d.asked["number"]
			e.giveNumber(e.number, map[string]any{"user_id": e.user, "texts": false})
			e.s.advanceAll(t.Context())
			if on, status := e.numberOn(second); on != "" || status != "" || d.asked["number"] != asked {
				t.Fatalf("the second number: %q %q, sent %d times", on, status, d.asked["number"]-asked)
			}
			if on, _ := e.numberOn(e.number); on != campaign {
				t.Fatalf("the first number counts as off: %q", on)
			}
			d.hear("release")
			d.slow = false
			e.s.advanceAll(t.Context())
			if on, status := e.numberOn(second); on != campaign || status != "ASSIGNED" {
				t.Fatalf("once it has left: %q %q", on, status)
			}
		})
	}
	t.Run("told by the carriers", func(t *testing.T) {
		e, campaign := approvedPerson(t)
		e.giveNumber(second, map[string]any{"user_id": e.user, "texts": true})
		tell := func(status string) {
			if err := e.s.registrationEvent(t.Context(), event{EventType: "10dlc.phone_number.update", Payload: map[string]any{"campaignId": campaign, "phoneNumber": e.number, "type": "DELETION", "status": status}}); err != nil {
				t.Fatal(err)
			}
		}
		// Telnyx said it was off, and then that it was not.
		e.s.st.db.Exec(t.Context(), `UPDATE numbers SET texts = false, campaign_id = '', campaign_status = '' WHERE phone_number = $1`, e.number)
		tell("failed")
		if on, status := e.numberOn(e.number); on != campaign || status != leaving {
			t.Fatalf("still on it: %q %q", on, status)
		}
		// The second was refused meanwhile; the place is free now.
		e.s.st.db.Exec(t.Context(), `UPDATE numbers SET campaign_status = 'FAILED', campaign_refused_at = now() WHERE phone_number = $1`, second)
		e.s.st.db.Exec(t.Context(), `UPDATE numbers SET campaign_id = '', campaign_status = '' WHERE phone_number = $1`, e.number)
		e.sim.mu.Lock()
		delete(e.sim.onCampaign, e.number)
		e.sim.mu.Unlock()
		tell("success")
		if on, status := e.numberOn(second); on != campaign || status != "ASSIGNED" {
			t.Fatalf("the second number: %q %q", on, status)
		}
	})
}

// A number found on another campaign was not refused: it is moved at once.
func TestANumberOnAnotherCampaignIsMoved(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	second := "+15125550222"
	e.giveNumber(second, map[string]any{"user_id": e.user, "texts": true})
	e.s.st.db.Exec(t.Context(), `UPDATE numbers SET campaign_id = 'COLD', campaign_status = 'PENDING' WHERE phone_number = $1`, e.number)
	e.sim.mu.Lock()
	e.sim.onCampaign = map[string]string{e.number: "COLD", second: "COLD"}
	e.sim.mu.Unlock()
	d := loseAnswers(e)
	d.registrar = onlyMoves{d.registrar}
	e.check()
	r, _ := e.s.loadRegistration(t.Context(), e.org)
	for _, phone := range []string{e.number, second} {
		if on, status := e.numberOn(phone); on != *r.CampaignID || status != "ASSIGNED" {
			t.Fatalf("%s: %q %q", phone, on, status)
		}
	}
}

// onlyMoves refuses to put a number on a campaign while it is on another, as Telnyx does.
type onlyMoves struct{ registrar }

func (o onlyMoves) assignNumber(ctx context.Context, phone, campaign string) (string, string, error) {
	if on, _, err := o.getNumber(ctx, phone); err == nil && on != campaign {
		return "", "", &refusal{400, "POST /10dlc/phone_number_campaigns", "already assigned"}
	}
	return o.registrar.assignNumber(ctx, phone, campaign)
}

// A number the carriers never take does not keep the campaign the agency moved from.
func TestATollFreeNumberDoesNotKeepTheOldCampaign(t *testing.T) {
	e, _ := approvedPerson(t)
	tollFree := "+18335550111"
	e.sim.numberSaid = map[string]string{tollFree: "FAILED_ASSIGNMENT"}
	e.giveNumber(tollFree, map[string]any{"user_id": e.user, "texts": true})
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	e.check()
	if _, out := e.call("GET", "/api/v1/carrier", nil); out["state"] != "approved" || out["moving"] != false {
		t.Fatalf("%v, moving %v", out["state"], out["moving"])
	}
	if _, campaigns := e.simCounts(); campaigns != 1 {
		t.Fatalf("%d campaigns", campaigns)
	}
}

// When the new campaign takes none of the numbers, the old one goes on carrying the texts.
func TestTheOldCampaignStaysWhileNoNumberMoves(t *testing.T) {
	e, _ := approvedPerson(t)
	e.sim.numberSaid = map[string]string{e.number: "FAILED_ASSIGNMENT"}
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	e.check()
	if _, campaigns := e.simCounts(); campaigns != 2 {
		t.Fatalf("%d campaigns", campaigns)
	}
}

// Telnyx pauses a campaign no number uses, and a number wakes it: another is not paid for.
func TestAnUnusedCampaignWaitsForANumber(t *testing.T) {
	e, campaign := approvedPerson(t)
	d := loseAnswers(e)
	e.giveNumber(e.number, map[string]any{"user_id": e.user, "texts": false})
	e.sim.mu.Lock()
	e.sim.campaignSaid = map[string]string{campaign: campaignSuspended}
	e.sim.mu.Unlock()
	e.check()
	_, out := e.call("GET", "/api/v1/carrier", nil)
	if out["state"] != "campaign_failed" || out["registration"].(map[string]any)["campaign_failure"] != unusedCampaign {
		t.Fatalf("paused: %v", out)
	}
	words := map[string]any{"campaign": map[string]any{"description": "Replies to people who asked about selling their home."}}
	if status, _ := e.call("POST", "/api/v1/carrier/submit", words); status != 409 || d.asked["campaign"] != 0 || d.asked["end"] != 0 {
		t.Fatalf("submitted again: %d", status)
	}
	e.giveNumber(e.number, map[string]any{"user_id": e.user, "texts": true})
	if on, _ := e.numberOn(e.number); on != campaign {
		t.Fatalf("the number that wakes it is on %q", on)
	}
}

// A text written for later goes from a number that still texts, not from one taken off the campaign since.
func TestAScheduledTextLeavesFromANumberThatTexts(t *testing.T) {
	e, _ := approvedPerson(t)
	lead := e.addLead("+15125554444")
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125554444", "to": e.number, "text": "Can we talk tomorrow?"})
	e.sim.drain()
	second := "+15125550222"
	e.giveNumber(second, map[string]any{"user_id": e.user, "texts": true})
	later := e.now().Add(2 * time.Hour)
	status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "See you tomorrow", "send_at": later.Format(time.RFC3339)})
	if status/100 != 2 {
		t.Fatalf("written for later: %d %v", status, out)
	}
	e.giveNumber(e.number, map[string]any{"user_id": e.user, "texts": false})
	e.advance(24 * time.Hour)
	if err := e.s.sendDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	var from, state string
	e.s.st.db.QueryRow(t.Context(), `SELECT from_number, status FROM sms_messages WHERE lead_id = $1 AND direction = 'outgoing'`, lead).Scan(&from, &state)
	if from != second || state == "cancelled" || state == "scheduled" {
		t.Fatalf("from %q, %s", from, state)
	}
}

// A number the carriers refuse is not sent again and again, and an individual's other number takes the place.
func TestARefusedNumberLetsTheNextOneIn(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	d := loseAnswers(e)
	second := "+15125550222"
	e.giveNumber(second, map[string]any{"user_id": e.user})
	e.s.st.db.Exec(t.Context(), `UPDATE numbers SET is_default = phone_number = $1`, e.number)
	e.sim.numberSaid = map[string]string{e.number: "FAILED_ASSIGNMENT"}
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	e.check()
	if _, status := e.numberOn(e.number); status != "FAILED" {
		t.Fatalf("the refused number: %q", status)
	}
	if on, status := e.numberOn(second); on == "" || status != "ASSIGNED" {
		t.Fatalf("the other number: %q %q", on, status)
	}
	asked := d.asked["number"]
	for range 3 {
		e.check()
	}
	e.s.advanceAll(t.Context())
	if d.asked["number"] != asked {
		t.Fatalf("sent %d times more", d.asked["number"]-asked)
	}
	// A later failure is looked up, not answered by sending the number again.
	campaign, _ := e.numberOn(second)
	e.sim.numberSaid[second] = "FAILED_ASSIGNMENT"
	if err := e.s.registrationEvent(t.Context(), event{EventType: "10dlc.phone_number.update", Payload: map[string]any{"campaignId": campaign, "phoneNumber": second, "type": "ASSIGNMENT", "status": "failed"}}); err != nil {
		t.Fatal(err)
	}
	if _, status := e.numberOn(second); status != "FAILED" || d.asked["number"] != asked {
		t.Fatalf("%q after %d more", status, d.asked["number"]-asked)
	}
	// Hours later, or when someone changes the number, it is tried again.
	delete(e.sim.numberSaid, second)
	e.s.st.db.Exec(t.Context(), `UPDATE numbers SET campaign_refused_at = now() - interval '7 hours' WHERE phone_number = $1`, second)
	e.s.advanceAll(t.Context())
	if _, status := e.numberOn(second); status != "ASSIGNED" {
		t.Fatalf("tried again: %q", status)
	}
}

// The individual's campaign is ended only once the number has really moved.
func TestTheOldCampaignWaitsForTheMove(t *testing.T) {
	e, old := approvedPerson(t)
	e.sim.numberSaid = map[string]string{e.number: "PENDING_ASSIGNMENT"}
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	e.check()
	_, out := e.call("GET", "/api/v1/carrier", nil)
	if _, status := e.numberOn(e.number); out["state"] != "approved" || out["moving"] != true || status != "PENDING" {
		t.Fatalf("%v, moving %v, the number %q", out["state"], out["moving"], status)
	}
	if _, campaigns := e.simCounts(); campaigns != 2 {
		t.Fatalf("the old campaign %s was ended early", old)
	}
	e.sim.numberSaid = nil
	e.s.advanceAll(t.Context())
	if _, out = e.call("GET", "/api/v1/carrier", nil); out["moving"] != false {
		t.Fatal("still moving after the number moved")
	}
	if _, campaigns := e.simCounts(); campaigns != 1 {
		t.Fatalf("%d campaigns", campaigns)
	}
}

// The carriers can suspend a campaign after approving it: texts stop, and the owner sees it. Lifting it opens them again.
func TestASuspendedCampaignStopsTexts(t *testing.T) {
	e, campaign := approvedPerson(t)
	tell := func(says string) map[string]any {
		t.Helper()
		e.sim.mu.Lock()
		e.sim.campaignSaid = map[string]string{campaign: says}
		e.sim.mu.Unlock()
		if err := e.s.registrationEvent(t.Context(), event{EventType: "10dlc.campaign.update", Payload: map[string]any{"campaignId": campaign, "type": "TELNYX_EVENT", "status": "DORMANT"}}); err != nil {
			t.Fatal(err)
		}
		_, out := e.call("GET", "/api/v1/carrier", nil)
		return out
	}
	if out := tell("MNO_PENDING"); out["may_text"] != true {
		t.Fatalf("a passing status closed texting: %v", out)
	}
	if out := tell(campaignSuspended); out["may_text"] != false || out["state"] != "campaign_failed" {
		t.Fatalf("suspended: %v", out)
	}
	if out := tell(campaignLive); out["may_text"] != true || out["state"] != "approved" {
		t.Fatalf("lifted: %v", out)
	}
	// The same for the individual's campaign while a company is checked.
	unmatched := company()
	unmatched["display_name"] = "Unmatched Homes"
	if _, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": unmatched}); out["may_text"] != true {
		t.Fatalf("moving: %v", out)
	}
	if out := tell(campaignSuspended); out["may_text"] != false || out["moving"] != false {
		t.Fatalf("the old campaign suspended: %v", out)
	}
}

// Many at once: those waiting for an agency's registration keep no connection, so whoever works on it can go on.
func TestWaitingForTheRegistrationKeepsNoConnection(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	work, unlock, err := e.s.holdRegistration(ctx, e.org)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	got := make([]error, 40)
	for i := range got {
		wg.Go(func() {
			_, done, err := e.s.holdRegistration(ctx, e.org)
			if got[i] = err; err == nil {
				done()
			}
		})
	}
	time.Sleep(300 * time.Millisecond)
	quick, cancel := context.WithTimeout(work, 2*time.Second)
	defer cancel()
	if _, err := e.s.loadRegistration(quick, e.org); err != nil {
		t.Fatalf("the one at work was starved: %v", err)
	}
	unlock()
	wg.Wait()
	if i := slices.IndexFunc(got, func(err error) bool { return err != nil }); i >= 0 {
		t.Fatalf("waiter %d: %v", i, got[i])
	}
	// The work goes on when whoever asked hangs up.
	asked, hangUp := context.WithCancel(ctx)
	work, unlock, err = e.s.holdRegistration(asked, e.org)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	hangUp()
	if work.Err() != nil {
		t.Fatal("the work stopped with the request")
	}
}

// What the owner writes for the carriers keeps to a length, to one line where it is one, and to links that are links.
func TestWhatARegistrationMayHold(t *testing.T) {
	long := strings.Repeat("x", 4001)
	for name, c := range map[string]struct {
		business, campaign map[string]any
	}{
		"a name without an end":  {business: map[string]any{"legal_name": long}},
		"a name with a new line": {business: map[string]any{"city": "Austin\r\nBcc: x"}},
		"a text without an end":  {campaign: map[string]any{"description": long}},
		"a link that runs":       {campaign: map[string]any{"privacy_link": "javascript:alert(1)"}},
		"a link with a login":    {campaign: map[string]any{"terms_link": "https://me:pass@example.com"}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			asOwner(e)
			business := company()
			for k, v := range c.business {
				business[k] = v
			}
			body := map[string]any{"business": business}
			if c.campaign != nil {
				body["campaign"] = c.campaign
			}
			if status, out := e.call("POST", "/api/v1/carrier/submit", body); status != 400 {
				t.Fatalf("it was taken: %d %v", status, out)
			}
		})
	}
}
