package telnyx

// Trying captions without a call: from the app, someone plays a sample call or talks into their microphone, and the page streams
// that audio to our speech engine itself, the way the carrier streams a call's. POST /api/v1/calls/captions-try gives the page a
// signed address for it, named "try-…" so the engine sends the lines back on the same socket instead of to a call: nothing is
// stored, no call is made and nothing is billed. The address is good for a few minutes, the engine ends a practice after five,
// and each person may start a limited number an hour, so it cannot be used as a free speech service.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

const (
	tryAddressLife = 2 * time.Minute // a practice address must be opened this soon after it is made
	tryPerHour     = 20              // practices one person may start in an hour
)

// tries counts each person's practices in the past hour, on this container.
var tries = struct {
	sync.Mutex
	started map[string][]time.Time
}{started: map[string][]time.Time{}}

// allowTry says whether the person may start another practice now, and counts it when they may.
func allowTry(key string, now time.Time) bool {
	tries.Lock()
	defer tries.Unlock()
	kept := tries.started[key][:0]
	for _, at := range tries.started[key] {
		if now.Sub(at) < time.Hour {
			kept = append(kept, at)
		}
	}
	if len(kept) >= tryPerHour {
		tries.started[key] = kept
		return false
	}
	tries.started[key] = append(kept, now)
	return true
}

// tryCaptions makes a practice address in the language asked for ("" for the agency's own), translated as the agency's calls are.
func (s *server) tryCaptions(ctx context.Context, sc scope, lang string) (map[string]any, error) {
	if s.cfg.captionsURL == "" {
		return nil, &apiError{http.StatusServiceUnavailable, "captions_off", "Captions are not set up on this server yet."}
	}
	if lang == "" {
		lang = s.captionsLanguage(ctx, sc.orgID)
	}
	if !captionLanguages[lang] {
		return nil, bad("Captions are heard in English (en) or Spanish (es).")
	}
	to := s.captionsTranslateTo(ctx, sc.orgID)
	if to == lang {
		to = ""
	}
	if !allowTry(sc.orgID+"/"+sc.userID, s.now()) {
		return nil, &apiError{http.StatusTooManyRequests, "too_many_tries", "That is a lot of practice for one hour. Try again a little later."}
	}
	var b [12]byte
	_, _ = rand.Read(b[:])
	id := "try-" + hex.EncodeToString(b[:])
	expires := s.now().Add(tryAddressLife).Unix()
	return map[string]any{"url": s.captionsURLFor(id, lang, to, s.captionsLevel(ctx, sc.orgID), expires), "language": lang, "translate_to": to, "seconds": 300}, nil
}
