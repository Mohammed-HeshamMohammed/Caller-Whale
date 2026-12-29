package telnyx

// Each agency registers its own texting brand and campaign with the US carriers (10DLC)
// through Telnyx (D268). Nobody in the agency texts until its campaign is provisioned with the carriers (D314), so one agency's
// behaviour cannot get the others blocked. Calls do not wait for it: the carriers ask for it for texts only (D431). With
// CARRIER_CHECK=off (tests and local work) the registration is not required. An individual without an EIN registers too, with one
// number, and can move to a company later (carrier_individual.go). Telnyx's 10DLC API, read 2026-11-18 and 2026-12-23:
//
//   POST /v2/10dlc/brand, GET /v2/10dlc/brand/{brandId}            brandId, identityStatus, status, failureReasons
//   PUT /v2/10dlc/brand/{brandId}, PUT .../{brandId}/revet         corrects a brand and has it checked again: one brand per EIN
//   POST /v2/10dlc/campaignBuilder, GET /v2/10dlc/campaign/{id}     campaignId, campaignStatus (TCR_PENDING ... MNO_PROVISIONED)
//   GET /v2/10dlc/brand, GET /v2/10dlc/campaign?brandId=            what exists already, newest first
//   DELETE /v2/10dlc/campaign/{id} ends a campaign for good; a refused one cannot be edited, so it is ended and another made
//   Webhooks 10dlc.brand.update, 10dlc.campaign.update, 10dlc.phone_number.update: each makes us read the registration again.
//
// Each brand and campaign costs a fee, and an answer can be lost on the way. So before another one is made we look for the one we
// may already have, and only a clear "no" from Telnyx counts as a refusal (saidNo). The numbers are in carrier_numbers.go.

