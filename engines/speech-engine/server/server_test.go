package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"callerwhale/speech-engine/hear"
)

var token = strings.Repeat("k", 32)

// TestTheSignatureMatchesTheDialers: the same address signed by the dialer (captionsSignature in services/telnyx) opens here.
func TestTheSignatureMatchesTheDialers(t *testing.T) {
	// The same value is checked in services/telnyx (TestOnlyOurCaptionsServerFeedsCaptions).
	if got := Signature(token, "call-1", "es", "en", "", "", 1797001800); got != "88dea9c0b833ac060d2e3f9c40c7e580e440e4ff0fa9d280673d2615e14e44fb" {
		t.Fatalf("signature %s", got)
	}
	a, b := Signature(token, "call-1", "es", "en", "", "", 1797001800), Signature(token, "call-1", "es", "", "", "", 1797001800)
	if a == b || len(a) != 64 {
		t.Fatalf("the target language must be signed too: %s %s", a, b)
	}
}

// fakeListener says each chunk's length as live words, then "line N" as a finished line on Finish.
type fakeListener struct{ heard int }

func (f *fakeListener) Hear(s []float32) []hear.Heard {
	f.heard += len(s)
	return []hear.Heard{{Text: fmt.Sprintf("heard %d", f.heard)}}
}
func (f *fakeListener) Finish() []hear.Heard {
	c := 0.9
	return []hear.Heard{{Text: "Hola, llámame mañana.", Final: true, Confidence: &c}}
}
func (f *fakeListener) Close() {}

type upper struct{}

func (upper) Translate(s string, _ int) (string, error) { return "EN: " + s, nil }

type fakeDialer struct {
	mu      sync.Mutex
	lines   []Line
	auth    []string
	answers []string
}

func (d *fakeDialer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/internal/v1/detection" {
		var a Answer
		_ = json.NewDecoder(r.Body).Decode(&a)
		d.mu.Lock()
		d.answers = append(d.answers, a.CallID+" "+a.Answer+" "+r.Header.Get("Authorization"))
		d.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var l Line
	_ = json.NewDecoder(r.Body).Decode(&l)
	d.mu.Lock()
	d.lines, d.auth = append(d.lines, l), append(d.auth, r.Header.Get("Authorization"))
	d.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func newEngine(t *testing.T, now time.Time) (*Engine, *fakeDialer, *httptest.Server) {
	d := &fakeDialer{}
	ds := httptest.NewServer(d)
	t.Cleanup(ds.Close)
	e := &Engine{Token: token, DialerURL: ds.URL, MaxCalls: 1, Client: ds.Client(), Now: func() time.Time { return now },
		Languages:   map[string]func(int) Listener{"es": func(int) Listener { return &fakeListener{} }},
		Translators: map[string]Translator{"es-en": upper{}}}
	s := httptest.NewServer(e)
	t.Cleanup(s.Close)
	return e, d, s
}

func address(base, call, lang, to string, exp int64, tok string) string {
	q := url.Values{"call": {call}, "lang": {lang}, "to": {to}, "exp": {fmt.Sprint(exp)}, "sig": {Signature(tok, call, lang, to, "", "", exp)}}
	return base + "/media?" + q.Encode()
}

// TestOnlyTheDialersUnexpiredAddressesOpen: a wrong signature, an expired address, a language not here and a second call past
// the limit are refused before they become a websocket.
func TestOnlyTheDialersUnexpiredAddressesOpen(t *testing.T) {
	now := time.Unix(1797000000, 0)
	_, _, s := newEngine(t, now)
	exp := now.Unix() + 600
	for name, c := range map[string]struct {
		url  string
		want int
	}{
		"another token":    {address(s.URL, "c", "es", "en", exp, strings.Repeat("x", 32)), 403},
		"expired":          {address(s.URL, "c", "es", "en", now.Unix()-1, token), 403},
		"changed language": {strings.Replace(address(s.URL, "c", "es", "en", exp, token), "to=en", "to=es", 1), 403},
		"not heard here":   {address(s.URL, "c", "en", "", exp, token), 404},
		"elsewhere":        {s.URL + "/other", 404},
	} {
		res, err := http.Get(c.url)
		if err != nil || res.StatusCode != c.want {
			t.Fatalf("%s: %v %v, want %d", name, res.StatusCode, err, c.want)
		}
	}
	res, err := http.Get(s.URL + "/healthz")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("health: %v %v", res, err)
	}
}

