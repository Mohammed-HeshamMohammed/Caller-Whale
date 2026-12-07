package crm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// CRM-48: what the AI really costs each agency. Each answer the assistant gives for an agency adds its tokens and charge to that
// agency's month, from the in-app assistant and from the dialer's call summaries; only the sign-in service reads them, across agencies.
func TestTheAICostIsCountedByAgency(t *testing.T) {
	e := newEnv(t)
	e.seed()
	assistant := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"text": "Choose Log call, then Callback.", "usage": map[string]any{"prompt_tokens": 1000, "completion_tokens": 50, "cost_micros": 400}})
	}))
	defer assistant.Close()
	e.s.cfg.assistantURL, e.s.cfg.assistantToken = assistant.URL, strings.Repeat("a", 40)
	for range 2 {
		if status, out := e.call(alice, orgA, "POST", "/api/v1/assistant/ask", map[string]any{"question": "How do I log a callback?"}); status != 200 {
			t.Fatalf("ask: %d %v", status, out)
		}
	}
	dialer, data := "dialer-token-with-32-or-more-characters!!", "agency-data-token-with-32-or-more-characters"
	e.s.cfg.dialerToken, e.s.cfg.agencyDataToken = dialer, data
	door := httptest.NewServer(e.s.handler())
	defer door.Close()
	send := func(method, path, token string, body any) (int, map[string]any) {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, door.URL+path, bytes.NewReader(raw))
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	// A call summary, from the dialer.
	if status, out := send("POST", "/internal/v1/dialer/ai-cost", dialer, map[string]any{"org_id": orgA, "user_id": alice,
		"payload": map[string]any{"prompt_tokens": 3000, "completion_tokens": 120, "cost_micros": 1100}}); status != 200 {
		t.Fatalf("the dialer's report: %d %v", status, out)
	}
	if status, _ := send("GET", "/internal/v1/ai-costs", dialer, nil); status != http.StatusUnauthorized {
		t.Fatalf("the dialer read every agency's costs: %d", status)
	}
	status, out := send("GET", "/internal/v1/ai-costs", data, nil)
	if status != 200 || out["currency"] != "USD" {
		t.Fatalf("the costs: %d %v", status, out)
	}
	list, _ := out["costs"].([]any)
	if len(list) != 1 {
		t.Fatalf("one agency, one month: %v", list)
	}
	row := list[0].(map[string]any)
	want := map[string]any{"org_id": orgA, "month": time.Now().UTC().Format("2006-01"), "uses": 3.0, "prompt_tokens": 5000.0, "completion_tokens": 220.0, "cost_micros": 1900.0}
	for k, v := range want {
		if row[k] != v {
			t.Errorf("%s: %v, want %v", k, row[k], v)
		}
	}
}
