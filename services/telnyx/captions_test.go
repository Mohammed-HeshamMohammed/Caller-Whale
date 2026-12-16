package telnyx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestReadingCaptionsForSignals(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	now := time.Date(2026, 11, 18, 14, 0, 0, 0, ny) // a Wednesday, 2 pm
	kinds := func(text string) []string {
		var out []string
		for _, h := range readSignals(text, now, []*time.Location{ny}, "", 8, 21) {
			out = append(out, h.kind)
		}
		slices.Sort(out)
		return out
	}
	for text, want := range map[string][]string{
		"How much would you offer for the house?":                {"asked_price"},
		"We need to sell soon, there's another offer already":    {"other_buyer", "sell_soon"},
		"Please stop calling me.":                                {"opt_out"},
		"I'm sick of all these companies calling me":             {"opt_out", "opt_out_anyone"},
		"Sure, you can come by and see the house":                {"meeting"},
		"I'm driving, can you call me back tomorrow at 5?":       {"callback"},
		"It's a nice day":                                        nil,
		"Let's stop at that price and talk about the roof later": nil,
		// A time to call back, not an opt-out (the lead's words as captions write them).
		"Don't call me until Tuesday":                        {"callback"},
		"Please do not call me till 5":                       {"callback"},
		"I'm busy until tomorrow, I can't talk":              {"callback"},
		"Not until next week, I'm out of town":               {"callback"},
		"Don't call me until Tuesday. Actually, never call.": {"callback", "opt_out"},
		"Don't call me ever again":                           {"opt_out"},
	} {
		if got := kinds(text); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	at := func(text string) time.Time {
		for _, h := range readSignals(text, now, []*time.Location{ny}, "", 8, 21) {
			if h.kind == "callback" {
				return h.at.In(ny)
			}
		}
		t.Fatalf("no callback in %q", text)
		return time.Time{}
	}
	for text, want := range map[string]time.Time{
		"call me back tomorrow at 5":  time.Date(2026, 11, 19, 17, 0, 0, 0, ny),
		"call me at 9 30 am":          time.Date(2026, 11, 19, 9, 30, 0, 0, ny), // 9:30 today has passed
		"try me in an hour":           time.Date(2026, 11, 18, 15, 0, 0, 0, ny),
		"call me back on friday":      time.Date(2026, 11, 20, 10, 0, 0, 0, ny),
		"call me tomorrow at 11 pm":   time.Date(2026, 11, 20, 8, 0, 0, 0, ny), // past calling hours: the next morning
		"can you call me back later":  time.Date(2026, 11, 18, 16, 0, 0, 0, ny),
		"don't call me until tuesday": time.Date(2026, 11, 24, 10, 0, 0, 0, ny),
		"please don't call me till 5": time.Date(2026, 11, 18, 17, 0, 0, 0, ny),
		"not until 9 30 tomorrow":     time.Date(2026, 11, 19, 9, 30, 0, 0, ny),
		"I'm busy until this evening": time.Date(2026, 11, 18, 18, 0, 0, 0, ny),
		"I'm working until tomorrow":  time.Date(2026, 11, 19, 10, 0, 0, 0, ny),
	} {
		if got := at(text); !got.Equal(want) {
			t.Errorf("%q: %v, want %v", text, got, want)
		}
	}
	// "Tomorrow at 5" is the lead's 5, in their own zone, inside their region's hours: a Toronto lead's agency in Los Angeles calls
	// back at 17:00 Toronto time, and "on saturday" waits for Canada's weekend 10:00.
	toronto := leadZones("+14165550100")
	la, _ := time.LoadLocation("America/Los_Angeles")
	fromLA := time.Date(2026, 11, 18, 11, 0, 0, 0, la) // Wednesday, 14:00 in Toronto
	for text, want := range map[string]time.Time{
		"call me back tomorrow at 5": time.Date(2026, 11, 19, 17, 0, 0, 0, toronto[0]),
		"call me tomorrow at 8 am":   time.Date(2026, 11, 19, 9, 0, 0, 0, toronto[0]),
		"call me back on saturday":   time.Date(2026, 11, 21, 10, 0, 0, 0, toronto[0]),
	} {
		var got time.Time
		for _, h := range readSignals(text, fromLA, toronto, leadState("+14165550100"), 8, 21) {
			if h.kind == "callback" {
				got = *h.at
			}
		}
		if !got.Equal(want) {
			t.Errorf("Toronto lead, %q: %v, want %v", text, got.In(toronto[0]), want)
		}
	}
}

// Step 26, part B: captions run on an answered call when the AI or required captions are on, the lead's words become signals with a
// pre-selected outcome, the agent confirms them, and they reach the CRM's log; without either, the carrier is never asked to caption.
func TestCaptionsSignalsAndTheirOutcome(t *testing.T) {
	e := newEnv(t)
	plain := e.addLead("+15125557101")
	c := e.dial(plain, scenario{Name: "callback", Agent: "Reached"})
	e.sim.mu.Lock()
	asked := slices.ContainsFunc(e.sim.actions, func(a string) bool { return strings.HasSuffix(a, "|streaming_start") })
	e.sim.mu.Unlock()
	if asked || c.Captions {
		t.Fatal("captions ran with the AI and captions off")
	}

	lead := e.addLead("+15125557102")
	e.crm.mu.Lock()
	e.crm.leads[lead].AISuggestions = true
	e.crm.mu.Unlock()
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "callback"})
	if status != 200 || out["captions"] != true {
		t.Fatalf("call: %d %v", status, out)
	}
	id := out["id"].(string)
	var seen map[string]any
	for i := 0; i < 50; i++ {
		_, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil)
		if len(seen["signals"].([]any)) > 0 || !e.sim.step() {
			break
		}
	}
	if len(seen["captions"].([]any)) != 1 || seen["suggested_outcome"] != "Callback" {
		t.Fatalf("captions and the pre-selected outcome: %v", seen)
	}
	signal := seen["signals"].([]any)[0].(map[string]any)
	if signal["kind"] != "callback" || signal["suggested_at"] == nil {
		t.Fatalf("the callback signal: %v", signal)
	}
	// The lead says more: an opt-out from anyone, which the agent confirms.
	cc := *e.loadCall(id).CallControlID
	e.simCall("/sim/say", map[string]any{"call_control_id": cc, "text": "Actually, stop all these companies calling me"})
	e.sim.step() // the words as they are said
	e.sim.step() // the finished line
	_, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil)
	if seen["suggested_outcome"] != "Do not call" {
		t.Fatalf("an opt-out comes first: %v", seen)
	}
	var anyone string
	for _, s := range seen["signals"].([]any) {
		if s := s.(map[string]any); s["kind"] == "opt_out_anyone" {
			anyone = s["id"].(string)
		}
	}
	if anyone == "" {
		t.Fatalf("no opt-out for anyone: %v", seen)
	}
	if status, _ := e.call("POST", "/api/v1/calls/"+id+"/signals/"+anyone, map[string]any{"confirm": true}); status != 200 {
		t.Fatalf("confirm: %d", status)
	}
	e.sim.drain()
	e.settle()
	e.crm.mu.Lock()
	logged := e.crm.logged[id]
	e.crm.mu.Unlock()
	if logged["outcome"] != "Do not call" || logged["dnc_kind"] != "anyone" {
		t.Fatalf("the CRM's log: %v", logged)
	}
	if _, past := e.call("GET", "/api/v1/leads/"+lead+"/signals", nil); len(past["signals"].([]any)) < 3 {
		t.Fatalf("the lead's earlier signals for the next call: %v", past)
	}
	// The agency's keeping time removes older captions (D147).
	if status, _ := e.call("PUT", "/api/v1/calls/keep", map[string]any{"days": 7}); status != 200 {
		t.Fatalf("keep: %d", status)
	}
	ctx := context.Background()
	if _, err := e.s.st.db.Exec(ctx, `UPDATE call_captions SET at = now() - interval '8 days' WHERE call_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := e.s.forgetOldCalls(ctx); err != nil {
		t.Fatal(err)
	}
	if _, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil); len(seen["captions"].([]any)) != 0 {
		t.Fatalf("captions past the keeping time: %v", seen)
	}
}

func TestSplittingTheAssistantsCallSummary(t *testing.T) {
	summary, outcome := splitSummary("Pat asked for a callback tomorrow at 5.\nOUTCOME: callback.")
	if summary != "Pat asked for a callback tomorrow at 5." || outcome != "Callback" {
		t.Fatalf("%q %q", summary, outcome)
	}
	if _, outcome := splitSummary("Something.\nOUTCOME: Sold the house"); outcome != "" {
		t.Fatalf("an outcome that is not one of the dispositions: %q", outcome)
	}
}

// Step 26, part C: the call's summary is asked of the assistant with the call's captions only, charged as one use, and its outcome
// pre-selected unless an opt-out was heard.
func TestTheAssistantSummarisesACall(t *testing.T) {
	e := newEnv(t)
	var facts string
	assistant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		facts, _ = body["facts"].(string)
		writeJSON(w, 200, map[string]any{"text": "The lead is driving and wants a call tomorrow at 5.\nOUTCOME: Callback", "usage": map[string]any{"prompt_tokens": 900, "completion_tokens": 40, "cost_micros": 350}})
	}))
	defer assistant.Close()
	e.s.cfg.assistantURL, e.s.cfg.assistantToken = assistant.URL, strings.Repeat("a", 40)
	budget := &fakeBudgets{monthly: map[string]int{}, used: map[string]int{}, charged: map[string]int{}}
	e.s.budget = budget
	lead := e.addLead("+15125557201")
	e.crm.mu.Lock()
	e.crm.leads[lead].AISuggestions = true
	e.crm.mu.Unlock()
	_, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "callback"})
	id := out["id"].(string)
	for i := 0; i < 50; i++ {
		if _, seen := e.call("GET", "/api/v1/calls/"+id+"/captions", nil); len(seen["captions"].([]any)) > 0 || !e.sim.step() {
			break
		}
	}
	status, sum := e.call("POST", "/api/v1/calls/"+id+"/summary", nil)
	if status != 200 || sum["ai_outcome"] != "Callback" || !strings.Contains(sum["summary"].(string), "tomorrow at 5") {
		t.Fatalf("summary: %d %v", status, sum)
	}
	if !strings.Contains(facts, "call me back tomorrow at 5") || strings.Contains(facts, "+1512") {
		t.Fatalf("what the assistant was told: %q", facts)
	}
	budget.mu.Lock()
	n := len(budget.charged)
	budget.mu.Unlock()
	if n != 1 {
		t.Fatalf("charged %d uses", n)
	}
	// What it really cost goes to the CRM, counted for the agency (CRM-48).
	e.crm.mu.Lock()
	costs := e.crm.aiCosts
	e.crm.mu.Unlock()
	if len(costs) != 1 || costs[0] != (aiUsage{PromptTokens: 900, CompletionTokens: 40, CostMicros: 350}) {
		t.Errorf("the cost told to the CRM: %+v", costs)
	}
}

// TestLiveCaptionsHearBothSidesAsTheyAreSaid: captions are heard on both sides of the call, the words still being said show before the
// line is finished, each finished line says who said it and how sure the carrier was, the app can ask for only the lines it lacks, and
// only the lead's English lines are read for signals. The agency can hear captions in Spanish.
func TestLiveCaptionsHearBothSidesAsTheyAreSaid(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125557111")
	e.crm.mu.Lock()
	e.crm.leads[lead].AISuggestions = true
	e.crm.mu.Unlock()
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "human_answered"})
	if status != 200 || out["captions"] != true {
		t.Fatalf("call: %d %v", status, out)
	}
	id := out["id"].(string)
	var cc string
	for i := 0; i < 50 && cc == ""; i++ {
		if c := e.loadCall(id); c.CallControlID != nil && c.AnsweredAt != nil {
			cc = *c.CallControlID
		} else if !e.sim.step() {
			break
		}
	}
	if cc == "" {
		t.Fatal("the call was not answered")
	}
	// The call's audio goes to our own captions server, both sides, at a signed address naming the call; never to the carrier's
	// transcription.
	e.sim.mu.Lock()
	sc := e.sim.calls[cc]
	track, streamed := sc.streamTrack, sc.streamCall
	transcribed := slices.ContainsFunc(e.sim.actions, func(a string) bool { return strings.Contains(a, "|transcription_") })
	e.sim.mu.Unlock()
	if track != "both_tracks" || streamed != id || transcribed {
		t.Fatalf("captions: stream track %q, signed for call %q, the carrier's transcription asked for %v; want both tracks to our own server for %s",
			track, streamed, transcribed, id)
	}

	// The agent speaks: its words show while it is said, then as the agent's finished line.
	e.simCall("/sim/say", map[string]any{"call_control_id": cc, "text": "Hi, could you call me back tomorrow at 5 about it?", "agent": true})
	e.sim.step()
	_, seen := e.call("GET", "/api/v1/calls/"+id+"/captions", nil)
	speaking, _ := seen["speaking"].([]any)
	if len(speaking) != 1 || speaking[0].(map[string]any)["speaker"] != "agent" || speaking[0].(map[string]any)["text"] != "Hi, could you call me" {
		t.Fatalf("the words still being said: %v", seen["speaking"])
	}
	for i := 0; i < 10; i++ {
		if _, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil); len(seen["speaking"].([]any)) == 0 || !e.sim.step() {
			break
		}
	}
	_, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil)
	var agentLine map[string]any
	for _, l := range seen["captions"].([]any) {
		if l := l.(map[string]any); l["speaker"] == "agent" {
			agentLine = l
		}
	}
	if agentLine == nil || agentLine["text"] != "Hi, could you call me back tomorrow at 5 about it?" || agentLine["confidence"] == nil || len(seen["speaking"].([]any)) != 0 {
		t.Fatalf("the agent's finished line: %v", seen)
	}
	// What the agent says is not the lead asking for a callback.
	for _, s := range seen["signals"].([]any) {
		if s.(map[string]any)["kind"] == "callback" {
			t.Fatalf("the agent's own words read as the lead's signal: %v", seen["signals"])
		}
	}

	// The app asks only for the lines after the last one it has.
	last := fmt.Sprint(agentLine["id"])
	e.simCall("/sim/say", map[string]any{"call_control_id": cc, "text": "Sure, call me back tomorrow at 5"})
	e.sim.step()
	e.sim.step()
	_, newer := e.call("GET", "/api/v1/calls/"+id+"/captions?after="+last, nil)
	lines := newer["captions"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["speaker"] != "lead" {
		t.Fatalf("the lines after %s: %v", last, lines)
	}
	if status, _ := e.call("GET", "/api/v1/calls/"+id+"/captions?after=x", nil); status != 400 {
		t.Fatalf("after=x: %d", status)
	}
	callback := false
	for _, s := range newer["signals"].([]any) {
		callback = callback || s.(map[string]any)["kind"] == "callback"
	}
	if !callback {
		t.Fatalf("the lead's callback ask: %v", newer["signals"])
	}

	// Spanish captions: an admin picks them, they are asked for from the carrier, and no English word rule reads them.
	if status, _ := e.call("PUT", "/api/v1/calls/captions-language", map[string]any{"language": "fr"}); status != 400 {
		t.Fatalf("French: %d", status)
	}
	if status, _ := e.call("PUT", "/api/v1/calls/captions-language", map[string]any{"language": "es"}); status != 200 {
		t.Fatalf("Spanish: %d", status)
	}
	if got := e.s.captionsLanguage(context.Background(), e.loadCall(id).OrgID); got != "es" {
		t.Fatalf("the agency's captions language: %q", got)
	}
	e.simCall("/sim/say", map[string]any{"call_control_id": cc, "text": "Please stop calling me"})
	e.sim.step()
	e.sim.step()
	_, seen = e.call("GET", "/api/v1/calls/"+id+"/captions", nil)
	for _, s := range seen["signals"].([]any) {
		if k := s.(map[string]any)["kind"]; k == "opt_out" || k == "opt_out_anyone" {
			t.Fatalf("a Spanish-captioned call read by English rules: %v", seen["signals"])
		}
	}

	// Translated captions (AI-19): an admin picks English, and the next call's stream address names it (signed with the rest), so
	// the speech engine sends each finished line with its translation. The dialer keeps it for the lead's lines only.
	if status, _ := e.call("PUT", "/api/v1/calls/captions-translation", map[string]any{"to": "fr"}); status != 400 {
		t.Fatalf("translating into French: %d", status)
	}
	if status, _ := e.call("PUT", "/api/v1/calls/captions-translation", map[string]any{"to": "en"}); status != 200 {
		t.Fatalf("translating into English: %d", status)
	}
	if status, got := e.call("GET", "/api/v1/calls/captions-settings", nil); status != 200 || got["language"] != "es" || got["translate_to"] != "en" || got["can_change"] != true {
		t.Fatalf("the settings screen reads the captions settings: %d %v", status, got)
	}
	if status, _ := e.call("POST", "/api/v1/calls/"+id+"/hangup", nil); status != 200 {
		t.Fatalf("hanging up: %d", status)
	}
	for e.sim.step() {
	}
	e.call("POST", "/api/v1/calls/"+id+"/disposition", map[string]any{"disposition": "Reached"})
	lead2 := e.addLead("+15125557112")
	e.crm.mu.Lock()
	e.crm.leads[lead2].AISuggestions = true
	e.crm.mu.Unlock()
	_, out = e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead2, "scenario": "human_answered"})
	id2 := out["id"].(string)
	cc2 := ""
	for i := 0; i < 50 && cc2 == ""; i++ {
		if c := e.loadCall(id2); c.CallControlID != nil && c.AnsweredAt != nil {
			cc2 = *c.CallControlID
		} else if !e.sim.step() {
			break
		}
	}
	e.sim.mu.Lock()
	to := e.sim.calls[cc2].streamTo
	e.sim.mu.Unlock()
	if cc2 == "" || to != "en" {
		t.Fatalf("the second call's stream names translation into %q (answered %q)", to, cc2)
	}
	e.simCall("/sim/say", map[string]any{"call_control_id": cc2, "text": "Llámame mañana"})
	e.simCall("/sim/say", map[string]any{"call_control_id": cc2, "text": "Claro que sí", "agent": true})
	for i := 0; i < 8; i++ {
		e.sim.step()
	}
	_, seen = e.call("GET", "/api/v1/calls/"+id2+"/captions", nil)
	var translated map[string]any
	for _, l := range seen["captions"].([]any) {
		l := l.(map[string]any)
		switch l["text"] {
		case "Llámame mañana":
			translated = l
		case "Claro que sí":
			if l["translation"] != nil {
				t.Fatalf("the agent's own line kept a translation: %v", l)
			}
		}
	}
	if translated == nil || translated["translation"] != "in en: Llámame mañana" || seen["translate_to"] != "en" {
		t.Fatalf("the lead's line in English: %v", seen)
	}
	// The app gets the call's last translations with each answer, even after it has the line.
	_, newer = e.call("GET", "/api/v1/calls/"+id2+"/captions?after="+fmt.Sprint(translated["id"]), nil)
	found := false
	for _, l := range newer["translations"].([]any) {
		l := l.(map[string]any)
		found = found || (fmt.Sprint(l["id"]) == fmt.Sprint(translated["id"]) && l["translation"] == "in en: Llámame mañana")
	}
	if !found {
		t.Fatalf("the translations sent with the lines after it: %v", newer["translations"])
	}
}

// TestOnlyOurCaptionsServerFeedsCaptions: a line needs the captions server's token, a stream address only works with the dialer's
// signature and before it expires, and the captions settings come in pairs.
func TestOnlyOurCaptionsServerFeedsCaptions(t *testing.T) {
	e := newEnv(t)
	send := func(token string, line map[string]any) int {
		body, _ := json.Marshal(line)
		req, _ := http.NewRequest("POST", e.ts.URL+"/internal/v1/captions", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	line := map[string]any{"call_id": newUUID(), "track": "inbound", "text": "hello", "final": true}
	if got := send("", line); got != 401 {
		t.Fatalf("no token: %d", got)
	}
	if got := send(strings.Repeat("x", 40), line); got != 401 {
		t.Fatalf("a wrong token: %d", got)
	}
	if got := send(e.s.cfg.captionsToken, line); got != 404 {
		t.Fatalf("an unknown call: %d", got)
	}
	if got := send(e.s.cfg.captionsToken, map[string]any{"call_id": line["call_id"], "track": "sideways", "text": "x"}); got != 400 {
		t.Fatalf("an unknown track: %d", got)
	}

	// The same signature as the speech engine makes (engines/speech-engine/server: TestTheSignatureMatchesTheDialers).
	if got := captionsSignature(strings.Repeat("k", 32), "call-1", "es", "en", "", 1797001800); got != "88dea9c0b833ac060d2e3f9c40c7e580e440e4ff0fa9d280673d2615e14e44fb" {
		t.Fatalf("the stream signature: %s", got)
	}
	call := newUUID()
	address := e.s.captionsStreamURL(call, "en", "es", "")
	if !strings.HasPrefix(address, "wss://captions.test/media?") {
		t.Fatalf("the stream address: %s", address)
	}
	if got, lang, to := e.sim.openStream(address); got != call || lang != "en" || to != "es" {
		t.Fatalf("a signed address opens: %q %q %q", got, lang, to)
	}
	for _, changed := range []string{strings.Replace(address, "lang=en", "lang=es", 1), strings.Replace(address, "to=es", "to=en", 1)} {
		if got, _, _ := e.sim.openStream(changed); got != "" {
			t.Fatalf("an address changed after signing opened: %s", changed)
		}
	}
	e.clock = e.clock.Add(captionsStreamLife + time.Minute)
	if got, _, _ := e.sim.openStream(address); got != "" {
		t.Fatal("an expired address opened")
	}

	for _, bad := range []config{
		{captionsURL: "wss://captions.example/media"},
		{captionsURL: "wss://captions.example/media", captionsToken: "short"},
		{captionsURL: "https://captions.example/media", captionsToken: strings.Repeat("k", 40)},
		{captionsURL: "ws://captions.example/media", captionsToken: strings.Repeat("k", 40)},
	} {
		if checkCaptions(bad) == nil {
			t.Errorf("captions settings accepted: %+v", bad)
		}
	}
	if err := checkCaptions(config{simulate: true, captionsURL: "ws://localhost:8125/media", captionsToken: strings.Repeat("k", 40)}); err != nil {
		t.Errorf("a local captions server in simulate mode: %v", err)
	}
}

// TestCaptionsCanBeTriedWithoutACall: anyone in the agency gets a short-lived practice address for the speech engine, in the
// agency's language and translation or another language they pick, signed like a call's so the engine opens it, and named
// "try-…" so its lines come back to the page and never become a call's. Twenty an hour each; none without a captions server.
func TestCaptionsCanBeTriedWithoutACall(t *testing.T) {
	e := newEnv(t)
	if status, _ := e.call("PUT", "/api/v1/calls/captions-translation", map[string]any{"to": "es"}); status != 200 {
		t.Fatalf("translating into Spanish: %d", status)
	}
	status, got := e.call("POST", "/api/v1/calls/captions-try", map[string]any{})
	if status != 200 || got["language"] != "en" || got["translate_to"] != "es" || got["seconds"] != float64(300) {
		t.Fatalf("a practice: %d %v", status, got)
	}
	u, err := url.Parse(got["url"].(string))
	if err != nil || u.Host != "captions.test" || u.Path != "/media" {
		t.Fatalf("the practice address: %v", got["url"])
	}
	q := u.Query()
	exp, _ := strconv.ParseInt(q.Get("exp"), 10, 64)
	if !strings.HasPrefix(q.Get("call"), "try-") || q.Get("lang") != "en" || q.Get("to") != "es" ||
		q.Get("sig") != captionsSignature(e.s.cfg.captionsToken, q.Get("call"), "en", "es", "", exp) ||
		exp != e.now().Add(tryAddressLife).Unix() {
		t.Fatalf("the practice address: %v", q)
	}
	// Another language: Spanish captions translated into nothing, since the agency translates into Spanish already.
	if status, got := e.call("POST", "/api/v1/calls/captions-try", map[string]any{"language": "es"}); status != 200 || got["language"] != "es" || got["translate_to"] != "" {
		t.Fatalf("a Spanish practice: %d %v", status, got)
	}
	if status, _ := e.call("POST", "/api/v1/calls/captions-try", map[string]any{"language": "fr"}); status != 400 {
		t.Fatalf("a French practice: %d", status)
	}
	for i := 2; i < tryPerHour; i++ {
		if status, _ := e.call("POST", "/api/v1/calls/captions-try", map[string]any{}); status != 200 {
			t.Fatalf("practice %d: %d", i+1, status)
		}
	}
	if status, _ := e.call("POST", "/api/v1/calls/captions-try", map[string]any{}); status != 429 {
		t.Fatalf("practice %d in an hour: %d", tryPerHour+1, status)
	}
	e.s.cfg.captionsURL = ""
	if status, _ := e.call("POST", "/api/v1/calls/captions-try", map[string]any{}); status != 503 {
		t.Fatalf("no captions server: %d", status)
	}
}

// TestAnAdminPicksTheCaptionsLevel: automatic until an admin picks a level; then every stream address names it, signed, and an empty
// level goes back to automatic.
func TestAnAdminPicksTheCaptionsLevel(t *testing.T) {
	e := newEnv(t)
	address := func() url.Values {
		t.Helper()
		status, got := e.call("POST", "/api/v1/calls/captions-try", map[string]any{})
		if status != 200 {
			t.Fatalf("a practice: %d %v", status, got)
		}
		u, err := url.Parse(got["url"].(string))
		if err != nil {
			t.Fatal(err)
		}
		return u.Query()
	}
	if q := address(); q.Has("level") {
		t.Fatalf("a level nobody picked: %v", q)
	}
	if status, _ := e.call("PUT", "/api/v1/calls/captions-level", map[string]any{"level": "perfect"}); status != 400 {
		t.Fatalf("an unknown level: %d", status)
	}
	for _, level := range []string{"light", "fast", "best", ""} {
		if status, _ := e.call("PUT", "/api/v1/calls/captions-level", map[string]any{"level": level}); status != 200 {
			t.Fatalf("picking %q: %d", level, status)
		}
		if status, got := e.call("GET", "/api/v1/calls/captions-settings", nil); status != 200 || got["level"] != level {
			t.Fatalf("the settings screen after picking %q: %d %v", level, status, got)
		}
		q := address()
		exp, _ := strconv.ParseInt(q.Get("exp"), 10, 64)
		if q.Get("level") != level || q.Get("sig") != captionsSignature(e.s.cfg.captionsToken, q.Get("call"), "en", "", level, exp) {
			t.Fatalf("the address after picking %q: %v", level, q)
		}
	}
}
