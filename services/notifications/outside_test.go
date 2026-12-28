package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// vapidPair makes a VAPID key pair as the env file holds it (base64url public point and private scalar).
func vapidPair(t *testing.T) (public, private string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := key.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	pub, err := key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return b64.EncodeToString(pub), b64.EncodeToString(raw)
}

// browser is a browser's side of a push subscription: it decrypts what the push service hands it (RFC 8291).
type browser struct {
	key    *ecdh.PrivateKey
	secret []byte
}

func newBrowser(t *testing.T) browser {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	secret := make([]byte, 16)
	_, _ = rand.Read(secret)
	return browser{key: key, secret: secret}
}

func (b browser) keys() (p256dh, auth string) {
	return b64.EncodeToString(b.key.PublicKey().Bytes()), b64.EncodeToString(b.secret)
}

func (b browser) decrypt(t *testing.T, body []byte) []byte {
	t.Helper()
	if len(body) < 21 {
		t.Fatalf("a push body of %d bytes", len(body))
	}
	salt, rs, idlen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if rs != pushRecordSize || idlen != 65 {
		t.Fatalf("the header: rs %d, idlen %d", rs, idlen)
	}
	asPublic, record := body[21:21+idlen], body[21+idlen:]
	as, err := ecdh.P256().NewPublicKey(asPublic)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := b.key.ECDH(as)
	if err != nil {
		t.Fatal(err)
	}
	info := append(append([]byte("WebPush: info\x00"), b.key.PublicKey().Bytes()...), asPublic...)
	ikm, _ := hkdf.Key(sha256.New, shared, b.secret, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, record, nil)
	if err != nil {
		t.Fatalf("the browser cannot decrypt the push: %v", err)
	}
	if len(plain) == 0 || plain[len(plain)-1] != 0x02 {
		t.Fatal("the push is not padded as the last record")
	}
	return plain[:len(plain)-1]
}

// checkVAPID checks the Authorization header: an ES256 token for this push service, signed by the public key it names.
func checkVAPID(t *testing.T, header, origin, public string) {
	t.Helper()
	token, key, ok := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	if !ok || key != public {
		t.Fatalf("the Authorization header: %q", header)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("the token: %q", token)
	}
	claimsJSON, _ := b64.DecodeString(parts[1])
	var claims struct {
		Aud string `json:"aud"`
		Exp int64  `json:"exp"`
		Sub string `json:"sub"`
	}
	_ = json.Unmarshal(claimsJSON, &claims)
	if claims.Aud != origin || claims.Exp < time.Now().Unix() || claims.Exp > time.Now().Add(24*time.Hour).Unix() || claims.Sub == "" {
		t.Fatalf("the claims: %+v (want aud %s)", claims, origin)
	}
	point, _ := b64.DecodeString(key)
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), point)
	if err != nil {
		t.Fatal(err)
	}
	sig, _ := b64.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if len(sig) != 64 || !ecdsa.Verify(pub, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("the VAPID signature does not verify")
	}
}

// pushService is a browser's push service: it keeps what it was handed, or answers with status.
type pushService struct {
	mu     sync.Mutex
	status int
	got    [][]byte
	auth   []string
	srv    *httptest.Server
}

func newPushService(t *testing.T) *pushService {
	p := &pushService{status: http.StatusCreated}
	p.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		defer p.mu.Unlock()
		if r.Header.Get("Content-Encoding") != "aes128gcm" || r.Header.Get("TTL") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if p.status < 300 {
			p.got = append(p.got, body)
			p.auth = append(p.auth, r.Header.Get("Authorization"))
		}
		w.WriteHeader(p.status)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *pushService) answer(status int) { p.mu.Lock(); p.status = status; p.mu.Unlock() }

func (p *pushService) pushes() ([][]byte, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([][]byte{}, p.got...), append([]string{}, p.auth...)
}

