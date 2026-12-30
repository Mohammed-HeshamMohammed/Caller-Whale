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
)

func TestRevenueMovesBetweenMonths(t *testing.T) {
	pay := func(org, at string, minor int64, first bool) paymentRow {
		return paymentRow{OrgID: org, At: at, AmountMinor: minor, Currency: "USD", Status: "completed", First: first}
	}
	payments := []paymentRow{
		pay("a", "2026-09-02", 100, true), pay("b", "2026-09-03", 100, true),
		pay("a", "2026-10-02", 150, false), pay("c", "2026-10-09", 50, true),
		pay("a", "2026-11-02", 120, false), pay("b", "2026-11-03", 100, false),
		{OrgID: "a", At: "2026-11-04", AmountMinor: 900, Currency: "USD", Status: "failed"},
		{OrgID: "a", At: "2026-11-04", AmountMinor: 900, Currency: "EUR", Status: "completed"},
	}
	months := []string{"2026-09", "2026-10", "2026-11"}
	got := revenueMoves(payments, "USD", months)
	want := []revenueMove{
		{Month: "2026-09", New: 200, Total: 200, Agencies: 2},
		{Month: "2026-10", New: 50, Grown: 50, Lost: 100, Total: 200, Agencies: 2},
		{Month: "2026-11", Shrunk: 30, Lost: 50, Returning: 100, Total: 220, Agencies: 2},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s: %+v, want %+v", months[i], got[i], want[i])
		}
	}
	cohorts := paymentCohorts(payments, months)
	if len(cohorts) != 2 || cohorts[0]["agencies"] != 2 || cohorts[0]["paid"].([]int)[1] != 1 || cohorts[0]["paid"].([]int)[2] != 2 || cohorts[1]["paid"].([]int)[1] != 0 {
		t.Errorf("cohorts: %v", cohorts)
	}
}

// The staff's usage view reads billing; the founders are emailed once when an agency passes its minutes.
func TestUsageAndItsAlerts(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "support@example.com": "support"})
	if a := w.call("GET", "/v1/admin/usage", nil, token["support@example.com"]); a.status != 403 {
		t.Errorf("support reads the money: %d", a.status)
	}
	billing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/admin/summary":
			_, _ = rw.Write([]byte(`{"allowances":[{"org_id":"` + mgmtOrg + `","plan_key":"solo","allowed":1000,"used":850},{"org_id":"x","allowed":1000,"used":100}]}`))
		default:
			rw.WriteHeader(404)
		}
	}))
	defer billing.Close()
	w.s.cfg.billingURL, w.s.cfg.billingToken = billing.URL, "token"
	alerts := func() (n int) {
		w.mail.mu.Lock()
		defer w.mail.mu.Unlock()
		for _, tpl := range w.mail.templates {
			if tpl == "staff_alert" {
				n++
			}
		}
		return n
	}
	w.s.usageAlerts(context.Background())
	w.s.usageAlerts(context.Background())
	if n := alerts(); n != 1 {
		t.Errorf("alerts for one agency at 85%%: %d", n)
	}
}

// The usage view shows what the AI really cost each agency, read from crm-core (CRM-48); without crm-core it says the AI is not counted.
func TestUsageShowsTheRealAICostByAgency(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	billing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		_, _ = rw.Write([]byte(`{"usage":[],"payments":[],"past_due":[]}`))
	}))
	defer billing.Close()
	w.s.cfg.billingURL, w.s.cfg.billingToken = billing.URL, "token"
	if a := w.call("GET", "/v1/admin/usage", nil, token["owner@example.com"]); a.status != 200 || a.body["ai_counted"] != false {
		t.Fatalf("without crm-core: %d %v", a.status, a.body)
	}
	crm := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/v1/ai-costs" || r.Header.Get("Authorization") != "Bearer crm" {
			rw.WriteHeader(401)
			return
		}
		_, _ = rw.Write([]byte(`{"currency":"USD","costs":[{"org_id":"` + mgmtOrg + `","month":"2026-12","uses":3,"prompt_tokens":5000,"completion_tokens":220,"cost_micros":1900}]}`))
	}))
	defer crm.Close()
	w.s.cfg.crmURL, w.s.cfg.crmAgencyDataToken = crm.URL, "crm"
	a := w.call("GET", "/v1/admin/usage", nil, token["owner@example.com"])
	costs, _ := a.body["ai_costs"].([]any)
	if a.status != 200 || a.body["ai_counted"] != true || len(costs) != 1 || costs[0].(map[string]any)["cost_micros"] != 1900.0 {
		t.Fatalf("the AI cost: %d %v", a.status, a.body)
	}
}

