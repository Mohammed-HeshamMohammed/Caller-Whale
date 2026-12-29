package telnyx

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Every call scenario, played through the real path (the dialer's carrier client -> the simulator's REST API -> signed
// webhooks -> the webhook handler -> settling -> the CRM), three ways: as Telnyx usually sends them, with every webhook sent
// twice, and with webhooks that happen together reversed and call.initiated held back. The CRM must log the same one call.
func TestEveryCallScenarioLogsTheRightOutcomeOnceWhateverTheWebhookOrder(t *testing.T) {
	for _, variant := range []string{"plain", "dupes", "reorder", "dupes+reorder"} {
		t.Run(variant, func(t *testing.T) {
			e := newEnv(t)
			e.sim.Dupes = strings.Contains(variant, "dupes")
			e.sim.Reorder = strings.Contains(variant, "reorder")
			for _, sc := range catalog {
				if sc.Kind != "call" {
					continue
				}
				t.Run(sc.Name, func(t *testing.T) {
					lead := e.addLead(fmt.Sprintf("(512) 555-%s", sc.Suffix))
					c := e.dial(lead, sc)
					payload := e.crm.logged[c.ID]
					if payload == nil {
						t.Fatalf("not logged: state %s %s %s", c.ReportState, c.CRMStatus, c.CRMMessage)
					}
					if payload["outcome"] != sc.Expect || c.Outcome != sc.Expect || c.ReportState != "reported" {
						t.Fatalf("want %s, got %v (call says %s, %s) %v", sc.Expect, payload["outcome"], c.Outcome, c.ReportState, payload["details"])
					}
					d := payload["details"].(map[string]any)
					switch sc.Name {
					case "human_answered":
						if d["talk_seconds"] != 45 || d["recording_url"] == nil || payload["recording_started_at"] == nil {
							t.Fatalf("talk time and recording: %v", d)
						}
					case "voicemail":
						if d["machine_detection"] != "machine" || d["voicemail_dropped"] != false {
							t.Fatalf("machine: %v", d)
						}
					case "voicemail_drop":
						if d["voicemail_dropped"] != true {
							t.Fatalf("voicemail not dropped: %v", d)
						}
					case "callback":
						if payload["callback_at"] == nil {
							t.Fatal("callback without a time")
						}
					case "transfer":
						if d["transferred_to"] != "+15550109999" {
							t.Fatalf("transfer: %v", d)
						}
					case "disconnected":
						if d["sip_code"] != "404" {
							t.Fatalf("sip: %v", d)
						}
					}
					if payload["source"] != "telnyx-sim" || payload["phone"] != e164(e.crm.leads[lead].Phone) {
						t.Fatalf("source and phone: %v", payload)
					}
				})
			}
			// One report per call: a repeated webhook never makes a second one.
			if e.crm.reports != len(e.crm.logged) {
				t.Fatalf("%d reports for %d calls", e.crm.reports, len(e.crm.logged))
			}
		})
	}
}

// dial places a call to the lead and acts as the caller would in the scenario, then lets everything settle.
func (e *env) dial(lead string, sc scenario) *callRow {
	e.t.Helper()
	ask := map[string]any{"lead_id": lead, "record": sc.Name == "human_answered"}
	if sc.Name == "voicemail_drop" {
		ask["voicemail_drop_url"] = "https://sim.callerwhale.invalid/vm.mp3"
	}
	status, out := e.call("POST", "/api/v1/calls", ask)
	if status != 200 {
		e.t.Fatalf("dial: %d %v", status, out)
	}
	id := out["id"].(string)
	stepUntil := func(done func(*callRow) bool) {
		for !done(e.loadCall(id)) {
			if !e.sim.step() {
				e.t.Fatal("the simulator ran out of steps")
			}
		}
	}
	switch sc.Agent {
	case "":
	case "hangup":
		stepUntil(func(c *callRow) bool { return c.CallControlID != nil && c.InitiatedAt != nil })
		if status, out := e.call("POST", "/api/v1/calls/"+id+"/hangup", map[string]any{}); status != 200 {
			e.t.Fatalf("hangup: %d %v", status, out)
		}
	case "transfer":
		stepUntil(func(c *callRow) bool { return c.AnsweredAt != nil })
		// TEL-16 review: a transfer goes only where a call may: not to a premium-rate or blocked country's number, nor to a sip:
		// address outside the workspace.
		for _, to := range []string{"+19005550100", "+18765550100", "+447700900123", "sip:someone@example.com", "sip:stranger@sip.telnyx.com"} {
			if status, out := e.call("POST", "/api/v1/calls/"+id+"/transfer", map[string]any{"to": to}); status != 400 && status != 409 {
				e.t.Fatalf("transfer to %s: %d %v", to, status, out)
			}
		}
		if status, out := e.call("POST", "/api/v1/calls/"+id+"/transfer", map[string]any{"to": "+15550109999"}); status != 200 {
			e.t.Fatalf("transfer: %d %v", status, out)
		}
	default:
		wrap := map[string]any{"outcome": sc.Agent}
		if sc.Agent == "Callback" {
			wrap["callback_at"] = e.now().Add(24 * time.Hour).Format(time.RFC3339)
		}
		if status, out := e.call("POST", "/api/v1/calls/"+id+"/disposition", wrap); status != 200 {
			e.t.Fatalf("disposition: %d %v", status, out)
		}
	}
	e.sim.drain()
	e.settle()
	return e.loadCall(id)
}

func TestAPersonAnsweredCallWaitsForTheCallerThenLogsReachedAfterTheWrapUpTime(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125550001")
	c := e.dial(lead, scenario{Name: "human_answered"})
	if c.ReportState != "wrapup" || len(e.crm.logged) != 0 {
		t.Fatalf("should wait for the caller: %s", c.ReportState)
	}
	e.advance(11 * time.Minute)
	e.s.settleDue(context.Background())
	if c = e.loadCall(c.ID); e.crm.logged[c.ID]["outcome"] != "Reached" {
		t.Fatalf("after the wrap-up time: %s %v", c.ReportState, e.crm.logged[c.ID])
	}
	// Saying how it went after it was logged is refused, not logged twice.
	if status, _ := e.call("POST", "/api/v1/calls/"+c.ID+"/disposition", map[string]any{"outcome": "Not interested"}); status != 409 {
		t.Fatalf("late wrap-up: %d", status)
	}
}

func TestTheScenarioComesFromTheNumberWhenNotChosen(t *testing.T) {
	if got := simScenarioFor("", "+15125550004"); got != "busy" {
		t.Fatal(got)
	}
	if got := simScenarioFor("rejected", "+15125550004"); got != "rejected" {
		t.Fatal(got)
	}
	if got := simScenarioFor("nonsense", "+15125557777"); got != "human_answered" {
		t.Fatal(got)
	}
}

func TestADoNotCallLeadIsNotDialled(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125550013")
	e.crm.leads[lead].DoNotCall = true
	if status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status != 409 {
		t.Fatalf("dialled a do-not-call lead: %d %v", status, out)
	}
}

func TestAnInboundCallIsAnsweredAndLoggedOnTheLeadWhoCalled(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		e := newEnv(t)
		e.sim.Reorder, e.sim.Dupes = reorder, reorder
		lead := e.addLead("+15125551234")
		if status, out := e.simCall("/sim/inbound-call", map[string]any{"from": "+15125551234", "to": e.number}); status != 200 {
			t.Fatalf("inbound: %d %v", status, out)
		}
		e.sim.drain()
		e.settle()
		if len(e.crm.logged) != 1 {
			t.Fatalf("reorder %v: logged %v", reorder, e.crm.logged)
		}
		for _, p := range e.crm.logged {
			if p["outcome"] != "Missed call" || p["lead_id"] != lead || p["details"].(map[string]any)["direction"] != "incoming" {
				t.Fatalf("inbound log: %v", p)
			}
		}
	}
}