func TestBrowserPushIsEncryptedForThatBrowserAndSignedByCallerWhale(t *testing.T) {
	public, private := vapidPair(t)
	if p, err := newWebPusher("", private, ""); p != nil || err != nil {
		t.Fatal("half a key pair must leave push off, not fail")
	}
	other, _ := vapidPair(t)
	if _, err := newWebPusher(other, private, ""); err == nil {
		t.Fatal("a public key that is not the private key's must be refused")
	}
	pusher, err := newWebPusher(public, private, "mailto:team@example.com")
	if err != nil || pusher == nil {
		t.Fatalf("the key pair: %v", err)
	}
	svc := newPushService(t)
	pusher.http = svc.srv.Client()
	b := newBrowser(t)
	p256dh, auth := b.keys()
	message := []byte(`{"title":"Caller Whale","body":"` + pushText("work") + `"}`)
	if err := pusher.send(t.Context(), svc.srv.URL+"/push/abc", p256dh, auth, message); err != nil {
		t.Fatal(err)
	}
	bodies, headers := svc.pushes()
	if len(bodies) != 1 {
		t.Fatalf("%d pushes reached the push service", len(bodies))
	}
	if got := b.decrypt(t, bodies[0]); string(got) != string(message) {
		t.Fatalf("the browser read %q", got)
	}
	if strings.Contains(string(bodies[0]), "Caller Whale") {
		t.Fatal("the push service can read the message")
	}
	checkVAPID(t, headers[0], svc.srv.URL, public)

	// A browser that unsubscribed is gone; a push service that is down is tried again; one that refuses for good is not.
	svc.answer(http.StatusGone)
	if err := pusher.send(t.Context(), svc.srv.URL+"/push/abc", p256dh, auth, message); err != errGone {
		t.Fatalf("410: %v", err)
	}
	svc.answer(http.StatusServiceUnavailable)
	if err := pusher.send(t.Context(), svc.srv.URL+"/push/abc", p256dh, auth, message); err == nil || err == errGone || isPermanent(err) {
		t.Fatalf("503: %v", err)
	}
	svc.answer(http.StatusBadRequest)
	if err := pusher.send(t.Context(), svc.srv.URL+"/push/abc", p256dh, auth, message); !isPermanent(err) {
		t.Fatalf("400: %v", err)
	}
	// Only the kind of notification is ever pushed.
	for _, c := range []string{"work", "personal", "account"} {
		if pushText(c) == "" {
			t.Fatalf("no push text for %s", c)
		}
	}
	if !knownPushHost("fcm.googleapis.com") || !knownPushHost("wns2-by3p.notify.windows.com") || knownPushHost("evil.example.com") || knownPushHost("10.0.0.1") {
		t.Fatal("push endpoints must belong to a browser's push service")
	}
}

func isPermanent(err error) bool {
	return err != nil && strings.Contains(err.Error(), errPermanent.Error())
}

// fakeTelnyx keeps the texts it was asked to send.
type fakeTelnyx struct {
	mu    sync.Mutex
	texts []map[string]string
	srv   *httptest.Server
}

