package main

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// Message requests, blocks, reports and limits in personal chats (build step 7, CRM-02).

func code(out map[string]any) any {
	if e, ok := out["error"].(map[string]any); ok {
		return e["code"]
	}
	return nil
}

// mustCode is must for a refusal, also checking its code.
func (e *env) mustCode(want int, wantCode, user, method, path string, body any) map[string]any {
	e.t.Helper()
	out := e.must(want, user, "", method, path, body)
	if code(out) != wantCode {
		e.t.Fatalf("%s %s as %s: code %v, want %s", method, path, user[:4], code(out), wantCode)
	}
	return out
}

func (e *env) requests(user string) []any {
	e.t.Helper()
	return e.must(200, user, "", "GET", "/personal/requests", nil)["requests"].([]any)
}

func TestStrangersSendARequestFirst(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b := newID(), newID()
	e.agencyOf(a)
	e.agencyOf(b)

	c := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})
	id := c["id"].(string)
	if w := ids(c["waiting_for"]); len(w) != 1 || w[0] != b {
		t.Fatalf("the asker's chat waits for %v, want the other person", w)
	}
	// Until the first message, and after it until they accept, the other person is not in the conversation.
	e.must(404, b, "", "GET", "/personal/conversations/"+id, nil)
	e.sendPersonal(a, id, "Hi, we met at the expo. https://example.com")
	e.mustCode(403, "request_waiting", a, "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "Hello?"})
	e.must(404, b, "", "GET", "/personal/conversations/"+id+"/messages", nil)
	if has(conversationIDs(e.must(200, b, "", "GET", "/personal/conversations", nil)["conversations"]), id) {
		t.Fatal("a request is in the asked person's list of chats")
	}

	// The asked person reads who asked and the first message as plain text (D190).
	list := e.requests(b)
	if len(list) != 1 {
		t.Fatalf("%d requests, want 1", len(list))
	}
	r := list[0].(map[string]any)
	if r["first_message"] != "Hi, we met at the expo. https://example.com" || r["plain_text"] != true || r["from"].(map[string]any)["user_id"] != a {
		t.Fatalf("the request reads %v", r)
	}
	// Starting a chat with someone who asked points to the request.
	e.mustCode(409, "request_waiting", b, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{a}})

	accepted := e.must(200, b, "", "POST", "/personal/requests/"+r["id"].(string)+"/accept", nil)
	if accepted["id"] != id || accepted["unread"] != float64(1) {
		t.Fatalf("accepting answers %v", accepted)
	}
	e.sendPersonal(b, id, "Good to hear from you")
	e.sendPersonal(a, id, "Likewise")
	if got := e.must(200, b, "", "GET", "/personal/conversations/"+id+"/messages", nil)["messages"].([]any); len(got) != 3 {
		t.Fatalf("after accepting there are %d messages, want 3", len(got))
	}
	if len(e.requests(b)) != 0 {
		t.Fatal("an accepted request is still waiting")
	}
	if w := ids(e.personalConversation(a, id)["waiting_for"]); len(w) != 0 {
		t.Fatalf("after accepting the chat still waits for %v", w)
	}
	// Having a chat, they now know each other: a group brings them in at once.
	g := e.personalChat(a, map[string]any{"kind": "group", "title": "Expo", "member_ids": []string{b}})
	if len(ids(g["waiting_for"])) != 0 || len(g["members"].([]any)) != 2 {
		t.Fatalf("a group with someone known: %v", g)
	}
}

