package crm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Staff see an agency's phone numbers; the owner, cofounder and system admins buy, give and take them back; nobody else does either. The
// agency and who asks are never taken from the body.
func TestOnlyStaffHandlePhoneNumbers(t *testing.T) {
	e := newEnv(t)
	e.seed()
	type asked struct {
		method, path string
		body         map[string]any
	}
	var last *asked
	status := http.StatusOK
	dialer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dialer" {
			t.Errorf("without the secret")
		}
		last = &asked{method: r.Method, path: r.URL.String()}
		_ = json.NewDecoder(r.Body).Decode(&last.body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"error":{"code":"refused","message":"Said by the phone service"}}`))
	}))
	defer dialer.Close()
	e.s.cfg.dialerURL, e.s.cfg.dialerToken = dialer.URL, "dialer"
	admin, support, viewer, tester := newID(t), newID(t), newID(t), newID(t)
	for id, role := range map[string]string{admin: "system_admin", support: "support", viewer: "viewer", tester: "tester"} {
		e.rules.people_[id] = peopleReply{UserID: id, PlatformRole: role}
	}
	base := "/api/v1/platform/agencies/" + orgA + "/phone-numbers"
	body := map[string]any{"org_id": orgB, "staff": "Somebody else", "user_id": alice}
	for _, c := range []struct{ method, path, wantMethod, wantPath string }{
		{"POST", base, "POST", "/internal/v1/numbers/buy"},
		{"PUT", base + "/+15125550100", "PUT", "/internal/v1/numbers/+15125550100"},
		{"DELETE", base + "/+15125550100", "POST", "/internal/v1/numbers/+15125550100/take-back"},
	} {
		for _, who := range []string{support, viewer, tester, alice} {
			last = nil
			if got, _ := e.call(who, "", c.method, c.path, body); got != 403 || last != nil {
				t.Errorf("%s %s by someone who may not: %d, asked %v", c.method, c.path, got, last)
			}
		}
		if got, out := e.call(admin, "", c.method, c.path, body); got != 200 {
			t.Fatalf("%s: %d %v", c.method, got, out)
		}
		if last.method != c.wantMethod || last.path != c.wantPath || last.body["org_id"] != orgA || last.body["staff"] == "Somebody else" || last.body["staff"] == "" {
			t.Errorf("%s asked %+v", c.method, last)
		}
	}
	for who, want := range map[string]int{admin: 200, support: 200, viewer: 200, tester: 403, alice: 403} {
		if got, _ := e.call(who, "", "GET", base, nil); got != want {
			t.Errorf("reading: %d, want %d", got, want)
		}
	}
	if last.path != "/internal/v1/numbers?org="+orgA {
		t.Errorf("read %s", last.path)
	}
	for who, want := range map[string]int{admin: 200, support: 200, tester: 403, alice: 403} {
		if got, _ := e.call(who, "", "GET", base+"/+15125550100/calls?after="+alice+"&org="+orgB, nil); got != want {
			t.Errorf("a number's calls: %d, want %d", got, want)
		}
	}
	if last.path != "/internal/v1/numbers/+15125550100/calls?after="+alice+"&org="+orgA {
		t.Errorf("a number's calls: %s", last.path)
	}
	if got, _ := e.call(admin, "", "GET", "/api/v1/platform/phone-numbers/for-sale?area_code=512", nil); got != 200 || last.path != "/internal/v1/numbers/for-sale?area_code=512" {
		t.Errorf("for sale: %d %s", got, last.path)
	}
	if got, _ := e.call(admin, "", "GET", "/api/v1/platform/phone-numbers/for-sale?city=New+York&state=NY&digits=77&where=ends&org=x", nil); got != 200 || last.path != "/internal/v1/numbers/for-sale?city=New+York&digits=77&state=NY&where=ends" {
		t.Errorf("for sale in a city: %d %s", got, last.path)
	}
	if got, _ := e.call(admin, "", "GET", "/api/v1/platform/agencies/x/phone-numbers", nil); got != 400 {
		t.Errorf("not an id: %d", got)
	}
	status = http.StatusConflict
	if got, out := e.call(admin, "", "POST", base, body); got != 409 || out["error"].(map[string]any)["message"] != "Said by the phone service" {
		t.Errorf("a refusal is passed on: %d %v", got, out)
	}
	status = http.StatusUnauthorized
	if got, _ := e.call(admin, "", "GET", base, nil); got != 503 {
		t.Errorf("a wrong secret: %d", got)
	}
	dialer.Close()
	if got, _ := e.call(admin, "", "GET", base, nil); got != 503 {
		t.Errorf("a phone service that is down: %d", got)
	}
}
