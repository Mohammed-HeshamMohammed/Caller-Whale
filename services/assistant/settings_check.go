package main

// The settings check (CRM-48): which of this service's optional settings are missing and what is off without them, by name, never a
// value. The CRM asks (GET /v1/settings-check, with AGENT_TOKEN) and passes it on to the staff dashboard.

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

type settingCheck struct {
	Names   []string `json:"names"`
	Set     bool     `json:"set"`
	Without string   `json:"without"`
}

func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	if s.agentToken == "" || subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")), []byte(s.agentToken)) != 1 {
		fail(w, http.StatusUnauthorized, "Only Caller Whale's own services may ask this.")
		return
	}
	list := []settingCheck{
		{Names: []string{"OPENROUTER_API_KEY"}, Set: s.ai.key != "", Without: "No AI answers: the website's chat gives its ready answers only, and the CRM's assistant and drafted replies are off."},
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"service": "assistant", "settings": list})
}
