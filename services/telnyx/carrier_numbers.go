package telnyx

// The agency's texting numbers on its campaign (carrier.go): all of a company's, one of an individual's, since the carriers allow no
// more. What Telnyx says about a number is what counts, so after a refusal or an unfinished answer it is asked where the number is.
//
//   POST /v2/10dlc/phone_number_campaigns {phoneNumber, campaignId}   puts a number on a campaign
//   PUT .../{phoneNumber} moves it to another; GET reads campaignId and assignmentStatus; DELETE takes it off

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

var (
	onCampaign = []string{"ADDED", "ASSIGNED", "PENDING"} // a number's campaign_status once the carriers have it
	settledOn  = []string{"ADDED", "ASSIGNED"}
	holdsPlace = append([]string{leaving}, onCampaign...)
)

// leaving is the campaign_status of a number that is being taken off its campaign: it still has its place there.
const leaving = "LEAVING"

// refusedLately keeps a number the carriers just refused from being sent again at once: some, like toll-free ones, are never taken.
const refusedLately = `coalesce(n.campaign_refused_at > now() - interval '6 hours', false)`

// numbersToDo: the agency has a texting number to put on its campaign, or one whose texts were turned off to take from it. $4 is
// settledOn and $5 the individual, who needs one number.
const numbersToDo = `(EXISTS (SELECT 1 FROM numbers n WHERE n.org_id = r.org_id AND NOT n.texts AND n.campaign_id <> '')
	OR EXISTS (SELECT 1 FROM numbers n WHERE n.org_id = r.org_id AND n.texts AND NOT (n.campaign_id = r.campaign_id AND n.campaign_status = ANY($4)) AND NOT ` + refusedLately + `)
		AND NOT (r.brand_entity = $5 AND EXISTS (SELECT 1 FROM numbers n WHERE n.org_id = r.org_id AND n.texts AND n.campaign_id = r.campaign_id AND n.campaign_status = ANY($4))))`

func (t *telnyx) assignNumber(ctx context.Context, phone, campaign string) (on, status string, err error) {
	return t.numberCampaign(ctx, http.MethodPost, "", map[string]any{"phoneNumber": phone, "campaignId": campaign})
}
func (t *telnyx) moveNumber(ctx context.Context, phone, campaign string) (on, status string, err error) {
	return t.numberCampaign(ctx, http.MethodPut, "/"+phone, map[string]any{"phoneNumber": phone, "campaignId": campaign})
}
func (t *telnyx) getNumber(ctx context.Context, phone string) (on, status string, err error) {
	return t.numberCampaign(ctx, http.MethodGet, "/"+phone, nil)
}
func (t *telnyx) releaseNumber(ctx context.Context, phone string) (status string, err error) {
	_, status, err = t.numberCampaign(ctx, http.MethodDelete, "/"+phone, nil)
	return status, err
}
func (t *telnyx) numberCampaign(ctx context.Context, method, path string, body any) (on, status string, err error) {
	out, err := t.tenDLC(ctx, method, "/10dlc/phone_number_campaigns"+path, body)
	return str(out, "campaignId"), str(out, "assignmentStatus"), err
}

type textNumber struct {
	phone, campaign, status string
	texts, refused          bool // refused: just now, by the carriers
}

func (n textNumber) on(campaign string) bool {
	return n.campaign == campaign && slices.Contains(onCampaign, n.status)
}

// assignNumbers puts the agency's texting numbers on the campaign in force and takes off those whose texts were turned off. Once they
// are all on the approved one, the campaign the agency moved from is ended.
func (s *server) assignNumbers(ctx context.Context, org string, r *registration) {
	campaign, one := r.inForce()
	if campaign == "" {
		return
	}
	rows, err := s.st.db.Query(ctx, `SELECT n.phone_number, n.campaign_id, n.campaign_status, n.texts, `+refusedLately+` FROM numbers n
		WHERE n.org_id = $1 AND (n.texts OR n.campaign_id <> '')
		ORDER BY n.texts, (n.campaign_id = $2 AND n.campaign_status = ANY($3)) DESC, n.is_default DESC, n.created_at`, org, campaign, onCampaign)
	if err != nil {
		log.Printf("WARN reading the numbers of %s: %v", org, err)
		return
	}
	numbers, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (n textNumber, err error) {
		return n, row.Scan(&n.phone, &n.campaign, &n.status, &n.texts, &n.refused)
	})
	if err != nil {
		log.Printf("WARN reading the numbers of %s: %v", org, err)
		return
	}
	freed := false // an individual's one place, just now: a number refused for want of it is tried at once
	for _, n := range numbers {
		here := n.campaign == campaign
		if !n.texts {
			off := s.takeOff(ctx, n)
			if one && here && !off {
				break // it still has the place
			}
			freed = freed || one && here
			continue
		}
		if n.status == "PENDING" || n.status == leaving {
			s.whereIs(ctx, &n, campaign, n.status == "PENDING" && here)
			if n.status == leaving { // its texts were turned on again before it was off: it is put back once it is
				if one && here {
					break
				}
				continue
			}
		}
		answered := true
		if !n.on(campaign) && (!n.refused || freed) {
			answered = s.putOn(ctx, &n, campaign, r)
		}
		if one && (n.on(campaign) || !answered) { // without an answer it may have the place: the next check asks
			break
		}
	}
	if r.approved() && r.oldCampaign != nil {
		s.endOldCampaign(ctx, org, *r.oldCampaign, campaign)
	}
}

