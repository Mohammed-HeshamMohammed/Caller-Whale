// Package pace picks how much work live captions do, from what the server manages at that moment.
//
// Finished lines are always heard by the accurate model. What can be given up on a busy server is hearing a line again while it is
// still being said, which makes the live words better and costs the most. Every side of every call reports how late it is (how much
// of its audio waits to be heard). That one number holds everything that slows the engine: other containers, memory on disk, a host
// that takes processor time away, more calls. Sides falling behind move everyone one level down; a calm spell moves them back up.
package pace

import (
	"log"
	"sync"
	"time"
)

// Level is how often the live words are heard again: every Times x the interval set, or never (0).
type Level struct {
	Name  string
	Times int
}

// Levels, best first.
var Levels = []Level{{"best", 1}, {"balanced", 3}, {"light", 0}}

const (
	tooLate = 1500 * time.Millisecond // a side this late moves the level down
	calm    = 500 * time.Millisecond  // every side under this is a calm moment; a later side skips its own refreshes
	settle  = 3 * time.Second         // a level gets this long to help before the next one down
	tryUp   = 20 * time.Second        // calm this long moves the level up
	tooSoon = time.Minute             // going back down this soon after moving up means the server could not hold it
	maxWait = 10 * time.Minute        // the longest calm asked for, after moving up failed again and again
	noCalls = 5 * time.Second         // without reports this long there was no call, which is not a calm spell
)

// Pace is shared by every call.
type Pace struct {
	Now func() time.Time

	mu                                    sync.Mutex
	level                                 int
	changed, wentUp, calmSince, lastHeard time.Time
	wait                                  time.Duration
}

// New starts at the best level.
func New() *Pace { return &Pace{Now: time.Now, wait: tryUp} }

// Level is the level now.
func (p *Pace) Level() Level {
	p.mu.Lock()
	defer p.mu.Unlock()
	return Levels[p.level]
}

// Every is how many samples of new speech a refresh waits for at this level, when the best level waits for best; 0 for none.
func (p *Pace) Every(best int) int {
	if p == nil {
		return best
	}
	return best * p.Level().Times
}

// Side is one side of a call, used by one goroutine at a time.
type Side struct {
	p    *Pace
	owed time.Time // until then, being late is the finished line's doing
	late bool
}

// Side starts a side. It works with no Pace too.
func (p *Pace) Side() Side { return Side{p: p} }

// Finished says a finished line was just heard. That takes a while on any server, at every level, so being late right after it is
// not counted until the side caught up or should have.
func (s *Side) Finished() {
	if s.p != nil {
		s.owed = s.p.Now().Add(settle)
	}
}

// Behind says how much of the side's audio waits to be heard.
func (s *Side) Behind(d time.Duration) {
	s.late = d >= calm
	if s.p == nil {
		return
	}
	if !s.late {
		s.owed = time.Time{}
	} else if s.p.Now().Before(s.owed) {
		d = 0
	}
	s.p.report(d)
}

// Late says whether the side should skip hearing its line again until it caught up.
func (s *Side) Late() bool { return s.late }

func (p *Pace) report(behind time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.Now()
	if now.Sub(p.lastHeard) > noCalls {
		p.calmSince = now
	}
	p.lastHeard = now
	if behind >= calm {
		p.calmSince = now
	}
	switch {
	case behind >= tooLate && p.level < len(Levels)-1 && now.Sub(p.changed) >= settle:
		// A better level that did not hold is tried again later each time; one that held is tried again as soon as it is calm.
		if !p.wentUp.IsZero() && now.Sub(p.wentUp) < tooSoon {
			p.wait = min(p.wait*2, maxWait)
		} else {
			p.wait = tryUp
		}
		p.move(1, now, behind)
	case p.level > 0 && now.Sub(p.calmSince) >= p.wait:
		p.wentUp = now
		p.move(-1, now, behind)
	}
}

func (p *Pace) move(by int, now time.Time, behind time.Duration) {
	from := Levels[p.level].Name
	p.level += by
	p.changed, p.calmSince = now, now
	log.Printf("captions level: %s -> %s (a side was %.1f s late)", from, Levels[p.level].Name, behind.Seconds())
}