import (
	"cmp"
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
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// registrar is the carrier's registration API; *telnyx is the one we have.
type registrar interface {
	createBrand(ctx context.Context, body map[string]any) (map[string]any, error)
	getBrand(ctx context.Context, id string) (map[string]any, error)
	newestBrands(ctx context.Context, entity string) ([]map[string]any, error)
	updateBrand(ctx context.Context, id string, body map[string]any) (map[string]any, error)
	checkBrandAgain(ctx context.Context, id string) error
	createCampaign(ctx context.Context, body map[string]any) (map[string]any, error)
	getCampaign(ctx context.Context, id string) (map[string]any, error)
	campaignsOf(ctx context.Context, brand string) ([]map[string]any, error)
	endCampaign(ctx context.Context, id string) error
	sendCode(ctx context.Context, brand string) error
	confirmCode(ctx context.Context, brand, code string) error
	assignNumber(ctx context.Context, phone, campaign string) (on, status string, err error)
	moveNumber(ctx context.Context, phone, campaign string) (on, status string, err error)
	getNumber(ctx context.Context, phone string) (on, status string, err error)
	releaseNumber(ctx context.Context, phone string) (status string, err error)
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
func (t *telnyx) endCampaign(ctx context.Context, id string) error {
	return t.do(ctx, http.MethodDelete, "/10dlc/campaign/"+id, nil, "", nil)
}

// updateBrand corrects a brand's details. An individual's mobile is not one of those Telnyx changes.
func (t *telnyx) updateBrand(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	delete(body, "mobilePhone")
	if t.webhookURL != "" {
		body["webhookURL"] = t.webhookURL
	}
	return t.tenDLC(ctx, http.MethodPut, "/10dlc/brand/"+id, body)
}
func (t *telnyx) checkBrandAgain(ctx context.Context, id string) error {
	return t.do(ctx, http.MethodPut, "/10dlc/brand/"+id+"/revet", nil, "", nil)
}

func (t *telnyx) newestBrands(ctx context.Context, entity string) ([]map[string]any, error) {
	return t.tenDLCList(ctx, "/10dlc/brand", url.Values{"entityType": {entity}, "recordsPerPage": {"100"}})
}
func (t *telnyx) campaignsOf(ctx context.Context, brand string) ([]map[string]any, error) {
	return t.tenDLCList(ctx, "/10dlc/campaign", url.Values{"brandId": {brand}, "recordsPerPage": {"100"}})
}

// registrar is the client for 10DLC: what it makes costs a fee, so it waits longer for an answer than a call or a text can.
func (t *telnyx) registrar() *telnyx {
	return &telnyx{base: t.base, key: t.key, webhookURL: t.webhookURL, http: &http.Client{Timeout: 30 * time.Second}}
}

func (t *telnyx) tenDLCList(ctx context.Context, path string, q url.Values) ([]map[string]any, error) {
	var out struct { // the reference says records; the guide's examples say data
		Records []map[string]any
		Data    json.RawMessage
	}
	err := t.do(ctx, http.MethodGet, path+"?"+q.Encode(), nil, "", &out)
	if saidNo(err) { // the list only guards against paying twice: a refusal to give it does not stop the registration
		log.Printf("WARN %v", err)
		return nil, nil
	}
	var more []map[string]any
	_ = json.Unmarshal(out.Data, &more)
	return append(out.Records, more...), err
}

const (
	brandAnswers    = 2 * time.Minute  // how long after an unanswered request its brand may still turn up at Telnyx
	campaignAnswers = 10 * time.Minute // the same for a campaign, which nobody waits for: the timer asks again

	unusedCampaign = "The carriers paused the registration because no number uses it. Add a number that sends texts, and it starts again by itself."
)

const (
	campaignLive      = "MNO_PROVISIONED"
	campaignSuspended = "TCR_SUSPENDED"
	campaignEnded     = "TCR_EXPIRED"
)

var (
	brandVerified    = []string{"VERIFIED", "VETTED_VERIFIED"}
	campaignFailures = []string{"TCR_FAILED", campaignSuspended, campaignEnded, "TELNYX_FAILED", "MNO_REJECTED", "MNO_PROVISIONING_FAILED"}
	entityTypes      = []string{"PRIVATE_PROFIT", "NON_PROFIT", individual} // a listed company also needs its stock symbol, which we do not ask for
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
	Sample3     string `json:"sample3"` // a company's: its campaign is for more than one kind of text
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
	if w.Sample3 == "" {
		w.Sample3 = name + ": homes like yours near Oak St are selling this month. Would you like a free estimate? Reply YES, or STOP to opt out."
	}
}

// check keeps the words to what the carriers take: no text without an end, and links that are links.
func (w campaignWords) check() error {
	for _, text := range []string{w.Description, w.MessageFlow, w.Sample1, w.Sample2, w.Sample3} {
		if utf8.RuneCountInString(text) > 4000 {
			return bad("Keep each text about your campaign to 4,000 characters.")
		}
	}
	for _, link := range []string{w.PrivacyLink, w.TermsLink} {
		if !webLink(link) {
			return bad("The links to your privacy policy and terms start with https://.")
		}
	}
	return nil
}

// webLink is an address a browser opens as a page, or none.
func webLink(link string) bool {
	if link = strings.TrimSpace(link); link == "" {
		return true
	}
	u, err := url.Parse(link)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil && len(link) <= 500
}

func (b business) check() error {
	for _, text := range []string{b.LegalName, b.FirstName, b.LastName, b.Email, b.Phone, b.Street, b.City, b.PostalCode, b.Website} {
		if utf8.RuneCountInString(text) > 200 || strings.ContainsFunc(text, unicode.IsControl) {
			return bad("Keep each of the business's details to one line of 200 characters.")
		}
	}
	if !slices.Contains(entityTypes, b.EntityType) {
		return bad("entity_type is PRIVATE_PROFIT, NON_PROFIT or SOLE_PROPRIETOR.")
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
	company               *string    // the company brand the agency had before it registered as an individual: its EIN takes no other
	askedAt               *time.Time // a brand was asked for and the answer has not come
	campaignAsked         *time.Time // the same for a campaign
	justSent              bool       // submitted in the last few minutes: a company's check may not have ended
}

func (s *server) loadRegistration(ctx context.Context, org string) (*registration, error) {
	var r registration
	var biz, words []byte
	err := s.st.db.QueryRow(ctx, `SELECT business, campaign, brand_id, brand_identity, brand_status, brand_failure, campaign_id, campaign_status, campaign_failure, submitted_at,
		brand_entity, code_sent_at, code_first_at, code_sends, code_tries, code_failure, code_right_at, old_brand_id, old_campaign_id,
		company_brand_id, brand_asked_at, campaign_asked_at, coalesce(submitted_at > now() - interval '15 minutes', false)
		FROM carrier_registrations WHERE org_id = $1`, org).Scan(&biz, &words, &r.BrandID, &r.BrandIdentity, &r.BrandStatus, &r.BrandFailure, &r.CampaignID, &r.CampaignStatus, &r.CampaignFail, &r.SubmittedAt,
		&r.BrandEntity, &r.code.sentAt, &r.code.firstAt, &r.code.sends, &r.code.tries, &r.code.failure, &r.code.rightAt, &r.oldBrand, &r.oldCampaign,
		&r.company, &r.askedAt, &r.campaignAsked, &r.justSent)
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
// often with no reason given; until its check has had time to end, that is what a brand looks like anyway.
func (r *registration) refused() bool {
	switch {
	case r.BrandStatus == "REGISTRATION_FAILED":
		return true
	case r.BrandIdentity != "UNVERIFIED":
		return false
	case r.BrandEntity == individual:
		return r.BrandFailure != ""
	}
	return !r.justSent && (r.BrandFailure != "" || r.BrandStatus == "OK")
}

// inForce is the campaign the agency's numbers belong on now, and whether it takes one number only: the approved one, or the
// individual's while the company's is checked. A suspended one counts: Telnyx suspends a campaign without a number, and a number wakes it.
func (r *registration) inForce() (campaign string, one bool) {
	switch {
	case r.approved():
		return *r.CampaignID, r.BrandEntity == individual
	case r.oldCampaign != nil:
		return *r.oldCampaign, true
	case r.verified() && r.CampaignID != nil && r.CampaignStatus == campaignSuspended:
		return *r.CampaignID, r.BrandEntity == individual
	}
	return "", false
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
	ctx, unlock, err := s.holdRegistration(q.r.Context(), q.sc.orgID)
	if err != nil {
		return err
	}
	defer unlock()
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
	org := q.sc.orgID
	ctx, unlock, err := s.holdRegistration(q.r.Context(), org)
	if err != nil {
		return err
	}
	defer unlock()
	r, err := s.loadRegistration(ctx, org)
	if err != nil {
		return err
	}
	gone := false
	if r.state() == "code_needed" {
		// The carriers may have taken the code while their answer was lost: then this brand is the one to go on with.
		if err := s.readBrand(ctx, org, r); isGone(err) {
			gone = true
		} else if err != nil {
			return notTaken(org, err)
		}
	}
	registered := r.Business
	if body.Business != nil {
		r.Business = *body.Business
	}
	if body.Campaign != nil {
		if err := body.Campaign.check(); err != nil {
			return err
		}
		r.Campaign = *body.Campaign
	}
	if err := r.Business.check(); err != nil {
		return err
	}
	state, changed := r.state(), r.BrandID != nil && r.Business.EntityType != r.BrandEntity
	toCompany := changed && r.BrandEntity == individual
	switch {
	case state == "campaign_pending" && r.CampaignID == nil && !changed: // verified, and its campaign not made yet
		_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign = $2, updated_at = now() WHERE org_id = $1`, org, mustJSON(r.Campaign))
	case state == "code_needed" && !gone && !changed && e164(registered.Phone) == e164(r.Business.Phone):
		err = s.correctIndividual(ctx, q.sc, r, registered)
	case state == "brand_failed" && r.BrandStatus != "REGISTRATION_FAILED" && r.BrandEntity != individual && r.Business.EntityType != individual:
		err = s.correctCompany(ctx, q.sc, r)
	case state == "not_submitted", state == "code_needed", state == "brand_failed", state == "campaign_failed" && changed, state == "approved" && toCompany:
		err = s.registerBrand(ctx, q.sc, r)
	case state == "campaign_failed" && r.CampaignStatus == campaignSuspended && !s.hasTextNumber(ctx, org):
		err = conflictErr(unusedCampaign) // another one would be paid for, and paused the same way
	case state == "campaign_failed":
		if err = s.dropCampaign(ctx, org, r); err == nil {
			_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET business = $2, campaign = $3, campaign_id = NULL, campaign_status = '', campaign_failure = '', updated_at = now() WHERE org_id = $1`,
				org, mustJSON(r.Business), mustJSON(r.Campaign))
		}
	case toCompany:
		err = conflictErr("The carriers are still checking the registration. Move to the company once they answer.")
	default:
		err = conflictErr("The registration is already with the carriers.")
	}
	if err != nil {
		return err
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
	oldBrand, oldCampaign := r.oldBrand, r.oldCampaign
	if r.approved() {
		oldBrand, oldCampaign = r.BrandID, r.CampaignID
	} else if err := s.dropCampaign(ctx, sc.orgID, r); err != nil {
		return err
	}
	company := r.company
	if r.BrandID != nil && r.BrandEntity != individual && r.BrandStatus != "REGISTRATION_FAILED" {
		company = r.BrandID
	}
	brand, again, err := s.earlierCompany(ctx, r, company)
	open := r.askedAt // an earlier request without an answer: what it made may turn up later still
	if brand == nil && err == nil {
		if brand, err = s.lostBrand(ctx, r); brand != nil {
			open = nil
		}
	}
	if err != nil {
		return notTaken(sc.orgID, err)
	}
	if brand == nil {
		if open != nil && s.now().Sub(*open) < brandAnswers {
			return &apiError{http.StatusServiceUnavailable, "carrier", "The carriers have not answered yet. Submit it again in two minutes: nothing is registered twice."}
		}
		if _, err := s.st.db.Exec(ctx, `INSERT INTO carrier_registrations (org_id, brand_asked_at) VALUES ($1, $2)
			ON CONFLICT (org_id) DO UPDATE SET brand_asked_at = coalesce(carrier_registrations.brand_asked_at, EXCLUDED.brand_asked_at)`, sc.orgID, s.now()); err != nil {
			return err
		}
		brand, err = s.reg.createBrand(ctx, r.Business.brandBody())
		if err == nil && str(brand, "brandId") == "" {
			err = errors.New("the new brand came without an id")
		}
		if saidNo(err) && open != nil { // perhaps because they did make the one asked for before
			if found, lost := s.lostBrand(ctx, r); lost == nil && found != nil {
				brand, open, err = found, nil, nil
			}
		}
		if err != nil {
			if saidNo(err) && open == nil {
				_, _ = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET brand_asked_at = NULL WHERE org_id = $1`, sc.orgID)
			}
			return notTaken(sc.orgID, err)
		}
	}
	id := str(brand, "brandId")
	if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET business = $2, campaign = $3, brand_id = $4, brand_identity = $5, brand_status = $6, brand_failure = $7, brand_entity = $8,
			campaign_id = NULL, campaign_status = '', campaign_failure = '', campaign_asked_at = NULL, submitted_by = $9, submitted_at = now(), checked_at = now(), updated_at = now(), simulated = $10,
			old_brand_id = $11, old_campaign_id = $12, brand_asked_at = $13, company_brand_id = $14, code_sent_at = NULL, code_tries = 0, code_failure = '', code_right_at = NULL
			WHERE org_id = $1`,
		sc.orgID, mustJSON(r.Business), mustJSON(r.Campaign), id, str(brand, "identityStatus"), str(brand, "status"), str(brand, "failureReasons"),
		r.Business.EntityType, sc.userID, s.cfg.simulate, oldBrand, oldCampaign, open, company); err != nil {
		return err
	}
	switch {
	case person:
		return s.textCode(ctx, sc.orgID, id)
	case again:
		r.BrandID = &id
		return s.checkCompany(ctx, sc, r)
	}
	return nil
}

// earlierCompany is the company brand the agency had before it registered as an individual, when it gives the same EIN again: the
// carriers take no other for it. One they had not verified gets the details given now, and is to be checked again.
func (s *server) earlierCompany(ctx context.Context, r *registration, company *string) (brand map[string]any, again bool, err error) {
	if company == nil || r.Business.EntityType == individual {
		return nil, false, nil
	}
	brand, err = s.reg.getBrand(ctx, *company)
	switch {
	case isGone(err):
		return nil, false, nil
	case err != nil:
		return nil, false, err
	case str(brand, "status") == "REGISTRATION_FAILED" || !r.Business.registeredAs(brand):
		return nil, false, nil
	case slices.Contains(brandVerified, str(brand, "identityStatus")):
		return brand, false, nil
	}
	_, err = s.reg.updateBrand(ctx, *company, r.Business.brandBody())
	return brand, true, err
}

// lostBrand finds the brand an earlier request made when its answer never reached us: made since we asked, with the same EIN or
// mobile, and no agency's here. Nobody else's brand is ever taken over.
func (s *server) lostBrand(ctx context.Context, r *registration) (map[string]any, error) {
	if r.askedAt == nil {
		return nil, nil
	}
	brands, err := s.reg.newestBrands(ctx, r.Business.EntityType)
	if err != nil {
		return nil, err
	}
	for _, b := range brands {
		made, ok := carrierTime(str(b, "createdAt"))
		if !ok || made.Before(r.askedAt.Add(-2*time.Minute)) || str(b, "status") == "REGISTRATION_FAILED" {
			continue
		}
		var taken bool
		if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM carrier_registrations WHERE $1 IN (brand_id, old_brand_id, company_brand_id))`, str(b, "brandId")).Scan(&taken); err != nil {
			return nil, err
		}
		if taken {
			continue
		}
		if b, err = s.reg.getBrand(ctx, str(b, "brandId")); err != nil {
			return nil, err
		}
		if r.Business.registeredAs(b) {
			return b, nil
		}
	}
	return nil, nil
}

// registeredAs says whether a brand at Telnyx is this business: the same EIN, or an individual's mobile still waiting for its code.
func (b business) registeredAs(brand map[string]any) bool {
	if b.EntityType == individual {
		return e164(cmp.Or(str(brand, "mobilePhone"), str(brand, "phone"))) == e164(b.Phone) && !slices.Contains(brandVerified, str(brand, "identityStatus"))
	}
	return nonDigits.ReplaceAllString(str(brand, "ein"), "") == nonDigits.ReplaceAllString(b.EIN, "")
}

// carrierTime reads the carriers' times, which are in UTC and often do not say so.
func carrierTime(at string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999"} {
		if t, err := time.Parse(layout, at); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// correctCompany sends a company's corrected details for the brand it already has and asks for another check: the carriers allow one
// brand per EIN, so a new one would be refused.
func (s *server) correctCompany(ctx context.Context, sc scope, r *registration) error {
	brand, err := s.reg.updateBrand(ctx, *r.BrandID, r.Business.brandBody())
	if err != nil {
		return notTaken(sc.orgID, err)
	}
	r.BrandIdentity = str(brand, "identityStatus")
	return s.checkCompany(ctx, sc, r)
}

// checkCompany asks for another check of a corrected company, unless the correction was enough.
func (s *server) checkCompany(ctx context.Context, sc scope, r *registration) error {
	var err error
	if !r.verified() {
		err = s.reg.checkBrandAgain(ctx, *r.BrandID)
	}
	if err != nil && !saidNo(err) {
		log.Printf("WARN checking the brand of %s again: %v", sc.orgID, err) // it may have been taken: reading the brand tells
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET business = $2, campaign = $3, brand_entity = $4, submitted_by = $5,
			brand_failure = CASE WHEN $6 THEN '' ELSE brand_failure END, submitted_at = CASE WHEN $6 THEN now() END, updated_at = now() WHERE org_id = $1`,
		sc.orgID, mustJSON(r.Business), mustJSON(r.Campaign), r.Business.EntityType, sc.userID, !saidNo(err)); err != nil {
		return err
	}
	if saidNo(err) {
		return &apiError{http.StatusUnprocessableEntity, "carrier", "Your corrected details are saved, but the carriers did not check them again: " + carrierDetail(err)}
	}
	return nil
}

// dropCampaign ends the campaign the carriers turned down before another takes its place, so it is not paid for any more and an
// individual, who may have one, can make the next.
func (s *server) dropCampaign(ctx context.Context, org string, r *registration) error {
	if r.CampaignID == nil {
		return nil
	}
	err := s.reg.endCampaign(ctx, *r.CampaignID)
	if err != nil && !saidNo(err) {
		return notTaken(org, err)
	}
	if err != nil && !isGone(err) {
		log.Printf("WARN ending the refused campaign of %s: %v", org, err)
	}
	return nil
}

// saidNo: Telnyx answered and refused. Anything else (no answer in time, an error on its side, our key) says nothing about whether the
// request was carried out, so it is looked up before it is made again.
func saidNo(err error) bool {
	var no *refusal
	return errors.As(err, &no) && no.status/100 == 4 && !slices.Contains([]int{http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestTimeout, http.StatusTooManyRequests}, no.status)
}

// isGone: Telnyx does not have what was asked about.
func isGone(err error) bool {
	var no *refusal
	return errors.As(err, &no) && no.status == http.StatusNotFound
}

// notTaken is what the owner is told when a registration did not go through.
func notTaken(org string, err error) error {
	log.Printf("WARN carrier registration of %s: %v", org, err)
	if saidNo(err) {
		return &apiError{http.StatusUnprocessableEntity, "carrier", "The carriers did not take the registration: " + carrierDetail(err)}
	}
	return &apiError{http.StatusServiceUnavailable, "carrier", "The carriers did not answer. Submit it again in a moment: nothing is registered twice."}
}

// carrierDetail is the carrier's reason, without our own wording around it.
func carrierDetail(err error) string {
	var no *refusal
	switch {
	case !saidNo(err):
		return "they did not answer. Try again in a moment."
	case errors.As(err, &no) && no.reason != "":
		return no.reason
	}
	return "they gave no reason. Try again in a moment."
}

// advanceRegistration reads the brand and campaign again and takes the next step: the campaign once the brand is verified, the
// agency's texting numbers once the campaign is provisioned. The standing is then told to the CRM. One at a time per agency
// (holdRegistration), so a webhook and the owner's click never create two campaigns.
func (s *server) advanceRegistration(ctx context.Context, org string) error {
	r, err := s.loadRegistration(ctx, org)
	if err != nil || r.BrandID == nil {
		return err
	}
	if r.oldCampaign != nil {
		s.checkOldCampaign(ctx, org, r)
	}
	if !r.verified() && r.BrandStatus != "REGISTRATION_FAILED" {
		if err := s.readBrand(ctx, org, r); err != nil {
			return err
		}
	}
	switch {
	case r.CampaignID != nil:
		err = s.readCampaign(ctx, org, r)
	case r.verified() && !slices.Contains(campaignFailures, r.CampaignStatus):
		err = s.registerCampaign(ctx, org, r)
	}
	if err != nil {
		return err
	}
	s.assignNumbers(ctx, org, r)
	s.tellCRM(ctx, org)
	return nil
}

func (s *server) readBrand(ctx context.Context, org string, r *registration) error {
	brand, err := s.reg.getBrand(ctx, *r.BrandID)
	if err != nil {
		return err
	}
	r.BrandIdentity, r.BrandStatus, r.BrandFailure = str(brand, "identityStatus"), str(brand, "status"), str(brand, "failureReasons")
	_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET brand_identity = $2, brand_status = $3, brand_failure = $4, checked_at = now(), updated_at = now() WHERE org_id = $1`,
		org, r.BrandIdentity, r.BrandStatus, r.BrandFailure)
	return err
}

// readCampaign follows the campaign, an approved one too: the carriers can suspend or end it later, and texts then stop here.
func (s *server) readCampaign(ctx context.Context, org string, r *registration) error {
	campaign, err := s.reg.getCampaign(ctx, *r.CampaignID)
	if err != nil {
		return err
	}
	status, failure := campaignSays(campaign)
	if status == campaignSuspended && str(campaign, "failureReasons") == "" && !s.hasTextNumber(ctx, org) {
		failure = unusedCampaign
	}
	if !r.approved() || slices.Contains(campaignFailures, status) { // once approved, only a refusal changes that
		r.CampaignStatus, r.CampaignFail = status, failure
	}
	_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_status = $2, campaign_failure = $3, checked_at = now(), updated_at = now() WHERE org_id = $1`, org, r.CampaignStatus, r.CampaignFail)
	return err
}

// hasTextNumber says whether the agency has a number that sends texts. Telnyx pauses a campaign that has none for 15 days.
func (s *server) hasTextNumber(ctx context.Context, org string) bool {
	has := true // unknown: say nothing about it
	_ = s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM numbers WHERE org_id = $1 AND texts)`, org).Scan(&has)
	return has
}

func campaignSays(campaign map[string]any) (status, failure string) {
	status, failure = str(campaign, "campaignStatus"), str(campaign, "failureReasons")
	if str(campaign, "status") == "EXPIRED" {
		status = campaignEnded
	}
	if failure == "" && status == campaignSuspended {
		failure = "The carriers suspended the registration."
	} else if failure == "" && status == campaignEnded {
		failure = "The registration has ended with the carriers."
	}
	return status, failure
}

// brandCampaign is the campaign a brand already has; one the carriers turned down before we knew of it is ended.
func (s *server) brandCampaign(ctx context.Context, brand string) (campaign map[string]any, err error) {
	existing, err := s.reg.campaignsOf(ctx, brand)
	if err != nil {
		return nil, err
	}
	for _, c := range existing {
		switch status, _ := campaignSays(c); {
		case status == campaignEnded:
		case slices.Contains(campaignFailures, status): // turned down before we knew of it
			if err := s.reg.endCampaign(ctx, str(c, "campaignId")); err != nil && !saidNo(err) {
				return nil, err
			}
		case campaign == nil:
			campaign = c
		}
	}
	return campaign, nil
}

// registerCampaign makes the verified brand's campaign, or takes up the one an earlier request made when its answer never reached us.
// Such a one can take a while to show, so for some minutes it is only looked for.
func (s *server) registerCampaign(ctx context.Context, org string, r *registration) error {
	campaign, err := s.brandCampaign(ctx, *r.BrandID)
	if err != nil {
		return err
	}
	if campaign == nil {
		asked := r.campaignAsked
		if asked != nil && s.now().Sub(*asked) < campaignAnswers {
			return nil
		}
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_asked_at = $2 WHERE org_id = $1`, org, s.now()); err != nil {
			return err
		}
		campaign, err = s.reg.createCampaign(ctx, r.campaignBody())
		if saidNo(err) && asked != nil { // perhaps because they did make the one asked for before
			if found, lost := s.brandCampaign(ctx, *r.BrandID); lost == nil && found != nil {
				campaign, err = found, nil
			}
		}
		if saidNo(err) {
			log.Printf("WARN the campaign of %s: %v", org, err)
			r.CampaignStatus, r.CampaignFail = "TELNYX_FAILED", carrierDetail(err)
			_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_status = $2, campaign_failure = $3, campaign_asked_at = NULL, updated_at = now() WHERE org_id = $1`, org, r.CampaignStatus, r.CampaignFail)
			return err
		}
		if err != nil {
			return err
		}
	}
	id := str(campaign, "campaignId")
	if id == "" {
		return errors.New("the campaign came without an id")
	}
	r.CampaignID = &id
	r.CampaignStatus, r.CampaignFail = campaignSays(campaign)
	_, err = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET campaign_id = $2, campaign_status = $3, campaign_failure = $4, campaign_asked_at = NULL, updated_at = now() WHERE org_id = $1`, org, id, r.CampaignStatus, r.CampaignFail)
	return err
}

func (r *registration) campaignBody() map[string]any {
	words := r.Campaign // what we filled in is not saved as the owner's: a company registered later has another name
	words.fill(r.Business.DisplayName)
	body := map[string]any{"brandId": *r.BrandID, "usecase": individual, "description": words.Description, "messageFlow": words.MessageFlow,
		"sample1": words.Sample1, "sample2": words.Sample2, "subscriberOptin": true, "subscriberOptout": true, "subscriberHelp": true,
		"optinKeywords": "START,YES", "optoutKeywords": "STOP,STOPALL,UNSUBSCRIBE,CANCEL,END,QUIT", "helpKeywords": "HELP,INFO",
		"optoutMessage": r.Business.DisplayName + ": you will not get more texts from us. Reply START to text again.",
		"helpMessage":   r.Business.DisplayName + ": reply STOP to opt out. Questions: " + r.Business.Email + ".",
		"embeddedLink":  false, "embeddedPhone": false, "numberPool": false, "ageGated": false, "directLending": false, "termsAndConditions": true}
	if r.BrandEntity != individual { // several kinds of text: which ones, and an example of each
		body["usecase"], body["subUsecases"], body["sample3"] = "MIXED", []string{"CUSTOMER_CARE", "MARKETING"}, words.Sample3
	}
	if words.PrivacyLink != "" {
		body["privacyPolicyLink"] = words.PrivacyLink
	}
	if words.TermsLink != "" {
		body["termsAndConditionsLink"] = words.TermsLink
	}
	return body
}

// registrationEvent is a 10dlc.* webhook: the registration it is about is read again.
func (s *server) registrationEvent(ctx context.Context, ev event) error {
	var org string
	brand, campaign := ev.str("brandId"), ev.str("campaignId")
	err := s.st.db.QueryRow(ctx, `SELECT org_id::text FROM carrier_registrations WHERE ($1 <> '' AND $1 IN (brand_id, old_brand_id)) OR ($2 <> '' AND $2 IN (campaign_id, old_campaign_id))`, brand, campaign).Scan(&org)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	ctx, unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		return err
	}
	defer unlock()
	if ev.EventType == "10dlc.phone_number.update" {
		phone, status := e164(ev.str("phoneNumber")), numberStatus(ev)
		if phone != "" && status == "" && ev.str("type") == "DELETION" { // still on it after all: the next check takes it off again
			_, err := s.st.db.Exec(ctx, `UPDATE numbers SET campaign_id = $3, campaign_status = 'LEAVING' WHERE phone_number = $1 AND org_id = $2 AND NOT texts AND campaign_id IN ('', $3)`, phone, org, campaign)
			return err
		}
		if phone != "" && status != "" {
			_, _ = s.st.db.Exec(ctx, `UPDATE numbers SET campaign_status = $2 WHERE phone_number = $1 AND org_id = $3 AND campaign_id = $4`, phone, status, org, campaign)
		}
		if status == "DELETED" { // its place is free for a number refused for want of one
			_, _ = s.st.db.Exec(ctx, `UPDATE numbers SET campaign_refused_at = NULL WHERE org_id = $1 AND texts AND campaign_id = ''`, org)
		}
	}
	return s.advanceRegistration(ctx, org)
}

