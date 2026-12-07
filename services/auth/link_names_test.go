package main

import (
	"strings"
	"testing"
)

func TestALinkNameIsWordsJoinedByDashes(t *testing.T) {
	for typed, want := range map[string]string{"Rana the smartest": "rana-the-smartest", "  Rana  the--Smartest! ": "rana-the-smartest", "team #2": "team-2", "Ünïcode ok": "n-code-ok"} {
		if got, err := linkNameOf(typed); err != nil || got != want {
			t.Fatalf("%q: %q %v, want %q", typed, got, err, want)
		}
	}
	for _, typed := range []string{"ab", "!!", strings.Repeat("a", 41), "11111111-1111-4111-8111-111111111111"} {
		if _, err := linkNameOf(typed); err == nil {
			t.Fatalf("%q was taken as a link name", typed)
		}
	}
	if s := openLinkSuffix(); len(s) != openLinkSuffixLength || strings.Trim(s, linkNameChars) != "" {
		t.Fatalf("suffix %q", s)
	}
}
