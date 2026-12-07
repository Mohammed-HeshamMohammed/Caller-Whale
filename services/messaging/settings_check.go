package main

// The settings check (CRM-48): which of this service's optional settings are missing and what is off without them, by name, never a
// value. The sign-in service asks (GET /internal/v1/settings-check, with AUTH_TOKEN) and shows it on the staff dashboard.

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

type settingCheck struct {
	Names   []string `json:"names"`
	Set     bool     `json:"set"`
	Without string   `json:"without"`
}

func settingsOf(c config) []settingCheck {
	check := func(set bool, without string, names ...string) settingCheck {
		return settingCheck{Names: names, Set: set, Without: without}
	}
	return []settingCheck{
		check(c.personalURL != "", "Personal chats are off: only agency chats.", "PERSONAL_DATABASE_URL"),
		check(c.authURL != "" && c.authToken != "", "Message requests are off, and the sign-in service cannot count a closed agency's chats.", "AUTH_URL", "AUTH_TOKEN"),
		check(c.liveSecret != "" && c.livePublic != "", "No live updates: chats show new messages when opened again.", "LIVE_TOKEN_SECRET", "LIVE_PUBLIC_URL"),
		check(c.livePass != "", "The live server cannot read agency chats' outbox.", "LIVE_DB_PASSWORD"),
		check(c.personalURL == "" || c.personalLive != "", "The live server cannot read personal chats' outbox.", "PERSONAL_LIVE_DB_PASSWORD"),
	}
}

// settingsCheck answers GET /internal/v1/settings-check, for the sign-in service only.
func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.authToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.authToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "messaging", "settings": settingsOf(s.cfg)})
}
