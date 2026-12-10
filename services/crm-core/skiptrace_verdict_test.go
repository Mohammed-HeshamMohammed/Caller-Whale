package crm

import (
	"context"
	"testing"
)

// DAT-09: a Skip Tracing check's verdicts are saved on the server by whoever may check lists, even without edit, and a Do not call
// verdict marks the lead do-not-call there; a verdict never lifts one.
func TestACheckVerdictReachesTheServer(t *testing.T) {
	e := newEnv(t)
	e.seed()
	const dana = "44444444-4444-4444-8444-444444444444"
	e.rules.grants[dana+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"import", "export", "review"}}
	ctx := context.Background()
	lead := func(phone string) string {
		id := newID(t)
		e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": id, "name": "Lead " + phone, "phone": phone}), "applied")
		return id
	}
	read := func(id string) (verdict string, dnc bool) {
		if err := e.admin.QueryRow(ctx, `SELECT verdict, do_not_call FROM crm.leads WHERE id = $1`, id).Scan(&verdict, &dnc); err != nil {
			t.Fatal(err)
		}
		return
	}

	first, second := lead("(512) 555-0201"), lead("(512) 555-0202")
	// A data operator cannot edit a lead, so the check needs its own operation.
	e.want(e.op(dana, orgA, "lead.update", map[string]any{"id": first, "changes": map[string]any{"verdict": "Ready to call"}}), "rejected")
	e.want(e.op(dana, orgA, "lead.verdict", map[string]any{"id": first, "verdict": "Ready to call", "base": "Unverified"}), "applied")
	if v, dnc := read(first); v != "Ready to call" || dnc {
		t.Fatalf("verdict %q, do-not-call %v", v, dnc)
	}
	e.want(e.op(dana, orgA, "lead.verdict", map[string]any{"id": second, "verdict": "Do not call"}), "applied")
	if v, dnc := read(second); v != "Do not call" || !dnc {
		t.Fatalf("a Do not call verdict left the lead callable: %q, %v", v, dnc)
	}
	// A lead already do-not-call keeps it, whatever a later check says.
	e.want(e.op(dana, orgA, "lead.verdict", map[string]any{"id": second, "verdict": "Ready to call"}), "applied")
	if v, dnc := read(second); v != "Do not call" || !dnc {
		t.Fatalf("a check lifted a do-not-call: %q, %v", v, dnc)
	}
	// Only the check's own verdicts, and only for someone who may check lists or edit the lead.
	e.want(e.op(dana, orgA, "lead.verdict", map[string]any{"id": first, "verdict": "Closed"}), "rejected")
	e.rules.grants[dana+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"export"}}
	e.want(e.op(dana, orgA, "lead.verdict", map[string]any{"id": first, "verdict": "Needs review"}), "rejected")
}