// TestEachSideIsHeardThenFinishedAndTranslatedForTheDialer: the carrier's messages become live words and finished lines, sent
// to the dialer in order with the token, each finished line with its translation.
func TestEachSideIsHeardThenFinishedAndTranslatedForTheDialer(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, d, s := newEngine(t, now)
	e.Now = ticking(now)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, send := dial(t, ctx, s.URL, now)
	// A second call past the limit is refused while this one is open.
	if res, _ := http.Get(address(s.URL, "call-2", "es", "en", now.Unix()+600, token)); res.StatusCode != 503 {
		t.Fatalf("a call past the limit: %d", res.StatusCode)
	}
	send(map[string]any{"event": "start", "start": map[string]any{"media_format": map[string]any{"encoding": "PCMU", "sample_rate": 8000}}})
	for _, track := range []string{"inbound", "outbound", "inbound"} {
		send(media(track))
	}
	send(media("nobody"))
	send(map[string]any{"event": "stop"})
	d.wait(t, func(l []Line) bool { return finals(l) == 2 })
	ws.CloseNow()
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, l := range d.lines {
		if d.auth[i] != "Bearer "+token || l.CallID != "call-1" {
			t.Fatalf("line %d: %+v %q", i, l, d.auth[i])
		}
	}
	// Each side's lines come in its own order: live words, newer each time, then its finished line, translated. Live words that
	// newer words or the finished line already replaced may be skipped.
	for _, track := range []string{"inbound", "outbound"} {
		var got []string
		heard := 0
		for _, l := range d.lines {
			if l.Track != track {
				continue
			}
			got = append(got, fmt.Sprintf("%v|%s|%s", l.Final, l.Text, l.Translation))
			var n int
			if _, err := fmt.Sscanf(l.Text, "heard %d", &n); err == nil {
				if n <= heard {
					t.Fatalf("%s: older words after newer ones: %v", track, got)
				}
				heard = n
			}
		}
		if n := len(got); n == 0 || got[n-1] != "true|Hola, llámame mañana.|EN: Hola, llámame mañana." {
			t.Fatalf("%s: %v", track, got)
		}
	}
}

// ticking is a clock that moves a second each time it is read, so every live line passes the 250 ms spacing.
func ticking(now time.Time) func() time.Time {
	var mu sync.Mutex
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		now = now.Add(time.Second)
		return now
	}
}

func dial(t *testing.T, ctx context.Context, base string, now time.Time) (*websocket.Conn, func(any)) {
	ws, _, err := websocket.Dial(ctx, strings.Replace(address(base, "call-1", "es", "en", now.Unix()+600, token), "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	return ws, func(v any) {
		b, _ := json.Marshal(v)
		if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
			t.Fatal(err)
		}
	}
}

// media is 0.1 s of phone audio from one side.
func media(track string) map[string]any {
	tone := make([]byte, 800)
	for i := range tone {
		tone[i] = byte(i)
	}
	return map[string]any{"event": "media", "media": map[string]any{"track": track, "payload": base64.StdEncoding.EncodeToString(tone)}}
}

func finals(lines []Line) int {
	n := 0
	for _, l := range lines {
		if l.Final {
			n++
		}
	}
	return n
}

