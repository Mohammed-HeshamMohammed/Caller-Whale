package telnyx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// asOwner makes the test's person the owner, with the carrier check on.
func asOwner(e *env) {
	e.s.cfg.carrierCheck = true
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
}

func person() map[string]any {
	return map[string]any{"entity_type": "SOLE_PROPRIETOR", "first_name": "Sam", "last_name": "Hill", "display_name": "Sam Hill Homes",
		"email": "sam@hill.test", "phone": "512-555-0177", "street": "1 Main St", "city": "Austin", "state": "tx", "postal_code": "78701"}
}

func company() map[string]any {
	return map[string]any{"entity_type": "PRIVATE_PROFIT", "legal_name": "Hill Homes LLC", "display_name": "Hill Homes", "ein": "12-3456789",
		"email": "sam@hill.test", "phone": "512-555-0177", "street": "1 Main St", "city": "Austin", "state": "TX", "postal_code": "78701"}
}

func (e *env) numberOn(phone string) (campaign, status string) {
	e.t.Helper()
	if err := e.s.st.db.QueryRow(context.Background(), `SELECT campaign_id, campaign_status FROM numbers WHERE phone_number = $1`, phone).Scan(&campaign, &status); err != nil {
		e.t.Fatal(err)
	}
	return campaign, status
}

func errorCode(out map[string]any) any {
	e, _ := out["error"].(map[string]any)
	return e["code"]
}

// An individual without an EIN registers with a code texted to their mobile and texts from one number; as a company later, texts go on
// from the old registration until the new one is approved, then every number moves and the old campaign ends.
func TestAnIndividualRegistersThenBecomesACompany(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	ctx := t.Context()
	second := "+15125550222"
	if status, out := e.call("PUT", "/api/v1/numbers/"+second, map[string]any{"user_id": e.user, "default": true}); status != 200 {
		t.Fatalf("a second number: %d %v", status, out)
	}
	lead := e.addLead("+15125554444")
	e.s.st.db.Exec(ctx, `INSERT INTO sms_consents (org_id, client_key, phone_number, source) VALUES ($1, '', '+15125554444', 'form')`, e.org)
	// The lead knows the first number, which the individual's campaign will not hold.
	e.s.st.db.Exec(ctx, `INSERT INTO sms_messages (id, org_id, direction, from_number, to_number, body, status) VALUES ($1, $2, 'incoming', '+15125554444', $3, 'Hi', 'received')`, newUUID(), e.org, e.number)

	abroad := person()
	abroad["phone"] = "+20 100 123 4567"
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": abroad}); status != 400 {
		t.Fatalf("a mobile outside the US and Canada: %d %v", status, out)
	}
	status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()})
	code, _ := out["code"].(map[string]any)
	if status != 200 || out["state"] != "code_needed" || out["may_text"] != false || out["may_call"] != true || code["sent_at"] == nil || code["to"] != "********0177" {
		t.Fatalf("submitted: %d %v", status, out)
	}
	if err := e.s.advanceRegistration(ctx, e.org); err != nil {
		t.Fatal(err)
	}
	if _, out = e.call("GET", "/api/v1/carrier", nil); out["state"] != "code_needed" {
		t.Fatalf("checked before the code: %v", out)
	}
	if status, out := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "000000"}); status != 400 || errorCode(out) != "wrong_code" {
		t.Fatalf("a wrong code: %d %v", status, out)
	}
	if status, out = e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "123 456"}); status != 200 || out["state"] != "campaign_pending" || out["code"] != nil {
		t.Fatalf("the right code: %d %v", status, out)
	}
	if err := e.s.advanceRegistration(ctx, e.org); err != nil {
		t.Fatal(err)
	}
	if _, out = e.call("GET", "/api/v1/carrier", nil); out["state"] != "approved" || out["may_text"] != true {
		t.Fatalf("approved: %v", out)
	}
	old, on := e.numberOn(second)
	if other, off := e.numberOn(e.number); on != "ASSIGNED" || old == "" || off != "" || other != "" {
		t.Fatalf("one number on the campaign: default %q %q, the other %q %q", old, on, other, off)
	}
	text := func(when, asked string) string {
		t.Helper()
		status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Hi", "from": asked})
		if status != 200 {
			t.Fatalf("a text %s: %d %v", when, status, out)
		}
		var from string
		_ = e.s.st.db.QueryRow(ctx, `SELECT from_number FROM sms_messages WHERE org_id = $1 AND direction = 'outgoing' ORDER BY created_at DESC LIMIT 1`, e.org).Scan(&from)
		return from
	}
	if from := text("as an individual", e.number); from != second {
		t.Fatalf("texted from %s, which is not on the campaign", from)
	}

	// The company is refused first: texts go on, and the details can be corrected.
	refused := company()
	refused["display_name"] = "Refused Homes"
	if status, out = e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": refused}); status != 200 || out["state"] != "brand_failed" || out["moving"] != true || out["may_text"] != true {
		t.Fatalf("a refused company: %d %v", status, out)
	}
	if from := text("while the company is refused", ""); from != second {
		t.Fatalf("texted from %s", from)
	}
	if status, out = e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()}); status != 200 || out["state"] != "campaign_pending" || out["moving"] != true || out["may_text"] != true {
		t.Fatalf("the company: %d %v", status, out)
	}
	if now, _ := e.numberOn(second); now != old {
		t.Fatal("the number moved before the company was approved")
	}
	e.s.st.db.Exec(ctx, `UPDATE carrier_registrations SET checked_at = now() - interval '1 hour'`)
	e.s.advanceAll(ctx)
	if _, out = e.call("GET", "/api/v1/carrier", nil); out["state"] != "approved" || out["moving"] != false || out["may_text"] != true {
		t.Fatalf("the company approved: %v", out)
	}
	// The words we filled in for the individual are not kept as the owner's: the company's carry its own name.
	if words := out["registration"].(map[string]any)["campaign"].(map[string]any); words["description"] != "" {
		t.Fatalf("the description kept: %v", words)
	}
	first, s1 := e.numberOn(e.number)
	next, s2 := e.numberOn(second)
	if s1 != "ASSIGNED" || s2 != "ASSIGNED" || first != next || next == old {
		t.Fatalf("both numbers on the company's campaign: %q %q, %q %q (old %q)", first, s1, next, s2, old)
	}
	e.sim.mu.Lock()
	_, left := e.sim.campaigns[old]
	e.sim.mu.Unlock()
	if left {
		t.Fatal("the individual's campaign was not ended")
	}
	if from := text("as a company", e.number); from != e.number {
		t.Fatalf("texted from %s, not the number asked for", from)
	}

	// A number added later goes on the campaign too.
	third := "+15125550333"
	e.call("PUT", "/api/v1/numbers/"+third, map[string]any{"user_id": e.user})
	if campaign, status := e.numberOn(third); campaign != next || status != "ASSIGNED" {
		t.Fatalf("a number added later: %q %q", campaign, status)
	}
}

