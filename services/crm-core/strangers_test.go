package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// D447: the phone service asks whether an unknown number is a lead after all, and makes it one, as the person who answers it.
func TestStrangers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const team = "aaaaaaaa-0000-4000-8000-0000000000f1"
	grant := func(user string, g grantReply) {
		e.rules.mu.Lock()
		e.rules.grants[user+"|"+orgA] = g
		e.rules.mu.Unlock()
	}
	grant(bob, grantReply{Allowed: true, Scopes: []string{"own"}, TeamIDs: []string{team}, Capabilities: []string{"edit", "call", "message"}, Roles: []string{"caller"}})
	e.s.cfg.dialerToken = "dialer-token-dialer-token-dialer-token"
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	ask := func(path, token string, body map[string]any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/"+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	about := func(user string, phones ...string) map[string]any {
		t.Helper()
		status, out := ask("strangers", e.s.cfg.dialerToken, map[string]any{"org_id": orgA, "user_id": user, "phones": phones})
		if status != 200 {
			t.Fatalf("strangers: %d %v", status, out)
		}
		return out
	}
	become := func(user, id, phone, lead, name string) map[string]any {
		t.Helper()
		status, out := ask("stranger-lead", e.s.cfg.dialerToken, map[string]any{"org_id": orgA, "user_id": user, "operation_id": id, "phone": phone, "lead_id": lead, "payload": map[string]any{"name": name}})
		if status != 200 {
			t.Fatalf("stranger-lead: %d %v", status, out)
		}
		return out
	}

	// A colleague's lead is named by its id only, however its number is written; a number of nobody is not.
	hers := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": hers, "name": "Pat", "phone": "(512) 555-0801"}), "applied")
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.teams (id, org_id, name) VALUES ($1, $2, 'Callers') ON CONFLICT DO NOTHING`, team, orgA); err != nil {
		t.Fatal(err)
	}
	out := about(bob, "+15125550801", "+15125550899")
	if leads := out["leads"].([]any); len(leads) != 1 || leads[0].(map[string]any)["lead_id"] != hers || leads[0].(map[string]any)["phone"] != "+15125550801" || leads[0].(map[string]any)["assignee_id"] != alice {
		t.Fatalf("whose number: %v", out)
	}
	if out["masked"] != true || out["may_add"] != true {
		t.Fatalf("a caller: %v", out)
	}
	if out := about(alice); out["masked"] != false {
		t.Fatalf("the owner: %v", out)
	}
	if status, _ := ask("strangers", "wrong", map[string]any{"org_id": orgA, "user_id": alice}); status != 401 {
		t.Fatalf("no token: %d", status)
	}

	// The caller adds it as their own lead, once however often they press, with its whole number, though they see it masked.
	op := newID(t)
	made := become(bob, op, "+15125550899", "", "Rosa Vega")
	result, _ := made["result"].(map[string]any)
	id, _ := result["id"].(string)
	if made["status"] != "applied" || id == "" {
		t.Fatalf("added: %v", made)
	}
	if again := become(bob, op, "+15125550899", "", "Rosa Vega"); again["status"] != "duplicate" || again["result"].(map[string]any)["id"] != id {
		t.Fatalf("again: %v", again)
	}
	row := func(lead string) (name, phone, source, assignee string) {
		t.Helper()
		if err := e.admin.QueryRow(ctx, `SELECT name, phone, source, assignee_id::text FROM crm.leads WHERE id = $1`, lead).Scan(&name, &phone, &source, &assignee); err != nil {
			t.Fatal(err)
		}
		return
	}
	if name, phone, source, who := row(id); name != "Rosa Vega" || phone != "+15125550899" || source != "Texted us" || who != bob {
		t.Fatalf("the lead: %s %s %s %s", name, phone, source, who)
	}
	if out := become(bob, newID(t), "+15125550898", "", ""); out["status"] != "rejected" {
		t.Fatalf("without a name: %v", out)
	}

	// Given to a lead there is: not by someone who sees numbers masked, nor to a lead they do not see; the owner may.
	if out := become(bob, newID(t), "+15125550897", id, ""); out["status"] != "rejected" {
		t.Fatalf("by a caller: %v", out)
	}
	if out := become(bob, newID(t), "+15125550897", hers, ""); out["status"] != "rejected" {
		t.Fatalf("to a colleague's lead: %v", out)
	}
	if out := become(alice, newID(t), "+15125550897", hers, ""); out["status"] != "applied" {
		t.Fatalf("by the owner: %v", out)
	}
	if _, phone, _, _ := row(hers); phone != "+15125550897" {
		t.Fatalf("the new number: %s", phone)
	}

	// A role that may not add leads is told so before it tries, and refused if it does.
	grant(bob, grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"message"}})
	if out := about(bob); out["may_add"] != false {
		t.Fatalf("may add: %v", out)
	}
	if out := become(bob, newID(t), "+15125550896", "", "Sam"); out["status"] != "rejected" {
		t.Fatalf("added without the right: %v", out)
	}
}
