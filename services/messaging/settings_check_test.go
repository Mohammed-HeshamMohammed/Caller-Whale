package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The settings check names what is missing, never a value, and answers only the sign-in service.
func TestTheSettingsCheckNamesWhatIsMissing(t *testing.T) {
	s := &server{cfg: config{authURL: "http://auth:8101", authToken: "auth-token-auth-token-auth-token", liveSecret: "live-secret-value"}}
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
	rec := ask("auth-token-auth-token-auth-token")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"PERSONAL_DATABASE_URL"],"set":false`) || !strings.Contains(body, `"AUTH_TOKEN"],"set":true`) {
		t.Fatalf("the check: %d %s", rec.Code, body)
	}
	if strings.Contains(body, "live-secret-value") || strings.Contains(body, "auth-token-auth") {
		t.Errorf("a value was given away: %s", body)
	}
}