func TestADeclinedRequestLooksStillWaiting(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b := newID(), newID()
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "Hello")
	r := e.requests(b)[0].(map[string]any)
	e.must(200, b, "", "POST", "/personal/requests/"+r["id"].(string)+"/decline", nil)

	// The asker sees exactly what they saw before (D192); the person who declined sees nothing.
	if w := ids(e.personalConversation(a, id)["waiting_for"]); len(w) != 1 || w[0] != b {
		t.Fatalf("after a decline the asker's chat waits for %v", w)
	}
	e.mustCode(403, "request_waiting", a, "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "Hello?"})
	if again := e.must(200, a, "", "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{b}}); again["id"] != id {
		t.Fatalf("asking again made %v", again["id"])
	}
	if len(e.requests(b)) != 0 {
		t.Fatal("a declined request is still listed")
	}
	e.must(404, b, "", "GET", "/personal/conversations/"+id, nil)
	e.must(404, b, "", "POST", "/personal/requests/"+r["id"].(string)+"/accept", nil)
}

func TestWhoCanMessageMe(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, mate, stranger := newID(), newID(), newID()
	e.agencyOf(a, mate)

	// "Only people in my agencies": strangers are refused, people in an agency together come in.
	e.people.set(a, "agencies")
	e.mustCode(403, "not_taking", stranger, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{a}})
	e.personalChat(mate, map[string]any{"kind": "direct", "member_ids": []string{a}})

	// "Nobody": no new personal chat, not even from the agency.
	other := newID()
	e.rules.join(e.agencyOf(other), a)
	e.people.set(a, "nobody")
	e.mustCode(403, "not_taking", other, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{a}})
	e.mustCode(403, "not_taking", mate, "POST", "/personal/conversations", map[string]any{"kind": "group", "title": "Lunch", "member_ids": []string{a, other}})

	// A closed account cannot be reached at all.
	e.people.disabled[stranger] = true
	e.must(400, mate, "", "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{stranger}})
}

