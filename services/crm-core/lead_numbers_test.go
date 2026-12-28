package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Every lead's number is kept as it is matched (lead_numbers, 0082), so a typed number finds its leads without reading them all. The
// table follows each way a lead comes, changes and goes, holds each agency's own, and is never part of what a device is sent.
func TestLeadNumbersFollowTheLeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	keys := func(where string) string {
		t.Helper()
		var out string
		if err := e.admin.QueryRow(ctx, `SELECT coalesce(string_agg(phone_key, ' ' ORDER BY phone_key), '') FROM crm.lead_numbers WHERE `+where).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	id := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": id, "name": "Pat", "phone": "(512) 555-0301"}), "applied")
	if got := keys(`org_id = '` + orgA + `'`); got != "5125550301" {
		t.Fatalf("a new lead: %q", got)
	}
	e.want(e.op(carol, orgB, "lead.create", map[string]any{"id": newID(t), "name": "Sam", "phone": "512-555-0301"}), "applied")
	if got := keys(`org_id = '` + orgB + `'`); got != "5125550301" {
		t.Fatalf("another agency's: %q", got)
	}
	// Many at once, as an import adds them; one without a usable number has no row.
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'One', '+1 512 555 0302'), ($1, 'Two', '5125550303'), ($1, 'None', ''), ($1, 'Short', '123')`, orgA); err != nil {
		t.Fatal(err)
	}
	if got := keys(`org_id = '` + orgA + `'`); got != "5125550301 5125550302 5125550303" {
		t.Fatalf("an import's: %q", got)
	}
	set := func(sql string, want string) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, sql, id); err != nil {
			t.Fatal(err)
		}
		if got := keys(`lead_id = '` + id + `'`); got != want {
			t.Fatalf("%s: %q, want %q", sql, got, want)
		}
	}
	set(`UPDATE crm.leads SET phone = '512.555.0309' WHERE id = $1`, "5125550309")
	set(`UPDATE crm.leads SET phone = phone, name = 'Pat Again' WHERE id = $1`, "5125550309")
	set(`UPDATE crm.leads SET phone = '' WHERE id = $1`, "")
	set(`UPDATE crm.leads SET phone = '5125550310' WHERE id = $1`, "5125550310")
	// Not in what a device gets: some people see only a number's last digits (D163).
	for _, path := range []string{"/sync/snapshot", "/api/v1/leads/" + id + "/details", "/api/v1/leads/search?q=5125550310"} {
		status, out := e.call(alice, orgA, "GET", path, nil)
		raw, _ := json.Marshal(out)
		if status != 200 || strings.Contains(string(raw), "phone_key") || strings.Contains(string(raw), "lead_numbers") {
			t.Fatalf("%s: %d %s", path, status, raw)
		}
	}
	set(`DELETE FROM crm.leads WHERE id = $1`, "")
}

// The leads an agency already has when 0082 first runs get their numbers too, and the CRM answers about a typed number from them. With
// NUMBER_SCALE=<leads> it also shows how long both take in a big agency:
//
//	NUMBER_SCALE=428000 go test -run TestLeadNumbersOfLeadsAlreadyThere -v
func TestLeadNumbersOfLeadsAlreadyThere(t *testing.T) {
	leads := envInt("NUMBER_SCALE", 300)
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const token = "dialer-token-dialer-token-dialer-token"
	e.s.cfg.dialerToken = token
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	e.call(carol, orgB, "GET", "/api/v1/me", nil)
	run := func(what, sql string) {
		t.Helper()
		started := time.Now()
		if _, err := e.admin.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		t.Logf("%-34s %6.2fs", what, time.Since(started).Seconds())
	}
	// The database as it was before 0082, with the leads in it.
	run("without the table", `DROP TABLE crm.lead_numbers; DROP TRIGGER leads_number_added ON crm.leads; DROP TRIGGER leads_number_changed ON crm.leads;
		DROP FUNCTION crm.keep_new_lead_numbers(), crm.keep_lead_number(); DELETE FROM crm.schema_migrations WHERE name LIKE '%0082%'`)
	run("adding the leads", fmt.Sprintf(`INSERT INTO crm.leads (org_id, name, phone) SELECT '%s', 'Lead ' || g, (2125550000 + g)::text FROM generate_series(1, %d) g;
		INSERT INTO crm.leads (org_id, name, phone) VALUES ('%s', 'Theirs', '2125550007'), ('%s', 'No number', '')`, orgA, leads, orgB, orgA))
	run("analyze", `ANALYZE crm.leads`)
	started := time.Now()
	if err := e.s.st.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("%-34s %6.2fs", "0082 with the leads there", time.Since(started).Seconds())
	var ours, theirs int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE org_id = $1), count(*) FILTER (WHERE org_id = $2) FROM crm.lead_numbers`, orgA, orgB).Scan(&ours, &theirs); err != nil || ours != leads || theirs != 1 {
		t.Fatalf("filled: %d and %d, want %d and 1 (%v)", ours, theirs, leads, err)
	}
	for phone, known := range map[string]bool{"+15125550199": false, "+15125550198": false, "+12125550007": true} {
		req, _ := http.NewRequest("POST", door.URL+"/internal/v1/dialer/number", strings.NewReader(fmt.Sprintf(`{"org_id": %q, "user_id": %q, "phone": %q}`, orgA, alice, phone)))
		req.Header.Set("Authorization", "Bearer "+token)
		started = time.Now()
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		took := time.Since(started)
		t.Logf("%-34s %6.3fs  lead %v", phone, took.Seconds(), out["lead_id"] != nil)
		if res.StatusCode != 200 || (out["lead_id"] != nil) != known || took > 500*time.Millisecond {
			t.Errorf("%s: %d in %s %v", phone, res.StatusCode, took, out)
		}
	}
	run("adding 10,000 more, as an import", fmt.Sprintf(`INSERT INTO crm.leads (org_id, name, phone) SELECT '%s', 'More ' || g, (3125550000 + g)::text FROM generate_series(1, 10000) g`, orgA))
}