// Codes and guesses are limited, a wrong mobile can be corrected, and only the owner confirms.
func TestTheRegistrationCodeIsLimited(t *testing.T) {
	e := newEnv(t)
	asOwner(e)
	if status, out := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "123456"}); status != 409 {
		t.Fatalf("a code before anything was submitted: %d %v", status, out)
	}
	if status, _ := e.call("PUT", "/api/v1/carrier", map[string]any{"business": person()}); status != 200 {
		t.Fatal("saving the details")
	}
	if status, out := e.call("POST", "/api/v1/carrier/submit", nil); status != 200 || out["state"] != "code_needed" {
		t.Fatalf("submitted: %d %v", status, out)
	}
	if status, out := e.call("POST", "/api/v1/carrier/code/resend", nil); status != 429 || errorCode(out) != "code_just_sent" {
		t.Fatalf("another code at once: %d %v", status, out)
	}
	for range triesPerCode {
		e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "111111"})
	}
	if status, out := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "123456"}); status != 429 || errorCode(out) != "too_many_tries" {
		t.Fatalf("after too many guesses: %d %v", status, out)
	}
	corrected := person()
	corrected["phone"] = "512-555-0188"
	status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": corrected}) // the second code
	if code, _ := out["code"].(map[string]any); status != 200 || code["to"] != "********0188" {
		t.Fatalf("a corrected mobile: %d %v", status, out)
	}
	for i := 3; i <= codesADay; i++ {
		e.advance(2 * time.Minute)
		if status, out := e.call("POST", "/api/v1/carrier/code/resend", nil); status != 200 {
			t.Fatalf("code %d: %d %v", i, status, out)
		}
	}
	e.advance(2 * time.Minute)
	if status, out := e.call("POST", "/api/v1/carrier/code/resend", nil); status != 429 || errorCode(out) != "too_many_codes" {
		t.Fatalf("one code too many: %d %v", status, out)
	}
	if status, out := e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": person()}); status != 429 || errorCode(out) != "too_many_codes" {
		t.Fatalf("submitting to get another code: %d %v", status, out)
	}
	rules := e.s.rules.(*fakeRules)
	g := rules.grants[e.user+"|"+e.org]
	g.Roles = []string{"admin"}
	rules.grants[e.user+"|"+e.org] = g
	if status, _ := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "123456"}); status != 403 {
		t.Fatalf("an admin confirmed: %d", status)
	}
	g.Roles = []string{"owner"}
	rules.grants[e.user+"|"+e.org] = g
	if status, out := e.call("POST", "/api/v1/carrier/code", map[string]any{"code": "123456"}); status != 200 || out["state"] != "campaign_pending" {
		t.Fatalf("the last code: %d %v", status, out)
	}
	e.advance(25 * time.Hour)
	if err := (textedCode{firstAt: ptr(e.now().Add(-25 * time.Hour)), sends: codesADay}).mayStart(e.now()); err != nil {
		t.Fatalf("the next day: %v", err)
	}
}

