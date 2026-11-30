package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Staff keep their work: support uses the everyday kinds, only those who manage the sensitive ones, and a viewer reads.
func TestStaffRecords(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support", "viewer@example.com": "viewer"})
	owner, support, viewer := token["owner@example.com"], token["support@example.com"], token["viewer@example.com"]
	add := func(tok string, body map[string]any) answer { return w.call("POST", "/v1/admin/records", body, tok) }
	count := func(tok, query string) int {
		t.Helper()
		a := w.call("GET", "/v1/admin/records?"+query, nil, tok)
		if a.status != 200 {
			t.Fatalf("%s: %d %v", query, a.status, a.body)
		}
		return len(a.body["records"].([]any))
	}
	task := add(support, map[string]any{"kind": "task", "title": "Call Blue Door", "org_id": mgmtOrg, "due_at": now() + 3600})
	if task.status != 201 {
		t.Fatalf("support adds a task: %d %v", task.status, task.body)
	}
	for name, c := range map[string]struct {
		tok  string
		body map[string]any
		want int
	}{
		"a viewer":               {viewer, map[string]any{"kind": "task", "title": "x"}, 403},
		"support, a contract":    {support, map[string]any{"kind": "contract", "title": "x", "org_id": mgmtOrg}, 403},
		"the owner, a contract":  {owner, map[string]any{"kind": "contract", "title": "Signed", "org_id": mgmtOrg}, 201},
		"no such kind":           {owner, map[string]any{"kind": "secret", "title": "x"}, 400},
		"no title":               {owner, map[string]any{"kind": "task", "title": " "}, 400},
		"no such step":           {owner, map[string]any{"kind": "task", "title": "x", "status": "flying"}, 400},
		"a note about no agency": {owner, map[string]any{"kind": "note", "title": "x"}, 400},
		"a traceback":            {support, map[string]any{"kind": "traceback", "title": "5125550100"}, 201},
	} {
		if a := add(c.tok, c.body); a.status != c.want {
			t.Errorf("%s: %d %v, want %d", name, a.status, a.body, c.want)
		}
	}
	// A traceback is due in a day by itself, and everything with a date is today's work.
	if n := w.count("SELECT count(*) FROM staff_records WHERE kind='traceback' AND due_at BETWEEN $1 AND $2", now()+23*3600, now()+25*3600); n != 1 {
		t.Error("a traceback has no date")
	}
	if n := count(viewer, ""); n != 2 {
		t.Errorf("today's work: %d", n)
	}
	// An agency's records leave out what support may not see.
	if a, b := count(owner, "org="+mgmtOrg), count(support, "org="+mgmtOrg); a != 2 || b != 1 {
		t.Errorf("the agency's records: owner %d, support %d", a, b)
	}
	id := task.str("id")
	if a := w.call("PUT", "/v1/admin/records/"+id, map[string]any{"title": "Call Blue Door", "status": "done", "due_at": now()}, support); a.status != 200 {
		t.Fatalf("finishing it: %d %v", a.status, a.body)
	}
	if count(support, "kind=task") != 0 || count(support, "kind=task&closed=1") != 1 {
		t.Error("a finished task is still open")
	}
	notes := w.call("POST", "/v1/admin/records/"+id+"/notes", map[string]any{"note": "They are happy"}, support)
	if list, _ := notes.body["notes"].([]any); notes.status != 200 || len(list) != 2 { // the change, and the note
		t.Errorf("notes: %d %v", notes.status, notes.body)
	}
	if a := w.call("POST", "/v1/admin/records/"+id+"/notes", map[string]any{"note": "x"}, viewer); a.status != 403 {
		t.Errorf("a viewer writes a note: %d", a.status)
	}
}

// The website's contact messages come into the sales inbox, each once.
func TestContactMessagesBecomeLeads(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"support@example.com": "support"})
	notifications := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/contact-messages" || r.Header.Get("Authorization") != "Bearer notify" {
			rw.WriteHeader(404)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"messages":[{"id":"7","name":"Dana","email":"dana@example.com","message":"We have 12 callers","at":1800000000}]}`))
	}))
	defer notifications.Close()
	w.s.cfg.notifyURL, w.s.cfg.notifyToken = notifications.URL, "notify"
	for range 2 {
		a := w.call("GET", "/v1/admin/records?kind=lead", nil, token["support@example.com"])
		list, _ := a.body["records"].([]any)
		if a.status != 200 || len(list) != 1 || list[0].(map[string]any)["title"] != "Dana" {
			t.Fatalf("the inbox: %d %v", a.status, a.body)
		}
	}
}
