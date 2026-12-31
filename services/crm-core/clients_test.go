package crm

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Step 23: clients. A list's client marks its leads; a client's people see only the leads shared with their client, and its figures;
// two clients' leads never merge (D126, D127, D133, D223).
func TestClientsOwnTheirLeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	cara := newID(t)
	e.rules.grants[cara+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
	e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: cara, Roles: []string{"client"}})

	if status, _ := e.call(bob, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"}); status != 403 {
		t.Fatalf("a caller adds a client: %d", status)
	}
	status, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	if status != 200 {
		t.Fatalf("client: %d %v", status, acme)
	}
	acmeID := acme["id"].(string)
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Theirs", "supplied_by": "client"}); status != 400 {
		t.Fatalf("a client-supplied list without its client: %d", status)
	}
	status, list := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Acme sellers", "client_id": acmeID, "supplied_by": "client"})
	if status != 200 || list["client_id"] != acmeID || list["supplied_by"] != "client" {
		t.Fatalf("list: %d %v", status, list)
	}
	theirs, ours := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": theirs, "name": "Pat Seller", "phone": "555-0100", "project_id": list["id"]}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": ours, "name": "Pat Seller", "phone": "555-0100"}), "applied")
	var client *string
	if err := e.admin.QueryRow(context.Background(), `SELECT client_id::text FROM crm.leads WHERE id = $1`, theirs).Scan(&client); err != nil || client == nil || *client != acmeID {
		t.Fatalf("the lead belongs to the list's client: %v %v", client, err)
	}

	// The client's person, linked to Acme, sees nothing until a lead is shared with Acme.
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+bob, map[string]any{"main": true}); status != 400 {
		t.Fatalf("a caller made a client's person: %d", status)
	}
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+cara, map[string]any{"main": true}); status != 200 {
		t.Fatalf("link: %d", status)
	}
	leads := func() int {
		_, snap := e.call(cara, orgA, "GET", "/sync/snapshot", nil)
		items, _ := snap["leads"].([]any)
		return len(items)
	}
	if leads() != 0 {
		t.Fatal("the client sees a lead not shared with them")
	}
	if out := e.op(alice, orgA, "lead.share_client", map[string]any{"id": ours}); out["status"] == "applied" {
		t.Fatalf("shared the agency's own lead with a client: %v", out)
	}
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": theirs}), "applied")
	if leads() != 1 {
		t.Fatal("the client does not see the lead shared with them")
	}

	// Two clients' copies of the same person never merge.
	if out := e.op(alice, orgA, "lead.merge", map[string]any{"keep_id": ours, "merge_id": theirs}); out["status"] == "applied" {
		t.Fatalf("merged two clients' leads: %v", out)
	}

	// Figures without names: for the client's own people and the agency's owner, not for others.
	_, sum := e.call(cara, orgA, "GET", "/api/v1/clients/"+acmeID+"/summary", nil)
	if sum["leads"] != float64(1) || sum["by_stage"] == nil {
		t.Fatalf("the client's figures: %v", sum)
	}
	_, other := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Beta"})
	if status, _ := e.call(cara, orgA, "GET", "/api/v1/clients/"+other["id"].(string)+"/summary", nil); status != 404 {
		t.Fatalf("a client reads another client's figures: %d", status)
	}
	if status, _ := e.call(bob, orgA, "GET", "/api/v1/clients/"+acmeID+"/summary", nil); status != 403 {
		t.Fatalf("a caller reads a client's figures: %d", status)
	}
	_, mine := e.call(cara, orgA, "GET", "/api/v1/clients", nil)
	if items := mine["clients"].([]any); len(items) != 1 || items[0].(map[string]any)["name"] != "Acme" {
		t.Fatalf("a client sees only their own client: %v", mine)
	}
	_, all := e.call(alice, orgA, "GET", "/api/v1/clients", nil)
	if items := all["clients"].([]any); len(items) != 3 || items[0].(map[string]any)["own_business"] != true {
		t.Fatalf("the owner sees the agency's own business and every client: %v", all)
	} else if items[0].(map[string]any)["leads"] == nil {
		t.Fatalf("the owner sees how many leads each has: %v", all)
	}
	_, names := e.call(bob, orgA, "GET", "/api/v1/clients", nil)
	if items := names["clients"].([]any); len(items) != 3 || items[0].(map[string]any)["leads"] != nil {
		t.Fatalf("a caller sees the names, not how many leads the agency has: %v", names)
	}
}

