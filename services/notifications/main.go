// Notification service. Everything Caller Whale sends to a person goes out from here: the mail server login and the email
// templates live in this service only. Other services call POST /v1/mail with a service token (NOTIFY_TOKEN_<CALLER>). The website's
// contact form posts to /api/v1/public/contact (through the gateway) and is emailed to NOTIFY_CONTACT_TO.
package main

import (
	"callerwhale/authverify"
	"callerwhale/runtimelog"
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	service = "notifications"
	version = "0.2.0"
	// A caller may ask for this many emails a minute: a sign-in code or an invitation is one request each.
	perMinute = 60
	maxBody   = 16 * 1024
)

// Config is read from the environment only; nothing about the mail server or the callers is written in the code.
type Config struct {
	// ContactTo is the team inbox the website's contact form writes to, and ContactOrigins the pages (like https://callerwhale.com) that may post to it.
	ContactTo      string
	ContactOrigins []string
	// Tokens maps a caller's name to its tokens ("auth=...,core-api=..."), each at least 24 characters. A name may appear twice
	// while its token is being replaced: add the new one, switch the caller over, then remove the old one.
	Tokens map[string][]string
	SMTP   SMTP
	// DatabaseURL is the notifications database (DATABASE_URL). Set, emails are queued and retried; empty, sent during the request.
	DatabaseURL string
	// JWKSURL is auth's public keys (AUTH_JWKS_URL), for people reading their notification list; empty, the list is off.
	JWKSURL string
	// ListOrigins are the app's pages that may read the notification list from a browser (CORS_ORIGINS).
	ListOrigins []string
	// Outside the list (CRM-39). VAPID keys sign browser pushes; NOTIFY_TELNYX_API_KEY and NOTIFY_SMS_FROM send texts; AppURL is the
	// app's address put in emails and texts (always bare); LiveDBPassword makes the live server's login for the outbox.
	VAPIDPublic, VAPIDPrivate, VAPIDSubject string
	TelnyxKey, TelnyxURL, SMSFrom           string
	AppURL                                  string
	LiveDBPassword                          string
}

// tokenPairs lists "caller=token": each caller's own setting, NOTIFY_TOKEN_<CALLER> (NOTIFY_TOKEN_CRM_CORE is crm-core; "new,old"
// while one is replaced), after the older single list NOTIFY_TOKENS, which is still read.
func tokenPairs(environ []string) []string {
	pairs := strings.Split(os.Getenv("NOTIFY_TOKENS"), ",")
	for _, entry := range environ {
		key, value, _ := strings.Cut(entry, "=")
		name, ok := strings.CutPrefix(key, "NOTIFY_TOKEN_")
		if !ok || name == "" {
			continue
		}
		name = strings.ToLower(strings.ReplaceAll(name, "_", "-"))
		for _, token := range strings.Split(value, ",") {
			pairs = append(pairs, name+"="+strings.TrimSpace(token))
		}
	}
	return pairs
}

func loadConfig() Config {
	cfg := Config{Tokens: map[string][]string{}}
	for _, pair := range tokenPairs(os.Environ()) {
		name, token, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if ok && name != "" && len(token) >= 24 && len(cfg.Tokens[name]) < 2 {
			cfg.Tokens[name] = append(cfg.Tokens[name], token)
		}
	}
	cfg.DatabaseURL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	cfg.JWKSURL = strings.TrimSpace(os.Getenv("AUTH_JWKS_URL"))
	cfg.ListOrigins = strings.Split(os.Getenv("CORS_ORIGINS"), ",")
	cfg.VAPIDPublic = strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	cfg.VAPIDPrivate = strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	cfg.VAPIDSubject = strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
	cfg.TelnyxKey = strings.TrimSpace(os.Getenv("NOTIFY_TELNYX_API_KEY"))
	cfg.TelnyxURL = strings.TrimSpace(os.Getenv("NOTIFY_TELNYX_URL"))
	cfg.SMSFrom = strings.TrimSpace(os.Getenv("NOTIFY_SMS_FROM"))
	cfg.AppURL = strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/")
	if cfg.AppURL == "" {
		cfg.AppURL = "https://app.callerwhale.com"
	}
	cfg.LiveDBPassword = os.Getenv("NOTIFY_LIVE_DB_PASSWORD")
	cfg.ContactTo = strings.TrimSpace(os.Getenv("NOTIFY_CONTACT_TO"))
	cfg.ContactOrigins = strings.Split(os.Getenv("NOTIFY_CONTACT_ORIGINS"), ",")
	port := strings.TrimSpace(os.Getenv("NOTIFY_SMTP_PORT"))
	if port == "" {
		port = "587"
	}
	cfg.SMTP = SMTP{
		Host:     strings.TrimSpace(os.Getenv("NOTIFY_SMTP_HOST")),
		Port:     port,
		User:     strings.TrimSpace(os.Getenv("NOTIFY_SMTP_USER")),
		Password: os.Getenv("NOTIFY_SMTP_PASSWORD"),
		From:     strings.TrimSpace(os.Getenv("NOTIFY_MAIL_FROM")),
	}
	return cfg
}

