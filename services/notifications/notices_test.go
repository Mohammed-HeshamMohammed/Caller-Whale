package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"callerwhale/authverify/authverifytest"
)

// listEnv is the notification service with its database and auth's keys, as the gateway reaches it.
type listEnv struct {
	t  *testing.T
	s  *Server
	q  *queue
	fx authverifytest.Fixture
	h  http.Handler
}

func newListEnv(t *testing.T) *listEnv {
	t.Helper()
	q := newQueue(t, &flakySender{})
	fx := authverifytest.NewFixture(t)
	jwks := fx.JWKS("k1")
	s := newServer(map[string][]string{"crm": {testToken}}, &flakySender{}, true).withList("unused", []string{"https://app.example.com"})
	s.keys = authverifytest.ServeKeys(t, &jwks, nil)
	s.queue = q
	return &listEnv{t: t, s: s, q: q, fx: fx, h: s.mux()}
}

func (e *listEnv) do(req *http.Request) (int, map[string]any) {
	e.t.Helper()
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

// tell is another service adding a notice.
func (e *listEnv) tell(want int, body map[string]any) map[string]any {
	e.t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/notices", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+testToken)
	status, out := e.do(req)
	if status != want {
		e.t.Fatalf("POST /v1/notices: %d, want %d: %v", status, want, out)
	}
	return out
}

// as is a signed-in person's request, in an agency's workspace or ("") in Personal.
func (e *listEnv) as(want int, user, org, method, path string, body any) map[string]any {
	e.t.Helper()
	var reader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"] = user }))
	if org != "" {
		req.Header.Set(orgHeader, org)
	}
	status, out := e.do(req)
	if status != want {
		e.t.Fatalf("%s %s as %s: %d, want %d: %v", method, path, user, status, want, out)
	}
	return out
}

func list(out map[string]any) []map[string]any {
	var items []map[string]any
	for _, v := range out["notifications"].([]any) {
		items = append(items, v.(map[string]any))
	}
	return items
}

func unread(out map[string]any, category string) int {
	n, ok := out["unread"].(map[string]any)[category]
	if !ok {
		return -1 // switched off: not counted at all
	}
	return int(n.(float64))
}

func TestNotificationsHaveCategoriesAndReadAndUnreadTabs(t *testing.T) {
	e := newListEnv(t)
	ann, bob, agencyA, agencyB := "user-ann", "user-bob", "org-a", "org-b"
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": agencyA, "kind": "lead.assigned", "text": "A lead was assigned to you", "link": "leads/1"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": agencyB, "kind": "lead.texted", "text": "Sam Lee texted back", "link": "leads/9"})
	e.tell(202, map[string]any{"user_ids": []string{ann, bob}, "category": "personal", "kind": "personal.request", "text": "Dana wants to message you", "link": "personal/requests"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "signin.new_device", "text": "A new sign-in on Windows", "link": "settings/security"})

	// In agency A: its own work in full, agency B's as "other agencies" with no details (D39).
	out := e.as(200, ann, agencyA, "GET", "/api/v1/notifications", nil)
	byCategory := map[string]map[string]any{}
	for _, n := range list(out) {
		byCategory[n["category"].(string)] = n
	}
	if len(list(out)) != 4 || byCategory["work"]["text"] != "A lead was assigned to you" || byCategory["work"]["link"] != "leads/1" {
		t.Fatalf("agency A's list: %v", list(out))
	}
	other := byCategory["other_agencies"]
	if other["text"] != "New activity in another agency" || other["link"] != "" || other["kind"] != "activity" || other["org_id"] != agencyB {
		t.Fatalf("another agency's notice shows details: %v", other)
	}
	if strings.Contains(fmt.Sprint(out), "Sam Lee") {
		t.Fatal("agency B's lead is named in agency A's workspace")
	}
	if unread(out, "total") != 4 || unread(out, "work") != 1 || unread(out, "other_agencies") != 1 {
		t.Fatalf("unread counts: %v", out["unread"])
	}
	// In Personal every agency's work is "other agencies".
	if out := e.as(200, ann, "", "GET", "/api/v1/notifications?category=other_agencies", nil); len(list(out)) != 2 {
		t.Fatalf("in Personal, other agencies holds %d", len(list(out)))
	}
	// Bob sees only his own.
	if out := e.as(200, bob, "", "GET", "/api/v1/notifications", nil); len(list(out)) != 1 {
		t.Fatalf("bob sees %d notices", len(list(out)))
	}

	// Read and Unread tabs.
	e.as(200, ann, agencyA, "POST", "/api/v1/notifications/read", map[string]any{"ids": []any{byCategory["work"]["id"]}})
	if out := e.as(200, ann, agencyA, "GET", "/api/v1/notifications?tab=read", nil); len(list(out)) != 1 || list(out)[0]["read"] != true {
		t.Fatalf("the read tab: %v", list(out))
	}
	if out := e.as(200, ann, agencyA, "GET", "/api/v1/notifications", nil); len(list(out)) != 3 || unread(out, "work") != 0 {
		t.Fatalf("the unread tab after reading one: %v", out)
	}
	// Someone else cannot mark Ann's notices.
	if out := e.as(200, bob, "", "POST", "/api/v1/notifications/unread", map[string]any{"ids": []any{byCategory["work"]["id"]}}); out["changed"] != float64(0) {
		t.Fatal("bob changed ann's notice")
	}
	e.as(200, ann, agencyA, "POST", "/api/v1/notifications/unread", map[string]any{"ids": []any{byCategory["work"]["id"]}})
	// "Mark all read" for one category, as seen from this workspace.
	e.as(200, ann, agencyA, "POST", "/api/v1/notifications/read", map[string]any{"all": true, "category": "other_agencies"})
	if out := e.as(200, ann, agencyA, "GET", "/api/v1/notifications", nil); unread(out, "other_agencies") != 0 || unread(out, "work") != 1 {
		t.Fatalf("after marking other agencies read: %v", out["unread"])
	}
	e.as(200, ann, agencyA, "POST", "/api/v1/notifications/read", map[string]any{"all": true})
	if out := e.as(200, ann, agencyA, "GET", "/api/v1/notifications", nil); len(list(out)) != 0 || unread(out, "total") != 0 {
		t.Fatalf("after marking all read: %v", out)
	}

	// Bad notices are refused.
	e.tell(400, map[string]any{"user_ids": []string{ann}, "category": "work", "kind": "lead.assigned", "text": "x"})
	e.tell(400, map[string]any{"user_ids": []string{ann}, "category": "personal", "org_id": agencyA, "kind": "x", "text": "x"})
	e.tell(400, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "x", "text": "x", "link": "https://elsewhere.example"})
	e.tell(400, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "x", "text": "x", "link": "//elsewhere.example"})
	req := httptest.NewRequest("POST", "/v1/notices", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer not-a-token-we-know-of-at-all")
	if status, _ := e.do(req); status != http.StatusUnauthorized {
		t.Fatalf("an unknown service got %d", status)
	}
	// Signed out: refused.
	if status, _ := e.do(httptest.NewRequest("GET", "/api/v1/notifications", nil)); status != http.StatusUnauthorized {
		t.Fatalf("signed out got %d", status)
	}
}

