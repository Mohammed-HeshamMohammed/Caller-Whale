package main

import (
	"slices"
	"strings"
	"testing"
)

// link makes someone a client's person in the roster (authz client_id, CRM-06), with the narrow "shared" grant a client has.
func (f *fakeRules) link(org, user, client string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, m := range f.people[org] {
		if m.UserID == user {
			f.people[org][i].Roles, f.people[org][i].ClientID = []string{"client"}, client
		}
	}
	f.grants[user+"|"+org] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}}
}

// clientChat finds the person's conversation with one client, or nil.
func (e *env) clientChat(user, org, client string) map[string]any {
	e.t.Helper()
	for _, c := range e.must(200, user, org, "GET", "/conversations", nil)["conversations"].([]any) {
		if m := c.(map[string]any); m["kind"] == "client" && strings.EqualFold(m["client_id"].(string), client) {
			return m
		}
	}
	return nil
}

// CRM-06 part B (D137): each client has one conversation with the agency: the owner, admins and the client's own people, and the
// managers and agents the owner or an admin adds. A client's people see only their own client's conversation.
func TestEachClientHasOneConversationWithTheAgency(t *testing.T) {
	e := newEnv(t)
	org := newID()
	owner, admin, lead, ann, alice, amir, bea := newID(), newID(), newID(), newID(), newID(), newID(), newID()
	acme, best := newID(), newID()
	e.rules.join(org, owner, admin, lead, ann, alice, amir, bea)
	e.rules.place(org, owner, []string{"owner"})
	e.rules.place(org, admin, []string{"admin"})
	e.rules.place(org, lead, []string{"manager"})
	e.rules.grants[owner+"|"+org] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"message", "admin"}}
	e.rules.grants[admin+"|"+org] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"message", "admin"}}
	e.rules.link(org, alice, acme)
	e.rules.link(org, amir, acme)
	e.rules.link(org, bea, best)

	// The agency's next request opens one conversation per client, with the owner, admins and that client's people only.
	chat := e.clientChat(owner, org, acme)
	if chat == nil || !slices.Equal(memberIDs(chat), sorted(owner, admin, alice, amir)) {
		t.Fatalf("Acme's conversation: %v", chat)
	}
	other := e.clientChat(admin, org, best)
	if other == nil || !slices.Equal(memberIDs(other), sorted(owner, admin, bea)) {
		t.Fatalf("Best's conversation: %v", other)
	}
	id, otherID := chat["id"].(string), other["id"].(string)
	if e.clientChat(ann, org, acme) != nil || e.clientChat(lead, org, acme) != nil {
		t.Fatal("an agent or manager is in a client's conversation nobody added them to")
	}

	// A client's person sees their own client's conversation and nothing else, talks there, and starts nothing new.
	mine := e.must(200, alice, org, "GET", "/conversations", nil)["conversations"].([]any)
	if len(mine) != 1 || mine[0].(map[string]any)["id"] != id {
		t.Fatalf("Acme's person sees: %v", mine)
	}
	e.must(404, bea, org, "GET", "/conversations/"+id, nil)
	e.must(404, bea, org, "GET", "/conversations/"+id+"/messages", nil)
	news := e.kindOf(owner, org, "announcements", "")
	e.must(404, alice, org, "GET", "/conversations/"+news["id"].(string), nil)
	e.must(403, alice, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{owner}})
	e.send(alice, org, id, "When do calls start?")
	if last := e.conversation(owner, org, id)["last_message"].(map[string]any); last["body"] != "When do calls start?" {
		t.Fatalf("the agency does not see the client's message: %v", last)
	}

	// The owner and admins choose the managers and agents in it; nobody else does (to a manager outside it, it does not exist), and
	// nobody from another client joins.
	e.must(404, lead, org, "POST", "/conversations/"+id+"/members", map[string]any{"add": []string{ann}})
	e.must(403, alice, org, "POST", "/conversations/"+id+"/members", map[string]any{"add": []string{ann}})
	e.must(400, admin, org, "POST", "/conversations/"+id+"/members", map[string]any{"add": []string{bea}})
	e.must(200, admin, org, "POST", "/conversations/"+id+"/members", map[string]any{"add": []string{lead, ann}})
	if got := memberIDs(e.conversation(owner, org, id)); !slices.Equal(got, sorted(owner, admin, alice, amir, lead, ann)) {
		t.Fatalf("after adding the manager and agent: %v", got)
	}
	// The owner, admins and the client's people stay; someone chosen may leave or be taken out, and stays out.
	for _, who := range []string{owner, admin, alice} {
		e.must(403, owner, org, "POST", "/conversations/"+id+"/members", map[string]any{"remove": []string{who}})
	}
	e.must(403, alice, org, "POST", "/conversations/"+id+"/members", map[string]any{"remove": []string{alice}})
	e.must(200, ann, org, "POST", "/conversations/"+id+"/members", map[string]any{"remove": []string{ann}})
	e.must(200, owner, org, "POST", "/conversations/"+id+"/members", map[string]any{"remove": []string{lead}})
	if got := memberIDs(e.conversation(owner, org, id)); !slices.Equal(got, sorted(owner, admin, alice, amir)) {
		t.Fatalf("after the manager and agent left: %v", got)
	}

	// Someone no longer linked to the client, or no longer in the agency, leaves its conversation at the agency's next request.
	e.rules.link(org, amir, "")
	e.rules.leave(org, admin)
	if got := memberIDs(e.conversation(owner, org, id)); !slices.Equal(got, sorted(owner, alice)) {
		t.Fatalf("after Amir was unlinked and the admin left: %v", got)
	}
	e.must(403, amir, org, "GET", "/conversations", nil)
	if got := memberIDs(e.conversation(owner, org, otherID)); !slices.Equal(got, sorted(owner, bea)) {
		t.Fatalf("Best's conversation after the admin left: %v", got)
	}
}

