// Package server is the speech engine's network side: the carrier streams a call's audio here (Telnyx media streaming, over a
// websocket), both sides are heard (package hear), finished lines are translated in-process (package translate) when the agency
// picked another language, and each line goes to the dialer as it is said and when it is finished.
//
//   - The stream's address is made and signed by the dialer (services/telnyx/captions_stream.go): call, lang, to, exp and sig, an
//     HMAC of "call|lang|to|exp" with CAPTIONS_TOKEN. When the owner picked a level (package pace), level too, signed after the rest. Anything else is refused before it becomes a websocket, as is an address
//     past its expiry.
//   - An address that asks for it (detect, signed last) also has the lead's side told apart: a person or a voicemail, and then the beep
//     (package detect). The answers go to the dialer's POST /internal/v1/detection. detect=only hears nothing else of the call.
//   - Lines go to the dialer's POST /internal/v1/captions with the same token, in the order they were heard, a finished line with
//     its translation.
//   - Nothing is kept: audio is heard and dropped, and the lines live in the dialer.
//   - A practice stream (a call named "try-…", which only the dialer's POST /api/v1/calls/captions-try signs) has no call behind
//     it: someone tries captions from the app with their microphone or a sample call, its lines come back on the same socket as
//     {"event":"caption", …} instead of going to the dialer, and it ends after tryMaxSeconds.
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
	"sync"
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
	tryMaxSeconds  = 5 * 60
	tryPrefix      = "try-"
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

// Detector tells a voicemail from a person on one call (package detect), or a stand-in in tests.
type Detector interface {
	Hear(samples []float32) []string
	Close()
}

// Engine holds what every call shares.
type Engine struct {
	Token       string
	DialerURL   string
	MaxCalls    int
	Languages   map[string]func(rate int) Listener // language -> a new listener for one side
	Translators map[string]Translator              // pair like "es-en" -> its translator
	Detect      func(rate int) Detector            // a new detector for one call; nil: this engine has none
	Client      *http.Client
	Now         func() time.Time
	Level       func() string // how much work live words get now (package pace); nil when it never changes
	calls       atomic.Int64
}

