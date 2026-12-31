package telnyx

import (
	"bytes"
	"callerwhale/authverify/authverifytest"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// The database tests need a disposable PostgreSQL: DIALER_TEST_DATABASE_URL. Each test drops and remakes the dialer_sms
// schema. Without it they are skipped.

type fakeRules struct{ grants map[string]grantReply }

func (f *fakeRules) grant(_ context.Context, user, org string, _ bool) (grantReply, error) {
	if g, ok := f.grants[user+"|"+org]; ok {
		return g, nil
	}
	return grantReply{Code: "not_member", Reason: "You are not in this workspace."}, nil
}

// fakeCRM stands in for crm-core's /internal/v1/dialer routes: leads to call, and the call log, one entry per operation id.
type fakeCRM struct {
	mu         sync.Mutex
	ranks      map[string]string // user|lead -> rank toward the lead's thread
	leads      map[string]*leadInfo
	numbers    map[string]leadInfo       // what the CRM says of a typed number that is not a lead
	logged     map[string]map[string]any // operation id -> payload
	reports    int                       // every recordCall, repeats included
	recordings map[string]map[string]any
	blocks     map[string]map[string]any // phone -> the last block asked for (step 25)
	statuses   map[string]string         // user -> the last status told to the CRM
	statusDown bool                      // the CRM refuses status changes as if down (TEL-28)
	statusLog  []string                  // each status change the CRM took, "status@HH:MM" of when it was made
	carriers   map[string]map[string]any // org -> the last carrier standing told (step 39)
	toErase    []erasure                 // numbers to erase after a data request (step 44), and the ids done
	erased     []string
	waitingWS  []workspaceExport // workspace downloads waiting for the calls and texts (CRM-37), and what was sent
	wsTables   map[string][]byte // id/table -> the gzipped JSON lines
	wsDone     []string
	clearedAt  *time.Time
	aiCosts    []aiUsage    // what each AI answer cost, told to the CRM (CRM-48)
	blocksDown bool         // the CRM does not take blocks (TEL-23 review)
	picked     ownerChoices // the owner's choices, and whether the CRM cannot be asked for them
	pickedDown bool
	gone       func([]numberPeople) []numberPeople // D439: numbers whose person or team left
	callerDown bool                                // the CRM does not say who calls
	blind      map[string]bool                     // people who see none of the leads
	outside    map[string]bool                     // people the CRM refuses every lead
	masked     map[string]bool                     // people who see numbers masked (D163)
	findsNone  bool                                // the number's owner sees none of the leads
	blockLog   []string                            // what the CRM took, in order: "block" or "lift" (TEL-23 review)
}

// numberPeople answers with gone's idea of who a number belongs to now.
func (f *fakeCRM) numberPeople(_ context.Context, _ string, numbers []numberPeople) ([]numberPeople, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.gone == nil {
		return nil, nil
	}
	return f.gone(numbers), nil
}

func (f *fakeCRM) aiCost(_ context.Context, _, _ string, used aiUsage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.aiCosts = append(f.aiCosts, used)
	return nil
}

func (f *fakeCRM) ownerChoices(context.Context) (ownerChoices, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pickedDown {
		return ownerChoices{}, errors.New("the CRM is down")
	}
	return f.picked, nil
}

func (f *fakeCRM) erasures(context.Context) ([]erasure, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]erasure{}, f.toErase...), nil
}

func (f *fakeCRM) workspaceExports(context.Context) ([]workspaceExport, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]workspaceExport{}, f.waitingWS...), nil
}

func (f *fakeCRM) sendWorkspaceTable(_ context.Context, id, table string, body io.Reader) error {
	b, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.wsTables == nil {
		f.wsTables = map[string][]byte{}
	}
	f.wsTables[id+"/"+table] = b
	return nil
}

func (f *fakeCRM) workspaceDone(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wsDone = append(f.wsDone, id)
	f.waitingWS = nil
	return nil
}

func (f *fakeCRM) erasureDone(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.erased = append(f.erased, id)
	f.toErase = nil
	return nil
}

func (f *fakeCRM) status(_ context.Context, _, user, status string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.statusDown {
		return errors.New("the CRM is down")
	}
	f.statusLog = append(f.statusLog, status+"@"+at.UTC().Format("15:04"))
	if f.statuses == nil {
		f.statuses = map[string]string{}
	}
	f.statuses[user] = status
	return nil
}

func (f *fakeCRM) carrier(_ context.Context, org string, standing map[string]any) (carrierReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.carriers == nil {
		f.carriers = map[string]map[string]any{}
	}
	f.carriers[org] = standing
	return carrierReply{ClearedAt: f.clearedAt, ClearNote: "Reviewed"}, nil
}

func (f *fakeCRM) block(_ context.Context, _, _, phone, lead string, payload map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.blocksDown {
		return errors.New("the CRM is down")
	}
	if payload["lift"] == true {
		f.blockLog = append(f.blockLog, "lift")
	} else {
		f.blockLog = append(f.blockLog, "block")
	}
	if f.blocks == nil {
		f.blocks = map[string]map[string]any{}
	}
	if payload["lift"] == true {
		delete(f.blocks, e164(phone))
		return nil
	}
	f.blocks[e164(phone)] = payload
	return nil
}

