package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestShapesKeepNothingThatIdentifiesAPerson(t *testing.T) {
	h := hasher{key: bytes.Repeat([]byte{7}, 32)}
	if !bytes.Equal(h.phone("(512) 555-0100"), h.phone("+1 512 555 0100")) {
		t.Fatal("the same phone written two ways must hash the same")
	}
	if bytes.Equal(h.phone("5125550100"), h.email("5125550100")) || h.phone("123") != nil || h.email("nobody") != nil {
		t.Fatal("kinds must not collide, and a non-phone or non-email has no hash")
	}
	if bytes.Equal(h.phone("5125550100"), (hasher{key: bytes.Repeat([]byte{8}, 32)}).phone("5125550100")) {
		t.Fatal("a different key must give a different hash")
	}
	for in, want := range map[string]string{"Pat Q Owner": "person:3", "Sunrise Holdings LLC": "company", "": "", "The Smith Family Trust": "company"} {
		if got := nameShape(in); got != want {
			t.Errorf("nameShape(%q) = %q, want %q", in, got, want)
		}
	}
	if zip5("78701-1234") != "78701" || zip5("787") != "" {
		t.Fatal("zip5")
	}
	// Only listed property facts get through, and nothing that looks like a phone or an email.
	got := cleanDetails(map[string]string{"bedrooms": "3", "owner_notes": "call Pat", "year_built": "5125550100", "vacant": "a@b.co", "property_type": "Single family"})
	if len(got) != 2 || got["bedrooms"] != "3" || got["property_type"] != "Single family" {
		t.Fatalf("details: %v", got)
	}
	if f := cleanFlags(map[string]string{"stage": "Contacted", "note": "x", "verdict": strings.Repeat("a", 50)}); len(f) != 1 || f["stage"] != "Contacted" {
		t.Fatalf("flags: %v", f)
	}
}

func TestConfigNeedsTheKeysAndStartsSwitchedOff(t *testing.T) {
	env := map[string]string{"DATABASE_URL": "postgres://x", "LEARNING_TOKEN": strings.Repeat("t", 32), "LEARNING_HASH_KEY": strings.Repeat("ab", 32)}
	get := func(k string) string { return env[k] }
	c, err := loadConfig(get)
	if err != nil || c.enabled || c.retention != 730*24*time.Hour {
		t.Fatalf("config: %+v %v", c, err)
	}
	env["LEARNING_HASH_KEY"] = "short"
	if _, err = loadConfig(get); err == nil {
		t.Fatal("a short key must be refused")
	}
}