// Signature is the dialer's signature of a stream address (captionsSignature in services/telnyx/captions_stream.go).
// level is the owner's choice and detect whether a voicemail is told from a person ("with" the captions, or "only" that); without them
// the signature is the same as before there were any.
func Signature(token, call, lang, to, level, detect string, expires int64) string {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte(call + "|" + lang + "|" + to + "|" + strconv.FormatInt(expires, 10)))
	if level != "" {
		mac.Write([]byte("|" + level))
	}
	if detect != "" {
		mac.Write([]byte("|detect:" + detect))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// stream is what a signed stream address names.
type stream struct{ call, lang, to, level, detect string }

// practice says whether the stream is someone trying captions, with no call behind it.
func (st stream) practice() bool { return strings.HasPrefix(st.call, tryPrefix) }

func (e *Engine) open(r *http.Request) (stream, bool) {
	q := r.URL.Query()
	call, lang, to, level, detect, sig := q.Get("call"), q.Get("lang"), q.Get("to"), q.Get("level"), q.Get("detect"), q.Get("sig")
	expires, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	if err != nil || call == "" || !Languages[lang] || (to != "" && !Languages[to]) || (detect != "" && detect != "with" && detect != "only") {
		return stream{}, false
	}
	if !hmac.Equal([]byte(Signature(e.Token, call, lang, to, level, detect, expires)), []byte(sig)) || e.Now().Unix() > expires {
		return stream{}, false
	}
	return stream{call, lang, to, level, detect}, true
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
		health := map[string]any{"ok": true, "languages": langs, "translations": pairs, "calls": e.calls.Load()}
		health["voicemail_detection"] = e.Detect != nil
		if e.Level != nil {
			health["level"] = e.Level()
		}
		_ = json.NewEncoder(w).Encode(health)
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
	if newListener == nil && st.detect != "only" {
		http.Error(w, "Captions are not heard in that language here.", http.StatusNotFound)
		return
	}
	if st.detect != "" && e.Detect == nil {
		http.Error(w, "Voicemails are not told from people here.", http.StatusNotFound)
		return
	}
	if e.calls.Add(1) > int64(e.MaxCalls) {
		e.calls.Add(-1)
		http.Error(w, "Too many calls are being captioned.", http.StatusServiceUnavailable)
		return
	}
	defer e.calls.Add(-1)
	// The carrier sends no Origin to check, and a practice stream comes from the app's own page; either way the signed address is
	// what lets a socket in.
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	ws.SetReadLimit(maxMessage)
	defer ws.CloseNow()
	limit := maxCallSeconds * time.Second
	if st.practice() {
		limit = tryMaxSeconds * time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), limit)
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

// Answer is what the detector found (package detect), as it goes to the dialer.
type Answer struct {
	CallID string    `json:"call_id"`
	Answer string    `json:"answer"`
	At     time.Time `json:"at"`
}

// call is one call's stream: the carrier's messages in, lines out. Each side of the call is heard by its own worker, so the
// accurate pass over one side's line never holds up the other side's words, and reading the carrier's audio never waits on a model.
type call struct {
	e           *Engine
	st          stream
	newListener func(rate int) Listener
	out         chan Line
	encoding    string
	rate        int
	sides       map[string]*side
	pending     map[string][]float32
	detecting   chan []float32 // the lead's audio for the detector; nil: not asked for
	working     sync.WaitGroup
}

// side is one side of the call: its audio in order, heard by one worker.
type side struct {
	audio       chan []float32
	lastPartial time.Time
}

// sideQueue is how much of one side's audio may wait for its worker (in 0.1 s pieces: a minute) before reading waits too.
const sideQueue = 600

func (e *Engine) serveCall(ctx context.Context, ws *websocket.Conn, st stream, newListener func(int) Listener) {
	c := &call{e: e, st: st, newListener: newListener, out: make(chan Line, 256), encoding: "PCMU", rate: 8000,
		sides: map[string]*side{}, pending: map[string][]float32{}}
	send := e.send
	if st.practice() {
		// A practice stream's lines go back to the page that sent its audio, one at a time, in order.
		send = func(l Line) {
			body, _ := json.Marshal(struct {
				Event string `json:"event"`
				Line
			}{"caption", l})
			wctx, done := context.WithTimeout(ctx, 5*time.Second)
			_ = ws.Write(wctx, websocket.MessageText, body)
			done()
		}
	}
	sent := make(chan struct{})
	go func() {
		defer close(sent)
		c.deliver(send)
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
			if c.st.detect != "" && track == "inbound" {
				c.detect(c.pending[track])
			}
			if c.st.detect != "only" {
				c.side(track).audio <- c.pending[track]
			}
			c.pending[track] = nil
		}
	case "stop":
		return false
	}
	return true
}

// side gives the side's worker, starting it on the side's first audio.
func (c *call) side(track string) *side {
	sd := c.sides[track]
	if sd != nil {
		return sd
	}
	sd = &side{audio: make(chan []float32, sideQueue)}
	c.sides[track] = sd
	rate := time.Duration(c.rate)
	l := c.newListener(c.rate)
	if chooses, ok := l.(interface{ Choose(string) }); ok {
		chooses.Choose(c.st.level)
	}
	c.working.Add(1)
	go func() {
		defer c.working.Done()
		late, tells := l.(interface{ Behind(time.Duration) })
		for chunk := range sd.audio {
			if tells {
				late.Behind(time.Duration(len(sd.audio)*len(chunk)) * time.Second / rate)
			}
			for _, h := range l.Hear(chunk) {
				c.say(track, sd, h)
			}
		}
		for _, h := range l.Finish() {
			c.say(track, sd, h)
		}
		l.Close()
	}()
	return sd
}

