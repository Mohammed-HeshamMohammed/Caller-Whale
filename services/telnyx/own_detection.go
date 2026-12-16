package telnyx

// Our own voicemail detection, which Caller Whale's owner may pick in place of Telnyx's (owner_choices.go). When the call is answered the
// dialer streams the lead's side to our speech engine (captions_stream.go), which tells a voicemail from a person and hears the beep
// (package detect in engines/speech-engine). Its answers come to POST /internal/v1/detection and are handled as Telnyx's own events are.
//
// The caller is connected as soon as the call is answered and never waits for it (react in calls.go). With no answer in ownAnswerWait, or
// no stream at all, it counts as "not sure": the call goes on, and for ownRest the calls use the server's own setting (TELNYX_AMD) instead.

import (
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	amdOwn        = "own"                   // calls.amd_mode of a call our engine listens to
	ownAnswerWait = 7500 * time.Millisecond // the engine answers within 6 seconds of audio
	ownRest       = 2 * time.Minute
)

// ownWorks says whether calls can use our detection now.
func (s *server) ownWorks(ctx context.Context) bool {
	if s.cfg.captionsURL == "" {
		return false
	}
	var failed bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM own_detection_failure WHERE failed_at > $1)`, s.now().Add(-ownRest)).Scan(&failed); err != nil {
		log.Printf("WARN whether our voicemail detection works: %v", err)
		return false
	}
	return !failed
}

// ownEvent handles what the engine, or the dialer in its place, says as the event Telnyx would have sent. Each is taken once a call.
func (s *server) ownEvent(ctx context.Context, c *callRow, part, result string) error {
	ev := event{ID: "own-" + part + "-" + c.ID, EventType: "call.machine." + part + ".ended", OccurredAt: s.now(), Payload: map[string]any{
		"call_control_id": c.ccid(), "client_state": base64.StdEncoding.EncodeToString([]byte(c.ID)), "result": result}}
	call, isNew, err := s.callEvent(ctx, ev)
	if err != nil || !isNew || call == nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	s.react(ctx, ev, call)
	// Without captions the stream was for this alone, and it is paid for by the minute. A voicemail is hung up on, or its beep waited for.
	if (part == "greeting" || call.AMDResult != "machine") && call.EndedAt == nil && (!call.Captions || call.CaptionsPaused) {
		s.stopCaptions(ctx, call)
	}
	return nil
}

// ownFailed lets the call go on as "not sure" when our engine cannot say who answered.
func (s *server) ownFailed(ctx context.Context, c *callRow, why string) {
	log.Printf("WARN call %s: our voicemail detection did not answer (%s): the call goes on without it", c.ID, why)
	if _, err := s.st.db.Exec(ctx, `INSERT INTO own_detection_failure (failed_at) VALUES ($1) ON CONFLICT (one) DO UPDATE SET failed_at = excluded.failed_at`, s.now()); err != nil {
		log.Printf("ERROR keeping that our voicemail detection failed: %v", err)
	}
	if err := s.ownEvent(ctx, c, "detection", "not_sure"); err != nil {
		log.Printf("ERROR call %s: keeping that its detection did not answer: %v", c.ID, err)
	}
}

// ownOverdue looks at an answered call once its answer should have come.
func (s *server) ownOverdue(id string) {
	ctx := context.Background()
	c, err := s.loadCall(ctx, nil, `id = $1`, id)
	if err != nil || c == nil {
		log.Printf("ERROR call %s: looking for its voicemail detection: %v", id, err)
		return
	}
	if c.AMDResult == "" && c.EndedAt == nil {
		s.ownFailed(ctx, c, "no answer in time")
	}
}

// detectionHeard answers POST /internal/v1/detection {call_id, answer} from the speech engine.
func (s *server) detectionHeard(w http.ResponseWriter, r *http.Request) {
	if !s.fromCaptionsServer(w, r) {
		return
	}
	var ask struct {
		CallID string    `json:"call_id"`
		Answer string    `json:"answer"`
		At     time.Time `json:"at"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		writeError(w, err)
		return
	}
	kind := map[string]string{"human": "detection", "machine": "detection", "not_sure": "detection", "beep_detected": "greeting", "ended": "greeting"}[strings.TrimSpace(ask.Answer)]
	if !validID(ask.CallID) || kind == "" {
		writeError(w, bad("Name the call and the answer (human, machine, not_sure, beep_detected or ended)."))
		return
	}
	c, err := s.loadCall(r.Context(), nil, `id = $1`, ask.CallID)
	if err == nil && (c == nil || c.AMDMode != amdOwn) {
		err = notFound("No such call with our detection.")
	}
	if err == nil {
		err = s.ownEvent(r.Context(), c, kind, ask.Answer)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