func TestACallToANumberNoWorkspaceHasIsIgnored(t *testing.T) {
	e := newEnv(t)
	e.simCall("/sim/inbound-call", map[string]any{"from": "+15125551234", "to": "+15125559999"})
	e.sim.drain()
	e.settle()
	if len(e.crm.logged) != 0 {
		t.Fatal("logged a call to a number nobody has")
	}
}

func TestTextsAreConversationsDeliveryMovesForwardAndStopIsObeyed(t *testing.T) {
	for _, variant := range []string{"plain", "dupes+reorder"} {
		t.Run(variant, func(t *testing.T) {
			e := newEnv(t)
			e.sim.Dupes, e.sim.Reorder = variant != "plain", variant != "plain"
			lead := e.addLead("+15125552222")
			send := func(scenario string) (int, map[string]any) {
				return e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Hello", "scenario": scenario})
			}
			if status, _ := send(""); status != 409 {
				t.Fatalf("cold text was not refused: %d", status)
			}
			e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125552222", "to": e.number, "text": "Hi, who is this?"})
			e.sim.drain()
			status, ok := send("sms_delivered")
			_, failed := send("sms_failed")
			if status != 200 {
				t.Fatalf("reply: %d %v", status, ok)
			}
			e.sim.drain()
			_, thread := e.call("GET", "/api/v1/sms?lead_id="+lead, nil)
			msgs := thread["messages"].([]any)
			if len(msgs) != 3 {
				t.Fatalf("thread: %v", msgs)
			}
			want := map[string]string{ok["id"].(string): "delivered", failed["id"].(string): "failed"}
			for _, m := range msgs {
				m := m.(map[string]any)
				if w, mine := want[m["id"].(string)]; mine && m["status"] != w {
					t.Fatalf("status: %v", m)
				}
				if m["direction"] == "incoming" && m["lead_id"] != lead {
					t.Fatalf("the reply is not on the lead: %v", m)
				}
			}
			e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125552222", "to": e.number, "text": "STOP"})
			e.sim.drain()
			if status, _ := send(""); status != 409 {
				t.Fatalf("texted after STOP: %d", status)
			}
			e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125552222", "to": e.number, "text": "start"})
			e.sim.drain()
			if status, _ := send(""); status != 200 {
				t.Fatalf("START did not allow texts again: %d", status)
			}
		})
	}
}

