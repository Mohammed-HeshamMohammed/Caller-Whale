package crm

import (
	"slices"
	"testing"
)

// CRM-06 part C (D245, D255): a partner (a lender, a title company) sees only the leads shared with them, and talks with the agency in
// each lead's partner thread. The client's thread and the partners' thread on one lead never mix; the agency reads both.
func TestAPartnerTalksWithTheAgencyInTheLeadsPartnerThread(t *testing.T) {
	e := newEnv(t)
	e.seed()
	cara, pete := newID(t), newID(t)
	for _, who := range []string{cara, pete} {
		e.rules.grants[who+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
		e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: who, Roles: []string{"client"}})
	}
	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	acmeID := acme["id"].(string)
	e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+cara, map[string]any{"main": true})
	_, list := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Acme sellers", "client_id": acmeID, "supplied_by": "client"})
	lead, other := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Seller", "phone": "(512) 555-0199", "project_id": list["id"]}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": other, "name": "Lee Seller", "phone": "(512) 555-0142", "project_id": list["id"]}), "applied")
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": lead}), "applied")
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": other}), "applied")
	e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": lead, "user_id": pete}), "applied")

	e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "Internal only"}), "applied")
	e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "To the client", "visibility": "shared"}), "applied")
	e.want(e.op(alice, orgA, "note.add", map[string]any{"lead_id": lead, "body": "To the partners", "visibility": "partner"}), "applied")
	e.want(e.op(cara, orgA, "note.add", map[string]any{"lead_id": lead, "body": "From the client"}), "applied")
	e.want(e.op(pete, orgA, "note.add", map[string]any{"lead_id": lead, "body": "From the lender"}), "applied")
	// The partner reaches only the leads shared with them, not the rest of the client's.
	if out := e.op(pete, orgA, "note.add", map[string]any{"lead_id": other, "body": "Not mine"}); out["status"] != "rejected" {
		t.Fatalf("a partner wrote on a lead not shared with them: %v", out)
	}

	notes := func(user string) []string {
		t.Helper()
		status, details := e.call(user, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil)
		if status != 200 {
			t.Fatalf("details as %s: %d", user, status)
		}
		out := []string{}
		for _, n := range details["notes"].([]any) {
			out = append(out, n.(map[string]any)["body"].(string))
		}
		slices.Sort(out)
		return out
	}
	if got := notes(alice); !slices.Equal(got, []string{"From the client", "From the lender", "Internal only", "To the client", "To the partners"}) {
		t.Fatalf("the agency reads: %v", got)
	}
	if got := notes(cara); !slices.Equal(got, []string{"From the client", "To the client"}) {
		t.Fatalf("the client reads: %v", got)
	}
	if got := notes(pete); !slices.Equal(got, []string{"From the lender", "To the partners"}) {
		t.Fatalf("the partner reads: %v", got)
	}
	// What the partner's app keeps in step is the same thread.
	_, snap := e.call(pete, orgA, "GET", "/sync/snapshot", nil)
	synced := []string{}
	for _, n := range snap["notes"].([]any) {
		synced = append(synced, n.(map[string]any)["body"].(string))
	}
	slices.Sort(synced)
	if !slices.Equal(synced, []string{"From the lender", "To the partners"}) {
		t.Fatalf("the partner's synced notes: %v", synced)
	}
}
