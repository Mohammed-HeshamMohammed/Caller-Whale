package crm

import (
	"strings"
	"testing"
)

// A change is looked at before it is kept: nothing the database cannot hold, no text without an end, and nothing that would stop
// another person's page from opening.
func TestWhatAChangeMayHold(t *testing.T) {
	e := newEnv(t)
	e.seed()
	lead := newID(t)
	e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat\x00 O'Neil أحمد", "phone": "+1 (813) 555-0100 ext. 12", "email": "pat@example.com", "assignee_id": alice}, newID(t)), "applied")
	for name, fields := range map[string]map[string]any{
		"a name without an end":       {"name": strings.Repeat("a", 201)},
		"a name on two lines":         {"name": "Pat\nBcc: all@example.com"},
		"a phone that is a script":    {"phone": "<script>alert(1)</script>"},
		"a phone that is a formula":   {"phone": "=HYPERLINK(1)"},
		"a phone cut short":           {"phone": "555-01"},
		"an email with a name":        {"email": "Pat <pat@example.com>"},
		"an email on two lines":       {"email": "pat@example.com\r\nBcc: x@example.com"},
		"no email":                    {"email": "javascript:alert(1)"},
		"a currency no page can show": {"value_currency": "zzzz"},
		"a zone no page can show":     {"next_action_tz": "Mars/Base"},
		"less than nothing":           {"value_amount": -5},
		"an amount without an end":    {"value_amount": 1e300},
	} {
		res := e.opWith(alice, orgA, "lead.update", map[string]any{"id": lead, "changes": fields}, newID(t))
		if res["status"] != "rejected" || res["message"] == "The server could not apply this change; try again" {
			t.Errorf("%s: %v", name, res)
		}
	}
	e.want(e.opWith(alice, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"value_amount": 250000, "value_currency": "USD", "next_action_tz": "America/New_York", "email": "", "phone": "٠١٠٠ ١٢٣ ٤٥٦٧"}}, newID(t)), "applied")
	e.want(e.opWith(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "two\nlines"}, newID(t)), "applied")
	e.want(e.opWith(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "x", "more": strings.Repeat("a", opMax)}, newID(t)), "rejected")
	for phone, want := range map[string]string{"123": "rejected", "+1 813": "rejected", "": "applied", "555-0100": "applied"} {
		e.want(e.opWith(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Phone " + phone, "phone": phone}, newID(t)), want)
	}
	if res := e.opWith(alice, orgA, strings.Repeat("k", 5000), map[string]any{}, newID(t)); res["status"] != "rejected" || len(res["message"].(string)) > 100 {
		t.Errorf("a kind without an end: %v", res)
	}
}
