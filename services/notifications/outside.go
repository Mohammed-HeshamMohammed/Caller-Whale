package main

// Notifications outside the list (CRM-39, D84). Each person chooses, per channel and per category (work, personal, account):
//
//   - push: the browsers and installed apps they allowed (webpush.go). No lead details, only the kind of notification;
//   - email: the notice's text at once, to their confirmed address (auth gives it);
//   - digest: one email a day with what is still unread;
//   - sms: a short text to a number they confirmed with a code. No lead details either.
//
// A category switched off in the app reaches nobody anywhere, and anyone can switch every channel off. A new notice is queued once
// for each channel that is on (a notice counted up into an earlier line is not sent again); the sender here sends it, retries what
// failed for up to a day, and skips a notice already read. Every new or counted-up notice also writes a prompt to the live server's
// outbox, so an open app shows it at once.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	outsideChannels   = []string{"push", "email", "digest", "sms"}
	settingCategories = []string{"work", "personal", "account"}
)

const (
	deliveryTries  = 6
	deliveryMaxAge = 24 * time.Hour
	maxPushDevices = 10
	codesPerDay    = 5
	codeTries      = 5
	codeLife       = 10 * time.Minute
	digestHourUTC  = 13 // 8 or 9 in the morning across the United States
	digestSpacing  = 20 * time.Hour

	digestLines     = 20
	liveChannel     = "chat:user#" // the person's own live channel, shared with the messaging service
	livePartitions  = 4            // the "notifications" consumer's num_partitions in services/live/config.json
	staleLivePrompt = time.Hour
)

// channelDefault is the same as the database's channel_default: push everywhere, email at once for the account only, the digest for
// the rest, texts only when chosen.
func channelDefault(channel, category string) bool {
	switch channel {
	case "push":
		return true
	case "email":
		return category == "account"
	case "digest":
		return category != "account"
	}
	return false
}

// contactFunc finds where to email a person: their confirmed address ("" when none) and whether the account is closed.
type contactFunc func(ctx context.Context, user string) (email string, disabled bool, err error)

// outside is how notices leave the list. A nil part is a channel that is off.
type outside struct {
	push       *webPusher
	sms        *smsSender
	contact    contactFunc
	appURL     string
	pushHostOK func(host string) bool
}

// deliveryChannels are the channels a new notice is queued for: those this service can send by now (the digest is sent apart).
func (s *Server) deliveryChannels() []string {
	var on []string
	if s.out.push != nil {
		on = append(on, "push")
	}
	if s.out.contact != nil && s.configured {
		on = append(on, "email")
	}
	if s.out.sms != nil {
		on = append(on, "sms")
	}
	return on
}

// withOutside turns on the channels whose settings are given. Email needs the mail server and auth's address book: auth's address
// is AUTH_JWKS_URL without its /.well-known/jwks.json, and its token is the "auth" one in NOTIFY_TOKEN_<CALLER>.
func (s *Server) withOutside(cfg Config) *Server {
	s.out.appURL = cfg.AppURL
	if s.out.appURL == "" {
		s.out.appURL = "https://app.callerwhale.com"
	}
	if push, err := newWebPusher(cfg.VAPIDPublic, cfg.VAPIDPrivate, cfg.VAPIDSubject); err != nil {
		log.Printf("WARN browser notifications are off: %v", err)
	} else if push == nil {
		log.Print("VAPID_PUBLIC_KEY or VAPID_PRIVATE_KEY is empty: browser notifications are off")
	} else {
		s.out.push = push
	}
	if s.out.sms = newSMSSender(cfg.TelnyxKey, cfg.SMSFrom, cfg.TelnyxURL); s.out.sms == nil {
		log.Print("NOTIFY_TELNYX_API_KEY or NOTIFY_SMS_FROM is empty: texts are off")
	}
	base, found := strings.CutSuffix(cfg.JWKSURL, "/.well-known/jwks.json")
	if tokens := cfg.Tokens["auth"]; found && base != "" && len(tokens) > 0 {
		s.out.contact = authContact(base, tokens[0])
	} else {
		log.Print("AUTH_JWKS_URL or NOTIFY_TOKEN_AUTH is missing: notices are not emailed")
	}
	return s
}

