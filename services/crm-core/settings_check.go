package crm

// The settings check (CRM-48): which optional settings are missing and what is off without them, by name, never a value. The sign-in
// service asks (GET /internal/v1/settings-check, with AGENCY_DATA_TOKEN) for the staff dashboard. The answer is crm-core's own, and
// those of the private services only crm-core reaches: the assistant, learning and the dialer, each asked with the token crm-core
// already holds for it. A service that does not answer is named with why, so a silent one is never mistaken for one that is fine.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type settingCheck struct {
	Names   []string `json:"names"`
	Set     bool     `json:"set"`
	Without string   `json:"without"`
	// ByChoice: off until someone decides otherwise, so the dashboard lists it apart from what is missing.
	ByChoice bool `json:"by_choice,omitempty"`
}

// serviceSettings is one service's check, or why it could not be had.
type serviceSettings struct {
	Service  string         `json:"service"`
	Settings []settingCheck `json:"settings,omitempty"`
	Error    string         `json:"error,omitempty"`
}

func settingsOf(c config) []settingCheck {
	check := func(set bool, without string, names ...string) settingCheck {
		return settingCheck{Names: names, Set: set, Without: without}
	}
	byChoice := func(set bool, without, name string) settingCheck {
		return settingCheck{Names: []string{name}, Set: set, Without: without, ByChoice: true}
	}
	return []settingCheck{
		check(c.notifyURL != "", "The website's contact form goes nowhere.", "NOTIFY_URL"),
		check(c.learningURL != "" && c.learningToken != "", "Calls and imports are not copied to learning.", "LEARNING_URL", "LEARNING_TOKEN"),
		check(c.dialerToken != "", "The dialer cannot reach the CRM.", "DIALER_TOKEN"),
		check(c.dialerURL != "", "The dialer's own settings are not checked here.", "DIALER_URL"),
		check(c.assistantURL != "" && c.assistantToken != "", "The in-app assistant is off.", "ASSISTANT_URL", "ASSISTANT_TOKEN"),
		check(c.billingURL != "" && c.billingToken != "", "The assistant's use is not charged to the agency.", "BILLING_URL", "BILLING_TOKEN"),
		check(c.googleClientID != "" && c.googleSecret != "" && c.googleRedirect != "" && len(c.googleKey) > 0, "Google Calendar cannot be connected.",
			"GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET", "GOOGLE_REDIRECT_URL", "GOOGLE_TOKEN_KEY"),
		check(c.emailRegion != "" && c.emailPublicURL != "" && c.emailReplyDomain != "" && c.emailTopic != "", "No email to leads, and no replies come in.",
			"EMAIL_SES_REGION", "EMAIL_PUBLIC_URL", "EMAIL_REPLY_DOMAIN", "EMAIL_SNS_TOPIC_ARN"),
		check(c.emailRegion == "" || c.emailConfigSet != "", "Bounces and complaints are not counted, so no agency's email is held back for them.", "EMAIL_SES_CONFIGURATION_SET"),
		check(c.notifyMailURL != "" && c.notifyMailToken != "", "Scheduled report emails are not sent.", "NOTIFY_MAIL_URL", "NOTIFY_MAIL_TOKEN"),
		check(c.clamdAddr != "", "Uploaded files are not scanned for viruses.", "CLAMD_ADDR"),
		byChoice(c.restoreCopyURL != "", "Set only while one agency is being restored from a backup, then emptied again.", "RESTORE_COPY_URL"),
		byChoice(c.carrierCheck, "Imports do not wait for the carriers to verify the agency. Switch it on once agencies are registered, or it stops their imports.", "CARRIER_CHECK"),
		byChoice(c.sharedLearning, "Shared learning is off: it waits for the lawyer to approve the agreement.", "SHARED_LEARNING"),
	}
}

// settingsCheck answers GET /internal/v1/settings-check, for the sign-in service only.
func (s *server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.agencyDataToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the sign-in service may ask this."})
		return
	}
	sources := []struct{ name, url, token string }{
		{"assistant", s.cfg.assistantURL + "/v1/settings-check", s.cfg.assistantToken},
		{"learning", s.cfg.learningURL + "/v1/settings-check", s.cfg.learningToken},
		{"dialer", s.cfg.dialerURL + "/internal/v1/settings-check", s.cfg.dialerToken},
	}
	// Asked at once, not one after another: the sign-in service waits 8 seconds for all of this, and two that each take their 5 would
	// have lost crm-core's own list with theirs (CRM-48).
	asked := make([]*serviceSettings, len(sources))
	var wg sync.WaitGroup
	for i, src := range sources {
		if src.url == "/v1/settings-check" || src.url == "/internal/v1/settings-check" || src.token == "" {
			continue // its address or token is missing, which crm-core's own list already says
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			got := askSettings(r.Context(), src.name, src.url, src.token)
			asked[i] = &got
		}()
	}
	wg.Wait()
	out := []serviceSettings{{Service: "crm-core", Settings: settingsOf(s.cfg)}}
	for _, one := range asked {
		if one != nil {
			out = append(out, *one)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": out})
}

// askSettings asks one service for its check.
func askSettings(ctx context.Context, name, url, token string) serviceSettings {
	got := serviceSettings{Service: name}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		got.Error = "Its address is not a valid address."
		return got
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		got.Error = "It could not be reached."
		return got
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		got.Error = fmt.Sprintf("It answered %d: an older version, or a token that does not match.", res.StatusCode)
		return got
	}
	var answer struct {
		Settings []settingCheck `json:"settings"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&answer); err != nil {
		got.Error = "Its answer could not be read."
		return got
	}
	got.Settings = answer.Settings
	if got.Settings == nil {
		got.Settings = []settingCheck{}
	}
	return got
}
