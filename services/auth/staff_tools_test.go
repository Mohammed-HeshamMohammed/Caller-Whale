package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Staff change many records at once, all or none, and write one about each of many agencies.
func TestManyRecordsAtOnce(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support", "viewer@example.com": "viewer"})
	owner, support, viewer := token["owner@example.com"], token["support@example.com"], token["viewer@example.com"]
	other := "7e57ab1e-0000-4000-8000-000000000001"
	if a := w.call("POST", "/v1/admin/records", map[string]any{"kind": "task", "title": "Call them", "org_ids": []string{mgmtOrg, other, other}}, support); a.status != 201 {
		t.Fatalf("a task about two agencies: %d %v", a.status, a.body)
	}
	if n := w.count("SELECT count(*) FROM staff_records WHERE kind = 'task'"); n != 2 {
		t.Fatalf("%d tasks, want one for each agency", n)
	}
	if a := w.call("POST", "/v1/admin/records", map[string]any{"kind": "task", "title": "x", "org_ids": []string{mgmtOrg, "nonsense"}}, support); a.status != 400 || w.count("SELECT count(*) FROM staff_records WHERE title = 'x'") != 0 {
		t.Errorf("one bad agency: %d", a.status)
	}
	ids := func(kind string) (out []string) {
		a := w.call("GET", "/v1/admin/records?kind="+kind, nil, owner)
		for _, r := range a.body["records"].([]any) {
			out = append(out, r.(map[string]any)["id"].(string))
		}
		return out
	}
	bulk := func(tok string, body map[string]any) int {
		return w.call("POST", "/v1/admin/records/bulk", body, tok).status
	}
	tasks := ids("task")
	if a := w.call("POST", "/v1/admin/records", map[string]any{"kind": "contract", "title": "Signed", "org_id": mgmtOrg}, owner); a.status != 201 {
		t.Fatal("a contract")
	}
	contract := ids("contract")[0]
	for name, c := range map[string]struct {
		tok  string
		body map[string]any
		want int
	}{
		"a viewer":                    {viewer, map[string]any{"ids": tasks, "status": "done"}, 403},
		"nothing to change":           {support, map[string]any{"ids": tasks}, 400},
		"no such record":              {support, map[string]any{"ids": []string{tasks[0], "gone"}, "status": "done"}, 404},
		"support, with a contract":    {support, map[string]any{"ids": []string{tasks[0], contract}, "due_at": now() + 9}, 403},
		"a step across kinds":         {owner, map[string]any{"ids": []string{tasks[0], contract}, "status": "done"}, 400},
		"a step the kind has not got": {owner, map[string]any{"ids": tasks, "status": "won"}, 400},
	} {
		if got := bulk(c.tok, c.body); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
	if n := w.count("SELECT count(*) FROM staff_records WHERE closed OR due_at > 0"); n != 0 {
		t.Fatalf("%d changed by what was refused", n)
	}
	if bulk(support, map[string]any{"ids": tasks, "status": "done"}) != 200 || len(ids("task")) != 0 {
		t.Error("finishing both")
	}
	if n := w.count("SELECT count(*) FROM staff_record_notes WHERE note LIKE 'Changed step: open to done%'"); n != 2 {
		t.Errorf("%d notes", n)
	}
}

// The founders get one email a week, on a Monday; one that cannot be sent is tried again.
func TestTheFoundersWeek(t *testing.T) {
	w, _, _ := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	if a, b := weekOf(time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)), weekOf(time.Date(2026, 12, 6, 23, 0, 0, 0, time.UTC)); a != "2026-11-30" || b != a {
		t.Errorf("the week: %s %s", a, b)
	}
	lines, err := w.s.weekLines(context.Background())
	if err != nil || !strings.Contains(lines[0], "New accounts: 1.") {
		t.Fatalf("%v %v", lines, err)
	}
	sent := func() (n int) {
		w.mail.mu.Lock()
		defer w.mail.mu.Unlock()
		for _, tpl := range w.mail.templates {
			if tpl == "staff_alert" {
				n++
			}
		}
		return n
	}
	// As if a week was told before, so any day of this one counts; before 07:00 on a Monday it waits.
	if _, err := w.s.db.Exec(context.Background(), `INSERT INTO staff_marks (name, at) VALUES ('week:2020-01-06', 1)`); err != nil {
		t.Fatal(err)
	}
	w.s.weeklyEmail(context.Background())
	w.s.weeklyEmail(context.Background())
	want := 1
	if at := time.Now().UTC(); at.Weekday() == time.Monday && at.Hour() < 7 {
		want = 0
	}
	if n := sent(); n != want {
		t.Errorf("%d emails, want %d", n, want)
	}
}