// The database test needs a disposable PostgreSQL: LEARNING_TEST_URL (an ordinary login on an empty database). Without it, it is skipped.
func TestTheStoreHoldsHashesAndShapesAndHonoursErasure(t *testing.T) {
	url := os.Getenv("LEARNING_TEST_URL")
	if url == "" {
		t.Skip("set LEARNING_TEST_URL to run the database test")
	}
	ctx := context.Background()
	st, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer st.db.Close()
	if _, err = st.db.Exec(ctx, `TRUNCATE learning.leads, learning.workspaces, learning.mappings, learning.audit, learning.suppressed, learning.erased_lists`); err != nil {
		t.Fatal(err)
	}
	s := &server{st: st, token: strings.Repeat("t", 32), enabled: true}
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	call := func(method, path string, body any, token string) (int, map[string]any) {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, ts.URL+path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	good := strings.Repeat("t", 32)
	org, job := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	batch := map[string]any{"org_id": org, "job_id": job, "mapping": []map[string]string{{"header": "Owner 1 First Name", "field": "name"}},
		"rows": []map[string]any{{"row_no": 1, "name": "Pat Quincy Zephyrin", "phone": "(512) 555-0100", "email": "Pat.Owner@Example.com", "address": "1234 Maple Street", "unit": "4B",
			"city": "Austin", "region": "TX", "zip": "78701-1234", "details": map[string]string{"bedrooms": "3", "owner_notes": "Pat is nice"}}}}

	if status, _ := call("POST", "/v1/ingest", batch, "wrong"); status != 401 {
		t.Fatalf("wrong token: %d", status)
	}
	if _, out := call("POST", "/v1/ingest", batch, good); out["stored"] != float64(1) {
		t.Fatalf("ingest: %v", out)
	}
	if _, out := call("POST", "/v1/ingest", batch, good); out["stored"] != float64(0) {
		t.Fatalf("a retry must store nothing more: %v", out)
	}

	// Law first: nothing a person could be recognised by is in the database, in any table.
	var dump, maps string
	if err = st.db.QueryRow(ctx, `SELECT coalesce(string_agg(l::text, ' '), '') FROM learning.leads l`).Scan(&dump); err != nil {
		t.Fatal(err)
	}
	_ = st.db.QueryRow(ctx, `SELECT coalesce(string_agg(m::text, ' '), '') FROM learning.mappings m`).Scan(&maps)
	dump += " " + maps
	for _, secret := range []string{"Pat", "Quincy", "Zephyrin", "5125550100", "555-0100", "example.com", "Maple", "nice"} {
		if strings.Contains(strings.ToLower(dump), strings.ToLower(secret)) {
			t.Fatalf("the store holds %q: %s", secret, dump)
		}
	}
	var shape, zip string
	if err = st.db.QueryRow(ctx, `SELECT name_shape, zip5 FROM learning.leads`).Scan(&shape, &zip); err != nil || shape != "person:3" || zip != "78701" {
		t.Fatalf("shape %q zip %q %v", shape, zip, err)
	}

	// Flags land on the lead found by its hashed phone, and only whitelisted flags.
	if _, out := call("POST", "/v1/outcomes", map[string]any{"org_id": org, "phone": "+1 512 555 0100", "flags": map[string]string{"stage": "Interested", "secret": "x"}}, good); out["updated"] != float64(1) {
		t.Fatalf("outcome: %v", out)
	}
	var flags string
	_ = st.db.QueryRow(ctx, `SELECT flags::text FROM learning.leads`).Scan(&flags)
	if !strings.Contains(flags, "Interested") || strings.Contains(flags, "secret") {
		t.Fatalf("flags: %s", flags)
	}

	// Erasing one person removes their rows.
	if _, out := call("POST", "/v1/erase-person", map[string]any{"org_id": org, "email": "pat.owner@example.com"}, good); out["erased"] != float64(1) {
		t.Fatalf("erase person: %v", out)
	}

	// Opting out removes the workspace's rows and nothing more is taken from it; opting back in allows it again.
	batch["rows"] = []map[string]any{{"row_no": 2, "phone": "5125550111"}}
	call("POST", "/v1/ingest", batch, good)
	if _, out := call("POST", "/v1/workspaces/"+org+"/opt-out", nil, good); out["erased"] != float64(1) {
		t.Fatalf("opt out: %v", out)
	}
	if _, out := call("POST", "/v1/ingest", batch, good); out["stored"] != float64(0) || out["skipped"] == nil {
		t.Fatalf("after opting out: %v", out)
	}
	call("POST", "/v1/workspaces/"+org+"/opt-in", nil, good)
	if _, out := call("POST", "/v1/ingest", batch, good); out["stored"] != float64(1) {
		t.Fatalf("after opting back in: %v", out)
	}

	// Rows are removed when their time is up, and every erasure or purge leaves a count in the audit table.
	if _, err = st.db.Exec(ctx, `UPDATE learning.leads SET expires_at = now() - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	if n, err := st.purge(ctx); err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	var audits int
	_ = st.db.QueryRow(ctx, `SELECT count(*) FROM learning.audit`).Scan(&audits)
	if audits < 3 {
		t.Fatalf("audit rows: %d", audits)
	}

	// Switched off, it takes nothing in, but erasure still works.
	s.enabled = false
	if status, _ := call("POST", "/v1/ingest", batch, good); status != http.StatusServiceUnavailable {
		t.Fatalf("switched off: %d", status)
	}
	if status, _ := call("DELETE", "/v1/workspaces/"+org, nil, good); status != 200 {
		t.Fatalf("erase while off: %d", status)
	}
}

func TestStatsStatusAndErasingAPersonEverywhere(t *testing.T) {
	url := os.Getenv("LEARNING_TEST_URL")
	if url == "" {
		t.Skip("set LEARNING_TEST_URL to run the database test")
	}
	ctx := context.Background()
	st, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer st.db.Close()
	if _, err = st.db.Exec(ctx, `TRUNCATE learning.leads, learning.workspaces, learning.mappings, learning.audit, learning.suppressed, learning.erased_lists`); err != nil {
		t.Fatal(err)
	}
	s := &server{st: st, token: strings.Repeat("t", 32), enabled: true}
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	call := func(method, path string, body any) map[string]any {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, ts.URL+path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+strings.Repeat("t", 32))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return out
	}
	orgA, orgB := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	for i, org := range []string{orgA, orgB} {
		job := fmt.Sprintf("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb0%d", i)
		call("POST", "/v1/ingest", map[string]any{"org_id": org, "job_id": job, "rows": []map[string]any{{"row_no": 1, "phone": "512-555-0100"}, {"row_no": 2, "phone": "512-555-0199"}}})
	}
	if out := call("GET", "/v1/stats", nil); out["rows"] != float64(4) || out["workspaces"] != float64(2) || out["imports"] != float64(2) {
		t.Fatalf("stats: %v", out)
	}
	if out := call("GET", "/v1/workspaces/"+orgA, nil); out["opted_out"] != false || out["enabled"] != true {
		t.Fatalf("status: %v", out)
	}
	if out := call("POST", "/v1/erase-everywhere", map[string]any{"phone": "(512) 555-0100"}); out["erased"] != float64(2) {
		t.Fatalf("erase everywhere: %v", out)
	}
	if out := call("GET", "/v1/stats", nil); out["rows"] != float64(2) {
		t.Fatalf("after: %v", out)
	}
	call("POST", "/v1/workspaces/"+orgA+"/opt-out", nil)
	if out := call("GET", "/v1/workspaces/"+orgA, nil); out["opted_out"] != true {
		t.Fatalf("status after opt-out: %v", out)
	}
}

func TestTheSamePhoneHashesDifferentlyInEveryWorkspace(t *testing.T) {
	h := hasher{key: bytes.Repeat([]byte{7}, 32)}
	a, b := h.forOrg("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"), h.forOrg("cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	if bytes.Equal(a.phone("5125550100"), b.phone("5125550100")) || !bytes.Equal(a.phone("5125550100"), a.phone("(512) 555-0100")) {
		t.Fatal("hashes must differ between workspaces and agree within one")
	}
}

func TestAPersonWhoAskedToBeRemovedIsNotTakenInAgain(t *testing.T) {
	url := os.Getenv("LEARNING_TEST_URL")
	if url == "" {
		t.Skip("set LEARNING_TEST_URL to run the database test")
	}
	ctx := context.Background()
	st, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer st.db.Close()
	if _, err = st.db.Exec(ctx, `TRUNCATE learning.leads, learning.workspaces, learning.mappings, learning.audit, learning.suppressed, learning.erased_lists`); err != nil {
		t.Fatal(err)
	}
	org, job := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	batch := ingest{OrgID: org, JobID: job, Rows: []row{{RowNo: 1, Phone: "(512) 555-0100"}, {RowNo: 2, Phone: "512-555-0222"}}}
	if n, _, err := st.add(ctx, batch); err != nil || n != 2 {
		t.Fatalf("first: %d %v", n, err)
	}
	if n, err := st.eraseEverywhere(ctx, "+1 512 555 0100", ""); err != nil || n != 1 {
		t.Fatalf("erase: %d %v", n, err)
	}
	later := ingest{OrgID: org, JobID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", Rows: []row{{RowNo: 1, Phone: "5125550100"}, {RowNo: 2, Phone: "512-555-0333"}}}
	if n, _, err := st.add(ctx, later); err != nil || n != 1 {
		t.Fatalf("a later list must skip the person who asked to be removed: %d %v", n, err)
	}
}

func TestDeletingAListErasesWhatWasLearnedFromIt(t *testing.T) {
	url := os.Getenv("LEARNING_TEST_URL")
	if url == "" {
		t.Skip("set LEARNING_TEST_URL to run the database test")
	}
	ctx := context.Background()
	st, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer st.db.Close()
	if _, err = st.db.Exec(ctx, `TRUNCATE learning.leads, learning.workspaces, learning.mappings, learning.audit, learning.suppressed, learning.erased_lists`); err != nil {
		t.Fatal(err)
	}
	org, listA, listB := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", "ffffffff-ffff-4fff-8fff-ffffffffffff"
	for i, list := range []string{listA, listB} {
		if _, _, err := st.add(ctx, ingest{OrgID: org, JobID: fmt.Sprintf("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb0%d", i), ProjectID: list, Rows: []row{{RowNo: 1, Phone: fmt.Sprintf("512-555-010%d", i)}}}); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := st.eraseProject(ctx, org, listA); err != nil || n != 1 {
		t.Fatalf("erase list: %d %v", n, err)
	}
	var left int
	_ = st.db.QueryRow(ctx, `SELECT count(*) FROM learning.leads`).Scan(&left)
	if left != 1 {
		t.Fatalf("the other list must stay: %d rows left", left)
	}
}

// DAT-10 review: an erasure that arrives while an import is being written must still remove that import's rows, and a list whose first row
// was read as its column titles must not leave that person's details in the kept titles.
func TestAnErasureDuringAnImportMissesNothing(t *testing.T) {
	url := os.Getenv("LEARNING_TEST_URL")
	if url == "" {
		t.Skip("set LEARNING_TEST_URL to run the database test")
	}
	ctx := context.Background()
	st, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer st.db.Close()
	if _, err = st.db.Exec(ctx, `TRUNCATE learning.leads, learning.workspaces, learning.mappings, learning.audit, learning.suppressed, learning.erased_lists`); err != nil {
		t.Fatal(err)
	}
	org := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	count := func(where string, args ...any) int {
		var n int
		if err := st.db.QueryRow(ctx, `SELECT count(*) FROM learning.leads WHERE `+where, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// While the import is between its checks and its writing, the erasure runs. It must wait for the import and then remove its rows.
	during := func(erase func() error) {
		done := make(chan error, 1)
		st.checked = func() {
			st.checked = nil
			go func() { done <- erase() }()
			// Go on only once the erasure is waiting for the import's lock; if it finished instead, it did not wait.
			for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				select {
				case err := <-done:
					done <- err
					return
				default:
				}
				var waiting int
				if err := st.db.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted`).Scan(&waiting); err != nil {
					t.Error(err)
					return
				}
				if waiting > 0 {
					return
				}
			}
			t.Error("the erasure neither waited for the import nor finished")
		}
		job := fmt.Sprintf("bbbbbbbb-bbbb-4bbb-8bbb-%012d", time.Now().UnixNano()%1e12)
		if _, _, err := st.add(ctx, ingest{OrgID: org, JobID: job, Rows: []row{{RowNo: 1, Phone: "512-555-0100"}, {RowNo: 2, Phone: "512-555-0101"}}}); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}

	during(func() error { _, err := st.eraseEverywhere(ctx, "512-555-0100", ""); return err })
	if n := count(`org_id = $1 AND phone_hash = $2`, org, st.h.forOrg(org).phone("5125550100")); n != 0 {
		t.Fatalf("a person removed everywhere while a list was imported is still kept: %d rows", n)
	}
	if n := count(`org_id = $1`, org); n != 1 {
		t.Fatalf("the other person of the list should stay: %d rows", n)
	}

	during(func() error { _, err := st.setOptOut(ctx, org, true); return err })
	if n := count(`org_id = $1`, org); n != 0 {
		t.Fatalf("a workspace that opted out while a list was imported still has %d rows", n)
	}
	if _, blocked, err := st.add(ctx, ingest{OrgID: org, JobID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", Rows: []row{{RowNo: 1, Phone: "512-555-0102"}}}); err != nil || !blocked {
		t.Fatalf("an opted-out workspace must take nothing: blocked=%v %v", blocked, err)
	}

	// A person erased in one workspace, or a deleted list, is not taken in again by a copy that arrives later (a retry).
	if _, err = st.setOptOut(ctx, org, false); err != nil {
		t.Fatal(err)
	}
	list := "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee"
	if _, err = st.erasePerson(ctx, org, "512-555-0104", ""); err != nil {
		t.Fatal(err)
	}
	if _, err = st.eraseProject(ctx, org, list); err != nil {
		t.Fatal(err)
	}
	late := []row{{RowNo: 1, Phone: "512-555-0104"}, {RowNo: 2, Phone: "512-555-0105"}}
	if n, _, err := st.add(ctx, ingest{OrgID: org, JobID: "abababab-abab-4bab-8bab-abababababab", Rows: late}); err != nil || n != 1 {
		t.Fatalf("a person erased in this workspace must not come back: stored %d %v", n, err)
	}
	if n, refused, err := st.add(ctx, ingest{OrgID: org, JobID: "acacacac-acac-4cac-8cac-acacacacacac", ProjectID: list, Rows: late}); err != nil || n != 0 || !refused {
		t.Fatalf("a deleted list must not come back: stored %d refused=%v %v", n, refused, err)
	}

	// Titles: a first row read as titles is not kept; real titles are.
	if _, err = st.setOptOut(ctx, org, false); err != nil {
		t.Fatal(err)
	}
	in := ingest{OrgID: org, JobID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd", Rows: []row{{RowNo: 1, Phone: "512-555-0103"}}}
	for _, m := range [][2]string{{"Pat Owner 5125550100", "phone"}, {"512 555 0100", "phone"}, {"pat@example.com", "email"}, {strings.Repeat("Owner ", 20), "name"}, {"Owner" + strings.Repeat("!", 60), "name"}, {"Owner 1 First Name", "first_name"}} {
		in.Mapping = append(in.Mapping, struct {
			Header string `json:"header"`
			Field  string `json:"field"`
		}{m[0], m[1]})
	}
	if _, _, err = st.add(ctx, in); err != nil {
		t.Fatal(err)
	}
	var keys []string
	rows, err := st.db.Query(ctx, `SELECT header_key FROM learning.mappings ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()
	if strings.Join(keys, ",") != "owner_1_first_name" {
		t.Fatalf("only a real column title may be kept, got %q", keys)
	}
	// Titles kept before the check are dropped when the store starts.
	if _, err = st.db.Exec(ctx, `INSERT INTO learning.mappings (header_key, field) VALUES ('pat_owner_512_555_0100', 'phone'), ('pat_example_com', 'email')`); err != nil {
		t.Fatal(err)
	}
	again, err := openStore(ctx, url, hasher{key: bytes.Repeat([]byte{9}, 32)}, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	again.db.Close()
	var left int
	_ = st.db.QueryRow(ctx, `SELECT count(*) FROM learning.mappings`).Scan(&left)
	if left != 1 {
		t.Fatalf("old titles holding a person's details must be dropped at start: %d left", left)
	}
}
