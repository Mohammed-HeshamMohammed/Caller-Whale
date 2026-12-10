package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// CRM-38: a deleted list waits in the bin for 30 days, hidden with its leads; an admin puts it back with exactly the leads that went
// with it, or deletes it for good with a confirmation; after 30 days the queue deletes it for good. The owner, with the second step,
// asks to go back to one of the last 30 daily backups, and staff see that the owner asked.
func TestListBinAndARestoreTheOwnerAsksFor(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	count := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := e.admin.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	listed := func(id string) bool {
		t.Helper()
		_, raw := e.raw(alice, orgA, "GET", "/api/v1/projects", nil, nil)
		var lists []map[string]any
		if err := json.Unmarshal(raw, &lists); err != nil {
			t.Fatalf("lists: %v %s", err, raw)
		}
		for _, l := range lists {
			if l["id"] == id {
				return true
			}
		}
		return false
	}
	newList := func(name string) (string, string, string) {
		t.Helper()
		code, p := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": name})
		if code != 200 {
			t.Fatalf("new list: %d %v", code, p)
		}
		id := p["id"].(string)
		var kept, merged string
		if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, project_id, name) VALUES ($1, $2, 'Kept Lead') RETURNING id::text`, orgA, id).Scan(&kept); err != nil {
			t.Fatal(err)
		}
		if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, project_id, name, deleted_at) VALUES ($1, $2, 'Merged Before', now()) RETURNING id::text`, orgA, id).Scan(&merged); err != nil {
			t.Fatal(err)
		}
		return id, kept, merged
	}

	list, kept, merged := newList("Bin list")
	if code, _ := e.call(bob, orgA, "DELETE", "/api/v1/projects/"+list, nil); code != 403 {
		t.Fatalf("a caller deletes a list: %d", code)
	}
	code, out := e.call(alice, orgA, "DELETE", "/api/v1/projects/"+list, nil)
	if code != 200 || out["in_bin"] != true || out["deleted_leads"] != float64(1) {
		t.Fatalf("delete: %d %v", code, out)
	}
	if listed(list) {
		t.Fatal("a list in the bin is still listed")
	}
	if count(`SELECT count(*) FROM crm.leads WHERE id = $1 AND deleted_at IS NOT NULL AND binned_with = $2`, kept, list) != 1 {
		t.Fatal("the lead was not set aside")
	}
	if code, _ := e.call(bob, orgA, "GET", "/api/v1/projects/bin", nil); code != 403 {
		t.Fatalf("a caller sees the bin: %d", code)
	}
	_, bin := e.call(alice, orgA, "GET", "/api/v1/projects/bin", nil)
	lists, _ := bin["lists"].([]any)
	if len(lists) != 1 || lists[0].(map[string]any)["id"] != list || lists[0].(map[string]any)["leads"] != float64(1) || lists[0].(map[string]any)["delete_for_good_at"] == nil {
		t.Fatalf("the bin: %v", bin)
	}
	if code, _ := e.call(bob, orgB, "GET", "/api/v1/projects/bin", nil); code == 200 {
		t.Fatal("another agency sees the bin")
	}

	// Put back: the list and the lead that went with it, not the one merged away before.
	if code, _ := e.call(bob, orgA, "POST", "/api/v1/projects/"+list+"/restore", nil); code != 403 {
		t.Fatalf("a caller puts a list back: %d", code)
	}
	code, out = e.call(alice, orgA, "POST", "/api/v1/projects/"+list+"/restore", nil)
	if code != 200 || out["leads"] != float64(1) {
		t.Fatalf("restore: %d %v", code, out)
	}
	if !listed(list) || count(`SELECT count(*) FROM crm.leads WHERE id = $1 AND deleted_at IS NULL AND binned_with IS NULL`, kept) != 1 {
		t.Fatal("the list or its lead did not come back")
	}
	if count(`SELECT count(*) FROM crm.leads WHERE id = $1 AND deleted_at IS NOT NULL`, merged) != 1 {
		t.Fatal("a lead merged away before came back with the list")
	}
	if count(`SELECT count(*) FROM crm.change_log WHERE entity = 'lead' AND entity_id = $1 AND op = 'upsert'`, kept) < 1 {
		t.Fatal("devices are not told the lead is back")
	}
	if code, _ := e.call(alice, orgA, "POST", "/api/v1/projects/"+list+"/restore", nil); code != 404 {
		t.Fatalf("putting back a list that is not in the bin: %d", code)
	}

	// Deleting for good asks for a confirmation.
	e.call(alice, orgA, "DELETE", "/api/v1/projects/"+list, nil)
	if code, _ := e.call(alice, orgA, "POST", "/api/v1/projects/"+list+"/delete-forever", map[string]any{}); code != 400 {
		t.Fatalf("delete for good without confirming: %d", code)
	}
	if code, _ := e.call(alice, orgA, "POST", "/api/v1/projects/"+list+"/delete-forever", map[string]any{"confirm": true}); code != 200 {
		t.Fatalf("delete for good: %d", code)
	}
	if count(`SELECT count(*) FROM crm.projects WHERE id = $1`, list) != 0 || count(`SELECT count(*) FROM crm.leads WHERE project_id = $1`, list) != 0 ||
		count(`SELECT count(*) FROM crm.list_bin WHERE project_id = $1`, list) != 0 {
		t.Fatal("the list, its leads or its bin row remained")
	}

	// After 30 days in the bin the queue deletes it for good; a newer one waits.
	old, _, _ := newList("Old list")
	recent, _, _ := newList("Recent list")
	e.call(alice, orgA, "DELETE", "/api/v1/projects/"+old, nil)
	e.call(alice, orgA, "DELETE", "/api/v1/projects/"+recent, nil)
	if _, err := e.admin.Exec(ctx, `UPDATE crm.list_bin SET deleted_at = now() - interval '31 days' WHERE project_id = $1`, old); err != nil {
		t.Fatal(err)
	}
	if err := e.s.emptyListBin(ctx); err != nil {
		t.Fatal(err)
	}
	if count(`SELECT count(*) FROM crm.projects WHERE id = $1`, old) != 0 || count(`SELECT count(*) FROM crm.leads WHERE project_id = $1`, old) != 0 {
		t.Fatal("a list 31 days in the bin was not deleted")
	}
	if count(`SELECT count(*) FROM crm.projects WHERE id = $1 AND deleted_at IS NOT NULL`, recent) != 1 {
		t.Fatal("a list deleted today was deleted for good")
	}

	// The owner asks to go back to a day; only the owner, with the second step, within 30 days, one at a time.
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	day := func(back int) string { return time.Now().UTC().AddDate(0, 0, -back).Format("2006-01-02") }
	if code, _ := e.call(bob, orgA, "POST", "/api/v1/restores", map[string]any{"backup_date": day(2), "reason": "A bad import"}); code != 403 {
		t.Fatalf("a caller asks for a restore: %d", code)
	}
	for _, back := range []int{31, -1} {
		if code, _ := e.call(alice, orgA, "POST", "/api/v1/restores", map[string]any{"backup_date": day(back), "reason": "A bad import"}); code != 400 {
			t.Fatalf("a day %d days back: %d", back, code)
		}
	}
	code, asked := e.call(alice, orgA, "POST", "/api/v1/restores", map[string]any{"backup_date": day(2), "reason": "A bad import overwrote names"})
	if code != 201 || asked["status"] != "confirmed" {
		t.Fatalf("ask: %d %v", code, asked)
	}
	if code, _ := e.call(alice, orgA, "POST", "/api/v1/restores", map[string]any{"backup_date": day(3), "reason": "Another one"}); code != 409 {
		t.Fatalf("a second request while one waits: %d", code)
	}
	const boss = "66666666-6666-4666-8666-666666666666"
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	_, staff := e.call(boss, "", "GET", "/api/v1/platform/restores", nil)
	found := false
	for _, r := range staff["restores"].([]any) {
		m := r.(map[string]any)
		if m["id"] == asked["id"] {
			found = m["asked_by"] == "owner" && m["status"] == "confirmed"
		}
	}
	if !found {
		t.Fatalf("staff do not see the owner's request: %v", staff)
	}
}