func TestConsentOnAFormAllowsTheFirstText(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125553333")
	if status, _ := e.call("POST", "/api/v1/sms/consent", map[string]any{"lead_id": lead, "source": "form"}); status != 200 {
		t.Fatal(status)
	}
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Thanks for your form"}); status != 200 {
		t.Fatalf("%d %v", status, out)
	}
}

func TestWebhooksNotSignedByTheCarrierAreRefused(t *testing.T) {
	e := newEnv(t)
	body := []byte(`{"data":{"id":"x","event_type":"call.hangup","payload":{}}}`)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	for name, sign := range map[string]func() (string, string){
		"another key": func() (string, string) { return signWebhook(other, body, e.now()) },
		"too old":     func() (string, string) { return signWebhook(e.sim.key, body, e.now().Add(-10*time.Minute)) },
		"no header":   func() (string, string) { return "", "" },
	} {
		sig, ts := sign()
		req, _ := http.NewRequest("POST", e.ts.URL+"/webhooks/telnyx", strings.NewReader(string(body)))
		req.Header.Set("telnyx-signature-ed25519", sig)
		req.Header.Set("telnyx-timestamp", ts)
		if status, _ := e.send(req); status != 401 {
			t.Fatalf("%s: %d", name, status)
		}
	}
}

func TestTheBrowserGetsACallingTokenAndNeverTheAccountKey(t *testing.T) {
	e := newEnv(t)
	status, out := e.call("POST", "/api/v1/calls/token", map[string]any{})
	if status != 200 || !strings.HasPrefix(out["token"].(string), "sim.") || strings.Contains(fmt.Sprint(out), "sim-key") {
		t.Fatalf("%d %v", status, out)
	}
}

