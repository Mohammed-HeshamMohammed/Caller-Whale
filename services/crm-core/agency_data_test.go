package crm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Before a closed agency is deleted, the sign-in service is told how many rows it has in every table here, whatever the teams and
// roles rules would show one person, and nothing of another agency (CRM-05, a dry run: nothing is deleted).
func TestAClosedAgencysRowsAreCountedForDeletion(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Pat Seller", "phone": "512-555-0401"}), "applied")
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Bob's lead", "assignee_id": bob}), "applied")
	e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "Wants a cash offer"}), "applied")
	e.want(e.op(carol, orgB, "lead.create", map[string]any{"id": newID(t), "name": "Other agency"}), "applied")

	token := "agency-data-token-with-32-or-more-characters"
	e.s.cfg.agencyDataToken = token
	ts := httptest.NewServer(e.s.handler())
	t.Cleanup(ts.Close)
	ask := func(org, bearer string) (int, map[string]any) {
		req, _ := http.NewRequest("GET", ts.URL+"/internal/v1/agency-data/"+org, nil)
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
	if status, _ := ask(orgA, "not-the-token-at-all-not-the-token-at-all"); status != http.StatusUnauthorized {
		t.Fatalf("a wrong token got %d", status)
	}
	status, out := ask(orgA, token)
	if status != 200 {
		t.Fatalf("counting: %d %v", status, out)
	}
	rows := map[string]float64{}
	for _, v := range out["tables"].([]any) {
		table := v.(map[string]any)
		if table["counted"] != true {
			t.Errorf("%s is not counted: every table with org_id needs the counted_for_deletion rule", table["table"])
			continue
		}
		rows[table["table"].(string)] = table["rows"].(float64)
	}
	if rows["crm.leads"] != 2 {
		t.Fatalf("agency A has %v leads counted, want 2 (all of them, whoever they are assigned to): %v", rows["crm.leads"], rows)
	}
	if _, other := ask(orgB, token); other["tables"] == nil {
		t.Fatal("agency B could not be counted")
	}
	// Nothing was changed: the leads are all still there.
	var left int
	if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM crm.leads WHERE org_id::text = $1`, orgA).Scan(&left); err != nil || left != 2 {
		t.Fatalf("after counting, agency A has %d leads (%v)", left, err)
	}
}
