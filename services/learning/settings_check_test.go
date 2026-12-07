package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// The settings check says whether learning is on, and answers only crm-core's token.
func TestTheSettingsCheckNamesWhatIsMissing(t *testing.T) {
	s := &server{token: strings.Repeat("t", 32)}
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/v1/settings-check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.handler().ServeHTTP(rec, req)
		return rec
	}
	if rec := ask("wrong"); rec.Code != 401 {
		t.Fatalf("another caller: %d", rec.Code)
	}
	if rec := ask(strings.Repeat("t", 32)); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"LEARNING_ENABLED"],"set":false`) {
		t.Fatalf("the check: %d %s", rec.Code, rec.Body.String())
	}
}