// detect gives the lead's audio to the call's detector, starting it on the first. It has a worker of its own, so captions that are late
// never hold up its answer.
func (c *call) detect(chunk []float32) {
	if c.detecting == nil {
		c.detecting = make(chan []float32, sideQueue)
		d := c.e.Detect(c.rate)
		c.working.Add(1)
		go func() {
			defer c.working.Done()
			defer d.Close()
			for chunk := range c.detecting {
				for _, answer := range d.Hear(chunk) {
					c.e.post("/internal/v1/detection", c.st.call, Answer{CallID: c.st.call, Answer: answer, At: c.e.Now().UTC()})
				}
			}
		}()
	}
	c.detecting <- chunk
}

func (c *call) say(track string, sd *side, h hear.Heard) {
	now := c.e.Now()
	if !h.Final {
		if now.Sub(sd.lastPartial) < partialEvery {
			return
		}
		sd.lastPartial = now
	}
	c.out <- Line{CallID: c.st.call, Track: track, Text: h.Text, Final: h.Final, Confidence: h.Confidence, At: now.UTC()}
}

// finish gives each side its last audio, lets each finish its line, and waits for them.
func (c *call) finish() {
	if c.detecting != nil {
		close(c.detecting)
	}
	for track, chunk := range c.pending {
		if len(chunk) > 0 && c.st.detect != "only" {
			c.side(track).audio <- chunk
		}
	}
	for _, sd := range c.sides {
		close(sd.audio)
	}
	c.working.Wait()
}

// deliver sends the call's lines to the dialer in order. When the dialer is slow, live words that newer words of the same side
// have already replaced are skipped, so the agent sees what is being said now; finished lines are always sent.
func (c *call) deliver(send func(Line)) {
	var queue []Line
	open := true
	for open || len(queue) > 0 {
		if len(queue) == 0 {
			l, ok := <-c.out
			if !ok {
				return
			}
			queue = append(queue, l)
		}
	take:
		for open {
			select {
			case l, ok := <-c.out:
				if !ok {
					open = false
					break take
				}
				queue = append(queue, l)
			default:
				break take
			}
		}
		l := queue[0]
		queue = queue[1:]
		if !l.Final && replaced(l, queue) {
			continue
		}
		send(c.translate(l))
	}
}

// replaced says whether a newer line of the same side is already waiting.
func replaced(l Line, queue []Line) bool {
	for _, q := range queue {
		if q.Track == l.Track {
			return true
		}
	}
	return false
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
	// One sentence at a time: given two, the translation models sometimes leave the second out ("What kind of offer are we talking
	// about? I'm not sure what it's worth right now." came back as only the question).
	var parts []string
	for _, sentence := range Sentences(l.Text) {
		out, err := t.Translate(sentence, 2)
		if err != nil {
			log.Printf("WARN call %s: translating a line (%s to %s): %v", c.st.call, c.st.lang, c.st.to, err)
			return l
		}
		if out = strings.TrimSpace(out); out != "" {
			parts = append(parts, out)
		}
	}
	l.Translation = strings.Join(parts, " ")
	return l
}

// Sentences splits a line after each ".", "?" or "!" that a space follows ("5.30" stays whole). An abbreviation like "Mr." is
// split off too, which still translates.
func Sentences(text string) []string {
	var out []string
	start := 0
	runes := []rune(text)
	for i, r := range runes {
		if (r == '.' || r == '?' || r == '!') && i+1 < len(runes) && runes[i+1] == ' ' {
			if s := strings.TrimSpace(string(runes[start : i+1])); s != "" {
				out = append(out, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(string(runes[start:])); s != "" {
		out = append(out, s)
	}
	return out
}

// send gives a line, or a detector's answer (post), to the dialer, once more after a failure of the dialer's own.
func (e *Engine) send(l Line) { e.post("/internal/v1/captions", l.CallID, l) }

func (e *Engine) post(path, call string, what any) {
	body, _ := json.Marshal(what)
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodPost, e.DialerURL+path, bytes.NewReader(body))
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
					log.Printf("WARN call %s: %s refused: %d", call, path, res.StatusCode)
				}
				return
			}
		}
		if attempt == 1 {
			log.Printf("WARN call %s: %s not delivered: %v", call, path, err)
		}
	}
}