// Owners are asked after a month and not again for three; the answer is the staff's to follow up.
func TestTheSurvey(t *testing.T) {
	w, fake, _ := lifecycleWorld(t)
	owner, caller := w.stepped("boss@example.com").access(), w.confirmed("caller@example.com").access()
	fake.mu.Lock()
	fake.joined[w.idOf("caller@example.com")] = true
	fake.owner = w.idOf("boss@example.com")
	fake.mu.Unlock()
	path := "/v1/orgs/" + flowOrg + "/survey"
	due := func() any { return w.call("GET", path, nil, owner).body["due"] }
	if due() != false {
		t.Error("a new account is asked")
	}
	if a := w.call("POST", path, map[string]any{"score": 3}, owner); a.status != 409 {
		t.Errorf("an answer nobody asked for: %d", a.status)
	}
	if _, err := w.s.db.Exec(context.Background(), `UPDATE users SET created_at = $1`, now()-40*86_400); err != nil {
		t.Fatal(err)
	}
	if due() != true {
		t.Fatal("not asked after a month")
	}
	if a := w.call("GET", path, nil, caller); a.status != 403 {
		t.Errorf("a caller is asked: %d", a.status)
	}
	if a := w.call("POST", path, map[string]any{"score": 11}, owner); a.status != 400 {
		t.Errorf("11 of 10: %d", a.status)
	}
	if a := w.call("POST", path, map[string]any{"score": 3, "why": "Too slow"}, owner); a.status != 200 {
		t.Fatalf("answering: %d %v", a.status, a.body)
	}
	if n := w.count(`SELECT count(*) FROM staff_records WHERE kind = 'survey' AND fields->>'score' = '3' AND due_at > $1`, now()); n != 1 {
		t.Errorf("%d answers kept", n)
	}
	if a := w.call("POST", path, map[string]any{"score": 9}, owner); a.status != 409 || due() != false {
		t.Errorf("asked again: %d", a.status)
	}
	lines, err := w.s.weekLines(context.Background())
	if err != nil || !strings.Contains(strings.Join(lines, " "), "3.0 out of 10") {
		t.Errorf("the week: %v %v", lines, err)
	}
}

// Support writes help articles that everyone reads; a viewer writes none.
func TestHelpArticles(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"support@example.com": "support", "viewer@example.com": "viewer"})
	put := func(tok, slug, title string) int {
		return w.call("PUT", "/v1/admin/help-articles/"+slug, map[string]any{"topic": "Calls", "title": title, "body": "One.\n\nTwo."}, tok).status
	}
	if put(token["viewer@example.com"], "call", "x") != 403 || put("", "call", "x") != 401 || put(token["support@example.com"], "Not_OK", "x") != 400 || put(token["support@example.com"], "call", " ") != 400 {
		t.Error("an article was saved wrongly")
	}
	if put(token["support@example.com"], "call", "Calling") != 200 || put(token["support@example.com"], "call", "Calling leads") != 200 {
		t.Fatal("saving")
	}
	list := w.call("GET", "/v1/help-articles", nil, "").body["articles"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["title"] != "Calling leads" {
		t.Errorf("read by anyone: %v", list)
	}
	// A hidden one is named by its address for everyone, so the help page leaves it out, but its words are for the staff (CRM-47).
	if w.call("PUT", "/v1/admin/help-articles/draft-pricing", map[string]any{"topic": "Billing", "title": "New prices", "body": "Not yet public.", "hidden": true}, token["support@example.com"]).status != 200 {
		t.Fatal("saving a hidden one")
	}
	raw, _ := json.Marshal(w.call("GET", "/v1/help-articles", nil, "").body)
	if strings.Contains(string(raw), "Not yet public") || strings.Contains(string(raw), "New prices") || !strings.Contains(string(raw), `"slug":"draft-pricing"`) || strings.Contains(string(raw), `"Billing"`) ||
		strings.Index(string(raw), `"slug":"draft-pricing"`) < strings.Index(string(raw), `"slug":"call"`) || strings.Count(string(raw), "updated_at") != 1 {
		t.Errorf("a hidden article read by anyone: %s", raw)
	}
	if a := w.call("GET", "/v1/admin/help-articles", nil, ""); a.status != 401 {
		t.Errorf("the staff list without signing in: %d", a.status)
	}
	raw, _ = json.Marshal(w.call("GET", "/v1/admin/help-articles", nil, token["viewer@example.com"]).body)
	if !strings.Contains(string(raw), "Not yet public") {
		t.Errorf("the staff list: %s", raw)
	}
	if a := w.call("DELETE", "/v1/admin/help-articles/call", nil, token["support@example.com"]); a.status != 200 {
		t.Errorf("removing: %d", a.status)
	}
}