// D448: a client's people read the names of who is in their own conversation, and of nobody else: not the agency's other people, not
// another client's, and not who happened to open it. Someone who left the agency keeps no name.
func TestAClientReadsTheNamesInTheirConversationOnly(t *testing.T) {
	e := newEnv(t)
	org := newID()
	owner, ann, bob, alice, bea := newID(), newID(), newID(), newID(), newID()
	acme, best := newID(), newID()
	e.rules.join(org, owner, ann, bob, alice, bea)
	e.rules.place(org, owner, []string{"owner"})
	e.rules.grants[owner+"|"+org] = grantReply{Allowed: true, Scopes: []string{"organization"}, Capabilities: []string{"message", "admin"}}
	count := func() (n int) {
		if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM messaging.names WHERE org_id = $1`, org).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	e.must(200, bob, org, "GET", "/conversations", nil)
	if n := count(); n != 0 {
		t.Fatalf("an agency with no client signed in keeps %d names", n)
	}

	e.rules.link(org, alice, acme)
	e.rules.link(org, bea, best)
	for _, who := range []string{bob, owner, ann, alice, bea} { // bob is the one whose request opens the conversations
		e.must(200, who, org, "GET", "/conversations", nil)
	}
	name := func(who string) string { return "Person " + who[:4] }
	named := func(chat map[string]any) map[string]any { return chat["names"].(map[string]any) }
	mine := e.clientChat(alice, org, acme)
	if got := named(mine); len(got) != 2 || got[owner] != name(owner) || got[alice] != name(alice) || mine["created_by"] != nil {
		t.Fatalf("Acme's person reads: %v, opened by %v", got, mine["created_by"])
	}
	id := mine["id"].(string)

	// Whoever the owner adds is named from then on, and stays named beside what they wrote once they are taken out.
	e.must(200, owner, org, "POST", "/conversations/"+id+"/members", map[string]any{"add": []string{ann}})
	e.send(ann, org, id, "I run your calls")
	e.must(200, owner, org, "POST", "/conversations/"+id+"/members", map[string]any{"remove": []string{ann}})
	if got := named(e.conversation(alice, org, id)); len(got) != 3 || got[ann] != name(ann) {
		t.Fatalf("after Ann wrote and was taken out: %v", got)
	}
	e.rules.leave(org, ann)
	e.must(200, owner, org, "GET", "/conversations", nil)
	if got := named(e.conversation(alice, org, id)); got[ann] != nil || got[owner] == nil {
		t.Fatalf("after Ann left the agency: %v", got)
	}
	if _, has := e.kindOf(owner, org, "announcements", "")["names"]; has {
		t.Fatal("only a client's conversation carries names: the agency's people have the directory")
	}
}
