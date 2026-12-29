package crm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// D439: the owner and admins say who uses the agency's numbers, only the owner puts one on hold, and only Caller Whale's staff lock one.
// The agency, who asks and who takes the calls in are worked out here, never taken from the body.
func TestAnAgencyHandlesItsOwnPhoneNumbers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	type asked struct {
		method, path string
		body         map[string]any
	}
	var last *asked
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = &asked{method: r.Method, path: r.URL.String()}
		_ = json.NewDecoder(r.Body).Decode(&last.body)
		_, _ = w.Write([]byte(`{"changed":true}`))
	}))
	defer dialer.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken = dialer.URL, "dialer"
	admin, lead, client, gone, staff, support := newID(t), newID(t), newID(t), newID(t), newID(t), newID(t)
	team := newID(t)
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	g.Roles = []string{"admin"}
	e.rules.grants[admin+"|"+orgA] = g
	at := int64(1)
	e.rules.roster[orgA] = append(e.rules.roster[orgA], member{UserID: admin, Roles: []string{"admin"}}, member{UserID: lead, Roles: []string{"manager"}},
		member{UserID: client, Roles: []string{"client"}}, member{UserID: gone, Roles: []string{"caller"}, SuspendedAt: &at})
	e.rules.teamList = map[string][]authzTeam{orgA: {{TeamID: team, Name: "One", ManagerID: lead, ManagerIDs: []string{lead}}}}
	e.rules.people_[staff] = peopleReply{UserID: staff, PlatformRole: "system_admin"}
	e.rules.people_[support] = peopleReply{UserID: support, PlatformRole: "support"}

	const mine = "/api/v1/phone-numbers"
	number := mine + "/+15125550100"
	forged := func(more map[string]any) map[string]any {
		body := map[string]any{"org_id": orgB, "staff": "Somebody else", "user_id": bob, "by_agency": false, "resting": true, "daily_limit": 1000}
		for k, v := range more {
			body[k] = v
		}
		return body
	}
	for _, c := range []struct {
		name, who, org, method, path string
		body                         map[string]any
		want                         int
		asks, takes                  string
	}{
		{"the owner reads", alice, orgA, "GET", mine, nil, 200, "/internal/v1/numbers/agency?org=" + orgA, ""},
		{"an admin reads", admin, orgA, "GET", mine, nil, 200, "/internal/v1/numbers/agency?org=" + orgA, ""},
		{"a caller reads", bob, orgA, "GET", mine, nil, 403, "", ""},
		{"another agency's owner reads", carol, orgA, "GET", mine, nil, 403, "", ""},
		{"to everyone", admin, orgA, "PUT", number, forged(nil), 200, "/internal/v1/numbers/+15125550100/use", alice},
		{"to a person", alice, orgA, "PUT", number, forged(map[string]any{"assigned_to": bob}), 200, "/internal/v1/numbers/+15125550100/use", bob},
		{"to a team", alice, orgA, "PUT", number, forged(map[string]any{"team_id": team}), 200, "/internal/v1/numbers/+15125550100/use", lead},
		{"to both", alice, orgA, "PUT", number, forged(map[string]any{"team_id": team, "assigned_to": bob}), 400, "", ""},
		{"to a stranger", alice, orgA, "PUT", number, forged(map[string]any{"assigned_to": carol}), 400, "", ""},
		{"to a client", alice, orgA, "PUT", number, forged(map[string]any{"assigned_to": client}), 400, "", ""},
		{"to someone suspended", alice, orgA, "PUT", number, forged(map[string]any{"assigned_to": gone}), 400, "", ""},
		{"to no team of theirs", alice, orgA, "PUT", number, forged(map[string]any{"team_id": newID(t)}), 400, "", ""},
		{"by a caller", bob, orgA, "PUT", number, forged(nil), 403, "", ""},
		{"held by the owner", alice, orgA, "PUT", number + "/hold", forged(map[string]any{"on": true}), 200, "/internal/v1/numbers/+15125550100/hold", ""},
		{"held by an admin", admin, orgA, "PUT", number + "/hold", forged(map[string]any{"on": true}), 403, "", ""},
		{"a way round, in the number", alice, orgA, "PUT", mine + "/x%2F..%2F..%2Fbuy/hold", forged(map[string]any{"on": true}), 200, "/internal/v1/numbers/x%2F..%2F..%2Fbuy/hold", ""},
	} {
		last = nil
		status, out := e.call(c.who, c.org, c.method, c.path, c.body)
		if status != c.want || (last != nil) != (c.asks != "") || last != nil && last.path != c.asks {
			t.Errorf("%s: %d %v, asked %+v", c.name, status, out, last)
			continue
		}
		if last == nil || c.method == "GET" {
			continue
		}
		b := last.body
		if b["org_id"] != orgA || b["staff"] == "Somebody else" || b["staff"] == "" || b["resting"] != nil || b["daily_limit"] != nil || c.takes != "" && b["user_id"] != c.takes || c.takes == "" && b["by_agency"] != true {
			t.Errorf("%s asked %v", c.name, b)
		}
	}

	// The lock.
	lock := "/api/v1/platform/agencies/" + orgA + "/phone-numbers/+15125550100/lock"
	for _, who := range []string{alice, admin, support} {
		last = nil
		if status, _ := e.call(who, orgA, "PUT", lock, map[string]any{"on": false}); status != 403 || last != nil {
			t.Errorf("unlocked by someone who may not: %d", status)
		}
	}
	if status, _ := e.call(staff, "", "PUT", lock, map[string]any{"on": true, "reason": "Spam complaints", "org_id": orgB}); status != 200 || last.body["org_id"] != orgA || last.body["reason"] != "Spam complaints" {
		t.Fatalf("locking: %d %+v", status, last)
	}
	told := func() (n int) {
		if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM crm.tasks WHERE org_id = $1 AND assignee_id = $2`, orgA, alice).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if told() != 1 {
		t.Fatalf("the owner was told %d times", told())
	}

	// Who a number belongs to once people and teams are gone.
	has := func(phone, user string, person, team any) map[string]any {
		return map[string]any{"phone_number": phone, "user_id": user, "assigned_to": person, "team_id": team}
	}
	ask := func(token string) (int, []any) {
		b, _ := json.Marshal(map[string]any{"org_id": orgA, "numbers": []any{has("1", bob, bob, nil), has("2", carol, carol, nil), has("3", lead, nil, team), has("4", lead, nil, newID(t)), has("5", carol, nil, nil)}})
		r, _ := http.NewRequest("POST", e.ts.URL+"/internal/v1/dialer/number-people", bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct {
			Numbers []any `json:"numbers"`
		}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out.Numbers
	}
	if status, _ := ask("wrong"); status != 401 {
		t.Fatalf("a wrong secret: %d", status)
	}
	status, changed := ask("dialer")
	if status != 200 || len(changed) != 3 {
		t.Fatalf("%d %v", status, changed)
	}
	for i, phone := range []string{"2", "4", "5"} {
		if c := changed[i].(map[string]any); c["phone_number"] != phone || c["user_id"] != alice || c["assigned_to"] != nil || c["team_id"] != nil {
			t.Errorf("changed %v", c)
		}
	}
	if told() != 3 {
		t.Fatalf("the owner was told %d times", told())
	}
	e.rules.roster[orgA] = nil // the list came back empty: nobody loses a number over it
	if _, changed = ask("dialer"); len(changed) != 0 {
		t.Fatalf("taken away on an empty list: %v", changed)
	}
}