// wait waits up to 5 s for the dialer's lines to meet ok.
func (d *fakeDialer) wait(t *testing.T, ok func([]Line) bool) {
	t.Helper()
	for i := 0; i < 250; i++ {
		d.mu.Lock()
		done := ok(d.lines)
		d.mu.Unlock()
		if done {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	t.Fatalf("the dialer has %+v", d.lines)
}

// gatedListener is the first side's listener: it stops hearing until the gate opens, as a long accurate pass does.
type gatedListener struct {
	fakeListener
	gate chan struct{}
}

func (g *gatedListener) Hear(s []float32) []hear.Heard {
	<-g.gate
	return g.fakeListener.Hear(s)
}

// TestOneSideBeingHeardDoesNotHoldUpTheOther: while the lead's line is still being heard, the agent's words keep reaching the
// dialer.
func TestOneSideBeingHeardDoesNotHoldUpTheOther(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, d, s := newEngine(t, now)
	e.Now = ticking(now)
	gate := make(chan struct{})
	var mu sync.Mutex
	made := 0
	e.Languages["es"] = func(int) Listener {
		mu.Lock()
		defer mu.Unlock()
		made++
		if made == 1 {
			return &gatedListener{gate: gate}
		}
		return &fakeListener{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, send := dial(t, ctx, s.URL, now)
	defer ws.CloseNow()
	send(media("inbound"))
	send(media("outbound"))
	send(media("outbound"))
	d.wait(t, func(l []Line) bool {
		return len(l) > 0 && l[len(l)-1].Track == "outbound" && l[len(l)-1].Text == "heard 1600"
	})
	close(gate)
	send(map[string]any{"event": "stop"})
	d.wait(t, func(l []Line) bool { return finals(l) == 2 })
}

// slowDialer holds its first answer until released, as a dialer under load does.
type slowDialer struct {
	fakeDialer
	release chan struct{}
	once    sync.Once
}

func (d *slowDialer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	d.once.Do(func() { <-d.release })
	d.fakeDialer.ServeHTTP(w, r)
}

// TestABehindDialerGetsTheNewestWordsAndEveryFinishedLine: live words that newer words or the finished line replaced while the
// dialer was slow are skipped; the finished line still arrives.
func TestABehindDialerGetsTheNewestWordsAndEveryFinishedLine(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, _, s := newEngine(t, now)
	e.Now = ticking(now)
	d := &slowDialer{release: make(chan struct{})}
	ds := httptest.NewServer(d)
	defer ds.Close()
	e.DialerURL, e.Client = ds.URL, ds.Client()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, send := dial(t, ctx, s.URL, now)
	defer ws.CloseNow()
	for i := 0; i < 20; i++ {
		send(media("inbound"))
	}
	time.Sleep(200 * time.Millisecond) // every piece heard while the first line waits at the dialer
	close(d.release)
	send(map[string]any{"event": "stop"})
	d.wait(t, func(l []Line) bool { return finals(l) == 1 })
	d.mu.Lock()
	defer d.mu.Unlock()
	n := len(d.lines)
	// The line the dialer held, perhaps the newest live words, then the finished line: the live lines that came while it waited
	// were replaced by newer ones.
	if n > 3 || !d.lines[n-1].Final {
		t.Fatalf("%d lines sent: %+v", n, d.lines)
	}
}

func TestPhoneAudioIsDecoded(t *testing.T) {
	for _, c := range []struct {
		enc  string
		in   []byte
		want float32
	}{{"PCMU", []byte{0xFF}, 0}, {"PCMU", []byte{0x00}, -32124.0 / 32768}, {"PCMA", []byte{0xD5}, 8.0 / 32768}, {"L16", []byte{0x00, 0x40}, 0.5}} {
		got := Samples(c.in, c.enc)
		if len(got) != 1 || math.Abs(float64(got[0]-c.want)) > 1e-6 {
			t.Fatalf("%s %v: %v, want %v", c.enc, c.in, got, c.want)
		}
	}
}

// TestAPracticeStreamsLinesComeBackOnItsOwnSocket: someone trying captions from the app (a "try-…" stream the dialer signed) gets
// each line back on the socket that sent the audio, the finished one translated, and nothing goes to the dialer.
func TestAPracticeStreamsLinesComeBackOnItsOwnSocket(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, d, s := newEngine(t, now)
	e.Now = ticking(now)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(address(s.URL, "try-0123abcd", "es", "en", now.Unix()+600, token), "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	send := func(v any) {
		b, _ := json.Marshal(v)
		if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
			t.Fatal(err)
		}
	}
	send(map[string]any{"event": "start", "start": map[string]any{"media_format": map[string]any{"encoding": "PCMU", "sample_rate": 8000}}})
	send(media("inbound"))
	send(media("inbound"))
	send(map[string]any{"event": "stop"})
	var got []Line
	for {
		_, raw, err := ws.Read(ctx)
		if err != nil {
			break // the engine closes the socket once the last line is sent
		}
		var m struct {
			Event string `json:"event"`
			Line
		}
		if json.Unmarshal(raw, &m) != nil || m.Event != "caption" {
			t.Fatalf("not a caption: %s", raw)
		}
		got = append(got, m.Line)
	}
	if n := len(got); n == 0 || !got[n-1].Final || got[n-1].Track != "inbound" || got[n-1].CallID != "try-0123abcd" ||
		got[n-1].Translation != "EN: Hola, llámame mañana." {
		t.Fatalf("the page got %+v", got)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.lines) != 0 {
		t.Fatalf("a practice line reached the dialer: %+v", d.lines)
	}
}

// dropping is a translator like the real ones on some lines: given two sentences, it gives back only the first.
type dropping struct{ asked *[]string }

func (d dropping) Translate(s string, _ int) (string, error) {
	*d.asked = append(*d.asked, s)
	first := Sentences(s)[0]
	return "EN: " + first, nil
}

// TestEachSentenceIsTranslatedOnItsOwn: a finished line of two sentences is translated one sentence at a time, so a model that leaves
// the second out still gives both; live words and the agent's lines in another language are not translated.
func TestEachSentenceIsTranslatedOnItsOwn(t *testing.T) {
	var asked []string
	e := &Engine{Translators: map[string]Translator{"es-en": dropping{&asked}}}
	c := &call{e: e, st: stream{call: "call-1", lang: "es", to: "en"}}
	got := c.translate(Line{Track: "inbound", Text: "¿De cuánto sería la oferta? No sé cuánto vale ahora.", Final: true})
	if got.Translation != "EN: ¿De cuánto sería la oferta? EN: No sé cuánto vale ahora." {
		t.Fatalf("translated as %q (asked %q)", got.Translation, asked)
	}
	if live := c.translate(Line{Track: "inbound", Text: "No sé", Final: false}); live.Translation != "" {
		t.Fatalf("live words translated: %q", live.Translation)
	}
	for text, want := range map[string][]string{
		"Call me at 5.30 tomorrow.":   {"Call me at 5.30 tomorrow."},
		"Yes! Who is this? Thanks.":   {"Yes!", "Who is this?", "Thanks."},
		"  ":                          nil,
		"No end mark. Then more text": {"No end mark.", "Then more text"},
	} {
		if got := Sentences(text); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("Sentences(%q) = %q, want %q", text, got, want)
		}
	}
}

// choosyListener remembers the level it was told.
type choosyListener struct {
	fakeListener
	told chan string
}

func (c *choosyListener) Choose(level string) { c.told <- level }

// TestAChosenLevelIsSignedAndReachesTheListener: the chosen level is in the dialer's signed address, so nobody can change it, and
// each side of the call is heard at it.
func TestAChosenLevelIsSignedAndReachesTheListener(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, _, s := newEngine(t, now)
	told := make(chan string, 2)
	e.Languages["es"] = func(int) Listener { return &choosyListener{told: told} }
	exp := now.Unix() + 600
	q := url.Values{"call": {"c"}, "lang": {"es"}, "to": {""}, "level": {"best"}, "exp": {fmt.Sprint(exp)}, "sig": {Signature(token, "c", "es", "", "best", "", exp)}}
	good := s.URL + "/media?" + q.Encode()
	for _, changed := range []string{strings.Replace(good, "level=best", "level=light", 1), strings.Replace(good, "level=best&", "", 1)} {
		if res, err := http.Get(changed); err != nil || res.StatusCode != 403 {
			t.Fatalf("a changed level was let in: %v %v", res, err)
		}
	}
	ws, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(good, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	for _, m := range []string{`{"event":"start","start":{"media_format":{"encoding":"PCMU","sample_rate":8000}}}`,
		`{"event":"media","media":{"track":"inbound","payload":"` + strings.Repeat("/", 2000) + `"}}`} {
		if err := ws.Write(t.Context(), websocket.MessageText, []byte(m)); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case level := <-told:
		if level != "best" {
			t.Fatalf("heard at %q", level)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the listener was not told the level")
	}
}

// fakeDetector says machine on the first audio and the beep on the second.
type fakeDetector struct{ heard int }

func (f *fakeDetector) Hear([]float32) []string {
	f.heard++
	return map[int][]string{1: {"machine"}, 2: {"beep_detected"}}[f.heard]
}
func (f *fakeDetector) Close() {}

// TestAVoicemailIsToldToTheDialer: an address that asks for detection has the lead's side told to the dialer, with captions or without;
// what it asks for is signed, and an engine with no detector refuses it.
func TestAVoicemailIsToldToTheDialer(t *testing.T) {
	now := time.Unix(1797000000, 0)
	e, d, s := newEngine(t, now)
	e.MaxCalls = 9
	at := func(detect, signed string) string {
		exp := now.Unix() + 600
		q := url.Values{"call": {"call-9"}, "lang": {"es"}, "to": {""}, "exp": {fmt.Sprint(exp)}, "detect": {detect}, "sig": {Signature(token, "call-9", "es", "", "", signed, exp)}}
		return s.URL + "/media?" + q.Encode()
	}
	status := func(address string) int {
		res, err := http.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if got := status(at("only", "only")); got != http.StatusNotFound {
		t.Fatalf("no detector here: %d", got)
	}
	e.Detect = func(int) Detector { return &fakeDetector{} }
	if got := status(at("only", "")); got != http.StatusForbidden {
		t.Fatalf("detection that was not signed: %d", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, c := range []struct {
		detect string
		lines  bool
	}{{"only", false}, {"with", true}} {
		d.mu.Lock()
		d.answers, d.lines = nil, nil
		d.mu.Unlock()
		ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(at(c.detect, c.detect), "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		audio := base64.StdEncoding.EncodeToString(make([]byte, 800)) // 0.1 s
		for _, track := range []string{"outbound", "inbound", "inbound", "inbound"} {
			m, _ := json.Marshal(map[string]any{"event": "media", "media": map[string]any{"track": track, "payload": audio}})
			if err := ws.Write(ctx, websocket.MessageText, m); err != nil {
				t.Fatal(err)
			}
		}
		_ = ws.Write(ctx, websocket.MessageText, []byte(`{"event":"stop"}`))
		_, _, _ = ws.Read(ctx) // the engine closes when all is told
		d.mu.Lock()
		want := []string{"call-9 machine Bearer " + token, "call-9 beep_detected Bearer " + token}
		if fmt.Sprint(d.answers) != fmt.Sprint(want) || (len(d.lines) > 0) != c.lines {
			t.Errorf("%s: answers %v, %d lines", c.detect, d.answers, len(d.lines))
		}
		d.mu.Unlock()
	}
}