// Server is the HTTP side: who may ask, how often, and which sender delivers.
type Server struct {
	tokens     map[string][]string
	settings   []settingCheck // the settings check (settings_check.go)
	sender     Sender
	queue      *queue // nil: every email is sent during its request
	configured bool
	now        func() time.Time
	mu         sync.Mutex
	window     map[string][]time.Time

	contactTo      string
	contactOrigins map[string]bool

	keys        *authverify.Keyset // nil: the notification list is off
	listOrigins map[string]bool

	out outside // how notices leave the list (CRM-39): push, email, digest, texts
}

func newServer(tokens map[string][]string, sender Sender, configured bool) *Server {
	return &Server{tokens: tokens, sender: sender, configured: configured, now: time.Now, window: map[string][]time.Time{}}
}

func newMux() *http.ServeMux { return newServer(nil, nil, false).mux() }

func (s *Server) mux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": service})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": service, "version": version})
	})
	mux.HandleFunc("POST /v1/mail", s.mail)
	mux.HandleFunc("GET /v1/contact-messages", s.contactMessages)
	mux.HandleFunc("GET /v1/settings-check", s.settingsCheck)
	mux.HandleFunc("POST /v1/notices", s.notice)
	mux.HandleFunc("GET /api/v1/notifications", s.listNotices)
	mux.HandleFunc("POST /api/v1/notifications/read", s.markNotices(true))
	mux.HandleFunc("POST /api/v1/notifications/unread", s.markNotices(false))
	mux.HandleFunc("GET /api/v1/notifications/settings", s.noticeSettings)
	mux.HandleFunc("PUT /api/v1/notifications/settings", s.changeNoticeSettings)
	mux.HandleFunc("GET /api/v1/notifications/channels", s.channelSettings)
	mux.HandleFunc("PUT /api/v1/notifications/channels", s.changeChannelSettings)
	mux.HandleFunc("POST /api/v1/notifications/push", s.addPushDevice)
	mux.HandleFunc("DELETE /api/v1/notifications/push", s.removePushDevice)
	mux.HandleFunc("POST /api/v1/notifications/phone", s.askPhoneCode)
	mux.HandleFunc("POST /api/v1/notifications/phone/confirm", s.confirmPhone)
	mux.HandleFunc("DELETE /api/v1/notifications/phone", s.removePhone)
	mux.HandleFunc("OPTIONS /api/v1/notifications", s.listPreflight)
	mux.HandleFunc("OPTIONS /api/v1/notifications/{rest...}", s.listPreflight)
	mux.HandleFunc("POST "+contactPath, s.contact)
	mux.HandleFunc("OPTIONS "+contactPath, s.contactPreflight)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Not found."})
	})
	return mux
}

// caller returns the name of the service whose token this request carries.
func (s *Server) caller(r *http.Request) (string, bool) {
	given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if given == "" || given == r.Header.Get("Authorization") {
		return "", false
	}
	found := ""
	for name, tokens := range s.tokens {
		for _, token := range tokens {
			if subtle.ConstantTimeCompare([]byte(given), []byte(token)) == 1 {
				found = name
			}
		}
	}
	return found, found != ""
}

func (s *Server) allow(name string) bool { return s.allowUpTo(name, perMinute) }

