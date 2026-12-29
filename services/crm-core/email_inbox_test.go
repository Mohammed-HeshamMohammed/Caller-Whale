package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// D444: the Mail page lists the conversations by email of the leads each person sees, says which are new to them, and why an email may
// not go before anyone writes one. The dialer asks which leads a person sees, and gets the numbers as they are shown to them.
func TestEmailInbox(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const teamT = "aaaaaaaa-0000-4000-8000-0000000000f1"
	e.rules.mu.Lock()
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "call", "message"}, Roles: []string{"caller"}}
	e.rules.mu.Unlock()
	lead, other := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "512-555-0801", "email": "pat@example.com"}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": other, "name": "Sam", "phone": "512-555-0802"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $2 WHERE id = $1`, lead, bob); err != nil {
		t.Fatal(err)
	}
	why := func(user, id, code string) {
		t.Helper()
		_, out := e.call(user, orgA, "GET", "/api/v1/leads/"+id+"/emails", nil)
		may, _ := out["sending"].(map[string]any)
		if may["allowed"] != (code == "") || may["code"] != code || (code != "") == (may["message"] == "") {
			t.Fatalf("sending: %v, not %q", out, code)
		}
	}
	all := func(user, code string) []any {
		t.Helper()
		status, out := e.call(user, orgA, "GET", "/api/v1/emails", nil)
		if status != 200 || out["sending"].(map[string]any)["code"] != code {
			t.Fatalf("the list: %d %v, not %q", status, out, code)
		}
		return out["conversations"].([]any)
	}

	// Not set up, then each thing the agency and the lead still need.
	why(bob, lead, "email_off")
	if got := all(alice, "email_off"); len(got) != 0 {
		t.Fatalf("conversations before any email: %v", got)
	}
	if _, out := e.call(bob, orgA, "GET", "/api/v1/email/settings", nil); out["set_up"] != false {
		t.Fatalf("set up without a provider: %v", out)
	}
	e.s.mail = &fakeMail{}
	e.s.cfg.emailPublicURL, e.s.cfg.emailReplyDomain = "https://api.test", "reply.test"
	why(bob, lead, "no_postal_address")
	e.call(alice, orgA, "PUT", "/api/v1/email/settings", map[string]any{"postal_address": "1 Main St, Austin TX 78701"})
	why(bob, lead, "no_domain")
	all(alice, "no_domain")
	_, dom := e.call(alice, orgA, "POST", "/api/v1/email/domains", map[string]any{"domain": "mail.blue-door.test"})
	e.call(alice, orgA, "POST", "/api/v1/email/domains/"+dom["id"].(string)+"/check", nil)
	why(bob, lead, "")
	all(alice, "")
	why(alice, other, "no_email")

	// Two subjects with one lead are two conversations; an answer to one stays in it.
	send := func(subject, body string) {
		t.Helper()
		if status, out := e.call(bob, orgA, "POST", "/api/v1/leads/"+lead+"/emails", map[string]any{"subject": subject, "body": body}); status != 200 {
			t.Fatalf("send: %d %v", status, out)
		}
	}
	reply := func(subject, body string) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_emails (org_id, lead_id, direction, from_addr, to_addr, subject, body, status, waiting)
			VALUES ($1, $2, 'incoming', 'pat@example.com', 'team@mail.blue-door.test', $3, $4, 'received', true)`, orgA, lead, subject, body); err != nil {
			t.Fatal(err)
		}
	}
	send("Your house", "Would you sell?")
	send("The closing date", "Does Friday suit you?")
	reply("RE: Your house", "Yes, at the right price.")
	got := all(bob, "")
	if len(got) != 2 {
		t.Fatalf("conversations: %v", got)
	}
	house := got[0].(map[string]any)
	if house["subject"] != "Your house" || house["emails"] != float64(2) || house["unread"] != true || house["waiting"] != true || house["direction"] != "incoming" || got[1].(map[string]any)["unread"] != false {
		t.Fatalf("the answered conversation: %v", got)
	}
	// The owner reads along; the lead's emails name their conversation.
	if mine := all(alice, ""); len(mine) != 2 || mine[0].(map[string]any)["unread"] != false {
		t.Fatalf("the owner's list: %v", mine)
	}
	_, thread := e.call(bob, orgA, "GET", "/api/v1/leads/"+lead+"/emails", nil)
	inIt := 0
	for _, m := range thread["emails"].([]any) {
		if m.(map[string]any)["conversation"] == house["id"] {
			inIt++
		}
	}
	if inIt != 2 {
		t.Fatalf("emails of the conversation: %d of %v", inIt, thread["emails"])
	}

	// Read and put away, by each person for themselves, until the lead writes again.
	mark := func(user, action string) int {
		status, _ := e.call(user, orgA, "POST", "/api/v1/leads/"+lead+"/emails/"+house["id"].(string)+"/"+action, nil)
		return status
	}
	if mark(bob, "archive") != 200 || mark(bob, "shred") != 404 {
		t.Fatal("putting away")
	}
	if c := all(bob, "")[0].(map[string]any); c["archived"] != true || c["unread"] != false {
		t.Fatalf("not put away: %v", c)
	}
	if c := all(alice, "")[0].(map[string]any); c["archived"] != false {
		t.Fatalf("put away for the owner too: %v", c)
	}
	reply("Re: re: your house ", "Are you there?")
	if c := all(bob, "")[0].(map[string]any); c["id"] != house["id"] || c["archived"] != false || c["unread"] != true {
		t.Fatalf("the lead wrote again: %v", c)
	}
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/leads/"+other+"/emails/"+house["id"].(string)+"/read", nil); status != 404 {
		t.Fatalf("a conversation of another lead: %d", status)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.email_unsubscribes (org_id, address) VALUES ($1, 'pat@example.com')`, orgA); err != nil {
		t.Fatal(err)
	}
	why(bob, lead, "unsubscribed")

	// The dialer's list: the leads the person sees and no others, with the number a caller is shown.
	e.s.cfg.dialerToken = "dialer-token-dialer-token-dialer-token"
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	seen := func(user string) map[string]string {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"org_id": orgA, "user_id": user, "lead_ids": []string{lead, other, newID(t)}})
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/leads-seen", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+e.s.cfg.dialerToken)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct {
			Leads []struct {
				LeadID string `json:"lead_id"`
				Phone  string `json:"phone"`
			} `json:"leads"`
		}
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != 200 {
			t.Fatalf("leads seen: %d %v", res.StatusCode, err)
		}
		by := map[string]string{}
		for _, l := range out.Leads {
			by[l.LeadID] = l.Phone
		}
		return by
	}
	if got := seen(alice); len(got) != 2 || !slices.Contains([]string{"512-555-0801", "5125550801", "+15125550801", "(512) 555-0801"}, got[lead]) {
		t.Fatalf("the owner's leads: %v", got)
	}
	if got := seen(bob); len(got) != 1 || got[lead] != "••• 0801" {
		t.Fatalf("the caller's leads: %v", got)
	}
	// A client whose agency shared the lead gets neither the lead's texts nor its number.
	e.rules.mu.Lock()
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{}, Roles: []string{"client"}}
	e.rules.mu.Unlock()
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_shares (org_id, lead_id, user_id) VALUES ($1, $2, $3)`, orgA, lead, bob); err != nil {
		t.Fatal(err)
	}
	if got := seen(bob); len(got) != 0 {
		t.Fatalf("a client's leads: %v", got)
	}
}
