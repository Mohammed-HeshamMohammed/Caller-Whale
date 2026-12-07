package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// A closed agency past its 30 days is counted, not deleted: staff see what each service would delete, and the founders are told once
// (CRM-05, with staff's switch off, as it starts).
func TestAClosedAgencyPastItsDaysIsCountedNotDeleted(t *testing.T) {
	fake := &graceAuthz{members: map[string][]map[string]any{}, stage: map[string]map[string]any{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	asked := map[string]int{}
	crm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer crm-agency-data-token-32-characters-long" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		asked[r.URL.Path]++
		_ = json.NewEncoder(w).Encode(map[string]any{"tables": []map[string]any{
			{"table": "crm.leads", "counted": true, "rows": 120}, {"table": "crm.notes", "counted": true, "rows": 30}}})
	}))
	t.Cleanup(crm.Close)
	w := newWorld(t, func(c *config) {
		c.authzURL, c.authzToken = authz.URL, "token"
		c.crmURL, c.crmAgencyDataToken = crm.URL, "crm-agency-data-token-32-characters-long"
		c.messagingURL, c.messagingToken = "http://127.0.0.1:1", "messaging-secret-32-characters-long-xx"
	})
	w.withMail()
	closed := now() - 31*86_400
	fake.agencies = []map[string]any{
		{"org_id": "org-gone", "owner_id": "u1", "name": "Old Agency", "closed_at": closed},
		{"org_id": "org-recent", "owner_id": "u2", "name": "Recent", "closed_at": now() - 86_400},
		{"org_id": "org-open", "owner_id": "u3", "name": "Open"},
	}
	fake.stage["org-gone"] = map[string]any{"stage": "closed", "delete_at": closed + 30*86_400}
	fake.stage["org-recent"] = map[string]any{"stage": "closed", "delete_at": now() + 29*86_400}
	ctx := context.Background()

	w.s.checkClosedAgencies(ctx)
	if asked["/internal/v1/agency-data/org-gone"] != 1 || len(asked) != 1 {
		t.Fatalf("crm-core was asked about %v, want only the agency past its days", asked)
	}
	var report map[string]any
	if err := w.s.db.QueryRow(ctx, `SELECT report FROM agency_deletion_checks WHERE org_id = 'org-gone' AND mode = 'dry_run'`).Scan(&report); err != nil {
		t.Fatal(err)
	}
	if report["would_delete_rows"] != float64(150) || report["complete"] != false || report["mode"] != "dry_run" {
		t.Fatalf("the report: %v", report)
	}
	if !strings.Contains(fmtJSON(report), "could not be reached") {
		t.Fatalf("a service that did not answer is not reported: %v", report)
	}
	w.mail.mu.Lock()
	alerts := len(w.mail.templates)
	w.mail.mu.Unlock()
	if w.count("SELECT count(*) FROM agency_deletion_checks") != 1 {
		t.Fatal("an agency not yet past its days is listed")
	}

	// Counted once a day; the founders are not told again.
	w.s.checkClosedAgencies(ctx)
	w.mail.mu.Lock()
	again := len(w.mail.templates)
	w.mail.mu.Unlock()
	if asked["/internal/v1/agency-data/org-gone"] != 1 || again != alerts {
		t.Fatalf("the second look the same day asked %d times and sent %d alerts (was %d)", asked["/internal/v1/agency-data/org-gone"], again, alerts)
	}

	// Reopened: no longer listed.
	fake.mu.Lock()
	fake.stage["org-gone"] = map[string]any{"stage": ""}
	fake.mu.Unlock()
	w.s.checkClosedAgencies(ctx)
	if w.count("SELECT count(*) FROM agency_deletion_checks") != 0 {
		t.Fatal("a reopened agency is still due for deletion")
	}
}

