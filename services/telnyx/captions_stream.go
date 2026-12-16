package telnyx

// Captions are made on our own servers (engines/speech-engine), not by the carrier's transcription. When a captioned call is answered,
// the dialer asks Telnyx to stream the call's audio, both sides, to the captions server (streaming_start); the captions server hears
// it, and sends each line back here (POST /internal/v1/captions) as it is said and when it is finished.
//
//   - The stream's address names the call and the agency's language and carries a signature made with CAPTIONS_TOKEN, which only the
//     dialer and the captions server know, so nobody can feed a call's captions or open a stream for a call of their own making.
//   - The captions server sends lines with the same token.
//   - On the call's own leg, inbound is the lead and outbound is the agent.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// captionsStreamLife is how long a stream address can be opened after it is made.
const captionsStreamLife = 10 * time.Minute

// checkCaptions: both settings or neither, a long enough token, and a websocket address (wss:// when live).
func checkCaptions(c config) error {
	if c.captionsURL == "" && c.captionsToken == "" {
		return nil
	}
	if c.captionsURL == "" || len(c.captionsToken) < 32 {
		return errors.New("captions need CAPTIONS_STREAM_URL (the captions server's wss:// address) and CAPTIONS_TOKEN (at least 32 characters, the same as the captions server's)")
	}
	u, err := url.Parse(c.captionsURL)
	if err != nil || u.Host == "" || (u.Scheme != "wss" && (u.Scheme != "ws" || !c.simulate)) {
		return errors.New("CAPTIONS_STREAM_URL is the captions server's wss:// address")
	}
	return nil
}

// captionsSignature signs a stream's call, language, the language its finished lines are translated into ("" for none) and expiry
// with the shared token (Signature in engines/speech-engine/server).
// A level the agency picked is signed after the rest; without one the signature is the same as before there were levels.
func captionsSignature(token, call, lang, to, level string, expires int64) string {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte(call + "|" + lang + "|" + to + "|" + strconv.FormatInt(expires, 10)))
	if level != "" {
		mac.Write([]byte("|" + level))
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// captionsStreamURL is where Telnyx sends a call's audio: the speech engine, with the call, its language, the language its finished
// lines are also translated into (AI-19) and the signature.
func (s *server) captionsStreamURL(call, lang, to, level string) string {
	return s.captionsURLFor(call, lang, to, level, s.now().Add(captionsStreamLife).Unix())
}

// captionsURLFor is a signed stream address that can be opened until expires.
func (s *server) captionsURLFor(call, lang, to, level string, expires int64) string {
	q := url.Values{"call": {call}, "lang": {lang}, "to": {to}, "exp": {strconv.FormatInt(expires, 10)},
		"sig": {captionsSignature(s.cfg.captionsToken, call, lang, to, level, expires)}}
	if level != "" {
		q.Set("level", level)
	}
	sep := "?"
	if strings.Contains(s.cfg.captionsURL, "?") {
		sep = "&"
	}
	return s.cfg.captionsURL + sep + q.Encode()
}

// startCaptions asks Telnyx to stream both sides of an answered call to our captions server.
func (s *server) startCaptions(ctx context.Context, c *callRow) {
	if c.CallControlID == nil {
		return
	}
	if s.cfg.captionsURL == "" {
		log.Printf("WARN call %s: captions are on but no captions server is set (CAPTIONS_STREAM_URL)", c.ID)
		return
	}
	lang := s.captionsLanguage(ctx, c.OrgID)
	to := s.captionsTranslateTo(ctx, c.OrgID)
	if to == lang {
		to = ""
	}
	if err := s.carrier.action(ctx, *c.CallControlID, "streaming_start", map[string]any{"stream_url": s.captionsStreamURL(c.ID, lang, to, s.captionsLevel(ctx, c.OrgID)),
		"stream_track": "both_tracks", "client_state": base64.StdEncoding.EncodeToString([]byte(c.ID))}); err != nil {
		log.Printf("WARN call %s: streaming_start: %v", c.ID, err)
	}
}

// stopCaptions stops the call's audio going to the captions server.
func (s *server) stopCaptions(ctx context.Context, c *callRow) {
	if c.CallControlID == nil || s.cfg.captionsURL == "" {
		return
	}
	if err := s.carrier.action(ctx, *c.CallControlID, "streaming_stop", nil); err != nil {
		log.Printf("WARN call %s: streaming_stop: %v", c.ID, err)
	}
}

// captionsLine answers POST /internal/v1/captions {call_id, track, text, final, confidence, translation, at} from the speech engine.
func (s *server) captionsLine(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.captionsToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.captionsToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the captions server may send captions."})
		return
	}
	var ask struct {
		CallID      string    `json:"call_id"`
		Track       string    `json:"track"`
		Text        string    `json:"text"`
		Final       bool      `json:"final"`
		Confidence  *float64  `json:"confidence"`
		Translation string    `json:"translation"`
		At          time.Time `json:"at"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		writeError(w, err)
		return
	}
	if !validID(ask.CallID) || (ask.Track != "inbound" && ask.Track != "outbound") {
		writeError(w, bad("Name the call and the track (inbound or outbound)."))
		return
	}
	ctx := r.Context()
	c, err := s.loadCall(ctx, nil, `id = $1`, ask.CallID)
	if err == nil && c == nil {
		err = notFound("No such call.")
	}
	if err == nil {
		speaker := "lead"
		if ask.Track == "outbound" {
			speaker = "agent"
		}
		err = s.captionHeard(ctx, c, captionLine{speaker: speaker, text: ask.Text, final: ask.Final, confidence: ask.Confidence, at: ask.At,
			translation: ask.Translation})
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
