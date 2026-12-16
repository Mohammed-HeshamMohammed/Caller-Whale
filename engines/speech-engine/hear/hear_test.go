package hear

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"callerwhale/speech-engine/pace"
	sherpa "github.com/k2-fsa/sherpa-onnx-go-linux"
)

func TestCapitalsAreWrittenInSentenceCase(t *testing.T) {
	for in, want := range map[string]string{
		"HELLO I'M CALLING ABOUT  THE HOUSE": "Hello I'm calling about the house",
		"Already fine.":                      "Already fine.",
		"  ":                                 "",
		"4127":                               "4127",
		"The HOA fees are$200 a month.":      "The HOA fees are $200 a month.",
		"It costs $5.":                       "It costs $5.",
	} {
		if got := Tidy(in); got != want {
			t.Fatalf("Tidy(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAWordSaidAcrossARefreshIsShownOnce(t *testing.T) {
	for _, c := range []struct {
		better string
		tail   []string
		want   string
	}{
		{"Can you call me back tomorrow", []string{"to", "morrow", "at", "five"}, "at five"},
		{"Call me back", []string{"back", "please"}, "please"},
		{"Call me", []string{"back", "please"}, "back please"},
		{"", []string{"hello"}, "hello"},
	} {
		if got := strings.Join(overlap(c.better, c.tail), " "); got != c.want {
			t.Fatalf("overlap(%q, %q) = %q, want %q", c.better, c.tail, got, c.want)
		}
	}
}

// tone is a made-up "voice": a few seconds of changing tones at 8 kHz, enough for a recogniser to run on.
func tone(seconds float64) []float32 {
	n := int(seconds * 8000)
	x := make([]float32, n)
	for i := range x {
		f := 200 + 300*math.Sin(float64(i)/4000)
		x[i] = float32(0.3 * math.Sin(2*math.Pi*f*float64(i)/8000))
	}
	return x
}

// TestARealModelHearsPhoneAudio runs with SPEECH_TEST_MODEL_EN set to a streaming model folder (CI downloads a small one) and,
// when SPEECH_TEST_FINISH_EN is set too, the accurate pass. It hears testdata/callback.ulaw, and checks the line has
// SPEECH_TEST_WANT when that is set.
func TestARealModelHearsPhoneAudio(t *testing.T) {
	dir := os.Getenv("SPEECH_TEST_MODEL_EN")
	if dir == "" {
		t.Skip("SPEECH_TEST_MODEL_EN is not set")
	}
	live, err := LoadLive(dir, 1)
	if err != nil {
		t.Fatal(err)
	}
	m := &Models{Live: live, Work: make(chan struct{}, 1)}
	if d := os.Getenv("SPEECH_TEST_FINISH_EN"); d != "" {
		if m.Finish, err = LoadFinish(d, 1); err != nil {
			t.Fatal(err)
		}
	}
	x := tone(2)
	if os.Getenv("SPEECH_TEST_TONE") == "" {
		// A synthetic voice on a phone line (testdata/README.md): "Can you call me back tomorrow at five thirty?"
		x = phoneAudio(t, "callback.ulaw")
	}
	l := NewListener(m, 8000, 1.0)
	defer l.Close()
	var live2, final []string
	for k := 0; k < len(x); k += 800 {
		for _, h := range l.Hear(x[k:min(k+800, len(x))]) {
			if h.Final {
				final = append(final, h.Text)
			} else {
				live2 = append(live2, h.Text)
			}
		}
	}
	for _, h := range l.Finish() {
		final = append(final, h.Text)
	}
	t.Logf("live %q, final %q", live2, final)
	if want := os.Getenv("SPEECH_TEST_WANT"); want != "" {
		if !strings.Contains(strings.ToLower(strings.Join(final, " ")), want) || len(live2) == 0 {
			t.Fatalf("heard %q while it was said and %q in the end, want %q", live2, final, want)
		}
	}
}

// phoneAudio reads a test recording of 8 kHz mu-law phone audio (testdata/README.md).
func phoneAudio(t *testing.T, name string) []float32 {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	x := make([]float32, len(b))
	for i, c := range b {
		u := ^c
		exp := int(u>>4) & 7
		mag := (((int(u&0x0F) << 3) + 0x84) << exp) - 0x84
		if u&0x80 != 0 {
			mag = -mag
		}
		x[i] = float32(mag) / 32768
	}
	return x
}

// TestTheVoiceDetectorFindsWhereALineStartsAndEnds: with Silero VAD (SPEECH_TEST_VAD, its model file), a line said after a
// second of silence is begun soon after the voice starts, with the moment before it kept, and ended soon after the voice stops.
func TestTheVoiceDetectorFindsWhereALineStartsAndEnds(t *testing.T) {
	path := os.Getenv("SPEECH_TEST_VAD")
	if path == "" {
		t.Skip("SPEECH_TEST_VAD is not set")
	}
	vad, err := LoadVAD(path)
	if err != nil {
		t.Fatal(err)
	}
	m := &Models{VAD: vad}
	l := NewVADListener(m, 8000, 1.0)
	defer l.Close()
	speech := phoneAudio(t, "callback-es.ulaw") // about 0.25 s of quiet, the line, then a second of quiet
	x := append(make([]float32, 8000), speech...)
	x = append(x, make([]float32, 8000)...)
	began, ended, lines := -1.0, -1.0, 0
	for k := 0; k < len(x); k += 800 {
		was := l.in
		if len(l.line) > 0 && !was {
			t.Fatal("audio kept outside a line")
		}
		l.Hear(x[k:min(k+800, len(x))])
		at := float64(k+800) / 8000
		if !was && l.in {
			began, lines = at, lines+1
			if kept := float64(len(l.line)) / 8000; kept < 0.5 {
				t.Fatalf("only %.2f s kept when the line began at %.1f s: the first word would be cut", kept, at)
			}
		}
		if was && !l.in {
			ended = at
		}
	}
	voiceEnds := 1.0 + float64(len(speech))/8000 - 1.0
	if lines != 1 || began < 1.25 || began > 1.25+0.6 || ended < voiceEnds || ended > voiceEnds+1.2 {
		t.Fatalf("%d lines, begun at %.1f s and ended at %.1f s (the voice is from 1.25 s to about %.1f s)", lines, began, ended, voiceEnds)
	}
}

// TestSpanishIsHeardWithoutAStreamingModel: with Silero VAD and Parakeet TDT 0.6B v3 (SPEECH_TEST_VAD and SPEECH_TEST_FINISH_ES),
// a Spanish line gets live words and then a finished, punctuated line.
func TestSpanishIsHeardWithoutAStreamingModel(t *testing.T) {
	path, final := os.Getenv("SPEECH_TEST_VAD"), os.Getenv("SPEECH_TEST_FINISH_ES")
	if path == "" || final == "" {
		t.Skip("SPEECH_TEST_VAD and SPEECH_TEST_FINISH_ES are not set")
	}
	m := &Models{Work: make(chan struct{}, 1)}
	var err error
	if m.VAD, err = LoadVAD(path); err != nil {
		t.Fatal(err)
	}
	if m.Finish, err = LoadFinish(final, 1); err != nil {
		t.Fatal(err)
	}
	l := NewVADListener(m, 8000, 1.0)
	defer l.Close()
	x := phoneAudio(t, "callback-es.ulaw")
	var live, finals []string
	for k := 0; k < len(x); k += 800 {
		for _, h := range l.Hear(x[k:min(k+800, len(x))]) {
			if h.Final {
				finals = append(finals, h.Text)
			} else {
				live = append(live, h.Text)
			}
		}
	}
	for _, h := range l.Finish() {
		finals = append(finals, h.Text)
	}
	t.Logf("live %q, finished %q", live, finals)
	if len(live) == 0 || len(finals) != 1 || !strings.Contains(strings.ToLower(finals[0]), "mañana") || !strings.ContainsAny(finals[0], ".?") {
		t.Fatalf("live %q, finished %q", live, finals)
	}
}

// TestARefreshWaitsLongerAfterASlowOne: refreshes stay at the interval set while they are quick, and are spaced by their own cost
// once they take longer, so a side on a busy server catches up with its own audio.
func TestARefreshWaitsLongerAfterASlowOne(t *testing.T) {
	const rate, refresh = 16000, 16000 // one second
	for took, want := range map[time.Duration]int{0: refresh, 300 * time.Millisecond: refresh, time.Second: refresh,
		2 * time.Second: 2 * rate, 3500 * time.Millisecond: 3*rate + rate/2} {
		if got := nextRefresh(refresh, rate, took); got != want {
			t.Fatalf("after a refresh of %v: %d samples, want %d", took, got, want)
		}
	}
}

// TestTheLevelPicksTheRecogniser: light uses the quick recogniser for everything, fast the accurate one for finished lines, best the
// accurate one for both; a language without a quick one, or an engine without levels, uses the accurate one.
func TestTheLevelPicksTheRecogniser(t *testing.T) {
	quick, accurate := new(sherpa.OfflineRecognizer), new(sherpa.OfflineRecognizer)
	for _, c := range []struct {
		level       string
		live, final *sherpa.OfflineRecognizer
	}{{"light", quick, quick}, {"fast", quick, accurate}, {"best", accurate, accurate}, {"", accurate, accurate}} {
		m, side := &Models{Finish: accurate, Quick: quick}, pace.Fixed(c.level).Side()
		if m.pick(side.Level(), false) != c.live || m.pick(side.Level(), true) != c.final {
			t.Fatalf("level %q picked the wrong recogniser", c.level)
		}
		if m.Quick = nil; m.pick(side.Level(), false) != accurate || m.pick(side.Level(), true) != accurate {
			t.Fatalf("level %q without a quick recogniser", c.level)
		}
	}
}