func ptr[T any](v T) *T { return &v }

// What the carriers say about a number counts only for the campaign it is on.
func TestNumberEventsFollowTheCampaign(t *testing.T) {
	for _, c := range []struct{ kind, status, want string }{
		{"ASSIGNMENT", "success", "ASSIGNED"}, {"ASSIGNMENT", "failed", "PENDING"}, {"STATUS_UPDATE", "ADDED", "ADDED"},
		{"STATUS_UPDATE", "PENDING", "PENDING"}, {"DELETION", "success", "DELETED"}, {"DELETION", "failed", ""},
	} {
		ev := event{EventType: "10dlc.phone_number.update", Payload: map[string]any{"type": c.kind, "status": c.status}}
		if got := numberStatus(ev); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.kind, c.status, got, c.want)
		}
	}
	e := newEnv(t)
	asOwner(e)
	ctx := t.Context()
	e.call("POST", "/api/v1/carrier/submit", map[string]any{"business": company()})
	if err := e.s.advanceRegistration(ctx, e.org); err != nil {
		t.Fatal(err)
	}
	campaign, _ := e.numberOn(e.number)
	tell := func(campaign, kind, status string) string {
		if err := e.s.registrationEvent(ctx, event{EventType: "10dlc.phone_number.update", Payload: map[string]any{"campaignId": campaign, "phoneNumber": e.number, "type": kind, "status": status}}); err != nil {
			t.Fatal(err)
		}
		_, now := e.numberOn(e.number)
		return now
	}
	if now := tell(campaign, "ASSIGNMENT", "success"); now != "ASSIGNED" {
		t.Fatalf("the carriers confirmed it: %q", now)
	}
	if now := tell("an-old-campaign", "DELETION", "success"); now != "ASSIGNED" {
		t.Fatalf("taken off another campaign: %q", now)
	}
}

// A company the carriers know but could not match to its EIN is a refusal the owner can correct, not a wait without end.
func TestAnUnmatchedCompanyCanBeCorrected(t *testing.T) {
	r := registration{BrandID: ptr("b"), BrandEntity: "PRIVATE_PROFIT", BrandIdentity: "UNVERIFIED", BrandStatus: "OK"}
	if r.state() != "brand_failed" {
		t.Fatal(r.state())
	}
	r.justSent = true
	if r.state() != "brand_pending" { // the check has not had time to end
		t.Fatal(r.state())
	}
	r.justSent, r.BrandStatus = false, "REGISTRATION_PENDING"
	if r.state() != "brand_pending" {
		t.Fatal(r.state())
	}
	r = registration{BrandID: ptr("b"), BrandEntity: individual, BrandIdentity: "UNVERIFIED", BrandStatus: "OK"}
	if r.state() != "code_needed" {
		t.Fatal(r.state())
	}
}

// The owner reads the carrier's own reason, whichever way it is written, and never our request.
func TestCarrierReasonsAreReadable(t *testing.T) {
	bodies := []string{`{"code":"10001","title":"Bad","detail":"The mobile number is not valid"}`, `{"errors":[{"code":"10001","title":"Bad","detail":"The mobile number is not valid"}]}`, `{"detail":[{"loc":["body"],"msg":"The mobile number is not valid","type":"x"}]}`}
	for _, body := range bodies {
		ts := newAnswer(t, http.StatusUnprocessableEntity, body)
		tx := &telnyx{base: ts, key: "k", http: http.DefaultClient}
		if got := carrierDetail(tx.sendCode(t.Context(), "b")); got != "The mobile number is not valid" {
			t.Errorf("%s: %q", body, got)
		}
	}
	for status, want := range map[int]string{http.StatusBadRequest: "they gave no reason", http.StatusBadGateway: "they did not answer", http.StatusUnauthorized: "they did not answer"} {
		tx := &telnyx{base: newAnswer(t, status, "<html>"), key: "k", http: http.DefaultClient}
		if got := carrierDetail(tx.sendCode(t.Context(), "b")); !strings.HasPrefix(got, want) {
			t.Errorf("%d: %q", status, got)
		}
	}
	// Neither a refusal nor a request that never got through puts a whole phone number in the log.
	for _, base := range []string{newAnswer(t, http.StatusBadRequest, "{}"), "http://127.0.0.1:1"} {
		tx := &telnyx{base: base, key: "k", http: http.DefaultClient}
		if _, _, err := tx.moveNumber(t.Context(), "+15125550177", "c"); err == nil || strings.Contains(err.Error(), "5550177") {
			t.Errorf("logged: %v", err)
		}
		if _, err := tx.accountNumbers(t.Context(), "+15125550177"); err == nil || strings.Contains(err.Error(), "5550177") {
			t.Errorf("logged: %v", err)
		}
	}
}

func newAnswer(t *testing.T, status int, body string) string {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(ts.Close)
	return ts.URL
}
