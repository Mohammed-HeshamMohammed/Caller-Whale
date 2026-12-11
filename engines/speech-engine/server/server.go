// Package server is the speech engine's network side: the carrier streams a call's audio here (Telnyx media streaming, over a
// websocket), both sides are heard (package hear), finished lines are translated in-process (package translate) when the agency
// picked another language, and each line goes to the dialer as it is said and when it is finished.
//
//   - The stream's address is made and signed by the dialer (services/telnyx/captions_stream.go): call, lang, to, exp and sig, an
//     HMAC of "call|lang|to|exp" with CAPTIONS_TOKEN. Anything else is refused before it becomes a websocket, as is an address
//     past its expiry.
//   - Lines go to the dialer's POST /internal/v1/captions with the same token, in the order they were heard, a finished line with
//     its translation.
//   - Nothing is kept: audio is heard and dropped, and the lines live in the dialer.
package server

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"callerwhale/speech-engine/hear"
)

const (
	partialEvery   = 250 * time.Millisecond // words still being said go at most this often per side; finished lines at once
	hearEvery      = 0.1                    // seconds of audio heard at a time, so a 20 ms packet is not a model pass of its own
	maxMessage     = 64 << 10
	maxCallSeconds = 4 * 60 * 60
)

// Languages the dialer may ask for.
var Languages = map[string]bool{"en": true, "es": true}

// Translator is a language pair (package translate), or a stand-in in tests.
type Translator interface {
	Translate(text string, beam int) (string, error)
}

// Listener is one side of a call (package hear), or a stand-in in tests.
type Listener interface {
	Hear(samples []float32) []hear.Heard
	Finish() []hear.Heard
	Close()
}

// Engine holds what every call shares.
type Engine struct {
	Token       string
	DialerURL   string
	MaxCalls    int
	Languages   map[string]func(rate int) Listener // language -> a new listener for one side
	Translators map[string]Translator              // pair like "es-en" -> its translator
	Client      *http.Client
	Now         func() time.Time
	calls       atomic.Int64
}

// Signature is the dialer's signature of a stream address (captionsSignature in services/telnyx/captions_stream.go).
func Signature(token, call, lang, to string, expires int64) string {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte(call + "|" + lang + "|" + to + "|" + strconv.FormatInt(expires, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// stream is what a signed stream address names.
type stream struct{ call, lang, to string }

func (e *Engine) open(r *http.Request) (stream, bool) {
	q := r.URL.Query()
	call, lang, to, sig := q.Get("call"), q.Get("lang"), q.Get("to"), q.Get("sig")
	expires, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	if err != nil || call == "" || !Languages[lang] || (to != "" && !Languages[to]) {
		return stream{}, false
	}
	if !hmac.Equal([]byte(Signature(e.Token, call, lang, to, expires)), []byte(sig)) || e.Now().Unix() > expires {
		return stream{}, false
	}
	return stream{call, lang, to}, true
}

// ServeHTTP answers health checks and the carrier's audio sockets.
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/healthz" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		langs := []string{}
		for l := range e.Languages {
			langs = append(langs, l)
		}
		pairs := []string{}
		for p := range e.Translators {
			pairs = append(pairs, p)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "languages": langs, "translations": pairs, "calls": e.calls.Load()})
		return
	case strings.TrimSuffix(r.URL.Path, "/") != "/media" || r.Method != http.MethodGet:
		http.NotFound(w, r)
		return
	}
	st, ok := e.open(r)
	if !ok {
		http.Error(w, "This stream address is not the dialer's, or it has expired.", http.StatusForbidden)
		return
	}
	newListener := e.Languages[st.lang]
	if newListener == nil {
		http.Error(w, "Captions are not heard in that language here.", http.StatusNotFound)
		return
	}
	if e.calls.Add(1) > int64(e.MaxCalls) {
		e.calls.Add(-1)
		http.Error(w, "Too many calls are being captioned.", http.StatusServiceUnavailable)
		return
	}
	defer e.calls.Add(-1)
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true}) // the carrier sends no Origin to check
	if err != nil {
		return
	}
	ws.SetReadLimit(maxMessage)
	defer ws.CloseNow()
	ctx, cancel := context.WithTimeout(r.Context(), maxCallSeconds*time.Second)
	defer cancel()
	e.serveCall(ctx, ws, st, newListener)
	ws.Close(websocket.StatusNormalClosure, "")
}

// Line is what goes to the dialer.
type Line struct {
	CallID      string    `json:"call_id"`
	Track       string    `json:"track"`
	Text        string    `json:"text"`
	Final       bool      `json:"final"`
	Confidence  *float64  `json:"confidence,omitempty"`
	Translation string    `json:"translation,omitempty"`
	At          time.Time `json:"at"`
}

