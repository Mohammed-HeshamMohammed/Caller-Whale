package crm

// Phone numbers, for Caller Whale's staff (D436): they buy them, give them to agencies and take them back. The phone service does it; this
// says who may. Every member of staff with a second step sees an agency's numbers; the owner, cofounder and system admins change them,
// since buying one spends Caller Whale's money.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"
)

func (s *server) staffNumberRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/agencies/{org}/phone-numbers", s.user(func(q *req) error {
		return s.phoneNumbers(q, s.staff, http.MethodGet, "?org="+url.QueryEscape(q.r.PathValue("org")))
	}))
	mux.Handle("GET /api/v1/platform/agencies/{org}/phone-numbers/{phone}/calls", s.user(func(q *req) error {
		ask := url.Values{"org": {q.r.PathValue("org")}}
		if after := q.r.URL.Query().Get("after"); after != "" {
			ask.Set("after", after)
		}
		return s.phoneNumbers(q, s.staff, http.MethodGet, "/"+url.PathEscape(q.r.PathValue("phone"))+"/calls?"+ask.Encode())
	}))
	mux.Handle("GET /api/v1/platform/phone-numbers/for-sale", s.user(func(q *req) error {
		return s.phoneNumbers(q, s.crossAgencyStaff, http.MethodGet, "/for-sale?"+numberSearch(q, url.Values{}))
	}))
	mux.Handle("POST /api/v1/platform/agencies/{org}/phone-numbers", s.user(func(q *req) error {
		return s.phoneNumbers(q, s.crossAgencyStaff, http.MethodPost, "/buy")
	}))
	mux.Handle("PUT /api/v1/platform/agencies/{org}/phone-numbers/{phone}", s.user(func(q *req) error {
		return s.phoneNumbers(q, s.crossAgencyStaff, http.MethodPut, "/"+url.PathEscape(q.r.PathValue("phone")))
	}))
	mux.Handle("DELETE /api/v1/platform/agencies/{org}/phone-numbers/{phone}", s.user(func(q *req) error {
		return s.phoneNumbers(q, s.crossAgencyStaff, http.MethodPost, "/"+url.PathEscape(q.r.PathValue("phone"))+"/take-back")
	}))
	mux.Handle("PUT /api/v1/platform/agencies/{org}/phone-numbers/{phone}/lock", s.user(s.lockPhoneNumber))
}

// numberStaff is whether this member of staff may, with their second step.
func (s *server) numberStaff(q *req, may func(*req) error) error {
	if err := may(q); err != nil {
		return err
	}
	if !q.c.SecondFactor {
		return &apiError{http.StatusForbidden, "second_step_required", "Pass your second sign-in step first."}
	}
	if org := q.r.PathValue("org"); org != "" && !validID(org) {
		return bad("Choose a valid agency.")
	}
	return nil
}

// phoneNumbers asks the phone service, once this person may, and passes its answer on as it is. The agency is the one in the address
// and who asks is the person signed in, whatever the body says.
func (s *server) phoneNumbers(q *req, may func(*req) error, method, path string) error {
	if err := s.numberStaff(q, may); err != nil {
		return err
	}
	var ask map[string]any
	if method != http.MethodGet {
		ask = map[string]any{}
		if q.r.Method != http.MethodDelete {
			if err := readJSON(q.w, q.r, &ask); err != nil {
				return err
			}
		}
		ask["org_id"], ask["staff"] = q.r.PathValue("org"), label(q.c)
	}
	return s.askPhoneNumbers(q, method, path, ask)
}

func (s *server) askPhoneNumbers(q *req, method, path string, ask map[string]any) error {
	status, out, err := s.phoneService(q, method, path, ask)
	if err == nil {
		writeJSON(q.w, status, out)
	}
	return err
}

// phoneService makes one request about numbers to the phone service. The caller has checked that the person may, and names the agency.
func (s *server) phoneService(q *req, method, path string, ask map[string]any) (int, json.RawMessage, error) {
	status, out, err := s.askPhoneService(q.r.Context(), method, path, ask)
	if err == nil && method != http.MethodGet && status == http.StatusOK {
		log.Printf("INFO phone numbers: %s for %v by %s", q.r.Method, ask["org_id"], q.c.Sub) // which number is in the phone service's own history
	}
	return status, out, err
}

func (s *server) askPhoneService(ctx context.Context, method, path string, ask map[string]any) (int, json.RawMessage, error) {
	away := &apiError{http.StatusServiceUnavailable, "dialer_unavailable", "The phone service cannot be reached. Try again in a moment."}
	if s.cfg.dialerURL == "" || s.cfg.dialerToken == "" {
		return 0, nil, away
	}
	var body io.Reader
	if ask != nil {
		b, _ := json.Marshal(ask)
		body = bytes.NewReader(b)
	}
	r, err := http.NewRequestWithContext(ctx, method, s.cfg.dialerURL+"/internal/v1/numbers"+path, body)
	if err != nil {
		return 0, nil, away
	}
	r.Header.Set("Authorization", "Bearer "+s.cfg.dialerToken)
	res, err := (&http.Client{Timeout: 50 * time.Second}).Do(r) // buying may take the phone service 45
	if err != nil {
		log.Printf("WARN phone numbers: %v", err)
		if method == http.MethodPost {
			away.message = "The phone service did not say whether the numbers were bought. Look at the numbers here again before buying more."
		}
		return 0, nil, away
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil || !json.Valid(out) || res.StatusCode == http.StatusUnauthorized {
		log.Printf("WARN phone numbers: the phone service answered %d", res.StatusCode)
		return 0, nil, away
	}
	return res.StatusCode, json.RawMessage(out), nil
}
