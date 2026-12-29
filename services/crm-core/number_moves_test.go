package crm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// D444: only the owners move a number, each with a code from the last 5 minutes and within the plan; staff move one without; and the
// agency, who asks and who answers its calls are worked out here, never taken from the body.
func TestOnlyOwnersAndStaffMoveANumber(t *testing.T) {
	e := newEnv(t)
	e.seed()
	var path string
	var body map[string]any
	status, answer := 200, `{"phone_number":"+15125550100","from_org":"`+orgA+`","arrived":true}`
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, body = r.Method+" "+r.URL.String(), nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	defer dialer.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken = dialer.URL, "dialer"
	e.s.planNumbersFn = func(context.Context, string) (int, error) { return 5, nil }
	admin, staff, support := newID(t), newID(t), newID(t)
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.grants[carol+"|"+orgB] = g
	g.Roles = []string{"admin"}
	e.rules.grants[admin+"|"+orgA] = g
	e.rules.roster[orgA] = []member{{UserID: alice, Roles: []string{"owner"}}}
	e.rules.roster[orgB] = []member{{UserID: carol, Roles: []string{"owner"}}}
	e.rules.people_[staff] = peopleReply{UserID: staff, PlatformRole: "system_admin"}
	e.rules.people_[support] = peopleReply{UserID: support, PlatformRole: "support"}

	const mine = "/api/v1/phone-numbers"
	number := mine + "/+15125550100/move"
	platform := "/api/v1/platform/agencies/" + orgA + "/phone-numbers/+15125550100/move"
	ask := func(who, org, method, to string, ago time.Duration, more map[string]any) (int, string) {
		t.Helper()
		forged := map[string]any{"org_id": newID(t), "included": 500, "user_id": bob, "staff": "Somebody else"}
		for k, v := range more {
			forged[k] = v
		}
		b, _ := json.Marshal(forged)
		req, _ := http.NewRequest(method, e.ts.URL+to, strings.NewReader(string(b)))
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
			m["sub"], m["name"], m["mfa"], m["auth_time"] = who, "Someone", true, time.Now().Add(-ago).Unix()
		}))
		req.Header.Set("x-callerwhale-org", org)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct{ Error struct{ Code string } }
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out.Error.Code
	}

	code, on, off := map[string]any{"code": "ABCDE-23456"}, map[string]any{"on": true}, map[string]any{"on": false}
	for _, c := range []struct {
		name, who, org, method, path string
		ago                          time.Duration
		body                         map[string]any
		want                         int
		code, asks                   string
	}{
		{"an admin makes a code", admin, orgA, "PUT", number, 0, on, 403, "forbidden", ""},
		{"a caller makes a code", bob, orgA, "PUT", number, 0, on, 403, "forbidden", ""},
		{"the owner, long after signing in", alice, orgA, "PUT", number, 6 * time.Minute, on, 403, "step_up_required", ""},
		{"the owner makes a code", alice, orgA, "PUT", number, 0, on, 200, "", "PUT /internal/v1/numbers/+15125550100/move"},
		{"an admin ends it", admin, orgA, "PUT", number, 0, off, 403, "forbidden", ""},
		{"the owner ends it", alice, orgA, "PUT", number, time.Hour, off, 200, "", "DELETE /internal/v1/numbers/+15125550100/move"},
		{"a caller takes one", bob, orgA, "POST", mine + "/receive", 0, code, 403, "forbidden", ""},
		{"the other owner, long after signing in", carol, orgB, "POST", mine + "/receive", 6 * time.Minute, code, 403, "step_up_required", ""},
		{"the other owner takes it", carol, orgB, "POST", mine + "/receive", 0, code, 200, "", "POST /internal/v1/numbers/receive"},
		{"support moves one", support, orgA, "POST", platform, 0, map[string]any{"to_org": orgB}, 403, "forbidden", ""},
		{"an owner uses the staff's way", alice, orgA, "POST", platform, 0, map[string]any{"to_org": orgB}, 403, "forbidden", ""},
		{"staff, to nowhere", staff, orgA, "POST", platform, 0, nil, 400, "bad_request", ""},
		{"staff, to the same agency", staff, orgA, "POST", platform, 0, map[string]any{"to_org": orgA}, 400, "bad_request", ""},
		{"staff, to an agency nobody owns", staff, orgA, "POST", platform, 0, map[string]any{"to_org": newID(t)}, 400, "bad_request", ""},
		{"staff move it", staff, orgA, "POST", platform, 0, map[string]any{"to_org": orgB}, 200, "", "POST /internal/v1/numbers/+15125550100/move-to"},
	} {
		path = ""
		got, said := ask(c.who, c.org, c.method, c.path, c.ago, c.body)
		if got != c.want || said != c.code || path != c.asks {
			t.Errorf("%s: %d %s, asked %q", c.name, got, said, path)
		}
		if path != "" && (body["org_id"] != c.org || body["staff"] == "Somebody else" || body["user_id"] == bob) {
			t.Errorf("%s passed on %v", c.name, body)
		}
		switch c.name {
		case "the other owner takes it":
			if body["code"] != "ABCDE-23456" || body["included"] != 5.0 || body["user_id"] != carol {
				t.Errorf("%s passed on %v", c.name, body)
			}
		case "staff move it":
			if body["to_org"] != orgB || body["user_id"] != carol {
				t.Errorf("%s passed on %v", c.name, body)
			}
		}
	}

	// The first owner is told each time, the other one when staff did it.
	told := func(org, like string) int {
		var n int
		if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM crm.tasks WHERE org_id = $1 AND title LIKE $2`, org, like).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if left, came := told(orgA, "Your phone number +15125550100 moved to %"), told(orgB, "Caller Whale gave your agency the phone number +15125550100, from %"); left != 2 || came != 1 {
		t.Fatalf("told %d and %d times", left, came)
	}

	// On its way, and refused: the page hears which.
	status, answer = 202, `{"phone_number":"+15125550100","from_org":"`+orgA+`","arrived":false}`
	if got, _ := ask(carol, orgB, "POST", mine+"/receive", 0, code); got != 202 || told(orgA, "Your phone number +15125550100 is moving to %") != 1 {
		t.Fatalf("on its way: %d", got)
	}
	status, answer = 400, `{"error":{"code":"bad_request","message":"That code does not work."}}`
	if got, said := ask(carol, orgB, "POST", mine+"/receive", 0, code); got != 400 || said != "bad_request" {
		t.Fatalf("refused: %d %s", got, said)
	}
	// An agency staff stopped from taking numbers does not get one this way either.
	if _, err := e.s.st.db.Exec(t.Context(), `INSERT INTO number_buying (org_id, stopped, reason, updated_by) VALUES ($1, true, 'Unpaid bill', 'Mona')`, orgB); err != nil {
		t.Fatal(err)
	}
	path = ""
	if got, _ := ask(carol, orgB, "POST", mine+"/receive", 0, code); got != 403 || path != "" {
		t.Fatalf("a stopped agency took one: %d", got)
	}
}