func newFakeTelnyx(t *testing.T) *fakeTelnyx {
	f := &fakeTelnyx{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/messages" || r.Header.Get("Authorization") != "Bearer telnyx-test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var m map[string]string
		_ = json.NewDecoder(r.Body).Decode(&m)
		f.mu.Lock()
		f.texts = append(f.texts, m)
		f.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{"id":"m1"}}`))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeTelnyx) sent() []map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]string{}, f.texts...)
}

func count(t *testing.T, e *listEnv, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.q.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func TestNoticesReachPeopleByPushEmailDigestAndTextAsEachChose(t *testing.T) {
	e := newListEnv(t)
	ctx := context.Background()
	public, private := vapidPair(t)
	pusher, err := newWebPusher(public, private, "")
	if err != nil {
		t.Fatal(err)
	}
	svc := newPushService(t)
	pusher.http = svc.srv.Client()
	tel := newFakeTelnyx(t)
	e.s.out = outside{
		push:       pusher,
		sms:        newSMSSender("telnyx-test-key", "+15550000000", tel.srv.URL),
		appURL:     "https://app.example.com",
		pushHostOK: func(host string) bool { return host == "127.0.0.1" },
		contact: func(ctx context.Context, user string) (string, bool, error) {
			if user == "user-gone" {
				return "", true, nil
			}
			return user + "@example.com", false, nil
		},
	}
	ann, bob := "user-ann", "user-bob"

	// The defaults: push everywhere, email at once for the account only, the digest for the rest, no texts.
	out := e.as(200, ann, "", "GET", "/api/v1/notifications/channels", nil)
	ch := out["channels"].(map[string]any)
	if ch["push"].(map[string]any)["work"] != true || ch["email"].(map[string]any)["work"] != false || ch["email"].(map[string]any)["account"] != true ||
		ch["digest"].(map[string]any)["work"] != true || ch["sms"].(map[string]any)["work"] != false || out["push_public_key"] != public {
		t.Fatalf("the defaults: %v", out)
	}
	if av := out["available"].(map[string]any); av["push"] != true || av["email"] != true || av["sms"] != true {
		t.Fatalf("available: %v", av)
	}
	e.as(400, ann, "", "PUT", "/api/v1/notifications/channels", map[string]any{"channels": map[string]any{"fax": map[string]bool{"work": true}}})
	e.as(400, ann, "", "PUT", "/api/v1/notifications/channels", map[string]any{"channels": map[string]any{"push": map[string]bool{"other_agencies": true}}})
	// Ann wants work by email at once and by text too.
	out = e.as(200, ann, "", "PUT", "/api/v1/notifications/channels", map[string]any{"channels": map[string]any{"email": map[string]bool{"work": true}, "sms": map[string]bool{"work": true}}})
	if out["channels"].(map[string]any)["email"].(map[string]any)["work"] != true {
		t.Fatalf("after choosing: %v", out)
	}

	// Her browser subscribes. Only a browser's push service may be named, with real keys.
	b := newBrowser(t)
	p256dh, auth := b.keys()
	sub := func(endpoint string) map[string]any {
		return map[string]any{"endpoint": endpoint, "keys": map[string]string{"p256dh": p256dh, "auth": auth}, "label": "Chrome on Windows"}
	}
	e.as(400, ann, "", "POST", "/api/v1/notifications/push", sub("http://127.0.0.1/x"))
	e.as(400, ann, "", "POST", "/api/v1/notifications/push", sub("https://evil.example.com/x"))
	e.as(400, ann, "", "POST", "/api/v1/notifications/push", map[string]any{"endpoint": svc.srv.URL + "/a", "keys": map[string]string{"p256dh": "short", "auth": auth}})
	e.as(200, ann, "", "POST", "/api/v1/notifications/push", sub(svc.srv.URL+"/push/ann"))
	e.as(200, ann, "", "POST", "/api/v1/notifications/push", sub(svc.srv.URL+"/push/ann")) // the same browser again replaces it
	if n := count(t, e, `SELECT count(*) FROM push_subscriptions WHERE user_id = $1`, ann); n != 1 {
		t.Fatalf("%d subscriptions", n)
	}

	// Her phone: a code is texted, a wrong one is refused, the right one confirms it. The code itself is never stored.
	e.as(400, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "12"})
	out = e.as(200, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-2030"})
	if out["phone"] != "••••••••2030" {
		t.Fatalf("the masked phone: %v", out)
	}
	texts := tel.sent()
	if len(texts) != 1 || texts[0]["to"] != "+15550102030" || texts[0]["from"] != "+15550000000" {
		t.Fatalf("the code text: %v", texts)
	}
	code := strings.TrimSuffix(strings.Fields(texts[0]["text"])[5], ".")
	if count(t, e, `SELECT count(*) FROM sms_phones WHERE code_hash = $1`, code) != 0 {
		t.Fatal("the code is stored as it is")
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	e.as(400, ann, "", "POST", "/api/v1/notifications/phone/confirm", map[string]string{"code": wrong})
	out = e.as(200, ann, "", "POST", "/api/v1/notifications/phone/confirm", map[string]string{"code": code})
	if out["confirmed"] != true {
		t.Fatalf("confirming: %v", out)
	}
	e.as(400, ann, "", "POST", "/api/v1/notifications/phone/confirm", map[string]string{"code": code}) // a code works once

	// A work notice for Ann and Bob: Ann gets push, email and a text; Bob (defaults, no browser) only push, which has nowhere to go.
	e.tell(202, map[string]any{"user_ids": []string{ann, bob}, "category": "work", "org_id": "org-a", "kind": "lead.assigned", "text": "Sam Lee was assigned to you", "link": "leads/1"})
	if n := count(t, e, `SELECT count(*) FROM deliveries WHERE user_id = $1`, ann); n != 3 {
		t.Fatalf("Ann's deliveries: %d", n)
	}
	if n := count(t, e, `SELECT count(*) FROM deliveries WHERE user_id = $1 AND channel = 'push'`, bob); n != 1 {
		t.Fatalf("Bob's deliveries: %d", n)
	}
	// Both get a live prompt on their own channel, in a partition the live server reads.
	var payload string
	if err := e.q.db.QueryRow(ctx, `SELECT payload::text FROM outbox WHERE payload->'channels' ? 'chat:user#user-ann' AND partition BETWEEN 0 AND 3`).Scan(&payload); err != nil {
		t.Fatalf("Ann's live prompt: %v", err)
	}
	if !strings.Contains(payload, `"type": "notice"`) || !strings.Contains(payload, "idempotency_key") || strings.Contains(payload, "Sam Lee") {
		t.Fatalf("the live prompt: %s", payload)
	}

	mailBefore := count(t, e, `SELECT count(*) FROM mail_queue`)
	if _, err := e.s.deliverPass(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e, `SELECT count(*) FROM deliveries`); n != 0 {
		t.Fatalf("%d deliveries left", n)
	}
	bodies, headers := svc.pushes()
	if len(bodies) != 1 {
		t.Fatalf("%d pushes", len(bodies))
	}
	var pushed map[string]string
	_ = json.Unmarshal(b.decrypt(t, bodies[0]), &pushed)
	if pushed["body"] != pushText("work") || pushed["link"] != "leads/1" || strings.Contains(string(b.decrypt(t, bodies[0])), "Sam Lee") {
		t.Fatalf("the push: %v", pushed)
	}
	u, _ := url.Parse(svc.srv.URL)
	checkVAPID(t, headers[0], u.Scheme+"://"+u.Host, public)
	texts = tel.sent()
	if len(texts) != 2 || texts[1]["to"] != "+15550102030" || strings.Contains(texts[1]["text"], "Sam Lee") || !strings.HasSuffix(texts[1]["text"], "https://app.example.com") {
		t.Fatalf("the notice text: %v", texts)
	}
	var to, subject string
	if err := e.q.db.QueryRow(ctx, `SELECT message->>'To', message->>'Subject' FROM mail_queue WHERE template = 'notice'`).Scan(&to, &subject); err != nil {
		t.Fatalf("the notice email: %v", err)
	}
	if to != ann+"@example.com" || subject != "Sam Lee was assigned to you" || count(t, e, `SELECT count(*) FROM mail_queue`) != mailBefore+1 {
		t.Fatalf("the notice email went to %q: %q", to, subject)
	}

	// The same kind again within 10 minutes is counted up: a live prompt, nothing sent again.
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": "org-a", "kind": "lead.assigned", "text": "Sam Lee was assigned to you", "text_many": "{n} leads were assigned to you", "link": "leads/1"})
	if n := count(t, e, `SELECT count(*) FROM deliveries`); n != 0 {
		t.Fatalf("a counted-up notice was queued again: %d", n)
	}
	if n := count(t, e, `SELECT count(*) FROM outbox WHERE payload->'channels' ? 'chat:user#user-ann'`); n != 2 {
		t.Fatalf("Ann's live prompts: %d", n)
	}

	// A notice read before it went is not sent.
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "signin.new_device", "text": "A new sign-in on Windows"})
	if _, err := e.q.db.Exec(ctx, `UPDATE notices SET read_at = now() WHERE kind = 'signin.new_device'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.deliverPass(ctx); err != nil {
		t.Fatal(err)
	}
	if bodies, _ := svc.pushes(); len(bodies) != 1 || count(t, e, `SELECT count(*) FROM deliveries`) != 0 {
		t.Fatal("a notice already read was sent")
	}

	// Personal switched off in the app reaches Ann nowhere; every channel can be switched off too.
	e.as(200, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"personal": false}})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "personal", "kind": "personal.message", "text": "Dana wrote to you"})
	if n := count(t, e, `SELECT count(*) FROM deliveries`); n != 0 {
		t.Fatalf("a category switched off was queued: %d", n)
	}
	e.as(200, ann, "", "PUT", "/api/v1/notifications/channels", map[string]any{"channels": map[string]any{
		"push": map[string]bool{"work": false, "personal": false, "account": false}, "email": map[string]bool{"work": false, "account": false}, "sms": map[string]bool{"work": false}}})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "role.changed", "text": "Your role changed"})
	if n := count(t, e, `SELECT count(*) FROM deliveries`); n != 0 {
		t.Fatalf("with every channel off, %d deliveries", n)
	}

	// A browser that unsubscribed is forgotten at its next push.
	e.as(200, ann, "", "PUT", "/api/v1/notifications/channels", map[string]any{"channels": map[string]any{"push": map[string]bool{"work": true}}})
	svc.answer(http.StatusGone)
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": "org-a", "kind": "lead.texted", "text": "A lead texted back"})
	if _, err := e.s.deliverPass(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e, `SELECT count(*) FROM push_subscriptions`); n != 0 {
		t.Fatalf("a gone browser is kept: %d", n)
	}
	// Its owner can also remove a browser, and the phone.
	svc.answer(http.StatusCreated)
	e.as(200, ann, "", "POST", "/api/v1/notifications/push", sub(svc.srv.URL+"/push/ann2"))
	if out := e.as(200, ann, "", "DELETE", "/api/v1/notifications/push", map[string]string{"endpoint": svc.srv.URL + "/push/ann2"}); out["removed"] != float64(1) {
		t.Fatalf("removing a browser: %v", out)
	}
	e.as(200, ann, "", "DELETE", "/api/v1/notifications/phone", nil)
	if out := e.as(200, ann, "", "GET", "/api/v1/notifications/channels", nil); out["phone"] != nil || out["push_devices"] != float64(0) {
		t.Fatalf("after removing: %v", out)
	}

	// The daily digest: Bob's unread work (digest on by default), once; not again within 20 hours.
	n, err := e.s.sendDigests(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var digest string
	if err := e.q.db.QueryRow(ctx, `SELECT message->>'Text' FROM mail_queue WHERE template = 'digest' AND message->>'To' = $1`, bob+"@example.com").Scan(&digest); err != nil {
		t.Fatalf("Bob's digest (%d sent): %v", n, err)
	}
	if !strings.Contains(digest, "- Sam Lee was assigned to you") || !strings.Contains(digest, "https://app.example.com") {
		t.Fatalf("Bob's digest: %s", digest)
	}
	// Ann's digest has her unread work, counted up, and not the personal category she switched off.
	var annDigest string
	if err := e.q.db.QueryRow(ctx, `SELECT message->>'Text' FROM mail_queue WHERE template = 'digest' AND message->>'To' = $1`, ann+"@example.com").Scan(&annDigest); err != nil {
		t.Fatalf("Ann's digest: %v", err)
	}
	if !strings.Contains(annDigest, "2 leads were assigned to you") || strings.Contains(annDigest, "Dana") || strings.Contains(annDigest, "Your role changed") {
		t.Fatalf("Ann's digest: %s", annDigest)
	}
	if again, err := e.s.sendDigests(ctx); err != nil || again != 0 {
		t.Fatalf("a second digest the same day: %d %v", again, err)
	}
}

