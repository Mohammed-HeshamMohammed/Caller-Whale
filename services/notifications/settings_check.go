package main

// The settings check (CRM-48): which of this service's optional settings are missing and what is off without them, by name, never a
// value. The sign-in service asks (GET /v1/settings-check) and shows it on the staff dashboard beside the other services'.

import "net/http"

type settingCheck struct {
	Names   []string `json:"names"`
	Set     bool     `json:"set"`
	Without string   `json:"without"`
}

func settingsOf(cfg Config) []settingCheck {
	check := func(set bool, without string, names ...string) settingCheck {
		return settingCheck{Names: names, Set: set, Without: without}
	}
	return []settingCheck{
		check(cfg.SMTP.Configured(), "No email is sent: codes, invitations, notices and digests.", "NOTIFY_SMTP_HOST", "NOTIFY_MAIL_FROM"),
		check(cfg.DatabaseURL != "", "Emails are sent during the request and never retried; the notification list, its channels and digests are off.", "DATABASE_URL"),
		check(cfg.JWKSURL != "", "People cannot read their notification list.", "AUTH_JWKS_URL"),
		check(cfg.ContactTo != "", "The website's contact form has nowhere to write.", "NOTIFY_CONTACT_TO"),
		check(cfg.VAPIDPublic != "" && cfg.VAPIDPrivate != "", "No browser pushes.", "VAPID_PUBLIC_KEY", "VAPID_PRIVATE_KEY"),
		check(cfg.TelnyxKey != "" && cfg.SMSFrom != "", "No texts: notices by text and phone codes are off.", "NOTIFY_TELNYX_API_KEY", "NOTIFY_SMS_FROM"),
		check(cfg.LiveDBPassword != "", "New notices do not appear live: the list shows them when it is opened again.", "NOTIFY_LIVE_DB_PASSWORD"),
	}
}

// settingsCheck answers GET /v1/settings-check, for the sign-in service only.
func (s *Server) settingsCheck(w http.ResponseWriter, r *http.Request) {
	if name, ok := s.caller(r); !ok || name != "auth" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Only the sign-in service asks this."})
		return
	}
	list := s.settings
	if list == nil {
		list = []settingCheck{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": service, "settings": list})
}