// makeLiveRole makes (or keeps) the live server's login, notifications_live, allowed to read and delete outbox rows only. It needs
// a database login that may make roles; otherwise the README says how to make it by hand.
func (q *queue) makeLiveRole(ctx context.Context, password string) error {
	tx, err := q.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var setPassword string
	if err := tx.QueryRow(ctx, `SELECT format('ALTER ROLE notifications_live WITH LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD %L', $1::text)`, password).Scan(&setPassword); err != nil {
		return err
	}
	for _, stmt := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'notifications_live') THEN CREATE ROLE notifications_live NOLOGIN; END IF; END $$`,
		setPassword,
		`GRANT USAGE ON SCHEMA notifications TO notifications_live`,
		`GRANT SELECT, DELETE ON notifications.outbox TO notifications_live`,
	} {
		if _, err := tx.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Print("INFO the live server reads the notifications outbox as notifications_live (read and delete outbox rows only)")
	return nil
}

func (s *Server) available() map[string]bool {
	email := s.out.contact != nil && s.configured
	return map[string]bool{"push": s.out.push != nil, "email": email, "digest": email, "sms": s.out.sms != nil}
}

// authContact asks auth (GET /v1/internal/people/{user}/contact) with the secret it shares with this service.
func authContact(base, token string) contactFunc {
	client := &http.Client{Timeout: 10 * time.Second}
	return func(ctx context.Context, user string) (string, bool, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/internal/people/"+url.PathEscape(user)+"/contact", nil)
		if err != nil {
			return "", false, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := client.Do(req)
		if err != nil {
			return "", false, err
		}
		defer res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			return "", true, nil
		}
		if res.StatusCode != http.StatusOK {
			return "", false, fmt.Errorf("auth: status %d", res.StatusCode)
		}
		var out struct {
			Email    string `json:"email"`
			Disabled bool   `json:"disabled"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out); err != nil {
			return "", false, err
		}
		return out.Email, out.Disabled, nil
	}
}

// smsSender sends texts through Telnyx from Caller Whale's own number (NOTIFY_TELNYX_API_KEY, NOTIFY_SMS_FROM).
type smsSender struct {
	base, key, from string
	http            *http.Client
}

func newSMSSender(key, from, base string) *smsSender {
	key, from = strings.TrimSpace(key), strings.TrimSpace(from)
	if key == "" || from == "" {
		return nil
	}
	if base = strings.TrimRight(strings.TrimSpace(base), "/"); base == "" {
		base = "https://api.telnyx.com"
	}
	return &smsSender{base: base, key: key, from: from, http: &http.Client{Timeout: 15 * time.Second}}
}

func (t *smsSender) send(ctx context.Context, to, text string) error {
	body, _ := json.Marshal(map[string]string{"from": t.from, "to": to, "text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.base+"/v2/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+t.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := t.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return fmt.Errorf("telnyx: status %d", res.StatusCode)
	}
	return fmt.Errorf("%w: telnyx status %d", errPermanent, res.StatusCode)
}

// normalPhone writes a number as +<digits>: ten digits are a US number; anything else needs its country code.
func normalPhone(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	plus := strings.HasPrefix(raw, "+")
	var digits strings.Builder
	for _, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case strings.ContainsRune(" ()-.+", r):
		default:
			return "", false
		}
	}
	d := digits.String()
	switch {
	case plus && len(d) >= 8 && len(d) <= 15:
		return "+" + d, true
	case !plus && len(d) == 10:
		return "+1" + d, true
	case !plus && len(d) == 11 && d[0] == '1':
		return "+" + d, true
	}
	return "", false
}

// maskPhone shows only the last four digits.
func maskPhone(p string) string {
	if len(p) <= 4 {
		return p
	}
	return strings.Repeat("•", len(p)-4) + p[len(p)-4:]
}

// knownPushHost is whether an endpoint belongs to a browser's push service. Nothing else is ever sent a request: a subscription
// cannot point this service at an address of its own choosing.
func knownPushHost(host string) bool {
	host = strings.ToLower(host)
	for _, h := range []string{"fcm.googleapis.com", "android.googleapis.com", "updates.push.services.mozilla.com", "push.services.mozilla.com", "web.push.apple.com"} {
		if host == h {
			return true
		}
	}
	return strings.HasSuffix(host, ".notify.windows.com") || strings.HasSuffix(host, ".push.apple.com")
}

