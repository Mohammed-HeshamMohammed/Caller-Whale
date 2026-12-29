package telnyx

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"
)

// D446: the Inbox lists the conversations of the leads each person sees, says which are new to them and whether a text may go now.
func TestTextInbox(t *testing.T) {
	e := newEnv(t)
	owner, agent, stranger := e.user, newUUID(), newUUID()
	rules := e.s.rules.(*fakeRules)
	for _, u := range []string{agent, stranger} {
		rules.grants[u+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call", "message"}}
	}
	theirs, quiet := e.addLead("+15125553333"), e.addLead("+15125554444")
	e.crm.mu.Lock()
	e.crm.leads[theirs].AssigneeID, e.crm.leads[theirs].PhoneShown = agent, "••• 3333"
	e.crm.ranks = map[string]string{owner + "|" + theirs: "owner", agent + "|" + theirs: "agent"}
	e.crm.blind = map[string]bool{stranger: true}
	e.crm.mu.Unlock()
	list := func(user, since string) (map[string]map[string]any, string) {
		t.Helper()
		path := "/api/v1/sms/threads"
		if since != "" {
			path += "?since=" + url.QueryEscape(since)
		}
		status, out := e.callAs(user, "GET", path, nil)
		if status != 200 {
			t.Fatalf("list: %d %v", status, out)
		}
		by := map[string]map[string]any{}
		for _, c := range out["conversations"].([]any) {
			by[c.(map[string]any)["lead_id"].(string)] = c.(map[string]any)
		}
		return by, out["at"].(string)
	}
	view := func(user, lead string) map[string]any {
		t.Helper()
		status, out := e.callAs(user, "GET", "/api/v1/sms/threads/"+lead, nil)
		if status != 200 {
			t.Fatalf("thread: %d %v", status, out)
		}
		return out
	}
	act := func(user, action string) {
		t.Helper()
		if status, out := e.callAs(user, "POST", "/api/v1/sms/threads/"+theirs+"/"+action, nil); status != 200 {
			t.Fatalf("%s: %d %v", action, status, out)
		}
	}
	inbound := func(text string) {
		e.simCall("/sim/inbound-sms", map[string]any{"from": "+15125553333", "to": e.number, "text": text})
		e.sim.drain()
	}

	if got, _ := list(agent, ""); len(got) != 0 {
		t.Fatalf("a list before any text: %v", got)
	}
	inbound("Is the offer still open?")

	// New to the agent who answers it; the owner reads along; someone who may not see the lead does not see the conversation.
	got, _ := list(agent, "")
	c := got[theirs]
	if len(got) != 1 || c["unread"] != true || c["body"] != "Is the offer still open?" || c["direction"] != "incoming" || c["sender_id"] != agent || c["phone"] != "••• 3333" || c["waiting_since"] == nil {
		t.Fatalf("the agent's list: %v", got)
	}
	if got, _ := list(owner, ""); got[theirs] == nil || got[theirs]["unread"] != false {
		t.Fatalf("the owner's list: %v", got)
	}
	if got, _ := list(stranger, ""); len(got) != 0 {
		t.Fatalf("someone who sees none of the leads: %v", got)
	}
	// The lead's number is shown as the CRM shows it, in the conversation too.
	v := view(agent, theirs)
	if m := v["messages"].([]any)[0].(map[string]any); m["from"] != "••• 3333" || v["texting"].(map[string]any)["allowed"] != true {
		t.Fatalf("the agent's view: %v", v)
	}
	if status, out := e.callAs(agent, "POST", "/api/v1/sms", map[string]any{"lead_id": theirs, "text": "It is, until Friday."}); status != 200 || out["to"] != "••• 3333" {
		t.Fatalf("the answer: %d %v", status, out)
	}

	// Read and put away, by each person for themselves, until the lead writes again.
	inbound("Great")
	act(agent, "read")
	if got, _ := list(agent, ""); got[theirs]["unread"] != false {
		t.Fatalf("still new after it was read: %v", got)
	}
	act(agent, "archive")
	if got, _ := list(agent, ""); got[theirs]["archived"] != true {
		t.Fatalf("not put away: %v", got)
	}
	if got, _ := list(owner, ""); got[theirs]["archived"] != false {
		t.Fatalf("put away for the owner too: %v", got)
	}
	inbound("One more thing")
	if got, _ := list(agent, ""); got[theirs]["archived"] != false || got[theirs]["unread"] != true {
		t.Fatalf("the lead wrote again: %v", got)
	}

	// Only what changed since the last time.
	_, at := list(agent, "")
	later, _ := time.Parse(time.RFC3339, at)
	if got, _ := list(agent, later.Add(time.Minute).Format(time.RFC3339)); len(got) != 0 {
		t.Fatalf("nothing changed since: %v", got)
	}
	if got, _ := list(agent, later.Add(-time.Minute).Format(time.RFC3339)); len(got) != 1 {
		t.Fatalf("changed since: %v", got)
	}
	if status, _ := e.call("GET", "/api/v1/sms/threads?since=yesterday", nil); status != http.StatusBadRequest {
		t.Fatalf("a since that is not a moment: %d", status)
	}

	// Waiting too long, the team's lead is told and finds it new; opening it is seeing it.
	boss := newUUID()
	rules.grants[boss+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message"}}
	e.crm.mu.Lock()
	e.crm.leads[theirs].TeamLeads = []string{boss}
	e.crm.ranks[boss+"|"+theirs] = "lead"
	e.crm.mu.Unlock()
	view(agent, theirs)
	e.advance(20 * time.Minute)
	if err := e.s.checkWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, _ := list(boss, ""); got[theirs]["unread"] != true {
		t.Fatalf("the team's lead was told: %v", got)
	}
	act(boss, "read")
	if got, _ := list(boss, ""); got[theirs]["unread"] != false {
		t.Fatalf("still new to the team's lead: %v", got)
	}
	if _, a := e.callAs(boss, "GET", "/api/v1/sms/alerts", nil); len(a["alerts"].([]any)) != 0 {
		t.Fatalf("the alert was seen with the conversation: %v", a)
	}

	// Why a text may not go, before anyone writes one.
	why := func(user, lead, code string) map[string]any {
		t.Helper()
		may := view(user, lead)["texting"].(map[string]any)
		if may["allowed"] != (code == "") || may["code"] != code || (code != "") == (may["message"] == "") {
			t.Fatalf("texting: %v, not %q", may, code)
		}
		return may
	}
	why(owner, theirs, "not_holder")
	why(owner, quiet, "no_consent")
	if status, _ := e.call("POST", "/api/v1/sms/consent", map[string]any{"lead_id": quiet, "source": "call"}); status != 200 {
		t.Fatal("consent")
	}
	why(owner, quiet, "")
	e.advance(14 * time.Hour) // the night in Texas
	if may := why(owner, quiet, "outside_hours"); may["opens_at"] == nil {
		t.Fatalf("it does not say when it opens: %v", may)
	}
	// Written now, it waits for the morning.
	if status, out := e.call("POST", "/api/v1/sms", map[string]any{"lead_id": quiet, "text": "Good morning", "send_at": e.now().Format(time.RFC3339)}); status != 200 || out["status"] != "scheduled" {
		t.Fatalf("a text for the morning: %d %v", status, out)
	}
	// Its answer hides the lead's number like that of a text sent at once.
	if status, out := e.callAs(agent, "POST", "/api/v1/sms", map[string]any{"lead_id": theirs, "text": "Talk tomorrow", "send_at": e.now().Format(time.RFC3339)}); status != 200 || out["status"] != "scheduled" || out["to"] != "••• 3333" {
		t.Fatalf("the agent's text for the morning: %d %v", status, out)
	}
	e.advance(10 * time.Hour)
	inbound("maybe stop texting me so late")
	why(agent, theirs, "opt_out_waiting")
	inbound("STOP")
	if code := view(agent, theirs)["texting"].(map[string]any)["code"]; code != "blocked" && code != "opted_out" {
		t.Fatalf("after STOP: %v", code)
	}
	e.s.cfg.carrierCheck = true
	why(owner, quiet, "carrier_check")
	e.s.cfg.carrierCheck = false
	rules.grants[stranger+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call"}}
	why(stranger, quiet, "forbidden")
	if _, err := e.s.st.db.Exec(context.Background(), `UPDATE numbers SET held_at = now() WHERE org_id = $1`, e.org); err != nil {
		t.Fatal(err)
	}
	why(owner, quiet, "no_number")

	// A person's data request takes the marks along.
	if err := e.s.erase(context.Background(), erasure{ID: newUUID(), OrgID: e.org, PhoneKey: "5125553333"}); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := e.s.st.db.QueryRow(context.Background(), `SELECT count(*) FROM sms_marks WHERE lead_id = $1`, theirs).Scan(&left); err != nil || left != 0 {
		t.Fatalf("marks left: %d %v", left, err)
	}
}
