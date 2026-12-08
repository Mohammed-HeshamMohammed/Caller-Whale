package main

import (
	"context"
	"strings"
	"testing"
)

// Personal chats (build step 6): their own database, their own routes, and nothing that crosses between them and agency chats.

// agencyOf puts the people in a new workspace and answers its id.
func (e *env) agencyOf(users ...string) string {
	org := newID()
	e.rules.join(org, users...)
	return org
}

func (e *env) personalChat(user string, body map[string]any) map[string]any {
	e.t.Helper()
	return e.must(201, user, "", "POST", "/personal/conversations", body)
}

func (e *env) sendPersonal(user, conversation, text string) map[string]any {
	e.t.Helper()
	return e.must(201, user, "", "POST", "/personal/conversations/"+conversation+"/messages", map[string]any{"id": newID(), "body": text})["message"].(map[string]any)
}

func conversationIDs(list any) []string {
	out := []string{}
	for _, x := range list.([]any) {
		out = append(out, x.(map[string]any)["id"].(string))
	}
	return out
}

func has(list []string, id string) bool {
	for _, x := range list {
		if x == id {
			return true
		}
	}
	return false
}

func TestPersonalChatsLiveInADatabaseOfTheirOwn(t *testing.T) {
	e := newPersonalEnv(t)
	ctx := context.Background()
	// No agency, lead, outside number or text transport anywhere in the personal database, so a lead thread cannot exist there.
	var forbidden []string
	if err := e.personalAdmin.QueryRow(ctx, `SELECT coalesce(array_agg(table_name || '.' || column_name), '{}') FROM information_schema.columns
		WHERE table_schema = 'personal' AND column_name IN ('org_id', 'lead_id', 'external_number', 'transport', 'team_id')`).Scan(&forbidden); err != nil {
		t.Fatal(err)
	}
	if len(forbidden) > 0 {
		t.Fatalf("the personal database has agency or lead columns: %v", forbidden)
	}
	// And neither database holds the other's tables.
	var agencyHere, personalThere bool
	if err := e.personalAdmin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'messaging')`).Scan(&agencyHere); err != nil {
		t.Fatal(err)
	}
	if err := e.admin.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.schemata WHERE schema_name = 'personal')`).Scan(&personalThere); err != nil {
		t.Fatal(err)
	}
	if agencyHere || personalThere {
		t.Fatalf("the two databases share a schema: agency chats in the personal one %v, personal chats in the agency one %v", agencyHere, personalThere)
	}
}

func TestTwoPeopleChatInPersonal(t *testing.T) {
	e := newPersonalEnv(t)
	a, b := newID(), newID()
	e.agencyOf(a, b)

	c := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})
	id := c["id"].(string)
	if c["space"] != "personal" {
		t.Fatalf("a personal chat says space %v", c["space"])
	}
	// The same pair again is the same chat.
	if again := e.must(200, b, "", "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{a}}); again["id"] != id {
		t.Fatalf("a second direct chat between the same two: %v", again["id"])
	}
	m := e.sendPersonal(a, id, "hello from a")
	e.sendPersonal(b, id, "hello back")
	if got := e.must(200, b, "", "GET", "/personal/conversations/"+id+"/messages", nil)["messages"].([]any); len(got) != 2 {
		t.Fatalf("b sees %d messages, want 2", len(got))
	}
	e.must(200, b, "", "POST", "/personal/conversations/"+id+"/read", map[string]any{"seq": 2})
	e.must(200, b, "", "PUT", "/personal/messages/"+m["id"].(string)+"/reactions/👍", nil)
	e.must(200, a, "", "PATCH", "/personal/messages/"+m["id"].(string), map[string]any{"body": "hello from a, edited"})
	poll := e.must(201, a, "", "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "poll": map[string]any{"question": "Lunch?", "options": []string{"Yes", "No"}}})["message"].(map[string]any)
	e.must(200, b, "", "POST", "/personal/messages/"+poll["id"].(string)+"/vote", map[string]any{"option": 0})
	e.must(200, a, "", "PATCH", "/personal/conversations/"+id, map[string]any{"muted": true})
	found := e.must(200, b, "", "GET", "/personal/messages/search?q=edited", nil)["messages"].([]any)
	if len(found) != 1 {
		t.Fatalf("search in Personal found %d messages, want 1", len(found))
	}
	e.must(200, a, "", "DELETE", "/personal/messages/"+m["id"].(string), nil)
	list := e.must(200, b, "", "GET", "/personal/conversations", nil)["conversations"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["unread"].(float64) != 1 {
		t.Fatalf("b's personal list: %v", list)
	}

	// A group of people who share an agency, named by its owner; someone who leaves no longer reads it.
	cc := newID()
	e.agencyOf(a, cc)
	g := e.personalChat(a, map[string]any{"kind": "group", "title": "Friends", "member_ids": []string{b, cc}})
	gid := g["id"].(string)
	e.sendPersonal(cc, gid, "hi all")
	e.must(200, cc, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{cc}})
	e.must(404, cc, "", "GET", "/personal/conversations/"+gid+"/messages", nil)
	e.must(404, cc, "", "GET", "/personal/conversations/"+gid, nil)
	if got := conversationIDs(e.must(200, cc, "", "GET", "/personal/conversations", nil)["conversations"]); has(got, gid) {
		t.Fatalf("someone who left a group still lists it: %v", got)
	}
	if got := e.must(200, cc, "", "GET", "/personal/messages/search?q=hi+all", nil)["messages"].([]any); len(got) != 0 {
		t.Fatalf("someone who left a group still finds its messages: %v", got)
	}
	e.must(404, cc, "", "POST", "/personal/conversations/"+gid+"/messages", map[string]any{"id": newID(), "body": "still here?"})
	e.must(403, b, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"add": []string{cc}})
	e.must(200, a, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"add": []string{cc}})
	e.sendPersonal(cc, gid, "back again")
	// The owner leaves: the group passes on.
	e.must(200, a, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{a}})
	owners := 0
	for _, x := range e.must(200, b, "", "GET", "/personal/conversations/"+gid, nil)["members"].([]any) {
		if x.(map[string]any)["role"] == "owner" {
			owners++
		}
	}
	if owners != 1 {
		t.Fatalf("the group has %d owners after its owner left, want 1", owners)
	}
}

