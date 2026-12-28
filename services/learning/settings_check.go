package main

// The settings check (CRM-48): which of this service's optional settings are missing and what is off without them, by name, never a
// value. crm-core asks (GET /v1/settings-check) and passes it on to the staff dashboard.

import "net/http"

type settingCheck struct {
	Names   []string `json:"names"`
	Set     bool     `json:"set"`
	Without string   `json:"without"`
	// ByChoice: off until someone decides otherwise, so the dashboard lists it apart from what is missing.
	ByChoice bool `json:"by_choice,omitempty"`
}

func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	reply(w, 200, map[string]any{"service": "learning", "settings": []settingCheck{
		{Names: []string{"LEARNING_ENABLED"}, Set: s.enabled, ByChoice: true, Without: "Learning is switched off: nothing is copied from calls and imports, and nothing is learnt. It waits for the terms and the privacy notice to say what is kept."},
	}})
}