// A drafted answer is made from the conversation and only given to the staff; it is off without its settings and never sent by itself.
func TestDraftingAReply(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "viewer@example.com": "viewer"})
	var chat string
	if err := w.s.db.QueryRow(context.Background(), `INSERT INTO support_threads (org_id, opened_by, subject) VALUES ($1, $2, 'Importing') RETURNING id::text`, mgmtOrg, w.idOf("viewer@example.com")).Scan(&chat); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.db.Exec(context.Background(), `INSERT INTO support_messages (thread_id, author_id, from_staff, body) VALUES ($1, $2, false, 'Where do I import?')`, chat, w.idOf("viewer@example.com")); err != nil {
		t.Fatal(err)
	}
	draft := func(tok string) answer {
		return w.call("POST", "/v1/admin/support-chats/"+chat+"/draft", map[string]any{"help": "Import: choose Import."}, tok)
	}
	if a := draft(token["owner@example.com"]); a.status != 503 {
		t.Errorf("without its settings: %d", a.status)
	}
	var asked struct{ Task, Facts string }
	ai := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer agent" {
			rw.WriteHeader(401)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&asked)
		_, _ = rw.Write([]byte(`{"text":"Open Import."}`))
	}))
	defer ai.Close()
	w.s.cfg.assistantURL, w.s.cfg.assistantToken = ai.URL, "agent"
	if a := draft(token["viewer@example.com"]); a.status != 403 {
		t.Errorf("a viewer: %d", a.status)
	}
	if a := draft(token["owner@example.com"]); a.status != 200 || a.body["text"] != "Open Import." {
		t.Fatalf("the draft: %d %v", a.status, a.body)
	}
	if asked.Task != "support_reply" || !strings.Contains(asked.Facts, "Customer: Where do I import?") || !strings.Contains(asked.Facts, "choose Import") {
		t.Errorf("asked with: %+v", asked)
	}
	if n := w.count(`SELECT count(*) FROM support_messages`); n != 1 {
		t.Error("the draft was sent")
	}
	// As it is written: the pieces, then the whole draft; one that breaks off says so and is not counted as a draft.
	for end, want := range map[string]string{
		`data: {"text":"Open Import.","usage":{"cost_micros":5}}` + "\n\n": `data: {"text":"Open Import."}`,
		`data: {"error":{"message":"x"}}` + "\n\n":                         `data: {"error":"The assistant did not answer. Try again in a moment."}`,
		"": `data: {"error":"The assistant did not answer. Try again in a moment."}`,
	} {
		writing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Content-Type", "text/event-stream")
			_, _ = rw.Write([]byte("data: {\"more\":\"Open \"}\n\n" + end))
		}))
		w.s.cfg.assistantURL = writing.URL
		before := w.count(`SELECT count(*) FROM access_log WHERE action = 'staff.reply_drafted'`)
		req := httptest.NewRequest("POST", "/v1/admin/support-chats/"+chat+"/draft", strings.NewReader(`{"help":"","stream":true}`))
		req.Header.Set("Authorization", "Bearer "+token["owner@example.com"])
		rec := httptest.NewRecorder()
		w.h.ServeHTTP(rec, req)
		writing.Close()
		if got := strings.TrimSpace(rec.Body.String()); rec.Header().Get("Content-Type") != "text/event-stream" || got != "data: {\"more\":\"Open \"}\n\n"+want {
			t.Errorf("as it is written: %q", got)
		}
		if made := w.count(`SELECT count(*) FROM access_log WHERE action = 'staff.reply_drafted'`) - before; (made == 1) != strings.Contains(want, "text") {
			t.Errorf("%d drafts counted for %q", made, want)
		}
	}
	w.s.cfg.assistantURL = ai.URL
	// A long conversation is cut from its oldest end: the message being answered is always in the draft (CRM-47).
	for i := 0; i < 9; i++ {
		if _, err := w.s.db.Exec(context.Background(), `INSERT INTO support_messages (thread_id, author_id, from_staff, body, created_at) VALUES ($1, $2, false, $3, now() + $4 * interval '1 second')`,
			chat, w.idOf("viewer@example.com"), strings.Repeat("é", 1000), i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.s.db.Exec(context.Background(), `INSERT INTO support_messages (thread_id, author_id, from_staff, body, created_at) VALUES ($1, $2, false, 'And how do I export?', now() + interval '1 minute')`, chat, w.idOf("viewer@example.com")); err != nil {
		t.Fatal(err)
	}
	if a := draft(token["owner@example.com"]); a.status != 200 || !strings.Contains(asked.Facts, "Customer: And how do I export?") {
		t.Errorf("the newest message was cut: %d", a.status)
	}
	if a := w.call("GET", "/v1/admin/settings-check", nil, token["viewer@example.com"]); a.status != 403 {
		t.Errorf("a viewer reads the settings: %d", a.status)
	}
	raw, _ := json.Marshal(w.call("GET", "/v1/admin/settings-check", nil, token["owner@example.com"]).body)
	if !strings.Contains(string(raw), "AUTH_ASSISTANT_URL") || strings.Contains(string(raw), ai.URL) {
		t.Errorf("the settings: %s", raw)
	}
}

// TestTheSettingsCheckGathersEveryService: staff see every service's missing settings on one page (CRM-48): auth's own, the notification
// service's and messaging's, asked with the tokens auth holds, and crm-core's list, which already carries the private services. One that
// cannot be asked is named with why, and no value is shown.
func TestTheSettingsCheckGathersEveryService(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	answer := func(want, body string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+want || r.URL.Path == "" {
				rw.WriteHeader(401)
				return
			}
			_, _ = rw.Write([]byte(body))
		}))
	}
	notify := answer("mail", `{"service":"notifications","settings":[{"names":["NOTIFY_SES"],"set":false,"without":"No email."}]}`)
	defer notify.Close()
	crm := answer("crm", `{"services":[{"service":"crm-core","settings":[]},{"service":"assistant","settings":[{"names":["OPENROUTER_API_KEY"],"set":false,"without":"No AI."}]}]}`)
	defer crm.Close()
	chats := answer("other", `{}`)
	defer chats.Close()
	w.s.cfg.notifyURL, w.s.cfg.notifyToken = notify.URL, "mail"
	w.s.cfg.crmURL, w.s.cfg.crmAgencyDataToken = crm.URL, "crm"
	w.s.cfg.messagingURL, w.s.cfg.messagingToken = chats.URL, "chat,old"
	a := w.call("GET", "/v1/admin/settings-check", nil, token["owner@example.com"])
	if a.status != 200 {
		t.Fatalf("the check: %d %v", a.status, a.body)
	}
	got := map[string]map[string]any{}
	list, _ := a.body["services"].([]any)
	for _, x := range list {
		m := x.(map[string]any)
		got[m["service"].(string)] = m
	}
	for _, name := range []string{"auth", "notifications", "messaging", "crm-core", "assistant"} {
		if got[name] == nil {
			t.Errorf("%s is missing: %v", name, list)
		}
	}
	if got["messaging"]["error"] != "It answered 401." {
		t.Errorf("messaging asked with the current token only, which it refused: %v", got["messaging"])
	}
	raw, _ := json.Marshal(a.body)
	if !strings.Contains(string(raw), "NOTIFY_SES") || !strings.Contains(string(raw), "OPENROUTER_API_KEY") || a.body["settings"] == nil {
		t.Errorf("the settings: %s", raw)
	}
	for _, secret := range []string{`"mail"`, `"crm"`, "chat,old"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("a token is shown: %s", secret)
		}
	}
}
