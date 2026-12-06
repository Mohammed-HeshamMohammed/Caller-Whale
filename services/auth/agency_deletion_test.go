package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A closed agency past its 30 days is counted, not deleted: staff see what each service would delete, and the founders are told once
// (CRM-05, a dry run until the lawyer's keep-list exists).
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
	if len(keptByLaw) != 0 {
		t.Fatal("keptByLaw has entries: deleting may only be built once the lawyer's list (LAW-12) is reviewed")
	}
}

func fmtJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
