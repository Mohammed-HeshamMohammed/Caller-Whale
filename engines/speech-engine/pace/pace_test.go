package pace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// server is a made-up two-core machine hearing one side of a call that talks 4 s and is quiet 4 s, over and over, with the engine's
// own rules: a refresh hears the line so far, waits at least as long as the last one took, and is skipped while the side is late.
// The work per second of audio is what the engine's README measured; slow is how many times slower this machine is, and others is how
// much of its processor everything else uses.
type server struct {
	now    time.Time
	pace   *Pace
	ready  time.Duration // when the side is done with what it has heard
	at     time.Duration // how much audio was said
	work   time.Duration
	others float64
	used   float64 // the others' processor time so far, in seconds of the whole server
	asOf   time.Duration
	free   float64
}

func newServer(others float64) *server {
	s := &server{now: time.Unix(0, 0), others: others, free: 0.4}
	s.pace = New(func() (Counters, error) {
		t := s.now.Sub(time.Unix(0, 0))
		s.used += s.others * (t - s.asOf).Seconds()
		s.asOf = t
		return Counters{Busy: s.used + s.work.Seconds()/2, Total: t.Seconds(), Free: s.free}, nil
	})
	s.pace.Now = func() time.Time { return s.now }
	return s
}

const chunk = 100 * time.Millisecond

// talk runs the call for d. It answers how late the finished lines were at worst after the first skip of the time, and how much of
// the time was spent at each level. fixed is the engine before levels: a refresh every second, whatever happens.
func (s *server) talk(d time.Duration, slow float64, fixed bool, skip time.Duration) (worst time.Duration, at map[string]float64) {
	cost := func(audio time.Duration, share float64) time.Duration {
		took := time.Duration(float64(audio) * share * slow)
		s.work += took
		return took
	}
	at = map[string]float64{}
	var line, upTo, wait time.Duration
	side := s.pace.Side()
	for end, from := s.at+d, s.at; s.at < end; {
		s.at += chunk
		start := max(s.at, s.ready)
		behind := start - s.at
		s.now = time.Unix(0, 0).Add(start)
		const every = time.Second
		live, final := 0.13, 0.13 // the accurate recogniser
		if !fixed {
			side.Behind(behind)
			level := s.pace.Level()
			if level.QuickLive {
				live = 0.03
			}
			if level.QuickFinal {
				final = 0.03
			}
			at[level.Name] += chunk.Seconds() / d.Seconds()
		}
		s.ready = start + cost(chunk, 0.06)
		if s.at%(8*time.Second) < 4*time.Second {
			line += chunk
			if line-upTo >= max(every, wait) && !side.Late() {
				took := cost(line, live)
				s.ready += took
				upTo, wait = line, max(every, took)
			}
		} else if line > 0 {
			s.ready += cost(line, final)
			line, upTo, wait = 0, 0, 0
			s.now = time.Unix(0, 0).Add(s.ready)
			side.Finished()
			if s.at-from > skip {
				worst = max(worst, s.ready-s.at)
			}
		}
	}
	return worst, at
}

func TestACallStartsAtTheFastestLevelAndGetsBetterWithRoom(t *testing.T) {
	s := newServer(0.2)
	if got := s.pace.Level().Name; got != "light" {
		t.Fatalf("starts at %s", got)
	}
	s.talk(5*time.Second, 1, false, 0)
	if got := s.pace.Level().Name; got != "light" {
		t.Fatalf("after five seconds: %s", got)
	}
	s.talk(time.Minute, 1, false, 0)
	if got := s.pace.Level().Name; got != "best" {
		t.Fatalf("a server with room stays at %s", got)
	}
}

func TestABusyProcessorKeepsCaptionsFast(t *testing.T) {
	s := newServer(0.7)
	if _, at := s.talk(10*time.Minute, 1, false, 0); at["best"]+at["fast"] > 0 {
		t.Fatalf("levels %v with the processor 70%% used by others", at)
	}
}

func TestShortMemoryKeepsCaptionsFast(t *testing.T) {
	s := newServer(0.1)
	s.free = 0.1
	if _, at := s.talk(10*time.Minute, 1, false, 0); at["best"]+at["fast"] > 0 {
		t.Fatalf("levels %v with 10%% of memory free", at)
	}
}

func TestTheLevelGoesDownWhenTheServerGetsBusyBeforeAnyoneIsLate(t *testing.T) {
	s := newServer(0.2)
	s.talk(2*time.Minute, 1, false, 0)
	s.others = 0.9
	worst, _ := s.talk(30*time.Second, 1, false, 0)
	if got := s.pace.Level().Name; got != "light" || worst > 2*time.Second {
		t.Fatalf("level %s, finished lines %v late", got, worst)
	}
	s.others = 0.2
	s.talk(5*time.Minute, 1, false, 0)
	if got := s.pace.Level().Name; got != "best" {
		t.Fatalf("free again for five minutes: %s", got)
	}
}