// A backup reports in; a failure and a silence are told once, to the founders.
func TestHeartbeats(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	beat := func(tok string, body any) int { return w.call("POST", "/v1/heartbeats/backup", body, tok).status }
	if beat("", nil) != 401 || beat("anything", nil) != 401 {
		t.Error("a heartbeat is taken before a token is set")
	}
	w.s.cfg.heartbeatToken = "a-long-heartbeat-token"
	if beat("wrong", nil) != 401 || beat("a-long-heartbeat-token", map[string]any{"ok": true, "note": "12 GB"}) != 200 {
		t.Error("the heartbeat's token")
	}
	w.s.silentHeartbeats(context.Background())
	w.exec("UPDATE heartbeats SET at = at - 30 * 3600")
	w.s.silentHeartbeats(context.Background())
	w.s.silentHeartbeats(context.Background())
	w.mail.mu.Lock()
	told := len(w.mail.templates)
	w.mail.mu.Unlock()
	if told != 1 {
		t.Errorf("told about one silence %d times", told)
	}
	a := w.call("GET", "/v1/admin/signals", nil, token["owner@example.com"])
	beats, _ := a.body["heartbeats"].([]any)
	if a.status != 200 || len(beats) != 1 || beats[0].(map[string]any)["silent"] != true {
		t.Errorf("signals: %d %v", a.status, a.body)
	}
}

// Coolify's webhook reports each database's backup, with the key inside its address, which arrives as Basic sign-in.
func TestCoolifyBackupsReportIn(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner"})
	w.s.cfg.heartbeatToken = "a-long-heartbeat-token"
	send := func(password string, body map[string]any) int {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "/v1/heartbeats/coolify", bytes.NewReader(raw))
		r.SetBasicAuth("coolify", password)
		got := httptest.NewRecorder()
		w.s.handler().ServeHTTP(got, r)
		return got.Code
	}
	event := func(kind, database, frequency string) map[string]any {
		return map[string]any{"success": kind == "backup_success", "event": kind, "database_name": "Sign-in Database", "database_type": database, "frequency": frequency, "trigger": "scheduled", "error_output": map[string]any{"backup_failed": "disk full"}[kind]}
	}
	if send("wrong", event("backup_success", "auth", "daily")) != 401 {
		t.Error("a wrong key is taken")
	}
	for _, body := range []map[string]any{
		{"success": true, "event": "test", "message": "This is a test webhook notification from Coolify."},
		{"success": false, "event": "deployment_failed"},
		event("backup_success", "auth", "daily"), event("backup_failed", "authz", "0 2 * * 0"),
	} {
		if code := send("a-long-heartbeat-token", body); code != 200 {
			t.Errorf("%v: %d", body["event"], code)
		}
	}
	a := w.call("GET", "/v1/admin/signals", nil, token["owner@example.com"])
	beats, _ := a.body["heartbeats"].([]any)
	if a.status != 200 || len(beats) != 2 {
		t.Fatalf("only the two backups are kept, each on its own: %d %v", a.status, beats)
	}
	good, failed := beats[0].(map[string]any), beats[1].(map[string]any)
	if good["name"] != "backup-sign-in-database-auth" || good["ok"] != true || good["every_hours"] != 26.0 {
		t.Errorf("the one that worked: %v", good)
	}
	if failed["name"] != "backup-sign-in-database-authz" || failed["ok"] != false || failed["note"] != "disk full" || failed["every_hours"] != 192.0 {
		t.Errorf("the one that failed: %v", failed)
	}
}