func TestManyOfTheSameKindAreOneLine(t *testing.T) {
	e := newListEnv(t)
	ann, agency := "user-ann", "org-a"
	assign := map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": agency, "kind": "lead.assigned",
		"text": "A lead was assigned to you", "text_many": "{n} leads were assigned to you", "link": "leads/1", "link_many": "leads?assigned=me"}
	for i := 0; i < 40; i++ {
		e.tell(202, assign)
	}
	out := e.as(200, ann, agency, "GET", "/api/v1/notifications", nil)
	items := list(out)
	if len(items) != 1 || items[0]["text"] != "40 leads were assigned to you" || items[0]["link"] != "leads?assigned=me" || items[0]["count"] != float64(40) {
		t.Fatalf("40 assignments read as %v", items)
	}
	if unread(out, "work") != 1 {
		t.Fatalf("40 grouped assignments count as %d unread", unread(out, "work"))
	}
	// Pages of 50, newest first, with no notice twice.
	for i := 0; i < 60; i++ {
		e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "signin.new_device", "group": fmt.Sprint(i), "text": "A new sign-in"})
	}
	first := e.as(200, ann, agency, "GET", "/api/v1/notifications?category=account", nil)
	next, _ := first["next"].(string)
	second := e.as(200, ann, agency, "GET", "/api/v1/notifications?category=account&before="+next, nil)
	seen := map[any]bool{}
	for _, n := range append(list(first), list(second)...) {
		seen[n["id"]] = true
	}
	if len(list(first)) != pageSize || next == "" || len(seen) != 60 || second["next"] != nil {
		t.Fatalf("pages of %d and %d, %d different", len(list(first)), len(list(second)), len(seen))
	}
	e.as(200, ann, agency, "POST", "/api/v1/notifications/read", map[string]any{"all": true, "category": "account"})
	// Once read, the next one is a line of its own.
	e.as(200, ann, agency, "POST", "/api/v1/notifications/read", map[string]any{"all": true})
	e.tell(202, assign)
	if items := list(e.as(200, ann, agency, "GET", "/api/v1/notifications", nil)); len(items) != 1 || items[0]["text"] != "A lead was assigned to you" {
		t.Fatalf("after reading, a new assignment reads as %v", items)
	}
	// Another group (another conversation) is its own line.
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "personal", "kind": "personal.message", "group": "c1", "text": "Dana sent a message"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "personal", "kind": "personal.message", "group": "c2", "text": "Lee sent a message"})
	if items := list(e.as(200, ann, "", "GET", "/api/v1/notifications?category=personal", nil)); len(items) != 2 {
		t.Fatalf("two conversations read as %d lines", len(items))
	}
	// Notices older than 90 days go, read or not (D197).
	if _, err := e.q.db.Exec(context.Background(), `UPDATE notices SET updated_at = now() - interval '91 days' WHERE kind = 'lead.assigned'`); err != nil {
		t.Fatal(err)
	}
	if n, err := e.q.sweepNotices(context.Background()); err != nil || n != 2 {
		t.Fatalf("the sweep removed %d (%v), want 2", n, err)
	}
}