// Whoever hands out leads shares one with a client's people, sees with whom it is shared, and stops it again. What agents may see of the
// number (D449) is about the agency's own people: a client's person never gets a whole one, in the lead or in its calls.
func TestALeadIsSharedWithAClientsPeople(t *testing.T) {
	e := newEnv(t)
	e.seed()
	cara, dan := newID(t), newID(t)
	for _, person := range []string{cara, dan} {
		e.rules.grants[person+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
		e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: person, Roles: []string{"client"}})
	}
	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	_, beta := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Beta"})
	if status, out := e.call(alice, orgA, "PATCH", "/api/v1/clients/"+beta["id"].(string), map[string]any{"name": "Acme"}); status != 409 {
		t.Fatalf("renamed to another client's name: %d %v", status, out)
	}
	for client, person := range map[string]string{acme["id"].(string): cara, beta["id"].(string): dan} {
		if status, out := e.call(alice, orgA, "PUT", "/api/v1/clients/"+client+"/members/"+person, map[string]any{"main": true}); status != 200 {
			t.Fatalf("link: %d %v", status, out)
		}
	}
	_, list := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Acme sellers", "client_id": acme["id"]})
	theirs, ours := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": theirs, "name": "Pat Seller", "phone": "(512) 555-0141", "project_id": list["id"]}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": ours, "name": "Sam Seller", "phone": "(512) 555-0142"}), "applied")
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.leads SET show_number = true, email = 'seller@example.com',
		contacts = '{"phones": [{"number": "(512) 555-0199", "type": "mobile"}], "emails": ["other@example.com"]}' WHERE id IN ($1, $2)`, theirs, ours); err != nil {
		t.Fatal(err)
	}
	shares := func(lead string) map[string]any {
		t.Helper()
		status, out := e.call(alice, orgA, "GET", "/api/v1/leads/"+lead+"/shares", nil)
		if status != 200 {
			t.Fatalf("shares: %d %v", status, out)
		}
		return out
	}
	sees := func(person, want string) {
		t.Helper()
		_, snap := e.call(person, orgA, "GET", "/sync/snapshot", nil)
		got := ""
		for _, item := range snap["leads"].([]any) {
			got += item.(map[string]any)["name"].(string) + ";"
		}
		if got != want {
			t.Fatalf("sees %q, not %q", got, want)
		}
		if body, _ := json.Marshal(snap); wholeNumber.Match(body) || strings.Contains(string(body), "@example.com") {
			t.Fatalf("a client's person got a way to reach the owner: %s", body)
		}
	}

	if out := shares(ours); out["client_id"] != nil || out["shared_with_client"] != false || len(out["user_ids"].([]any)) != 0 {
		t.Fatalf("not shared yet: %v", out)
	}
	for _, person := range []string{bob, cara} {
		if status, _ := e.call(person, orgA, "GET", "/api/v1/leads/"+ours+"/shares", nil); status != 403 {
			t.Fatalf("somebody who hands out no leads reads with whom one is shared: %d", status)
		}
	}
	if status, _ := e.call(alice, orgA, "GET", "/api/v1/leads/"+newID(t)+"/shares", nil); status != 404 {
		t.Fatalf("a lead there is not: %d", status)
	}

	// The agency's own lead: one person of Acme sees it, nobody else outside.
	e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": ours, "user_id": cara}), "applied")
	if out := shares(ours); len(out["user_ids"].([]any)) != 1 || out["user_ids"].([]any)[0] != cara {
		t.Fatalf("shared with one person: %v", out)
	}
	sees(cara, "Sam Seller;")
	sees(dan, "")
	for ask, want := range map[string]int{"555-014": 0, "Sam": 1} {
		_, found := e.call(cara, orgA, "GET", "/api/v1/leads/search?q="+ask, nil)
		if got, _ := found["leads"].([]any); len(got) != want {
			t.Fatalf("a client's person looks for %q and finds %d: %v", ask, len(got), found)
		}
	}
	// Acme's lead: with everyone of Acme at once.
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": theirs, "shared": true}), "applied")
	if out := shares(theirs); out["client_id"] != acme["id"] || out["shared_with_client"] != true {
		t.Fatalf("shared with its client: %v", out)
	}
	e.want(e.op(alice, orgA, "call.record", map[string]any{"id": newID(t), "lead_id": theirs, "outcome": "Reached", "occurred_at": "2026-12-01T10:00:00Z", "details": map[string]any{"to": "(512) 555-0141"}}), "applied")
	if _, err := e.admin.Exec(context.Background(), `UPDATE crm.call_events SET phone = '(512) 555-0141', shared_with_client = true WHERE lead_id = $1`, theirs); err != nil {
		t.Fatal(err)
	}
	status, page := e.call(cara, orgA, "GET", "/api/v1/leads/"+theirs+"/details", nil)
	if body, _ := json.Marshal(page); status != 200 || len(page["calls"].([]any)) != 1 || wholeNumber.Match(body) || strings.Contains(string(body), "@example.com") {
		t.Fatalf("the lead's page for a client's person: %d %s", status, body)
	}
	sees(dan, "")
	// Stopped, both ways.
	e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": ours, "user_id": cara, "shared": false}), "applied")
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": theirs, "shared": false}), "applied")
	sees(cara, "")
	if status, _ := e.call(cara, orgA, "GET", "/api/v1/leads/"+theirs+"/details", nil); status != 404 {
		t.Fatalf("a lead no longer shared still opens: %d", status)
	}
}

// An agency shares a lead without setting up a client first: whoever is shared it is the client, reads the notes shared with the client
// and is read back. Linking them to a client later takes nothing from them; only then is somebody else a partner, with notes apart.
func TestALeadIsSharedWithNoClientSetUp(t *testing.T) {
	e := newEnv(t)
	e.seed()
	carl, pete := newID(t), newID(t)
	for _, who := range []string{carl, pete} {
		e.rules.grants[who+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
		e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: who, Roles: []string{"client"}})
	}
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Seller", "phone": "(512) 555-0199"}), "applied")
	for _, who := range []string{carl, pete} {
		e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": lead, "user_id": who}), "applied")
	}
	for body, visibility := range map[string]string{"Ours only": "internal", "For the client": "shared", "For partners": "partner"} {
		e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": body, "visibility": visibility}), "applied")
	}
	e.want(e.op(carl, orgA, "note.add", map[string]any{"lead_id": lead, "body": "Is the roof new?"}), "applied")
	reads := func(user string, want ...string) {
		t.Helper()
		_, details := e.call(user, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil)
		_, snap := e.call(user, orgA, "GET", "/sync/snapshot", nil)
		for from, found := range map[string]any{"page": details["notes"], "synced": snap["notes"]} {
			got := []string{}
			for _, n := range found.([]any) {
				got = append(got, n.(map[string]any)["body"].(string))
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Fatalf("%s notes: %v, want %v", from, got, want)
			}
		}
	}
	reads(carl, "For partners", "For the client", "Is the roof new?")
	reads(pete, "For partners", "For the client", "Is the roof new?")

	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	if status, out := e.call(alice, orgA, "PUT", "/api/v1/clients/"+acme["id"].(string)+"/members/"+carl, map[string]any{"main": true}); status != 200 {
		t.Fatalf("linking: %d %v", status, out)
	}
	reads(carl, "For the client", "Is the roof new?")
	reads(pete, "For partners")
}