func (f *fakeCRM) lead(_ context.Context, _, user, id string) (leadInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l := f.leads[id]
	if l == nil || f.outside[user] {
		return leadInfo{}, errCRMRefused{"The lead was not found"}
	}
	out := *l
	// Each person's rank toward the lead's thread (step 10), as the CRM would answer it.
	out.Rank = f.ranks[user+"|"+id]
	b := f.blocks[e164(l.Phone)]
	out.BlockedCalls, out.BlockedTexts = l.DoNotCall || b["calls"] == true, l.DoNotCall || b["texts"] == true
	out.Found, out.MayCall = true, !out.BlockedCalls
	if out.BlockedCalls || out.BlockedTexts {
		out.Reason, out.BlockReason = "This lead is do-not-call.", "This number asked this agency to stop."
	}
	return out, nil
}

// number answers for a typed number: the lead it is, else whatever the test set for it (numbers), else that it may be called.
func (f *fakeCRM) number(_ context.Context, _, _, phone string) (leadInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.blocks[e164(phone)]; b["calls"] == true {
		return leadInfo{Phone: phone, Reason: "This number asked this agency to stop."}, nil
	}
	for id, l := range f.leads {
		if e164(l.Phone) == e164(phone) {
			return leadInfo{LeadID: id, Phone: phone, MayCall: true}, nil
		}
	}
	if n, ok := f.numbers[phone]; ok {
		return n, nil
	}
	return leadInfo{Phone: phone, MayCall: true}, nil
}

// leadsSeen answers every lead the fake holds, but for people named in blind: those see none.
func (f *fakeCRM) leadsSeen(_ context.Context, _, user string, ids []string) ([]seenLead, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []seenLead
	for _, id := range ids {
		if l := f.leads[id]; l != nil && !f.blind[user] && !f.outside[user] {
			phone := l.Phone
			if l.PhoneShown != "" {
				phone = l.PhoneShown
			}
			out = append(out, seenLead{LeadID: id, Name: l.Name, Phone: phone, AssigneeID: l.AssigneeID})
		}
	}
	return out, nil
}

// strangers and strangerLead answer as services/crm-core/strangers.go does.
func (f *fakeCRM) strangers(_ context.Context, _, user string, phones []string) (strangersReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.callerDown {
		return strangersReply{}, errors.New("the CRM is down")
	}
	out := strangersReply{Masked: f.masked[user], MayAdd: true}
	for _, phone := range phones {
		for id, l := range f.leads {
			if e164(l.Phone) == e164(phone) {
				out.Leads = append(out.Leads, strangerIsLead{Phone: phone, LeadID: id, AssigneeID: l.AssigneeID})
				break
			}
		}
	}
	return out, nil
}

func (f *fakeCRM) strangerLead(_ context.Context, _, user, id, phone, lead, name string) (opAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if lead == "" {
		lead = newUUID()
		f.leads[lead] = &leadInfo{LeadID: lead, Name: name, AssigneeID: user}
	} else if f.masked[user] {
		return opAnswer{ID: id, Status: "rejected", Message: "You see this lead's number masked, so you cannot change it"}, nil
	}
	f.leads[lead].Phone = phone
	return opAnswer{ID: id, Status: "applied", Result: map[string]any{"id": lead}}, nil
}

func (f *fakeCRM) findLead(_ context.Context, _, _, phone string) (leadInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.findsNone {
		return leadInfo{}, nil
	}
	for _, l := range f.leads {
		if e164(l.Phone) == e164(phone) {
			out := *l
			out.Found = true
			return out, nil
		}
	}
	return leadInfo{}, nil
}

// caller is the lead with this number, whoever works it.
func (f *fakeCRM) caller(_ context.Context, _, user, phone string) (leadInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.callerDown {
		return leadInfo{}, errors.New("the CRM is down")
	}
	for id, l := range f.leads {
		if e164(l.Phone) == e164(phone) {
			out := *l
			out.Found, out.LeadID = true, id
			return out, nil
		}
	}
	return leadInfo{PhoneShown: shownPhone(phone, f.masked[user])}, nil
}

func (f *fakeCRM) recordCall(_ context.Context, _, _, id string, payload map[string]any) (opAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reports++
	if _, ok := f.logged[id]; ok {
		return opAnswer{ID: id, Status: "duplicate"}, nil
	}
	l := f.leads[payload["lead_id"].(string)]
	if l != nil && l.DoNotCall {
		return opAnswer{ID: id, Status: "rejected", Message: "This lead is do-not-call; calls cannot be logged"}, nil
	}
	f.logged[id] = payload
	if l != nil && payload["outcome"] == "Do not call" {
		l.DoNotCall = true
	}
	return opAnswer{ID: id, Status: "applied"}, nil
}

func (f *fakeCRM) addRecording(_ context.Context, _, _, id string, payload map[string]any) (opAnswer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recordings[id] = payload
	return opAnswer{ID: id, Status: "applied"}, nil
}

