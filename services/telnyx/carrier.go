package telnyx

// Each agency registers its own texting brand and campaign with the US carriers (10DLC)
// through Telnyx (D268). Nobody in the agency texts until its campaign is provisioned with the carriers (D314), so one agency's
// behaviour cannot get the others blocked. Calls do not wait for it: the carriers ask for it for texts only (D431). With
// CARRIER_CHECK=off (tests and local work) the registration is not required. An individual without an EIN registers too, with one
// number, and can move to a company later (carrier_individual.go). Telnyx's 10DLC API, read 2026-11-18 and 2026-12-23:
//
//   POST /v2/10dlc/brand, GET /v2/10dlc/brand/{brandId}            brandId, identityStatus, status, failureReasons
//   POST /v2/10dlc/campaignBuilder, GET /v2/10dlc/campaign/{id}     campaignId, campaignStatus (TCR_PENDING ... MNO_PROVISIONED)
//   POST /v2/10dlc/phone_number_campaigns {phoneNumber, campaignId}; PUT .../{phoneNumber} moves it to another campaign
//   DELETE /v2/10dlc/campaign/{id} ends a campaign for good
//   Webhooks 10dlc.brand.update, 10dlc.campaign.update, 10dlc.phone_number.update: each makes us read the registration again.

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// registrar is the carrier's registration API; *telnyx is the one we have.
type registrar interface {
	createBrand(ctx context.Context, body map[string]any) (map[string]any, error)
	getBrand(ctx context.Context, id string) (map[string]any, error)
	createCampaign(ctx context.Context, body map[string]any) (map[string]any, error)
	getCampaign(ctx context.Context, id string) (map[string]any, error)
	assignNumber(ctx context.Context, phone, campaign string) error
	moveNumber(ctx context.Context, phone, campaign string) error
	endCampaign(ctx context.Context, id string) error
	sendCode(ctx context.Context, brand string) error
	confirmCode(ctx context.Context, brand, code string) error
}

func (t *telnyx) tenDLC(ctx context.Context, method, path string, body any) (map[string]any, error) {
	var out map[string]any
	if err := t.do(ctx, method, path, body, "", &out); err != nil {
		return nil, err
	}
	// The reference shows the fields at the top; the guide's examples under "data". Either is read.
	if data, ok := out["data"].(map[string]any); ok {
		return data, nil
	}
	return out, nil
}

func (t *telnyx) createBrand(ctx context.Context, body map[string]any) (map[string]any, error) {
	if t.webhookURL != "" {
		body["webhookURL"] = t.webhookURL
	}
	return t.tenDLC(ctx, http.MethodPost, "/10dlc/brand", body)
}
func (t *telnyx) getBrand(ctx context.Context, id string) (map[string]any, error) {
	return t.tenDLC(ctx, http.MethodGet, "/10dlc/brand/"+id, nil)
}
func (t *telnyx) createCampaign(ctx context.Context, body map[string]any) (map[string]any, error) {
	if t.webhookURL != "" {
		body["webhookURL"] = t.webhookURL
	}
	return t.tenDLC(ctx, http.MethodPost, "/10dlc/campaignBuilder", body)
}
func (t *telnyx) getCampaign(ctx context.Context, id string) (map[string]any, error) {
	return t.tenDLC(ctx, http.MethodGet, "/10dlc/campaign/"+id, nil)
}
func (t *telnyx) assignNumber(ctx context.Context, phone, campaign string) error {
	_, err := t.tenDLC(ctx, http.MethodPost, "/10dlc/phone_number_campaigns", map[string]any{"phoneNumber": phone, "campaignId": campaign})
	return err
}
func (t *telnyx) moveNumber(ctx context.Context, phone, campaign string) error {
	return t.do(ctx, http.MethodPut, "/10dlc/phone_number_campaigns/"+phone, map[string]any{"phoneNumber": phone, "campaignId": campaign}, "", nil)
}
func (t *telnyx) endCampaign(ctx context.Context, id string) error {
	return t.do(ctx, http.MethodDelete, "/10dlc/campaign/"+id, nil, "", nil)
}

