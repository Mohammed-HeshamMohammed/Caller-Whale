package crm

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A snapshot can be read a few leads at a time: the first page has the totals and the cursor, each page names the next, and together
// the pages hold every lead of the window once.
func TestASnapshotCanBeReadInPages(t *testing.T) {
	e := newEnv(t)
	e.seed()
	for i := 0; i < 7; i++ {
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"name": fmt.Sprintf("Lead %d", i)}), "applied")
	}
	status, first := e.call(alice, orgA, "GET", "/sync/snapshot?limit=3", nil)
	if status != 200 {
		t.Fatalf("first page: %d", status)
	}
	if first["leads_total"] != float64(7) || first["cursor"] == nil || len(first["leads"].([]any)) != 3 {
		t.Fatalf("first page: total %v, cursor %v, leads %d", first["leads_total"], first["cursor"], len(first["leads"].([]any)))
	}
	seen := map[string]bool{}
	for _, raw := range first["leads"].([]any) {
		seen[raw.(map[string]any)["id"].(string)] = true
	}
	token, _ := first["next"].(string)
	pages := 1
	for token != "" {
		status, page := e.call(alice, orgA, "GET", "/sync/snapshot?limit=3&after="+token, nil)
		if status != 200 {
			t.Fatalf("page %d: %d", pages+1, status)
		}
		if page["cursor"] != nil || page["leads_total"] != nil {
			t.Fatalf("a later page repeats the totals: %v", page)
		}
		for _, raw := range page["leads"].([]any) {
			id := raw.(map[string]any)["id"].(string)
			if seen[id] {
				t.Fatalf("lead %s came twice", id)
			}
			seen[id] = true
		}
		token, _ = page["next"].(string)
		pages++
	}
	if len(seen) != 7 || pages != 3 {
		t.Fatalf("%d leads over %d pages", len(seen), pages)
	}
	// Without a limit the whole window still comes in one answer, with nothing more to ask for.
	_, whole := e.call(alice, orgA, "GET", "/sync/snapshot", nil)
	if len(whole["leads"].([]any)) != 7 || whole["next"] != "" {
		t.Fatalf("whole snapshot: %d leads, next %q", len(whole["leads"].([]any)), whole["next"])
	}
	if status, _ := e.call(alice, orgA, "GET", "/sync/snapshot?limit=3&after=not-a-token", nil); status != 400 {
		t.Fatalf("a made-up page token: %d", status)
	}

	// CRM-11: a token rewritten to say nothing was taken yet does not page on past the window. With a window of 4, after the first 2
	// leads only 2 more come.
	window := snapshotLeads
	snapshotLeads = 4
	defer func() { snapshotLeads = window }()
	_, small := e.call(alice, orgA, "GET", "/sync/snapshot?limit=2", nil)
	after, err := parseSnapshotAfter(small["next"].(string))
	if err != nil {
		t.Fatal(err)
	}
	after.Taken = 0
	_, rest := e.call(alice, orgA, "GET", "/sync/snapshot?limit=3&after="+after.token(), nil)
	if got := len(rest["leads"].([]any)); got != 2 {
		t.Fatalf("a rewritten token reached past the window: %d leads after the first 2 of 4", got)
	}
}

// The person's own leads come first, then everyone else's, and a page that ends between the two carries on from the right place.
func TestASnapshotPageEndingBetweenMyLeadsAndTheRestCarriesOn(t *testing.T) {
	e := newEnv(t)
	e.seed()
	for i := 0; i < 7; i++ {
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"name": fmt.Sprintf("Lead %d", i)}), "applied")
	}
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET assignee_id = CASE WHEN name IN ('Lead 1', 'Lead 4', 'Lead 5') THEN $1::uuid END`, alice); err != nil { // the others are no one's
		t.Fatal(err)
	}
	var order []string
	token := ""
	for pages := 0; pages < 10; pages++ {
		path := "/sync/snapshot?limit=2"
		if token != "" {
			path += "&after=" + token
		}
		status, page := e.call(alice, orgA, "GET", path, nil)
		if status != 200 {
			t.Fatalf("page %d: %d", pages+1, status)
		}
		for _, raw := range page["leads"].([]any) {
			order = append(order, raw.(map[string]any)["name"].(string))
		}
		if token, _ = page["next"].(string); token == "" {
			break
		}
	}
	if len(order) != 7 {
		t.Fatalf("leads over the pages: %v", order)
	}
	mine := map[string]bool{"Lead 1": true, "Lead 4": true, "Lead 5": true}
	for i, name := range order {
		if mine[name] != (i < 3) {
			t.Fatalf("my leads are not first: %v", order)
		}
	}
	seen := map[string]bool{}
	for _, name := range order {
		if seen[name] {
			t.Fatalf("%s came twice: %v", name, order)
		}
		seen[name] = true
	}
}

// Whoever holds the leads, the pages give each of them once, and only full pages before the last: the other half is looked for when the
// person's own leads run out, in the middle of a page too.
func TestSnapshotPagesWhoeverHoldsTheLeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	for i := 0; i < 7; i++ {
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"name": fmt.Sprintf("Lead %d", i)}), "applied")
	}
	for _, held := range []int{0, 1, 3, 6, 7} {
		if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET assignee_id = CASE WHEN right(name, 1)::int < $2 THEN $1::uuid END`, alice, held); err != nil {
			t.Fatal(err)
		}
		for _, limit := range []int{1, 2, 3, 7, 8} {
			seen, sizes, token := map[string]bool{}, []int{}, ""
			for len(sizes) < 9 {
				_, page := e.call(alice, orgA, "GET", fmt.Sprintf("/sync/snapshot?limit=%d&after=%s", limit, token), nil)
				leads, _ := page["leads"].([]any)
				sizes = append(sizes, len(leads))
				for _, raw := range leads {
					lead := raw.(map[string]any)
					if (len(seen) < held) != (lead["assignee_id"] == alice) {
						t.Fatalf("%d held, pages of %d: lead %d is on the wrong side", held, limit, len(seen)+1)
					}
					seen[lead["id"].(string)] = true
				}
				if token, _ = page["next"].(string); token == "" {
					break
				}
				if len(leads) != limit {
					t.Fatalf("%d held, pages of %d: a page of %d that is not the last", held, limit, len(leads))
				}
			}
			if len(seen) != 7 {
				t.Fatalf("%d held, pages of %d: %d leads over pages of %v", held, limit, len(seen), sizes)
			}
		}
	}
}

// The change log holds every agency's changes, and row security alone cannot use the index by agency: a query that does not name the
// agency reads the others' changes too. With millions of them, opening a quiet agency's CRM took over half a minute.
func TestQueriesOnTheChangeLogNameTheAgency(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	reads := regexp.MustCompile(`FROM (crm\.)?change_log\b.*`)
	found := 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, read := range reads.FindAllString(string(source), -1) {
			found++
			if !strings.Contains(read, "org_id = cw_org()") {
				t.Errorf("%s: %s", file, read)
			}
		}
	}
	if found < 3 {
		t.Fatalf("only %d queries found", found)
	}
}

// Opening a big workspace waited more than a second for PostgreSQL to compile short queries: compiling stays off for this service.
func TestQueriesAreNotCompiled(t *testing.T) {
	e := newEnv(t)
	var jit string
	if err := e.s.st.db.QueryRow(context.Background(), `SHOW jit`).Scan(&jit); err != nil || jit != "off" {
		t.Fatalf("jit is %q: %v", jit, err)
	}
}