// allowUpTo counts one request for name and says whether it is within limit a minute.
func (s *Server) allowUpTo(name string, limit int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	kept := s.window[name][:0]
	for _, t := range s.window[name] {
		if now.Sub(t) < time.Minute {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		s.window[name] = kept
		return false
	}
	s.window[name] = append(kept, now)
	return true
}

type mailRequest struct {
	Template string         `json:"template"`
	To       string         `json:"to"`
	Data     map[string]any `json:"data"`
}

func (s *Server) mail(w http.ResponseWriter, r *http.Request) {
	name, ok := s.caller(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "A service token is needed."})
		return
	}
	if !s.allow(name) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "Too many requests."})
		return
	}
	if !s.configured || s.sender == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "No mail server is set up (NOTIFY_SMTP_HOST and NOTIFY_MAIL_FROM)."})
		return
	}
	var req mailRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send JSON."})
		return
	}
	msg, err := Render(req.Template, strings.TrimSpace(req.To), req.Data)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	queued, err := s.deliver(r.Context(), name, req.Template, msg)
	if err != nil {
		// The reason is for this service's log; the caller only learns that the mail server did not take it.
		log.Printf("mail %q for %s not sent: %v", req.Template, name, err)
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "The mail server did not accept the message."})
		return
	}
	if !queued {
		log.Printf("mail %q sent for %s", req.Template, name)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "queued": queued})
}

// deliver queues the email when there is a queue, and otherwise sends it now. When the queue cannot take it (its database is
// down), it is sent now instead, so a database problem never stops mail. queued says which happened.
func (s *Server) deliver(ctx context.Context, caller, template string, m Message) (queued bool, err error) {
	if s.queue != nil {
		if err = s.queue.add(ctx, caller, template, m); err == nil {
			return true, nil
		}
		log.Printf("WARN mail %q for %s could not be queued, sending it now: %v", template, caller, err)
	}
	return false, s.sender.Send(m)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8102"
	}
	// "service health" is the container's health check: the image has no shell or curl.
	if len(os.Args) > 1 && os.Args[1] == "health" {
		res, err := (&http.Client{Timeout: 3 * time.Second}).Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil || res.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		os.Exit(0)
	}
	cfg := loadConfig()
	if len(cfg.Tokens) == 0 {
		log.Print("no NOTIFY_TOKEN_<CALLER> is set: no service can send mail yet")
	}
	if !cfg.SMTP.Configured() {
		log.Print("NOTIFY_SMTP_HOST or NOTIFY_MAIL_FROM is empty: mail requests answer 503 until they are set")
	}
	if cfg.ContactTo == "" {
		log.Print("NOTIFY_CONTACT_TO is empty: the website's contact form answers 503 until it is set")
	}
	srv := newServer(cfg.Tokens, cfg.SMTP, cfg.SMTP.Configured()).withContact(cfg.ContactTo, cfg.ContactOrigins).withList(cfg.JWKSURL, cfg.ListOrigins)
	srv.withOutside(cfg)
	srv.settings = settingsOf(cfg)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if cfg.DatabaseURL == "" {
		log.Print("DATABASE_URL is empty: every email is sent during its request, and one the mail server does not take is lost")
	} else if q, err := openQueue(ctx, cfg.DatabaseURL, cfg.SMTP); err != nil {
		// A database that cannot be reached at start must not stop mail: send directly until the next start.
		log.Printf("WARN the mail queue is not available, so every email is sent during its request: %v", err)
	} else {
		defer q.close()
		srv.queue = q
		go q.run(ctx)
		go q.sweepNoticesEveryHour(ctx)
		go srv.runDeliveries(ctx)
		go srv.sendDigestsDaily(ctx)
		if cfg.LiveDBPassword != "" {
			if err := q.makeLiveRole(ctx, cfg.LiveDBPassword); err != nil {
				log.Printf("WARN the live server's login (notifications_live) was not made: %v (make it by hand, README)", err)
			}
		}
		log.Print("INFO emails are queued and retried (the notifications database)")
	}
	if srv.keys == nil || srv.queue == nil {
		log.Print("AUTH_JWKS_URL or the database is missing: the notification list answers 404 notifications_off")
	}
	log.Printf("%s listening on :%s", service, port)
	serveUntilStopped(&http.Server{Addr: ":" + port, Handler: runtimelog.LogHTTP(srv.mux()), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute})
}