// channelSettings answers GET /api/v1/notifications/channels.
func (s *Server) channelSettings(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	body, err := s.channelBody(r.Context(), p.id)
	if err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func (s *Server) channelBody(ctx context.Context, user string) (map[string]any, error) {
	chosen := map[string]map[string]bool{}
	for _, c := range outsideChannels {
		chosen[c] = map[string]bool{}
		for _, cat := range settingCategories {
			chosen[c][cat] = channelDefault(c, cat)
		}
	}
	rows, err := s.queue.db.Query(ctx, `SELECT channel, category, is_on FROM channel_settings WHERE user_id = $1`, user)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c, cat string
		var on bool
		if err := rows.Scan(&c, &cat, &on); err != nil {
			rows.Close()
			return nil, err
		}
		chosen[c][cat] = on
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var devices int
	if err := s.queue.db.QueryRow(ctx, `SELECT count(*) FROM push_subscriptions WHERE user_id = $1`, user).Scan(&devices); err != nil {
		return nil, err
	}
	var phone any
	var number string
	var confirmed bool
	err = s.queue.db.QueryRow(ctx, `SELECT phone, confirmed_at IS NOT NULL FROM sms_phones WHERE user_id = $1 AND phone <> ''`, user).Scan(&number, &confirmed)
	if err == nil {
		phone = map[string]any{"number": maskPhone(number), "confirmed": confirmed}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	key := ""
	if s.out.push != nil {
		key = s.out.push.public
	}
	return map[string]any{"channels": chosen, "available": s.available(), "push_public_key": key, "push_devices": devices, "phone": phone}, nil
}

// changeChannelSettings answers PUT /api/v1/notifications/channels with {"channels": {"push": {"work": false}, ...}}. Anything left
// out stays as it was; every channel may be switched off, so a person can choose nothing outside the app (D84).
func (s *Server) changeChannelSettings(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var body struct {
		Channels map[string]map[string]bool `json:"channels"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&body); err != nil || len(body.Channels) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send {\"channels\": {\"push\": {\"work\": false}}}."})
		return
	}
	for c, cats := range body.Channels {
		if !contains(outsideChannels, c) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "A channel is push, email, digest or sms."})
			return
		}
		for cat := range cats {
			if !contains(settingCategories, cat) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "A category is work, personal or account."})
				return
			}
		}
	}
	ctx := r.Context()
	tx, err := s.queue.db.Begin(ctx)
	if err != nil {
		s.failed(w, err)
		return
	}
	defer tx.Rollback(ctx)
	for c, cats := range body.Channels {
		for cat, on := range cats {
			if _, err := tx.Exec(ctx, `INSERT INTO channel_settings (user_id, channel, category, is_on) VALUES ($1, $2, $3, $4)
				ON CONFLICT (user_id, channel, category) DO UPDATE SET is_on = EXCLUDED.is_on, updated_at = now()`, p.id, c, cat, on); err != nil {
				s.failed(w, err)
				return
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		s.failed(w, err)
		return
	}
	out, err := s.channelBody(ctx, p.id)
	if err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type pushSubscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Label string `json:"label"`
}

// addPushDevice answers POST /api/v1/notifications/push with the browser's subscription (PushSubscription.toJSON(), and a label).
// The same browser again replaces its old one; a person keeps at most 10, the oldest going first.
func (s *Server) addPushDevice(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if s.out.push == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Browser notifications are not set up yet.", "code": "push_off"})
		return
	}
	var sub pushSubscription
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024)).Decode(&sub); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send the browser's subscription."})
		return
	}
	u, err := url.Parse(sub.Endpoint)
	hostOK := s.out.pushHostOK
	if hostOK == nil {
		hostOK = knownPushHost
	}
	if err != nil || u.Scheme != "https" || len(sub.Endpoint) > 1000 || !hostOK(u.Hostname()) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "That is not a browser's push address."})
		return
	}
	key, err1 := b64.DecodeString(strings.TrimRight(sub.Keys.P256dh, "="))
	secret, err2 := b64.DecodeString(strings.TrimRight(sub.Keys.Auth, "="))
	if err1 != nil || err2 != nil || len(key) != 65 || key[0] != 4 || len(secret) != 16 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "The subscription's keys are not valid."})
		return
	}
	label := strings.TrimSpace(sub.Label)
	if len(label) > 80 {
		label = label[:80]
	}
	ctx := r.Context()
	if _, err := s.queue.db.Exec(ctx, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, label) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (endpoint) DO UPDATE SET user_id = EXCLUDED.user_id, p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth, label = EXCLUDED.label,
			created_at = now(), failures = 0`, p.id, sub.Endpoint, sub.Keys.P256dh, sub.Keys.Auth, label); err != nil {
		s.failed(w, err)
		return
	}
	if _, err := s.queue.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id = $1 AND id NOT IN
		(SELECT id FROM push_subscriptions WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2)`, p.id, maxPushDevices); err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// removePushDevice answers DELETE /api/v1/notifications/push {"endpoint"}: this browser stops getting notifications.
func (s *Server) removePushDevice(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var body struct {
		Endpoint string `json:"endpoint"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024)).Decode(&body); err != nil || body.Endpoint == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send the endpoint."})
		return
	}
	tag, err := s.queue.db.Exec(r.Context(), `DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`, p.id, body.Endpoint)
	if err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": tag.RowsAffected()})
}

