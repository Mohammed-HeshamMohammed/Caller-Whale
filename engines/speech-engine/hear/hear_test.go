package hear

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCapitalsAreWrittenInSentenceCase(t *testing.T) {
	for in, want := range map[string]string{
		"HELLO I'M CALLING ABOUT  THE HOUSE": "Hello I'm calling about the house",
		"Already fine.":                      "Already fine.",
		"  ":                                 "",
		"4127":                               "4127",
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
		b, err := os.ReadFile(filepath.Join("testdata", "callback.ulaw"))
		if err != nil {
			t.Fatal(err)
		}
		x = make([]float32, len(b))
		for i, c := range b {
			u := ^c
			exp := int(u>>4) & 7
			mag := (((int(u&0x0F) << 3) + 0x84) << exp) - 0x84
			if u&0x80 != 0 {
				mag = -mag
			}
			x[i] = float32(mag) / 32768
		}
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
