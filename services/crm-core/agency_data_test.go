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

// CRM-05: once the owner's switch is on, the sign-in service deletes a closed agency past its 30 days. Every row of that agency goes, in
// every table, whoever it was assigned to, and the agency itself; nothing of another agency; an agency under a legal hold is refused.
func TestAClosedAgencysRowsAreDeleted(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := t.Context()
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Bob's lead", "assignee_id": bob, "phone": "512-555-0401"}), "applied")
	e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "Wants a cash offer"}), "applied")
	e.want(e.op(alice, orgA, "task.create", map[string]any{"id": newID(t), "lead_id": lead, "title": "Call back"}), "applied")
	e.want(e.op(carol, orgB, "lead.create", map[string]any{"id": newID(t), "name": "Other agency"}), "applied")

	token := "agency-data-token-with-32-or-more-characters"
	e.s.cfg.agencyDataToken = token
	ts := httptest.NewServer(e.s.handler())
	t.Cleanup(ts.Close)
	del := func(org, bearer string) (int, map[string]any) {
		req, _ := http.NewRequest("POST", ts.URL+"/internal/v1/agency-data/"+org+"/delete", nil)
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
	if status, _ := del(orgA, "not-the-token-at-all-not-the-token-at-all"); status != http.StatusUnauthorized {
		t.Fatalf("a wrong token got %d", status)
	}
	count := func(query, org string) (n int) {
		if err := e.admin.QueryRow(ctx, query, org).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Under a legal hold: refused, and nothing goes.
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.agency_limits (org_id, legal_hold, legal_hold_why) VALUES ($1, true, 'A court case') ON CONFLICT (org_id) DO UPDATE SET legal_hold = true`, orgA); err != nil {
		t.Fatal(err)
	}
	if status, out := del(orgA, token); status != http.StatusConflict {
		t.Fatalf("under a legal hold: %d %v", status, out)
	}
	if n := count(`SELECT count(*) FROM crm.leads WHERE org_id::text = $1`, orgA); n != 1 {
		t.Fatalf("a held agency lost its leads: %d left", n)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.agency_limits SET legal_hold = false WHERE org_id = $1`, orgA); err != nil {
		t.Fatal(err)
	}

	status, out := del(orgA, token)
	if status != 200 || out["deleted"] != true {
		t.Fatalf("deleting: %d %v", status, out)
	}
	reported := map[string]float64{}
	for _, v := range out["tables"].([]any) {
		table := v.(map[string]any)
		reported[table["table"].(string)] = table["rows"].(float64)
	}
	if reported[`"crm"."leads"`] != 1 || reported[`"crm"."notes"`] != 1 {
		t.Errorf("what was deleted: %v", reported)
	}
	rows, err := e.admin.Query(ctx, `SELECT n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE n.nspname IN ('crm', 'importing') AND c.relkind IN ('r', 'p') AND NOT c.relispartition`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		tables = append(tables, name)
	}
	rows.Close()
	for _, table := range tables {
		if n := count(`SELECT count(*) FROM `+table+` WHERE org_id::text = $1`, orgA); n != 0 {
			t.Errorf("%s still holds %d of agency A's rows", table, n)
		}
	}
	if n := count(`SELECT count(*) FROM crm.orgs WHERE id::text = $1`, orgA); n != 0 {
		t.Error("the agency itself is still there")
	}
	if n := count(`SELECT count(*) FROM crm.leads WHERE org_id::text = $1`, orgB); n != 1 {
		t.Errorf("agency B lost its leads: %d left", n)
	}
}

// Every table that holds an agency's rows under row security can be emptied for the agency (the deleted_with_agency rule, 0065).
func TestEveryAgencyTableCanBeDeletedWithTheAgency(t *testing.T) {
	e := newEnv(t)
	rows, err := e.admin.Query(t.Context(), `SELECT n.nspname || '.' || c.relname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'org_id' AND NOT a.attisdropped
		WHERE n.nspname IN ('crm', 'importing') AND c.relkind IN ('r', 'p') AND NOT c.relispartition AND c.relrowsecurity
			AND NOT EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid AND p.polname = 'deleted_with_agency')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		t.Errorf("%s has no deleted_with_agency rule: a closed agency's rows there would be left behind", name)
	}
}
