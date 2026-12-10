package crm

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// CRM-37: the owner asks for the whole workspace with their second step; the dialer sends its calls and texts; the queue builds one
// zip with every table as CSV and JSON lines, the files on leads and the calls; nothing of another agency and no secrets are in it;
// the download is recorded, kept 7 days and then removed. When the dialer does not answer in time the zip is made without it.
func TestWholeWorkspaceDownload(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	dialerToken := strings.Repeat("d", 40)
	e.s.cfg.dialerToken = dialerToken
	var mu sync.Mutex
	var notices []map[string]any
	e.s.noticer = func(_ context.Context, n map[string]any) error {
		mu.Lock()
		defer mu.Unlock()
		notices = append(notices, n)
		return nil
	}

	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.orgs (id, name) VALUES ($1, 'A'), ($2, 'B') ON CONFLICT DO NOTHING`, orgA, orgB); err != nil {
		t.Fatal(err)
	}
	const lead, other, file = "aaaaaaaa-0000-4000-8000-000000003701", "bbbbbbbb-0000-4000-8000-000000003702", "aaaaaaaa-0000-4000-8000-000000003703"
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (id, org_id, name, phone) VALUES ($1, $3, '=HYPERLINK("x")', '512-555-3701'),
		($2, $4, 'Other Agency Lead', '512-555-3702')`, lead, other, orgA, orgB); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_files (id, org_id, lead_id, name, mime, size, uploaded_by, body)
		VALUES ($1, $2, $3, 'contract/../signed.pdf', 'application/pdf', 9, $4, '%PDF-body')`, file, orgA, lead, alice); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.api_keys (org_id, name, key_hash, scopes, created_by) VALUES ($1, 'Zapier', 'hash-that-must-not-leave', '{leads:add}', $2)`,
		orgA, alice); err != nil {
		t.Fatal(err)
	}

	// Only the owner asks, and only with the second step.
	if code, _ := e.call(bob, orgA, "POST", "/api/v1/workspace-exports", nil); code != 403 {
		t.Fatalf("a caller asks: %d", code)
	}
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/workspace-exports", nil)
	req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"], m["name"], m["mfa"] = alice, "Alice", false }))
	req.Header.Set("x-callerwhale-org", orgA)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("the owner without the second step: %d", res.StatusCode)
	}
	code, asked := e.call(alice, orgA, "POST", "/api/v1/workspace-exports", nil)
	if code != 201 {
		t.Fatalf("ask: %d %v", code, asked)
	}
	id := asked["export"].(map[string]any)["id"].(string)
	if code, again := e.call(alice, orgA, "POST", "/api/v1/workspace-exports", nil); code != 200 || again["already_asked"] != true {
		t.Fatalf("asking twice: %d %v", code, again)
	}

	// The dialer finds it and sends its calls, one table at a time.
	dialer := func(method, path string, body []byte) (int, map[string]any) {
		code, raw := e.raw(alice, "", method, path, body, http.Header{"Authorization": {"Bearer " + dialerToken}})
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return code, out
	}
	if code, _ := e.call(alice, "", "GET", "/internal/v1/dialer/workspace-exports", nil); code != 401 {
		t.Fatalf("a person reads the dialer's list: %d", code)
	}
	code, waiting := dialer("GET", "/internal/v1/dialer/workspace-exports", nil)
	if list, _ := waiting["exports"].([]any); code != 200 || len(list) != 1 || list[0].(map[string]any)["org_id"] != orgA {
		t.Fatalf("the dialer's list: %d %v", code, waiting)
	}
	var calls bytes.Buffer
	gz := gzip.NewWriter(&calls)
	io.WriteString(gz, `["id","to_number","note"]`+"\n"+`{"id":"c1","to_number":"+15125553701","note":"=cmd"}`+"\n")
	gz.Close()
	if code, out := dialer("PUT", "/internal/v1/dialer/workspace-exports/"+id+"/tables/calls", calls.Bytes()); code != 200 {
		t.Fatalf("send calls: %d %v", code, out)
	}
	if code, _ := dialer("PUT", "/internal/v1/dialer/workspace-exports/"+id+"/tables/Calls;drop", calls.Bytes()); code != 400 {
		t.Fatalf("an odd table name: %d", code)
	}
	if code, out := dialer("POST", "/internal/v1/dialer/workspace-exports/"+id+"/done", nil); code != 200 {
		t.Fatalf("done: %d %v", code, out)
	}

	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	_, listed := e.call(alice, orgA, "GET", "/api/v1/workspace-exports", nil)
	got := listed["exports"].([]any)[0].(map[string]any)
	tables, _ := got["tables"].(map[string]any)
	if got["status"] != "ready" || got["calls_and_texts"] != "included" || tables["dialer/calls"] != float64(1) || tables["files"] != float64(1) {
		t.Fatalf("after the build: %v", got)
	}
	mu.Lock()
	if len(notices) != 1 || notices[0]["kind"] != "workspace.download_ready" || notices[0]["user_ids"].([]string)[0] != alice {
		t.Fatalf("notices: %v", notices)
	}
	mu.Unlock()

	if code, _ := e.raw(bob, orgA, "GET", "/api/v1/workspace-exports/"+id+"/download", nil, nil); code != 403 {
		t.Fatalf("a caller downloads: %d", code)
	}
	code, body := e.raw(alice, orgA, "GET", "/api/v1/workspace-exports/"+id+"/download", nil, nil)
	if code != 200 {
		t.Fatalf("download: %d %s", code, body)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r)
		r.Close()
		files[f.Name] = string(b)
	}
	for _, name := range []string{"README.txt", "crm/leads.csv", "crm/leads.jsonl", "crm/lead_files.csv", "crm/api_keys.csv", "dialer/calls.csv", "dialer/calls.jsonl"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("%s is missing; the zip has %d files", name, len(files))
		}
	}
	if !strings.Contains(files["crm/leads.csv"], `'=HYPERLINK(""x"")`) || !strings.Contains(files["crm/leads.jsonl"], `=HYPERLINK(\"x\")`) {
		t.Fatalf("leads: %s", files["crm/leads.csv"])
	}
	all := strings.Join(func() []string {
		var v []string
		for _, s := range files {
			v = append(v, s)
		}
		return v
	}(), "\n")
	if strings.Contains(all, "Other Agency Lead") || strings.Contains(all, "hash-that-must-not-leave") || strings.Contains(all, "workspace_export") {
		t.Fatal("another agency's lead, a secret or the downloads themselves are in the zip")
	}
	if header := strings.SplitN(files["crm/lead_files.csv"], "\n", 2)[0]; strings.Contains(header, "body") {
		t.Fatalf("the file bytes are a column: %s", header)
	}
	if files["files/"+lead+"/"+file+"-contract_.._signed.pdf"] != "%PDF-body" {
		t.Fatalf("the file on the lead: %v", func() []string {
			var v []string
			for k := range files {
				if strings.HasPrefix(k, "files/") {
					v = append(v, k)
				}
			}
			return v
		}())
	}
	if !strings.Contains(files["dialer/calls.csv"], "'=cmd") {
		t.Fatalf("calls: %s", files["dialer/calls.csv"])
	}

	// Recorded; after 7 days the bytes go and the record stays.
	_, listed = e.call(alice, orgA, "GET", "/api/v1/workspace-exports", nil)
	if got := listed["exports"].([]any)[0].(map[string]any); got["downloads"] != float64(1) {
		t.Fatalf("the download was not recorded: %v", got)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET expires_at = now() - interval '1 second' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.raw(alice, orgA, "GET", "/api/v1/workspace-exports/"+id+"/download", nil, nil); code != 404 {
		t.Fatalf("an expired download: %d", code)
	}
	var left int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.workspace_export_chunks WHERE export_id = $1`, id).Scan(&left); err != nil || left != 0 {
		t.Fatalf("pieces left after expiry: %d %v", left, err)
	}

	// The dialer never answers: after the wait the zip is made without its calls, and says so.
	code, asked = e.call(alice, orgA, "POST", "/api/v1/workspace-exports", nil)
	if code != 201 {
		t.Fatalf("ask again: %d %v", code, asked)
	}
	second := asked["export"].(map[string]any)["id"].(string)
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	find := func(id string) map[string]any {
		_, listed := e.call(alice, orgA, "GET", "/api/v1/workspace-exports", nil)
		for _, x := range listed["exports"].([]any) {
			if x.(map[string]any)["id"] == id {
				return x.(map[string]any)
			}
		}
		t.Fatalf("%s is not listed: %v", id, listed)
		return nil
	}
	if find(second)["status"] != "waiting" {
		t.Fatal("built before the dialer had its turn")
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET asked_at = now() - interval '31 minutes' WHERE id = $1`, second); err != nil {
		t.Fatal(err)
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if got := find(second); got["status"] != "ready" || got["calls_and_texts"] != "missing" {
		t.Fatalf("without the dialer: %v", got)
	}
	_, body = e.raw(alice, orgA, "GET", "/api/v1/workspace-exports/"+second+"/download", nil, nil)
	if zr, err = zip.NewReader(bytes.NewReader(body), int64(len(body))); err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "dialer/") {
			t.Fatalf("calls in a zip made without the dialer: %s", f.Name)
		}
	}
}

