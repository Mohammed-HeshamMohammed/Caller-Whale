package telnyx

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// What a person is told when Telnyx says no: a 503 with our words, since Cloudflare swaps a 502 for its own page, and the real reason
// when the account is blocked over billing.
func TestARefusalByTheCarrierReachesThePerson(t *testing.T) {
	for given, want := range map[string]string{
		`{"errors":[{"code":"billing_blocked","title":"Account blocked by billing","detail":"The account is blocked by billing and cannot be used for this operation."}]}`: "blocked Caller Whale's account over billing",
		`{"errors":[{"code":"10007","title":"Unexpected error","detail":"Something else."}]}`:                                                                              "Try again in a moment.",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(given))
		}))
		_, err := (&telnyx{base: srv.URL, key: "k", http: srv.Client()}).webrtcToken(t.Context(), "login")
		srv.Close()
		if err == nil {
			t.Fatal("not refused")
		}
		w := httptest.NewRecorder()
		writeError(w, carrierErr(err, "The carrier did not issue a calling token. Try again in a moment."))
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d %s", given, w.Code, w.Body)
		}
	}
}

// A CRM that says no is taken at its word; one that does not know the question yet (its new version is still to start) is asked again.
func TestOnlyTheCRMsOwnNoIsFinal(t *testing.T) {
	for body, final := range map[string]bool{`{"error":{"message":"You cannot reach that lead"}}`: true, "404 page not found\n": false} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(body))
		}))
		_, err := (&crmClient{base: srv.URL, token: "t", http: srv.Client()}).caller(t.Context(), "org", "user", "+15125550100")
		srv.Close()
		var refused errCRMRefused
		if err == nil || errors.As(err, &refused) != final {
			t.Errorf("%q: %v", body, err)
		}
	}
}