// A founder signs an access review that decides for everyone; whoever is not kept loses the role.
func TestAccessReview(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "admin@example.com": "system_admin", "support@example.com": "support"})
	owner := token["owner@example.com"]
	admin, support := w.idOf("admin@example.com"), w.idOf("support@example.com")
	keep := map[string]any{"user_id": admin, "keep": true, "note": "Runs the servers"}
	if a := w.call("POST", "/v1/admin/access-reviews", map[string]any{"decisions": []any{keep}}, owner); a.status != 400 {
		t.Errorf("someone is left out: %d", a.status)
	}
	both := map[string]any{"decisions": []any{keep, map[string]any{"user_id": support, "keep": false}}}
	if a := w.call("POST", "/v1/admin/access-reviews", both, token["admin@example.com"]); a.status != 403 {
		t.Errorf("a system admin signs it: %d", a.status)
	}
	if a := w.call("POST", "/v1/admin/access-reviews", both, owner); a.status != 201 || a.body["removed"] != float64(1) {
		t.Fatalf("the review: %d %v", a.status, a.body)
	}
	fake.mu.Lock()
	left := fake.platform[support]
	fake.mu.Unlock()
	if left != "" {
		t.Errorf("still has the role %q", left)
	}
	if a := w.call("GET", "/v1/admin/access-reviews", nil, owner); len(a.body["reviews"].([]any)) != 1 {
		t.Errorf("the record: %v", a.body)
	}

	// A removal authorization refuses: the review is still kept, and says who was not removed and why.
	fake.mu.Lock()
	fake.platform[support] = "support"
	fake.refuse = map[string]bool{w.idOf("owner@example.com"): true}
	fake.mu.Unlock()
	a := w.call("POST", "/v1/admin/access-reviews", both, owner)
	if failed, _ := a.body["failed"].([]any); a.status != 201 || a.body["removed"] != float64(0) || len(failed) != 1 || failed[0] != "support@example.com" {
		t.Fatalf("a refused removal: %d %v", a.status, a.body)
	}
	if n := w.count("SELECT count(*) FROM access_reviews WHERE decisions @> '[{\"email\": \"support@example.com\", \"keep\": false}]' AND decisions::text LIKE '%failure%'"); n != 1 {
		t.Error("the review does not keep the refused removal")
	}
	fake.mu.Lock()
	fake.refuse = nil
	fake.mu.Unlock()
}

// Planned maintenance is on the status page until it ends or is cancelled, and is not an outage.
func TestPlannedMaintenance(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"support@example.com": "support", "viewer@example.com": "viewer"})
	plan := map[string]any{"components": []string{"crm", "calls"}, "title": "Database upgrade", "starts_at": now() + 3600, "ends_at": now() + 7200}
	if a := w.call("POST", "/v1/admin/status/maintenance", plan, token["viewer@example.com"]); a.status != 403 {
		t.Errorf("a viewer plans it: %d", a.status)
	}
	if a := w.call("POST", "/v1/admin/status/maintenance", map[string]any{"components": []string{"crm"}, "title": "x", "starts_at": now() + 10, "ends_at": now() + 5}, token["support@example.com"]); a.status != 400 {
		t.Errorf("it ends before it starts: %d", a.status)
	}
	made := w.call("POST", "/v1/admin/status/maintenance", plan, token["support@example.com"])
	if made.status != 201 {
		t.Fatalf("plan: %d %v", made.status, made.body)
	}
	page := w.call("GET", "/v1/status", nil, "")
	if list, _ := page.body["maintenance"].([]any); len(list) != 1 || page.body["banner"] != nil {
		t.Errorf("the status page: %v", page.body)
	}
	if a := w.call("DELETE", "/v1/admin/status/maintenance/"+made.str("id"), nil, token["support@example.com"]); a.status != 200 {
		t.Errorf("cancel: %d", a.status)
	}
	if list, _ := w.call("GET", "/v1/status", nil, "").body["maintenance"].([]any); len(list) != 0 {
		t.Errorf("cancelled, still there: %v", list)
	}
	// Maintenance that is over is not cancelled (subscribers would be told it "will not happen").
	over := w.call("POST", "/v1/admin/status/maintenance", plan, token["support@example.com"])
	if _, err := w.s.db.Exec(context.Background(), "UPDATE status_maintenance SET starts_at = $2, ends_at = $3 WHERE id = $1", over.str("id"), now()-7200, now()-60); err != nil {
		t.Fatal(err)
	}
	if a := w.call("DELETE", "/v1/admin/status/maintenance/"+over.str("id"), nil, token["support@example.com"]); a.status != 404 {
		t.Errorf("cancelled after it was over: %d", a.status)
	}
}

