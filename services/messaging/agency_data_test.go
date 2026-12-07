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

// CRM-05: once the owner's switch is on, the sign-in service deletes a closed agency's chats after its 30 days. Every agency-chat row of
// that agency goes, whoever was in the conversations; the other agency's chats stay.
func TestAClosedAgencysChatsAreDeleted(t *testing.T) {
	e := newEnv(t)
	alice, bob, carol, dave := newID(), newID(), newID(), newID()
	org := e.agencyOf(alice, bob)
	other := e.agencyOf(carol, dave)
	chat := e.must(201, alice, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{bob}})["id"].(string)
	e.must(201, alice, org, "POST", "/conversations/"+chat+"/messages", map[string]any{"id": newID(), "body": "Call Pat at 10"})
	otherChat := e.must(201, carol, other, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{dave}})["id"].(string)
	e.must(201, carol, other, "POST", "/conversations/"+otherChat+"/messages", map[string]any{"id": newID(), "body": "Lunch at 1"})

	token := "messaging-and-auth-secret-32-characters-long"
	e.s.cfg.authToken = token
	del := func(org, bearer string) (int, map[string]any) {
		req, _ := http.NewRequest("POST", e.ts.URL+"/internal/v1/agency-data/"+org+"/delete", nil)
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
	if status, _ := del(org, "not-the-secret-not-the-secret-not-the-secret"); status != http.StatusUnauthorized {
		t.Fatalf("a wrong secret got %d", status)
	}
	status, out := del(org, token)
	if status != 200 || out["deleted"] != true {
		t.Fatalf("deleting: %d %v", status, out)
	}
	for _, table := range []string{"conversations", "messages", "members"} {
		var left, kept int64
		if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE org_id = $1), count(*) FILTER (WHERE org_id = $2) FROM messaging.`+table, org, other).Scan(&left, &kept); err != nil {
			t.Fatal(err)
		}
		if left != 0 || kept == 0 {
			t.Errorf("%s: %d of the closed agency's rows left, %d of the other agency's kept", table, left, kept)
		}
	}
}
