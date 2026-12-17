package crm

import (
	"net/http"
	"testing"
)

// D427: the agency's rules for switching a status on its own. Everyone reads them, with their own shift; only the owner or an admin
// changes them, within limits.
func TestTheAgencySetsWhenAStatusChangesOnItsOwn(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.rules.grants[alice+"|"+orgA] = owner()
	code, out := e.call(bob, orgA, "GET", "/api/v1/workforce/status-rules", nil)
	if code != http.StatusOK || out["idle_break_minutes"] != float64(15) || out["off_after_shift"] != true {
		t.Fatalf("the standard rules: %d %v", code, out)
	}
	if code, _ := e.call(bob, orgA, "PUT", "/api/v1/workforce/status-rules", map[string]any{"idle_break_minutes": 5}); code != http.StatusForbidden {
		t.Fatalf("a caller changes the rules: %d", code)
	}
	if code, _ := e.call(alice, orgA, "PUT", "/api/v1/workforce/status-rules", map[string]any{"idle_break_minutes": 500}); code != http.StatusBadRequest {
		t.Fatalf("a rule past its limit: %d", code)
	}
	code, out = e.call(alice, orgA, "PUT", "/api/v1/workforce/status-rules", map[string]any{"idle_break_minutes": 0, "off_after_shift": false})
	if code != http.StatusOK || out["idle_break_minutes"] != float64(0) || out["off_after_shift"] != false {
		t.Fatalf("the owner changes the rules: %d %v", code, out)
	}
	code, mine := e.call(bob, orgA, "GET", "/api/v1/workforce/shift", nil)
	if code != http.StatusOK || mine["idle_break_minutes"] != float64(0) || mine["off_after_shift"] != false || mine["schedule"] != nil {
		t.Fatalf("a person's app reads the rules with their shift: %d %v", code, mine)
	}
}