func codeHash(user, code string) string {
	sum := sha256.Sum256([]byte(user + ":" + code))
	return hex.EncodeToString(sum[:])
}

// askPhoneCode answers POST /api/v1/notifications/phone {"phone"}: a 6-digit code is texted to the number, which gets texts once it
// is confirmed. Five codes a day at most. A new number, or a new code, waits for its confirmation again.
func (s *Server) askPhoneCode(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	if s.out.sms == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "Texts are not set up yet.", "code": "texts_off"})
		return
	}
	var body struct {
		Phone string `json:"phone"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4*1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send the phone number."})
		return
	}
	phone, valid := normalPhone(body.Phone)
	if !valid {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Give a phone number: ten digits for the United States, or + and the country code."})
		return
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		s.failed(w, err)
		return
	}
	code := fmt.Sprintf("%06d", n.Int64())
	ctx := r.Context()
	// Past the day's codes the number on file, confirmed or not, stays as it was.
	var sent int
	err = s.queue.db.QueryRow(ctx, `INSERT INTO sms_phones AS p (user_id, phone, code_hash, code_expires_at, codes_sent, codes_since)
			VALUES ($1, $2, $3, now() + make_interval(secs => $4), 1, now())
		ON CONFLICT (user_id) DO UPDATE SET phone = EXCLUDED.phone, confirmed_at = NULL, code_hash = EXCLUDED.code_hash, tries = 0,
			code_expires_at = EXCLUDED.code_expires_at,
			codes_sent = CASE WHEN p.codes_since < now() - interval '1 day' THEN 1 ELSE p.codes_sent + 1 END,
			codes_since = CASE WHEN p.codes_since < now() - interval '1 day' THEN now() ELSE p.codes_since END
		WHERE p.codes_since < now() - interval '1 day' OR p.codes_sent < $5
		RETURNING codes_sent`, p.id, phone, codeHash(p.id, code), codeLife.Seconds(), codesPerDay).Scan(&sent)
	if errors.Is(err, pgx.ErrNoRows) {
		sent = codesPerDay + 1 // the day's codes are used up
	} else if err != nil {
		s.failed(w, err)
		return
	}
	if sent > codesPerDay {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "That is enough codes for today. Try again tomorrow."})
		return
	}
	if err := s.out.sms.send(ctx, phone, "Your Caller Whale code is "+code+". It works for 10 minutes."); err != nil {
		log.Printf("WARN a phone code was not texted: %v", err)
		// 503, not 502: Cloudflare puts its own page in place of a 502, and the browser never sees these words.
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "The code could not be texted to that number."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "phone": maskPhone(phone)})
}

// confirmPhone answers POST /api/v1/notifications/phone/confirm {"code"}: five tries per code, within its 10 minutes.
func (s *Server) confirmPhone(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Send the code."})
		return
	}
	ctx := r.Context()
	var hash, phone string
	err := s.queue.db.QueryRow(ctx, `UPDATE sms_phones SET tries = tries + 1
		WHERE user_id = $1 AND code_hash <> '' AND code_expires_at > now() AND tries < $2 RETURNING code_hash, phone`, p.id, codeTries).
		Scan(&hash, &phone)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ask for a new code.", "code": "code_expired"})
		return
	}
	if err != nil {
		s.failed(w, err)
		return
	}
	if subtle.ConstantTimeCompare([]byte(codeHash(p.id, strings.TrimSpace(body.Code))), []byte(hash)) != 1 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "That code is not right.", "code": "wrong_code"})
		return
	}
	tag, err := s.queue.db.Exec(ctx, `UPDATE sms_phones SET confirmed_at = now(), code_hash = '', tries = 0, code_expires_at = NULL
		WHERE user_id = $1 AND code_hash = $2`, p.id, hash)
	if err != nil {
		s.failed(w, err)
		return
	}
	if tag.RowsAffected() == 0 { // a new code was asked for in the meantime
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ask for a new code.", "code": "code_expired"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "phone": maskPhone(phone), "confirmed": true})
}

// removePhone answers DELETE /api/v1/notifications/phone: no more texts.
func (s *Server) removePhone(w http.ResponseWriter, r *http.Request) {
	p, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	// The day's count of codes is kept: removing the number and adding it again does not give five more codes.
	if _, err := s.queue.db.Exec(r.Context(), `WITH gone AS (DELETE FROM sms_phones WHERE user_id = $1 AND codes_since < now() - interval '1 day')
		UPDATE sms_phones SET phone = '', confirmed_at = NULL, code_hash = '', code_expires_at = NULL, tries = 0
		WHERE user_id = $1 AND codes_since >= now() - interval '1 day'`, p.id); err != nil {
		s.failed(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type delivery struct {
	id                                  int64
	user, channel, category, text, link string
	kind                                string
	attempts                            int
	read                                bool
	ageSeconds                          float64
}

// runDeliveries sends what is queued until ctx ends: at once when a notice was added, and every few seconds for retries.
func (s *Server) runDeliveries(ctx context.Context) {
	for {
		n, err := s.deliverPass(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("WARN sending notifications: %v", err)
		}
		if n == batch {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-s.queue.outWake:
		case <-time.After(poll):
		}
	}
}

// deliverPass takes up to one batch of due deliveries (leased, so another copy leaves them alone) and sends them one by one.
func (s *Server) deliverPass(ctx context.Context) (int, error) {
	rows, err := s.queue.db.Query(ctx, `UPDATE deliveries d SET leased_until = now() + make_interval(secs => $1)
		FROM notices n WHERE n.id = d.notice_id AND d.id IN (SELECT id FROM deliveries
			WHERE next_at <= now() AND (leased_until IS NULL OR leased_until < now()) ORDER BY next_at LIMIT $2 FOR UPDATE SKIP LOCKED)
		RETURNING d.id, d.user_id, d.channel, d.attempts, n.category, n.kind, n.text_one, n.link, n.read_at IS NOT NULL,
			extract(epoch FROM now() - d.created_at)::float8`, lease.Seconds(), batch)
	if err != nil {
		return 0, err
	}
	var list []delivery
	for rows.Next() {
		var d delivery
		if err := rows.Scan(&d.id, &d.user, &d.channel, &d.attempts, &d.category, &d.kind, &d.text, &d.link, &d.read, &d.ageSeconds); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, d := range list {
		err := s.deliverOne(ctx, d)
		switch {
		case err == nil:
			_, err = s.queue.db.Exec(ctx, `DELETE FROM deliveries WHERE id = $1`, d.id)
		case errors.Is(err, errPermanent) || d.attempts+1 >= deliveryTries || time.Duration(d.ageSeconds*float64(time.Second)) > deliveryMaxAge:
			log.Printf("WARN a %s notification was not sent and is dropped: %v", d.channel, err)
			_, err = s.queue.db.Exec(ctx, `DELETE FROM deliveries WHERE id = $1`, d.id)
		default:
			wait := min(time.Duration(1<<d.attempts)*30*time.Second, maxBackoff)
			_, err = s.queue.db.Exec(ctx, `UPDATE deliveries SET attempts = attempts + 1, leased_until = NULL, next_at = now() + make_interval(secs => $2)
				WHERE id = $1`, d.id, wait.Seconds())
		}
		if err != nil {
			return len(list), err
		}
	}
	return len(list), nil
}

// deliverOne sends one notice by one channel: nil when it is done (sent, or nothing to send it to), errPermanent when it never can
// be, any other error to try again.
func (s *Server) deliverOne(ctx context.Context, d delivery) error {
	if d.read {
		return nil // already seen in the app
	}
	switch d.channel {
	case "push":
		return s.pushNotice(ctx, d)
	case "email":
		if s.out.contact == nil || !s.configured || s.queue == nil {
			return nil
		}
		email, disabled, err := s.out.contact(ctx, d.user)
		if err != nil {
			return err
		}
		if disabled || email == "" {
			return nil
		}
		msg, err := Render("notice", email, map[string]any{"text": d.text, "category": d.category, "link": s.out.appURL})
		if err != nil {
			return fmt.Errorf("%w: %v", errPermanent, err)
		}
		return s.queue.add(ctx, "notifications", "notice", msg)
	case "sms":
		if s.out.sms == nil {
			return nil
		}
		var phone string
		err := s.queue.db.QueryRow(ctx, `SELECT phone FROM sms_phones WHERE user_id = $1 AND confirmed_at IS NOT NULL`, d.user).Scan(&phone)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return s.out.sms.send(ctx, phone, "Caller Whale: "+pushText(d.category)+" "+s.out.appURL)
	}
	return nil
}

// pushNotice sends one notice to every browser the person allowed. Sent to one is enough; a browser that is gone is forgotten.
func (s *Server) pushNotice(ctx context.Context, d delivery) error {
	if s.out.push == nil {
		return nil
	}
	rows, err := s.queue.db.Query(ctx, `SELECT id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = $1`, d.user)
	if err != nil {
		return err
	}
	type sub struct {
		id                     int64
		endpoint, p256dh, auth string
	}
	var subs []sub
	for rows.Next() {
		var x sub
		if err := rows.Scan(&x.id, &x.endpoint, &x.p256dh, &x.auth); err != nil {
			rows.Close()
			return err
		}
		subs = append(subs, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	link := d.link
	if link == "" {
		link = "notifications"
	}
	message, _ := json.Marshal(map[string]string{"title": "Caller Whale", "body": pushText(d.category), "link": link, "category": d.category, "tag": d.kind})
	var lastErr error
	sent := false
	for _, x := range subs {
		err := s.out.push.send(ctx, x.endpoint, x.p256dh, x.auth, message)
		switch {
		case err == nil:
			sent = true
			_, _ = s.queue.db.Exec(ctx, `UPDATE push_subscriptions SET last_sent_at = now(), failures = 0 WHERE id = $1`, x.id)
		case errors.Is(err, errGone), errors.Is(err, errPermanent):
			_, _ = s.queue.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1`, x.id)
		default:
			lastErr = err
			_, _ = s.queue.db.Exec(ctx, `UPDATE push_subscriptions SET failures = failures + 1 WHERE id = $1`, x.id)
			_, _ = s.queue.db.Exec(ctx, `DELETE FROM push_subscriptions WHERE id = $1 AND failures > 50`, x.id)
		}
	}
	if sent || lastErr == nil {
		return nil
	}
	return lastErr
}