func TestABlockClosesEveryRoute(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b, c, d := newID(), newID(), newID(), newID()
	e.agencyOf(a, b, c)
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "before")

	// d, a stranger, has a request waiting for b.
	dChat := e.personalChat(d, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(d, dChat, "hi")

	out := e.must(200, b, "", "PUT", "/personal/blocks/"+a, nil)
	if out["shared_agency"] != true || out["note"] == nil {
		t.Fatalf("blocking someone from a shared agency says %v", out)
	}
	e.must(200, b, "", "PUT", "/personal/blocks/"+d, nil)
	if len(e.requests(b)) != 0 {
		t.Fatal("a blocked person's request is still listed")
	}

	// The person blocked is told they cannot message (D31); the one who blocked, that they did.
	e.mustCode(403, "blocked", a, "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "during"})
	e.mustCode(403, "you_blocked", b, "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "during"})
	if cv := e.personalConversation(a, id); cv["blocked"] != true || cv["you_blocked"] != false {
		t.Fatalf("the blocked person's chat says %v / %v", cv["blocked"], cv["you_blocked"])
	}
	if cv := e.personalConversation(b, id); cv["you_blocked"] != true {
		t.Fatalf("the blocker's chat says you_blocked %v", cv["you_blocked"])
	}
	// No new route either: a group with each other, or a third person's new group with both (D34).
	e.mustCode(403, "blocked", a, "POST", "/personal/conversations", map[string]any{"kind": "group", "title": "Us", "member_ids": []string{b, c}})
	e.must(403, c, "", "POST", "/personal/conversations", map[string]any{"kind": "group", "title": "All three", "member_ids": []string{a, b}})
	g := e.personalChat(c, map[string]any{"kind": "group", "title": "Two of us", "member_ids": []string{a}})["id"].(string)
	e.must(403, c, "", "POST", "/personal/conversations/"+g+"/members", map[string]any{"add": []string{b}})
	if blocks := e.must(200, b, "", "GET", "/personal/blocks", nil)["blocks"].([]any); len(blocks) != 2 {
		t.Fatalf("b lists %d blocks, want 2", len(blocks))
	}
	if blocks := e.must(200, a, "", "GET", "/personal/blocks", nil)["blocks"].([]any); len(blocks) != 0 {
		t.Fatalf("the blocked person sees %d blocks", len(blocks))
	}

	// Unblocking brings the old conversation back; what was tried during the block was never kept (D35).
	e.must(200, b, "", "DELETE", "/personal/blocks/"+a, nil)
	e.sendPersonal(a, id, "after")
	got := e.must(200, b, "", "GET", "/personal/conversations/"+id+"/messages", nil)["messages"].([]any)
	if len(got) != 2 || got[0].(map[string]any)["body"] != "before" || got[1].(map[string]any)["body"] != "after" {
		t.Fatalf("after unblocking the chat holds %v", got)
	}
}

func TestBlockedPeopleInAGroupHideEachOther(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b, c := newID(), newID(), newID()
	e.agencyOf(a, b, c)
	g := e.personalChat(c, map[string]any{"kind": "group", "title": "Three", "member_ids": []string{a, b}})["id"].(string)
	e.must(200, b, "", "PUT", "/personal/blocks/"+a, nil)

	// Both stay; each one's messages are hidden from the other, and nobody else is told (D32).
	e.sendPersonal(a, g, "from a")
	e.sendPersonal(b, g, "from b")
	hidden := func(viewer string) map[string]bool {
		out := map[string]bool{}
		for _, m := range e.must(200, viewer, "", "GET", "/personal/conversations/"+g+"/messages", nil)["messages"].([]any) {
			msg := m.(map[string]any)
			if msg["kind"] == "text" {
				out[msg["body"].(string)] = msg["hidden"].(bool)
			}
		}
		return out
	}
	if h := hidden(b); !h["from a"] || h["from b"] {
		t.Fatalf("the blocker sees hidden %v", h)
	}
	if h := hidden(a); !h["from b"] || h["from a"] {
		t.Fatalf("the blocked person sees hidden %v", h)
	}
	if h := hidden(c); h["from a"] || h["from b"] {
		t.Fatalf("someone else sees hidden %v", h)
	}
}

func TestPersonalChatLimits(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b := newID(), newID()
	e.agencyOf(a, b)
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)

	// 30 messages a minute (D60).
	for range messagesAMinute {
		e.sendPersonal(a, id, "quick")
	}
	e.mustCode(429, "slow_down", a, "POST", "/personal/conversations/"+id+"/messages", map[string]any{"id": newID(), "body": "one more"})

	// 5 requests waiting at a time.
	asker := newID()
	for range openRequestsMax {
		e.personalChat(asker, map[string]any{"kind": "direct", "member_ids": []string{newID()}})
	}
	e.mustCode(429, "requests_limit", asker, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{newID()}})

	// 20 new people a day, people one knows included.
	busy := newID()
	mates := []string{}
	for range newPeopleADay + 1 {
		mates = append(mates, newID())
	}
	e.agencyOf(append(mates, busy)...)
	for _, m := range mates[:newPeopleADay] {
		e.personalChat(busy, map[string]any{"kind": "direct", "member_ids": []string{m}})
	}
	e.mustCode(429, "new_people_limit", busy, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{mates[newPeopleADay]}})
	// A chat they already have is still answered.
	e.must(200, busy, "", "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{mates[0]}})
}

