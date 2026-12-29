package crm

import (
	"strings"
	"testing"
	"time"
)

// Linking a client's person tells authz, so their main contact may invite colleagues there; a colleague who joins that way is a
// client's person here the first time they come in, seeing the same client view (D134). A client who hired two agencies sees, in
// each, only that agency's work for them (D246).
func TestAClientsColleaguesAndTwoAgencies(t *testing.T) {
	e := newEnv(t)
	e.seed()
	cara, dan := newID(t), newID(t)
	for _, who := range []string{cara, dan} {
		e.rules.grants[who+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
		e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: who, Roles: []string{"client"}})
	}
	_, acme := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Acme"})
	acmeID := acme["id"].(string)
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/clients/"+acmeID+"/members/"+cara, map[string]any{"main": true}); status != 200 {
		t.Fatalf("link the main contact: %d", status)
	}
	linked := func(org, user string) member {
		for _, m := range e.rules.roster[org] {
			if m.UserID == user {
				return m
			}
		}
		return member{}
	}
	if m := linked(orgA, cara); m.ClientID != acmeID || !m.ClientMain {
		t.Fatalf("authz was not told the main contact's client: %+v", m)
	}

	// Dan joined through Cara's invitation: authz has him under Acme. Here he is Acme's person the first time he comes in.
	e.rules.mu.Lock()
	for i, m := range e.rules.roster[orgA] {
		if m.UserID == dan {
			e.rules.roster[orgA][i].ClientID = acmeID
		}
	}
	e.rules.mu.Unlock()
	_, mine := e.call(dan, orgA, "GET", "/api/v1/clients", nil)
	if list, _ := mine["clients"].([]any); len(list) != 1 || list[0].(map[string]any)["id"] != acmeID {
		t.Fatalf("the colleague does not see their client: %v", mine)
	}

	// How the agency is organised is not theirs to see.
	if status, raw := e.raw(dan, orgA, "GET", "/api/v1/admin/teams", nil, nil); status != 200 || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("a client reads the teams: %d %s", status, raw)
	}

	// Unlinking tells authz too.
	if status, _ := e.call(alice, orgA, "DELETE", "/api/v1/clients/"+acmeID+"/members/"+cara, nil); status != 200 {
		t.Fatalf("unlink: %d", status)
	}
	if m := linked(orgA, cara); m.ClientID != "" || m.ClientMain {
		t.Fatalf("authz still has the unlinked person under the client: %+v", m)
	}

	// The same person is also a client of agency B: each agency shows only its own client and work.
	e.rules.grants[dan+"|"+orgB] = grantReply{Allowed: true, Scopes: []string{"shared"}, Capabilities: []string{"publicComment"}, Roles: []string{"client"}}
	e.rules.roster[orgB] = append(e.rules.roster[orgB], member{UserID: dan, Roles: []string{"client"}})
	_, other := e.call(carol, orgB, "POST", "/api/v1/clients", map[string]any{"name": "Acme (B)"})
	otherID := other["id"].(string)
	if status, _ := e.call(carol, orgB, "PUT", "/api/v1/clients/"+otherID+"/members/"+dan, map[string]any{"main": true}); status != 200 {
		t.Fatalf("agency B links the client: %d", status)
	}
	_, inA := e.call(dan, orgA, "GET", "/api/v1/clients", nil)
	_, inB := e.call(dan, orgB, "GET", "/api/v1/clients", nil)
	a, _ := inA["clients"].([]any)
	b, _ := inB["clients"].([]any)
	if len(a) != 1 || len(b) != 1 || a[0].(map[string]any)["id"] != acmeID || b[0].(map[string]any)["id"] != otherID {
		t.Fatalf("each agency should show only its own client: A %v, B %v", inA, inB)
	}
	if status, _ := e.call(dan, orgA, "GET", "/api/v1/clients/"+otherID+"/summary", nil); status == 200 {
		t.Fatal("agency B's client figures were read from agency A")
	}

	// Dan is removed from agency A and invited back later as a client's person under no client yet: the old link to Acme is from
	// before this membership, so he no longer sees Acme (CRM-06 review).
	e.rules.mu.Lock()
	for i, m := range e.rules.roster[orgA] {
		if m.UserID == dan {
			e.rules.roster[orgA][i].ClientID = ""
		}
	}
	e.rules.joined = map[string]int64{dan + "|" + orgA: time.Now().Unix() + 5}
	e.rules.mu.Unlock()
	if _, again := e.call(dan, orgA, "GET", "/api/v1/clients", nil); len(again["clients"].([]any)) != 0 {
		t.Fatalf("invited back, he still sees his old client: %v", again)
	}
	// Linked under another client by authz, he sees that one only.
	_, beta := e.call(alice, orgA, "POST", "/api/v1/clients", map[string]any{"name": "Beta"})
	e.rules.mu.Lock()
	for i, m := range e.rules.roster[orgA] {
		if m.UserID == dan {
			e.rules.roster[orgA][i].ClientID = beta["id"].(string)
		}
	}
	e.rules.mu.Unlock()
	if _, now := e.call(dan, orgA, "GET", "/api/v1/clients", nil); len(now["clients"].([]any)) != 1 || now["clients"].([]any)[0].(map[string]any)["id"] != beta["id"] {
		t.Fatalf("under Beta he sees %v", now)
	}
}
