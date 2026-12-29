package telnyx

import (
	"context"
	"sync"
	"testing"
	"time"
)

// countingTexts counts the texts handed to the carrier, and can keep one waiting there.
type countingTexts struct {
	carrier
	mu   sync.Mutex
	sent int
	hold chan struct{}
}

func (c *countingTexts) sendText(ctx context.Context, from, to, text string) (string, error) {
	c.mu.Lock()
	c.sent++
	hold := c.hold
	c.mu.Unlock()
	if hold != nil {
		<-hold
	}
	if err := ctx.Err(); err != nil { // the person's internet dropped, and with it the text
		return "", err
	}
	return c.carrier.sendText(ctx, from, to, text)
}

func (c *countingTexts) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sent
}

// On slow internet the app does not hear that a text went, and the person sends it again: the lead gets it once.
func TestATextAskedForTwiceGoesOnce(t *testing.T) {
	e := newEnv(t)
	texts := &countingTexts{carrier: e.s.carrier}
	e.s.carrier = texts
	lead, other := e.addLead("+15125553333"), e.addLead("+15125554444")
	for _, from := range []string{"+15125553333", "+15125554444"} {
		e.simCall("/sim/inbound-sms", map[string]any{"from": from, "to": e.number, "text": "Hi"})
	}
	e.sim.drain()

	// Asked again after it went: the same text is the answer.
	id := newUUID()
	hello := map[string]any{"id": id, "lead_id": lead, "text": "Hello"}
	status, first := e.call("POST", "/api/v1/sms", hello)
	if status != 200 || first["id"] != id {
		t.Fatalf("the first: %d %v", status, first)
	}
	if status, again := e.call("POST", "/api/v1/sms", hello); status != 200 || again["id"] != id || texts.count() != 1 {
		t.Fatalf("again: %d %v, sent %d", status, again, texts.count())
	}
	// Without an id, as an app from before asks, the same words are another text.
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Hello"}); status != 200 || out["id"] == id || texts.count() != 2 {
		t.Fatalf("another: %d %v, sent %d", status, out, texts.count())
	}

	// The id of one text is no way to another: other words, another lead, another person.
	stranger := newUUID()
	e.s.rules.(*fakeRules).grants[stranger+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"call", "message"}}
	for what, ask := range map[string]map[string]any{
		"other words":  {"id": id, "lead_id": lead, "text": "Bye"},
		"another lead": {"id": id, "lead_id": other, "text": "Hello"},
	} {
		if status, out := e.call("POST", "/api/v1/sms", ask); status != 409 {
			t.Fatalf("%s: %d %v", what, status, out)
		}
	}
	if status, out := e.callAs(stranger, "POST", "/api/v1/sms", hello); status != 409 {
		t.Fatalf("another person: %d %v", status, out)
	}
	if status, _ := e.call("POST", "/api/v1/sms", map[string]any{"id": "nonsense", "lead_id": lead, "text": "Hello"}); status != 400 {
		t.Fatalf("an id that is none: %d", status)
	}

	// Asked again while the first is still on its way, and the first person's connection is gone: it goes, once.
	texts.mu.Lock()
	texts.hold = make(chan struct{})
	texts.mu.Unlock()
	before, slow := texts.count(), newUUID()
	ctx, dropped := context.WithCancel(context.Background())
	sc := scope{orgID: e.org, userID: e.user, scopes: []string{"organization"}, caps: []string{"call", "message"}}
	done := make(chan error, 1)
	go func() {
		_, err := e.s.sendText(ctx, sc, textAsk{ID: slow, LeadID: other, Text: "Are you home?"})
		done <- err
	}()
	for end := time.Now().Add(5 * time.Second); texts.count() == before; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the text never reached the carrier")
		}
	}
	dropped()
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"id": slow, "lead_id": other, "text": "Are you home?"}); status != 200 || out["id"] != slow || out["status"] != "queued" {
		t.Fatalf("while it is on its way: %d %v", status, out)
	}
	close(texts.hold)
	if err := <-done; err != nil {
		t.Fatalf("the connection dropped and the text did not go: %v", err)
	}
	if m, err := e.s.loadText(context.Background(), `id = $1`, slow); err != nil || m == nil || m.CarrierID == nil || texts.count() != before+1 {
		t.Fatalf("the text: %+v %v, sent %d", m, err, texts.count()-before)
	}

	// One that waits for its time is saved once too.
	later := map[string]any{"id": newUUID(), "lead_id": lead, "text": "Good morning", "send_at": e.now().Add(time.Hour).Format(time.RFC3339)}
	for range 2 {
		if status, out := e.call("POST", "/api/v1/sms", later); status != 200 || out["status"] != "scheduled" {
			t.Fatalf("scheduled: %d %v", status, out)
		}
	}
}

// During a release, and after going back to an earlier version, this one runs on a database that already has a later one's columns.
func TestAColumnOfALaterVersionStopsNothing(t *testing.T) {
	e := newEnv(t)
	lead := e.addLead("+15125553333")
	e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125553333", "to": e.number, "text": "Hi"}) // so they may be texted
	e.sim.drain()
	for _, table := range []string{"calls", "sms_messages"} {
		if _, err := e.s.st.db.Exec(t.Context(), `ALTER TABLE `+table+` ADD COLUMN of_a_later_version text NOT NULL DEFAULT ''`); err != nil {
			t.Fatal(err)
		}
	}
	if status, out := e.call("POST", "/api/v1/calls", map[string]any{"lead_id": lead}); status >= 300 {
		t.Fatalf("a call: %d %v", status, out)
	}
	if status, out := e.call("GET", "/api/v1/calls", nil); status != 200 || len(out["calls"].([]any)) != 1 {
		t.Fatalf("the calls: %d %v", status, out)
	}
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": lead, "text": "Hello"}); status >= 300 {
		t.Fatalf("a text: %d %v", status, out)
	}
	if status, out := e.call("GET", "/api/v1/sms/threads/"+lead, nil); status != 200 || len(out["messages"].([]any)) != 2 {
		t.Fatalf("the texts: %d %v", status, out)
	}
}
