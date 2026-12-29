package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// planBilling stands in for billing: the plan's limits, and the skip tracing credits it counts.
type planBilling struct {
	mu      sync.Mutex
	limits  map[string]any
	credits int64
	used    map[string]map[string]any // request id -> the use
	away    bool
}

func (e *env) onPlan(limits map[string]any) *planBilling {
	b := &planBilling{limits: limits, credits: 5, used: map[string]map[string]any{}}
	served := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch {
		case b.away:
			w.WriteHeader(502)
		case r.Method == "GET" && r.URL.Path == "/v1/orgs/"+orgA+"/entitlements":
			writeJSON(w, 200, map[string]any{"plan": "trial", "limits": b.limits})
		case r.Method == "POST" && r.URL.Path == "/v1/usage":
			var use map[string]any
			_ = json.NewDecoder(r.Body).Decode(&use)
			id, amount := use["request_id"].(string), int64(use["amount"].(float64))
			if b.used[id] == nil {
				if amount > b.credits {
					writeJSON(w, 402, map[string]any{"error": fmt.Sprintf("Not enough skip tracing credits left this period: %d left, and this needs %d.", b.credits, amount), "code": "limit_reached"})
					return
				}
				b.used[id], b.credits = use, b.credits-amount
			}
			writeJSON(w, 200, map[string]any{"ok": true})
		default:
			w.WriteHeader(404)
		}
	}))
	e.t.Cleanup(served.Close)
	e.s.cfg.billingURL, e.s.cfg.billingToken = served.URL, strings.Repeat("b", 40)
	return b
}

func (b *planBilling) set(e *env, limits map[string]any, away bool) {
	b.mu.Lock()
	b.limits, b.away = limits, away
	b.mu.Unlock()
	e.s.planLimits.Delete(orgA)
}

func said(out map[string]any) (string, string) {
	refused, _ := out["error"].(map[string]any)
	code, _ := refused["code"].(string)
	message, _ := refused["message"].(string)
	return code, message
}

func TestSkipTracingCreditsComeOutOfThePlan(t *testing.T) {
	e := newEnv(t)
	e.seed()
	b := e.onPlan(map[string]any{})
	first := newID(t)
	use := func(who, id string, credits any) (int, map[string]any) {
		return e.call(who, orgA, "POST", "/api/v1/credits/use", map[string]any{"kind": "skip_trace", "credits": credits, "request_id": id, "detail": "List check"})
	}
	for range 2 { // the same request takes them once
		if status, out := use(alice, first, 4); status != 200 {
			t.Fatalf("using 4 of 5: %d %v", status, out)
		}
	}
	b.mu.Lock()
	one, left := b.used[first], b.credits
	b.mu.Unlock()
	if left != 1 || one["kind"] != "skiptrace" || one["org_id"] != orgA || one["user_id"] != alice {
		t.Fatalf("billing counted %v, %d left", one, left)
	}
	status, out := use(alice, newID(t), 2)
	if code, message := said(out); status != 402 || code != "limit_reached" || !strings.Contains(message, "1 left, and this needs 2") {
		t.Fatalf("past the plan: %d %v", status, out)
	}
	for _, credits := range []any{0, -3} {
		if status, _ = use(alice, newID(t), credits); status != 400 {
			t.Fatalf("%v credits: %d", credits, status)
		}
	}
	if status, _ = e.call(alice, "", "POST", "/api/v1/credits/use", map[string]any{"kind": "skip_trace", "credits": 1, "request_id": newID(t)}); status == 200 {
		t.Fatal("credits were used without a workspace")
	}
	b.set(e, nil, true)
	if status, out = use(alice, newID(t), 1); status != 503 {
		t.Fatalf("billing away: %d %v", status, out)
	}
}

func TestAPlansImportsAndActiveLeads(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	allowed := func() (int, string) {
		status, out := e.call(alice, orgA, "GET", "/api/v1/imports/allowed", nil)
		_, message := said(out)
		return status, message
	}
	if status, message := allowed(); status != 200 { // no billing, no limits
		t.Fatalf("without billing: %d %s", status, message)
	}
	b := e.onPlan(map[string]any{"imports_monthly": 2, "active_leads": nil})
	var ids []string
	for n := range 3 {
		_, job := e.startImport(alice, orgA, map[string]any{"filename": "owners.csv", "size": 10, "name": fmt.Sprint("List ", n)})
		ids = append(ids, job["id"].(string))
	}
	// One failed and one of last month: only one counts.
	if _, err := e.admin.Exec(ctx, `UPDATE importing.jobs SET status = CASE id::text WHEN $1 THEN 'failed' ELSE status END,
		created_at = CASE id::text WHEN $2 THEN date_trunc('month', now()) - interval '2 days' ELSE created_at END`, ids[0], ids[1]); err != nil {
		t.Fatal(err)
	}
	if status, message := allowed(); status != 200 {
		t.Fatalf("one of two used: %d %s", status, message)
	}
	e.startImport(alice, orgA, map[string]any{"filename": "owners.csv", "size": 10, "name": "List 4"})
	if status, message := allowed(); status != 402 || !strings.Contains(message, "brings in 2 a month") {
		t.Fatalf("both used: %d %s", status, message)
	}
	b.set(e, nil, true) // billing away stops nobody
	if status, message := allowed(); status != 200 {
		t.Fatalf("billing away: %d %s", status, message)
	}

	// Active leads: archived and deleted ones do not count, and a list that would pass the limit waits, whole.
	var have int64
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name, archived_at, deleted_at) VALUES ($1, 'Archived', now(), NULL), ($1, 'Deleted', NULL, now()), ($1, 'Active', NULL, NULL)`, orgA); err != nil {
		t.Fatal(err)
	}
	count := func() int64 {
		if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.leads WHERE org_id = $1 AND archived_at IS NULL AND deleted_at IS NULL`, orgA).Scan(&have); err != nil {
			t.Fatal(err)
		}
		return have
	}
	before := count()
	job := ids[2]
	e.seedRows(job, []seedRow{{1, "Sam Seller", "5550101", "clean", nil, nil}, {2, "Lee Seller", "5550102", "import", nil, nil}, {3, "Gone", "5550103", "skip", nil, nil}})
	if _, err := e.admin.Exec(ctx, `UPDATE importing.jobs SET status = 'ready' WHERE id = $1`, job); err != nil {
		t.Fatal(err)
	}
	b.set(e, map[string]any{"active_leads": before + 1}, false)
	status, out := e.call(alice, orgA, "POST", "/api/v1/imports/"+job+"/merge", nil)
	if _, message := said(out); status != 402 || !strings.Contains(message, "adds 2 leads and your plan has room for 1 more") {
		t.Fatalf("a list past the limit: %d %v", status, out)
	}
	if count() != before {
		t.Fatalf("part of the list went in: %d", have)
	}
	b.set(e, map[string]any{"active_leads": before + 2}, false)
	if status, out = e.call(alice, orgA, "POST", "/api/v1/imports/"+job+"/merge", nil); status != 200 {
		t.Fatalf("a list that fits: %d %v", status, out)
	}
	for deadline := time.Now().Add(15 * time.Second); count() != before+2; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the list did not go in: %d of %d", have, before+2)
		}
	}
	if status, message := allowed(); status != 402 || !strings.Contains(message, "active leads and they are all in use") {
		t.Fatalf("full: %d %s", status, message)
	}
	// One added by hand still goes in.
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"name": "By Hand"}), "applied")
	if commas(1234567) != "1,234,567" || commas(100) != "100" || commas(1000) != "1,000" {
		t.Fatal(commas(1234567), commas(100), commas(1000))
	}
}