var (
	brandVerified    = []string{"VERIFIED", "VETTED_VERIFIED"}
	campaignLive     = "MNO_PROVISIONED"
	campaignFailures = []string{"TCR_FAILED", "TCR_SUSPENDED", "TCR_EXPIRED", "TELNYX_FAILED", "MNO_REJECTED", "MNO_PROVISIONING_FAILED"}
	entityTypes      = []string{"PRIVATE_PROFIT", "PUBLIC_PROFIT", "NON_PROFIT", individual}
	onCampaign       = []string{"ADDED", "ASSIGNED", "PENDING"} // a number's campaign_status once the carriers have it
	usStates         = regexp.MustCompile(`^[A-Z]{2}$`)
	einPattern       = regexp.MustCompile(`^\d{2}-?\d{7}$`)
)

// business is what the owner enters about the agency (D268).
type business struct {
	EntityType  string `json:"entity_type"`
	LegalName   string `json:"legal_name"`
	DisplayName string `json:"display_name"`
	EIN         string `json:"ein"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Street      string `json:"street"`
	City        string `json:"city"`
	State       string `json:"state"`
	PostalCode  string `json:"postal_code"`
	Website     string `json:"website"`
}

// campaignWords are what the carriers read about how the agency texts; defaults are filled in for real estate. *For the lawyer.*
type campaignWords struct {
	Description string `json:"description"`
	MessageFlow string `json:"message_flow"`
	Sample1     string `json:"sample1"`
	Sample2     string `json:"sample2"`
	PrivacyLink string `json:"privacy_link"`
	TermsLink   string `json:"terms_link"`
}

func (w *campaignWords) fill(name string) {
	if w.Description == "" {
		w.Description = name + " is a real estate agency. It texts homeowners and buyers who agreed to be texted about selling or buying property: replies to their questions, appointment times and offers."
	}
	if w.MessageFlow == "" {
		w.MessageFlow = "People agree to texts by ticking an unticked box on " + name + "'s website form, by texting the agency first, or by saying yes on a recorded call, which the agent confirms by text. Each first text names the agency and says Reply STOP to opt out."
	}
	if w.Sample1 == "" {
		w.Sample1 = "Hi {name}, this is {agent} with " + name + ". Thanks for your interest in selling 12 Oak St. Is Tuesday at 4 a good time to talk? Reply STOP to opt out."
	}
	if w.Sample2 == "" {
		w.Sample2 = name + ": your appointment with {agent} is confirmed for Thursday at 10am. Reply HELP for help or STOP to opt out."
	}
}

func (b business) check() error {
	if !slices.Contains(entityTypes, b.EntityType) {
		return bad("entity_type is PRIVATE_PROFIT, PUBLIC_PROFIT, NON_PROFIT or SOLE_PROPRIETOR.")
	}
	if strings.TrimSpace(b.DisplayName) == "" || len(b.DisplayName) > 100 {
		return bad("Give the name people know the agency by (display_name).")
	}
	if b.EntityType == individual {
		if strings.TrimSpace(b.FirstName) == "" || strings.TrimSpace(b.LastName) == "" {
			return bad("A sole proprietor gives their first and last name.")
		}
		// The carriers text the code there, and only to the United States and Canada.
		if !numberAllowed(e164(b.Phone), nil) {
			return bad("Give a mobile number in the United States or Canada: the carriers text a code to it.")
		}
	} else {
		if strings.TrimSpace(b.LegalName) == "" {
			return bad("Give the business's legal name, as on its tax registration (legal_name).")
		}
		if !einPattern.MatchString(strings.TrimSpace(b.EIN)) {
			return bad("Give the business's EIN, like 12-3456789.")
		}
	}
	if !strings.Contains(b.Email, "@") || e164(b.Phone) == "" || strings.TrimSpace(b.Street) == "" || strings.TrimSpace(b.City) == "" ||
		!usStates.MatchString(strings.ToUpper(strings.TrimSpace(b.State))) || strings.TrimSpace(b.PostalCode) == "" {
		return bad("Give the business's email, phone, street, city, two-letter state and ZIP code.")
	}
	return nil
}

func (b business) brandBody() map[string]any {
	body := map[string]any{"entityType": b.EntityType, "displayName": strings.TrimSpace(b.DisplayName), "country": "US", "email": b.Email,
		"vertical": "REAL_ESTATE", "phone": e164(b.Phone), "street": b.Street, "city": b.City, "state": strings.ToUpper(strings.TrimSpace(b.State)),
		"postalCode": b.PostalCode}
	if b.EntityType == individual {
		body["firstName"], body["lastName"], body["mobilePhone"] = b.FirstName, b.LastName, e164(b.Phone)
	} else {
		body["companyName"], body["ein"] = b.LegalName, strings.ReplaceAll(strings.TrimSpace(b.EIN), "-", "")
	}
	if b.EntityType == "PUBLIC_PROFIT" {
		body["businessContactEmail"] = b.Email
	}
	if b.Website != "" {
		body["website"] = b.Website
	}
	return body
}

type registration struct {
	Business       business      `json:"business"`
	Campaign       campaignWords `json:"campaign"`
	BrandID        *string       `json:"brand_id"`
	BrandIdentity  string        `json:"brand_identity"`
	BrandStatus    string        `json:"brand_status"`
	BrandFailure   string        `json:"brand_failure"`
	CampaignID     *string       `json:"campaign_id"`
	CampaignStatus string        `json:"campaign_status"`
	CampaignFail   string        `json:"campaign_failure"`
	SubmittedAt    *time.Time    `json:"submitted_at"`
	BrandEntity    string        `json:"brand_entity"` // the kind of business the brand was registered as
	code           textedCode
	// The individual registration that keeps texts going while the company's is checked.
	oldBrand, oldCampaign *string
}

func (s *server) loadRegistration(ctx context.Context, org string) (*registration, error) {
	var r registration
	var biz, words []byte
	err := s.st.db.QueryRow(ctx, `SELECT business, campaign, brand_id, brand_identity, brand_status, brand_failure, campaign_id, campaign_status, campaign_failure, submitted_at,
		brand_entity, code_sent_at, code_first_at, code_sends, code_tries, code_failure, code_right_at, old_brand_id, old_campaign_id
		FROM carrier_registrations WHERE org_id = $1`, org).Scan(&biz, &words, &r.BrandID, &r.BrandIdentity, &r.BrandStatus, &r.BrandFailure, &r.CampaignID, &r.CampaignStatus, &r.CampaignFail, &r.SubmittedAt,
		&r.BrandEntity, &r.code.sentAt, &r.code.firstAt, &r.code.sends, &r.code.tries, &r.code.failure, &r.code.rightAt, &r.oldBrand, &r.oldCampaign)
	if errors.Is(err, pgx.ErrNoRows) {
		return &registration{}, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(biz, &r.Business)
	_ = json.Unmarshal(words, &r.Campaign)
	return &r, nil
}

func (r *registration) verified() bool { return slices.Contains(brandVerified, r.BrandIdentity) }
func (r *registration) approved() bool { return r.verified() && r.CampaignStatus == campaignLive }

// mayText: the agency's campaign is approved, or its old one still is while it moves to a company.
func (r *registration) mayText() bool { return r.approved() || r.oldCampaign != nil }

// refused: the carriers turned the brand down. A company they know (status OK) but could not match to its EIN is turned down too,
// with no reason given.
func (r *registration) refused() bool {
	return r.BrandStatus == "REGISTRATION_FAILED" ||
		r.BrandIdentity == "UNVERIFIED" && (r.BrandFailure != "" || r.BrandStatus == "OK" && r.BrandEntity != individual)
}

// state is what the owner sees: where the registration is, in words.
func (r *registration) state() string {
	switch {
	case r.BrandID == nil:
		return "not_submitted"
	case r.refused():
		return "brand_failed"
	case !r.verified() && r.BrandEntity == individual && r.code.rightAt == nil:
		return "code_needed"
	case !r.verified():
		return "brand_pending"
	case slices.Contains(campaignFailures, r.CampaignStatus):
		return "campaign_failed"
	case !r.approved():
		return "campaign_pending"
	default:
		return "approved"
	}
}

// textingAllowed is the carrier check and the agency's texting standing before a text (D268, D269, D314). A bulk text is refused
// while texting is limited.
func (s *server) textingAllowed(ctx context.Context, org string, bulk bool) error {
	if s.cfg.carrierCheck {
		r, err := s.loadRegistration(ctx, org)
		if err != nil {
			return err
		}
		if !r.mayText() {
			return &apiError{http.StatusForbidden, "carrier_check", "Texting opens once the carriers approve the agency's texting registration. The owner submits it under Settings → Carrier registration."}
		}
	}
	var step string
	err := s.st.db.QueryRow(ctx, `SELECT step FROM texting_standing WHERE org_id = $1`, org).Scan(&step)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	switch step {
	case "suspended":
		return &apiError{http.StatusForbidden, "texting_suspended", "Texting is suspended for this agency after too many opt-outs or complaints, until Caller Whale reviews it. The owner can appeal."}
	case "limited":
		if bulk {
			return &apiError{http.StatusForbidden, "texting_limited", "Texting is limited for this agency after many opt-outs or complaints: one text to many leads is off for now."}
		}
		var today int
		if err := s.st.db.QueryRow(ctx, `SELECT count(*) FROM sms_messages WHERE org_id = $1 AND direction = 'outgoing' AND created_at > now() - interval '1 day'`, org).Scan(&today); err != nil {
			return err
		}
		if today >= limitedTextsPerDay {
			return &apiError{http.StatusTooManyRequests, "texting_limited", "Texting is limited for this agency after many opt-outs or complaints: the day's texts are used up."}
		}
	}
	return nil
}

// ---- the owner's side ----

func (s *server) carrierRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/carrier", s.member(s.getCarrier))
	mux.Handle("PUT /api/v1/carrier", s.member(s.putCarrier))
	mux.Handle("POST /api/v1/carrier/submit", s.member(s.submitCarrier))
	mux.Handle("POST /api/v1/carrier/code", s.member(s.confirmCarrierCode))
	mux.Handle("POST /api/v1/carrier/code/resend", s.member(s.resendCarrierCode))
	mux.Handle("POST /api/v1/carrier/appeal", s.member(s.appealTexting))
}

func isOwner(sc scope) bool {
	return slices.ContainsFunc(sc.roles, func(r string) bool { return r == "owner" || r == "solo" })
}

// getCarrier is GET /api/v1/carrier: the registration, whether texting is open, and the texting standing. Calling always is (D431).
func (s *server) getCarrier(q *req) error {
	if !q.sc.runsAgency() {
		return forbidden("The owner and admins see the agency's carrier registration.")
	}
	ctx := q.r.Context()
	r, err := s.loadRegistration(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	standing, err := s.standingOf(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	var words campaignWords // what the carriers are told unless the owner writes their own
	words.fill("{agency}")
	writeJSON(q.w, http.StatusOK, map[string]any{"registration": r, "state": r.state(), "check_required": s.cfg.carrierCheck,
		"may_call": true, "may_text": !s.cfg.carrierCheck || r.mayText(), "texting": standing,
		"thresholds": thresholds, "code": r.codeView(), "moving": r.oldCampaign != nil, "can_submit": isOwner(q.sc), "practice": s.cfg.simulate, "words": words})
	return nil
}

// putCarrier is PUT /api/v1/carrier {business, campaign}: the owner or an admin enters the details; they are checked on submit.
func (s *server) putCarrier(q *req) error {
	if !q.sc.runsAgency() {
		return forbidden("The owner and admins enter the agency's business details.")
	}
	var body struct {
		Business business      `json:"business"`
		Campaign campaignWords `json:"campaign"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	r, err := s.loadRegistration(ctx, q.sc.orgID)
	if err != nil {
		return err
	}
	if st := r.state(); st != "not_submitted" && st != "brand_failed" && st != "campaign_failed" {
		return conflictErr("The registration is with the carriers; it can be changed if they turn it down.")
	}
	biz, _ := json.Marshal(body.Business)
	words, _ := json.Marshal(body.Campaign)
	_, err = s.st.db.Exec(ctx, `INSERT INTO carrier_registrations (org_id, business, campaign) VALUES ($1, $2, $3)
		ON CONFLICT (org_id) DO UPDATE SET business = EXCLUDED.business, campaign = EXCLUDED.campaign, updated_at = now()`, q.sc.orgID, biz, words)
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// submitCarrier is POST /api/v1/carrier/submit {business, campaign}: the owner sends the agency's brand to the carriers; its campaign
// follows once the brand is verified. Without a body, what PUT saved is sent. After a refusal it sends what failed again. An
// individual who now gives a company's details moves to it, and texts go on as before meanwhile.
func (s *server) submitCarrier(q *req) error {
	if !isOwner(q.sc) {
		return forbidden("The owner submits the agency's carrier registration.")
	}
	var body struct {
		Business *business      `json:"business"`
		Campaign *campaignWords `json:"campaign"`
	}
	if q.r.ContentLength != 0 {
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
	}
	ctx, org := q.r.Context(), q.sc.orgID
	unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		return err
	}
	defer unlock()
	r, err := s.loadRegistration(ctx, org)
	if err != nil {
		return err
	}
	if body.Business != nil {
		r.Business = *body.Business
	}
	if body.Campaign != nil {
		r.Campaign = *body.Campaign
	}
	if err := r.Business.check(); err != nil {
		return err
	}
	state, changed := r.state(), r.BrandID != nil && r.Business.EntityType != r.BrandEntity
	toCompany := changed && r.BrandEntity == individual
	switch {
	case state == "not_submitted", state == "code_needed", state == "brand_failed", state == "campaign_failed" && changed, state == "approved" && toCompany:
		if err := s.registerBrand(ctx, q.sc, r); err != nil {
			return err
		}
	case state == "campaign_failed":
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET business = $2, campaign = $3, campaign_id = NULL, campaign_status = '', campaign_failure = '', updated_at = now() WHERE org_id = $1`,
			org, mustJSON(r.Business), mustJSON(r.Campaign)); err != nil {
			return err
		}
	case toCompany:
		return conflictErr("The carriers are still checking the registration. Move to the company once they answer.")
	default:
		return conflictErr("The registration is already with the carriers.")
	}
	if err := s.advanceRegistration(ctx, org); err != nil {
		log.Printf("WARN registration of %s: %v", org, err)
	}
	return s.getCarrier(q)
}

// registerBrand registers the agency's details as a new brand. An approved individual's registration is kept for its texts until the
// new one is approved; an individual is texted their code.
func (s *server) registerBrand(ctx context.Context, sc scope, r *registration) error {
	person := r.Business.EntityType == individual
	if person {
		if err := r.code.mayStart(s.now()); err != nil {
			return err
		}
	}
	brand, err := s.reg.createBrand(ctx, r.Business.brandBody())
	if err != nil {
		log.Printf("WARN brand registration for %s: %v", sc.orgID, err)
		return &apiError{http.StatusBadGateway, "carrier", "The carrier did not take the registration: " + carrierDetail(err)}
	}
	oldBrand, oldCampaign := r.oldBrand, r.oldCampaign
	if r.approved() {
		oldBrand, oldCampaign = r.BrandID, r.CampaignID
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO carrier_registrations AS c (org_id, business, campaign, brand_id, brand_identity, brand_status, brand_failure, brand_entity, submitted_by, submitted_at, checked_at, simulated, old_brand_id, old_campaign_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now(), $10, $11, $12)
		ON CONFLICT (org_id) DO UPDATE SET business = EXCLUDED.business, campaign = EXCLUDED.campaign, brand_id = EXCLUDED.brand_id, brand_identity = EXCLUDED.brand_identity,
			brand_status = EXCLUDED.brand_status, brand_failure = EXCLUDED.brand_failure, brand_entity = EXCLUDED.brand_entity, campaign_id = NULL, campaign_status = '', campaign_failure = '',
			submitted_by = EXCLUDED.submitted_by, submitted_at = now(), checked_at = now(), updated_at = now(), simulated = EXCLUDED.simulated,
			old_brand_id = EXCLUDED.old_brand_id, old_campaign_id = EXCLUDED.old_campaign_id, code_sent_at = NULL, code_tries = 0, code_failure = '', code_right_at = NULL`,
		sc.orgID, mustJSON(r.Business), mustJSON(r.Campaign), str(brand, "brandId"), str(brand, "identityStatus"), str(brand, "status"), str(brand, "failureReasons"),
		r.Business.EntityType, sc.userID, s.cfg.simulate, oldBrand, oldCampaign); err != nil {
		return err
	}
	if person {
		return s.textCode(ctx, sc.orgID, str(brand, "brandId"))
	}
	return nil
}