// CRM-39 review: asking for a code past the day's five wiped out the confirmed phone; guesses at the same moment got past the five
// tries; and the daily digest looked only at the first thousand people with anything unread (whose digest might be off), and two
// copies of the service could each email the same digest.
func TestPhoneCodesAndDigestsKeepTheirLimits(t *testing.T) {
	e := newListEnv(t)
	ctx := context.Background()
	tel := newFakeTelnyx(t)
	e.s.out = outside{
		sms:    newSMSSender("telnyx-test-key", "+15550000000", tel.srv.URL),
		appURL: "https://app.example.com",
		contact: func(ctx context.Context, user string) (string, bool, error) {
			return user + "@example.com", false, nil
		},
	}
	ann := "user-ann"
	lastCode := func() string {
		texts := tel.sent()
		return strings.TrimSuffix(strings.Fields(texts[len(texts)-1]["text"])[5], ".")
	}
	// A code the carrier does not text is a 503, which reaches the browser with its words.
	works := e.s.out.sms
	e.s.out.sms = newSMSSender("another-key", "+15550000000", tel.srv.URL)
	e.as(503, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-2030"})
	e.s.out.sms = works
	e.as(200, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-2030"})
	e.as(200, ann, "", "POST", "/api/v1/notifications/phone/confirm", map[string]string{"code": lastCode()})

	// The day's codes are used up: a code for another number is refused, and the confirmed phone stays as it was.
	if _, err := e.q.db.Exec(ctx, `UPDATE sms_phones SET codes_sent = 5 WHERE user_id = $1`, ann); err != nil {
		t.Fatal(err)
	}
	e.as(429, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-9999"})
	if n := count(t, e, `SELECT count(*) FROM sms_phones WHERE user_id = $1 AND phone = '+15550102030' AND confirmed_at IS NOT NULL AND codes_sent = 5`, ann); n != 1 {
		t.Fatal("a refused code changed the confirmed phone")
	}

	// Removing the number and adding it again does not give the day's codes back.
	e.as(200, ann, "", "DELETE", "/api/v1/notifications/phone", nil)
	if out := e.as(200, ann, "", "GET", "/api/v1/notifications/channels", nil); out["phone"] != nil {
		t.Fatalf("a removed phone is still shown: %v", out["phone"])
	}
	e.as(429, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-9999"})

	// Twenty wrong guesses at once: five are judged, the rest are told to ask for a new code.
	if _, err := e.q.db.Exec(ctx, `UPDATE sms_phones SET codes_sent = 0 WHERE user_id = $1`, ann); err != nil {
		t.Fatal(err)
	}
	e.as(200, ann, "", "POST", "/api/v1/notifications/phone", map[string]string{"phone": "(555) 010-9999"})
	wrong := "000000"
	if lastCode() == wrong {
		wrong = "111111"
	}
	token := e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"] = ann })
	var mu sync.Mutex
	judged := 0
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, _ := json.Marshal(map[string]string{"code": wrong})
			req := httptest.NewRequest("POST", "/api/v1/notifications/phone/confirm", bytes.NewReader(b))
			req.Header.Set("Authorization", "Bearer "+token)
			_, out := e.do(req)
			if out["code"] == "wrong_code" {
				mu.Lock()
				judged++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if judged > 5 {
		t.Fatalf("%d guesses were judged", judged)
	}
	e.as(400, ann, "", "POST", "/api/v1/notifications/phone/confirm", map[string]string{"code": lastCode()}) // the code is spent

	// A thousand people with unread work but the digest off for it, and Zoe with hers on: Zoe gets her digest.
	if _, err := e.q.db.Exec(ctx, `INSERT INTO notices (user_id, category, org_id, kind, text_one, caller)
		SELECT 'user-off-' || lpad(i::text, 4, '0'), 'work', 'org-a', 'lead.assigned', 'A lead', 'test' FROM generate_series(1, 1000) AS i;
		INSERT INTO channel_settings (user_id, channel, category, is_on) SELECT 'user-off-' || lpad(i::text, 4, '0'), 'digest', 'work', false FROM generate_series(1, 1000) AS i;
		INSERT INTO notices (user_id, category, org_id, kind, text_one, caller) VALUES ('user-zoe', 'work', 'org-a', 'lead.assigned', 'Kim Park was assigned to you', 'test')`); err != nil {
		t.Fatal(err)
	}
	// Another copy is sending the digests: this one sends none.
	other, err := e.q.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Rollback(ctx) }()
	if _, err := other.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('notifications:digests', 0))`); err != nil {
		t.Fatal(err)
	}
	if n, err := e.s.sendDigests(ctx); err != nil || n != 0 {
		t.Fatalf("a digest while another copy sends them: %d %v", n, err)
	}
	_ = other.Rollback(ctx)
	if n, err := e.s.sendDigests(ctx); err != nil || n != 1 {
		t.Fatalf("digests sent: %d %v", n, err)
	}
	if n := count(t, e, `SELECT count(*) FROM mail_queue WHERE template = 'digest' AND message->>'To' = 'user-zoe@example.com'`); n != 1 {
		t.Fatalf("Zoe's digests: %d", n)
	}

	// A day later Zoe's notice was counted up (the same notice, changed after her digest): her next digest has it.
	e.tell(202, map[string]any{"user_ids": []string{"user-zoe"}, "category": "work", "org_id": "org-a", "kind": "lead.assigned", "text": "Kim Park was assigned to you", "text_many": "{n} leads were assigned to you", "link": "leads/1"})
	if _, err := e.q.db.Exec(ctx, `UPDATE notices SET text_many = '{n} leads were assigned to you', count = 3, updated_at = now() WHERE user_id = 'user-zoe';
		UPDATE digests SET sent_at = now() - interval '21 hours' WHERE user_id = 'user-zoe';
		UPDATE notices SET created_at = now() - interval '22 hours' WHERE user_id = 'user-zoe'`); err != nil {
		t.Fatal(err)
	}
	// Read in pages of two, with more people on later pages: every one of them gets a digest.
	digestPage = 2
	defer func() { digestPage = 1000 }()
	if _, err := e.q.db.Exec(ctx, `INSERT INTO notices (user_id, category, org_id, kind, text_one, caller)
		SELECT 'user-page-' || i, 'work', 'org-a', 'lead.assigned', 'A lead for page ' || i, 'test' FROM generate_series(1, 4) AS i`); err != nil {
		t.Fatal(err)
	}
	if n, err := e.s.sendDigests(ctx); err != nil || n != 5 {
		t.Fatalf("digests on later pages: %d %v", n, err)
	}
	var zoe string
	if err := e.q.db.QueryRow(ctx, `SELECT message->>'Text' FROM mail_queue WHERE template = 'digest' AND message->>'To' = 'user-zoe@example.com' ORDER BY id DESC LIMIT 1`).Scan(&zoe); err != nil ||
		!strings.Contains(zoe, "leads were assigned to you") {
		t.Fatalf("Zoe's second digest: %q %v", zoe, err)
	}
}
