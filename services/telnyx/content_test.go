package telnyx

import "testing"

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
}
