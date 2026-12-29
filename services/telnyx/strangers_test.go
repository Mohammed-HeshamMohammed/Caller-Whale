package telnyx

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

func (e *env) count(sql string, args ...any) (n int) {
	e.t.Helper()
	if err := e.s.st.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// D447: a text from a number that is no lead is shown to whoever answers that number, and to nobody else; it becomes a lead's
// conversation once somebody adds the lead, gives the number to one, or the number turns out to be a lead.
func TestTextsFromStrangers(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	const carlsNumber, carlsTeam, theirs = "+15125550900", "aaaaaaaa-0000-4000-8000-0000000000f1", "+15125557777"
	owner, carl, lead, other, client := e.user, newUUID(), newUUID(), newUUID(), newUUID()
	rules := e.s.rules.(*fakeRules)
	rules.grants[carl+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call", "message", "edit"}, TeamIDs: []string{carlsTeam}}
	rules.grants[lead+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"team"}, Capabilities: []string{"call", "message", "edit"}, TeamIDs: []string{carlsTeam}, ManagedTeamIDs: []string{carlsTeam}}
	rules.grants[other+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"call", "message", "edit"}}
	rules.grants[client+"|"+e.org] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"publicComment"}}
	g := rules.grants[owner+"|"+e.org]
	g.Roles = []string{"owner"}
	rules.grants[owner+"|"+e.org] = g
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO numbers (phone_number, org_id, user_id) VALUES ($1, $2, $3)`, carlsNumber, e.org, carl); err != nil {
		t.Fatal(err)
	}
	e.crm.mu.Lock()
	e.crm.masked = map[string]bool{carl: true}
	e.crm.mu.Unlock()
	from := func(phone, text string) {
		t.Helper()
		e.simCall("/sim/inbound-sms", map[string]any{"from": phone, "to": carlsNumber, "text": text})
		e.sim.drain()
	}
	list := func(user, since string) (map[string]map[string]any, map[string]any) {
		t.Helper()
		status, out := e.callAs(user, "GET", "/api/v1/sms/threads?since="+url.QueryEscape(since), nil)
		if status != 200 {
			t.Fatalf("list: %d %v", status, out)
		}
		by := map[string]map[string]any{}
		for _, c := range out["conversations"].([]any) {
			c := c.(map[string]any)
			id, _ := c["stranger_id"].(string)
			if id == "" {
				id = c["lead_id"].(string)
			}
			by[id] = c
		}
		return by, out
	}
	only := func(user string) (string, map[string]any) {
		t.Helper()
		got, _ := list(user, "")
		if len(got) != 1 {
			t.Fatalf("one conversation, not %v", got)
		}
		for id, c := range got {
			return id, c
		}
		return "", nil
	}
	do := func(user, id, action string, body map[string]any, want int) map[string]any {
		t.Helper()
		status, out := e.callAs(user, "POST", "/api/v1/sms/threads/"+id+"/"+action, body)
		if status != want {
			t.Fatalf("%s: %d %v, not %d", action, status, out, want)
		}
		return out
	}
	may := func(user, id string) (string, map[string]any) {
		t.Helper()
		status, out := e.callAs(user, "GET", "/api/v1/sms/threads/"+id, nil)
		if status != 200 {
			t.Fatalf("view: %d %v", status, out)
		}
		return out["texting"].(map[string]any)["code"].(string), out
	}

	from(theirs, "Is this about my house?")

	// New to Carl, whose number it is, with the number masked as his leads' are. His team's lead and the owner read along.
	id, c := only(carl)
	if c["stranger_id"] != id || c["lead_id"] != "" || c["unread"] != true || c["phone"] != "••• 7777" || c["body"] != "Is this about my house?" {
		t.Fatalf("Carl's list: %v", c)
	}
	for _, who := range []string{lead, owner} {
		if same, c := only(who); same != id || c["unread"] != false || c["phone"] != theirs {
			t.Fatalf("those above him: %v", c)
		}
	}
	// Nobody else: not a colleague, not a client, not with its id.
	for _, who := range []string{other, client} {
		if got, _ := list(who, ""); len(got) != 0 {
			t.Fatalf("shown to someone it is not for: %v", got)
		}
		if status, _ := e.callAs(who, "GET", "/api/v1/sms/threads/"+id, nil); status != 404 {
			t.Fatalf("opened by someone it is not for: %d", status)
		}
		do(who, id, "add-lead", map[string]any{"name": "Mine"}, 404)
	}

	// Nobody texts back before it is a lead, and the page says so; the whole number is nowhere in what Carl gets.
	code, v := may(carl, id)
	if code != "not_a_lead" || v["may_add"] != true || v["may_link"] != false || v["messages"].([]any)[0].(map[string]any)["from"] != "••• 7777" {
		t.Fatalf("Carl's view: %v", v)
	}
	if _, v := may(owner, id); v["may_link"] != true {
		t.Fatalf("the owner's view: %v", v)
	}
	do(carl, id, "takeover", nil, 409)
	if status, _ := e.callAs(carl, "POST", "/api/v1/sms", map[string]any{"lead_id": id, "text": "Hello"}); status != 404 {
		t.Fatalf("a text to a number that is no lead: %d", status)
	}
	do(carl, id, "read", nil, 200)
	if _, c := only(carl); c["unread"] != false {
		t.Fatalf("read: %v", c)
	}

	// Added as a lead, it is that lead's conversation, read as before, and Carl texts back. The other screens learn what became of it.
	do(carl, id, "add-lead", map[string]any{"name": " "}, 400)
	made := do(carl, id, "add-lead", map[string]any{"name": "Rosa Vega"}, 200)["lead_id"].(string)
	if now, c := only(carl); now != made || c["lead_id"] != made || c["name"] != "Rosa Vega" || c["unread"] != false || c["waiting_since"] == nil {
		t.Fatalf("after it was added: %v", c)
	}
	if _, out := list(owner, time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)); out["linked"].(map[string]any)[id] != made {
		t.Fatalf("what became of it: %v", out["linked"])
	}
	if status, _ := e.callAs(carl, "GET", "/api/v1/sms/threads/"+id, nil); status != 404 {
		t.Fatalf("the old address: %d", status)
	}
	if code, v := may(carl, made); code != "" || len(v["messages"].([]any)) != 1 {
		t.Fatalf("the lead's conversation: %v", v)
	}
	if status, out := e.callAs(carl, "POST", "/api/v1/sms", map[string]any{"lead_id": made, "text": "Yes, it is."}); status != 200 {
		t.Fatalf("the answer: %d %v", status, out)
	}
	from(theirs, "Good")
	if now, c := only(carl); now != made || c["body"] != "Good" {
		t.Fatalf("their next text: %v", c)
	}
	if n := e.count(`SELECT count(*) FROM sms_strangers WHERE lead_id IS NULL`); n != 0 {
		t.Fatalf("still unknown: %d", n)
	}

	// A lead who writes from another phone: the number is given to them, by someone who sees it.
	known := e.addLead("+15125553333")
	from("+15125558888", "New phone, it is Omar")
	var omar string
	got, _ := list(owner, "")
	for id, c := range got {
		if c["phone"] == "+15125558888" {
			omar = id
		}
	}
	do(carl, omar, "link-lead", map[string]any{"lead_id": known}, 409)
	do(owner, omar, "link-lead", map[string]any{"lead_id": "nobody"}, 400)
	if out := do(owner, omar, "link-lead", map[string]any{"lead_id": known}, 200); out["lead_id"] != known {
		t.Fatalf("linked: %v", out)
	}
	if code, v := may(owner, known); code != "" || len(v["messages"].([]any)) != 1 {
		t.Fatalf("the lead with a new number: %v", v)
	}

	// Stop blocks at once; words that may mean stop wait for an answer, from someone who sees them.
	from("+15125556666", "STOP")
	from("+15125554444", "please stop by tomorrow")
	got, _ = list(owner, "")
	for id, c := range got {
		switch c["phone"] {
		case "+15125556666":
			if code, _ := may(owner, id); code != "opted_out" {
				t.Fatalf("after STOP: %s", code)
			}
		case "+15125554444":
			code, v := may(owner, id)
			text := v["messages"].([]any)[0].(map[string]any)["id"].(string)
			if code != "opt_out_waiting" {
				t.Fatalf("an unclear stop: %s", code)
			}
			if status, _ := e.callAs(other, "POST", "/api/v1/sms/"+text+"/opt-out", map[string]any{"opt_out": true}); status != 404 {
				t.Fatalf("answered by someone it is not for: %d", status)
			}
			if status, _ := e.callAs(owner, "POST", "/api/v1/sms/"+text+"/opt-out", map[string]any{"opt_out": false}); status != 200 {
				t.Fatalf("the answer: %d", status)
			}
			if code, _ := may(owner, id); code != "not_a_lead" {
				t.Fatalf("after the answer: %s", code)
			}
		}
	}

	// A lead added by hand or imported meanwhile is found when the list is read; a colleague's lead at once, though Carl does not see it.
	from("+15125552222", "Hello?")
	late := e.addLead("(512) 555-2222")
	if got, _ := list(owner, ""); got[late] == nil || got[late]["body"] != "Hello?" {
		t.Fatalf("a lead added later: %v", got)
	}
	e.crm.mu.Lock()
	e.crm.findsNone = true
	e.crm.mu.Unlock()
	theirLead := e.addLead("+15125551212")
	from("+15125551212", "For your colleague")
	if n := e.count(`SELECT count(*) FROM sms_messages WHERE lead_id = $1`, theirLead); n != 1 {
		t.Fatalf("a colleague's lead: %d", n)
	}

	// A data request takes everything of an unknown number (D367).
	if n := e.count(`SELECT count(*) FROM sms_strangers WHERE phone_number = '+15125554444'`); n != 1 {
		t.Fatalf("before the erasure: %d", n)
	}
	if err := e.s.erase(ctx, erasure{ID: newUUID(), OrgID: e.org, PhoneKey: strings.TrimPrefix("+15125554444", "+1")}); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT (SELECT count(*) FROM sms_strangers WHERE phone_number = '+15125554444') + (SELECT count(*) FROM sms_messages WHERE from_number = '+15125554444')`); n != 0 {
		t.Fatalf("after the erasure: %d", n)
	}
}
