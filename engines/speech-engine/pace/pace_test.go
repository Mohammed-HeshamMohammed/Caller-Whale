package pace

import (
	"testing"
	"time"
)

// server is a made-up machine hearing one side of a call that talks 4 s and is quiet 4 s, over and over, with the engine's own
// rules: a refresh hears the line so far, waits at least as long as the last one took, and is skipped while the side is late.
// The work per second of audio is what the engine's README measured; slow is how many times slower this machine is.
type server struct {
	now   time.Time
	pace  *Pace
	ready time.Duration // when the side is done with what it has heard
	at    time.Duration // how much audio was said
}

func newServer() *server {
	s := &server{now: time.Unix(0, 0)}
	s.pace = New()
	s.pace.Now = func() time.Time { return s.now }
	return s
}

const chunk = 100 * time.Millisecond

// talk runs the call for d and answers how late the finished lines were at worst, leaving out the first skip of the time.
func (s *server) talk(d time.Duration, slow float64, fixed bool, skip time.Duration) (worst time.Duration) {
	cost := func(audio time.Duration, share float64) time.Duration {
		return time.Duration(float64(audio) * share * slow)
	}
	var line, upTo, wait time.Duration
	side := s.pace.Side()
	for end, from := s.at+d, s.at; s.at < end; {
		s.at += chunk
		start := max(s.at, s.ready)
		behind := start - s.at
		s.now = time.Unix(0, 0).Add(start)
		every := time.Second
		if !fixed {
			side.Behind(behind)
			every *= time.Duration(s.pace.Level().Times)
		}
		s.ready = start + cost(chunk, 0.07)
		if s.at%(8*time.Second) < 4*time.Second {
			line += chunk
			if every > 0 && line-upTo >= max(every, wait) && !side.Late() {
				took := cost(line, 0.16)
				s.ready += took
				upTo, wait = line, max(every, took)
			}
		} else if line > 0 {
			s.ready += cost(line, 0.16)
			line, upTo, wait = 0, 0, 0
			s.now = time.Unix(0, 0).Add(s.ready)
			side.Finished()
			if s.at-from > skip {
				worst = max(worst, s.ready-s.at)
			}
		}
	}
	return worst
}

func TestAFastServerKeepsTheBestLevel(t *testing.T) {
	s := newServer()
	s.talk(10*time.Minute, 1, false, 0)
	if got := s.pace.Level().Name; got != "best" {
		t.Fatalf("level %s", got)
	}
}

func TestALongFinishedLineOnAFastServerChangesNothing(t *testing.T) {
	p := New()
	now := time.Unix(1000, 0)
	p.Now = func() time.Time { return now }
	s := p.Side()
	s.Finished()
	s.Behind(2500 * time.Millisecond)
	if p.Level().Name != "best" || !s.Late() {
		t.Fatalf("level %s, late %v", p.Level().Name, s.Late())
	}
	now = now.Add(settle) // it should have caught up by now
	s.Behind(2500 * time.Millisecond)
	if p.Level().Name != "balanced" {
		t.Fatal("a side that never catches up was not counted")
	}
}

func TestASlowServerDoesLessAndFinishedLinesComeSooner(t *testing.T) {
	before := newServer().talk(5*time.Minute, 4, true, time.Minute)
	s := newServer()
	after := s.talk(5*time.Minute, 4, false, time.Minute)
	t.Logf("4x slower: finished lines at worst %.1f s late before, %.1f s now, at level %s", before.Seconds(), after.Seconds(), s.pace.Level().Name)
	if after >= before {
		t.Fatalf("finished lines %v late, %v without levels", after, before)
	}
}

func TestTheLevelComesBackWhenTheServerIsFreeAgain(t *testing.T) {
	s := newServer()
	s.talk(2*time.Minute, 12, false, 0)
	if got := s.pace.Level().Name; got != "light" {
		t.Fatalf("a swamped server is at %s", got)
	}
	s.talk(5*time.Minute, 1, false, 0)
	if got := s.pace.Level().Name; got != "best" {
		t.Fatalf("five free minutes later: %s", got)
	}
}

func TestALevelTheServerCannotHoldIsTriedLessAndLess(t *testing.T) {
	p := New()
	now := time.Unix(0, 0)
	p.Now = func() time.Time { return now }
	ups, last := 0, 0
	for now.Before(time.Unix(3600, 0)) {
		now = now.Add(100 * time.Millisecond)
		behind := time.Duration(0)
		if p.Level().Name == "best" {
			behind = 2 * time.Second // the best level never holds here
		}
		p.report(behind)
		if p.level == 0 && last != 0 {
			ups++
		}
		last = p.level
	}
	if ups < 2 || ups > 12 {
		t.Fatalf("tried the best level %d times in an hour", ups)
	}
}

func TestQuietBetweenCallsIsNotACalmSpell(t *testing.T) {
	p := New()
	now := time.Unix(1000, 0)
	p.Now = func() time.Time { return now }
	p.report(2 * time.Second)
	if p.Level().Name != "balanced" {
		t.Fatalf("level %s", p.Level().Name)
	}
	now = now.Add(time.Hour)
	p.report(0)
	if p.Level().Name != "balanced" {
		t.Fatal("an hour without calls counted as calm")
	}
}

func TestNoPaceIsTheIntervalSet(t *testing.T) {
	var p *Pace
	s := p.Side()
	s.Finished()
	s.Behind(time.Hour)
	if p.Every(8000) != 8000 || !s.Late() {
		t.Fatal("a nil pace changed the interval")
	}
}