// advanceAll checks every registration still on its way, in case a webhook was missed, every agency with a number or an old campaign left
// to deal with, and once a day whether an approved campaign still stands.
func (s *server) advanceAll(ctx context.Context) {
	rows, err := s.st.db.Query(ctx, `SELECT r.org_id::text FROM carrier_registrations r WHERE r.brand_id IS NOT NULL AND (
			r.old_campaign_id IS NOT NULL
			OR (NOT (r.campaign_status = $1 OR r.campaign_status = ANY($2) OR r.brand_status = 'REGISTRATION_FAILED')
				AND (r.checked_at IS NULL OR r.checked_at < now() - interval '10 minutes'))
			OR (r.campaign_id IS NOT NULL AND r.campaign_status IN ($1, $3) AND (r.checked_at IS NULL OR r.checked_at < now() - interval '1 day'))
			OR (r.campaign_status = $1 AND `+numbersToDo+`))`, campaignLive, campaignFailures, campaignSuspended, settledOn, individual)
	if err != nil {
		log.Printf("WARN registrations: %v", err)
		return
	}
	orgs, _ := pgx.CollectRows(rows, pgx.RowTo[string])
	for _, org := range orgs {
		if ctx.Err() != nil {
			return
		}
		work, unlock, err := s.holdRegistration(ctx, org)
		if err == nil {
			err = s.advanceRegistration(work, org)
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
