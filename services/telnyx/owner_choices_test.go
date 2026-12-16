package telnyx

import (
	"testing"
	"time"
)

// TestTheOwnerPicksTheVoicemailDetection: each call asks Telnyx for the detection Caller Whale's owner picked; with none picked, for the
// one the server is set to. Off asks for none, and the caller is put through to whatever answers.
func TestTheOwnerPicksTheVoicemailDetection(t *testing.T) {
	e := newEnv(t) // the server is set to the standard one
	now := e.now()
	e.s.now = func() time.Time { return now }
	for i, c := range []struct{ picked, want string }{{"", "detect"}, {"premium", "premium"}, {"off", ""}, {"standard", "detect"}, {"from-a-newer-crm", "detect"}} {
		e.crm.mu.Lock()
		e.crm.picked = ownerChoices{Voicemail: c.picked}
		e.crm.mu.Unlock()
		now = now.Add(choicesKept)
		lead := e.addLead("+1512555730" + string(rune('0'+i)))
		status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "voicemail"})
		if status >= 300 {
			t.Fatalf("calling with %q: %d %v", c.picked, status, out)
		}
		id := out["id"].(string)
		var asked string
		if err := e.s.st.db.QueryRow(t.Context(), `SELECT amd_mode FROM calls WHERE id = $1`, id).Scan(&asked); err != nil || asked != c.want {
			t.Fatalf("picked %q: asked Telnyx for %q, want %q (%v)", c.picked, asked, c.want, err)
		}
		e.call("POST", "/api/v1/calls/"+id+"/hangup", nil)
		for e.sim.step() {
		}
		e.call("POST", "/api/v1/calls/"+id+"/disposition", map[string]any{"disposition": "Reached"})
	}
}