// carrierDetail is the carrier's reason, without our own wording around it.
func carrierDetail(err error) string {
	var no *refusal
	if errors.As(err, &no) && no.reason != "" {
		return no.reason
	}
	return "it gave no reason. Try again in a moment."
}

// advanceRegistration reads the brand and campaign again and takes the next step: the campaign once the brand is verified, the
// agency's texting numbers once the campaign is provisioned. The standing is then told to the CRM. One at a time per agency
// (holdRegistration), so a webhook and the owner's click never create two campaigns.
func (s *server) advanceRegistration(ctx context.Context, org string) error {
	r, err := s.loadRegistration(ctx, org)
	if err != nil || r.BrandID == nil {
		return err
	}
	if !r.verified() && r.BrandStatus != "REGISTRATION_FAILED" {
		brand, err := s.reg.getBrand(ctx, *r.BrandID)
		if err != nil {
			return err
		}
		r.BrandIdentity, r.BrandStatus, r.BrandFailure = str(brand, "identityStatus"), str(brand, "status"), str(brand, "failureReasons")
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET brand_identity = $2, brand_status = $3, brand_failure = $4, checked_at = now(), updated_at = now() WHERE org_id = $1`,
			org, r.BrandIdentity, r.BrandStatus, r.BrandFailure); err != nil {
			return err
		}
	}
	if r.verified() && r.CampaignID == nil {
		words := r.Campaign // what we filled in is not saved as the owner's: a company registered later has another name
		words.fill(r.Business.DisplayName)
		body := map[string]any{"brandId": *r.BrandID, "usecase": "MIXED", "description": words.Description, "messageFlow": words.MessageFlow,
			"sample1": words.Sample1, "sample2": words.Sample2, "subscriberOptin": true, "subscriberOptout": true, "subscriberHelp": true,
			"optinKeywords": "START,YES", "optoutKeywords": "STOP,STOPALL,UNSUBSCRIBE,CANCEL,END,QUIT", "helpKeywords": "HELP,INFO",
			"optoutMessage": r.Business.DisplayName + ": you will not get more texts from us. Reply START to text again.",
			"helpMessage":   r.Business.DisplayName + ": reply STOP to opt out. Questions: " + r.Business.Email + ".",
			"embeddedLink":  false, "embeddedPhone": false, "numberPool": false, "ageGated": false, "directLending": false, "termsAndConditions": true}
		if r.BrandEntity == individual {
			body["usecase"] = individual
		}
		if words.PrivacyLink != "" {
			body["privacyPolicyLink"] = words.PrivacyLink
		}
		if words.TermsLink != "" {
			body["termsAndConditionsLink"] = words.TermsLink
		}
		campaign, err := s.reg.createCampaign(ctx, body)
		if err != nil {
			_, _ = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_status = 'TELNYX_FAILED', campaign_failure = $2, updated_at = now() WHERE org_id = $1`, org, carrierDetail(err))
			return err
		}
		id := str(campaign, "campaignId")
		r.CampaignID, r.CampaignStatus = &id, str(campaign, "campaignStatus")
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_id = $2, campaign_status = $3, updated_at = now() WHERE org_id = $1`,
			org, id, r.CampaignStatus); err != nil {
			return err
		}
	} else if r.CampaignID != nil && !r.approved() && !slices.Contains(campaignFailures, r.CampaignStatus) {
		campaign, err := s.reg.getCampaign(ctx, *r.CampaignID)
		if err != nil {
			return err
		}
		r.CampaignStatus, r.CampaignFail = str(campaign, "campaignStatus"), str(campaign, "failureReasons")
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_status = $2, campaign_failure = $3, checked_at = now(), updated_at = now() WHERE org_id = $1`, org, r.CampaignStatus, r.CampaignFail); err != nil {
			return err
		}
	}
	if r.approved() {
		s.assignNumbers(ctx, org, r)
	}
	s.tellCRM(ctx, org)
	return nil
}