// sendDigests emails each person whose digest is due (none in the last 20 hours) what is still unread since their last one, in the
// categories their digest is on. It answers how many went.
func (s *Server) sendDigests(ctx context.Context) (int, error) {
	if s.out.contact == nil || !s.configured || s.queue == nil {
		return 0, nil
	}
	// Only one copy of the service sends the digests at a time: two would each email the same people.
	lock, err := s.queue.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = lock.Rollback(context.Background()) }()
	var mine bool
	if err := lock.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended('notifications:digests', 0))`).Scan(&mine); err != nil {
		return 0, err
	}
	if !mine {
		return 0, nil
	}
	sent, after := 0, ""
	for {
		people, err := s.digestPeople(ctx, after)
		if err != nil {
			return sent, err
		}
		if len(people) == 0 {
			return sent, nil
		}
		after = people[len(people)-1]
		n, err := s.sendDigestsTo(ctx, people)
		sent += n
		if err != nil {
			return sent, err
		}
	}
}

// digestPage is how many people a digest run reads at a time.
var digestPage = 1000

// digestPeople are up to a page of people, after the one given, whose digest is due and who have something for it: unread notices
// since their last digest in a category their digest is on.
func (s *Server) digestPeople(ctx context.Context, after string) ([]string, error) {
	rows, err := s.queue.db.Query(ctx, `SELECT DISTINCT n.user_id FROM notices n LEFT JOIN digests g ON g.user_id = n.user_id
		WHERE n.user_id > $2 AND n.read_at IS NULL AND n.updated_at > coalesce(g.sent_at, now() - interval '1 day')
			AND coalesce(g.sent_at, 'epoch') < now() - make_interval(secs => $1)
			AND NOT EXISTS (SELECT 1 FROM notice_settings ns WHERE ns.user_id = n.user_id AND n.category = ANY (ns.off))
			AND coalesce((SELECT cs.is_on FROM channel_settings cs WHERE cs.user_id = n.user_id AND cs.channel = 'digest' AND cs.category = n.category),
				channel_default('digest', n.category))
		ORDER BY n.user_id LIMIT $3`, digestSpacing.Seconds(), after, digestPage)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var people []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		people = append(people, u)
	}
	return people, rows.Err()
}

// sendDigestsTo emails each of these people their digest, and answers how many went.
func (s *Server) sendDigestsTo(ctx context.Context, people []string) (int, error) {
	sent := 0
	for _, u := range people {
		// What is in this digest is what changed up to this moment; the next one starts from it, so nothing that changes while it is
		// sent is missed.
		var cutoff time.Time
		if err := s.queue.db.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&cutoff); err != nil {
			return sent, err
		}
		lines, err := s.digestLines(ctx, u, cutoff)
		if err != nil {
			return sent, err
		}
		if len(lines) == 0 {
			continue
		}
		email, disabled, err := s.out.contact(ctx, u)
		if err != nil {
			log.Printf("WARN a digest's address: %v", err)
			continue
		}
		if disabled || email == "" {
			continue
		}
		more := len(lines) > digestLines
		if more {
			lines = lines[:digestLines]
		}
		msg, err := Render("digest", email, map[string]any{"lines": lines, "more": more, "link": s.out.appURL})
		if err != nil {
			return sent, err
		}
		// The email and the mark that it went are saved together: a stop between them would send it again.
		tx, err := s.queue.db.Begin(ctx)
		if err != nil {
			return sent, err
		}
		err = addMail(ctx, tx, "notifications", "digest", msg)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO digests (user_id, sent_at) VALUES ($1, $2) ON CONFLICT (user_id) DO UPDATE SET sent_at = $2`, u, cutoff)
		}
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			return sent, err
		}
		s.queue.nudge()
		sent++
	}
	return sent, nil
}