// The agency list gives each agency its owner and plan, read for the whole list at once.
func TestTheAgencyListHasEachOwnerAndPlan(t *testing.T) {
	w, fake, token := staffWorld(t, map[string]string{"support@example.com": "support"})
	w.confirmed("a@example.com")
	w.confirmed("b@example.com")
	a, b := w.idOf("a@example.com"), w.idOf("b@example.com")
	second := "7d1c3a52-5f0e-4f7e-9a39-0c6f3b1d2e44"
	fake.mu.Lock()
	fake.owns[a], fake.owns[b] = mgmtOrg, second
	fake.mu.Unlock()
	w.exec(`INSERT INTO workspace_memberships (org_id, user_id, plan, payment, status, period_start, period_end, given_by, given_at)
		VALUES ($1, $2, 'team', 'trial', 'trialing', $3, $4, $2, $3)`, mgmtOrg, a, now(), now()+14*86_400)
	got := w.call("GET", "/v1/admin/agencies", nil, token["support@example.com"])
	list, _ := got.body["agencies"].([]any)
	if got.status != 200 || len(list) != 2 {
		t.Fatalf("the list: %d %v", got.status, got.body)
	}
	for _, item := range list {
		agency := item.(map[string]any)
		switch agency["org_id"] {
		case mgmtOrg:
			if agency["owner_email"] != "a@example.com" || agency["plan"] != "team" || agency["plan_status"] != "trialing" {
				t.Errorf("the agency with a plan: %v", agency)
			}
			if owner, _ := agency["owner_name"].(string); owner == "" || agency["name"] != owner+"'s workspace" {
				t.Errorf("an agency without a name is called after its owner: %v", agency)
			}
		case second:
			if agency["owner_email"] != "b@example.com" || agency["plan"] != "" {
				t.Errorf("the agency without a plan: %v", agency)
			}
		default:
			t.Errorf("an agency nobody owns: %v", agency)
		}
	}

	// Once billing keeps the plans, its word counts and the memberships kept here no longer do.
	up := true
	billing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if !up || r.URL.Path != "/v1/admin/agency-plans" {
			rw.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(rw, `{"plans":[{"org_id":%q,"plan":"solo","status":"active","payment":"stripe","period_start":1,"period_end":%d},{"org_id":%q,"plan":"duo","status":"canceled","payment":"","period_start":1,"period_end":%d}]}`,
			mgmtOrg, now()+86_400, second, now()+86_400)
	}))
	defer billing.Close()
	w.s.cfg.billingURL, w.s.cfg.billingToken = billing.URL, "token"
	plans := func() map[string]any {
		out := w.call("GET", "/v1/admin/agencies", nil, token["support@example.com"]).body
		found := map[string]any{"missing": out["plans_missing"]}
		for _, item := range out["agencies"].([]any) {
			agency := item.(map[string]any)
			found[agency["org_id"].(string)] = agency["plan"]
		}
		return found
	}
	if got := plans(); got[mgmtOrg] != "solo" || got[second] != "duo" || got["missing"] != false {
		t.Errorf("billing's plans: %v", got)
	}
	one := w.call("GET", "/v1/admin/agencies/"+mgmtOrg, nil, token["support@example.com"])
	if plan, _ := one.body["plan"].(map[string]any); plan["plan"] != "solo" || plan["payment"] != "stripe" || one.body["name"] != "Blue Door Homes" {
		t.Errorf("one agency: %d %v %v", one.status, one.body["name"], one.body["plan"])
	}
	if lines, err := w.s.weekLines(context.Background()); err != nil || !strings.Contains(strings.Join(lines, " "), "Plans ending in the next 14 days: 1.") {
		t.Errorf("the week counts what ends, not what was canceled: %v %v", lines, err)
	}
	up = false
	if got := plans(); got[mgmtOrg] != "" || got["missing"] != true {
		t.Errorf("billing away: %v", got)
	}
	if one = w.call("GET", "/v1/admin/agencies/"+mgmtOrg, nil, token["support@example.com"]); one.status != 200 || one.body["plan"] != nil {
		t.Errorf("one agency, billing away: %d %v", one.status, one.body["plan"])
	}
	if lines, err := w.s.weekLines(context.Background()); err != nil || strings.Contains(strings.Join(lines, " "), "Plans ending") {
		t.Errorf("the week without billing: %v %v", lines, err)
	}
}