// CRM-38 review: a list in the bin still took new leads (added in the app, through an API key bound to it, or by an import batch that
// waited for the deletion). They stayed in sight in a deleted list, did not come back with it, and went for good with it 30 days later.
func TestAListInTheBinTakesNoNewLeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	code, p := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Binned list"})
	if code != 200 {
		t.Fatalf("new list: %d %v", code, p)
	}
	list := p["id"].(string)
	const teamT = "aaaaaaaa-0000-4000-8000-000000003801"
	e.rules.mu.Lock()
	g := e.rules.grants[alice+"|"+orgA]
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: teamT, Name: "T"}}}
	e.rules.mu.Unlock()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil) // makes the team in the CRM
	code, made := e.call(alice, orgA, "POST", "/api/v1/keys", map[string]any{"name": "Site form", "scopes": []string{"leads:add"}, "team_id": teamT, "project_id": list})
	if code != 200 {
		t.Fatalf("key: %d %v", code, made)
	}
	addWithKey := func() int {
		b, _ := json.Marshal(map[string]any{"leads": []map[string]any{{"name": "Key Lead", "phone": "512-555-3801"}}})
		req := httptest.NewRequest("POST", "/api/v1/tools/leads", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+made["key"].(string))
		rec := httptest.NewRecorder()
		e.s.handler().ServeHTTP(rec, req)
		return rec.Code
	}
	if code := addWithKey(); code != 200 {
		t.Fatalf("a key adds to a live list: %d", code)
	}
	newJob := func(status string, rows string) string {
		id := newID(t)
		if _, err := e.admin.Exec(ctx, `INSERT INTO importing.jobs (id, org_id, user_id, name, filename, size, chunk_size, total_chunks, status, project_id, columns)
			VALUES ($1, $2, $3, 'Late list', 'late.csv', 100, 100, 1, $4, $5, '[]')`, id, orgA, alice, status, list); err != nil {
			t.Fatal(err)
		}
		if _, err := e.admin.Exec(ctx, `INSERT INTO importing.rows (job_id, row_no, fp, cells, name, state) VALUES ($1, 1, '\x01', '{"Row Lead"}', 'Row Lead', $2)`, id, rows); err != nil {
			t.Fatal(err)
		}
		return id
	}
	jobReason := func(id string) (status, reason string) {
		if err := e.admin.QueryRow(ctx, `SELECT status, coalesce(error, '') FROM importing.jobs WHERE id = $1`, id).Scan(&status, &reason); err != nil {
			t.Fatal(err)
		}
		return
	}
	const deletedReason = "The list was deleted while it was being imported."
	running := newJob("merging", "clean") // an import still going when the list is deleted
	if code, out := e.call(alice, orgA, "DELETE", "/api/v1/projects/"+list, nil); code != 200 || out["in_bin"] != true {
		t.Fatalf("delete: %d %v", code, out)
	}

	if out := e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Late Lead", "project_id": list}); out["status"] != "rejected" ||
		!strings.Contains(fmt.Sprint(out["message"]), "in the bin") {
		t.Fatalf("a lead was added to a list in the bin, or not told why: %v", out)
	}
	if out := e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Lost Lead", "project_id": newID(t)}); out["status"] != "rejected" ||
		!strings.Contains(fmt.Sprint(out["message"]), "does not exist") {
		t.Fatalf("a list that does not exist: %v", out)
	}
	// The import that was running is stopped, and says why.
	if status, reason := jobReason(running); status != "cancelled" || reason != deletedReason {
		t.Fatalf("the running import: %s %q", status, reason)
	}
	// A batch that was already waiting when the list went stops the import the same way, adding nothing.
	waiting := newJob("merging", "clean")
	if more := e.s.mergeSlice(ctx, waiting, 0); more {
		t.Fatal("the import kept going")
	}
	if status, reason := jobReason(waiting); status != "cancelled" || reason != deletedReason {
		t.Fatalf("the waiting import: %s %q", status, reason)
	}
	// Keeping the other team's leads adds nothing, so it is still allowed; putting them in the list is not.
	done := newJob("done", "other_team")
	if code, out := e.call(alice, orgA, "POST", "/api/v1/imports/"+done+"/other-team", map[string]any{"action": "both"}); code != 409 {
		t.Fatalf("other team's leads into a list in the bin: %d %v", code, out)
	}
	if code, out := e.call(alice, orgA, "POST", "/api/v1/imports/"+done+"/other-team", map[string]any{"action": "keep_theirs"}); code != 200 {
		t.Fatalf("keeping the other team's leads: %d %v", code, out)
	}
	if code := addWithKey(); code != 409 {
		t.Fatalf("a key bound to a list in the bin: %d", code)
	}
	var live int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.leads WHERE project_id = $1 AND deleted_at IS NULL`, list).Scan(&live); err != nil || live != 0 {
		t.Fatalf("live leads in a list in the bin: %d %v", live, err)
	}

	// Put back, it takes leads again, and the lead that went with it is back.
	if code, out := e.call(alice, orgA, "POST", "/api/v1/projects/"+list+"/restore", nil); code != 200 || out["leads"] != float64(1) {
		t.Fatalf("restore: %d %v", code, out)
	}
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": newID(t), "name": "Back Lead", "project_id": list}), "applied")
	if code := addWithKey(); code != 200 {
		t.Fatalf("a key after the list came back: %d", code)
	}
}
