package telnyx

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// No answer about a call or a text carries its lead's whole number, or that of someone who called in, to anyone: only the CRM shows it, to
// those who may see it. A number the person typed themselves, which is no lead's, is theirs to see.
func TestAnswersNeverCarryALeadsWholeNumber(t *testing.T) {
	e := newEnv(t)
	phone := "+15125550001"
	lead := e.addLead(phone)
	hidden := func(what string, status int, out map[string]any) {
		t.Helper()
		said, _ := json.Marshal(out)
		if status != 200 || strings.Contains(string(said), phone[2:]) || !strings.Contains(string(said), "••• 0001") {
			t.Errorf("%s: %d %s", what, status, said)
		}
	}
	status, call := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead})
	hidden("placing a call", status, call)
	id, _ := call["id"].(string)
	status, out := e.call("GET", "/api/v1/calls/"+id, nil)
	hidden("a call", status, out)
	status, out = e.call("GET", "/api/v1/calls?lead_id="+lead, nil)
	hidden("the lead's calls", status, out)
	status, out = e.call("POST", "/api/v1/calls/"+id+"/hangup", nil)
	hidden("hanging up", status, out)
	e.advance(time.Second)
	status, out = e.call("POST", "/api/v1/calls/"+id+"/disposition", map[string]any{"outcome": "auto"})
	hidden("the outcome", status, out)
	e.call("POST", "/api/v1/sms/consent", map[string]any{"lead_id": lead, "source": "call"})
	status, out = e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Hello"})
	hidden("a text", status, out)
	if c := e.loadCall(id); c.ToNumber != phone {
		t.Errorf("what is kept changed: %s", c.ToNumber)
	}

	for name, c := range map[string]struct {
		call     callRow
		from, to string
	}{
		"a lead who called":       {callRow{LeadID: &lead, Direction: "incoming", FromNumber: phone, ToNumber: e.number, ReportState: "reported"}, "••• 0001", e.number},
		"who calls is not known":  {callRow{Direction: "incoming", FromNumber: phone, ToNumber: e.number, ReportState: "live"}, "••• 0001", e.number},
		"it was no lead":          {callRow{Direction: "incoming", FromNumber: phone, ToNumber: e.number, ReportState: "reported"}, "••• 0001", e.number},
		"a number typed on a pad": {callRow{Direction: "outgoing", FromNumber: e.number, ToNumber: phone, ReportState: "live"}, e.number, phone},
	} {
		if got := c.call.shown(); got.FromNumber != c.from || got.ToNumber != c.to {
			t.Errorf("%s: from %s to %s", name, got.FromNumber, got.ToNumber)
		}
	}
}
