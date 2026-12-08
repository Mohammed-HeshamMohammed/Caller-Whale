package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// A block closes people search both ways (D34); overdue personal chat reports email the founders (D196). Both are read from the
// messaging service (CRM-02).
func TestPersonalChatsBlocksAndOverdueReports(t *testing.T) {
	w, _, _ := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	dana := w.confirmed("dana@example.com").access()
	w.confirmed("sami@example.com")
	w.exec("UPDATE users SET display_name = 'Sami', name_key = name_key('Sami'), tag = 'WHALE' WHERE email = 'sami@example.com'")
	sami, danaID := w.idOf("sami@example.com"), w.idOf("dana@example.com")

	var mu sync.Mutex
	blocked, overdue := "", `{"reports":0,"threats":0,"people":0}`
	chats := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer chat" {
			rw.WriteHeader(401)
			return
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/internal/v1/personal/blocks/"+danaID:
			_, _ = rw.Write([]byte(`{"user_ids":[` + blocked + `]}`))
		case r.Method == "POST" && r.URL.Path == "/internal/v1/personal/overdue-reports":
			_, _ = rw.Write([]byte(overdue))
		default:
			rw.WriteHeader(404)
		}
	}))
	defer chats.Close()
	found := func() int {
		a := w.call("GET", "/v1/people/search?q=Sami%23WHALE", nil, dana)
		if a.status != 200 {
			t.Fatalf("search: %d %v", a.status, a.body)
		}
		return len(a.body["people"].([]any))
	}

	// Without messaging, and with messaging down, search works as before.
	if found() != 1 {
		t.Fatal("not found without messaging")
	}
	w.s.cfg.messagingURL, w.s.cfg.messagingToken = "http://127.0.0.1:1", "chat"
	if found() != 1 {
		t.Fatal("not found with messaging down")
	}
	w.s.cfg.messagingURL, w.s.cfg.messagingToken = chats.URL, "chat,old"
	if found() != 1 {
		t.Fatal("not found with no block")
	}
	mu.Lock()
	blocked = `"` + strings.ToUpper(sami) + `"`
	mu.Unlock()
	if found() != 0 {
		t.Fatal("found across a block")
	}

	alerts := func() (n int) {
		w.mail.mu.Lock()
		defer w.mail.mu.Unlock()
		for i, tpl := range w.mail.templates {
			if tpl == "staff_alert" && strings.Contains(w.mail.data[i]["title"].(string), "reports are overdue") {
				n++
			}
		}
		return n
	}
	w.s.overdueReportReminders(context.Background())
	if alerts() != 0 {
		t.Fatal("a reminder with nothing overdue")
	}
	mu.Lock()
	overdue = `{"reports":2,"threats":1,"people":1}`
	mu.Unlock()
	w.s.overdueReportReminders(context.Background())
	if alerts() != 1 {
		t.Fatalf("%d reminders for two overdue reports, want 1", alerts())
	}
}
