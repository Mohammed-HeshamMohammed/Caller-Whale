package telnyx

// The settings check (CRM-48): which of this service's optional settings are missing and what is off without them, by name, never a
// value. crm-core asks (GET /internal/v1/settings-check, with the token the two share: CRM_TOKEN here, DIALER_TOKEN there) and passes
// it on to the staff dashboard. The container that answers speaks for its own settings.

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
		check(!c.simulate, "It is simulating: no real call or text goes out.", "TELNYX_MODE"),
		check(c.simulate || c.sipConnectionID != "", "Browser calling is off.", "TELNYX_SIP_CONNECTION_ID"),
		check(c.simulate || c.profileID != "", "Texts go out without a messaging profile.", "TELNYX_MESSAGING_PROFILE_ID"),
		check(c.billingURL != "" && c.billingToken != "", "Nothing is limited: no budget stops calls or texts.", "BILLING_URL", "BILLING_TOKEN"),
		check(c.assistantURL != "" && c.assistantToken != "", "No call summaries from the assistant.", "ASSISTANT_URL", "ASSISTANT_TOKEN"),
		check(c.amdMode != "", "Answering machines are not detected.", "TELNYX_AMD"),
		check(c.carrierCheck, "It is off: texts do not wait for the agency's carrier registration, and the carriers block the ones that are not registered.", "CARRIER_CHECK"),
	}
}

// settingsCheck answers GET /internal/v1/settings-check, for crm-core only.
func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.crmToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.crmToken)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Only the CRM may ask this."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "dialer", "settings": settingsOf(s.cfg)})
}
