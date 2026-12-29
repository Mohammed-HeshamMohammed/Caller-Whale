package telnyx

// The Telnyx simulator: Telnyx's REST API (the parts the dialer uses) and the webhooks Telnyx would send, signed the same way,
// so the dialer's real code path can be tried before any minute is bought. Which scenario a call plays comes from the
// X-Sim-Scenario header the dialer sends in simulate mode (the API or CLI picker), or else from the last four digits of the
// number dialled (scenarios.go), or else "human_answered".
//
// It runs inside the dialer (TELNYX_MODE=simulate, mounted at /telnyx-sim/) or on its own (`dialer-sms sim`). Time runs at
// SIM_SPEED times real time; the tests run it with speed 0, where nothing happens until drain() plays the steps in order.
// Dupes sends every webhook twice; Reorder reverses webhooks that happen together and holds each call's call.initiated back
// until after the next one, as Telnyx may.

import (
	"bytes"
	"cmp"
	"crypto/ed25519"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type simulator struct {
	key     ed25519.PrivateKey
	apiKey  string
	webhook string
	client  *http.Client
	speed   float64 // 0: manual (drain)
	// CaptionsToken stands in for our speech engine (engines/speech-engine): with it, a streamed call's lines are sent to the dialer as
	// that server would send them. Empty: streamed audio goes nowhere.
	CaptionsToken string
	now           func() time.Time

	mu    sync.Mutex
	calls map[string]*simCall
	// The calls joined (call|role) and the plain actions asked for (call|action), for tests to read.
	supervisors []string
	actions     []string
	pending     []simStep
	seq         int64
	Dupes       bool
	Reorder     bool
	NoPickUp    []string // the logins of browser phones that ring and are not answered
	// OutboundProfile: the credential SIP connection has an outbound voice profile (TEL-34), so browsers could dial out.
	OutboundProfile bool
	refuseDials     int // how many of the next calls are refused, as when the account has too many at once
	journal         []simEntry
	brands          map[string]*simBrand // 10DLC
	campaigns       map[string]string    // campaign -> its brand
	onCampaign      map[string]string    // number -> its campaign
	numbers         []string             // bought
	orders          []*simOrder          // for numbers
	orderSaid       string               // how the next orders stand, when a test says: "pending", "lost" (sold, but no answer), "down" (nothing happened) or "refused"
	sold            map[string]bool      // numbers somebody else has just bought
	credit          string               // the account's money, when a test gave it some
	price           string               // of a number, when a test set one
	searchSaid      string               // why the next searches are refused, when a test says
	campaignSaid    map[string]string    // campaign -> its status, when a test gave it one
	numberSaid      map[string]string    // number -> its assignment's status, when a test gave it one
}

type simStep struct {
	at  time.Time
	seq int64
	c   *simCall
	fn  func()
}

type simEntry struct {
	At        time.Time `json:"at"`
	EventType string    `json:"event_type"`
	Call      string    `json:"call_control_id,omitempty"`
	Message   string    `json:"message_id,omitempty"`
	Status    int       `json:"status"`
	Attempt   int       `json:"attempt"`
}

type simCall struct {
	ccid, leg, session, from, to, state, direction, scenario, amdMode string
	timeout, limit                                                    int // seconds it may ring, and last
	t, start                                                          time.Time
	answered, ended, recording, captioning                            bool
	streamTrack                                                       string // what streaming_start asked for: inbound_track, outbound_track or both_tracks
	streamDetect                                                      string // what the stream's address asked of the voicemail detection
	streamCall, streamLang, streamTo                                  string // the call, language and translation the stream's address named, once its signature checked out
	recStart                                                          time.Time
	transferred                                                       *simCall
	parent                                                            *simCall
	held                                                              [][]byte
}

func newSimulator(key ed25519.PrivateKey, apiKey, webhook string, speed float64) *simulator {
	return &simulator{key: key, apiKey: apiKey, webhook: webhook, speed: speed, now: time.Now, calls: map[string]*simCall{},
		client: &http.Client{Timeout: 15 * time.Second}}
}

func (s *simulator) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/calls", s.auth(s.dial))
	mux.HandleFunc("POST /v2/calls/{id}/actions/{action}", s.auth(s.action))
	mux.HandleFunc("POST /v2/messages", s.auth(s.message))
	mux.HandleFunc("POST /v2/telephony_credentials", s.auth(func(w http.ResponseWriter, r *http.Request) {
		id := newUUID()
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "record_type": "credential", "sip_username": "gencred" + strings.ReplaceAll(id[:13], "-", "")}})
	}))
	mux.HandleFunc("POST /v2/telephony_credentials/{id}/token", s.auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("sim." + base64.RawURLEncoding.EncodeToString([]byte(r.PathValue("id"))) + ".token"))
	}))
	mux.HandleFunc("GET /v2/credential_connections/{id}", s.auth(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		var profile any
		if s.OutboundProfile {
			profile = "sim-outbound-profile"
		}
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": r.PathValue("id"), "record_type": "credential_connection",
			"outbound": map[string]any{"outbound_voice_profile_id": profile}}})
	}))
	mux.HandleFunc("GET /v2/recordings", s.auth(s.listRecordings))
	mux.HandleFunc("GET /v2/phone_numbers", s.auth(s.ownedNumbers))
	mux.HandleFunc("GET /v2/available_phone_numbers", s.auth(s.sellNumbers))
	mux.HandleFunc("POST /v2/number_reservations", s.auth(s.reserveNumbers))
	mux.HandleFunc("POST /v2/number_orders", s.auth(s.orderNumbers))
	mux.HandleFunc("GET /v2/number_orders", s.auth(s.listOrders))
	mux.HandleFunc("GET /v2/number_orders/{id}", s.auth(s.oneOrder))
	mux.HandleFunc("GET /v2/balance", s.auth(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"record_type": "balance", "available_credit": cmp.Or(s.credit, "100.00"), "currency": "USD"}})
	}))
	mux.HandleFunc("POST /v2/10dlc/brand", s.auth(s.brand))
	mux.HandleFunc("GET /v2/10dlc/brand", s.auth(s.listBrands))
	mux.HandleFunc("GET /v2/10dlc/brand/{id}", s.auth(s.brand))
	mux.HandleFunc("PUT /v2/10dlc/brand/{id}", s.auth(s.brand))
	mux.HandleFunc("PUT /v2/10dlc/brand/{id}/revet", s.auth(s.brand))
	mux.HandleFunc("POST /v2/10dlc/brand/{id}/smsOtp", s.auth(s.brandCode))
	mux.HandleFunc("PUT /v2/10dlc/brand/{id}/smsOtp", s.auth(s.brandCode))
	mux.HandleFunc("POST /v2/10dlc/campaignBuilder", s.auth(s.newCampaign))
	mux.HandleFunc("GET /v2/10dlc/campaign", s.auth(s.listCampaigns))
	mux.HandleFunc("GET /v2/10dlc/campaign/{id}", s.auth(s.campaign))
	mux.HandleFunc("DELETE /v2/10dlc/campaign/{id}", s.auth(s.endCampaign))
	mux.HandleFunc("POST /v2/10dlc/phone_number_campaigns", s.auth(s.numberCampaign))
	mux.HandleFunc("PUT /v2/10dlc/phone_number_campaigns/{phone}", s.auth(s.numberCampaign))
	mux.HandleFunc("GET /v2/10dlc/phone_number_campaigns/{phone}", s.auth(s.whichCampaign))
	mux.HandleFunc("DELETE /v2/10dlc/phone_number_campaigns/{phone}", s.auth(s.whichCampaign))
	mux.HandleFunc("POST /sim/inbound-call", s.auth(s.inboundCall))
	mux.HandleFunc("POST /sim/inbound-sms", s.auth(s.inboundText))
	mux.HandleFunc("POST /sim/say", s.auth(s.say))
	mux.HandleFunc("POST /sim/settings", s.auth(func(w http.ResponseWriter, r *http.Request) {
		var ask struct{ Dupes, Reorder *bool }
		_ = json.NewDecoder(r.Body).Decode(&ask)
		s.mu.Lock()
		if ask.Dupes != nil {
			s.Dupes = *ask.Dupes
		}
		if ask.Reorder != nil {
			s.Reorder = *ask.Reorder
		}
		out := map[string]any{"dupes": s.Dupes, "reorder": s.Reorder}
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, out)
	}))
	mux.HandleFunc("GET /sim/log", s.auth(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		out := append([]simEntry{}, s.journal...)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"webhooks": out})
	}))
	mux.HandleFunc("GET /sim/scenarios", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"scenarios": catalog})
	})
	return mux
}

