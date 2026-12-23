package telnyx

// Registering for texts as an individual: someone without an EIN (Telnyx's Sole Proprietor brands, read 2026-12-23). The carriers text
// a code to their mobile; the brand is verified once the owner enters it here. They allow one campaign, one number and three such
// brands per mobile. When the agency becomes a company it is registered as a new brand, and the old campaign goes on carrying its
// texts until the new one is approved and the numbers have moved.
//
//   POST /v2/10dlc/brand/{brandId}/smsOtp {pinSms, successSms}      texts the code; it works for 24 hours
//   PUT /v2/10dlc/brand/{brandId}/smsOtp {otpPin}                   204 when it is right, 400 when wrong or expired

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	individual     = "SOLE_PROPRIETOR"
	codesADay      = 5
	codeEvery      = time.Minute
	triesPerCode   = 5
	codeText       = "Caller Whale: your code to register for texting is @OTP_PIN@. It works for 24 hours."
	codeRightText  = "Caller Whale: your texting registration is confirmed."
	practiceCode   = "123456" // the simulator's
	codeFailedText = "The carriers could not text the code: "
	codeMaybeText  = "The carriers did not answer, so the code may not arrive. If it does not, ask for a new one in a minute."
)

func (t *telnyx) sendCode(ctx context.Context, brand string) error {
	return t.do(ctx, http.MethodPost, "/10dlc/brand/"+brand+"/smsOtp", map[string]any{"pinSms": codeText, "successSms": codeRightText}, "", nil)
}
func (t *telnyx) confirmCode(ctx context.Context, brand, code string) error {
	return t.do(ctx, http.MethodPut, "/10dlc/brand/"+brand+"/smsOtp", map[string]any{"otpPin": code}, "", nil)
}

// textedCode is where the code stands; the code itself is never kept.
type textedCode struct {
	sentAt, firstAt, rightAt *time.Time
	sends, tries             int
	failure                  string
}

// mayStart limits the day's codes, so a registration cannot be used to flood someone's phone.
func (c textedCode) mayStart(now time.Time) error {
	if c.firstAt != nil && now.Sub(*c.firstAt) < 24*time.Hour && c.sends >= codesADay {
		return &apiError{http.StatusTooManyRequests, "too_many_codes", "That is the most codes for one day. Try again tomorrow."}
	}
	return nil
}

// codeView is what the owner sees of the code while one is needed: where it went (the last four digits) and when.
func (r *registration) codeView() map[string]any {
	if r.state() != "code_needed" {
		return nil
	}
	return map[string]any{"to": maskNumber(e164(r.Business.Phone)), "sent_at": r.code.sentAt, "failure": r.code.failure}
}

const (
	holdForAtMost = 20 * time.Second // how long a request waits for its turn
	stepAtMost    = 3 * time.Minute  // how long the work may then take
)

// registrationsHeld limits how many database connections the registrations being worked on may keep, out of the pool's 16.
var registrationsHeld = make(chan struct{}, 4)