// CRM-37 review: a person deleted on request stayed in the whole workspace downloads made before, for up to 7 days; a build cut off
// by the run's time used up a try; and a build whose request had been started again could still finish it with what it read before.
func TestADeletionTakesBackWorkspaceDownloads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	dialerToken := strings.Repeat("d", 40)
	e.s.cfg.dialerToken = dialerToken
	e.s.noticer = func(context.Context, map[string]any) error { return nil }
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.orgs (id, name) VALUES ($1, 'A'), ($2, 'B') ON CONFLICT DO NOTHING`, orgA, orgB); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (id, org_id, name, phone) VALUES ('aaaaaaaa-0000-4000-8000-000000003711', $1, 'Pat Gone', '512-555-3711')`, orgA); err != nil {
		t.Fatal(err)
	}
	dialer := func(method, path string, body []byte) int {
		code, _ := e.raw(alice, "", method, path, body, http.Header{"Authorization": {"Bearer " + dialerToken}})
		return code
	}
	number := "+15125553711" // the dialer's calls; after its own deletion it has only someone else's
	sendCalls := func(id string) {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		io.WriteString(gz, `["id","to_number"]`+"\n"+`{"id":"c1","to_number":"`+number+`"}`+"\n")
		gz.Close()
		if code := dialer("PUT", "/internal/v1/dialer/workspace-exports/"+id+"/tables/calls", b.Bytes()); code != 200 {
			t.Fatalf("send calls: %d", code)
		}
		if code := dialer("POST", "/internal/v1/dialer/workspace-exports/"+id+"/done", nil); code != 200 {
			t.Fatalf("done: %d", code)
		}
	}
	ask := func() string {
		code, asked := e.call(alice, orgA, "POST", "/api/v1/workspace-exports", nil)
		if code != 201 {
			t.Fatalf("ask: %d %v", code, asked)
		}
		return asked["export"].(map[string]any)["id"].(string)
	}
	type state struct {
		status, dialer, err string
		attempts, chunks    int
	}
	stateOf := func(id string) state {
		var s state
		if err := e.admin.QueryRow(ctx, `SELECT status, dialer, error, attempts, (SELECT count(*) FROM crm.workspace_export_chunks WHERE export_id = x.id)
			FROM crm.workspace_exports x WHERE id = $1`, id).Scan(&s.status, &s.dialer, &s.err, &s.attempts, &s.chunks); err != nil {
			t.Fatal(err)
		}
		return s
	}
	zipFiles := func(id string) map[string]string {
		code, body := e.raw(alice, orgA, "GET", "/api/v1/workspace-exports/"+id+"/download", nil, nil)
		if code != 200 {
			t.Fatalf("download %s: %d", id, code)
		}
		zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, f := range zr.File {
			r, _ := f.Open()
			b, _ := io.ReadAll(r)
			r.Close()
			files[f.Name] = string(b)
		}
		return files
	}
	// The person's leads and calls: the block on their number and the deletion's own record stay, so they are not contacted again.
	names := func(id string, person ...string) bool {
		for name, text := range zipFiles(id) {
			if strings.HasPrefix(name, "crm/leads.") || strings.HasPrefix(name, "dialer/") {
				for _, p := range person {
					if strings.Contains(text, p) {
						return true
					}
				}
			}
		}
		return false
	}

	// One ready download with the person in it, and another request the dialer has already answered, now being built.
	ready := ask()
	sendCalls(ready)
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if !names(ready, "Pat Gone") || !names(ready, "+15125553711") {
		t.Fatal("the person is not in the first download")
	}
	next := ask()
	sendCalls(next)
	var old workspaceJob
	if err := e.admin.QueryRow(ctx, `UPDATE crm.workspace_exports SET status = 'building', building_since = now() - interval '1 minute', attempts = 1,
			build_id = gen_random_uuid()
		WHERE id = $1 RETURNING id::text, org_id::text, asked_by::text, asked_label, dialer, asked_at, build_id::text`, next).
		Scan(&old.id, &old.org, &old.askedBy, &old.askedLabel, &old.dialer, &old.askedAt, &old.build); err != nil {
		t.Fatal(err)
	}

	// The person's data is deleted on request.
	deleteOnRequest := func(phone string) {
		t.Helper()
		code, del := e.call(alice, orgA, "POST", "/api/v1/data-requests", map[string]any{"kind": "delete", "phone": phone, "received_on": "2026-12-10"})
		if code != 201 {
			t.Fatalf("a delete request: %d %v", code, del)
		}
		if code, out := e.call(alice, orgA, "POST", "/api/v1/data-requests/"+del["id"].(string)+"/delete", map[string]any{"confirm": true}); code != 200 {
			t.Fatalf("carrying it out: %d %v", code, out)
		}
	}
	deleteOnRequest("512-555-3711")
	if got := stateOf(ready); got.status != "expired" || got.chunks != 0 || !strings.Contains(got.err, "deleted on request") {
		t.Fatalf("the ready download after the deletion: %+v", got)
	}
	if code, _ := e.raw(alice, orgA, "GET", "/api/v1/workspace-exports/"+ready+"/download", nil, nil); code != 404 {
		t.Fatalf("the taken-back download still downloads: %d", code)
	}
	if got := stateOf(next); got.status != "waiting" || got.dialer != "waiting" || got.chunks != 0 || got.attempts != 0 {
		t.Fatalf("the download being built after the deletion: %+v", got)
	}

	// Until the dialer has carried out its part of the deletion it is not asked for its tables, and they are refused.
	if _, listed := func() (int, map[string]any) {
		code, raw := e.raw(alice, "", "GET", "/internal/v1/dialer/workspace-exports", nil, http.Header{"Authorization": {"Bearer " + dialerToken}})
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		return code, out
	}(); len(listed["exports"].([]any)) != 0 {
		t.Fatalf("the dialer is asked before its own deletion: %v", listed)
	}
	if code := dialer("PUT", "/internal/v1/dialer/workspace-exports/"+next+"/tables/calls", []byte("x")); code != 409 {
		t.Fatalf("a table before the dialer's own deletion: %d", code)
	}
	if code := dialer("POST", "/internal/v1/dialer/workspace-exports/"+next+"/done", nil); code != 409 {
		t.Fatalf("done before the dialer's own deletion: %d", code)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.dialer_erasures WHERE org_id = $1`, orgA); err != nil { // the dialer has done its part
		t.Fatal(err)
	}
	number = "+15125550199"
	if code := dialer("POST", "/internal/v1/dialer/workspace-exports/"+next+"/done", nil); code != 409 {
		t.Fatalf("done without sending its tables again: %d", code)
	}

	// The build that was running before the deletion finishes late, while the request is being built again: it keeps nothing.
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET status = 'building', build_id = gen_random_uuid() WHERE id = $1`, next); err != nil {
		t.Fatal(err)
	}
	if err := e.s.buildWorkspace(ctx, old); err == nil {
		t.Fatal("an old build finished a request that had started again")
	}
	if got := stateOf(next); got.status != "building" || got.chunks != 0 {
		t.Fatalf("after the old build: %+v", got)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET status = 'waiting', build_id = NULL WHERE id = $1`, next); err != nil {
		t.Fatal(err)
	}

	// The dialer sends again; the new build has no trace of the person.
	sendCalls(next)
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if got := stateOf(next); got.status != "ready" {
		t.Fatalf("rebuilt: %+v", got)
	}
	if names(next, "Pat Gone", "555-3711", "5553711") {
		t.Fatal("the rebuilt download still names the person")
	}

	// A deletion carried out while a build is under way: the build read the person and is thrown away, not counted as a try.
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (id, org_id, name, phone) VALUES ('aaaaaaaa-0000-4000-8000-000000003712', $1, 'Sam Mid Build', '512-555-3712')`, orgA); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET status = 'expired' WHERE id = $1`, next); err != nil {
		t.Fatal(err)
	}
	during := ask()
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET dialer = 'off' WHERE id = $1`, during); err != nil {
		t.Fatal(err)
	}
	// The request is as if asked for while the deletion was carried out, after it took back the downloads: it is still this
	// build's, so only the count of deletions tells the build that what it read is out of date.
	e.s.workspaceBuilt = func() {
		e.s.workspaceBuilt = nil
		var build string
		if err := e.admin.QueryRow(ctx, `SELECT build_id::text FROM crm.workspace_exports WHERE id = $1`, during).Scan(&build); err != nil {
			t.Fatal(err)
		}
		deleteOnRequest("512-555-3712")
		if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET status = 'building', build_id = $2, attempts = 1 WHERE id = $1`, during, build); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if got := stateOf(during); got.status != "waiting" || got.chunks != 0 || got.attempts != 0 {
		t.Fatalf("a build that overlapped a deletion: %+v", got)
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if names(during, "Sam Mid Build", "555-3712", "5553712") {
		t.Fatal("the build after the deletion still names the person")
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.workspace_exports SET status = 'expired' WHERE id = $1`, during); err != nil {
		t.Fatal(err)
	}

	// One build a run: two agencies waiting take two runs.
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.workspace_exports (org_id, asked_by, dialer) VALUES ($1, $3, 'off'), ($2, $4, 'off')`, orgA, orgB, alice, bob); err != nil {
		t.Fatal(err)
	}
	built := func() int {
		var n int
		if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.workspace_exports WHERE status = 'ready'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if n := built(); n != 1 {
		t.Fatalf("one run built %d downloads", n)
	}
	if err := e.s.buildWorkspaceExports(ctx); err != nil {
		t.Fatal(err)
	}
	if n := built(); n != 2 {
		t.Fatalf("two runs built %d downloads", n)
	}
}
