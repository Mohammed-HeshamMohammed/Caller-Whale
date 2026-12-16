package crm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Only Caller Whale's owner picks how every agency's captions are heard; other staff see it, agencies do not, and the dialer reads it
// with its own token. Nothing picked is automatic.
func TestTheOwnerPicksTheCaptionsLevel(t *testing.T) {
	e := newEnv(t)
	const path = "/api/v1/platform/captions"
	who := map[string]string{}
	for _, role := range []string{"owner", "cofounder", "system_admin", "support", "viewer"} {
		who[role] = newID(t)
		e.rules.people_[who[role]] = peopleReply{UserID: who[role], PlatformRole: role}
	}
	dialer := func(token string) (int, string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/internal/v1/dialer/captions-level", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		e.s.dialerCaptionsLevel(rec, r)
		return rec.Code, rec.Body.String()
	}
	e.s.cfg.dialerToken = "the-dialers-own-token"
	if status, out := e.call(who["owner"], "", "GET", path, nil); status != 200 || out["level"] != "" || out["can_change"] != true {
		t.Fatalf("to begin with: %d %v", status, out)
	}
	if status, out := e.call(who["support"], "", "GET", path, nil); status != 200 || out["can_change"] != false {
		t.Fatalf("support looks: %d %v", status, out)
	}
	for _, role := range []string{"cofounder", "system_admin", "support", "viewer"} {
		if status, out := e.call(who[role], "", "PUT", path, map[string]any{"level": "best"}); status != 403 {
			t.Errorf("%s picked: %d %v", role, status, out)
		}
	}
	for _, method := range []string{"GET", "PUT"} {
		if status, _ := e.call(alice, orgA, method, path, map[string]any{"level": "best"}); status != 403 {
			t.Errorf("an agency's owner, %s: %d", method, status)
		}
	}
	for _, body := range []map[string]any{{}, {"level": "perfect"}} {
		if status, _ := e.call(who["owner"], "", "PUT", path, body); status != 400 {
			t.Errorf("%v: %d", body, status)
		}
	}
	for _, level := range []string{"light", "fast", "best", ""} {
		if status, out := e.call(who["owner"], "", "PUT", path, map[string]any{"level": level}); status != 200 || out["level"] != level || out["changed_at"] == nil {
			t.Fatalf("picking %q: %d %v", level, status, out)
		}
		if status, got := dialer("the-dialers-own-token"); status != 200 || got != `{"level":"`+level+`"}`+"\n" {
			t.Fatalf("the dialer after %q: %d %s", level, status, got)
		}
	}
	if status, _ := dialer("another-token"); status != 401 {
		t.Fatalf("another token: %d", status)
	}
}
