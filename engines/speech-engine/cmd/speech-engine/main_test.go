package main

import (
	"strings"
	"testing"
)

func TestSettingsNeedTheTokenAndTheDialer(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if _, err := fromEnv(env(map[string]string{"CAPTIONS_TOKEN": "short", "DIALER_URL": "http://d"})); err == nil {
		t.Fatal("a short token was accepted")
	}
	if _, err := fromEnv(env(map[string]string{"CAPTIONS_TOKEN": strings.Repeat("k", 32)})); err == nil {
		t.Fatal("no dialer was accepted")
	}
	if _, err := fromEnv(env(map[string]string{"CAPTIONS_TOKEN": strings.Repeat("k", 32), "DIALER_URL": "http://d", "CAPTIONS_REFRESH_SECONDS": "-1"})); err == nil {
		t.Fatal("a negative refresh was accepted")
	}
	s, err := fromEnv(env(map[string]string{"CAPTIONS_TOKEN": strings.Repeat("k", 32), "DIALER_URL": "http://d/", "CAPTIONS_REFRESH_SECONDS": "0"}))
	if err != nil || s.dialer != "http://d" || s.refresh != 0 || s.port != 8130 || s.models != "/models" {
		t.Fatalf("settings: %+v %v", s, err)
	}
}
