package crm

// A phone number that goes from one agency to another (D444). Both owners agree: the one who has it makes a code, and the other types it in.
// Caller Whale's staff move one without a code. The phone service does it (services/telnyx, number_moves.go); this says who may.
//
//   PUT  /api/v1/phone-numbers/{phone}/move {on}   the owner makes a code for it, with a second step from the last 5 minutes; off: it stays
//   POST /api/v1/phone-numbers/receive {code}      the other agency's owner takes it, with a second step too
//   POST /api/v1/platform/agencies/{org}/phone-numbers/{phone}/move {to_org}   staff

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

func (s *server) numberMoveRoutes(mux *http.ServeMux) {
	mux.Handle("PUT /api/v1/phone-numbers/{phone}/move", s.member(s.offerPhoneNumber))
	mux.Handle("POST /api/v1/phone-numbers/receive", s.member(s.receivePhoneNumber))
	mux.Handle("POST /api/v1/platform/agencies/{org}/phone-numbers/{phone}/move", s.user(s.staffMovePhoneNumber))
}

var onlyOwnerMoves = forbidden("Only the agency's owner moves a phone number to or from another agency.")

func movePath(q *req) string { return "/" + url.PathEscape(q.r.PathValue("phone")) + "/move" }

func (s *server) offerPhoneNumber(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return onlyOwnerMoves
	}
	var ask struct {
		On bool `json:"on"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	method := http.MethodDelete
	if ask.On {
		if err := s.freshCode(q); err != nil {
			return err
		}
		method = http.MethodPut
	}
	return s.askPhoneNumbers(q, method, movePath(q), map[string]any{"org_id": q.sc.orgID, "staff": label(q.c)})
}

// receivePhoneNumber counts the number among those the agency may have without paying more, as one it takes new.
func (s *server) receivePhoneNumber(q *req) error {
	if !manages(q.sc) || !isOwner(q.sc) {
		return onlyOwnerMoves
	}
	included, err := s.mayTakeNumbers(q)
	if err != nil {
		return err
	}
	if err := s.freshCode(q); err != nil {
		return err
	}
	var ask struct {
		Code string `json:"code"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	ctx := q.r.Context()
	if included, err = s.mostNumbers(ctx, q.sc.orgID, included, false); err != nil {
		return err
	}
	return s.movePhoneNumber(q, "/receive", q.sc.orgID, map[string]any{"org_id": q.sc.orgID, "user_id": q.sc.userID, "staff": label(q.c), "included": included, "code": ask.Code})
}

func (s *server) staffMovePhoneNumber(q *req) error {
	if err := s.numberStaff(q, s.crossAgencyStaff); err != nil {
		return err
	}
	var ask struct {
		ToOrg string `json:"to_org"`
	}
	if err := readJSON(q.w, q.r, &ask); err != nil {
		return err
	}
	from := q.r.PathValue("org")
	if !validID(ask.ToOrg) || ask.ToOrg == from {
		return bad("Choose another agency for the number.")
	}
	members, err := s.rules.members(q.r.Context(), ask.ToOrg)
	if err != nil {
		return err
	}
	owner := ownerAmong(members)
	if owner == "" {
		return bad("That agency has no owner yet, so nobody would answer the number.")
	}
	return s.movePhoneNumber(q, movePath(q)+"-to", ask.ToOrg, map[string]any{"org_id": from, "to_org": ask.ToOrg, "user_id": owner, "staff": label(q.c)})
}

// movePhoneNumber asks for the move and tells the owner who loses the number, and with staff also the one who gets it.
func (s *server) movePhoneNumber(q *req, path, to string, ask map[string]any) error {
	status, out, err := s.phoneService(q, http.MethodPost, path, ask)
	if err != nil {
		return err
	}
	var done struct {
		Phone   string `json:"phone_number"`
		From    string `json:"from_org"`
		Arrived bool   `json:"arrived"`
	}
	if (status != http.StatusOK && status != http.StatusAccepted) || json.Unmarshal(out, &done) != nil || done.Phone == "" {
		writeJSON(q.w, status, out)
		return nil
	}
	ctx := context.WithoutCancel(q.r.Context()) // it is done, also when the page is closed
	when := " moved to "
	if !done.Arrived {
		when = " is moving to "
	}
	s.tellOwners(ctx, done.From, "Your phone number "+done.Phone+when+s.agencyName(ctx, to)+". Its calls and texts go there from then on.")
	if ask["to_org"] != nil {
		s.tellOwners(ctx, to, "Caller Whale gave your agency the phone number "+done.Phone+", from "+s.agencyName(ctx, done.From)+".")
	}
	writeJSON(q.w, status, map[string]any{"phone_number": done.Phone, "arrived": done.Arrived, "from": s.agencyName(ctx, done.From)})
	return nil
}

func (s *server) agencyName(ctx context.Context, org string) string {
	var name string
	if err := s.st.db.QueryRow(ctx, `SELECT name FROM orgs WHERE id = $1`, org).Scan(&name); err != nil || name == "" {
		return "another agency"
	}
	return name
}