// holdRegistration lets one request or timer at a time work on an agency's registration. Those waiting keep no connection meanwhile.
// The work gets its own context: once the carriers are being asked, it goes on when whoever asked hangs up, so no answer is lost.
func (s *server) holdRegistration(ctx context.Context, org string) (context.Context, func(), error) {
	wait, cancel := context.WithTimeout(ctx, holdForAtMost)
	defer cancel()
	for {
		conn, err := s.tryHold(wait, org)
		if conn != nil {
			work, done := context.WithTimeout(context.WithoutCancel(ctx), stepAtMost)
			return work, func() {
				done()
				_, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext('carrier:' || $1))`, org)
				conn.Release()
				<-registrationsHeld
			}, nil
		}
		if err != nil && wait.Err() == nil {
			return nil, nil, err
		}
		select {
		case <-wait.Done():
			return nil, nil, conflictErr("The registration is being worked on. Try again in a moment.")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// tryHold takes the agency's lock if it is free. No connection and no error: it is not.
func (s *server) tryHold(ctx context.Context, org string) (*pgxpool.Conn, error) {
	select {
	case registrationsHeld <- struct{}{}:
	default:
		return nil, nil
	}
	conn, err := s.st.db.Acquire(ctx)
	if err == nil {
		var got bool
		if err = conn.QueryRow(ctx, `SELECT pg_try_advisory_lock(hashtext('carrier:' || $1))`, org).Scan(&got); err == nil && got {
			return conn, nil
		}
		conn.Release()
	}
	<-registrationsHeld
	return nil, err
}

// textCode asks the carriers to text the code and keeps when, or why they could not. A failure is shown to the owner, who asks again.
func (s *server) textCode(ctx context.Context, org, brand string) error {
	sent, failure := true, ""
	if err := s.reg.sendCode(ctx, brand); err != nil {
		log.Printf("WARN the registration code of %s: %v", org, err)
		if sent, failure = !saidNo(err), codeMaybeText; !sent {
			failure = codeFailedText + carrierDetail(err)
		}
	}
	_, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET
			code_sends = CASE WHEN code_first_at > $2::timestamptz - interval '1 day' THEN code_sends + 1 ELSE 1 END,
			code_first_at = CASE WHEN code_first_at > $2::timestamptz - interval '1 day' THEN code_first_at ELSE $2 END,
			code_sent_at = CASE WHEN $4 THEN $2 ELSE code_sent_at END, code_tries = CASE WHEN $4 THEN 0 ELSE code_tries END,
			code_failure = $3, updated_at = now() WHERE org_id = $1`, org, s.now(), failure, sent)
	return err
}

// correctIndividual sends the corrected details of an individual whose mobile is the same, and another code: the carriers allow three
// brands per mobile, so a new one is registered only if they do not take the correction.
func (s *server) correctIndividual(ctx context.Context, sc scope, r *registration, registered business) error {
	if err := r.code.mayStart(s.now()); err != nil {
		return err
	}
	if r.Business != registered {
		if _, err := s.reg.updateBrand(ctx, *r.BrandID, r.Business.brandBody()); saidNo(err) {
			log.Printf("WARN correcting the brand of %s: %v", sc.orgID, err)
			return s.registerBrand(ctx, sc, r)
		} else if err != nil {
			return notTaken(sc.orgID, err)
		}
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET business = $2, campaign = $3, submitted_by = $4, submitted_at = now(), updated_at = now() WHERE org_id = $1`,
		sc.orgID, mustJSON(r.Business), mustJSON(r.Campaign), sc.userID); err != nil {
		return err
	}
	if r.code.sentAt != nil && s.now().Sub(*r.code.sentAt) < codeEvery {
		return nil // the code just sent still works
	}
	return s.textCode(ctx, sc.orgID, *r.BrandID)
}

// waitingForCode loads the registration for the owner's code; the registration is held until unlock.
func (s *server) waitingForCode(q *req) (context.Context, *registration, func(), error) {
	if !isOwner(q.sc) {
		return nil, nil, nil, forbidden("The owner confirms the agency's carrier registration.")
	}
	ctx, unlock, err := s.holdRegistration(q.r.Context(), q.sc.orgID)
	if err != nil {
		return nil, nil, nil, err
	}
	r, err := s.loadRegistration(ctx, q.sc.orgID)
	if err == nil && r.state() != "code_needed" {
		err = conflictErr("The registration is not waiting for a code.")
	}
	if err != nil {
		unlock()
		return nil, nil, nil, err
	}
	return ctx, r, unlock, nil
}

// resendCarrierCode is POST /api/v1/carrier/code/resend: another code, a minute after the last at the earliest.
func (s *server) resendCarrierCode(q *req) error {
	ctx, r, unlock, err := s.waitingForCode(q)
	if err != nil {
		return err
	}
	defer unlock()
	if r.code.sentAt != nil && s.now().Sub(*r.code.sentAt) < codeEvery {
		return &apiError{http.StatusTooManyRequests, "code_just_sent", "A code was just sent. Wait a minute before asking for another."}
	}
	if err := r.code.mayStart(s.now()); err != nil {
		return err
	}
	if err := s.textCode(ctx, q.sc.orgID, *r.BrandID); err != nil {
		return err
	}
	return s.getCarrier(q)
}

// confirmCarrierCode is POST /api/v1/carrier/code {code}: the owner enters the code; the campaign follows.
func (s *server) confirmCarrierCode(q *req) error {
	var body struct {
		Code string `json:"code"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	code := nonDigits.ReplaceAllString(body.Code, "")
	if len(code) < 4 || len(code) > 10 {
		return bad("Enter the code from the text message.")
	}
	ctx, r, unlock, err := s.waitingForCode(q)
	if err != nil {
		return err
	}
	defer unlock()
	org := q.sc.orgID
	if r.code.sentAt == nil {
		return conflictErr("No code has been sent yet. Ask for one first.")
	}
	if r.code.tries >= triesPerCode {
		return &apiError{http.StatusTooManyRequests, "too_many_tries", "That code was entered wrong too many times. Ask for a new one."}
	}
	if err := s.reg.confirmCode(ctx, *r.BrandID, code); err != nil {
		// A right code whose answer was lost is refused the second time; the brand says whether it was taken.
		if read := s.readBrand(ctx, org, r); read != nil || !r.verified() {
			var no *refusal
			if !errors.As(err, &no) || no.status != http.StatusBadRequest && no.status != http.StatusUnprocessableEntity {
				log.Printf("WARN confirming the registration code of %s: %v", org, err)
				return &apiError{http.StatusServiceUnavailable, "carrier", "The carriers could not check the code. Try again in a moment."}
			}
			if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET code_tries = code_tries + 1 WHERE org_id = $1`, org); err != nil {
				return err
			}
			return &apiError{http.StatusBadRequest, "wrong_code", "That code is wrong or has expired. Check it, or ask for a new one."}
		}
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET code_right_at = $2, code_failure = '', updated_at = now() WHERE org_id = $1`, org, s.now()); err != nil {
		return err
	}
	if err := s.advanceRegistration(ctx, org); err != nil {
		log.Printf("WARN registration of %s: %v", org, err)
	}
	return s.getCarrier(q)
}

// checkOldCampaign stops counting on the campaign an agency is moving from once the carriers have ended or suspended it: nothing here
// would use it again, so it is ended for good.
func (s *server) checkOldCampaign(ctx context.Context, org string, r *registration) {
	campaign, err := s.reg.getCampaign(ctx, *r.oldCampaign)
	if err != nil && !isGone(err) {
		log.Printf("WARN reading the old campaign of %s: %v", org, err)
		return
	}
	if status, _ := campaignSays(campaign); err == nil && !slices.Contains(campaignFailures, status) {
		return
	}
	log.Printf("WARN the old campaign of %s has ended with the carriers", org)
	if s.forgetOldCampaign(ctx, org, *r.oldCampaign) {
		r.oldBrand, r.oldCampaign = nil, nil
	}
}

// endOldCampaign ends the campaign an agency moved from, so it is no longer paid for: once no number is on it, and the texting numbers
// are on the new one. Those the carriers do not take, like toll-free ones, are on neither and do not keep it, if at least one is.
func (s *server) endOldCampaign(ctx context.Context, org, old, now string) {
	var left int
	var texting, moved bool
	if err := s.st.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE campaign_id = $2 AND campaign_status = ANY($4)
				OR texts AND NOT (campaign_id = $3 AND campaign_status = ANY($5)) AND NOT (campaign_id = '' AND campaign_status = 'FAILED')),
			coalesce(bool_or(texts), false), coalesce(bool_or(texts AND campaign_id = $3 AND campaign_status = ANY($5)), false)
		FROM numbers WHERE org_id = $1`, org, old, now, holdsPlace, settledOn).Scan(&left, &texting, &moved); err != nil {
		log.Printf("WARN the old campaign of %s: %v", org, err)
		return
	}
	if left > 0 || texting && !moved {
		log.Printf("INFO the old campaign of %s stays: its numbers are not all on the new one yet", org)
		return
	}
	s.forgetOldCampaign(ctx, org, old)
}

func (s *server) forgetOldCampaign(ctx context.Context, org, old string) bool {
	if err := s.reg.endCampaign(ctx, old); err != nil && !isGone(err) {
		log.Printf("WARN ending the old campaign of %s: %v", org, err)
		if !saidNo(err) {
			return false
		}
	}
	_, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET old_brand_id = NULL, old_campaign_id = NULL, updated_at = now() WHERE org_id = $1`, org)
	return err == nil
}
