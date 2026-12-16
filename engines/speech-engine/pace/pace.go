// Package pace picks how much work live captions do: the fastest way first, and better hearing only while the server has room.
//
// Each language has two recognisers besides its live words: a quick one and an accurate one that costs four to five times as much
// (README.md has the numbers). A line is heard again about once a second while it is being said, and once more when it is finished.
// Every call starts with the quick one for both. While the server has processor time and memory to spare and no side of a call is
// late (has audio waiting to be heard), all calls together move one level up; when either runs short, or a side falls behind, they
// move one level down.
package pace

import (
	"log"
	"sync"
	"time"
)

// Level says which recogniser hears what, and how much of the processor may be in use for calls to move up to it: the more work it
// is, the more room it needs.
type Level struct {
	Name       string
	QuickLive  bool // the line so far, while it is being said
	QuickFinal bool // the finished line
	room       float64
}

// Levels, best first.
var Levels = []Level{{"best", false, false, 0.50}, {"fast", true, false, 0.65}, {"light", true, true, 1}}

const (
	tooLate = 1500 * time.Millisecond // a side this late moves the level down
	calm    = 500 * time.Millisecond  // every side under this is a calm moment; a later side skips its own refreshes
	settle  = 3 * time.Second         // a level gets this long to help before the next one down
	tryUp   = 10 * time.Second        // calm and with room this long moves the level up
	tooSoon = time.Minute             // going back down this soon after moving up means the server could not hold it
	maxWait = 10 * time.Minute        // the longest calm asked for, after moving up failed again and again
	noCalls = 5 * time.Second         // without reports this long there was no call: the next one starts at the fastest level
	measure = time.Second             // how often the server is looked at during calls

	cpuFull = 0.85 // over this the level goes down, before anyone is late
	memRoom = 0.15 // at least this share of memory available to go up
	memFull = 0.08 // under this the level goes down
	newest  = 0.3  // how much the last second counts in the processor use, so one busy second changes nothing
)

// Pace is shared by every call.
type Pace struct {
	Now  func() time.Time
	Read func() (Counters, error) // the server's counters; while they cannot be read the level never goes up

	mu                                    sync.Mutex
	level                                 int
	fixed                                 bool
	changed, wentUp, calmSince, lastHeard time.Time
	wait                                  time.Duration

	seen     Counters
	measured time.Time
	known    bool    // cpu and free below are of now
	cpu      float64 // share of the processor in use, smoothed
}

// New starts at the fastest level.
func New(read func() (Counters, error)) *Pace {
	return &Pace{Now: time.Now, Read: read, level: len(Levels) - 1, wait: tryUp}
}

// Named is the level of that name.
func Named(name string) (Level, bool) {
	for _, l := range Levels {
		if l.Name == name {
			return l, true
		}
	}
	return Level{}, false
}

// Fixed stays at one level, for measuring it; nil when there is none of that name.
func Fixed(name string) *Pace {
	for i, l := range Levels {
		if l.Name == name {
			return &Pace{Now: time.Now, level: i, fixed: true}
		}
	}
	return nil
}

// Level is the level now; without a Pace, the best.
func (p *Pace) Level() Level {
	if p == nil {
		return Levels[0]
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return Levels[p.level]
}

// Side is one side of a call, used by one goroutine at a time.
type Side struct {
	p      *Pace
	chosen *Level    // the level the agency picked for its calls; nil: the one that fits the server now
	owed   time.Time // until then, being late is the finished line's doing
	late   bool
}

// Side starts a side. It works with no Pace too.
func (p *Pace) Side() Side { return Side{p: p} }

// Choose keeps the side at the level of that name, whatever the others do; any other name leaves it to the server's room. The side
// still counts in report, so when a chosen level is too much for the server, the calls without one go down to make room.
func (s *Side) Choose(name string) {
	s.chosen = nil
	if l, ok := Named(name); ok {
		s.chosen = &l
	}
}

// Level is the side's level now.
func (s *Side) Level() Level {
	if s.chosen != nil {
		return *s.chosen
	}
	return s.p.Level()
}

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
	if p.fixed {
		return
	}
	now := p.Now()
	if now.Sub(p.lastHeard) > noCalls {
		p.level, p.calmSince = len(Levels)-1, now
		p.known, p.measured = false, time.Time{}
	}
	p.lastHeard = now
	p.look(now)
	room := p.known && p.level > 0 && p.cpu < Levels[p.level-1].room && p.seen.Free >= memRoom
	full := p.known && (p.cpu >= cpuFull || p.seen.Free < memFull)
	if behind >= calm || !room {
		p.calmSince = now
	}
	switch {
	case (behind >= tooLate || full) && p.level < len(Levels)-1 && now.Sub(p.changed) >= settle:
		// A better level that did not hold is tried again later each time; one that held is tried again as soon as there is room.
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

// look reads the server's counters, at most once a second.
func (p *Pace) look(now time.Time) {
	if p.Read == nil || now.Sub(p.measured) < measure {
		return
	}
	c, err := p.Read()
	before, first := p.seen, p.measured.IsZero()
	p.measured = now
	if err != nil {
		p.known, p.measured = false, time.Time{}
		return
	}
	p.seen = c
	if first || c.Total <= before.Total {
		return
	}
	used := (c.Busy - before.Busy) / (c.Total - before.Total)
	if !p.known {
		p.cpu = used
	} else {
		p.cpu += newest * (used - p.cpu)
	}
	p.known = true
}

func (p *Pace) move(by int, now time.Time, behind time.Duration) {
	from := Levels[p.level].Name
	p.level += by
	p.changed, p.calmSince = now, now
	log.Printf("captions level: %s -> %s (processor %.0f%% used, memory %.0f%% free, a side %.1f s late)", from, Levels[p.level].Name,
		p.cpu*100, p.seen.Free*100, behind.Seconds())
}
