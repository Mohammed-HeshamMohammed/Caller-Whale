package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// browser is one browser: it keeps the cookie the service gives it, as a real one does.
type browser struct {
	w      *world
	cookie *http.Cookie
}

func (b *browser) ask(token string, body map[string]any) answer {
	b.w.t.Helper()
	return b.askFrom("http://app.example", token, body)
}

func (b *browser) askFrom(origin, token string, body map[string]any) answer {
	b.w.t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/sessions/browser", strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", origin)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if b.cookie != nil {
		req.AddCookie(b.cookie)
	}
	rec := httptest.NewRecorder()
	b.w.h.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if !c.Secure || !c.HttpOnly || c.Domain != "" || c.SameSite != http.SameSiteStrictMode {
			b.w.t.Fatalf("the cookie must stay with this service and out of scripts: %+v", c)
		}
		b.cookie = c
		if c.MaxAge < 0 {
			b.cookie = nil
		}
	}
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return answer{status: rec.Code, body: out, header: rec.Header()}
}

// state asks and checks what the service says about this browser.
func (b *browser) state(want, token string, fresh bool) answer {
	b.w.t.Helper()
	a := b.ask(token, map[string]any{"fresh": fresh})
	if a.status != 200 || a.str("state") != want {
		b.w.t.Fatalf("want %s: %d %v", want, a.status, a.body)
	}
	return a
}

func (w *world) open(a answer) bool {
	w.t.Helper()
	return w.call("GET", "/v1/me", nil, a.access()).status == 200
}

func TestASignInOnOneSiteSignsTheOtherIn(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	b.state("none", "", false)
	crm := w.signUp("mona@example.com")
	b.state("kept", crm.access(), true)
	if w.count("SELECT COUNT(*) FROM browser_sign_ins WHERE token_hash = $1", b.cookie.Value) != 0 {
		t.Fatal("only the hash of the cookie is kept")
	}
	site := b.state("joined", "", false)
	if !w.open(site) || w.claimsOf(site).Sub != w.claimsOf(crm).Sub || w.claimsOf(site).SID == w.claimsOf(crm).SID {
		t.Fatal("the other site is the same person, with a session of its own")
	}
	if a := w.call("POST", "/v1/sessions/refresh", map[string]any{"refresh_token": site.refresh()}, ""); a.status != 200 {
		t.Fatalf("its session renews like any other: %d", a.status)
	}
	// Another browser knows nothing of it, and neither does another site.
	(&browser{w: w}).state("none", "", false)
	if a := b.askFrom("http://evil.example", "", nil); a.status != 403 || a.access() != "" {
		t.Fatalf("another site: %d %v", a.status, a.body)
	}
	if a := b.askFrom("", "", nil); a.status != 403 {
		t.Fatalf("no origin: %d", a.status)
	}
}

func TestSigningOutOfEitherSiteSignsBothOut(t *testing.T) {
	w, _ := newOAuthWorld(t)
	for name, leave := range map[string]func(first, second answer) answer{
		"the first, by refresh token": func(f, _ answer) answer {
			return w.call("POST", "/v1/sessions/sign-out", map[string]any{"refresh_token": f.refresh()}, "")
		},
		"the second, by refresh token": func(_, s answer) answer {
			return w.call("POST", "/v1/sessions/sign-out", map[string]any{"refresh_token": s.refresh()}, "")
		},
		"the second, by access token": func(_, s answer) answer { return w.call("POST", "/v1/sessions/sign-out", nil, s.access()) },
	} {
		b := &browser{w: w}
		first := w.signUp(strings.ReplaceAll(strings.ReplaceAll(name, " ", ""), ",", "") + "@example.com")
		b.state("kept", first.access(), true)
		second := b.state("joined", "", false)
		if a := leave(first, second); a.status != 200 {
			t.Fatalf("%s: %d", name, a.status)
		}
		if w.open(first) || w.open(second) {
			t.Fatalf("%s: both sites must be signed out", name)
		}
		b.state("none", "", false)
	}
}