// TEL-34 review: no calling token while the browser's SIP connection could place calls by itself, past the dialer's checks.
func TestNoCallingTokenWhileTheBrowserCouldDialOut(t *testing.T) {
	e := newEnv(t)
	e.s.carrier.(*telnyx).sipConnID = "sim-sip-connection"
	e.sim.mu.Lock()
	e.sim.OutboundProfile = true
	e.sim.mu.Unlock()
	if status, out := e.call("POST", "/api/v1/calls/token", map[string]any{}); status != 409 {
		t.Fatalf("a token while the connection can dial out: %d %v", status, out)
	}
	e.sim.mu.Lock()
	e.sim.OutboundProfile = false
	e.sim.mu.Unlock()
	if status, out := e.call("POST", "/api/v1/calls/token", map[string]any{}); status != 200 {
		t.Fatalf("a token once it cannot: %d %v", status, out)
	}
}

// The `scenarios` command, against a dialer whose simulator runs on its own clock (50 times real time) with the real timers:
// what the owner runs to try everything.
func TestTheScenariosCommandPassesAgainstARunningDialer(t *testing.T) {
	e := newEnv(t)
	e.s.now, e.sim.now = time.Now, time.Now
	e.s.cfg.anyHours = true // the real clock may be at night
	e.s.cfg.noTimers, e.s.cfg.settleDelay = false, 100*time.Millisecond
	e.sim.speed = 50
	go e.s.settlePeriodically(t.Context()) // as a running dialer: a call whose record is busy when it ends is saved on a later pass
	lead := e.addLead("+15125557777")
	token := e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"] = e.user })
	code := runScenarios([]string{"-dialer", e.ts.URL, "-token", token, "-org", e.org, "-lead", lead, "-phone", "+15125557777", "-sim-key", "sim-key"})
	if code != 0 {
		t.Fatalf("scenarios exited %d", code)
	}
	if len(e.crm.logged) != 15 { // 14 dialled calls and the inbound one
		t.Fatalf("logged %d calls", len(e.crm.logged))
	}
}

