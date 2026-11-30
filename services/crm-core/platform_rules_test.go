package crm

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A rule for an area code refuses calls (and texts, where it says so) outside its hours and days in every zone, and past its calls in a
// day. Other area codes are not touched; support only reads; nothing is entered to begin with.
func TestCallingRules(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	boss, helper := newID(t), newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.rules.people_[helper] = peopleReply{UserID: helper, PlatformRole: "support"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	const path = "/api/v1/platform/calling-rules"
	rule := func(change map[string]any) map[string]any {
		out := map[string]any{"name": "Example state", "area_codes": []string{"512", "737"}, "zones": []string{"America/Chicago", "America/Denver"}, "days": []int{1, 2, 3, 4, 5, 6},
			"from_min": 8 * 60, "until_min": 20 * 60, "per_day": 2, "texts": true, "source": "The lawyer's letter", "on": true}
		for k, v := range change {
			out[k] = v
		}
		return out
	}
	if status, out := e.call(helper, "", "GET", path, nil); status != 200 || len(out["rules"].([]any)) != 0 {
		t.Fatalf("to begin with: %d %v", status, out)
	}
	for name, c := range map[string]struct {
		who    string
		change map[string]any
		want   int
	}{
		"support":           {helper, nil, 403},
		"an agency's owner": {alice, nil, 403},
		"no source":         {boss, map[string]any{"source": ""}, 400},
		"no such zone":      {boss, map[string]any{"zones": []string{"America/Nowhere"}}, 400},
		"not an area code":  {boss, map[string]any{"area_codes": []string{"12"}}, 400},
		"no days":           {boss, map[string]any{"days": []int{}}, 400},
		"hours backwards":   {boss, map[string]any{"until_min": 60}, 400},
	} {
		if status, out := e.call(c.who, "", "POST", path, rule(c.change)); status != c.want {
			t.Errorf("%s: %d %v", name, status, out)
		}
	}
	status, out := e.call(boss, "", "POST", path, rule(nil))
	if status != 200 {
		t.Fatalf("saving: %d %v", status, out)
	}
	id := out["id"].(string)
	ask := func(phone string, at time.Time) map[string]any {
		t.Helper()
		tx, err := e.s.st.begin(ctx, scope{orgID: orgA})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		reply := map[string]any{"may_call": true}
		if err := ruleLead(ctx, tx, phone, reply, at); err != nil {
			t.Fatal(err)
		}
		return reply
	}
	chicago, _ := time.LoadLocation("America/Chicago")
	at := func(day, hour int) time.Time { return time.Date(2026, 11, day, hour, 30, 0, 0, chicago) } // the 30th is a Monday
	for name, c := range map[string]struct {
		phone string
		at    time.Time
		open  bool
	}{
		"Monday noon":                         {"(512) 555-0100", at(30, 12), true},
		"08:30 in Chicago is 07:30 in Denver": {"+1 737 555 0100", at(30, 8), false},
		"after eight in the evening":          {"5125550100", at(30, 20), false},
		"a Sunday":                            {"5125550100", at(29, 12), false},
		"another area code on that Sunday":    {"3055550100", at(29, 12), true},
		"a short number":                      {"5550100", at(29, 12), true},
	} {
		r := ask(c.phone, c.at)
		if r["may_call"] != c.open || (r["texts_wait"] == nil) != c.open {
			t.Errorf("%s: %v", name, r)
		}
	}
	// Two calls in a day are as many as allowed; texts are not counted by that.
	var lead string
	if err := e.admin.QueryRow(ctx, `INSERT INTO crm.leads (org_id, name, phone) VALUES ($1, 'Lead', '5125550100') RETURNING id::text`, orgA).Scan(&lead); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.call_events (org_id, lead_id, outcome, meaning, occurred_at, phone) VALUES ($1, $2, 'No answer', 'no_answer', $3, '(512) 555-0100')`, orgA, lead, at(30, 11)); err != nil {
			t.Fatal(err)
		}
	}
	if r := ask("5125550100", at(30, 12)); r["may_call"] != false || r["texts_wait"] != nil || !strings.Contains(r["reason"].(string), "as often as allowed") {
		t.Errorf("a third call: %v", r)
	}
	if status, _ := e.call(boss, "", "PUT", path+"/"+id, rule(map[string]any{"on": false})); status != 200 {
		t.Fatal("switching it off")
	}
	if r := ask("5125550100", at(29, 12)); r["may_call"] != true {
		t.Errorf("a rule that is off: %v", r)
	}
	if status, _ := e.call(boss, "", "DELETE", path+"/"+id, nil); status != 200 {
		t.Error("removing it")
	}
	if status, _ := e.call(boss, "", "PUT", path+"/"+id, rule(nil)); status != 404 {
		t.Error("a removed rule is saved")
	}
}

// A practice agency gets made-up leads and cannot call or text; only those leads go again, and an agency with its own never becomes one.
func TestPracticeAgency(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	boss, helper := newID(t), newID(t)
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	e.rules.people_[helper] = peopleReply{UserID: helper, PlatformRole: "support"}
	e.call(alice, orgA, "GET", "/api/v1/me", nil)
	e.call(carol, orgB, "GET", "/api/v1/me", nil)
	set := func(who, org string, on bool) int {
		status, _ := e.call(who, "", "PUT", "/api/v1/platform/agencies/"+org+"/practice", map[string]any{"on": on})
		return status
	}
	count := func(org string) (n int) {
		if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.leads WHERE org_id = $1 AND deleted_at IS NULL`, org).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name) VALUES ($1, 'A real one')`, orgB); err != nil {
		t.Fatal(err)
	}
	if set(helper, orgA, true) != 403 || set(alice, orgA, true) != 403 || set(boss, orgB, true) != 409 || set(boss, newID(t), true) != 404 || set(boss, orgA, false) != 409 {
		t.Error("made one wrongly")
	}
	if set(boss, orgA, true) != 200 || count(orgA) != 24 || set(boss, orgA, true) != 409 {
		t.Fatalf("%d leads", count(orgA))
	}
	l, err := limitsOf(ctx, e.s.st.db, orgA)
	if err != nil || !l.CallsStopped || !l.TextsStopped {
		t.Errorf("a practice agency may call: %+v %v", l, err)
	}
	if status, out := e.call(helper, "", "GET", "/api/v1/platform/practice", nil); status != 200 || len(out["agencies"].([]any)) != 1 {
		t.Errorf("the list: %d %v", status, out)
	}
	if _, err := e.admin.Exec(ctx, `INSERT INTO crm.leads (org_id, name) VALUES ($1, 'Added by hand')`, orgA); err != nil {
		t.Fatal(err)
	}
	if set(boss, orgA, false) != 200 || count(orgA) != 1 || count(orgB) != 1 {
		t.Errorf("emptied: %d and %d left", count(orgA), count(orgB))
	}
	if l, _ := limitsOf(ctx, e.s.st.db, orgA); !l.CallsStopped {
		t.Error("the stop was lifted by itself")
	}
}
