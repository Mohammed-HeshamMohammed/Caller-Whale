package crm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The settings check gives crm-core's own list and the lists of the services only it reaches; one that does not answer is named
// with why. Only the sign-in service may ask, and no value is ever in the answer.
func TestTheSettingsCheckGathersThePrivateServices(t *testing.T) {
	assistant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer assistant-token" || r.URL.Path != "/v1/settings-check" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"service":"assistant","settings":[{"names":["OPENROUTER_API_KEY"],"set":false,"without":"No AI answers."}]}`))
	}))
	t.Cleanup(assistant.Close)
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) }))
	t.Cleanup(gone.Close)
	s := &server{cfg: config{agencyDataToken: strings.Repeat("a", 32), assistantURL: assistant.URL, assistantToken: "assistant-token",
		dialerURL: gone.URL, dialerToken: "dialer-token", googleClientID: "client-secret-value"}}
	ask := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/internal/v1/settings-check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.settingsCheck(rec, req)
		return rec
	}
	if rec := ask("dialer-token"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another caller: %d", rec.Code)
	}
	rec := ask(strings.Repeat("a", 32))
	var got struct {
		Services []serviceSettings `json:"services"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
		t.Fatalf("the check: %d %s", rec.Code, rec.Body.String())
	}
	by := map[string]serviceSettings{}
	for _, one := range got.Services {
		by[one.Service] = one
	}
	if len(by["crm-core"].Settings) == 0 || len(by["assistant"].Settings) != 1 || by["assistant"].Settings[0].Set {
		t.Errorf("crm-core's and the assistant's lists: %v", got.Services)
	}
	if !strings.Contains(by["dialer"].Error, "404") {
		t.Errorf("a service that does not answer is named with why: %v", by["dialer"])
	}
	if _, asked := by["learning"]; asked {
		t.Error("learning has no address here, so it is not asked (crm-core's own list says so)")
	}
	// The services are asked at once: three that each take a while answer in the time of one, so the sign-in service's 8 seconds
	// are not used up by a few slow ones (CRM-48).
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(600 * time.Millisecond)
		_, _ = w.Write([]byte(`{"settings":[]}`))
	}))
	t.Cleanup(slow.Close)
	s.cfg.assistantURL, s.cfg.learningURL, s.cfg.learningToken, s.cfg.dialerURL = slow.URL, slow.URL, "learning-token", slow.URL
	started := time.Now()
	slowRec := ask(strings.Repeat("a", 32))
	if took := time.Since(started); took > 1500*time.Millisecond {
		t.Errorf("three slow services were asked one after another: %v", took)
	}
	var slowGot struct {
		Services []serviceSettings `json:"services"`
	}
	if slowRec.Code != http.StatusOK || json.Unmarshal(slowRec.Body.Bytes(), &slowGot) != nil {
		t.Fatalf("three slow services: %d %s", slowRec.Code, slowRec.Body.String())
	}
	names := []string{}
	for _, one := range slowGot.Services {
		names = append(names, one.Service)
	}
	if strings.Join(names, ",") != "crm-core,assistant,learning,dialer" {
		t.Errorf("each service once, in order: %v", names)
	}
	for _, body := range []string{rec.Body.String(), slowRec.Body.String()} {
		if strings.Contains(body, "client-secret-value") || strings.Contains(body, "assistant-token") || strings.Contains(body, "learning-token") {
			t.Errorf("a value was given away: %s", body)
		}
	}
	if strings.Contains(rec.Body.String(), "client-secret-value") || strings.Contains(rec.Body.String(), "assistant-token") {
		t.Errorf("a value was given away: %s", rec.Body.String())
	}
}
