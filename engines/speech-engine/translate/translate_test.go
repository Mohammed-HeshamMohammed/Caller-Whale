package translate

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestRealPairsTranslateCallLines runs with SPEECH_TEST_TRANSLATE set to a folder of converted pairs.
func TestRealPairsTranslateCallLines(t *testing.T) {
	dir := os.Getenv("SPEECH_TEST_TRANSLATE")
	if dir == "" {
		t.Skip("SPEECH_TEST_TRANSLATE is not set")
	}
	pairs, err := LoadPairs(dir, 2)
	if err != nil || pairs["es-en"] == nil || pairs["en-es"] == nil {
		t.Fatalf("pairs: %v %v", pairs, err)
	}
	for pair, line := range map[string][2]string{
		"es-en": {"Llámame mañana a las cinco, por favor.", "tomorrow"},
		"en-es": {"Can you call me back tomorrow at five?", "mañana"},
	} {
		start := time.Now()
		got, err := pairs[pair].Translate(line[0], 2)
		if err != nil || !strings.Contains(strings.ToLower(got), line[1]) {
			t.Fatalf("%s %q: %q %v", pair, line[0], got, err)
		}
		t.Logf("%s %q -> %q in %v", pair, line[0], got, time.Since(start))
	}
}