// ownedNumbers, sellNumbers and orderNumbers are the account's numbers and buying more: ten for sale in every area code, at Telnyx's prices.
func (s *simulator) ownedNumbers(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []map[string]any{}
	for _, p := range s.numbers {
		out = append(out, map[string]any{"id": "sim-" + p, "phone_number": p, "status": "active"})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": out, "meta": map[string]any{"total_pages": 1}})
}

type simPlace struct{ area, city, state string }

func (s *simulator) sellNumbers(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.searchSaid != "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"errors": []map[string]any{{"code": "1", "title": "Refused", "detail": s.searchSaid}}})
		return
	}
	ask := func(name string) string { return r.URL.Query().Get("filter[" + name + "]") }
	places := []simPlace{{"512", "Austin", "TX"}, {"737", "Austin", "TX"}, {"214", "Dallas", "TX"}, {"305", "Miami", "FL"}, {"212", "New York City", "NY"}}
	area := ask("national_destination_code")
	if area != "" && !slices.ContainsFunc(places, func(p simPlace) bool { return p.area == area }) {
		places = append(places, simPlace{area, "SIMULATED", ""})
	}
	out := []map[string]any{}
	offer := func(phone string, at simPlace, features ...string) {
		can := []map[string]any{}
		for _, f := range features {
			can = append(can, map[string]any{"name": f})
		}
		out = append(out, map[string]any{"phone_number": phone, "features": can, "reservable": true,
			"region_information": []map[string]any{{"region_type": "country_code", "region_name": "US"}, {"region_type": "rate_center", "region_name": strings.ToUpper(at.city) + " ZONE 01"}, {"region_type": "state", "region_name": at.state}},
			"cost_information":   map[string]any{"upfront_cost": cmp.Or(s.price, "1.00"), "monthly_cost": "1.00", "currency": "USD"}})
	}
	for _, at := range places {
		if area != "" && area != at.area || ask("locality") != "" && ask("locality") != at.city || ask("administrative_area") != "" && ask("administrative_area") != at.state {
			continue
		}
		for i, found := 0, 0; i < 100 && found < 10; i++ {
			p := fmt.Sprintf("+1%s55501%02d", at.area, i)
			digits := p[2:]
			if area != "" { // like Telnyx: the digits asked for are then those after the area code
				digits = p[5:]
			}
			if !slices.Contains(s.numbers, p) && strings.HasPrefix(digits, ask("phone_number][starts_with")) && strings.Contains(digits, ask("phone_number][contains")) && strings.HasSuffix(digits, ask("phone_number][ends_with")) {
				offer(p, at, "voice", "sms")
				found++
			}
		}
	}
	if len(out) == 0 && ask("best_effort") == "true" { // what comes close: also a number that cannot text and a toll-free one, which nobody may be offered
		offer("+15125550190", places[0], "voice", "sms")
		offer("+15125550191", places[0], "voice")
		offer("+18885550192", places[0], "voice", "sms")
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

type simOrder struct {
	ID        string           `json:"id"`
	Status    string           `json:"status"`
	Reference string           `json:"customer_reference"`
	Phones    []map[string]any `json:"phone_numbers"`
}

type simNumbersAsk struct {
	Numbers []struct {
		Phone string `json:"phone_number"`
	} `json:"phone_numbers"`
	Reference string `json:"customer_reference"`
}

func (s *simulator) reserveNumbers(w http.ResponseWriter, r *http.Request) {
	var ask simNumbersAsk
	_ = json.NewDecoder(r.Body).Decode(&ask)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []map[string]any{}
	for _, n := range ask.Numbers {
		status := "success"
		if s.sold[n.Phone] || slices.Contains(s.numbers, n.Phone) {
			status = "failure"
		}
		out = append(out, map[string]any{"phone_number": n.Phone, "status": status, "expired_at": s.now().Add(30 * time.Minute).UTC().Format(time.RFC3339)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": newUUID(), "status": "success", "customer_reference": ask.Reference, "phone_numbers": out}})
}

func (s *simulator) orderNumbers(w http.ResponseWriter, r *http.Request) {
	var ask simNumbersAsk
	_ = json.NewDecoder(r.Body).Decode(&ask)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.orderSaid == "refused" {
		telnyxError(w, http.StatusUnprocessableEntity, "85001", "Numbers unavailable", "These numbers are no longer for sale.")
		return
	}
	if s.orderSaid == "down" {
		telnyxError(w, http.StatusBadGateway, "10007", "Bad gateway", "")
		return
	}
	o := &simOrder{ID: newUUID(), Status: "success", Reference: ask.Reference}
	for _, n := range ask.Numbers {
		o.Phones = append(o.Phones, map[string]any{"phone_number": n.Phone, "status": "pending"})
	}
	s.orders = append(s.orders, o)
	if s.orderSaid == "pending" {
		o.Status = "pending"
	} else {
		s.fill(o)
	}
	if s.orderSaid == "lost" {
		telnyxError(w, http.StatusBadGateway, "10007", "Bad gateway", "")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": o})
}

// fill sells an order's numbers, but those somebody else has. s.mu is held.
func (s *simulator) fill(o *simOrder) {
	o.Status = "success"
	for _, n := range o.Phones {
		n["status"] = "success"
		if phone := n["phone_number"].(string); s.sold[phone] {
			n["status"], o.Status = "failure", "failure"
		} else {
			s.numbers = append(s.numbers, phone)
		}
	}
}

// listOrders leaves out how each number stands, as Telnyx does.
func (s *simulator) listOrders(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []map[string]any{}
	for _, o := range s.orders {
		if o.Reference == r.URL.Query().Get("filter[customer_reference]") {
			out = append(out, map[string]any{"id": o.ID, "status": o.Status, "customer_reference": o.Reference})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (s *simulator) oneOrder(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.orders {
		if o.ID == r.PathValue("id") {
			writeJSON(w, http.StatusOK, map[string]any{"data": o})
			return
		}
	}
	telnyxError(w, http.StatusNotFound, "10005", "Resource not found", "")
}

func (s *simulator) auth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if s.apiKey == "" || !constantEqual(strings.TrimSpace(token), s.apiKey) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"errors": []map[string]any{{"code": "10009", "title": "Authentication failed", "detail": "The API key is not the simulator's."}}})
			return
		}
		h(w, r)
	}
}

func telnyxError(w http.ResponseWriter, status int, code, title, detail string) {
	writeJSON(w, status, map[string]any{"errors": []map[string]any{{"code": code, "title": title, "detail": detail}}})
}

// ------------------------------------------------------------------------------------------------------------- time

// after runs fn at the call's time plus d: in real time divided by speed, or, in manual mode, when drain gets to it.
func (s *simulator) after(c *simCall, d time.Duration, fn func()) {
	s.mu.Lock()
	at := c.t.Add(d)
	s.seq++
	if s.speed <= 0 {
		s.pending = append(s.pending, simStep{at: at, seq: s.seq, c: c, fn: fn})
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	time.AfterFunc(time.Duration(float64(d)/s.speed), func() {
		s.mu.Lock()
		if at.After(c.t) {
			c.t = at
		}
		s.mu.Unlock()
		fn()
	})
}

// step plays the next waiting step (manual mode); false when none is left.
func (s *simulator) step() bool {
	s.mu.Lock()
	if len(s.pending) == 0 {
		s.mu.Unlock()
		return false
	}
	sort.SliceStable(s.pending, func(a, b int) bool {
		if !s.pending[a].at.Equal(s.pending[b].at) {
			return s.pending[a].at.Before(s.pending[b].at)
		}
		return s.pending[a].seq < s.pending[b].seq
	})
	st := s.pending[0]
	s.pending = s.pending[1:]
	if st.at.After(st.c.t) {
		st.c.t = st.at
	}
	s.mu.Unlock()
	st.fn()
	return true
}

// drain plays every waiting step in time order, including the steps the dialer's commands add, until none is left.
func (s *simulator) drain() {
	for i := 0; i < 10000; i++ {
		if !s.step() {
			return
		}
	}
	log.Print("WARN simulator: drain stopped after 10000 steps")
}

// ------------------------------------------------------------------------------------------------------------- webhooks

func (s *simulator) callPayload(c *simCall, extra map[string]any) map[string]any {
	p := map[string]any{
		"call_control_id": c.ccid, "call_leg_id": c.leg, "call_session_id": c.session, "connection_id": "sim-connection",
		"direction": c.direction, "from": c.from, "to": c.to, "state": "parked",
	}
	if c.state != "" {
		p["client_state"] = c.state
	}
	for k, v := range extra {
		p[k] = v
	}
	return p
}

func (s *simulator) envelope(eventType string, at time.Time, payload map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{
		"data": map[string]any{"record_type": "event", "id": newUUID(), "event_type": eventType, "occurred_at": at.UTC().Format(time.RFC3339Nano), "payload": payload},
		"meta": map[string]any{"attempt": 1, "delivered_to": s.webhook},
	})
	return b
}

// callEvents sends webhooks for a call that happen at the same moment.
func (s *simulator) callEvents(c *simCall, events ...[2]any) {
	s.mu.Lock()
	batch := make([][]byte, 0, len(events))
	held := false
	for _, e := range events {
		typ := e[0].(string)
		extra, _ := e[1].(map[string]any)
		body := s.envelope(typ, c.t, s.callPayload(c, extra))
		// An inbound call waits for the dialer to answer it, so its call.initiated is never held back.
		if s.Reorder && typ == "call.initiated" && c.direction == "outgoing" {
			c.held = append(c.held, body)
			held = true
			continue
		}
		batch = append(batch, body)
	}
	if !held && len(c.held) > 0 {
		// The held call.initiated goes out with this batch, and (reversed) after it.
		batch = append(append([][]byte{}, c.held...), batch...)
		c.held = nil
	}
	s.mu.Unlock()
	s.send(batch)
}

func (s *simulator) send(batch [][]byte) {
	s.mu.Lock()
	reorder, dupes := s.Reorder, s.Dupes
	s.mu.Unlock()
	if reorder {
		for i, j := 0, len(batch)-1; i < j; i, j = i+1, j-1 {
			batch[i], batch[j] = batch[j], batch[i]
		}
	}
	for _, body := range batch {
		s.post(body, 1)
		if dupes {
			s.post(body, 2)
		}
	}
}

func (s *simulator) post(body []byte, attempt int) {
	sig, ts := signWebhook(s.key, body, s.now())
	status := 0
	req, err := http.NewRequest(http.MethodPost, s.webhook, bytes.NewReader(body))
	if err == nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("telnyx-signature-ed25519", sig)
		req.Header.Set("telnyx-timestamp", ts)
		var res *http.Response
		if res, err = s.client.Do(req); err == nil {
			status = res.StatusCode
			res.Body.Close()
		}
	}
	if err != nil {
		log.Printf("WARN simulator: webhook not delivered: %v", err)
	}
	var env struct {
		Data struct {
			EventType string         `json:"event_type"`
			Payload   map[string]any `json:"payload"`
		} `json:"data"`
	}
	_ = json.Unmarshal(body, &env)
	entry := simEntry{At: s.now(), EventType: env.Data.EventType, Status: status, Attempt: attempt}
	entry.Call, _ = env.Data.Payload["call_control_id"].(string)
	if strings.HasPrefix(entry.EventType, "message.") {
		entry.Message, _ = env.Data.Payload["id"].(string)
	}
	s.mu.Lock()
	s.journal = append(s.journal, entry)
	if len(s.journal) > 500 {
		s.journal = s.journal[len(s.journal)-500:]
	}
	s.mu.Unlock()
}

func ev(eventType string, extra map[string]any) [2]any { return [2]any{eventType, extra} }

// ------------------------------------------------------------------------------------------------------------- calls

func (s *simulator) newCall(direction, from, to, state, scenario string) *simCall {
	c := &simCall{ccid: "v3:sim-" + newUUID(), leg: newUUID(), session: newUUID(), from: from, to: to, state: state,
		direction: direction, scenario: scenario, t: s.now()}
	c.start = c.t
	s.mu.Lock()
	s.calls[c.ccid] = c
	s.mu.Unlock()
	return c
}

func (s *simulator) dial(w http.ResponseWriter, r *http.Request) {
	var ask struct {
		To          string `json:"to"`
		From        string `json:"from"`
		Connection  string `json:"connection_id"`
		ClientState string `json:"client_state"`
		AMD         string `json:"answering_machine_detection"`
		Timeout     int    `json:"timeout_secs"`
		Limit       int    `json:"time_limit_secs"`
		Supervise   string `json:"supervise_call_control_id"`
		Role        string `json:"supervisor_role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&ask)
	// Joining a live call: a browser login that answers and listens, whispers or barges into the call.
	if ask.Supervise != "" && strings.HasPrefix(ask.To, "sip:") && ask.Connection != "" {
		s.mu.Lock()
		target := s.calls[ask.Supervise]
		s.mu.Unlock()
		if target == nil || s.isEnded(target) {
			telnyxError(w, http.StatusUnprocessableEntity, "90018", "Call has already ended", "The call to supervise is not active")
			return
		}
		leg := s.newCall("outgoing", ask.From, ask.To, ask.ClientState, "supervisor")
		s.mu.Lock()
		s.supervisors = append(s.supervisors, ask.Supervise+"|"+ask.Role)
		s.mu.Unlock()
		s.after(leg, 0, func() { s.callEvents(leg, ev("call.initiated", nil)) })
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"call_control_id": leg.ccid, "call_leg_id": leg.leg, "call_session_id": leg.session, "is_alive": true, "record_type": "call"}})
		return
	}
	if e164(ask.To) == "" || ask.From == "" || ask.Connection == "" {
		telnyxError(w, http.StatusUnprocessableEntity, "90015", "Invalid parameters", "to, from and connection_id are required")
		return
	}
	s.mu.Lock()
	full := s.refuseDials > 0
	if full {
		s.refuseDials--
	}
	s.mu.Unlock()
	if full {
		telnyxError(w, http.StatusForbidden, "10010", "Forbidden", "User channel limit exceeded D1")
		return
	}
	scenario := simScenarioFor(r.Header.Get("X-Sim-Scenario"), ask.To)
	c := s.newCall("outgoing", ask.From, ask.To, ask.ClientState, scenario)
	c.amdMode, c.timeout, c.limit = ask.AMD, ask.Timeout, ask.Limit
	if c.timeout <= 0 {
		c.timeout = 30
	}
	s.play(c)
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"call_control_id": c.ccid, "call_leg_id": c.leg, "call_session_id": c.session, "is_alive": true, "record_type": "call"}})
}

func (s *simulator) hangup(c *simCall, cause, source, sip string) {
	s.mu.Lock()
	if c.ended {
		s.mu.Unlock()
		return
	}
	c.ended = true
	rec, recStart, start, end, transferred := c.recording, c.recStart, c.start, c.t, c.transferred
	s.mu.Unlock()
	events := [][2]any{ev("call.hangup", map[string]any{"hangup_cause": cause, "hangup_source": source, "sip_hangup_cause": sip,
		"start_time": start.UTC().Format(time.RFC3339Nano), "end_time": end.UTC().Format(time.RFC3339Nano)})}
	if rec {
		events = append(events, savedRecording(c, recStart, end))
	}
	s.callEvents(c, events...)
	// A transferred lead's closer leg ends with it.
	if t := transferred; t != nil {
		s.hangup(t, "normal_clearing", "callee", "200")
	}
}

func savedRecording(c *simCall, start, end time.Time) [2]any {
	url := "https://sim.callerwhale.invalid/recordings/" + c.leg + ".mp3"
	return ev("call.recording.saved", map[string]any{"recording_urls": map[string]any{"mp3": url}, "public_recording_urls": map[string]any{"mp3": url},
		"recording_started_at": start.UTC().Format(time.RFC3339Nano), "recording_ended_at": end.UTC().Format(time.RFC3339Nano), "channels": "single"})
}

// listRecordings answers with links of its own, as the ones sent when a recording was saved stop working.
func (s *simulator) listRecordings(w http.ResponseWriter, r *http.Request) {
	session, found := r.URL.Query().Get("filter[call_session_id]"), []map[string]any{}
	s.mu.Lock()
	for _, c := range s.calls {
		if c.session == session && !c.recStart.IsZero() {
			found = append(found, map[string]any{"record_type": "recording", "call_control_id": c.ccid, "call_session_id": c.session, "status": "completed",
				"download_urls": map[string]any{"mp3": "https://sim.callerwhale.invalid/fresh/" + c.leg + ".mp3"}})
		}
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"data": found})
}

func (s *simulator) isEnded(c *simCall) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return c.ended
}

func (s *simulator) answer(c *simCall, amd string) {
	s.mu.Lock()
	if c.ended || c.answered {
		s.mu.Unlock()
		return
	}
	c.answered = true
	mode := c.amdMode
	s.mu.Unlock()
	events := [][2]any{ev("call.answered", nil)}
	if mode != "" && amd != "" {
		typ, result := "call.machine.detection.ended", amd
		if mode == "premium" {
			typ = "call.machine.premium.detection.ended"
			if amd == "human" {
				result = "human_residence"
			}
		}
		events = append(events, ev(typ, map[string]any{"result": result}))
	}
	s.callEvents(c, events...)
}

// play runs a dialled call's scenario.
func (s *simulator) play(c *simCall) {
	s.after(c, 0, func() { s.callEvents(c, ev("call.initiated", nil)) })
	talk := map[string]time.Duration{"human_answered": 45 * time.Second, "callback": 30 * time.Second, "do_not_call": 20 * time.Second, "dropped": 12 * time.Second,
		"unsure_answer": 30 * time.Second}
	switch c.scenario {
	case "human_answered", "callback", "do_not_call", "dropped", "unsure_answer":
		s.after(c, 4*time.Second, func() {
			if c.scenario == "unsure_answer" {
				s.answer(c, "not_sure")
			} else {
				s.answer(c, "human")
			}
			// What the lead says, heard by captions when the dialer started them.
			if line := scenarioLines[c.scenario]; line != "" {
				s.after(c, 5*time.Second, func() { s.speakLine(c, line) })
			}
			s.after(c, talk[c.scenario], func() {
				if c.scenario == "dropped" {
					s.hangup(c, "unspecified", "unknown", "")
				} else {
					s.hangup(c, "normal_clearing", "callee", "200")
				}
			})
		})
	case "transfer":
		s.after(c, 4*time.Second, func() {
			s.answer(c, "human")
			s.after(c, 2*time.Minute, func() { // nobody transferred: the lead gives up
				s.mu.Lock()
				transferred := c.transferred != nil
				s.mu.Unlock()
				if !transferred {
					s.hangup(c, "normal_clearing", "callee", "200")
				}
			})
		})
	case "voicemail", "voicemail_drop":
		s.after(c, 5*time.Second, func() {
			s.answer(c, "machine")
			if c.amdMode == "detect_beep" || c.amdMode == "premium" || c.amdMode == "greeting_end" {
				typ := "call.machine.greeting.ended"
				if c.amdMode == "premium" {
					typ = "call.machine.premium.greeting.ended"
				}
				s.after(c, 8*time.Second, func() {
					if !s.isEnded(c) {
						s.callEvents(c, ev(typ, map[string]any{"result": "beep_detected"}))
					}
				})
			}
			s.after(c, 90*time.Second, func() { s.hangup(c, "normal_clearing", "callee", "200") }) // the machine stops recording
		})
	case "no_answer":
		s.after(c, time.Duration(c.timeout)*time.Second, func() { s.hangup(c, "timeout", "unknown", "480") })
	case "caller_hangup":
		s.after(c, time.Duration(c.timeout)*time.Second, func() { s.hangup(c, "timeout", "unknown", "480") })
	case "busy":
		s.after(c, 2*time.Second, func() { s.hangup(c, "user_busy", "callee", "486") })
	case "disconnected":
		s.after(c, time.Second, func() { s.hangup(c, "unallocated_number", "unknown", "404") })
	case "carrier_failure":
		s.after(c, time.Second, func() { s.hangup(c, "unspecified", "unknown", "503") })
	case "rejected":
		s.after(c, 3*time.Second, func() { s.hangup(c, "call_rejected", "callee", "603") })
	default: // unknown: a person answers
		s.after(c, 4*time.Second, func() {
			s.answer(c, "human")
			s.after(c, 45*time.Second, func() { s.hangup(c, "normal_clearing", "callee", "200") })
		})
	}
}

// action is a Call Control command from the dialer.
func (s *simulator) action(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	c := s.calls[r.PathValue("id")]
	s.mu.Unlock()
	if c == nil {
		telnyxError(w, http.StatusNotFound, "10005", "Resource not found", "No call with that call_control_id")
		return
	}
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	if s.isEnded(c) {
		telnyxError(w, http.StatusUnprocessableEntity, "90018", "Call has already ended", "This call is no longer active")
		return
	}
	if cs, _ := body["client_state"].(string); cs != "" && r.PathValue("action") == "answer" {
		s.mu.Lock()
		c.state = cs
		s.mu.Unlock()
	}
	switch r.PathValue("action") {
	case "answer":
		s.after(c, 300*time.Millisecond, func() {
			s.answer(c, "")
			s.after(c, time.Minute, func() { s.hangup(c, "normal_clearing", "caller", "200") })
		})
	case "hangup":
		s.after(c, 200*time.Millisecond, func() {
			s.mu.Lock()
			answered := c.answered
			s.mu.Unlock()
			if answered {
				s.hangup(c, "normal_clearing", "caller", "200")
			} else {
				s.hangup(c, "originator_cancel", "caller", "487")
			}
		})
	case "record_start":
		s.mu.Lock()
		c.recording, c.recStart = true, c.t
		s.mu.Unlock()
		if most, ok := body["max_length"].(float64); ok && most > 0 {
			s.after(c, time.Duration(most)*time.Second, func() {
				s.mu.Lock()
				going := c.recording && !c.ended
				c.recording = c.recording && c.ended
				s.mu.Unlock()
				if going {
					s.callEvents(c, savedRecording(c, c.recStart, c.t))
				}
			})
		}
	case "playback_start":
		s.after(c, 300*time.Millisecond, func() { s.callEvents(c, ev("call.playback.started", map[string]any{"media_url": body["audio_url"]})) })
		s.after(c, 6*time.Second, func() {
			if !s.isEnded(c) {
				s.callEvents(c, ev("call.playback.ended", map[string]any{"media_url": body["audio_url"], "status": "completed"}))
			}
		})
	case "transfer":
		to, _ := body["to"].(string)
		// As Telnyx: client_state stays on the call being transferred, target_leg_client_state goes on the new leg.
		state, _ := body["target_leg_client_state"].(string)
		if own, _ := body["client_state"].(string); own != "" {
			s.mu.Lock()
			c.state = own
			s.mu.Unlock()
		}
		leg := s.newCall("outgoing", c.to, to, state, "closer")
		leg.parent, leg.t, leg.start = c, c.t, c.t
		if secs, ok := body["time_limit_secs"].(float64); ok {
			leg.limit = int(secs)
		}
		s.mu.Lock()
		c.transferred = leg
		s.mu.Unlock()
		s.after(leg, 0, func() { s.callEvents(leg, ev("call.initiated", nil)) })
		if login, _, _ := strings.Cut(strings.TrimPrefix(to, "sip:"), "@"); slices.Contains(s.NoPickUp, login) {
			ring, _ := body["timeout_secs"].(float64)
			s.after(leg, time.Duration(ring)*time.Second, func() {
				s.mu.Lock()
				if leg.t.After(c.t) {
					c.t = leg.t // the caller waited meanwhile
				}
				s.mu.Unlock()
				s.hangup(leg, "timeout", "unknown", "480")
			})
			break
		}
		s.after(leg, 3*time.Second, func() {
			s.answer(leg, "")
			s.callEvents(c, ev("call.bridged", nil))
			s.after(leg, 90*time.Second, func() { s.hangup(c, "normal_clearing", "callee", "200") })
		})
	case "streaming_start", "streaming_stop":
		s.mu.Lock()
		c.captioning = r.PathValue("action") == "streaming_start"
		if c.captioning {
			// As Telnyx: the lead's side unless asked for both. Then as our captions server: the stream's address must be signed.
			c.streamTrack, _ = body["stream_track"].(string)
			if c.streamTrack == "" {
				c.streamTrack = "inbound_track"
			}
			address, _ := body["stream_url"].(string)
			c.streamCall, c.streamLang, c.streamTo = s.openStream(address)
			if u, err := url.Parse(address); err == nil && c.streamCall != "" {
				c.streamDetect = u.Query().Get("detect")
			}
		}
		detecting := c.captioning && c.streamDetect != ""
		s.actions = append(s.actions, c.ccid+"|"+r.PathValue("action"))
		s.mu.Unlock()
		if detecting {
			s.after(c, 2*time.Second, func() { s.detect(c) })
		}
	case "speak":
		// As Telnyx: the plain "male" and "female" voices belong to the basic service; a request that does not ask for it gets premium.
		if v, _ := body["voice"].(string); (v == "female" || v == "male") && body["service_level"] != "basic" {
			telnyxError(w, http.StatusUnprocessableEntity, "90015", "Invalid parameters", "This voice needs service_level basic")
			return
		}
		s.mu.Lock()
		s.actions = append(s.actions, c.ccid+"|speak")
		s.mu.Unlock()
		s.after(c, 5*time.Second, func() {
			if !s.isEnded(c) {
				s.callEvents(c, ev("call.speak.ended", map[string]any{"status": "completed"}))
			}
		})
	case "record_stop", "playback_stop", "bridge", "record_pause", "record_resume":
		s.mu.Lock()
		s.actions = append(s.actions, c.ccid+"|"+r.PathValue("action"))
		s.mu.Unlock()
	default:
		telnyxError(w, http.StatusUnprocessableEntity, "90015", "Invalid parameters", "Unknown action "+r.PathValue("action"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"result": "ok"}})
}

// inboundCall is a lead calling a workspace number: {"from": "+1...", "to": "+1..."}.
func (s *simulator) inboundCall(w http.ResponseWriter, r *http.Request) {
	var ask struct{ From, To string }
	if err := json.NewDecoder(r.Body).Decode(&ask); err != nil || e164(ask.From) == "" || e164(ask.To) == "" {
		telnyxError(w, http.StatusUnprocessableEntity, "90015", "Invalid parameters", "from and to are phone numbers")
		return
	}
	c := s.newCall("incoming", e164(ask.From), e164(ask.To), "", "inbound_call")
	s.after(c, 0, func() { s.callEvents(c, ev("call.initiated", nil)) })
	s.after(c, 30*time.Second, func() { // nobody answered: the caller gives up
		s.mu.Lock()
		answered := c.answered
		s.mu.Unlock()
		if !answered {
			s.hangup(c, "originator_cancel", "caller", "487")
		}
	})
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"call_control_id": c.ccid}})
}

// ------------------------------------------------------------------------------------------------------------- texts

func (s *simulator) message(w http.ResponseWriter, r *http.Request) {
	var ask struct{ From, To, Text string }
	if err := json.NewDecoder(r.Body).Decode(&ask); err != nil || e164(ask.To) == "" || ask.From == "" || ask.Text == "" {
		telnyxError(w, http.StatusUnprocessableEntity, "40001", "Invalid parameters", "from, to and text are required")
		return
	}
	id := newUUID()
	fail := r.Header.Get("X-Sim-Scenario") == "sms_failed" || strings.HasSuffix(ask.To, "0099")
	c := &simCall{t: s.now()}
	base := func(status string) map[string]any {
		return map[string]any{"id": id, "record_type": "message", "direction": "outbound", "type": "SMS", "text": ask.Text,
			"from": map[string]any{"phone_number": ask.From}, "to": []any{map[string]any{"phone_number": ask.To, "status": status}}}
	}
	s.after(c, time.Second, func() { s.send([][]byte{s.envelope("message.sent", c.t, base("sent"))}) })
	s.after(c, 3*time.Second, func() {
		p := base("delivered")
		if fail {
			p = base("delivery_failed")
			p["errors"] = []any{map[string]any{"code": "40300", "title": "Blocked as spam", "detail": "The destination carrier blocked the message (simulated)."}}
		}
		s.send([][]byte{s.envelope("message.finalized", c.t, p)})
	})
	writeJSON(w, http.StatusOK, map[string]any{"data": base("queued")})
}

// inboundText is a lead texting a workspace number: {"from", "to", "text"}.
func (s *simulator) inboundText(w http.ResponseWriter, r *http.Request) {
	var ask struct{ From, To, Text string }
	if err := json.NewDecoder(r.Body).Decode(&ask); err != nil || e164(ask.From) == "" || e164(ask.To) == "" || ask.Text == "" {
		telnyxError(w, http.StatusUnprocessableEntity, "40001", "Invalid parameters", "from, to and text are required")
		return
	}
	id := newUUID()
	c := &simCall{t: s.now()}
	p := map[string]any{"id": id, "record_type": "message", "direction": "inbound", "type": "SMS", "text": ask.Text,
		"from": map[string]any{"phone_number": e164(ask.From)}, "to": []any{map[string]any{"phone_number": e164(ask.To), "status": "webhook_delivered"}}}
	s.after(c, 0, func() { s.send([][]byte{s.envelope("message.received", c.t, p)}) })
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id}})
}

func (s *simulator) String() string {
	return fmt.Sprintf("simulator(webhook=%s speed=%v)", s.webhook, s.speed)
}

// scenarioLines is what the lead says in a scenario, for captions.
var scenarioLines = map[string]string{
	"human_answered": "How much would you offer for the house?",
	"callback":       "I'm driving, can you call me back tomorrow at 5?",
	"do_not_call":    "Please stop calling me.",
}

// speakLine sends what the lead says, when the dialer asked for captions: the words so far as it is said (interim results, the first
// half of the line), then the finished line.
func (s *simulator) speakLine(c *simCall, text string) {
	s.speak(c, "inbound", text)
}

// speak sends a line said on one track of the call: inbound is the lead, outbound the agent.
func (s *simulator) speak(c *simCall, track, text string) {
	s.mu.Lock()
	on := c.captioning && !c.ended && c.streamCall != "" && (c.streamTrack == "both_tracks" || c.streamTrack == track+"_track")
	call, to := c.streamCall, c.streamTo
	s.mu.Unlock()
	if !on {
		return
	}
	// The captions server hears the words as they are said (here, the first half of the line), then the finished line a moment later.
	if words := strings.Fields(text); len(words) > 1 {
		s.sendCaption(call, track, strings.Join(words[:len(words)/2], " "), false, "")
	}
	s.after(c, time.Second, func() {
		if !s.isEnded(c) {
			// The speech engine translates each finished line when the address named a language (here, a stand-in translation).
			translation := ""
			if to != "" {
				translation = "in " + to + ": " + text
			}
			s.sendCaption(call, track, text, true, translation)
		}
	})
}

// openStream checks a stream address as our captions server does: signed with the shared token, not expired. It answers the call
// and language it names, or "" when the server would refuse it.
func (s *simulator) openStream(address string) (call, lang, to string) {
	u, err := url.Parse(address)
	if err != nil || s.CaptionsToken == "" {
		return "", "", ""
	}
	q := u.Query()
	expires, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	want := captionsSignature(s.CaptionsToken, q.Get("call"), q.Get("lang"), q.Get("to"), q.Get("level"), q.Get("detect"), expires)
	if err != nil || s.now().Unix() > expires || !hmac.Equal([]byte(want), []byte(q.Get("sig"))) {
		log.Printf("WARN simulator: captions stream refused: %s", u.Redacted())
		return "", "", ""
	}
	return q.Get("call"), q.Get("lang"), q.Get("to")
}

// sendCaption sends a line to the dialer as our captions server does.
func (s *simulator) sendCaption(call, track, text string, final bool, translation string) {
	line := map[string]any{"call_id": call, "track": track, "text": text, "final": final, "at": s.now()}
	if translation != "" {
		line["translation"] = translation
	}
	if final {
		line["confidence"] = 0.93
	}
	s.fromEngine("/internal/v1/captions", line)
}

// detect answers who picked up, as our speech engine does (own_detection.go), and hears a voicemail's beep.
func (s *simulator) detect(c *simCall) {
	answer := map[string]string{"voicemail": "machine", "voicemail_drop": "machine", "unsure_answer": "not_sure"}[c.scenario]
	if answer == "" {
		answer = "human"
	}
	tell := func(what string) {
		if !s.isEnded(c) {
			s.fromEngine("/internal/v1/detection", map[string]any{"call_id": c.streamCall, "answer": what, "at": s.now()})
		}
	}
	tell(answer)
	if answer == "machine" {
		s.after(c, 8*time.Second, func() { tell("beep_detected") })
	}
}

// fromEngine sends the dialer what our speech engine would.
func (s *simulator) fromEngine(path string, what any) {
	body, _ := json.Marshal(what)
	req, err := http.NewRequest(http.MethodPost, strings.TrimSuffix(s.webhook, "/webhooks/telnyx")+path, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.CaptionsToken)
	res, err := s.client.Do(req)
	if err != nil {
		log.Printf("WARN simulator: %s not delivered: %v", path, err)
		return
	}
	res.Body.Close()
	if res.StatusCode >= 300 {
		log.Printf("WARN simulator: %s refused: %d", path, res.StatusCode)
	}
}

// say is the lead, or the agent with "agent": true, saying a line on a live call: {"call_control_id", "text", "agent"}.
func (s *simulator) say(w http.ResponseWriter, r *http.Request) {
	var ask struct {
		CallControlID string `json:"call_control_id"`
		Text          string `json:"text"`
		Agent         bool   `json:"agent"` // said by the agent, not the lead
	}
	_ = json.NewDecoder(r.Body).Decode(&ask)
	s.mu.Lock()
	c := s.calls[ask.CallControlID]
	s.mu.Unlock()
	if c == nil || s.isEnded(c) {
		telnyxError(w, http.StatusNotFound, "10005", "Resource not found", "No live call with that call_control_id")
		return
	}
	track := "inbound"
	if ask.Agent {
		track = "outbound"
	}
	s.after(c, 0, func() { s.speak(c, track, ask.Text) })
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type simBrand struct {
	name, entity, ein, mobile string
	corrected                 string // the name it was corrected to, until it is checked again
	made                      time.Time
	texted, right             bool // an individual's code
}

// brand answers 10DLC brand registration, reading, correcting and checking again: pending when created, verified when read (an
// individual's once their code was entered), refused when the display name says "Refused", not matched to its EIN when it says "Unmatched".
func (s *simulator) brand(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	b := s.brands[id]
	var ask struct{ DisplayName, EntityType, EIN, Phone, MobilePhone string }
	_ = json.NewDecoder(r.Body).Decode(&ask)
	switch {
	case r.Method == http.MethodPost:
		if ask.DisplayName == "" || ask.EntityType == "" || ask.EntityType == individual && ask.MobilePhone == "" {
			telnyxError(w, http.StatusBadRequest, "10001", "Invalid brand", "entityType, displayName and an individual's mobilePhone are required")
			return
		}
		if s.brands == nil {
			s.brands = map[string]*simBrand{}
		}
		id, b = "B"+strings.ToUpper(newUUID()[:6]), &simBrand{name: ask.DisplayName, entity: ask.EntityType, ein: ask.EIN, mobile: ask.MobilePhone, made: s.now()}
		s.brands[id] = b
		answer := b.says(id)
		answer["status"] = "REGISTRATION_PENDING"
		if b.entity != individual {
			answer["identityStatus"] = "UNVERIFIED"
		}
		writeJSON(w, http.StatusOK, answer)
		return
	case b == nil:
		telnyxError(w, http.StatusNotFound, "10004", "Not found", "no such brand")
		return
	case r.Method == http.MethodPut && ask.DisplayName != "": // a correction; it counts once the brand is checked again
		b.corrected = ask.DisplayName
		if b.entity == individual {
			b.name = ask.DisplayName
		}
	case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/revet") && b.corrected != "":
		b.name, b.corrected = b.corrected, ""
	}
	writeJSON(w, http.StatusOK, b.says(id))
}

// says is what the simulator answers about a brand, with the fields both the list and the single brand have.
func (b *simBrand) says(id string) map[string]any {
	answer := map[string]any{"brandId": id, "entityType": b.entity, "displayName": b.name, "ein": b.ein, "mobilePhone": b.mobile,
		"createdAt": b.made.UTC().Format("2006-01-02T15:04:05.000000"), "identityStatus": "VERIFIED", "status": "OK"}
	switch {
	case strings.Contains(b.name, "Refused"):
		answer["identityStatus"], answer["status"], answer["failureReasons"] = "UNVERIFIED", "REGISTRATION_FAILED", "The EIN does not match the legal name (simulated)."
	case strings.Contains(b.name, "Unmatched"):
		answer["identityStatus"] = "UNVERIFIED"
	case b.entity == individual && !b.right:
		answer["identityStatus"] = "PENDING"
	}
	return answer
}

func (s *simulator) listBrands(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []map[string]any{}
	for id, b := range s.brands {
		if b.entity == r.URL.Query().Get("entityType") {
			answer := b.says(id)
			delete(answer, "ein") // the list leaves these out
			delete(answer, "mobilePhone")
			list = append(list, answer)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": list, "page": 1, "totalRecords": len(list)})
}

// brandCode texts an individual's code (POST) and checks it (PUT). No text is sent: the code is always practiceCode.
func (s *simulator) brandCode(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ask struct{ PinSms, SuccessSms, OtpPin string }
	_ = json.NewDecoder(r.Body).Decode(&ask)
	b := s.brands[r.PathValue("id")]
	switch {
	case b == nil:
		telnyxError(w, http.StatusNotFound, "10004", "Not found", "no such brand")
	case b.entity != individual:
		telnyxError(w, http.StatusBadRequest, "10001", "Invalid brand", "Only a Sole Proprietor brand is confirmed with a code")
	case r.Method == http.MethodPost && (!strings.Contains(ask.PinSms, "@OTP_PIN@") || ask.SuccessSms == ""):
		telnyxError(w, http.StatusUnprocessableEntity, "10002", "Invalid text", "pinSms with @OTP_PIN@ and successSms are required")
	case r.Method == http.MethodPost:
		b.texted = true
		writeJSON(w, http.StatusOK, map[string]any{"brandId": r.PathValue("id"), "referenceId": "OTP" + strings.ToUpper(newUUID()[:6])})
	case !b.texted || ask.OtpPin != practiceCode:
		writeJSON(w, http.StatusBadRequest, map[string]any{"detail": []map[string]any{{"loc": []string{"otpPin"}, "msg": "Invalid OTP PIN", "type": "value_error"}}})
	default:
		b.right = true
		w.WriteHeader(http.StatusNoContent)
	}
}

// newCampaign answers a new 10DLC campaign: pending, and a few seconds later a webhook says it changed. An individual has one.
func (s *simulator) newCampaign(w http.ResponseWriter, r *http.Request) {
	var ask struct{ BrandID, Usecase, Description string }
	if err := json.NewDecoder(r.Body).Decode(&ask); err != nil || ask.BrandID == "" || ask.Usecase == "" || ask.Description == "" {
		telnyxError(w, http.StatusBadRequest, "10002", "Invalid campaign", "brandId, usecase and description are required")
		return
	}
	id, refused := newUUID(), ""
	s.mu.Lock()
	if b := s.brands[ask.BrandID]; b != nil && b.entity == individual {
		if !b.right || ask.Usecase != individual {
			refused = "Cannot associate campaign with brand in pending or failed status"
		}
		for _, brand := range s.campaigns {
			if brand == ask.BrandID {
				refused = "Sole Proprietor brands can only have one active campaign"
			}
		}
	}
	if s.campaigns == nil {
		s.campaigns = map[string]string{}
	}
	if refused == "" {
		s.campaigns[id] = ask.BrandID
	}
	s.mu.Unlock()
	if refused != "" {
		telnyxError(w, http.StatusBadRequest, "10002", "Invalid campaign", refused)
		return
	}
	c := &simCall{t: s.now()}
	s.after(c, 8*time.Second, func() {
		s.send([][]byte{s.envelope("10dlc.campaign.update", c.t, map[string]any{"brandId": ask.BrandID, "campaignId": id, "type": "MNO_REVIEW", "status": "ACCEPTED"})})
	})
	writeJSON(w, http.StatusOK, map[string]any{"campaignId": id, "brandId": ask.BrandID, "campaignStatus": "TCR_PENDING"})
}

// campaign answers reading one: provisioned.
func (s *simulator) campaign(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	writeJSON(w, http.StatusOK, map[string]any{"campaignId": id, "status": "ACTIVE", "campaignStatus": cmp.Or(s.campaignSaid[id], campaignLive)})
}

func (s *simulator) listCampaigns(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := []map[string]any{}
	for id, brand := range s.campaigns {
		if brand == r.URL.Query().Get("brandId") {
			list = append(list, map[string]any{"campaignId": id, "brandId": brand, "status": "ACTIVE", "campaignStatus": cmp.Or(s.campaignSaid[id], "TCR_PENDING")})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": list, "page": 1, "totalRecords": len(list)})
}

// whichCampaign answers which campaign a number is on (GET) or takes it off (DELETE).
func (s *simulator) whichCampaign(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phone := r.PathValue("phone")
	campaign := s.onCampaign[phone]
	if campaign == "" {
		telnyxError(w, http.StatusNotFound, "10004", "Not found", "the number is not on a campaign")
		return
	}
	if r.Method == http.MethodDelete {
		delete(s.onCampaign, phone)
	}
	writeJSON(w, http.StatusOK, map[string]any{"phoneNumber": phone, "campaignId": campaign, "assignmentStatus": cmp.Or(s.numberSaid[phone], "ASSIGNED")})
}

func (s *simulator) endCampaign(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.campaigns[r.PathValue("id")]; !ok {
		telnyxError(w, http.StatusNotFound, "10004", "Not found", "no such campaign")
		return
	}
	delete(s.campaigns, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"time": s.now().UnixMilli()})
}

// numberCampaign puts a number on a campaign (POST) or moves it to another (PUT). An individual's campaign takes one number.
func (s *simulator) numberCampaign(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ask struct{ PhoneNumber, CampaignID string }
	_ = json.NewDecoder(r.Body).Decode(&ask)
	if b := s.brands[s.campaigns[ask.CampaignID]]; b != nil && b.entity == individual {
		for phone, campaign := range s.onCampaign {
			if campaign == ask.CampaignID && phone != ask.PhoneNumber {
				telnyxError(w, http.StatusBadRequest, "10002", "Invalid number", "Sole Proprietor campaigns can only have one phone number assigned")
				return
			}
		}
	}
	if s.onCampaign == nil {
		s.onCampaign = map[string]string{}
	}
	s.onCampaign[ask.PhoneNumber] = ask.CampaignID
	writeJSON(w, http.StatusOK, map[string]any{"phoneNumber": ask.PhoneNumber, "campaignId": ask.CampaignID, "assignmentStatus": cmp.Or(s.numberSaid[ask.PhoneNumber], "ASSIGNED")})
}
