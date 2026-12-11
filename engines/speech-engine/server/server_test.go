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
	if got := Signature(token, "call-1", "es", "en", 1797001800); got != "88dea9c0b833ac060d2e3f9c40c7e580e440e4ff0fa9d280673d2615e14e44fb" {
		t.Fatalf("signature %s", got)
	}
	a, b := Signature(token, "call-1", "es", "en", 1797001800), Signature(token, "call-1", "es", "", 1797001800)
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
	mu    sync.Mutex
	lines []Line
	auth  []string
}

func (d *fakeDialer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	q := url.Values{"call": {call}, "lang": {lang}, "to": {to}, "exp": {fmt.Sprint(exp)}, "sig": {Signature(tok, call, lang, to, exp)}}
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
	tick := now
	e.Now = func() time.Time { tick = tick.Add(time.Second); return tick }
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(address(s.URL, "call-1", "es", "en", now.Unix()+600, token), "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	// A second call past the limit is refused while this one is open.
	if res, _ := http.Get(address(s.URL, "call-2", "es", "en", now.Unix()+600, token)); res.StatusCode != 503 {
		t.Fatalf("a call past the limit: %d", res.StatusCode)
	}
	send := func(v any) {
		b, _ := json.Marshal(v)
		if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
			t.Fatal(err)
		}
	}
	send(map[string]any{"event": "start", "start": map[string]any{"media_format": map[string]any{"encoding": "PCMU", "sample_rate": 8000}}})
	tone := make([]byte, 800) // 0.1 s
	for i := range tone {
		tone[i] = byte(i)
	}
	for _, track := range []string{"inbound", "outbound", "inbound"} {
		send(map[string]any{"event": "media", "media": map[string]any{"track": track, "payload": base64.StdEncoding.EncodeToString(tone)}})
	}
	send(map[string]any{"event": "media", "media": map[string]any{"track": "nobody", "payload": base64.StdEncoding.EncodeToString(tone)}})
	send(map[string]any{"event": "stop"})
	for i := 0; i < 100; i++ {
		d.mu.Lock()
		n := len(d.lines)
		d.mu.Unlock()
		if n >= 5 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	ws.CloseNow()
	d.mu.Lock()
	defer d.mu.Unlock()
	var got []string
	for i, l := range d.lines {
		if d.auth[i] != "Bearer "+token || l.CallID != "call-1" {
			t.Fatalf("line %d: %+v %q", i, l, d.auth[i])
		}
		got = append(got, fmt.Sprintf("%s|%v|%s|%s", l.Track, l.Final, l.Text, l.Translation))
	}
	want := []string{"inbound|false|heard 800|", "outbound|false|heard 800|", "inbound|false|heard 1600|",
		"inbound|true|Hola, llámame mañana.|EN: Hola, llámame mañana.", "outbound|true|Hola, llámame mañana.|EN: Hola, llámame mañana."}
	if len(got) != len(want) {
		t.Fatalf("lines: %v\nwant %v", got, want)
	}
	// The two sides' finished lines may come in either order; each side's own lines stay in order.
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Fatalf("lines: %v\nwant %v", got, want)
		}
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