// TEL-35 review: a delivery report that comes while the carrier's answer to the send is being saved is applied, whichever
// finishes first. It used to be saved unlinked, after the send had looked for waiting reports, and was never applied.
func TestADeliveryReportDuringTheSendIsNotLost(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id, carrierID := newUUID(), "msg-"+newUUID()
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO sms_messages (id, org_id, user_id, direction, from_number, to_number, body)
		VALUES ($1, $2, $3, 'outgoing', $4, '+15125552222', 'Hello')`, id, e.org, e.user, e.number); err != nil {
		t.Fatal(err)
	}
	looked, release := make(chan struct{}), make(chan struct{})
	textLookedUp = func() {
		close(looked)
		<-release
	}
	defer func() { textLookedUp = nil }()
	report := event{ID: newUUID(), EventType: "message.finalized", OccurredAt: e.now(),
		Payload: map[string]any{"id": carrierID, "to": []any{map[string]any{"status": "delivered"}}}}
	reported := make(chan error, 1)
	go func() { reported <- e.s.textEvent(ctx, report) }()
	<-looked // the report found no text with that carrier id yet
	textLookedUp = nil
	sent := make(chan error, 1)
	go func() { sent <- e.s.textSent(ctx, id, carrierID) }()
	// The send either finishes now (the old way) or waits for the report's lock.
	deadline := time.Now().Add(5 * time.Second)
	for waiting := false; !waiting && time.Now().Before(deadline); {
		select {
		case err := <-sent:
			sent <- err
			waiting = true
		default:
			var n int
			_ = e.s.st.db.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted`).Scan(&n)
			waiting = n > 0
			time.Sleep(20 * time.Millisecond)
		}
	}
	close(release)
	if err := <-reported; err != nil {
		t.Fatal(err)
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	var status string
	if err := e.s.st.db.QueryRow(ctx, `SELECT status FROM sms_messages WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "delivered" {
		t.Fatalf("the delivery report was lost: the text is %q", status)
	}
}

// TEL-35 review: a waiting delivery report that the send could not apply is applied later by the scheduled-texts loop, and the
// text keeps its carrier id meanwhile.
func TestAWaitingDeliveryReportIsAppliedLater(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id, carrierID := newUUID(), "msg-"+newUUID()
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO sms_messages (id, org_id, user_id, direction, from_number, to_number, body)
		VALUES ($1, $2, $3, 'outgoing', $4, '+15125552222', 'Hello')`, id, e.org, e.user, e.number); err != nil {
		t.Fatal(err)
	}
	report := event{ID: newUUID(), EventType: "message.finalized", OccurredAt: e.now(),
		Payload: map[string]any{"id": carrierID, "to": []any{map[string]any{"status": "delivered"}}}}
	if err := e.s.textEvent(ctx, report); err != nil {
		t.Fatal(err)
	}
	// The send saved its carrier id, but applying the waiting report failed.
	if _, err := e.s.st.db.Exec(ctx, `UPDATE sms_messages SET carrier_id = $2 WHERE id = $1`, id, carrierID); err != nil {
		t.Fatal(err)
	}
	if err := e.s.textEvent(ctx, report); err != nil { // the carrier sends it again: a repeat
		t.Fatal(err)
	}
	if err := e.s.relinkTextReports(ctx); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := e.s.st.db.QueryRow(ctx, `SELECT status FROM sms_messages WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "delivered" {
		t.Fatalf("the waiting report was never applied: the text is %q", status)
	}
}

// TEL-17 review: when machine detection is not sure who answered, the caller is on the call all the same: the lead never hears nothing
// until they hang up.
func TestAnUnsureAnswerIsPutThroughToTheCaller(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO agent_credentials (user_id, credential_id, sip_username) VALUES ($1, 'cred-1', 'caller1')`, e.user); err != nil {
		t.Fatal(err)
	}
	lead := e.addLead("+15125550014")
	status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead, "scenario": "unsure_answer"})
	if status != 200 {
		t.Fatalf("dial: %d %v", status, out)
	}
	id := out["id"].(string)
	for c := e.loadCall(id); c.AMDResult == ""; c = e.loadCall(id) {
		if !e.sim.step() {
			t.Fatal("the simulator ran out of steps before machine detection answered")
		}
	}
	e.sim.drain()
	if c := e.loadCall(id); c.AMDResult != "not_sure" {
		t.Fatalf("machine detection: %q", c.AMDResult)
	}
	e.sim.mu.Lock()
	defer e.sim.mu.Unlock()
	var bridged string
	for _, c := range e.sim.calls {
		if c.parent != nil && strings.HasPrefix(c.to, "sip:") {
			bridged = c.to
		}
	}
	if bridged != "sip:caller1@sip.telnyx.com" {
		t.Fatalf("the lead was not put through to the caller: %q", bridged)
	}
}

// TEL-24 review: the text scenarios pass only on what they claim. A reply that never reached the lead's thread used to pass as
// "received", and a text refused for any reason (no consent, the hours) as refused for the STOP.
func TestTheTextScenariosCheckWhatTheyClaim(t *testing.T) {
	e := newEnv(t)
	e.s.now, e.sim.now = time.Now, time.Now
	e.s.cfg.anyHours = true
	e.s.cfg.noTimers = false
	e.sim.speed = 50
	lead := e.addLead("+15125557777")
	token := e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"] = e.user })
	run := func(only, number string) int {
		return runScenarios([]string{"-dialer", e.ts.URL, "-token", token, "-org", e.org, "-lead", lead, "-phone", "+15125557777",
			"-sim-key", "sim-key", "-only", only, "-number", number})
	}
	// A number that is not the workspace's: the lead's texts never reach its thread, so neither scenario may pass.
	for _, only := range []string{"sms_inbound_reply", "sms_stop"} {
		if code := run(only, "+15550001234"); code == 0 {
			t.Fatalf("%s passed though nothing reached the lead's thread", only)
		}
	}
	for _, only := range []string{"sms_inbound_reply", "sms_stop"} {
		if code := run(only, e.number); code != 0 {
			t.Fatalf("%s failed against the workspace's number", only)
		}
	}
}
