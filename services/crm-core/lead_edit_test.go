package crm

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

// A lead's own details and its property's address are corrected on its page: by who may edit it, kept in its history, never over somebody
// else's change, and with a new number the lead can be called again.
func TestALeadsDetailsAreCorrected(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	e.call(alice, orgA, "GET", "/sync/snapshot", nil)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.admin.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	place := func(lead string) (out [7]string, supplied bool) {
		t.Helper()
		if err := e.admin.QueryRow(ctx, `SELECT p.address, p.unit, p.city, p.region, p.postal_code, p.country, p.id::text, p.location_source = 'supplied'
			FROM crm.leads l JOIN crm.properties p ON p.id = l.property_id WHERE l.id = $1`, lead).Scan(&out[0], &out[1], &out[2], &out[3], &out[4], &out[5], &out[6], &supplied); err != nil {
			t.Fatal(err)
		}
		return out, supplied
	}
	edit := func(user, lead string, changes, base map[string]any) map[string]any {
		t.Helper()
		return e.op(user, orgA, "lead.update", map[string]any{"id": lead, "changes": changes, "base": base})
	}

	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Oak", "phone": "(512) 555-0301", "address": "12 Oak St", "city": "Austin", "region": "TX", "zip": "78701",
		"country": "US", "latitude": 30.27, "longitude": -97.74, "assignee_id": bob}), "applied")
	exec(`UPDATE crm.leads SET verdict = 'Wrong number', show_number = true WHERE id = $1`, lead)

	// The unit is no other place: the pin stays. Another street is: the pin somebody gave was the old one's.
	e.want(edit(bob, lead, map[string]any{"unit": "4B"}, map[string]any{"unit": ""}), "applied")
	if at, pinned := place(lead); at[1] != "4B" || !pinned {
		t.Fatalf("the unit: %v, pin kept %v", at, pinned)
	}
	first, _ := place(lead)
	e.want(edit(bob, lead, map[string]any{"name": "Pat Oakes", "phone": "(512) 555-0302", "address": " 14 Oak St ", "postal_code": "78702"},
		map[string]any{"name": "Pat Oak", "phone": "(512) 555-0301", "address": "12 Oak St", "postal_code": "78701"}), "applied")
	at, pinned := place(lead)
	if at != [7]string{"14 Oak St", "4B", "Austin", "TX", "78702", "US", first[6]} || pinned {
		t.Fatalf("the address: %v, pin kept %v", at, pinned)
	}
	var name, phone, verdict string
	if err := e.admin.QueryRow(ctx, `SELECT name, phone, verdict FROM crm.leads WHERE id = $1`, lead).Scan(&name, &phone, &verdict); err != nil {
		t.Fatal(err)
	}
	if name != "Pat Oakes" || phone != "(512) 555-0302" || verdict != "Unverified" {
		t.Fatalf("the lead: %q %q %q", name, phone, verdict)
	}
	_, told := e.call(alice, orgA, "GET", "/api/v1/leads/"+lead+"/history", nil)
	changed := []any{}
	for _, item := range told["events"].([]any) {
		if named := item.(map[string]any)["changed"].([]any); slices.Contains(named, any("phone")) {
			changed = named
		}
	}
	if !slices.Contains(changed, any("address")) || !slices.Contains(changed, any("name")) {
		t.Fatalf("the history names what was changed: %v", told["events"])
	}

	// Not over a change made meanwhile, not without a name or an address, and not by someone the lead is not given to.
	out := e.want(edit(alice, lead, map[string]any{"city": "Dallas", "address": "1 Elm St"}, map[string]any{"city": "Austin", "address": "12 Oak St"}), "conflict")
	if fields := out["fields"].(map[string]any); len(fields) != 1 || fields["address"].(map[string]any)["server"] != "14 Oak St" {
		t.Fatalf("the conflict: %v", fields)
	}
	for _, changes := range []map[string]any{{"name": "  "}, {"address": ""}, {"phone": "555"}, {"city": 7}, {"email": "nobody"}, {"latitude": 3.0}} {
		e.want(edit(alice, lead, changes, nil), "rejected")
	}
	mine := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": mine, "name": "Sam Elm", "phone": "5125550303"}), "applied")
	e.want(edit(bob, mine, map[string]any{"address": "1 Elm St"}, nil), "rejected")
	if now, _ := place(lead); now != at {
		t.Fatalf("a refused change changed something: %v", now)
	}

	// A lead without a property gets one.
	exec(`UPDATE crm.leads SET property_id = NULL WHERE id = $1`, mine)
	e.want(edit(alice, mine, map[string]any{"address": "1 Elm St", "city": "Austin"}, map[string]any{"address": "", "city": ""}), "applied")
	if now, _ := place(mine); now[0] != "1 Elm St" || now[2] != "Austin" {
		t.Fatalf("a first address: %v", now)
	}

	// Two people at one property: one address, corrected for both by someone who may change both, and the other's device hears of it.
	exec(`UPDATE crm.leads SET property_id = $2 WHERE id = $1`, mine, at[6])
	e.want(edit(bob, lead, map[string]any{"address": "16 Oak St"}, nil), "rejected")
	var seq int64
	if err := e.admin.QueryRow(ctx, `SELECT coalesce(max(seq), 0) FROM crm.change_log`).Scan(&seq); err != nil {
		t.Fatal(err)
	}
	e.want(edit(alice, lead, map[string]any{"address": "16 Oak St"}, map[string]any{"address": "14 Oak St"}), "applied")
	var heard int
	if err := e.admin.QueryRow(ctx, `SELECT count(DISTINCT lead_id) FROM crm.change_log WHERE seq > $1 AND lead_id IN ($2, $3)`, seq, lead, mine).Scan(&heard); err != nil {
		t.Fatal(err)
	}
	if now, _ := place(mine); now[0] != "16 Oak St" || heard != 2 {
		t.Fatalf("both leads: %v, %d heard", now, heard)
	}
}