func TestClosingOneDeviceClosesBothItsSites(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	first := w.signUp("mona@example.com")
	b.state("kept", first.access(), true)
	second := b.state("joined", "", false)
	phone := w.signInWith("mona@example.com", nil)
	stranger := w.signUp("sami@example.com")
	if a := w.call("POST", "/v1/sessions/revoke", map[string]any{"session_id": w.claimsOf(second).SID}, stranger.access()); a.status != 200 || !w.open(second) {
		t.Fatal("nobody closes somebody else's device")
	}
	if a := w.call("POST", "/v1/sessions/revoke", map[string]any{"session_id": w.claimsOf(second).SID}, phone.access()); a.status != 200 {
		t.Fatalf("%d", a.status)
	}
	if w.open(first) || w.open(second) || !w.open(phone) {
		t.Fatal("that browser is signed out of both sites, the phone stays")
	}
	b.state("none", "", false)
}

func TestANewPersonReplacesTheOldOneOnBothSites(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	mona := w.signUp("mona@example.com")
	b.state("kept", mona.access(), true)
	sami := w.signUp("sami@example.com")
	b.state("kept", sami.access(), true)
	if w.open(mona) {
		t.Fatal("the person before is signed out")
	}
	// The other site still holds the old sign-in, or an unrelated one from before: the newest sign-in wins there.
	other := b.state("joined", mona.access(), false)
	if w.claimsOf(other).Sub != w.claimsOf(sami).Sub {
		t.Fatal("the other site must follow")
	}
	stale := w.signInWith("mona@example.com", nil)
	if a := b.state("joined", stale.access(), false); w.claimsOf(a).Sub != w.claimsOf(sami).Sub || w.open(stale) {
		t.Fatal("an older sign-in gives way")
	}
}

func TestTheSamePersonOnBothSitesBecomesOneSignIn(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	site := w.signUp("mona@example.com")
	crm := w.signInWith("mona@example.com", nil) // both from before this existed
	b.state("kept", site.access(), false)
	b.state("kept", crm.access(), false)
	if a := w.call("POST", "/v1/sessions/sign-out", map[string]any{"refresh_token": crm.refresh()}, ""); a.status != 200 {
		t.Fatalf("%d", a.status)
	}
	if w.open(site) || w.open(crm) {
		t.Fatal("signed out of one is signed out of both")
	}
}

func TestSharedDevicesAndDesktopAppsStayOnTheirOwn(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	w.signUp("mona@example.com")
	for _, kind := range []string{"shared", "desktop"} {
		a := w.signInWith("mona@example.com", map[string]any{"kind": kind})
		b.state("kept", a.access(), true)
		if b.cookie != nil {
			t.Fatalf("%s: no cookie outlives the tab or the app", kind)
		}
	}
	// The CRM opened from a shared sign-in is on that shared device too.
	shared := w.signInWith("mona@example.com", map[string]any{"kind": "shared"})
	crm := w.exchange(w.call("POST", "/v1/handoffs", map[string]any{"kind": "browser"}, shared.access()).str("code"))
	b.state("kept", crm.access(), true)
	if b.cookie != nil {
		t.Fatal("no cookie for a shared device's CRM")
	}
}

func TestAJoinedSessionIsTheSameSignInNotANewOne(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	first := w.signUp("mona@example.com")
	w.addDevice(first.access(), "Phone")
	b.state("kept", first.access(), true)
	start := time.Now()
	clock = func() time.Time { return start.Add(10 * 24 * time.Hour) }
	joined := b.state("joined", "", false)
	c := w.claimsOf(joined)
	if !c.MFA || c.AuthTime > start.Unix()+60 {
		t.Fatalf("the second step and the time of the sign-in carry over: %+v", c)
	}
	if w.count("SELECT COUNT(DISTINCT expires_at) FROM sessions") != 1 || w.count("SELECT COUNT(DISTINCT mfa_at) FROM sessions") != 1 {
		t.Fatal("it ends when the first one does, and its second step is as old")
	}
	clock = func() time.Time { return start.Add(31 * 24 * time.Hour) }
	b.state("none", "", false)
}

func TestADisabledAccountIsNotSignedInByTheCookie(t *testing.T) {
	w, _ := newOAuthWorld(t)
	b := &browser{w: w}
	first := w.signUp("mona@example.com")
	b.state("kept", first.access(), true)
	if _, err := w.s.db.Exec(t.Context(), "UPDATE users SET disabled_at = 1"); err != nil {
		t.Fatal(err)
	}
	b.state("none", "", false)
}