func TestReportsKeepACopyForStaffOnly(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b, owner, cofounder := newID(), newID(), newID(), newID()
	e.agencyOf(a, b)
	e.rules.staff[owner], e.rules.staff[cofounder] = "owner", "cofounder"
	e.firstStepOnly[owner] = true
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	var reported string
	for i := range 10 {
		m := e.sendPersonal(a, id, "message "+string(rune('0'+i)))
		if i == 4 {
			reported = m["id"].(string)
		}
	}
	e.must(400, b, "", "POST", "/personal/reports", map[string]any{"message_id": reported, "reason": "rude"})
	rep := e.must(201, b, "", "POST", "/personal/reports", map[string]any{"message_id": reported, "reason": "harassment", "note": "threats"})["report"].(map[string]any)
	again := e.must(200, b, "", "POST", "/personal/reports", map[string]any{"message_id": reported, "reason": "harassment"})["report"].(map[string]any)
	if again["id"] != rep["id"] {
		t.Fatal("the same message reported twice made two reports")
	}
	e.must(404, a, "", "POST", "/personal/reports", map[string]any{"message_id": reported, "reason": "spam"}) // one's own message

	// Only the platform owner and cofounder, with their second step (D61).
	e.mustCode(403, "not_staff", a, "GET", "/staff/personal/reports", nil)
	e.mustCode(403, "mfa_required", owner, "GET", "/staff/personal/reports", nil)
	delete(e.firstStepOnly, owner)
	people := e.must(200, owner, "", "GET", "/staff/personal/reports", nil)["people"].([]any)
	if len(people) != 1 || people[0].(map[string]any)["user_id"] != a || people[0].(map[string]any)["threat"] != true {
		t.Fatalf("the queue holds %v", people)
	}
	full := e.must(200, owner, "", "GET", "/staff/personal/reports/"+rep["id"].(string), nil)
	copied := full["copy"].([]any)
	if len(copied) != 2*reportContext+1 {
		t.Fatalf("the copy holds %d messages, want %d", len(copied), 2*reportContext+1)
	}
	var marked int
	for _, m := range copied {
		if m.(map[string]any)["reported"] == true {
			marked++
		}
	}
	if marked != 1 {
		t.Fatalf("%d messages marked as the reported one", marked)
	}
	var looks int
	if err := e.personalAdmin.QueryRow(context.Background(), `SELECT count(*) FROM personal.staff_looks WHERE staff_id = $1`, owner).Scan(&looks); err != nil {
		t.Fatal(err)
	}
	if looks != 2 {
		t.Fatalf("%d looks recorded, want 2 (the queue and the report)", looks)
	}

	// A limit stops new chats for its days; the chats the person has go on (D50).
	e.must(400, owner, "", "POST", "/staff/personal/people/"+a+"/decision", map[string]any{"decision": "limit"})
	e.must(200, owner, "", "POST", "/staff/personal/people/"+a+"/decision", map[string]any{"decision": "limit", "days": 7, "note": "threats"})
	if r := e.must(200, b, "", "GET", "/personal/reports", nil)["reports"].([]any); r[0].(map[string]any)["reviewed"] != true {
		t.Fatal("the reporter is not told the report was reviewed")
	}
	newcomer := newID()
	e.rules.join(e.agencyOf(newcomer), a)
	e.mustCode(403, "limited", a, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{newcomer}})
	e.sendPersonal(a, id, "still here")

	// One appeal, decided by the other reviewer (D89).
	standing := e.must(200, a, "", "GET", "/personal/standing", nil)["standing"].([]any)[0].(map[string]any)
	if standing["active"] != true || standing["can_appeal"] != true {
		t.Fatalf("the person's standing reads %v", standing)
	}
	e.must(200, a, "", "POST", "/personal/standing/"+standing["id"].(string)+"/appeal", map[string]any{"text": "It was a joke between friends."})
	e.must(409, a, "", "POST", "/personal/standing/"+standing["id"].(string)+"/appeal", map[string]any{"text": "Again"})
	e.must(403, owner, "", "POST", "/staff/personal/appeals/"+standing["id"].(string), map[string]any{"decision": "lifted"})
	e.must(200, cofounder, "", "POST", "/staff/personal/appeals/"+standing["id"].(string), map[string]any{"decision": "lifted"})
	e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{newcomer}})
}

func TestReportingARequestTurnsItDown(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b := newID(), newID()
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "Buy my course")
	r := e.requests(b)[0].(map[string]any)
	e.must(201, b, "", "POST", "/personal/reports", map[string]any{"request_id": r["id"], "reason": "spam"})
	if len(e.requests(b)) != 0 {
		t.Fatal("a reported request is still listed")
	}
	if w := ids(e.personalConversation(a, id)["waiting_for"]); len(w) != 1 {
		t.Fatalf("the asker's chat waits for %v: a report must look like waiting too", w)
	}
}

