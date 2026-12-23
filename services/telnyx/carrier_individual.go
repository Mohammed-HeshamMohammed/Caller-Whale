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
	"time"
)

const (
	individual     = "SOLE_PROPRIETOR"
	codesADay      = 5
	codeEvery      = time.Minute
	triesPerCode   = 5
	codeText       = "Caller Whale: your code to register for texting is @OTP_PIN@. It works for 24 hours."
	codeRightText  = "Caller Whale: your texting registration is confirmed."
	holdForAtMost  = 30 * time.Second
	practiceCode   = "123456" // the simulator's
	codeFailedText = "The carriers could not text the code: "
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

// holdRegistration lets one request or timer at a time work on an agency's registration.
func (s *server) holdRegistration(ctx context.Context, org string) (func(), error) {
	wait, cancel := context.WithTimeout(ctx, holdForAtMost)
	defer cancel()
	conn, err := s.st.db.Acquire(wait)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(wait, `SELECT pg_advisory_lock(hashtext('carrier:' || $1))`, org); err != nil {
		conn.Release()
		return nil, err
	}
	return func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock(hashtext('carrier:' || $1))`, org)
		conn.Release()
	}, nil
}

// textCode asks the carriers to text the code and keeps when, or why they could not. A failure is shown to the owner, who asks again.
func (s *server) textCode(ctx context.Context, org, brand string) error {
	now, failure := s.now(), ""
	if err := s.reg.sendCode(ctx, brand); err != nil {
		log.Printf("WARN the registration code of %s: %v", org, err)
		failure = codeFailedText + carrierDetail(err)
	}
	_, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET
			code_sends = CASE WHEN code_first_at > $2::timestamptz - interval '1 day' THEN code_sends + 1 ELSE 1 END,
			code_first_at = CASE WHEN code_first_at > $2::timestamptz - interval '1 day' THEN code_first_at ELSE $2 END,
			code_sent_at = CASE WHEN $3 = '' THEN $2 ELSE code_sent_at END, code_tries = CASE WHEN $3 = '' THEN 0 ELSE code_tries END,
			code_failure = $3, updated_at = now() WHERE org_id = $1`, org, now, failure)
	return err
}

// waitingForCode loads the registration for the owner's code; the registration is held until unlock.
func (s *server) waitingForCode(q *req) (*registration, func(), error) {
	if !isOwner(q.sc) {
		return nil, nil, forbidden("The owner confirms the agency's carrier registration.")
	}
	ctx := q.r.Context()
	unlock, err := s.holdRegistration(ctx, q.sc.orgID)
	if err != nil {
		return nil, nil, err
	}
	r, err := s.loadRegistration(ctx, q.sc.orgID)
	if err == nil && r.state() != "code_needed" {
		err = conflictErr("The registration is not waiting for a code.")
	}
	if err != nil {
		unlock()
		return nil, nil, err
	}
	return r, unlock, nil
}

// resendCarrierCode is POST /api/v1/carrier/code/resend: another code, a minute after the last at the earliest.
func (s *server) resendCarrierCode(q *req) error {
	r, unlock, err := s.waitingForCode(q)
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
	if err := s.textCode(q.r.Context(), q.sc.orgID, *r.BrandID); err != nil {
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
	r, unlock, err := s.waitingForCode(q)
	if err != nil {
		return err
	}
	defer unlock()
	ctx, org := q.r.Context(), q.sc.orgID
	if r.code.sentAt == nil {
		return conflictErr("No code has been sent yet. Ask for one first.")
	}
	if r.code.tries >= triesPerCode {
		return &apiError{http.StatusTooManyRequests, "too_many_tries", "That code was entered wrong too many times. Ask for a new one."}
	}
	if err := s.reg.confirmCode(ctx, *r.BrandID, code); err != nil {
		var no *refusal
		if !errors.As(err, &no) || no.status != http.StatusBadRequest && no.status != http.StatusUnprocessableEntity {
			log.Printf("WARN confirming the registration code of %s: %v", org, err)
			return &apiError{http.StatusBadGateway, "carrier", "The carriers could not check the code. Try again in a moment, or submit the registration again."}
		}
		if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET code_tries = code_tries + 1 WHERE org_id = $1`, org); err != nil {
			return err
		}
		return &apiError{http.StatusBadRequest, "wrong_code", "That code is wrong or has expired. Check it, or ask for a new one."}
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE carrier_registrations SET code_right_at = $2, code_failure = '', updated_at = now() WHERE org_id = $1`, org, s.now()); err != nil {
		return err
	}
	if err := s.advanceRegistration(ctx, org); err != nil {
		log.Printf("WARN registration of %s: %v", org, err)
	}
	return s.getCarrier(q)
}

// endOldCampaign ends the campaign an agency moved from once none of its numbers is on it, so it is no longer paid for.
func (s *server) endOldCampaign(ctx context.Context, org, campaign string) {
	var left bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM numbers WHERE org_id = $1 AND campaign_id = $2 AND campaign_status = ANY($3))`, org, campaign, onCampaign).Scan(&left); err != nil || left {
		return
	}
	var no *refusal
	if err := s.reg.endCampaign(ctx, campaign); err != nil && !(errors.As(err, &no) && no.status == http.StatusNotFound) {
		log.Printf("WARN ending the old campaign of %s: %v", org, err)
		return
	}
	_, _ = s.st.db.Exec(ctx, `UPDATE carrier_registrations SET old_brand_id = NULL, old_campaign_id = NULL, updated_at = now() WHERE org_id = $1`, org)
}