// takeOff takes a number whose texts were turned off from its campaign, so an individual's one place is free for another. False: it is
// not off yet, for all we know.
func (s *server) takeOff(ctx context.Context, n textNumber) bool {
	if slices.Contains(holdsPlace, n.status) {
		status, err := s.reg.releaseNumber(ctx, n.phone)
		if err != nil && !isGone(err) {
			log.Printf("WARN taking %s off its campaign: %v", maskNumber(n.phone), err)
			if on, _, err := s.reg.getNumber(ctx, n.phone); !isGone(err) && (err != nil || on == n.campaign) {
				return false
			}
		} else if err == nil && status == "PENDING_UNASSIGNMENT" {
			n.status = leaving
			s.saveNumber(ctx, n)
			return false
		}
	}
	n.campaign, n.status = "", ""
	s.saveNumber(ctx, n)
	return true
}

// putOn puts a number on the campaign, from another one if it is on one. False: the carriers did not answer, so nothing is known.
func (s *server) putOn(ctx context.Context, n *textNumber, campaign string, r *registration) bool {
	var on, status string
	var err error
	if n.campaign == "" {
		on, status, err = s.reg.assignNumber(ctx, n.phone, campaign)
	} else {
		on, status, err = s.reg.moveNumber(ctx, n.phone, campaign)
		// One left on a campaign that has ended is put on afresh. While the old campaign lives, a number is never taken off it first.
		if saidNo(err) && (isGone(err) || r.oldCampaign == nil || n.campaign != *r.oldCampaign) {
			_, _ = s.reg.releaseNumber(ctx, n.phone)
			on, status, err = s.reg.assignNumber(ctx, n.phone, campaign)
		}
	}
	switch {
	case err == nil:
		s.isOn(ctx, n, cmp.Or(on, campaign), status, campaign, true)
		return true
	case saidNo(err):
		log.Printf("WARN putting %s on the campaign: %v", maskNumber(n.phone), err)
		unknown := n.campaign == ""
		answered := s.whereIs(ctx, n, campaign, true)
		if answered && unknown && n.campaign != "" && n.campaign != campaign {
			return s.putOn(ctx, n, campaign, r) // it is on another one: moved from there
		}
		return answered
	}
	log.Printf("WARN putting %s on the campaign, no answer: %v", maskNumber(n.phone), err)
	return false
}

// whereIs asks Telnyx which campaign a number is on and keeps the answer. asked: it was to be put on this campaign, so if it is not
// there, it was refused. False: Telnyx did not answer.
func (s *server) whereIs(ctx context.Context, n *textNumber, campaign string, asked bool) bool {
	on, status, err := s.reg.getNumber(ctx, n.phone)
	if isGone(err) {
		on, status, err = "", "FAILED_ASSIGNMENT", nil
	}
	if err != nil {
		log.Printf("WARN reading the campaign of %s: %v", maskNumber(n.phone), err)
		return false
	}
	s.isOn(ctx, n, on, status, campaign, asked)
	return true
}

// isOn keeps what Telnyx says about a number.
func (s *server) isOn(ctx context.Context, n *textNumber, on, status, campaign string, asked bool) {
	switch status {
	case "FAILED_ASSIGNMENT":
		n.campaign, n.status = "", "FAILED"
	case "PENDING_ASSIGNMENT":
		n.campaign, n.status = on, "PENDING"
	case "PENDING_UNASSIGNMENT":
		n.campaign, n.status = on, leaving
	default:
		n.campaign, n.status = on, "ASSIGNED"
	}
	n.refused = asked && n.status != leaving && !n.on(campaign)
	s.saveNumber(ctx, *n)
}

func (s *server) saveNumber(ctx context.Context, n textNumber) {
	if _, err := s.st.db.Exec(ctx, `UPDATE numbers SET campaign_id = $2, campaign_status = $3, campaign_refused_at = CASE WHEN $4 THEN now() END WHERE phone_number = $1`,
		n.phone, n.campaign, n.status, n.refused); err != nil {
		log.Printf("WARN saving the campaign of %s: %v", maskNumber(n.phone), err)
	}
}

// registerNumber follows a number the agency just got or changed: on its campaign, or off it.
func (s *server) registerNumber(ctx context.Context, org string) {
	r, err := s.loadRegistration(ctx, org)
	if err != nil {
		return
	}
	if campaign, _ := r.inForce(); campaign == "" {
		return // advanceRegistration puts it on once there is one
	}
	ctx, unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		log.Printf("WARN registering the numbers of %s: %v", org, err) // advanceAll does it
		return
	}
	defer unlock()
	if r, err = s.loadRegistration(ctx, org); err == nil {
		s.assignNumbers(ctx, org, r)
	}
}

// numberStatus is what a 10dlc.phone_number.update says: "success" or "failed" of putting the number on the campaign or taking it off,
// or its status with the carriers (ADDED, PENDING, FAILED, DELETED). After a failure Telnyx is asked where the number is now.
func numberStatus(ev event) string {
	status := strings.ToUpper(ev.str("status"))
	switch {
	case status == "FAILED" && ev.str("type") == "DELETION":
		return ""
	case status == "FAILED":
		return "PENDING"
	case ev.str("type") == "ASSIGNMENT" && status == "SUCCESS":
		return "ASSIGNED"
	case ev.str("type") == "DELETION" && status == "SUCCESS":
		return "DELETED"
	}
	return status
}