// digestLines are a person's unread notices since their last digest, in the categories their digest is on, newest first.
func (s *Server) digestLines(ctx context.Context, user string, cutoff time.Time) ([]any, error) {
	rows, err := s.queue.db.Query(ctx, `SELECT text_one, text_many, count FROM notices n
		WHERE n.user_id = $1 AND n.read_at IS NULL AND n.updated_at <= $3
			AND n.updated_at > coalesce((SELECT sent_at FROM digests WHERE user_id = $1), now() - interval '1 day')
			AND NOT EXISTS (SELECT 1 FROM notice_settings ns WHERE ns.user_id = $1 AND n.category = ANY (ns.off))
			AND coalesce((SELECT cs.is_on FROM channel_settings cs WHERE cs.user_id = $1 AND cs.channel = 'digest' AND cs.category = n.category),
				channel_default('digest', n.category))
		ORDER BY n.updated_at DESC, n.id DESC LIMIT $2`, user, digestLines+1, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lines []any
	for rows.Next() {
		var one, many string
		var count int64
		if err := rows.Scan(&one, &many, &count); err != nil {
			return nil, err
		}
		if count > 1 && many != "" {
			one = strings.ReplaceAll(many, "{n}", strconv.FormatInt(count, 10))
		}
		lines = append(lines, one)
	}
	return lines, rows.Err()
}

// sendDigestsDaily sends the digests once a day, in the hour digestHourUTC.
func (s *Server) sendDigestsDaily(ctx context.Context) {
	for {
		if s.now().UTC().Hour() == digestHourUTC {
			if n, err := s.sendDigests(ctx); err != nil {
				log.Printf("WARN the daily digests: %v", err)
			} else if n > 0 {
				log.Printf("INFO sent %d daily digests", n)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Minute):
		}
	}
}
