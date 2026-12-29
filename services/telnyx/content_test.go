package telnyx

import (
	"strings"
	"testing"
)

func TestTextsThatMayNotGoOut(t *testing.T) {
	for _, text := range []string{"See https://bit.ly/3xYz", "look at TinyURL.com/abc", "best casino in town", "Reply with your one-time code to continue", "please confirm your Social Security number"} {
		if textProblem(text) == "" {
			t.Errorf("sent: %q", text)
		}
	}
	for _, text := range []string{"Hi Dana, are you still thinking of selling 12 Oak St?", "Our site is https://bluedoorhomes.com/offer", "I can send the password policy brochure later", "I sent you the code of conduct",
		"The shot.co team called", "What is the closing date? Reply STOP to opt out"} {
		if why := textProblem(text); why != "" {
			t.Errorf("stopped: %q (%s)", text, why)
		}
	}
}

func TestNumbersOutsideTheCountriesAllowed(t *testing.T) {
	us := []string{"+1"}
	for to, want := range map[string]bool{"+15125550100": true, "+16045550100": true, "+17875550100": true, "+18765550100": false, "+19005550100": false, "+442079460958": false, "+2421234567": false} {
		if got := numberAllowed(to, us); got != want {
			t.Errorf("%s: %v", to, got)
		}
	}
	if !numberAllowed("+18765550100", []string{"+1", "+1876"}) || !numberAllowed("+442079460958", []string{"+1", "+44"}) {
		t.Error("a place the server opened is refused")
	}
	// A whole number opens that number only: not its neighbours, not a longer number, not the rest of its country.
	one := []string{"+1", "+442079460958", "+18765550100"}
	for to, want := range map[string]bool{"+442079460958": true, "+442079460959": false, "+4420794609581": false, "+44207946095": false, "+18765550100": true, "+18765550101": false, "+15125550100": true} {
		if got := numberAllowed(to, one); got != want {
			t.Errorf("with one number open, %s: %v", to, got)
		}
	}
}

func TestTheAllowedNumbersSetting(t *testing.T) {
	env := map[string]string{"DATABASE_URL": "postgres://x", "AUTH_JWKS_URL": "http://auth/jwks", "AUTHZ_URL": "http://authz", "CRM_URL": "http://crm",
		"AUTHZ_TOKEN": strings.Repeat("a", 32), "CRM_TOKEN": strings.Repeat("b", 32)}
	for given, want := range map[string]string{"": "+1", "+1, +442079460958": "+1 +442079460958", "+1,+1876": "+1 +1876",
		// Copied from a phone or a chat, with spaces and marks nobody sees.
		"+1,+44 20 7946-0958": "+1 +442079460958", "+1,\u200e+442079460958,\u202a+442079460959\u202c": "+1 +442079460958 +442079460959", "+1,+44,": "+1 +44",
		// One that is not a number stays closed; the others open, and the service starts. Without any it is as if nothing was set.
		"+1,02079460958,+44": "+1 +44", "+1 +44": "+1", "02079460958": "+1", "+1234567890123456": "+1"} {
		env["TELNYX_ALLOWED_PREFIXES"] = given
		c, err := loadConfig(func(k string) string { return env[k] })
		got := strings.Join(c.allowedPrefixes, " ")
		if err != nil {
			got = "refused"
		}
		if got != want {
			t.Errorf("%q: %s (%v)", given, got, err)
		}
	}
}
