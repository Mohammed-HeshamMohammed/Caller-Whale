package crm

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The dialer's answer goes to the sign-in service as it is, and only to it; a dialer that is not set, down or refusing is said so.
func TestPhoneCostsArePassedOn(t *testing.T) {
	status := http.StatusOK
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/phone-costs" || r.Header.Get("Authorization") != "Bearer dialer" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"currency":"USD","costs":[{"org_id":"a","month":"2026-12","cost_micros":19485000}],"numbers":[]}`))
	}))
	s := &server{cfg: config{agencyDataToken: "data", dialerToken: "dialer", dialerURL: dialer.URL}}
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/internal/v1/phone-costs", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.phoneCosts(w, req)
		return w
	}
	if w := ask("dialer"); w.Code != http.StatusUnauthorized {
		t.Errorf("another token: %d", w.Code)
	}
	if w := ask("data"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"cost_micros":19485000`) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	status = http.StatusInternalServerError
	if w := ask("data"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("a dialer that fails: %d", w.Code)
	}
	dialer.Close()
	if w := ask("data"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("a dialer that is down: %d", w.Code)
	}
	s.cfg.dialerURL = ""
	if w := ask("data"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("without a dialer: %d", w.Code)
	}
}