func TestOldRequestsAndReportCopiesGo(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	ctx := context.Background()
	a, b := newID(), newID()
	id := e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})["id"].(string)
	e.sendPersonal(a, id, "Hello?")

	// Unanswered for 30 days: the request and its chat go quietly, and a new one waits another 30 days (D191).
	if _, err := e.personalAdmin.Exec(ctx, `UPDATE personal.requests SET created_at = now() - interval '31 days'`); err != nil {
		t.Fatal(err)
	}
	if err := e.s.sweepPersonal(ctx); err != nil {
		t.Fatal(err)
	}
	if e.personalConversation(a, id) != nil {
		t.Fatal("a direct chat stuck at its request is still listed after 30 days")
	}
	if len(e.requests(b)) != 0 {
		t.Fatal("a request older than 30 days is still listed")
	}
	e.mustCode(429, "request_again_later", a, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{b}})
	if _, err := e.personalAdmin.Exec(ctx, `UPDATE personal.requests SET created_at = now() - interval '61 days'`); err != nil {
		t.Fatal(err)
	}
	e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{b}})

	// Report copies are emptied after 90 days (D12); the report itself stays.
	c, d := newID(), newID()
	e.agencyOf(c, d)
	chat := e.personalChat(c, map[string]any{"kind": "direct", "member_ids": []string{d}})["id"].(string)
	m := e.sendPersonal(c, chat, "spam spam")
	e.must(201, d, "", "POST", "/personal/reports", map[string]any{"message_id": m["id"], "reason": "spam"})
	if _, err := e.personalAdmin.Exec(ctx, `UPDATE personal.reports SET created_at = now() - interval '91 days'`); err != nil {
		t.Fatal(err)
	}
	if err := e.s.sweepPersonal(ctx); err != nil {
		t.Fatal(err)
	}
	var copies, reports int
	if err := e.personalAdmin.QueryRow(ctx, `SELECT count(copy), count(*) FROM personal.reports`).Scan(&copies, &reports); err != nil {
		t.Fatal(err)
	}
	if copies != 0 || reports != 1 {
		t.Fatalf("after 90 days: %d copies, %d reports; want 0 and 1", copies, reports)
	}
}

func TestSpamProtectionWorksFromCounts(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	ctx := context.Background()
	a, owner := newID(), newID()
	e.rules.staff[owner] = "owner"
	// 20 requests in the last 30 days, 18 of them declined or reported, all answered and gone.
	if _, err := e.personalAdmin.Exec(ctx, `INSERT INTO personal.requests (kind, user_id, asked_by, answer, created_at, removed_at)
		SELECT 'direct', gen_random_uuid(), $1, CASE WHEN n <= 18 THEN 'declined' ELSE 'accepted' END, now() - interval '2 days', now() FROM generate_series(1, 20) AS n`, a); err != nil {
		t.Fatal(err)
	}
	e.mustCode(403, "limited", a, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{newID()}})
	// The limit stays, and staff find it in their queue (D88).
	e.mustCode(403, "limited", a, "POST", "/personal/conversations", map[string]any{"kind": "direct", "member_ids": []string{newID()}})
	people := e.must(200, owner, "", "GET", "/staff/personal/reports", nil)["people"].([]any)
	if len(people) != 1 || people[0].(map[string]any)["reports"].([]any)[0].(map[string]any)["reason"] != "automatic" {
		t.Fatalf("the queue holds %v", people)
	}
	e.must(200, owner, "", "POST", "/staff/personal/people/"+a+"/decision", map[string]any{"decision": "dismiss"})
	if _, err := e.personalAdmin.Exec(ctx, `DELETE FROM personal.requests WHERE asked_by = $1`, a); err != nil {
		t.Fatal(err)
	}
	e.personalChat(a, map[string]any{"kind": "direct", "member_ids": []string{newID()}})
}

// personalConversation is the personal conversation id as user sees it in their list, or nil.
func (e *env) personalConversation(user, id string) map[string]any {
	e.t.Helper()
	for _, c := range e.must(200, user, "", "GET", "/personal/conversations", nil)["conversations"].([]any) {
		if c.(map[string]any)["id"] == id {
			return c.(map[string]any)
		}
	}
	return nil
}

