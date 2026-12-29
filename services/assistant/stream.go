package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// stream sends an AI's answer as it is written, to whoever asked for it with "stream": server-sent events, each new piece as
// {"more": "..."}, and last the whole answer, exactly as it is sent without "stream". The last one counts: it replaces every piece, for
// it is the one that was checked (prices, addresses). Nothing is sent as a stream until the first piece, so an answer that came whole,
// or failed before a word, is plain JSON as before.
type stream struct {
	w       http.ResponseWriter
	started bool
}

func (s *stream) say(text string) {
	if !s.started {
		s.started = true
		h := s.w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-store, no-transform") // a proxy that compresses would hold the words back
		h.Set("X-Accel-Buffering", "no")
		s.w.WriteHeader(http.StatusOK)
	}
	s.send(map[string]any{"more": text})
}

func (s *stream) send(body any) {
	raw, _ := json.Marshal(body)
	_, _ = fmt.Fprintf(s.w, "data: %s\n\n", raw)
	_ = http.NewResponseController(s.w).Flush()
}

// finish sends the whole answer: last in the stream, or as plain JSON with its status when no stream was started (or asked for).
func (s *stream) finish(w http.ResponseWriter, status int, body any) {
	if s == nil || !s.started {
		writeJSON(w, status, body)
		return
	}
	s.send(body)
}