func TestPersonalAndAgencyChatsNeverCross(t *testing.T) {
	e := newPersonalEnv(t)
	a, b := newID(), newID()
	org := e.agencyOf(a, b)

	work := e.must(201, a, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	workMsg := e.send(a, org, work, "agency words only")["id"].(string)
	own := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	ownMsg := e.sendPersonal(a, own, "personal words only")["id"].(string)

	// An agency conversation is not found from Personal, by any route...
	e.must(404, a, "", "GET", "/personal/conversations/"+work, nil)
	e.must(404, a, "", "GET", "/personal/conversations/"+work+"/messages", nil)
	e.must(404, a, "", "POST", "/personal/conversations/"+work+"/messages", map[string]any{"id": newID(), "body": "into the agency?"})
	e.must(404, a, "", "POST", "/personal/conversations/"+work+"/read", map[string]any{"seq": 1})
	e.must(404, a, "", "PATCH", "/personal/conversations/"+work, map[string]any{"muted": true})
	e.must(404, a, "", "POST", "/personal/conversations/"+work+"/members", map[string]any{"remove": []string{a}})
	e.must(404, a, "", "PATCH", "/personal/messages/"+workMsg, map[string]any{"body": "changed from Personal"})
	e.must(404, a, "", "DELETE", "/personal/messages/"+workMsg, nil)
	e.must(404, b, "", "PUT", "/personal/messages/"+workMsg+"/reactions/👍", nil)
	e.must(404, b, "", "POST", "/personal/messages/"+workMsg+"/vote", map[string]any{"option": 0})
	// ...even when the app names the agency: the route decides the database, never a header.
	e.must(404, a, org, "GET", "/personal/conversations/"+work, nil)
	if got := conversationIDs(e.must(200, a, org, "GET", "/personal/conversations", nil)["conversations"]); has(got, work) || !has(got, own) {
		t.Fatalf("Personal with an agency named lists %v", got)
	}

	// A personal conversation is not found from inside the agency, by any route.
	e.must(404, a, org, "GET", "/conversations/"+own, nil)
	e.must(404, a, org, "GET", "/conversations/"+own+"/messages", nil)
	e.must(404, a, org, "POST", "/conversations/"+own+"/messages", map[string]any{"id": newID(), "body": "into Personal?"})
	e.must(404, a, org, "POST", "/conversations/"+own+"/read", map[string]any{"seq": 1})
	e.must(404, a, org, "PATCH", "/conversations/"+own, map[string]any{"muted": true})
	e.must(404, a, org, "POST", "/conversations/"+own+"/members", map[string]any{"remove": []string{a}})
	e.must(404, a, org, "PATCH", "/messages/"+ownMsg, map[string]any{"body": "changed from the agency"})
	e.must(404, a, org, "DELETE", "/messages/"+ownMsg, nil)
	e.must(404, b, org, "PUT", "/messages/"+ownMsg+"/reactions/👍", nil)
	e.must(404, b, org, "POST", "/messages/"+ownMsg+"/vote", map[string]any{"option": 0})
	if got := conversationIDs(e.must(200, a, org, "GET", "/conversations", nil)["conversations"]); has(got, own) || !has(got, work) {
		t.Fatalf("the agency lists %v", got)
	}

	// Search stays in the space it is asked from.
	if got := e.must(200, b, "", "GET", "/personal/messages/search?q=words", nil)["messages"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != ownMsg {
		t.Fatalf("search in Personal found %v", got)
	}
	if got := e.must(200, b, org, "GET", "/messages/search?q=words", nil)["messages"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != workMsg {
		t.Fatalf("search in the agency found %v", got)
	}

	// Live updates: a personal one waits in the personal database's outbox and names no agency; the agency's outbox never hears of it.
	ctx := context.Background()
	var personalRows, withOrg int
	if err := e.personalAdmin.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE payload->'data' ? 'org_id' OR payload->'data'->>'space' IS DISTINCT FROM 'personal') FROM personal.outbox`).Scan(&personalRows, &withOrg); err != nil {
		t.Fatal(err)
	}
	if personalRows == 0 || withOrg > 0 {
		t.Fatalf("personal outbox: %d rows, %d naming an agency or another space", personalRows, withOrg)
	}
	for _, r := range e.outbox() {
		if r.payload["data"].(map[string]any)["conversation_id"] == own {
			t.Fatalf("the agency's outbox carries a personal chat's update: %v", r.payload)
		}
	}
}

func TestPersonalChatsNeedASharedAgencyAndAConfirmedEmail(t *testing.T) {
	e := newPersonalEnv(t)
	a, b, stranger := newID(), newID(), newID()
	e.agencyOf(a, b)
	e.agencyOf(stranger)

	out := e.must(403, a, "", "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{stranger}})
	if code := out["error"].(map[string]any)["code"]; code != "request_needed" {
		t.Fatalf("a stranger: code %v", code)
	}
	e.must(403, a, "", "POST", "/personal/conversations", map[string]any{"kind": "group", "title": "Mixed", "member_ids": []string{b, stranger}})

	e.unconfirmed[a] = true
	e.must(403, a, "", "GET", "/personal/conversations", nil)
	e.unconfirmed[a] = false

	// A personal group holds at most 50 people (D60).
	many := []string{}
	for range maxPersonalGroup {
		many = append(many, newID())
	}
	e.agencyOf(append(many, a)...)
	e.must(400, a, "", "POST", "/personal/conversations", map[string]any{"kind": "group", "title": "Too many", "member_ids": many})

	// The server refuses a lead card or a lead's location in a personal chat (D36).
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.must(400, a, "", "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "look", "lead_id": newID()})
	e.must(400, a, "", "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "here", "location": map[string]any{"lat": 1, "lng": 2}})
	e.must(400, a, "", "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "all", "mention_groups": []string{"everyone"}})
}

func TestPersonalChatsBelongToThePeopleNotTheAgency(t *testing.T) {
	e := newPersonalEnv(t)
	a, b := newID(), newID()
	org := e.agencyOf(a, b)
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "before")
	// Leaving the agency they met in does not touch their personal chat (D42).
	e.rules.leave(org, b)
	e.sendPersonal(b, id, "after")
	if got := e.must(200, a, "", "GET", "/personal/conversations/"+id+"/messages", nil)["messages"].([]any); len(got) != 2 {
		t.Fatalf("the personal chat after leaving the agency has %d messages, want 2", len(got))
	}
}

func TestRowSecurityKeepsPersonalChatsToTheirMembers(t *testing.T) {
	e := newPersonalEnv(t)
	a, b, outsider := newID(), newID(), newID()
	e.agencyOf(a, b)
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "between us")

	// Straight to the database as someone else: nothing to see, and nothing they can write, whatever the query says.
	ctx := context.Background()
	tx, err := e.s.personal.begin(ctx, scope{userID: outsider})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, table := range []string{"conversations", "members", "messages", "reactions", "polls", "poll_votes"} {
		var n int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("an outsider sees %d rows of %s", n, table)
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO messages (id, conversation_id, seq, sender_id, body) VALUES (gen_random_uuid(), $1, 99, cw_user(), 'let me in')`, id)
	if err == nil || !strings.Contains(err.Error(), "row-level security") {
		t.Fatalf("an outsider wrote into a personal chat: %v", err)
	}
}

func TestLeavingAnAgencyTakesPeopleOutOfItsChats(t *testing.T) {
	e := newEnv(t)
	a, b, c := newID(), newID(), newID()
	org := e.agencyOf(a, b, c)
	// b starts the direct chat, so when a comes back the chat is not theirs by having started it.
	direct := e.must(201, b, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{a}})["id"].(string)
	e.send(b, org, direct, "before a left")
	group := e.must(201, a, org, "POST", "/conversations", map[string]any{"kind": "group", "title": "Desk", "member_ids": []string{b, c}})["id"].(string)

	e.rules.leave(org, a)
	// The next request in the agency brings its conversations in step: a is out of the direct chat and the group, which passes on.
	members := func(id string) map[string]string {
		out := map[string]string{}
		for _, x := range e.must(200, b, org, "GET", "/conversations/"+id, nil)["members"].([]any) {
			out[x.(map[string]any)["user_id"].(string)] = x.(map[string]any)["role"].(string)
		}
		return out
	}
	if m := members(direct); m[a] != "" {
		t.Fatalf("a is still in the direct chat after leaving the agency: %v", m)
	}
	if m := members(group); m[a] != "" || (m[b] != "owner" && m[c] != "owner") {
		t.Fatalf("the group after its owner left the agency: %v", m)
	}

	// Back in the agency, the direct chat with b is the same chat, history and all.
	e.rules.join(org, a)
	again := e.must(200, a, org, "POST", "/conversations", map[string]any{"kind": "direct", "member_ids": []string{b}})
	if again["id"] != direct {
		t.Fatalf("a's direct chat with b after coming back: %v, want %v", again["id"], direct)
	}
	if got := e.must(200, a, org, "GET", "/conversations/"+direct+"/messages", nil)["messages"].([]any); len(got) != 1 {
		t.Fatalf("a sees %d messages after coming back, want 1", len(got))
	}
	// The group does not take them back by itself.
	e.must(404, a, org, "GET", "/conversations/"+group, nil)
}