func TestASlowServersFinishedLinesComeSooner(t *testing.T) {
	before, _ := newServer(0.3).talk(5*time.Minute, 6, true, 0)
	after, at := newServer(0.3).talk(5*time.Minute, 6, false, 0)
	t.Logf("6x slower: finished lines at worst %.1f s late before, %.1f s now; levels %v", before.Seconds(), after.Seconds(), at)
	if after > 5*time.Second || after >= before {
		t.Fatalf("finished lines %v late, %v without levels", after, before)
	}
}

func TestWithoutTheServersNumbersCaptionsStayFast(t *testing.T) {
	s := newServer(0)
	s.pace.Read = func() (Counters, error) { return Counters{}, errors.New("no /proc here") }
	if _, at := s.talk(5*time.Minute, 1, false, 0); at["best"]+at["fast"] > 0 {
		t.Fatalf("levels %v", at)
	}
}

// hand is a Pace whose clock and server the test moves by hand.
func hand() (*Pace, *time.Time, *float64) {
	now, used, busy := time.Unix(1000, 0), 0.1, 0.0
	last := now
	p := New(func() (Counters, error) {
		busy += used * now.Sub(last).Seconds()
		last = now
		return Counters{Busy: busy, Total: now.Sub(time.Unix(0, 0)).Seconds(), Free: 0.5}, nil
	})
	p.Now = func() time.Time { return now }
	return p, &now, &used
}

func TestALevelTheServerCannotHoldIsTriedLessAndLess(t *testing.T) {
	p, now, _ := hand()
	ups, last := 0, p.level
	for end := now.Add(time.Hour); now.Before(end); *now = now.Add(chunk) {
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

func TestTheNextCallStartsFastAgain(t *testing.T) {
	p, now, _ := hand()
	for range 600 {
		*now = now.Add(chunk)
		p.report(0)
	}
	if p.Level().Name != "best" {
		t.Fatalf("level %s", p.Level().Name)
	}
	*now = now.Add(time.Hour)
	p.report(0)
	if p.Level().Name != "light" {
		t.Fatalf("the next call starts at %s", p.Level().Name)
	}
}

func TestALongFinishedLineIsNotBeingLate(t *testing.T) {
	p, now, _ := hand()
	for range 600 {
		*now = now.Add(chunk)
		p.report(0)
	}
	s := p.Side()
	s.Finished()
	s.Behind(2500 * time.Millisecond)
	if p.Level().Name != "best" || !s.Late() {
		t.Fatalf("level %s, late %v", p.Level().Name, s.Late())
	}
	*now = now.Add(settle) // it should have caught up by now
	s.Behind(2500 * time.Millisecond)
	if p.Level().Name != "fast" {
		t.Fatal("a side that never catches up was not counted")
	}
}

func TestNoPaceIsTheBestLevel(t *testing.T) {
	var p *Pace
	s := p.Side()
	s.Finished()
	s.Behind(time.Hour)
	if p.Level().Name != "best" || !s.Late() {
		t.Fatal("without a pace everything is heard by the accurate model")
	}
}

func TestTheHostsCounters(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("stat", "cpu  100 10 50 700 40 5 5 90 30 0\ncpu0 1 1 1 1 1 1 1 1 0 0\n")
	write("meminfo", "MemTotal:        8000 kB\nMemFree:          300 kB\nMemAvailable:    3200 kB\n")
	c, err := Host(dir)()
	if err != nil || c.Total != 1000 || c.Busy != 260 || c.Free != 0.4 {
		t.Fatalf("%+v, %v", c, err)
	}
	if _, err := Host(filepath.Join(dir, "none"))(); err == nil {
		t.Fatal("a server without /proc was read")
	}
}

// TestAnAgencysChoiceHoldsForItsCallsOnly: a side with a chosen level keeps it while the shared level stays where it was, and an
// unknown name leaves the side with the others.
func TestAnAgencysChoiceHoldsForItsCallsOnly(t *testing.T) {
	p := New(nil)
	chosen, other := p.Side(), p.Side()
	for _, l := range Levels {
		if chosen.Choose(l.Name); chosen.Level().Name != l.Name || other.Level().Name != "light" {
			t.Fatalf("chose %s: got %s, the others %s", l.Name, chosen.Level().Name, other.Level().Name)
		}
	}
	for _, name := range []string{"", "unheard-of"} {
		if chosen.Choose(name); chosen.Level().Name != "light" {
			t.Fatalf("%q is not a level, yet the side is at %s", name, chosen.Level().Name)
		}
	}
}