// assignNumbers puts the agency's texting numbers on its approved campaign: all of a company's, one of an individual's (the carriers
// allow no more). Once none is left on the campaign the agency moved from, that one is ended.
func (s *server) assignNumbers(ctx context.Context, org string, r *registration) {
	type textNumber struct{ phone, campaign, status string }
	rows, err := s.st.db.Query(ctx, `SELECT phone_number, campaign_id, campaign_status FROM numbers WHERE org_id = $1 AND texts
		ORDER BY (campaign_id = $2 AND campaign_status = ANY($3)) DESC, is_default DESC, created_at`, org, *r.CampaignID, onCampaign)
	if err != nil {
		log.Printf("WARN reading the numbers of %s: %v", org, err)
		return
	}
	numbers, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (n textNumber, err error) {
		return n, row.Scan(&n.phone, &n.campaign, &n.status)
	})
	if err != nil {
		log.Printf("WARN reading the numbers of %s: %v", org, err)
		return
	}
	if r.BrandEntity == individual && len(numbers) > 1 {
		numbers = numbers[:1]
	}
	for _, n := range numbers {
		on := slices.Contains(onCampaign, n.status)
		if on && n.campaign == *r.CampaignID {
			continue
		}
		put, moving := s.reg.assignNumber, on && n.campaign != ""
		if moving {
			put = s.reg.moveNumber
		}
		if err := put(ctx, n.phone, *r.CampaignID); err != nil {
			log.Printf("WARN putting %s on the campaign: %v", maskNumber(n.phone), err)
			if !moving { // one that did not move still texts from its old campaign
				_, _ = s.st.db.Exec(ctx, `UPDATE numbers SET campaign_status = 'FAILED' WHERE phone_number = $1`, n.phone)
			}
			continue
		}
		_, _ = s.st.db.Exec(ctx, `UPDATE numbers SET campaign_status = 'ASSIGNED', campaign_id = $2 WHERE phone_number = $1`, n.phone, *r.CampaignID)
	}
	if r.oldCampaign != nil {
		s.endOldCampaign(ctx, org, *r.oldCampaign)
	}
}

