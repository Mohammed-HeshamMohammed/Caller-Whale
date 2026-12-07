package main

// Browser push (CRM-39, D84): a notice reaches the browsers and installed apps a person allowed, through each browser's own push
// service. The message is encrypted for that browser alone (RFC 8291, "aes128gcm") and signed with Caller Whale's key pair (VAPID,
// RFC 8292), so a push service can neither read it nor take it from anyone else. It never carries lead details: only which kind of
// notification is waiting and the place in the app to open.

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
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var b64 = base64.RawURLEncoding

// pushRecordSize is the record size written in the message header; one record holds the whole message.
const pushRecordSize = 4096

// webPusher sends browser pushes with Caller Whale's VAPID key pair (VAPID_PUBLIC_KEY, VAPID_PRIVATE_KEY, VAPID_SUBJECT).
type webPusher struct {
	public  string // base64url of the uncompressed public point: the app gives it to the browser when it subscribes
	private *ecdsa.PrivateKey
	subject string // mailto: or https: address push services may contact
	http    *http.Client
}

// newWebPusher reads the key pair; it answers nil (push off) when either half is missing, and an error when they do not match.
func newWebPusher(public, private, subject string) (*webPusher, error) {
	public, private, subject = strings.TrimSpace(public), strings.TrimSpace(private), strings.TrimSpace(subject)
	if public == "" || private == "" {
		return nil, nil
	}
	d, err := b64.DecodeString(strings.TrimRight(private, "="))
	if err != nil {
		return nil, errors.New("VAPID_PRIVATE_KEY is not base64url")
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
	if err != nil {
		return nil, fmt.Errorf("VAPID_PRIVATE_KEY: %w", err)
	}
	pub, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	if b64.EncodeToString(pub) != strings.TrimRight(public, "=") {
		return nil, errors.New("VAPID_PUBLIC_KEY is not the public half of VAPID_PRIVATE_KEY")
	}
	if subject == "" {
		subject = "https://callerwhale.com"
	}
	if !strings.HasPrefix(subject, "mailto:") && !strings.HasPrefix(subject, "https://") {
		return nil, errors.New("VAPID_SUBJECT is a mailto: or https:// address")
	}
	return &webPusher{public: b64.EncodeToString(pub), private: key, subject: subject, http: &http.Client{Timeout: 15 * time.Second}}, nil
}

// errGone says the browser no longer takes pushes at this address: its subscription is removed.
var errGone = errors.New("the subscription is gone")

// send delivers one message to one browser subscription.
func (p *webPusher) send(ctx context.Context, endpoint, p256dh, authSecret string, message []byte) error {
	ua, err := b64.DecodeString(strings.TrimRight(p256dh, "="))
	if err != nil {
		return errGone
	}
	secret, err := b64.DecodeString(strings.TrimRight(authSecret, "="))
	if err != nil {
		return errGone
	}
	body, err := encryptPush(ua, secret, message)
	if err != nil {
		return errGone // keys a browser could never have made
	}
	token, err := p.vapid(endpoint, time.Now())
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errGone
	}
	req.Header.Set("Authorization", "vapid t="+token+", k="+p.public)
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "86400")
	req.Header.Set("Urgency", "normal")
	res, err := p.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return errGone
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return fmt.Errorf("push service: status %d", res.StatusCode)
	}
	return fmt.Errorf("%w: push service status %d", errPermanent, res.StatusCode)
}

// vapid is the signed token naming Caller Whale to the push service of this endpoint, good for 12 hours.
func (p *webPusher) vapid(endpoint string, now time.Time) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", errGone
	}
	head, _ := json.Marshal(map[string]string{"typ": "JWT", "alg": "ES256"})
	claims, _ := json.Marshal(map[string]any{"aud": u.Scheme + "://" + u.Host, "exp": now.Add(12 * time.Hour).Unix(), "sub": p.subject})
	signing := b64.EncodeToString(head) + "." + b64.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, p.private, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + b64.EncodeToString(sig), nil
}

// encryptPush encrypts a message for one browser (RFC 8291): a fresh key pair and salt each time, one aes128gcm record.
func encryptPush(uaPublic, authSecret, message []byte) ([]byte, error) {
	if len(authSecret) != 16 {
		return nil, errors.New("the auth secret is 16 bytes")
	}
	if len(message) > pushRecordSize-17-86 {
		return nil, errors.New("the message is too long")
	}
	curve := ecdh.P256()
	ua, err := curve.NewPublicKey(uaPublic)
	if err != nil {
		return nil, err
	}
	as, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	asPublic := as.PublicKey().Bytes()
	shared, err := as.ECDH(ua)
	if err != nil {
		return nil, err
	}
	info := append(append([]byte("WebPush: info\x00"), uaPublic...), asPublic...)
	ikm, err := hkdf.Key(sha256.New, shared, authSecret, string(info), 32)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain := append(append([]byte{}, message...), 0x02) // the last (and only) record
	out := make([]byte, 0, 16+4+1+len(asPublic)+len(plain)+16)
	out = append(out, salt...)
	out = binary.BigEndian.AppendUint32(out, pushRecordSize)
	out = append(out, byte(len(asPublic)))
	out = append(out, asPublic...)
	return gcm.Seal(out, nonce, plain, nil), nil
}

// pushText is what a push shows: the kind of notification only, never lead details (D84).
func pushText(category string) string {
	switch category {
	case "work":
		return "Something new is waiting for you at work."
	case "personal":
		return "You have a new personal message or update."
	default:
		return "Something changed on your account."
	}
}
