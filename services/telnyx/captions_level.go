package telnyx

import (
	"context"
	"log"
	"sync"
	"time"
)

// captionLevels are the speech engine's levels (package pace in engines/speech-engine): light is the quickest, best the most accurate
// and the most work for the server. Caller Whale's owner may pick one for every agency's calls in the management dashboard, which
// crm-core keeps (services/crm-core/platform_captions.go); without a choice the engine starts light and goes up while the server has room.
var captionLevels = map[string]bool{"light": true, "fast": true, "best": true}

const (
	captionsLevelKept = 15 * time.Second // how long the CRM's answer is used before it is asked again
	captionsLevelWait = 2 * time.Second  // captions never wait longer than this for it
)

// chosenLevel is the CRM's last answer, on this container.
type chosenLevel struct {
	sync.Mutex
	level string
	asked time.Time
}

// captionsLevel is the level the owner picked, or "" for automatic. While the CRM cannot be asked, the last answer stands.
func (s *server) captionsLevel(ctx context.Context) string {
	s.level.Lock()
	defer s.level.Unlock()
	if !s.level.asked.IsZero() && s.now().Sub(s.level.asked) < captionsLevelKept {
		return s.level.level
	}
	s.level.asked = s.now()
	ctx, cancel := context.WithTimeout(ctx, captionsLevelWait)
	defer cancel()
	level, err := s.crm.captionsLevel(ctx)
	switch {
	case err != nil:
		log.Printf("WARN the captions level stays %q: %v", s.level.level, err)
	case level == "" || captionLevels[level]:
		s.level.level = level
	}
	return s.level.level
}