// With staff's switch on, a closed agency past its days is deleted: crm-core first (it holds the legal hold, and the dialer), then
// messaging; it is marked deleted and not asked about again. One under a legal hold is refused, and messaging keeps its chats.
func TestAClosedAgencyIsDeletedWhenTheSwitchIsOn(t *testing.T) {
	fake := &graceAuthz{members: map[string][]map[string]any{}, stage: map[string]map[string]any{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	var mu sync.Mutex
	order := []string{}
	source := func(name, token string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "no", http.StatusUnauthorized)
				return
			}
			if r.Method == http.MethodPost {
				mu.Lock()
				order = append(order, name+" "+r.URL.Path)
				mu.Unlock()
				if name == "crm-core" && strings.Contains(r.URL.Path, "org-held") {
					w.WriteHeader(http.StatusConflict)
					_ = json.NewEncoder(w).Encode(map[string]any{"code": "legal_hold", "message": "A court asked to keep it."})
					return
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"tables": []map[string]any{{"table": name + ".rows", "counted": true, "rows": 10}}})
		}))
	}
	crm := source("crm-core", "crm-agency-data-token-32-characters-long")
	t.Cleanup(crm.Close)
	chats := source("messaging", "messaging-secret-32-characters-long-xx")
	t.Cleanup(chats.Close)
	w := newWorld(t, func(c *config) {
		c.authzURL, c.authzToken = authz.URL, "token"
		c.messagingURL, c.messagingToken = chats.URL, "messaging-secret-32-characters-long-xx"
		c.crmURL, c.crmAgencyDataToken = crm.URL, "crm-agency-data-token-32-characters-long"
	})
	w.withMail()
	closed := now() - 31*86_400
	fake.agencies = []map[string]any{
		{"org_id": "org-gone", "owner_id": "u1", "name": "Old Agency", "closed_at": closed},
		{"org_id": "org-held", "owner_id": "u2", "name": "Held Agency", "closed_at": closed},
	}
	fake.stage["org-gone"] = map[string]any{"stage": "closed", "delete_at": closed + 30*86_400}
	fake.stage["org-held"] = map[string]any{"stage": "closed", "delete_at": closed + 30*86_400}
	ctx := context.Background()
	mode := func(org string) string {
		var m string
		if err := w.s.db.QueryRow(ctx, `SELECT mode FROM agency_deletion_checks WHERE org_id = $1`, org).Scan(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	// Off, as it starts: counted only.
	w.s.checkClosedAgencies(ctx)
	if len(order) != 0 || mode("org-gone") != "dry_run" {
		t.Fatalf("deleting is off, yet %v was asked to delete (mode %s)", order, mode("org-gone"))
	}

	// On: the same day, it does not wait for tomorrow.
	if _, err := w.s.db.Exec(ctx, `UPDATE agency_deletion_switch SET is_on = true`); err != nil {
		t.Fatal(err)
	}
	w.s.checkClosedAgencies(ctx)
	want := []string{"crm-core /internal/v1/agency-data/org-gone/delete", "messaging /internal/v1/agency-data/org-gone/delete", "crm-core /internal/v1/agency-data/org-held/delete"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("asked to delete %v, want %v", order, want)
	}
	if mode("org-gone") != "deleted" || mode("org-held") != "refused" {
		t.Fatalf("modes: %s and %s", mode("org-gone"), mode("org-held"))
	}
	if w.count("SELECT count(*) FROM agency_deletion_checks WHERE org_id = 'org-gone' AND deleted_at IS NOT NULL") != 1 {
		t.Fatal("when it was deleted is not kept")
	}

	// Deleted is final: not asked again, even the next day.
	order = nil
	if _, err := w.s.db.Exec(ctx, `UPDATE agency_deletion_checks SET checked_at = checked_at - 86400`); err != nil {
		t.Fatal(err)
	}
	w.s.checkClosedAgencies(ctx)
	if len(order) != 1 || !strings.Contains(order[0], "org-held") {
		t.Fatalf("the next day asked %v, want only the held agency tried again", order)
	}
}

// Founders and system admins turn deleting on and off; other staff cannot.
func TestStaffTurnAgencyDeletionOnAndOff(t *testing.T) {
	fake := &mgmtAuthz{platform: map[string]string{}, owns: map[string]string{}, members: map[string]map[string][]string{mgmtOrg: {}}, teams: map[string][]string{}}
	authz := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(authz.Close)
	w := newWorld(t, func(c *config) { c.authzURL = authz.URL; c.authzToken = "token" })
	owner := w.stepped("owner@example.com").access()
	support := w.stepped("support@example.com").access()
	fake.mu.Lock()
	fake.platform[w.idOf("owner@example.com")] = "owner"
	fake.platform[w.idOf("support@example.com")] = "support"
	fake.mu.Unlock()
	if a := w.call("GET", "/v1/admin/agency-deletions", nil, owner); a.status != 200 || a.body["on"] != false {
		t.Fatalf("it starts off: %d %v", a.status, a.body)
	}
	if a := w.call("PUT", "/v1/admin/agency-deletion-switch", map[string]any{"on": true}, support); a.status != 403 {
		t.Fatalf("support turned deleting on: %d", a.status)
	}
	if a := w.call("PUT", "/v1/admin/agency-deletion-switch", map[string]any{"on": true}, owner); a.status != 200 {
		t.Fatalf("the owner could not turn it on: %d %v", a.status, a.body)
	}
	if a := w.call("GET", "/v1/admin/agency-deletions", nil, owner); a.body["on"] != true || a.body["changed_by"] != "owner@example.com" {
		t.Fatalf("after turning it on: %v", a.body)
	}
	if a := w.call("PUT", "/v1/admin/agency-deletion-switch", map[string]any{"on": false}, owner); a.status != 200 {
		t.Fatalf("the owner could not turn it off: %d", a.status)
	}
}

func fmtJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
