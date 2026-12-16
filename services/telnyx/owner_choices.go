package telnyx

import (
	"context"
	"log"
	"sync"
	"time"
)

// ownerChoices is what Caller Whale's owner picked for every agency's calls in the management dashboard, which crm-core keeps
// (services/crm-core/platform_choices.go). An empty one is the usual.
type ownerChoices struct {
	// Captions is the speech engine's level (package pace in engines/speech-engine): light, fast or best. Empty: automatic, the engine
	// starts light and goes up while the server has room.
	Captions string `json:"captions"`
	// Voicemail is what tells a voicemail from a person: own (our speech engine, own_detection.go), Telnyx's standard or premium
	// detection, or off. Empty: TELNYX_AMD.
	Voicemail string `json:"voicemail"`
}

var captionLevels = map[string]bool{"": true, "light": true, "fast": true, "best": true}

const (
	choicesKept = 15 * time.Second // how long the CRM's answer is used before it is asked again
	choicesWait = 2 * time.Second  // a call never waits longer than this for it
)

// keptChoices is the CRM's last answer, on this container.
type keptChoices struct {
	sync.Mutex
	last  ownerChoices
	asked time.Time
}

// choices are the owner's. While the CRM cannot be asked, the last answer stands.
func (s *server) choices(ctx context.Context) ownerChoices {
	s.picked.Lock()
	defer s.picked.Unlock()
	if !s.picked.asked.IsZero() && s.now().Sub(s.picked.asked) < choicesKept {
		return s.picked.last
	}
	s.picked.asked = s.now()
	ctx, cancel := context.WithTimeout(ctx, choicesWait)
	defer cancel()
	got, err := s.crm.ownerChoices(ctx)
	if err != nil {
		log.Printf("WARN the owner's choices stay as they were: %v", err)
		return s.picked.last
	}
	if !captionLevels[got.Captions] { // a level from a newer CRM that this dialer does not know
		got.Captions = s.picked.last.Captions
	}
	s.picked.last = got
	return got
}

// amd is what a call's voicemail detection is: ours (amdOwn), the one to ask Telnyx for, or "" for none.
func (s *server) amd(ctx context.Context) string {
	switch s.choices(ctx).Voicemail {
	case "own":
		if s.ownWorks(ctx) {
			return amdOwn
		}
	case "standard":
		return "detect"
	case "premium":
		return "premium"
	case "off":
		return ""
	}
	return s.cfg.amdMode
}
