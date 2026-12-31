package crm

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// Step 23, part B: a call or deal reaches the client only when shared (D136, D281); a list sent for approval waits for its client when
// the client requires it (D138); the owner sees quietly that a number is also under another client (D133).
func TestClientSharingApprovalAndTwins(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	cara := newID(t)
	e.rules.grants[cara+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
	e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: cara, Roles: []string{"client"}})
	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme", "approval_required": true})
	acmeID := acme["id"].(string)
	e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+cara, map[string]any{"main": true})
	_, list := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Acme sellers", "client_id": acmeID, "supplied_by": "client"})
	listID := list["id"].(string)
	theirs, ours := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": theirs, "name": "Pat Seller", "phone": "(512) 555-0199", "project_id": listID}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": ours, "name": "Pat Seller", "phone": "512-555-0199"}), "applied")
	e.want(e.op(alice, orgA, "lead.share_client", map[string]any{"id": theirs}), "applied")
	var call string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at) VALUES ($1, $2, 'Reached', 'reached', now()) RETURNING id::text`, orgA, theirs).Scan(&call); err != nil {
		t.Fatal(err)
	}
	calls := func() int {
		_, snap := e.call(cara, orgA, "GET", "/sync/snapshot", nil)
		items, _ := snap["calls"].([]any)
		return len(items)
	}
	if calls() != 0 {
		t.Fatal("the client hears a call not shared with them")
	}
	e.want(e.op(alice, orgA, "call.share_client", map[string]any{"id": call}), "applied")
	if calls() != 1 {
		t.Fatal("the client does not get the call shared with them")
	}

	// Approval: the client approves; until then the list's leads are not called.
	if status, _ := e.call(cara, orgA, "POST", "/api/v1/projects/"+listID+"/approval", map[string]any{"approved": true}); status != 404 {
		t.Fatalf("approving a list not sent yet: %d", status)
	}
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/projects/"+listID+"/approval/send", nil); status != 200 {
		t.Fatalf("send for approval: %d", status)
	}
	_, waiting := e.call(cara, orgA, "GET", "/api/v1/clients/"+acmeID+"/approvals", nil)
	if items := waiting["lists"].([]any); len(items) != 1 || items[0].(map[string]any)["approval_status"] != "sent" {
		t.Fatalf("the client sees what waits: %v", waiting)
	}
	tx, _ := e.s.st.begin(ctx, scope{userID: alice, orgID: orgA, scopes: []string{"organization"}})
	if w, err := waitingApproval(ctx, tx, theirs); err != nil || !w {
		t.Fatalf("the lead waits for approval: %v %v", w, err)
	}
	tx.Rollback(ctx)
	if status, _ := e.call(alice, orgA, "POST", "/api/v1/projects/"+listID+"/approval", map[string]any{"approved": true}); status != 403 {
		t.Fatalf("the agency approves its own list: %d", status)
	}
	if status, out := e.call(cara, orgA, "POST", "/api/v1/projects/"+listID+"/approval", map[string]any{"approved": true, "note": "Go ahead"}); status != 200 || out["approval_status"] != "approved" {
		t.Fatalf("approve: %d %v", status, out)
	}
	tx, _ = e.s.st.begin(ctx, scope{userID: alice, orgID: orgA, scopes: []string{"organization"}})
	if w, _ := waitingApproval(ctx, tx, theirs); w {
		t.Fatal("still waiting after the client approved")
	}
	tx.Rollback(ctx)
	// A lead added to the approved list waits until the client approves the list again.
	later := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": later, "name": "Sam Later", "phone": "512-555-0198", "project_id": listID}), "applied")
	tx, _ = e.s.st.begin(ctx, scope{userID: alice, orgID: orgA, scopes: []string{"organization"}})
	w, _ := waitingApproval(ctx, tx, later)
	tx.Rollback(ctx)
	if !w {
		t.Fatal("a lead added after the approval is called without the client seeing it")
	}
	if _, out := e.call(alice, orgA, "GET", "/api/v1/clients/"+acmeID+"/approvals", nil); out["lists"].([]any)[0].(map[string]any)["added_since"] != float64(1) {
		t.Fatalf("the agency is not shown what waits: %v", out)
	}
	e.call(alice, orgA, "POST", "/api/v1/projects/"+listID+"/approval/send", nil)
	e.call(cara, orgA, "POST", "/api/v1/projects/"+listID+"/approval", map[string]any{"approved": true})
	tx, _ = e.s.st.begin(ctx, scope{userID: alice, orgID: orgA, scopes: []string{"organization"}})
	w, _ = waitingApproval(ctx, tx, later)
	tx.Rollback(ctx)
	if w {
		t.Fatal("still waiting after the client approved the list again")
	}

	// The quiet marker: the same number under another client, for the owner only.
	if _, out := e.call(alice, orgA, "GET", "/api/v1/leads/"+theirs+"/twins", nil); out["under_other_clients"] != true {
		t.Fatalf("the owner's marker: %v", out)
	}
	if status, _ := e.call(bob, orgA, "GET", "/api/v1/leads/"+theirs+"/twins", nil); status != 403 {
		t.Fatalf("a caller sees the marker: %d", status)
	}
}

// A client sees a deal's figures only once that deal is shared with them (D136, D281), and never the agency's fee; the totals of their work
// count the open and the won. No client has to be set up to share one, and a partner gets none.
func TestADealIsSharedWithAClient(t *testing.T) {
	e := newEnv(t)
	e.seed()
	cara, pete := newID(t), newID(t)
	for _, who := range []string{cara, pete} {
		e.rules.grants[who+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
		e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: who, Roles: []string{"client"}})
	}
	lead := newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat Seller", "phone": "(512) 555-0199", "value_amount": 99000}), "applied")
	deal := e.want(e.op(alice, orgA, "deal.create", map[string]any{"lead_id": lead, "amount": 210000, "fee": 17500, "close_date": "2027-02-01"}), "applied")["id"].(string)
	share := func(on bool) map[string]any {
		return e.op(alice, orgA, "deal.share_client", map[string]any{"id": deal, "shared": on})
	}
	if out := share(true); out["status"] != "rejected" {
		t.Fatalf("a deal is shared though nobody outside sees its lead: %v", out)
	}
	e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": lead, "user_id": cara}), "applied")
	// The lead's page, the first copy of everything, and what changed since: all three give the same deal, or none.
	_, snap := e.call(cara, orgA, "GET", "/sync/snapshot", nil)
	since := "/sync/pull?cursor=" + strconv.FormatFloat(snap["cursor"].(float64), 'f', -1, 64) + "&access_revision=" + strconv.FormatFloat(snap["access_revision"].(float64), 'f', -1, 64)
	gets := func(user string) (page, first []any) {
		t.Helper()
		_, details := e.call(user, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil)
		_, all := e.call(user, orgA, "GET", "/sync/snapshot", nil)
		page, _ = details["deals"].([]any)
		first, _ = all["deals"].([]any)
		return page, first
	}
	if page, first := gets(cara); len(page)+len(first) != 0 {
		t.Fatalf("a deal not shared reaches the client: %v %v", page, first)
	}
	// Showing it is no change of its price or date, and the lead's history says none.
	e.want(share(true), "applied")
	_, told := e.call(alice, orgA, "GET", "/api/v1/leads/"+lead+"/history", nil)
	if last := told["events"].([]any)[0].(map[string]any); fmt.Sprint(last["action"], last["was"], last["now"]) != "deal.shared_with_clientmap[] map[]" {
		t.Fatalf("the history of a deal shown to the client: %v", last)
	}
	e.want(share(false), "applied")
	e.want(share(true), "applied")
	page, first := gets(cara)
	_, changed := e.raw(cara, orgA, "GET", since, nil, nil)
	if len(page) != 1 || len(first) != 1 || !strings.Contains(string(changed), deal) {
		t.Fatalf("the shared deal does not reach the client: %v %v %s", page, first, changed)
	}
	if got := page[0].(map[string]any); got["amount"] != float64(210000) || got["stage"] != "Qualified" || got["close_date"] != "2027-02-01" {
		t.Fatalf("the shared deal: %v", got)
	}
	_, whole := e.raw(cara, orgA, "GET", "/api/v1/leads/"+lead+"/details", nil, nil)
	_, synced := e.raw(cara, orgA, "GET", "/sync/snapshot", nil, nil)
	for _, sent := range [][]byte{whole, synced, changed} {
		if strings.Contains(string(sent), "17500") || strings.Contains(string(sent), `"fee"`) || strings.Contains(string(sent), "99000") {
			t.Fatalf("the client is sent the agency's fee or the lead's value: %s", sent)
		}
	}

	// Once somebody is linked to a client, anyone else is a partner, who has only the notes.
	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	acmeID := acme["id"].(string)
	e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+cara, map[string]any{"main": true})
	e.want(e.op(alice, orgA, "lead.share", map[string]any{"id": lead, "user_id": pete}), "applied")
	if page, first = gets(pete); len(page)+len(first) != 0 {
		t.Fatalf("a partner gets a deal: %v %v", page, first)
	}
	if page, _ = gets(cara); len(page) != 1 {
		t.Fatalf("the client lost the deal when they were linked: %v", page)
	}
	e.want(share(false), "applied")
	if page, first = gets(cara); len(page)+len(first) != 0 {
		t.Fatalf("the client keeps a deal no longer shared: %v %v", page, first)
	}

	// The totals of a client's own work: open and won deals, not the lost, and nothing of the agency's own.
	_, list := e.call(alice, orgA, "POST", "/api/v1/projects", map[string]any{"name": "Acme sellers", "client_id": acmeID})
	for phone, stage := range map[string]string{"512-555-0101": "Negotiation", "512-555-0102": "Closed won", "512-555-0103": "Closed lost"} {
		id := newID(t)
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": id, "name": "Seller " + phone, "phone": phone, "project_id": list["id"]}), "applied")
		made := e.want(e.op(alice, orgA, "deal.create", map[string]any{"lead_id": id, "amount": 100000, "fee": 5000}), "applied")
		if _, err := e.admin.Exec(context.Background(), `UPDATE crm.deals SET stage = $2 WHERE id = $1`, made["id"], stage); err != nil {
			t.Fatal(err)
		}
	}
	_, sum := e.call(cara, orgA, "GET", "/api/v1/clients/"+acmeID+"/summary", nil)
	deals, _ := sum["deals"].(map[string]any)
	if sum["leads"] != float64(3) || deals["open"] != float64(1) || deals["open_value"] != float64(100000) || deals["won"] != float64(1) || deals["won_value"] != float64(100000) {
		t.Fatalf("the client's totals: %v", sum)
	}
}
