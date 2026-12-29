package crm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// D440: only the owner takes numbers, as many as the plan or staff say, with a code from the last 5 minutes; staff stop it with a reason.
func TestOnlyTheOwnerTakesNumbersWithinWhatStaffAllow(t *testing.T) {
	e := newEnv(t)
	e.seed()
	var path string
	var body map[string]any
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, body = r.Method+" "+r.URL.String(), nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"numbers":[]}`))
	}))
	defer dialer.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken = dialer.URL, "dialer"
	plan, planErr := 5, error(nil)
	e.s.planNumbersFn = func(context.Context, string) (int, error) { return plan, planErr }
	admin, staff, support := newID(t), newID(t), newID(t)
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	g.Roles = []string{"admin"}
	e.rules.grants[admin+"|"+orgA] = g
	e.rules.people_[staff] = peopleReply{UserID: staff, PlatformRole: "system_admin"}
	e.rules.people_[support] = peopleReply{UserID: support, PlatformRole: "support"}

	const mine = "/api/v1/phone-numbers"
	forged := map[string]any{"org_id": orgB, "included": 500, "user_id": bob, "staff": "Somebody else", "phone_numbers": []string{"+17375550101"}}
	for _, c := range []struct{ method, path string }{{"GET", mine + "/for-sale?area_code=737"}, {"POST", mine + "/orders"}, {"POST", mine + "/orders/x/buy"}, {"DELETE", mine + "/orders/x"}} {
		for _, who := range []string{admin, bob} {
			path = ""
			if status, _ := e.call(who, orgA, c.method, c.path, forged); status != 403 || path != "" {
				t.Errorf("%s %s by someone who is not the owner: %d", c.method, c.path, status)
			}
		}
	}
	if status, _ := e.call(alice, orgA, "GET", mine+"/for-sale?area_code=737%26org=x", nil); status != 200 || path != "GET /internal/v1/numbers/for-agency?area_code=737%26org%3Dx&org="+orgA {
		t.Fatalf("searching: %d %s", status, path)
	}
	if status, _ := e.call(alice, orgA, "POST", mine+"/orders", forged); status != 200 || path != "POST /internal/v1/numbers/reserve" ||
		body["org_id"] != orgA || body["included"] != 5.0 || body["user_id"] != alice || body["staff"] == "Somebody else" {
		t.Fatalf("holding: %d %s %v", status, path, body)
	}

	// Taking them needs a code from the last 5 minutes.
	take := func(mfa bool, ago time.Duration) (int, string) {
		req, _ := http.NewRequest("POST", e.ts.URL+mine+"/orders/o1/buy", nil)
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) {
			m["sub"], m["name"], m["mfa"], m["auth_time"] = alice, "Alice", mfa, time.Now().Add(-ago).Unix()
		}))
		req.Header.Set("x-callerwhale-org", orgA)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out struct{ Error struct{ Code string } }
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out.Error.Code
	}
	path = ""
	for _, c := range []struct {
		mfa bool
		ago time.Duration
	}{{false, 0}, {true, 6 * time.Minute}, {true, -time.Hour}} {
		if status, code := take(c.mfa, c.ago); status != 403 || code != "step_up_required" || path != "" {
			t.Fatalf("taken without a fresh code %+v: %d %s", c, status, code)
		}
	}
	if status, _ := take(true, time.Minute); status != 200 || path != "POST /internal/v1/numbers/orders/o1/buy" || body["included"] != 5.0 || body["org_id"] != orgA {
		t.Fatalf("taking: %d %s %v", status, path, body)
	}

	buying := func() map[string]any {
		_, out := e.call(alice, orgA, "GET", mine, nil)
		return out["buying"].(map[string]any)
	}
	if b := buying(); b["included"] != 5.0 {
		t.Fatalf("the page is told %v", b)
	}
	planErr = errors.New("billing is away") // the page still opens; nothing is taken on a guess
	if b := buying(); b["unavailable"] != true {
		t.Fatalf("without billing: %v", b)
	}
	if status, _ := e.call(alice, orgA, "POST", mine+"/orders", forged); status != 503 {
		t.Fatalf("held without knowing the plan: %d", status)
	}

	// Staff.
	set := "/api/v1/platform/agencies/" + orgA + "/number-buying"
	for _, who := range []string{alice, support} {
		if status, _ := e.call(who, orgA, "PUT", set, map[string]any{"included": 100}); status != 403 {
			t.Errorf("set by someone who may not: %d", status)
		}
	}
	for _, wrong := range []map[string]any{{"stopped": true}, {"included": -1}, {"included": 201}} {
		if status, _ := e.call(staff, "", "PUT", set, wrong); status != 400 {
			t.Errorf("%v: %d", wrong, status)
		}
	}
	if status, _ := e.call(staff, "", "PUT", set, map[string]any{"included": 8}); status != 200 || buying()["included"] != 8.0 {
		t.Fatalf("staff's own number: %d %v", status, buying())
	}
	if status, _ := e.call(staff, "", "PUT", set, map[string]any{"stopped": true, "reason": "Spam", "included": 8}); status != 200 || buying()["reason"] != "Spam" {
		t.Fatalf("stopping: %d %v", status, buying())
	}
	path = ""
	for _, c := range []struct{ method, path string }{{"GET", mine + "/for-sale?area_code=737"}, {"POST", mine + "/orders"}} {
		if status, _ := e.call(alice, orgA, c.method, c.path, forged); status != 403 || path != "" {
			t.Errorf("%s while stopped: %d", c.path, status)
		}
	}
	if status, _ := take(true, 0); status != 403 || path != "" {
		t.Errorf("taken while stopped: %d", status)
	}
	var told int
	if err := e.admin.QueryRow(t.Context(), `SELECT count(*) FROM crm.tasks WHERE org_id = $1 AND assignee_id = $2`, orgA, alice).Scan(&told); err != nil || told != 1 {
		t.Fatalf("the owner was told %d times: %v", told, err)
	}
	if status, out := e.call(support, "", "GET", set, nil); status != 200 || out["buying"].(map[string]any)["included"] != 8.0 || out["plan_included"] != nil {
		t.Fatalf("support reads %d %v", status, out)
	}
}

// What billing says about a plan's numbers: its limit, none when it does not say, and a set number when staff took the limit off.
func TestPlanNumbersComeFromBilling(t *testing.T) {
	answer := ""
	billing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(answer)) }))
	defer billing.Close()
	s := &server{cfg: config{billingURL: billing.URL, billingToken: "t"}}
	for says, want := range map[string]int{
		`{"plan":"solo","limits":{"phone_numbers":5},"overrides":{}}`:                        5,
		`{"plan":"pro","limits":{"phone_numbers":null},"overrides":{}}`:                      0,
		`{"plan":null,"limits":{},"overrides":{}}`:                                           0,
		`{"plan":"solo","limits":{"phone_numbers":null},"overrides":{"phone_numbers":null}}`: noLimitIs,
	} {
		answer = says
		if got, err := s.planNumbers(t.Context(), orgA); err != nil || got != want {
			t.Errorf("%s: %d %v", says, got, err)
		}
	}
	if _, err := (&server{}).planNumbers(t.Context(), orgA); err == nil {
		t.Error("without billing the plan is not known")
	}
}

// D443: closed for everyone until Caller Whale opens it; what an agency has goes on.
func TestTakingNumbersIsClosedUntilOpened(t *testing.T) {
	e := newEnv(t)
	e.seed()
	asked := []string{}
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte(`{"numbers":[]}`))
	}))
	defer dialer.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken = dialer.URL, "dialer"
	e.s.planNumbersFn = func(context.Context, string) (int, error) { return 5, nil }
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	const mine = "/api/v1/phone-numbers"
	for _, open := range [][]string{nil, {orgB}} {
		e.s.cfg.numbersOpenTo, asked = open, nil
		for _, c := range []struct{ method, path string }{{"GET", "/for-sale?area_code=737"}, {"POST", "/orders"}, {"POST", "/orders/x/buy"}, {"POST", "/orders/x/pay"}} {
			if status, _ := e.call(alice, orgA, c.method, mine+c.path, map[string]any{"phone_numbers": []string{"+17375550101"}}); status != 403 || len(asked) != 0 {
				t.Errorf("open to %v: %s %s answered %d and asked %v", open, c.method, c.path, status, asked)
			}
		}
		if status, out := e.call(alice, orgA, "GET", mine, nil); status != 200 || out["buying"].(map[string]any)["closed"] != true {
			t.Errorf("the page: %d %v", status, out)
		}
	}
	e.s.cfg.numbersOpenTo = []string{orgA}
	if status, _ := e.call(alice, orgA, "GET", mine+"/for-sale?area_code=737", nil); status != 200 {
		t.Errorf("opened for this agency: %d", status)
	}
	if _, out := e.call(alice, orgA, "GET", mine, nil); out["buying"].(map[string]any)["closed"] != nil {
		t.Errorf("the page still says closed: %v", out)
	}
}
