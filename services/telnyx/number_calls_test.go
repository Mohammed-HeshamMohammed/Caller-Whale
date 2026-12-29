package telnyx

import (
	"strings"
	"testing"
	"time"
)

// Staff see what a number did and its calls, page by page, without the other side's whole number; another agency's number is not found.
func TestStaffSeeTheCallsOfANumber(t *testing.T) {
	e := newEnv(t)
	other := newUUID()
	add := func(org, direction, from, to string, ago time.Duration, more string) string {
		id := newUUID()
		if _, err := e.s.st.db.Exec(t.Context(), `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, created_at, ended_at, report_state)
			VALUES ($1, $2, $3, $4, $5, $6, now() - $7::interval, now() - $7::interval + interval '5 minutes', 'reported')`, id, org, e.user, direction, from, to, ago.String()); err != nil {
			t.Fatal(err)
		}
		if more != "" {
			if _, err := e.s.st.db.Exec(t.Context(), `UPDATE calls SET `+more+` WHERE id = $1`, id); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	rang := func(id, column, at string) {
		t.Helper()
		if _, err := e.s.st.db.Exec(t.Context(), `INSERT INTO call_rings (call_id, `+column+`) SELECT id, `+at+` FROM calls WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
	lead := "+15126660001"
	add(e.org, "outgoing", e.number, lead, 1*time.Hour, `answered_at = created_at + interval '3 minutes'`) // 2 minutes
	add(e.org, "outgoing", e.number, lead, 2*time.Hour, "")
	rang(add(e.org, "incoming", lead, e.number, 3*time.Hour, `answered_at = created_at`), "agent_answered_at", `created_at + interval '1 minute'`) // 4 minutes
	add(e.org, "incoming", lead, e.number, 4*time.Hour, `answered_at = created_at`)                                                                // this service answered it, no person did
	rang(add(e.org, "incoming", lead, e.number, 5*time.Hour, `answered_at = created_at`), "voicemail_at", `created_at`)
	add(e.org, "outgoing", e.number, lead, 6*time.Hour, `sip_code = '403'`)
	add(e.org, "outgoing", e.number, lead, 40*24*time.Hour, `answered_at = created_at`)
	add(e.org, "outgoing", "+15125550999", lead, time.Hour, `answered_at = created_at`) // another of its numbers
	add(other, "outgoing", e.number, lead, time.Hour, `answered_at = created_at`)       // an agency that had the number before

	path := "/" + e.number + "/calls?org=" + e.org
	status, out := e.staff("GET", path, nil)
	if status != 200 || out["out"] != 3.0 || out["in"] != 3.0 || out["answered"] != 2.0 || out["minutes"] != 6.0 || out["more"] != false {
		t.Fatalf("its month: %d %v", status, out)
	}
	// All its numbers together: one more call, answered for 5 minutes, from another of them.
	if status, all := e.staff("GET", "/agency-calls?org="+e.org, nil); status != 200 || all["calls"] != 7.0 || all["answered"] != 3.0 || all["minutes"] != 11.0 || all["callers"] != 1.0 {
		t.Errorf("the agency's month: %d %v", status, all)
	}
	if status, _ := e.staff("GET", "/agency-calls?org=x", nil); status != 400 {
		t.Errorf("no agency: %d", status)
	}
	results := []string{}
	for _, v := range out["calls"].([]any) {
		call := v.(map[string]any)
		results = append(results, call["result"].(string))
		if call["other"] != "••• 0001" {
			t.Errorf("the other side is shown as %v", call["other"])
		}
		if nobody := call["result"] == "missed" || call["direction"] == "incoming" && call["result"] == "voicemail"; nobody != (call["user_id"] == nil) {
			t.Errorf("who: %v", call)
		}
	}
	if got := strings.Join(results, " "); got != "answered no_answer answered missed voicemail refused answered" {
		t.Errorf("results: %s", got)
	}
	if first := out["calls"].([]any)[0].(map[string]any); first["seconds"] != 120.0 {
		t.Errorf("its length: %v", first)
	}

	for range numberCallPage {
		add(e.org, "outgoing", e.number, lead, 50*24*time.Hour, "")
	}
	_, out = e.staff("GET", path, nil)
	page := out["calls"].([]any)
	seen := map[string]bool{}
	for _, v := range page {
		seen[v.(map[string]any)["id"].(string)] = true
	}
	if len(page) != numberCallPage || out["more"] != true {
		t.Fatalf("a page: %d, more %v", len(page), out["more"])
	}
	_, out = e.staff("GET", path+"&after="+page[len(page)-1].(map[string]any)["id"].(string), nil)
	for _, v := range out["calls"].([]any) {
		seen[v.(map[string]any)["id"].(string)] = true
	}
	if len(seen) != numberCallPage+7 || out["more"] != false {
		t.Errorf("the next page: %d calls in all, more %v", len(seen), out["more"])
	}

	if status, _ := e.staff("GET", "/"+e.number+"/calls?org="+other, nil); status != 404 {
		t.Errorf("a number the agency does not have: %d", status)
	}
	if status, _ := e.staff("GET", path+"&after=x", nil); status != 400 {
		t.Errorf("a wrong page: %d", status)
	}
}
