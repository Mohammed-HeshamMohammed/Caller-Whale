package telnyx

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// own makes the owner's choice our own detection.
func (e *env) own() {
	e.crm.mu.Lock()
	e.crm.picked = ownerChoices{Voicemail: "own"}
	e.crm.mu.Unlock()
}

// TestOurDetectionDoesWhatTelnyxsDoes: with our detection picked, a person, a voicemail, a message left at the beep and an unsure answer
// end as they do with Telnyx's, nothing is asked of Telnyx, and a call without captions stops being streamed once it is decided.
func TestOurDetectionDoesWhatTelnyxsDoes(t *testing.T) {
	e := newEnv(t)
	e.own()
	for _, sc := range catalog {
		want, ours := map[string]string{"human_answered": "human", "voicemail": "machine", "voicemail_drop": "machine", "unsure_answer": "not_sure"}[sc.Name]
		if !ours {
			continue
		}
		c := e.dial(e.addLead("(512) 555-"+sc.Suffix), sc)
		if c.AMDMode != amdOwn || c.AMDResult != want || c.ReportState != "reported" || c.Outcome != sc.Expect {
			t.Errorf("%s: detection %q answered %q, %s %s; want %q and %s", sc.Name, c.AMDMode, c.AMDResult, c.ReportState, c.Outcome, want, sc.Expect)
		}
		if sc.Name == "voicemail_drop" && !c.VoicemailDropped {
			t.Errorf("the message was not left at the beep")
		}
		e.sim.mu.Lock()
		sim := e.sim.calls[c.ccid()]
		asked, track := sim.amdMode, sim.streamTrack
		stopped := strings.Contains(strings.Join(e.sim.actions, " "), c.ccid()+"|streaming_stop")
		e.sim.mu.Unlock()
		if asked != "" || track != "inbound_track" {
			t.Errorf("%s: Telnyx was asked for detection %q and to stream %q", sc.Name, asked, track)
		}
		if want != "machine" && !stopped {
			t.Errorf("%s: still streamed after it was decided", sc.Name)
		}
	}
}

// TestNobodyWaitsOnOurDetection: the caller is connected when the call is answered, before any detection. When the engine
// does not answer the call goes on, a late answer changes nothing, and the next
// calls use the server's own setting until our detection has rested.
func TestNobodyWaitsOnOurDetection(t *testing.T) {
	e := newEnv(t)
	e.own()
	e.sim.CaptionsToken = "" // the engine refuses every stream
	if _, err := e.s.st.db.Exec(t.Context(), `INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, 'cred-1', 'caller1')`, e.user); err != nil {
		t.Fatal(err)
	}
	dial := func(phone string) *callRow {
		t.Helper()
		status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": e.addLead(phone), "scenario": "human_answered"})
		if status != 200 {
			t.Fatalf("dial: %d %v", status, out)
		}
		id := out["id"].(string)
		for c := e.loadCall(id); c.AnsweredAt == nil; c = e.loadCall(id) {
			if !e.sim.step() {
				t.Fatal("the call was never answered")
			}
		}
		return e.loadCall(id)
	}
	c := dial("(512) 555-7401")
	if c.AMDMode != amdOwn || c.AMDResult != "" {
		t.Fatalf("answered: detection %q, %q", c.AMDMode, c.AMDResult)
	}
	callers := func() (n int) { // the caller's browser phones rung for this call
		e.sim.mu.Lock()
		defer e.sim.mu.Unlock()
		for _, leg := range e.sim.calls {
			if leg.parent != nil && leg.parent.ccid == c.ccid() {
				n++
			}
		}
		return n
	}
	if callers() != 1 {
		t.Fatalf("answered, before any detection: %d callers connected, want 1", callers())
	}
	e.s.ownOverdue(c.ID)
	if callers() != 1 {
		t.Fatalf("after the detection gave up: %d callers connected, want still 1", callers())
	}
	if c = e.loadCall(c.ID); c.AMDResult != "not_sure" {
		t.Fatalf("no answer in time: %q", c.AMDResult)
	}
	tell := func(token, call, answer string) int {
		req, _ := http.NewRequest("POST", e.ts.URL+"/internal/v1/detection", strings.NewReader(`{"call_id":"`+call+`","answer":"`+answer+`"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		status, _ := e.send(req)
		return status
	}
	if got := tell("wrong", c.ID, "machine"); got != 401 {
		t.Errorf("another token: %d", got)
	}
	if got := tell(e.s.cfg.captionsToken, c.ID, "perhaps"); got != 400 {
		t.Errorf("an unknown answer: %d", got)
	}
	if got := tell(e.s.cfg.captionsToken, c.ID, "machine"); got != 204 || e.loadCall(c.ID).AMDResult != "not_sure" {
		t.Errorf("a late answer: %d, %q", got, e.loadCall(c.ID).AMDResult)
	}
	if e.loadCall(c.ID).EndedAt != nil {
		t.Error("the late answer ended the call")
	}
	e.call("POST", "/api/v1/calls/"+c.ID+"/hangup", nil)
	if got := e.s.amd(t.Context()); got != "detect" {
		t.Errorf("right after it failed: %q", got)
	}
	now := e.now().Add(ownRest + time.Second)
	e.s.now = func() time.Time { return now }
	if got := e.s.amd(t.Context()); got != amdOwn {
		t.Errorf("after its rest: %q", got)
	}
}

// TestOurDetectionSharesTheCaptionsStream: Telnyx allows one stream a call, so a captioned call's carries both, and the address says so.
func TestOurDetectionSharesTheCaptionsStream(t *testing.T) {
	e := newEnv(t)
	for want, level := range map[string]string{"with": "fast", "only": ""} {
		u, err := url.Parse(e.s.captionsStreamURL("call-1", "en", "", level, want))
		if err != nil || u.Query().Get("detect") != want {
			t.Fatalf("%s: %v %v", want, u, err)
		}
		if call, _, _ := e.sim.openStream(u.String()); call != "call-1" {
			t.Errorf("%s: the engine refuses it", want)
		}
		if call, _, _ := e.sim.openStream(strings.Replace(u.String(), "detect="+want, "detect=", 1)); call != "" {
			t.Errorf("%s: what it asks for is not signed", want)
		}
	}
}