type env struct {
	t      *testing.T
	s      *server
	ts     *httptest.Server
	sim    *simulator
	crm    *fakeCRM
	fx     authverifytest.Fixture
	clock  time.Time
	clockM sync.Mutex
	org    string
	user   string
	number string
}

func (e *env) now() time.Time {
	e.clockM.Lock()
	defer e.clockM.Unlock()
	return e.clock
}

func (e *env) advance(d time.Duration) {
	e.clockM.Lock()
	e.clock = e.clock.Add(d)
	e.clockM.Unlock()
}

func newEnv(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("DIALER_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set DIALER_TEST_DATABASE_URL to run the database tests")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec(ctx, `DROP SCHEMA IF EXISTS dialer_sms CASCADE`); err != nil {
		t.Fatal(err)
	}
	conn.Close(ctx)
	st, err := openStore(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.close)
	// The Wednesday of this week, afternoon in UTC: leads are called and texted only within the hours of their day (step 21),
	// and the law is stricter at weekends.
	now := time.Now().UTC()
	now = now.AddDate(0, 0, int(time.Wednesday-now.Weekday()))
	e := &env{t: t, clock: time.Date(now.Year(), now.Month(), now.Day(), 15, 0, 0, 0, time.UTC), org: newUUID(), user: newUUID(), number: "+15125550100",
		crm: &fakeCRM{leads: map[string]*leadInfo{}, logged: map[string]map[string]any{}, recordings: map[string]map[string]any{}}}
	e.fx = authverifytest.NewFixture(t)
	jwks := e.fx.JWKS("k1")
	rules := &fakeRules{grants: map[string]grantReply{e.user + "|" + e.org: {Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"call", "message", "admin"}}}}
	var h http.Handler
	e.ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { h.ServeHTTP(w, r) }))
	t.Cleanup(e.ts.Close)
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	cfg := config{simulate: true, amdMode: "detect", ringSeconds: 30, settleDelay: 5 * time.Second, wrapup: 10 * time.Minute, noTimers: true, apiKey: "sim-key", crmToken: strings.Repeat("c", 32), fromNumber: e.number,
		captionsURL: "wss://captions.test/media", captionsToken: strings.Repeat("k", 40)}
	e.sim = newSimulator(key, "sim-key", e.ts.URL+"/webhooks/telnyx", 0)
	e.sim.CaptionsToken = cfg.captionsToken
	e.sim.now = e.now
	e.s = &server{cfg: cfg, st: st, keys: authverifytest.ServeKeys(t, &jwks, nil), rules: rules, crm: e.crm, sim: e.sim, now: e.now, picked: &keptChoices{}, teams: &sync.Map{},
		webhookKey: key.Public().(ed25519.PublicKey),
		carrier:    &telnyx{base: e.ts.URL + "/telnyx-sim/v2", key: "sim-key", connectionID: "sim-connection", simulate: true, http: &http.Client{Timeout: 10 * time.Second}}}
	e.s.reg = e.s.carrier.(*telnyx)
	h = e.s.handler()
	if status, out := e.giveNumber(e.number, map[string]any{"user_id": e.user}); status != 200 {
		t.Fatalf("number: %d %v", status, out)
	}
	return e
}

func (e *env) addLead(phone string) string {
	id := newUUID()
	e.crm.mu.Lock()
	e.crm.leads[id] = &leadInfo{LeadID: id, Name: "Lead " + phone, Phone: phone}
	e.crm.mu.Unlock()
	return id
}

func (e *env) call(method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+path, reader)
	req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
		m["sub"], m["iat"], m["exp"] = e.user, e.now().Unix(), e.now().Add(time.Hour).Unix()
	}))
	req.Header.Set("x-callerwhale-org", e.org)
	return e.send(req)
}

// staff asks what crm-core asks for Caller Whale's staff.
func (e *env) staff(method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, e.ts.URL+"/internal/v1/numbers"+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+e.s.cfg.crmToken)
	return e.send(req)
}

// giveNumber is staff giving the agency a number, or changing it.
func (e *env) giveNumber(phone string, ask map[string]any) (int, map[string]any) {
	e.t.Helper()
	body := map[string]any{"org_id": e.org, "staff": "Test"}
	maps.Copy(body, ask)
	return e.staff("PUT", "/"+phone, body)
}

func (e *env) simCall(path string, body any) (int, map[string]any) {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", e.ts.URL+"/telnyx-sim"+path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer sim-key")
	return e.send(req)
}

func (e *env) send(req *http.Request) (int, map[string]any) {
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *env) loadCall(id string) *callRow {
	e.t.Helper()
	c, err := e.s.loadCall(context.Background(), nil, `id = $1`, id)
	if err != nil || c == nil {
		e.t.Fatalf("call %s: %v", id, err)
	}
	return c
}

// settle lets the settle delay pass and settles what is due, as the periodic sweep does.
func (e *env) settle() {
	e.advance(e.s.cfg.settleDelay + time.Second)
	e.s.settleDue(context.Background())
}
