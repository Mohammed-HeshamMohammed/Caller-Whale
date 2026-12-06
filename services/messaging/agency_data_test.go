package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Before a closed agency is deleted, the sign-in service is told how many rows its agency chats hold, including conversations no
// one asking is in, and nothing of another agency or of personal chats (CRM-05, a dry run: nothing is deleted).
func TestAClosedAgencysChatsAreCountedForDeletion(t *testing.T) {
	e := newEnv(t)
	alice, bob, carol, dave := newID(), newID(), newID(), newID()
	org := e.agencyOf(alice, bob)
	other := e.agencyOf(carol, dave)
	chat := e.must(201, alice, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{bob}})["id"].(string)
	for _, text := range []string{"Morning", "Call Pat at 10"} {
		e.must(201, alice, org, "POST", "/conversations/"+chat+"/messages", map[string]any{"id": newID(), "body": text})
	}
	e.must(201, carol, other, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{dave}})

	token := "messaging-and-auth-secret-32-characters-long"
	e.s.cfg.authToken = token
	ask := func(org, bearer string) (int, map[string]any) {
		req, _ := http.NewRequest("GET", e.ts.URL+"/internal/v1/agency-data/"+org, nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	if status, _ := ask(org, "not-the-secret-not-the-secret-not-the-secret"); status != http.StatusUnauthorized {
		t.Fatalf("a wrong secret got %d", status)
	}
	status, out := ask(org, token)
	if status != 200 {
		t.Fatalf("counting: %d %v", status, out)
	}
	rows := map[string]float64{}
	for _, v := range out["tables"].([]any) {
		table := v.(map[string]any)
		if table["counted"] != true {
			t.Errorf("%s is not counted", table["table"])
			continue
		}
		rows[table["table"].(string)] = table["rows"].(float64)
	}
	// The direct chat and its two messages, plus whatever the agency starts by itself (its everyone chat).
	if rows["messaging.conversations"] < 1 || rows["messaging.messages"] < 2 || rows["messaging.members"] < 2 {
		t.Fatalf("the agency's chats counted as %v", rows)
	}
	// Exactly the rows of this agency: the database agrees, and the other agency's chat is not among them.
	var conversations int64
	if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM messaging.conversations WHERE org_id = $1`, org).Scan(&conversations); err != nil || float64(conversations) != rows["messaging.conversations"] {
		t.Fatalf("counted %v conversations, the database holds %v (%v)", rows["messaging.conversations"], conversations, err)
	}
}
