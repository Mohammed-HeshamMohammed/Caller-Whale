package crm

import (
	"context"
	"testing"
)

// DAT-11: the Skip Tracing service reads a whole list in pages, as the person who asked: only someone who may check lists, only the
// leads they see, with whole numbers also for someone who sees them masked (the checker shows them none).
func TestTheCheckerReadsAWholeListAsThePerson(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	const dana, erin = "44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555"
	const teamT, list = "aaaaaaaa-0000-4000-8000-000000000111", "bbbbbbbb-0000-4000-8000-000000000111"
	e.rules.grants[dana+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"import", "review", "admin"}, Roles: []string{"admin"}}
	e.call(alice, orgA, "GET", "/api/v1/projects", nil)
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.projects (id, org_id, name) VALUES ($1, $2, 'Big list')`, list, orgA); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		id := newID(t)
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": id, "name": "Lead", "phone": "(512) 555-020" + string(rune('0'+i))}), "applied")
		if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET project_id = $2 WHERE id = $1`, id, list); err != nil {
			t.Fatal(err)
		}
		// An older call, and a later one to another number: only the calls to the lead's own number count.
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, phone, outcome, meaning, occurred_at)
			SELECT org_id, id, phone, 'Bad number', 'wrong_number', now() - interval '1 day' FROM crm.leads WHERE id = $1
			UNION ALL SELECT org_id, id, '(512) 555-0999', 'Talked', 'reached', now() FROM crm.leads WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	path := "/internal/v1/projects/" + list + "/check-leads"
	seen, after, pages := map[string]bool{}, "", 0
	for {
		status, out := e.call(dana, orgA, "GET", path+"?limit=2&after="+after, nil)
		if status != 200 {
			t.Fatalf("%d %v", status, out)
		}
		if total, ok := out["total"]; ok != (after == "") || (ok && total != float64(5)) {
			t.Fatalf("total %v on the page after %q", total, after)
		}
		for _, l := range out["leads"].([]any) {
			lead := l.(map[string]any)
			seen[lead["id"].(string)] = true
			if call, _ := lead["last_call"].(map[string]any); call["meaning"] != "wrong_number" || len(call["on"].(string)) != len("2026-12-15") || lead["phone"] == "" {
				t.Fatalf("%v", lead)
			}
		}
		pages++
		if after = out["next"].(string); after == "" {
			break
		}
	}
	if len(seen) != 5 || pages != 3 {
		t.Fatalf("%d leads in %d pages", len(seen), pages)
	}
	// Without the right to check lists, or from another agency, there is nothing to read.
	if status, _ := e.call(bob, orgA, "GET", path, nil); status != 403 {
		t.Fatalf("an agent read a list: %d", status)
	}
	if status, out := e.call(carol, orgB, "GET", path, nil); status != 200 || len(out["leads"].([]any)) != 0 {
		t.Fatalf("another agency read the list: %d %v", status, out)
	}
	// A data researcher sees masked numbers, and can still have the list checked.
	e.rules.grants[erin+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"organization"}, TeamIDs: []string{teamT}, Capabilities: []string{"edit", "import", "review"}, Roles: []string{"researcher"}}
	status, out := e.call(erin, orgA, "GET", path, nil)
	if status != 200 || len(out["leads"].([]any)) != 5 {
		t.Fatalf("a researcher's check: %d %v", status, out)
	}
	for _, l := range out["leads"].([]any) {
		if phone := l.(map[string]any)["phone"].(string); maskPhone(phone) == phone || len(phone) < 10 {
			t.Fatalf("the checker got a masked number: %q", phone)
		}
	}
	if _, snap := e.call(erin, orgA, "GET", "/sync/snapshot", nil); snap["leads"].([]any)[0].(map[string]any)["phone"].(string)[:len("•")] != "•" {
		t.Fatalf("the researcher's own page shows whole numbers: %v", snap["leads"].([]any)[0])
	}
}
