package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The settings check names what is missing, never a value, and answers only the sign-in service.
func TestTheSettingsCheckNamesWhatIsMissing(t *testing.T) {
	cfg := Config{SMTP: SMTP{Host: "smtp.example.com", Port: "587", From: "hello@example.com"}, VAPIDPublic: "pub", VAPIDPrivate: "secret-value"}
	s := newServer(map[string][]string{"auth": {"auth-token-auth-token-auth"}, "core-api": {"core-token-core-token-core"}}, nil, true)
	s.settings = settingsOf(cfg)
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/v1/settings-check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.mux().ServeHTTP(rec, req)
		return rec
	}
	if rec := ask("core-token-core-token-core"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another caller: %d", rec.Code)
	}
	rec := ask("auth-token-auth-token-auth")
	var got struct {
		Service  string         `json:"service"`
		Settings []settingCheck `json:"settings"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Service != service {
		t.Fatalf("the sign-in service: %d %s", rec.Code, rec.Body.String())
	}
	set := map[string]bool{}
	for _, item := range got.Settings {
		set[item.Names[0]] = item.Set
	}
	if !set["NOTIFY_SMTP_HOST"] || !set["VAPID_PUBLIC_KEY"] || set["NOTIFY_TELNYX_API_KEY"] || set["DATABASE_URL"] {
		t.Errorf("what is set: %v", set)
	}
	if body := rec.Body.String(); strings.Contains(body, "secret-value") || strings.Contains(body, "smtp.example.com") {
		t.Errorf("a value was given away: %s", body)
	}
}
