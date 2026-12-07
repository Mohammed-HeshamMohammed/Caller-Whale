package telnyx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The settings check names what is missing, never a value, and answers only crm-core.
func TestTheSettingsCheckNamesWhatIsMissing(t *testing.T) {
	s := &server{cfg: config{crmToken: strings.Repeat("c", 32), apiKey: "KEY-secret-value", sipConnectionID: "123", carrierCheck: true}}
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/internal/v1/settings-check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.settingsCheck(rec, req)
		return rec
	}
	if rec := ask("wrong"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another caller: %d", rec.Code)
	}
	rec := ask(strings.Repeat("c", 32))
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"TELNYX_SIP_CONNECTION_ID"],"set":true`) || !strings.Contains(body, `"BILLING_TOKEN"],"set":false`) {
		t.Fatalf("the check: %d %s", rec.Code, body)
	}
	if strings.Contains(body, "KEY-secret-value") {
		t.Errorf("a value was given away: %s", body)
	}
}