// Someone who sees a lead's number masked corrects the rest of it, never the number, and never by writing the mask over it.
func TestAMaskedNumberStaysWhatItIs(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	e.call(alice, orgA, "GET", "/sync/snapshot", nil)
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "(512) 555-0304", "phone": "(512) 555-0304", "address": "12 Oak St", "assignee_id": bob}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET show_number = false WHERE id = $1`, lead); err != nil {
		t.Fatal(err)
	}
	e.rules.mu.Lock()
	g := e.rules.grants[bob+"|"+orgA]
	g.Roles = []string{"caller"}
	e.rules.grants[bob+"|"+orgA] = g
	e.rules.mu.Unlock()
	_, seen := e.call(bob, orgA, "GET", "/sync/snapshot", nil)
	shown, _ := seen["leads"].([]any)[0].(map[string]any)["name"].(string)
	if shown == "" || shown == "(512) 555-0304" {
		t.Fatalf("the name is the number, so it is masked: %q", shown)
	}
	e.want(e.op(bob, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"phone": "5125550399"}}), "rejected")
	e.want(e.op(bob, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"name": shown, "address": "14 Oak St"}, "base": map[string]any{"name": shown, "address": "12 Oak St"}}), "applied")
	var name, phone string
	read := func() {
		t.Helper()
		if err := e.admin.QueryRow(ctx, `SELECT name, phone FROM crm.leads WHERE id = $1`, lead).Scan(&name, &phone); err != nil {
			t.Fatal(err)
		}
	}
	if read(); name != "(512) 555-0304" || phone != "(512) 555-0304" {
		t.Fatalf("the mask was written over them: %q %q", name, phone)
	}
	e.want(e.op(bob, orgA, "lead.update", map[string]any{"id": lead, "changes": map[string]any{"name": "Pat Oak"}, "base": map[string]any{"name": shown}}), "applied")
	if read(); name != "Pat Oak" || phone != "(512) 555-0304" {
		t.Fatalf("the name found out on the call: %q %q", name, phone)
	}
}

// The Calls queue of a big workspace: the callbacks that are due are asked for by themselves, each lead comes with its calls, and the Overview
// offers whoever that queue starts with. A number typed any way finds its lead.
func TestTheQueueStartsWithWhoIsDue(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	e.call(alice, orgA, "GET", "/sync/snapshot", nil)
	ids := map[string]string{}
	for _, l := range []struct {
		name, phone, verdict string
		due                  any
	}{
		{"Later", "5125550401", "Unverified", "2 days"},
		{"Wrong", "5125550402", "Wrong number", "-3 days"},
		{"No phone", "", "Unverified", "-3 days"},
		{"Called", "+1 512 555 0404", "Unverified", nil},
		{"New", "(512) 555-0405", "Unverified", nil},
		{"Due", "5125550406", "Unverified", "-1 hour"},
	} {
		ids[l.name] = newID(t)
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (id, org_id, name, phone, verdict, assignee_id, next_action_at) VALUES ($1, $2, $3, $4, $5, $6, now() + $7::text::interval)`,
			ids[l.name], orgA, l.name, l.phone, l.verdict, alice, l.due); err != nil {
			t.Fatal(err)
		}
	}
	e.want(e.op(alice, orgA, "call.record", map[string]any{"lead_id": ids["Called"], "outcome": "Voicemail"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET next_action_at = NULL, updated_at = now() + interval '1 minute' WHERE id = $1`, ids["Called"]); err != nil {
		t.Fatal(err)
	}
	_, mine := e.call(alice, orgA, "GET", "/api/v1/overview/mine", nil)
	if waiting := mine["needs"].(map[string]any)["callbacks"].([]any); slices.Contains(waiting, any(ids["Wrong"])) || !slices.Contains(waiting, any(ids["Due"])) {
		t.Fatalf("a callback to a wrong number is nothing to do today: %v of %v", waiting, ids)
	}
	next := func() string {
		t.Helper()
		status, out := e.call(alice, orgA, "GET", "/api/v1/overview/mine", nil)
		if status != http.StatusOK {
			t.Fatalf("overview: %d %v", status, out)
		}
		id, _ := out["next_lead"].(string)
		return id
	}
	for _, name := range []string{"Due", "New", "Called", "Later"} {
		if got := next(); got != ids[name] {
			t.Fatalf("the next lead is %s, not %s of %v", name, got, ids)
		}
		if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET stage = 'Closed' WHERE id = $1`, ids[name]); err != nil {
			t.Fatal(err)
		}
	}
	if got := next(); got != "" {
		t.Fatalf("nobody can be called: %s", got)
	}
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET stage = 'New' WHERE org_id = $1`, orgA); err != nil {
		t.Fatal(err)
	}

	found := func(query string) (names []string, calls int) {
		t.Helper()
		status, out := e.call(alice, orgA, "GET", "/api/v1/leads/search?"+query, nil)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %v", query, status, out)
		}
		for _, l := range out["leads"].([]any) {
			names = append(names, l.(map[string]any)["name"].(string))
		}
		slices.Sort(names)
		held, _ := out["calls"].([]any)
		return names, len(held)
	}
	if names, _ := found("callable=1&due=1"); slices.Contains(names, "Later") || slices.Contains(names, "New") || !slices.Contains(names, "Due") {
		t.Fatalf("due: %v", names)
	}
	if names, calls := found("callable=1"); !slices.Contains(names, "Called") || calls != 1 {
		t.Fatalf("callable: %v with %d calls", names, calls)
	}
	for _, typed := range []string{"(512) 555-0404", "+1 (512) 555-0404", "512.555.0404", "15125550404"} {
		if names, _ := found("q=" + url.QueryEscape(typed)); !slices.Equal(names, []string{"Called"}) {
			t.Fatalf("%s: %v", typed, names)
		}
	}
	if names, _ := found("q=" + url.QueryEscape("+1 512 555 0405")); !slices.Equal(names, []string{"New"}) {
		t.Fatalf("a number kept without its country: %v", names)
	}
}