// registerNumber puts a number the agency just got on its approved campaign.
func (s *server) registerNumber(ctx context.Context, org string) {
	r, err := s.loadRegistration(ctx, org)
	if err != nil || !r.approved() {
		return // advanceAll puts it on once there is one
	}
	unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		log.Printf("WARN registering the new number of %s: %v", org, err)
		return
	}
	defer unlock()
	if r, err = s.loadRegistration(ctx, org); err == nil && r.approved() {
		s.assignNumbers(ctx, org, r)
	}
}

// registrationEvent is a 10dlc.* webhook: the registration it is about is read again.
func (s *server) registrationEvent(ctx context.Context, ev event) error {
	var org string
	brand, campaign := ev.str("brandId"), ev.str("campaignId")
	err := s.st.db.QueryRow(ctx, `SELECT org_id::text FROM carrier_registrations WHERE (brand_id = $1 AND $1 <> '') OR (campaign_id = $2 AND $2 <> '')`, brand, campaign).Scan(&org)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		return err
	}
	defer unlock()
	if ev.EventType == "10dlc.phone_number.update" {
		if phone, status := e164(ev.str("phoneNumber")), numberStatus(ev); phone != "" && status != "" {
			_, _ = s.st.db.Exec(ctx, `UPDATE numbers SET campaign_status = $2 WHERE phone_number = $1 AND org_id = $3 AND campaign_id = $4`, phone, status, org, campaign)
		}
	}
	return s.advanceRegistration(ctx, org)
}

