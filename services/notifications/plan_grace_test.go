package main

import (
	"strings"
	"testing"
)

func TestTheGraceEmailSaysWhenWorkStops(t *testing.T) {
	m, err := Render("plan_grace", "owner@example.com", map[string]any{"title": "Acme: the plan payment did not go through",
		"message": "Everything keeps working until Monday 7 December (UTC), in 3 days.", "link": "https://callerwhale.com/dashboard"})
	if err != nil || m.Subject != "Acme: the plan payment did not go through" || !strings.Contains(m.Text, "in 3 days") || !strings.Contains(m.HTML, "Pay or change the plan") {
		t.Fatalf("plan_grace: %v %+v", err, m)
	}
	if _, err := Render("plan_grace", "owner@example.com", map[string]any{"title": "T", "message": "M", "link": "http://insecure.example"}); err == nil {
		t.Fatal("a plan_grace email with a plain http link was made")
	}
}
