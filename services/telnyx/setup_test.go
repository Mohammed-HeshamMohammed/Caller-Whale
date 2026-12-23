package telnyx

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const liveKey = "KEY0123456789ABCDEF_abcdefghijklmnop"

// fakeAccount is the part of Telnyx's API that holds an account's own things: profiles, applications, connections and numbers.
type fakeAccount struct {
	mu      sync.Mutex
	items   map[string][]map[string]any // by path
	made    []string
	changed []string
	key     string
	url     string
}

func newFakeAccount(t *testing.T) *fakeAccount {
	t.Helper()
	pub, _, _ := ed25519.GenerateKey(nil)
	a := &fakeAccount{items: map[string][]map[string]any{}, key: base64.StdEncoding.EncodeToString(pub)}
	ts := httptest.NewServer(a)
	t.Cleanup(ts.Close)
	a.url = ts.URL
	return a
}

func (a *fakeAccount) client() *telnyx {
	return &telnyx{base: a.url, key: liveKey, http: &http.Client{Timeout: 5 * time.Second}}
}

func (a *fakeAccount) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+liveKey {
		telnyxError(w, http.StatusUnauthorized, "10009", "Authentication failed", "No such key")
		return
	}
	if r.URL.Path == "/public_key" {
		if a.key == "" {
			telnyxError(w, http.StatusNotFound, "10005", "Resource not found", "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"record_type": "public_key", "public": a.key}})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	path := "/" + parts[0]
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	switch r.Method {
	case http.MethodGet:
		found := []map[string]any{}
		for _, item := range a.items[path] {
			ok := true
			for k, v := range r.URL.Query() {
				field, op, _ := strings.Cut(strings.TrimPrefix(k, "filter["), "]")
				if !strings.HasPrefix(k, "filter[") {
					continue
				}
				have, _ := item[field].(string)
				switch {
				case op == "[contains]":
					ok = ok && strings.Contains(have, v[0])
				case field == "phone_number": // as Telnyx: anything but digits finds nothing
					ok = ok && !strings.Contains(v[0], "+") && strings.Contains(have, v[0])
				default:
					ok = ok && have == v[0]
				}
			}
			if ok {
				found = append(found, item)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": found})
	case http.MethodPost:
		body["id"] = "id-" + newUUID()
		a.items[path] = append(a.items[path], body)
		a.made = append(a.made, path)
		writeJSON(w, http.StatusOK, map[string]any{"data": body})
	case http.MethodPatch:
		for _, item := range a.items[path] {
			if item["id"] == parts[1] {
				for k, v := range body {
					item[k] = v
				}
				a.changed = append(a.changed, r.URL.Path)
				writeJSON(w, http.StatusOK, map[string]any{"data": item})
				return
			}
		}
		telnyxError(w, http.StatusNotFound, "10005", "Resource not found", "")
	}
}

func (a *fakeAccount) addNumber(phone, connection, profile string) {
	a.items["/phone_numbers"] = append(a.items["/phone_numbers"], map[string]any{"id": "n" + phone[1:], "phone_number": phone, "status": "active",
		"connection_id": connection, "messaging_profile_id": profile})
}

// With the API key alone, what calls and texts need is made once, set as they need it, and found again at the next start.
func TestTheAPIKeyAloneSetsTelnyxUp(t *testing.T) {
	a := newFakeAccount(t)
	ctx := context.Background()
	first := a.client()
	if err := first.setUp(ctx); err != nil {
		t.Fatal(err)
	}
	if len(a.made) != 4 || first.connectionID == "" || first.sipConnID == "" || first.profileID == "" {
		t.Fatalf("made %v; %q %q %q", a.made, first.connectionID, first.sipConnID, first.profileID)
	}
	app, sip, texts := a.items["/call_control_applications"][0], a.items["/credential_connections"][0], a.items["/messaging_profiles"][0]
	profile := a.items["/outbound_voice_profiles"][0]
	if app["webhook_event_url"] != ownWebhookURL || app["webhook_api_version"] != "2" || app["outbound"].(map[string]any)["outbound_voice_profile_id"] != profile["id"] {
		t.Fatalf("the calls application: %v", app)
	}
	user, _ := sip["user_name"].(string)
	if sip["sip_uri_calling_preference"] != "internal" || sip["outbound"] != nil || len(user) < 4 || len(user) > 32 || len(sip["password"].(string)) < 8 {
		t.Fatalf("the browser phones' connection: %v", sip)
	}
	if texts["webhook_url"] != ownWebhookURL || texts["webhook_api_version"] != "2" {
		t.Fatalf("the texts profile: %v", texts)
	}

	profile["whitelisted_destinations"] = []any{"US"} // the owner's own choice on the portal
	app["webhook_api_version"] = "1"                  // and one that would stop calls working
	again := a.client()
	if err := again.setUp(ctx); err != nil {
		t.Fatal(err)
	}
	if len(a.made) != 4 || again.connectionID != first.connectionID || again.sipConnID != first.sipConnID || again.profileID != first.profileID {
		t.Fatalf("the second start made %v", a.made[4:])
	}
	if len(a.changed) != 1 || app["webhook_api_version"] != "2" || len(profile["whitelisted_destinations"].([]any)) != 1 {
		t.Fatalf("put right: %v; %v; %v", a.changed, app, profile)
	}

	given := &telnyx{base: a.url, key: liveKey, connectionID: "c", sipConnID: "s", profileID: "p", http: http.DefaultClient}
	if err := given.setUp(ctx); err != nil || len(a.made) != 4 || given.connectionID != "c" {
		t.Fatalf("ids given in the settings were not kept: %v %v", err, a.made)
	}

	if key, err := first.publicKey(ctx); err != nil || key != a.key {
		t.Fatalf("public key: %q %v", key, err)
	}
	a.key = ""
	if _, err := first.publicKey(ctx); err == nil || !strings.Contains(err.Error(), "TELNYX_PUBLIC_KEY") {
		t.Fatalf("no public key: %v", err)
	}
	wrong := a.client()
	wrong.key = "KEY-wrong"
	if err := wrong.setUp(ctx); !errors.Is(err, errCarrier) || strings.Contains(err.Error(), wrong.key) {
		t.Fatalf("a wrong key: %v", err)
	}
}

func TestABoughtNumberIsSentHere(t *testing.T) {
	a := newFakeAccount(t)
	ctx := context.Background()
	c := a.client()
	c.connectionID, c.profileID = "calls", "texts"
	a.addNumber("+15125550111", "another-app", "")
	a.addNumber("+15125550122", "", "another-profile")
	if phone, err := c.freeNumber(ctx); err != nil || phone != "" {
		t.Fatalf("a number something else uses was taken: %q %v", phone, err)
	}
	a.addNumber("+15125550133", "", "")
	if phone, err := c.freeNumber(ctx); err != nil || phone != "+15125550133" {
		t.Fatalf("the free number: %q %v", phone, err)
	}
	if err := c.attachNumber(ctx, "+15125550133"); err != nil {
		t.Fatal(err)
	}
	if n := a.items["/phone_numbers"][2]; n["connection_id"] != "calls" || n["messaging_profile_id"] != "texts" {
		t.Fatalf("the number: %v", n)
	}
	a.changed = nil
	if err := c.attachNumber(ctx, "+15125550133"); err != nil || len(a.changed) != 0 {
		t.Fatalf("set up twice: %v %v", a.changed, err)
	}
	if err := c.attachNumber(ctx, "+15125550199"); !errors.Is(err, errNotOurNumber) {
		t.Fatalf("a number not on the account: %v", err)
	}
}

func TestARealKeyGoesLiveAndAnythingElseSimulates(t *testing.T) {
	load := func(r role, extra map[string]string) (config, error) {
		env := map[string]string{"DATABASE_URL": "postgres://x", "AUTH_JWKS_URL": "http://auth/jwks", "AUTHZ_URL": "http://authz", "CRM_URL": "http://crm",
			"AUTHZ_TOKEN": strings.Repeat("a", 32), "CRM_TOKEN": strings.Repeat("b", 32)}
		for k, v := range extra {
			env[k] = v
		}
		return loadConfigFor(r, func(k string) string { return env[k] })
	}
	c, err := load(roleAll, map[string]string{"TELNYX_API_KEY": liveKey})
	if err != nil || c.simulate || c.webhookURL != ownWebhookURL {
		t.Fatalf("a real key: %v simulate %v webhook %q", err, c.simulate, c.webhookURL)
	}
	for name, extra := range map[string]map[string]string{
		"no key":               {},
		"any other value":      {"TELNYX_API_KEY": "sim-key-of-any-length-at-all"},
		"simulate asked for":   {"TELNYX_API_KEY": liveKey, "TELNYX_MODE": "simulate"},
		"an outside simulator": {"TELNYX_API_KEY": liveKey, "TELNYX_API_URL": "http://sim/v2", "TELNYX_PUBLIC_KEY": "k"},
	} {
		if c, err := load(roleAll, extra); err != nil || !c.simulate || c.fromNumber == "" {
			t.Fatalf("%s: %v simulate %v from %q", name, err, c.simulate, c.fromNumber)
		}
	}
	if _, err := load(roleAll, map[string]string{"TELNYX_MODE": "live"}); err == nil {
		t.Fatal("live without a key started")
	}
	if _, err := load(rolePhoneAPI, map[string]string{"TELNYX_API_KEY": liveKey}); err == nil {
		t.Fatal("a split container went live without its webhook address")
	}
}

// Going live, nothing the simulator made is taken for the carrier's: browser logins are made again and a simulated "verified" business
// does not open calling. The real ones stay.
func TestGoingLiveForgetsTheSimulator(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	other := newUUID()
	run := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.s.st.db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	run(`INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, 'cred-sim', 'simlogin')`, e.user)
	run(`INSERT INTO carrier_registrations (org_id, business, brand_id, brand_identity, campaign_id, campaign_status) VALUES ($1, '{"legal_name":"Oak LLC"}', 'b-sim', 'VERIFIED', 'c-sim', 'MNO_PROVISIONED')`, e.org)
	run(`INSERT INTO carrier_registrations (org_id, brand_id, brand_identity, simulated) VALUES ($1, 'b-real', 'VERIFIED', false)`, other)
	run(`UPDATE numbers SET campaign_status = 'ASSIGNED'`)

	a := newFakeAccount(t)
	cfg := config{apiKey: liveKey, apiURL: a.url, fromNumber: "+15125550100"}
	over, err := goLive(ctx, e.s.st, &cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(over) != 1 || over[0] != e.org {
		t.Fatalf("starting over: %v", over)
	}
	if cfg.connectionID == "" || cfg.sipConnectionID == "" || cfg.profileID == "" || cfg.publicKey != a.key || cfg.fromNumber != "" {
		t.Fatalf("the settings: %q %q %q, own key %v, from %q", cfg.connectionID, cfg.sipConnectionID, cfg.profileID, cfg.publicKey == a.key, cfg.fromNumber)
	}
	sim, err := e.s.loadRegistration(ctx, e.org)
	if err != nil || sim.verified() || sim.state() != "not_submitted" || sim.Business.LegalName != "Oak LLC" {
		t.Fatalf("the simulated registration: %+v %v", sim, err)
	}
	if real, err := e.s.loadRegistration(ctx, other); err != nil || !real.verified() {
		t.Fatalf("the real registration: %+v %v", real, err)
	}
	var logins, assigned int
	if err := e.s.st.db.QueryRow(ctx, `SELECT (SELECT count(*) FROM agent_credentials), (SELECT count(*) FROM numbers WHERE campaign_status <> '')`).Scan(&logins, &assigned); err != nil || logins != 0 || assigned != 0 {
		t.Fatalf("left over: %d logins, %d numbers on a campaign, %v", logins, assigned, err)
	}

	run(`INSERT INTO agent_credentials (user_id, credential_id, sip_username, connection_id) VALUES ($1, 'cred-real', 'reallogin', $2)`, e.user, cfg.sipConnectionID)
	if over, err = goLive(ctx, e.s.st, &cfg); err != nil || len(over) != 0 || len(a.made) != 4 {
		t.Fatalf("the next start: %v %v made %v", over, err, a.made)
	}
	if err := e.s.st.db.QueryRow(ctx, `SELECT count(*) FROM agent_credentials`).Scan(&logins); err != nil || logins != 1 {
		t.Fatalf("a real login did not survive a restart: %d %v", logins, err)
	}
}

// The first agency to call gets the number the owner bought, with nobody setting it up; a second agency never takes one that way.
func TestTheFirstAgencyGetsTheNumberTheOwnerBought(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	if _, err := e.s.st.db.Exec(ctx, `DELETE FROM numbers`); err != nil {
		t.Fatal(err)
	}
	a := newFakeAccount(t)
	c := a.client()
	c.connectionID, c.profileID = "calls", "texts"
	e.s.carrier, e.s.cfg.simulate, e.s.cfg.fromNumber = c, false, ""
	first, lead := scope{orgID: e.org, userID: e.user}, leadInfo{Phone: "+15125550177"}
	if from, err := e.s.numberFor(ctx, first, lead, "", "calls"); err == nil {
		t.Fatalf("called from %q with no number bought", from)
	}
	a.addNumber("+15125550133", "", "")
	a.addNumber("+15125550144", "", "")
	for range 2 {
		if from, err := e.s.numberFor(ctx, first, lead, "", "calls"); err != nil || from != "+15125550133" {
			t.Fatalf("the first agency: %q %v", from, err)
		}
	}
	if n := a.items["/phone_numbers"][0]; n["connection_id"] != "calls" || n["messaging_profile_id"] != "texts" {
		t.Fatalf("its calls and texts do not come here: %v", n)
	}
	second := scope{orgID: newUUID(), userID: newUUID()}
	if from, err := e.s.numberFor(ctx, second, lead, "", "calls"); err == nil {
		t.Fatalf("a second agency took %q", from)
	}
	if status, _ := e.call("PUT", "/api/v1/numbers/+15125550188", map[string]any{"user_id": e.user}); status != http.StatusConflict {
		t.Fatalf("a number not on the account was accepted: %d", status)
	}
	if status, out := e.call("PUT", "/api/v1/numbers/+15125550144", map[string]any{"user_id": e.user}); status != 200 || a.items["/phone_numbers"][1]["connection_id"] != "calls" {
		t.Fatalf("a second number: %d %v", status, out)
	}
}
