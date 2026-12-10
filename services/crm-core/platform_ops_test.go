package crm

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Staff stop an agency's calls and texts and cap them: the dialer is refused from its next question. Support only reads; another agency
// is not touched; every change is kept with its reason.
func TestStaffLimitAnAgency(t *testing.T) {
	e := newEnv(t)
	e.seed()
	e.s.cfg.dialerToken = "dialer"
	ctx := context.Background()
	boss, helper := newID(t), newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.rules.people_[helper] = peopleReply{UserID: helper, PlatformRole: "support"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	e.call(carol, orgB, "GET", "/api/v1/me", nil)
	path := "/api/v1/platform/agencies/" + orgA + "/limits"
	var lead string
	var askFor func(lead, phone string) map[string]any
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'Lead', '5125550177') RETURNING id::text`, orgA).Scan(&lead); err != nil {
		t.Fatal(err)
	}
	ask := func() map[string]any { return askFor(lead, "5125550177") }
	askFor = func(lead, phone string) map[string]any {
		t.Helper()
		tx, err := e.s.st.begin(ctx, scope{orgID: orgA})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		reply := map[string]any{"may_call": true, "block_reason": ""}
		if err := limitLead(ctx, tx, orgA, lead, phone, reply); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	set := func(who string, body map[string]any) int {
		status, _ := e.call(who, "", "PUT", path, body)
		return status
	}
	if r := ask(); r["may_call"] != true || r["blocked_texts"] == true {
		t.Fatalf("nothing set: %v", r)
	}
	if set(helper, map[string]any{"calls_stopped": true, "why": "Complaints today"}) != 403 || set(alice, map[string]any{"calls_stopped": true, "why": "Complaints today"}) != 403 {
		t.Error("someone who may not stops an agency")
	}
	if set(boss, map[string]any{"calls_stopped": true}) != 400 {
		t.Error("a stop without a reason")
	}
	if set(boss, map[string]any{"calls_stopped": true, "texts_stopped": true, "why": "Complaints today"}) != 200 {
		t.Fatal("stopping")
	}
	if r := ask(); r["may_call"] != false || r["blocked_texts"] != true || !strings.Contains(r["reason"].(string), "stopped") {
		t.Errorf("stopped: %v", r)
	}
	if set(boss, map[string]any{"calls_per_lead": 2, "calls_at_once": 5, "why": "Sorted out with the owner"}) != 200 {
		t.Fatal("caps")
	}
	if r := ask(); r["may_call"] != true || r["calls_at_once"] != 5 {
		t.Errorf("open again: %v", r)
	}
	for range 2 {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at, phone) VALUES ($1, $2, 'No answer', 'no_answer', now(), '5125550177')`, orgA, lead); err != nil {
			t.Fatal(err)
		}
	}
	if r := ask(); r["may_call"] != false {
		t.Errorf("called more often than allowed: %v", r)
	}
	// A second record of the same person is not a way around the cap: it counts the calls to the number.
	var twin string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'Lead again', '+1 (512) 555-0177') RETURNING id::text`, orgA).Scan(&twin); err != nil {
		t.Fatal(err)
	}
	if r := askFor(twin, "+1 (512) 555-0177"); r["may_call"] != false {
		t.Errorf("the same number on another lead is called past the cap: %v", r)
	}
	// A call imported without a number still counts, through its lead, against another record of that number.
	var first, second string
	for i, name := range []string{"Sam", "Sam again"} {
		target := []*string{&first, &second}[i]
		if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, $2, '5125550188') RETURNING id::text`, orgA, name).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at, phone) VALUES ($1, $2, 'No answer', 'no_answer', now(), '')`, orgA, first); err != nil {
			t.Fatal(err)
		}
	}
	if r := askFor(second, "512-555-0188"); r["may_call"] != false {
		t.Errorf("calls imported without the number let its other record past the cap: %v", r)
	}
	status, out := e.call(helper, "", "GET", path, nil)
	if changes, _ := out["changes"].([]any); status != 200 || len(changes) != 2 {
		t.Errorf("the history: %d %v", status, out)
	}

	// A traceback finds the calls in every agency, for those who may look.
	find := "/api/v1/platform/traceback?phone=512-555-0177&at=" + time.Now().UTC().Format(time.RFC3339)
	if status, out := e.call(boss, "", "GET", find, nil); status != 200 || len(out["calls"].([]any)) != 2 {
		t.Errorf("traceback: %d %v", status, out)
	}
	if status, _ := e.call(helper, "", "GET", find, nil); status != 403 {
		t.Errorf("support searches every agency: %d", status)
	}
	if _, out := e.call(boss, "", "GET", "/api/v1/platform/traceback?phone=5125550177&at="+time.Now().UTC().Add(-72*time.Hour).Format(time.RFC3339), nil); len(out["calls"].([]any)) != 0 {
		t.Errorf("another day: %v", out)
	}

	// Under a legal hold no lead is deleted, whatever asks; lifting it lets go. Another agency is not held.
	if set(boss, map[string]any{"legal_hold": true, "why": "Smith v. Blue Door"}) != 200 {
		t.Fatal("hold")
	}
	remove := func(org string) error {
		tx, err := e.s.st.begin(ctx, scope{orgID: org})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		_, err = tx.Exec(ctx, `DELETE FROM leads`)
		return err
	}
	if err := remove(orgA); err == nil || !strings.Contains(err.Error(), "legal hold") {
		t.Errorf("a held lead was deleted: %v", err)
	}
	if err := remove(orgB); err != nil {
		t.Errorf("another agency is held: %v", err)
	}
	// Held by any path: a deletion that names no agency (here the database's own login), and a note or a file removed on its own.
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.leads WHERE org_id = $1`, orgA); err == nil || !strings.Contains(err.Error(), "legal hold") {
		t.Errorf("a held lead was deleted without the agency set: %v", err)
	}
	var note, file string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.notes (org_id, lead_id, body) VALUES ($1, $2, 'Spoke to the owner') RETURNING id::text`, orgA, lead).Scan(&note); err != nil {
		t.Fatal(err)
	}
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.lead_files (org_id, lead_id, name, mime, size, uploaded_by, body) VALUES ($1, $2, 'a.txt', 'text/plain', 1, $3, 'x') RETURNING id::text`, orgA, lead, alice).Scan(&file); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.notes WHERE id = $1`, note); err == nil || !strings.Contains(err.Error(), "legal hold") {
		t.Errorf("a held note was deleted: %v", err)
	}
	if _, err := e.admin.Exec(ctx, `DELETE FROM crm.lead_files WHERE id = $1`, file); err == nil || !strings.Contains(err.Error(), "legal hold") {
		t.Errorf("a held file was deleted: %v", err)
	}
	// The owner cannot ask for a restore, which would remove what came since the backup.
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.mu.Lock()
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.mu.Unlock()
	day := time.Now().UTC().AddDate(0, 0, -2).Format(time.DateOnly)
	if code, out := e.call(alice, orgA, "POST", "/api/v1/restores", map[string]any{"backup_date": day, "reason": "A bad import overwrote names"}); code != 409 {
		t.Errorf("a restore asked under a legal hold: %d %v", code, out)
	}
	// Nor carry out a person's request to delete their data (CRM-43 review): with no lead of theirs, it would still have deleted their
	// form sends and asked the dialer to erase its calls and texts with them.
	code, asked := e.call(alice, orgA, "POST", "/api/v1/data-requests", map[string]any{"kind": "delete", "phone": "512-555-9911", "received_on": day})
	if code != 201 {
		t.Fatalf("a request to delete: %d %v", code, asked)
	}
	if code, out := e.call(alice, orgA, "POST", "/api/v1/data-requests/"+asked["id"].(string)+"/delete", map[string]any{"confirm": true}); code != 409 || out["error"].(map[string]any)["code"] != "legal_hold" {
		t.Errorf("a person's data deleted under a legal hold: %d %v", code, out)
	}
	var requestStatus string
	var erasures int
	if err := e.admin.QueryRow(ctx, `SELECT (SELECT status FROM crm.data_requests WHERE id = $1), (SELECT count(*) FROM crm.dialer_erasures WHERE phone_key = '5125559911')`, asked["id"]).Scan(&requestStatus, &erasures); err != nil {
		t.Fatal(err)
	}
	if requestStatus != "open" || erasures != 0 {
		t.Errorf("under the hold: the request is %s, %d asks to the dialer to erase", requestStatus, erasures)
	}
	// A referral is the other agency's record too: a deletion in an agency that is not held keeps the referral whole when the agency it
	// went to is held (CRM-43 review).
	var leadB string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'Pat Referred', '5125550166') RETURNING id::text`, orgB).Scan(&leadB); err != nil {
		t.Fatal(err)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_referrals (from_org, to_org, from_lead_id, name, phone, consent_confirmed_at, consent_confirmed_by, sent_by) VALUES ($1, $2, $3, 'Pat Referred', '5125550166', now(), $4, $4)`, orgB, orgA, leadB, carol); err != nil {
		t.Fatal(err)
	}
	func() {
		tx, err := e.s.st.begin(ctx, scope{orgID: orgB})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if err := eraseLeads(ctx, tx, &dataRequest{}, []string{leadB}, nil); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}()
	var referred string
	if err := e.admin.QueryRow(ctx, `SELECT name FROM crm.lead_referrals WHERE from_lead_id = $1`, leadB).Scan(&referred); err != nil || referred != "Pat Referred" {
		t.Errorf("a held agency's referral was blanked: %q %v", referred, err)
	}
	// A held agency's list waits in the bin past its 30 days, and does not keep another agency's list from going.
	other := newID(t)
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.list_bin (project_id, org_id, deleted_at) VALUES ($1, $2, now() - interval '40 days'), ($3, $4, now() - interval '35 days')`,
		newID(t), orgA, other, orgB); err != nil {
		t.Fatal(err)
	}
	if err := e.s.emptyListBin(ctx); err != nil {
		t.Errorf("emptying the bin with a held agency in it: %v", err)
	}
	var waiting, gone int
	_ = e.admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE org_id = $1), count(*) FILTER (WHERE project_id = $2) FROM crm.list_bin`, orgA, other).Scan(&waiting, &gone)
	if waiting != 1 || gone != 0 {
		t.Errorf("the bin: %d of the held agency's lists wait, %d of the other's stay", waiting, gone)
	}
	if set(boss, map[string]any{"why": "The case is over"}) != 200 {
		t.Fatal("lift")
	}
	if err := remove(orgA); err != nil {
		t.Errorf("still held: %v", err)
	}
}