func TestEachCategoryButAccountCanBeSwitchedOff(t *testing.T) {
	e := newListEnv(t)
	ann, agency := "user-ann", "org-a"
	got := e.as(200, ann, "", "GET", "/api/v1/notifications/settings", nil)["categories"].(map[string]any)
	for _, c := range categories {
		if got[c] != true {
			t.Fatalf("%s starts off: %v", c, got)
		}
	}
	e.as(400, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"account": false}})
	e.as(400, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"marketing": false}})
	got = e.as(200, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"personal": false, "other_agencies": false}})["categories"].(map[string]any)
	if got["personal"] != false || got["other_agencies"] != false || got["work"] != true || got["account"] != true {
		t.Fatalf("after switching two off: %v", got)
	}
	// Leaving a category out keeps it as it was.
	got = e.as(200, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"work": true}})["categories"].(map[string]any)
	if got["personal"] != false {
		t.Fatalf("a category left out changed: %v", got)
	}

	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "personal", "kind": "personal.request", "text": "Dana wants to message you"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": "org-b", "kind": "lead.texted", "text": "A lead texted back"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": agency, "kind": "lead.assigned", "text": "A lead was assigned to you"})
	e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "account", "kind": "role.changed", "text": "You are now an admin"})
	out := e.as(200, ann, agency, "GET", "/api/v1/notifications", nil)
	if items := list(out); len(items) != 2 {
		t.Fatalf("with personal and other agencies off, the list holds %v", items)
	}
	if unread(out, "personal") != -1 || unread(out, "other_agencies") != -1 || unread(out, "total") != 2 {
		t.Fatalf("switched-off categories are counted: %v", out["unread"])
	}
	// Marking all read leaves what is switched off; switched back on, what came meanwhile is there, unread.
	e.as(200, ann, agency, "POST", "/api/v1/notifications/read", map[string]any{"all": true})
	e.as(200, ann, "", "PUT", "/api/v1/notifications/settings", map[string]any{"categories": map[string]bool{"personal": true}})
	if out := e.as(200, ann, agency, "GET", "/api/v1/notifications", nil); unread(out, "personal") != 1 || unread(out, "work") != 0 {
		t.Fatalf("personal back on: %v", out["unread"])
	}
}

// Many of the same kind in another agency read as one line there, but from here it does not say how many (D39).
func TestOtherAgenciesDoNotSayHowMany(t *testing.T) {
	e := newListEnv(t)
	ann := "user-ann"
	for i := 0; i < 3; i++ {
		e.tell(202, map[string]any{"user_ids": []string{ann}, "category": "work", "org_id": "org-b", "kind": "lead.assigned",
			"text": "A lead was assigned to you", "text_many": "{n} leads were assigned to you"})
	}
	if items := list(e.as(200, ann, "org-a", "GET", "/api/v1/notifications", nil)); len(items) != 1 || items[0]["count"] != float64(1) {
		t.Fatalf("from another agency: %v", items)
	}
	if items := list(e.as(200, ann, "org-b", "GET", "/api/v1/notifications", nil)); len(items) != 1 || items[0]["count"] != float64(3) {
		t.Fatalf("in the agency itself: %v", items)
	}
}

func TestTheAppsPagesMayReadTheList(t *testing.T) {
	// No database: the list is off, but a browser is still told which pages may ask.
	s := newServer(nil, &flakySender{}, true).withList("http://auth.invalid/jwks", []string{"https://app.example.com"})
	e := &listEnv{t: t, s: s, h: s.mux()}
	if status, out := e.do(httptest.NewRequest("GET", "/api/v1/notifications", nil)); status != http.StatusNotFound || out["code"] != "notifications_off" {
		t.Fatalf("without a database the list answered %d %v", status, out)
	}
	req := httptest.NewRequest("OPTIONS", "/api/v1/notifications/read", nil)
	req.Header.Set("Origin", "https://app.example.com")
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != "https://app.example.com" ||
		!strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), orgHeader) {
		t.Fatalf("preflight: %d %v", w.Code, w.Header())
	}
	req.Header.Set("Origin", "https://elsewhere.example")
	w = httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("another site may read the list")
	}
}