func TestPersonalChatsAreOffWithoutTheirDatabase(t *testing.T) {
	e := newEnv(t)
	a := newID()
	e.agencyOf(a)
	out := e.must(404, a, "", "GET", "/personal/conversations", nil)
	if code := out["error"].(map[string]any)["code"]; code != "personal_off" {
		t.Fatalf("personal chats without their database: code %v", code)
	}
}

// A personal group's owner names admins, who add and remove people but never the owner; an owner who leaves hands the group to an
// admin first (D73). And only a message's sender can change it, even straight in the database (CRM-01 review).
func TestPersonalGroupAdminsAndOwnMessages(t *testing.T) {
	e := newPersonalEnv(t)
	owner, admin, c, d := newID(), newID(), newID(), newID()
	e.agencyOf(owner, admin, c, d)
	gid := e.personalChat(owner, map[string]any{"kind": "group", "title": "Friends", "member_ids": []string{c, admin}})["id"].(string)
	role := func(path string, as string, want int, r string) {
		t.Helper()
		e.must(want, as, "", "PUT", "/personal/conversations/"+gid+"/members/"+path+"/role", map[string]any{"role": r})
	}
	e.must(403, admin, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"add": []string{d}})
	role(admin, c, 403, "admin")
	role(owner, owner, 400, "admin")
	role(admin, owner, 400, "boss")
	role(admin, owner, 200, "admin")
	e.must(200, admin, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"add": []string{d}})
	e.must(200, admin, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{d}})
	e.must(403, admin, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{owner}})
	e.must(403, c, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{admin}})

	// The owner leaves: the admin, who joined after c, takes the group.
	m := e.sendPersonal(c, gid, "mine")
	e.must(200, owner, "", "POST", "/personal/conversations/"+gid+"/members", map[string]any{"remove": []string{owner}})
	roles := map[string]any{}
	for _, x := range e.must(200, c, "", "GET", "/personal/conversations/"+gid, nil)["members"].([]any) {
		roles[x.(map[string]any)["user_id"].(string)] = x.(map[string]any)["role"]
	}
	if roles[admin] != "owner" || roles[c] != "member" {
		t.Fatalf("after the owner left: %v", roles)
	}

	// Someone else's message: refused by the service, and by the database itself.
	e.must(403, admin, "", "PATCH", "/personal/messages/"+m["id"].(string), map[string]any{"body": "changed"})
	ctx := context.Background()
	tx, err := e.s.personal.begin(ctx, scope{userID: admin})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `UPDATE messages SET body = 'changed' WHERE id = $1`, m["id"]); err == nil || !strings.Contains(err.Error(), "only its sender") {
		t.Fatalf("a member changed someone else's message in the database: %v", err)
	}
}
