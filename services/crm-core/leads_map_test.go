package crm

import (
	"context"
	"fmt"
	"testing"
)

// The map shows every lead the person sees, not only those their device holds: grouped as the app itself groups them (the same places are in
// apps/crm/tests/leads-map.test.mjs), found by the same search as the list, and with nothing the person may not see.
func TestLeadsMap(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	e.call(alice, orgA, "GET", "/api/v1/admin/teams", nil) // the agency's first request sets it up here
	for _, sql := range []string{`DELETE FROM crm.tasks WHERE org_id = $1`, `DELETE FROM crm.leads WHERE org_id = $1`} {
		if _, err := e.admin.Exec(ctx, sql, orgA); err != nil {
			t.Fatal(err)
		}
	}
	add := func(name, stage, source string, lat, lng, owner any) string {
		t.Helper()
		id := newID(t)
		if _, err := e.admin.Exec(ctx, `WITH p AS (INSERT INTO crm.properties (org_id, address, city, region, postal_code, latitude, longitude, location_source, details)
				VALUES ($1, '12 Oak St', 'Austin', 'TX', '78701', $5, $6, $7, '{"beds": 3, "owner_phone": "+15125550000"}') RETURNING id)
			INSERT INTO crm.leads (id, org_id, property_id, name, stage, phone, email, value_amount, assignee_id) SELECT $2, $1, p.id, $3, $4, '+15125550101', 'x@example.com', 250000, $8 FROM p`,
			orgA, id, name, stage, lat, lng, source, owner); err != nil {
			t.Fatal(err)
		}
		return id
	}
	add("Near one", "New", "geocoded", 30.2672, -97.7431, bob)
	add("Near two", "New", "approximate", 30.2700, -97.7400, nil)
	far := add("Dallas", "Qualified", "supplied", 32.7767, -96.7970, bob)
	add("Same spot", "New", "approximate", 40.0, -75.0, nil)
	add("Same spot too", "New", "approximate", 40.0, -75.0, nil)
	add("Nowhere", "New", "none", nil, nil, nil)

	get := func(user, query string) map[string]any {
		t.Helper()
		code, body := e.call(user, orgA, "GET", "/api/v1/leads/map?"+query, nil)
		if code != 200 {
			t.Fatalf("%q for %s: %d %v", query, user, code, body)
		}
		return body
	}
	counts := func(user, query string, total, placed, exact float64) map[string]any {
		t.Helper()
		got := get(user, query)
		if got["total"] != total || got["placed"] != placed || got["exact"] != exact {
			t.Fatalf("%q for %s: %v, want %v leads, %v placed, %v exact", query, user, got, total, placed, exact)
		}
		return got
	}
	if box := counts(alice, "", 6, 5, 2)["box"]; fmt.Sprint(box) != "[[30.2672 -97.7431] [40 -75]]" {
		t.Fatalf("the box around them: %v", box)
	}
	counts(alice, "stage=Qualified", 1, 1, 1)
	counts(alice, "q=near", 2, 2, 1)
	counts(bob, "", 2, 2, 2)
	if got := counts(alice, "stage=Closed", 0, 0, 0); got["box"] != nil {
		t.Fatalf("a box around nothing: %v", got)
	}

	list := func(o map[string]any, key string) []any { return o[key].([]any) }
	const country = "&south=20&west=-130&north=50&east=-60"
	// Far out: the two in Austin are one group, in ZIP area and address; Dallas stands alone.
	far0 := get(alice, "zoom=8"+country)
	if len(list(far0, "groups")) != 2 || len(list(far0, "pins")) != 1 || far0["total"] != float64(5) || len(list(far0, "listed")) != 5 {
		t.Fatalf("zoom 8: %v", far0)
	}
	for _, g := range list(far0, "groups") {
		g := g.(map[string]any)
		if g["n"] != float64(2) || g["exact"] != (g["lat"].(float64) < 35) {
			t.Fatalf("a group: %v", g)
		}
	}
	pin := list(far0, "pins")[0].(map[string]any)
	if pin["id"] != far || pin["phone"] != nil || pin["email"] != nil || fmt.Sprint(pin["property"].(map[string]any)["details"]) != "map[beds:3]" || pin["value_amount"] != float64(250000) {
		t.Fatalf("a pin: %v", pin)
	}
	// Nearer the two in Austin part; the two on one spot never do.
	if got := get(alice, "zoom=15"+country); len(list(got, "pins")) != 3 || len(list(got, "groups")) != 1 {
		t.Fatalf("zoom 15: %v", got)
	}
	if got := get(alice, "zoom=22&south=40&west=-75&north=40&east=-75&rows=1"); got["total"] != float64(2) || got["sent"] != float64(1) || len(list(got, "groups")) != 1 {
		t.Fatalf("one spot: %v", got)
	}
	// Only what is in the view, found by the search, and theirs to see. Bob's role shows no money.
	if got := get(alice, "zoom=8&south=20&west=-130&north=31&east=-60"); got["total"] != float64(2) {
		t.Fatalf("the south: %v", got)
	}
	if got := get(alice, "zoom=8&stage=Qualified"+country); got["total"] != float64(1) || list(got, "listed")[0] != far {
		t.Fatalf("one stage: %v", got)
	}
	theirs := get(bob, "zoom=8"+country)
	if theirs["total"] != float64(2) || len(list(theirs, "pins")) != 2 || list(theirs, "pins")[0].(map[string]any)["value_amount"] != nil {
		t.Fatalf("the agent's own two: %v", theirs)
	}
	if got := get(bob, "zoom=8&assignee="+bob+country); got["total"] != float64(2) {
		t.Fatalf("one person's: %v", got)
	}
	for _, query := range []string{"zoom=x", "zoom=23" + country, "zoom=8", "zoom=8&south=NaN&west=0&north=0&east=0", "zoom=8&south=1000&west=0&north=0&east=0", "stage=&team=x"} {
		if code, _ := e.call(alice, orgA, "GET", "/api/v1/leads/map?"+query, nil); code != 400 {
			t.Fatalf("%q: %d", query, code)
		}
	}
}
