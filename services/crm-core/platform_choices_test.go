package crm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Only Caller Whale's owner picks what every agency's calls run on; other staff see it, agencies do not, and the dialer reads it with
// its own token. Nothing picked is the usual one.
func TestTheOwnerPicksWhatCallsRunOn(t *testing.T) {
	e := newEnv(t)
	const path = "/api/v1/platform/choices"
	who := map[string]string{}
	for _, role := range []string{"owner", "cofounder", "system_admin", "support", "viewer"} {
		who[role] = newID(t)
		e.rules.people_[who[role]] = peopleReply{UserID: who[role], PlatformRole: role}
	}
	e.s.cfg.dialerToken = "the-dialers-own-token"
	dialer := func(token string) (int, map[string]string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/internal/v1/dialer/choices", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		e.s.dialerChoices(rec, r)
		got := map[string]string{}
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, got
	}
	value := func(out map[string]any, name string) any {
		return out["choices"].(map[string]any)[name].(map[string]any)["value"]
	}
	status, out := e.call(who["owner"], "", "GET", path, nil)
	if status != 200 || out["can_change"] != true || value(out, "captions") != "" || value(out, "voicemail") != "" {
		t.Fatalf("to begin with: %d %v", status, out)
	}
	if status, out := e.call(who["support"], "", "GET", path, nil); status != 200 || out["can_change"] != false {
		t.Fatalf("support looks: %d %v", status, out)
	}
	for _, role := range []string{"cofounder", "system_admin", "support", "viewer"} {
		if status, out := e.call(who[role], "", "PUT", path+"/voicemail", map[string]any{"value": "off"}); status != 403 {
			t.Errorf("%s picked: %d %v", role, status, out)
		}
	}
	if status, _ := e.call(alice, orgA, "GET", path, nil); status != 403 {
		t.Errorf("an agency's owner looks: %d", status)
	}
	if status, _ := e.call(alice, orgA, "PUT", path+"/voicemail", map[string]any{"value": "off"}); status != 403 {
		t.Errorf("an agency's owner picks: %d", status)
	}
	for _, body := range []map[string]any{{}, {"value": "asterisk"}, {"value": "best"}} { // best is a captions level, not a detector
		if status, _ := e.call(who["owner"], "", "PUT", path+"/voicemail", body); status != 400 {
			t.Errorf("%v: %d", body, status)
		}
	}
	if status, _ := e.call(who["owner"], "", "PUT", path+"/weather", map[string]any{"value": ""}); status != 404 {
		t.Errorf("an unknown choice: %d", status)
	}
	for name, values := range platformChoices {
		for _, v := range append(values[1:len(values):len(values)], "") {
			if status, out := e.call(who["owner"], "", "PUT", path+"/"+name, map[string]any{"value": v}); status != 200 || value(out, name) != v {
				t.Fatalf("picking %s %q: %d %v", name, v, status, out)
			}
			if status, got := dialer("the-dialers-own-token"); status != 200 || got[name] != v || len(got) != len(platformChoices) {
				t.Fatalf("the dialer after %s %q: %d %v", name, v, status, got)
			}
		}
	}
	if status, _ := dialer("another-token"); status != 401 {
		t.Fatalf("another token: %d", status)
	}
}
