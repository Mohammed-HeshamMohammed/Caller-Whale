package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The settings check says whether the AI key is there, never the key, and answers only Caller Whale's own services.
func TestTheSettingsCheckNamesWhatIsMissing(t *testing.T) {
	s := &server{agentToken: strings.Repeat("a", 32), ai: newAI("http://ai", "sk-secret-value", "m", "https://callerwhale.com")}
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/v1/settings-check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.settingsCheck(rec, req)
		return rec
	}
	if rec := ask("wrong"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another caller: %d", rec.Code)
	}
	rec := ask(strings.Repeat("a", 32))
	if body := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(body, `"set":true`) || strings.Contains(body, "sk-secret-value") {
		t.Fatalf("the check: %d %s", rec.Code, body)
	}
}