// numberStatus is what a 10dlc.phone_number.update says: "success" or "failed" of putting the number on the campaign or taking it off,
// or its status with the carriers (ADDED, PENDING, FAILED, DELETED).
func numberStatus(ev event) string {
	status := strings.ToUpper(ev.str("status"))
	switch {
	case ev.str("type") == "ASSIGNMENT" && status == "SUCCESS":
		return "ASSIGNED"
	case ev.str("type") == "DELETION":
		if status == "SUCCESS" {
			return "DELETED"
		}
		return ""
	}
	return status
}

// advanceAll checks every registration still on its way, in case a webhook was missed, and every approved one with a number or an old
// campaign left to deal with.
func (s *server) advanceAll(ctx context.Context) {
	rows, err := s.st.db.Query(ctx, `SELECT r.org_id::text FROM carrier_registrations r WHERE r.brand_id IS NOT NULL
		AND (NOT (r.campaign_status = $1 OR r.campaign_status = ANY($2) OR r.brand_status = 'REGISTRATION_FAILED')
				AND (r.checked_at IS NULL OR r.checked_at < now() - interval '10 minutes')
			OR r.campaign_status = $1 AND (r.old_campaign_id IS NOT NULL
				OR EXISTS (SELECT 1 FROM numbers n WHERE n.org_id = r.org_id AND n.texts AND NOT (n.campaign_id = r.campaign_id AND n.campaign_status = ANY($3)))
					AND NOT (r.brand_entity = $4 AND EXISTS (SELECT 1 FROM numbers n WHERE n.org_id = r.org_id AND n.texts AND n.campaign_id = r.campaign_id AND n.campaign_status = ANY($3)))))`,
		campaignLive, campaignFailures, onCampaign, individual)
	if err != nil {
		log.Printf("WARN registrations: %v", err)
		return
	}
	orgs, _ := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, org := range orgs {
		unlock, err := s.holdRegistration(ctx, org)
		if err == nil {
			err = s.advanceRegistration(ctx, org)
			unlock()
		}
		if err != nil {
			log.Printf("WARN registration of %s: %v", org, err)
		}
	}
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
