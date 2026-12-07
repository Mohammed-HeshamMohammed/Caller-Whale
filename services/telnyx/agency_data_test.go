package telnyx

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// A closed agency's calls and texts go after its 30 days (CRM-05); its phone numbers stay for staff to release, and another agency's
// rows are untouched.
func TestAClosedAgencysCallsAndTextsAreDeleted(t *testing.T) {
	e := newEnv(t)
	e.s.cfg.crmToken = strings.Repeat("c", 32)
	ctx := context.Background()
	other := newUUID()
	for _, org := range []string{e.org, other} {
		if _, err := e.s.st.db.Exec(ctx, `INSERT INTO agent_status (org_id, user_id, status) VALUES ($1, $2, 'available')`, org, newUUID()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO numbers (phone_number, org_id, user_id) VALUES ('+15125550999', $1, $2)`, other, newUUID()); err != nil {
		t.Fatal(err)
	}
	ask := func(method, path, token string) (int, map[string]any) {
		req, _ := http.NewRequest(method, e.ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		return e.send(req)
	}
	if code, _ := ask("POST", "/internal/v1/agency-data/"+e.org+"/delete", "wrong"); code != http.StatusUnauthorized {
		t.Fatalf("a wrong secret: %d", code)
	}
	code, counted := ask("GET", "/internal/v1/agency-data/"+e.org, e.s.cfg.crmToken)
	if code != http.StatusOK || len(counted["tables"].([]any)) == 0 {
		t.Fatalf("count: %d %v", code, counted)
	}
	code, out := ask("POST", "/internal/v1/agency-data/"+e.org+"/delete", e.s.cfg.crmToken)
	if code != http.StatusOK || out["deleted"] != true {
		t.Fatalf("delete: %d %v", code, out)
	}
	count := func(q string, args ...any) int {
		var n int
		if err := e.s.st.db.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT count(*) FROM agent_status WHERE org_id = $1`, e.org); n != 0 {
		t.Fatalf("%d status rows of the closed agency are left", n)
	}
	if n := count(`SELECT count(*) FROM numbers WHERE org_id = $1`, e.org); n == 0 {
		t.Fatal("the closed agency's phone numbers were deleted; staff release them with the carrier")
	}
	if n := count(`SELECT count(*) FROM agent_status WHERE org_id = $1`, other); n != 1 {
		t.Fatal("another agency's rows were touched")
	}
	if n := count(`SELECT count(*) FROM numbers WHERE org_id = $1`, other); n != 1 {
		t.Fatal("another agency's number was touched")
	}
}