// call is one call's stream: the carrier's messages in, lines out in order.
type call struct {
	e           *Engine
	st          stream
	newListener func(rate int) Listener
	out         chan Line
	encoding    string
	rate        int
	listeners   map[string]Listener
	pending     map[string][]float32
	lastPartial map[string]time.Time
}

func (e *Engine) serveCall(ctx context.Context, ws *websocket.Conn, st stream, newListener func(int) Listener) {
	c := &call{e: e, st: st, newListener: newListener, out: make(chan Line, 256), encoding: "PCMU", rate: 8000,
		listeners: map[string]Listener{}, pending: map[string][]float32{}, lastPartial: map[string]time.Time{}}
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		for l := range c.out {
			e.send(c.translate(l))
		}
	}()
	for {
		_, raw, err := ws.Read(ctx)
		if err != nil {
			break // a dropped connection still ends the lines it had
		}
		if !c.message(raw) {
			break
		}
	}
	c.finish()
	close(c.out)
	<-sent
}

func (c *call) message(raw []byte) bool {
	var msg struct {
		Event string `json:"event"`
		Start struct {
			MediaFormat struct {
				Encoding   string `json:"encoding"`
				SampleRate any    `json:"sample_rate"`
			} `json:"media_format"`
		} `json:"start"`
		Media struct {
			Track   string `json:"track"`
			Payload string `json:"payload"`
		} `json:"media"`
	}
	if json.Unmarshal(raw, &msg) != nil {
		return true
	}
	switch msg.Event {
	case "start":
		if enc := strings.ToUpper(msg.Start.MediaFormat.Encoding); enc != "" {
			c.encoding = enc
		}
		switch r := msg.Start.MediaFormat.SampleRate.(type) {
		case float64:
			if r >= 8000 && r <= 48000 {
				c.rate = int(r)
			}
		case string:
			if n, err := strconv.Atoi(r); err == nil && n >= 8000 && n <= 48000 {
				c.rate = n
			}
		}
	case "media":
		track := msg.Media.Track
		if track != "inbound" && track != "outbound" {
			return true
		}
		payload, err := base64.StdEncoding.DecodeString(msg.Media.Payload)
		if err != nil {
			return true
		}
		c.pending[track] = append(c.pending[track], Samples(payload, c.encoding)...)
		if len(c.pending[track]) >= int(float64(c.rate)*hearEvery) {
			c.hear(track, false)
		}
	case "stop":
		return false
	}
	return true
}

func (c *call) hear(track string, final bool) {
	l := c.listeners[track]
	if l == nil {
		l = c.newListener(c.rate)
		c.listeners[track] = l
	}
	var heard []hear.Heard
	if chunk := c.pending[track]; len(chunk) > 0 {
		heard = l.Hear(chunk)
		c.pending[track] = nil
	}
	if final {
		heard = append(heard, l.Finish()...)
	}
	for _, h := range heard {
		c.say(track, h)
	}
}

func (c *call) say(track string, h hear.Heard) {
	now := c.e.Now()
	if !h.Final {
		if now.Sub(c.lastPartial[track]) < partialEvery {
			return
		}
		c.lastPartial[track] = now
	}
	c.out <- Line{CallID: c.st.call, Track: track, Text: h.Text, Final: h.Final, Confidence: h.Confidence, At: now.UTC()}
}

func (c *call) finish() {
	for track := range c.pending {
		if c.listeners[track] == nil {
			c.hear(track, false)
		}
	}
	for track, l := range c.listeners {
		c.hear(track, true)
		l.Close()
	}
}

// translate adds a finished line's translation, when the dialer asked for one and this engine has the pair. A line that cannot be
// translated still goes, without one.
func (c *call) translate(l Line) Line {
	if !l.Final || c.st.to == "" || c.st.to == c.st.lang || l.Text == "" {
		return l
	}
	t := c.e.Translators[c.st.lang+"-"+c.st.to]
	if t == nil {
		return l
	}
	out, err := t.Translate(l.Text, 2)
	if err != nil {
		log.Printf("WARN call %s: translating a line (%s to %s): %v", c.st.call, c.st.lang, c.st.to, err)
		return l
	}
	l.Translation = strings.TrimSpace(out)
	return l
}

// send gives a line to the dialer, once more after a failure of the dialer's own.
func (e *Engine) send(l Line) {
	body, _ := json.Marshal(l)
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodPost, e.DialerURL+"/internal/v1/captions", bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+e.Token)
		res, err := e.Client.Do(req)
		if err == nil {
			res.Body.Close()
			if res.StatusCode < 500 {
				if res.StatusCode >= 300 {
					log.Printf("WARN call %s: caption refused: %d", l.CallID, res.StatusCode)
				}
				return
			}
		}
		if attempt == 1 {
			log.Printf("WARN call %s: caption not delivered: %v", l.CallID, err)
		}
	}
}