// What the sign-in service asks (CRM-02 review): who is blocked either way, for people search (D34); open reports past their day,
// each reminded about once (D196). And a person can appeal their standing, never change it (D89).
func TestTheSignInServiceReadsBlocksAndOverdueReports(t *testing.T) {
	e := newPersonalEnv(t).withRequests()
	a, b, c, owner := newID(), newID(), newID(), newID()
	e.agencyOf(a, b, c)
	e.rules.staff[owner] = "owner"
	token := "messaging-and-auth-secret-32-characters-long"
	e.s.cfg.authToken = token
	ask := func(method, path, bearer string) (int, map[string]any) {
		req, _ := http.NewRequest(method, e.ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	e.must(200, a, "", "PUT", "/personal/blocks/"+b, nil)
	if status, _ := ask("GET", "/internal/v1/personal/blocks/"+b, "not-the-secret-not-the-secret-not-the-secret"); status != http.StatusUnauthorized {
		t.Fatalf("a wrong secret got %d", status)
	}
	for user, want := range map[string]string{a: b, b: a} {
		if _, out := ask("GET", "/internal/v1/personal/blocks/"+user, token); len(ids(out["user_ids"])) != 1 || ids(out["user_ids"])[0] != want {
			t.Fatalf("blocks of %s: %v", user[:4], out)
		}
	}
	if _, out := ask("GET", "/internal/v1/personal/blocks/"+c, token); len(ids(out["user_ids"])) != 0 {
		t.Fatalf("someone who blocked nobody: %v", out)
	}

	// A threat two days old is overdue; spam from yesterday is not yet; each is reminded about once.
	id := e.personalChat(c, map[string]any{"kind": "direct", "member_ids": []string{a}})["id"].(string)
	first := e.sendPersonal(c, id, "you will regret this")["id"].(string)
	second := e.sendPersonal(c, id, "buy now")["id"].(string)
	threat := e.must(201, a, "", "POST", "/personal/reports", map[string]any{"message_id": first, "reason": "harassment"})["report"].(map[string]any)["id"]
	spam := e.must(201, a, "", "POST", "/personal/reports", map[string]any{"message_id": second, "reason": "spam"})["report"].(map[string]any)["id"]
	ctx := context.Background()
	if _, err := e.personalAdmin.Exec(ctx, `UPDATE personal.reports SET created_at = now() - interval '2 days' WHERE id = $1`, threat); err != nil {
		t.Fatal(err)
	}
	if _, err := e.personalAdmin.Exec(ctx, `UPDATE personal.reports SET created_at = now() - interval '1 day' WHERE id = $1`, spam); err != nil {
		t.Fatal(err)
	}
	if _, out := ask("POST", "/internal/v1/personal/overdue-reports", token); out["reports"] != float64(1) || out["threats"] != float64(1) || out["people"] != float64(1) {
		t.Fatalf("overdue: %v", out)
	}
	if _, out := ask("POST", "/internal/v1/personal/overdue-reports", token); out["reports"] != float64(0) {
		t.Fatalf("reminded twice: %v", out)
	}

	// Limited by staff, the person appeals; they cannot lift it themselves, even straight in the database as themselves.
	e.must(200, owner, "", "POST", "/staff/personal/people/"+c+"/decision", map[string]any{"decision": "suspend"})
	standing := e.must(200, c, "", "GET", "/personal/standing", nil)["standing"].([]any)[0].(map[string]any)["id"].(string)
	e.must(200, c, "", "POST", "/personal/standing/"+standing+"/appeal", map[string]any{"text": "A mistake."})
	tx, err := e.s.personal.begin(ctx, scope{userID: c})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `UPDATE standing SET lifted_at = now() WHERE id = $1`, standing); err == nil {
		t.Fatal("the person lifted their own suspension")
	}
}
