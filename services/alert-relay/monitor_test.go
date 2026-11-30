package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type monitorWorld struct {
	s     *server
	mu    sync.Mutex
	asked []string // the queries sent on
	fail  string   // a part of a query that is refused
}

func newMonitorWorld(t *testing.T) *monitorWorld {
	m := &monitorWorld{}
	store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("query")
		m.mu.Lock()
		m.asked = append(m.asked, q)
		fail := m.fail
		m.mu.Unlock()
		if fail != "" && strings.Contains(q, fail) {
			w.WriteHeader(422)
			return
		}
		switch {
		case strings.HasPrefix(r.URL.Path, "/loki") && !strings.Contains(q, "count_over_time") && !strings.Contains(q, "topk"):
			_, _ = w.Write([]byte(`{"data":{"result":[{"stream":{"container":"auth"},"values":[["1800000000000000000","older\u0007 line"],["1800000060000000000","newer line"]]}]}}`))
		case strings.HasSuffix(r.URL.Path, "query_range"):
			_, _ = w.Write([]byte(`{"status":"success","data":{"result":[{"metric":{"__name__":"x","name":"a"},"values":[[1799996460,"1.234567"],[1800000000,"NaN"],[1,"9"]]}]}}`))
		default:
			_, _ = w.Write([]byte(`{"status":"success","data":{"result":[{"metric":{"name":"a"},"value":[1800000000,"7"]}]}}`))
		}
	}))
	t.Cleanup(store.Close)
	m.s = &server{cfg: config{prometheus: store.URL, loki: store.URL, monitorToken: "a-token", order: []string{"owner"}, targets: map[string]string{"owner": store.URL}}, http: store.Client(), now: func() time.Time { return time.Unix(1_800_000_010, 0) }, started: time.Unix(1_799_999_000, 0)}
	return m
}

func (m *monitorWorld) get(path, token string) (int, string) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	m.s.handler().ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestMonitoringNeedsItsToken(t *testing.T) {
	m := newMonitorWorld(t)
	for _, path := range []string{"/monitor/server", "/monitor/logs?range=1h", "/monitor/alerts"} {
		if code, _ := m.get(path, ""); code != 401 {
			t.Errorf("%s without a token: %d", path, code)
		}
		if code, _ := m.get(path, "another"); code != 401 {
			t.Errorf("%s with another token: %d", path, code)
		}
	}
	m.s.cfg.monitorToken = ""
	if code, _ := m.get("/monitor/server", ""); code != 401 {
		t.Errorf("open when no token is set: %d", code)
	}
	if len(m.asked) != 0 {
		t.Errorf("asked anyway: %v", m.asked)
	}
}

func TestMonitoringPages(t *testing.T) {
	m := newMonitorWorld(t)
	for page, charts := range pages {
		code, body := m.get("/monitor/"+page+"?range=1h", "a-token")
		var a pageAnswer
		if err := json.Unmarshal([]byte(body), &a); err != nil || code != 200 || len(a.Charts) != len(charts) || len(a.Failed) != 0 || a.Points != 60 || a.Step != 60 {
			t.Fatalf("%s: %d %v %s", page, code, err, body)
		}
		for _, c := range charts {
			want := 60
			if c.now {
				want = 1
			}
			if got := a.Charts[c.id]; len(got) != 1 || len(got[0].Values) != want || got[0].Labels["__name__"] != "" {
				t.Errorf("%s %s: %+v", page, c.id, got)
			}
		}
	}
	for _, q := range m.asked {
		if strings.Contains(q, "$") {
			t.Errorf("a part was left out of %s", q)
		}
	}
	// A point lands at its own step, to five figures; NaN is no value; one from another time is left out.
	_, body := m.get("/monitor/containers?range=1h", "a-token")
	var a pageAnswer
	_ = json.Unmarshal([]byte(body), &a)
	v := a.Charts["cpu"][0].Values
	if v[0] == nil || *v[0] != 1.2346 || v[59] != nil || a.Start != 1_799_996_460 {
		t.Errorf("points: start %d first %v last %v", a.Start, v[0], v[59])
	}
	// Asked again within 15 seconds: answered from the copy.
	before := len(m.asked)
	m.get("/monitor/containers?range=1h", "a-token")
	if len(m.asked) != before {
		t.Error("asked again at once")
	}
	for _, path := range []string{"/monitor/passwords", "/monitor/server?range=1y", "/monitor/traffic?range=7d", "/monitor/server?range=5m"} {
		if code, _ := m.get(path, "a-token"); code != 400 {
			t.Errorf("%s: %d", path, code)
		}
	}
}

// One chart that cannot be read is named, and the page is not kept; when none can, that is an error, never an empty page.
func TestMonitoringThatCannotBeRead(t *testing.T) {
	m := newMonitorWorld(t)
	m.fail = "node_load5"
	code, body := m.get("/monitor/server", "a-token")
	var a pageAnswer
	_ = json.Unmarshal([]byte(body), &a)
	if code != 200 || len(a.Failed) != 1 || a.Failed[0] != "load5" {
		t.Errorf("%d %v", code, a.Failed)
	}
	m.fail = ""
	if _, body = m.get("/monitor/server", "a-token"); strings.Contains(body, `"load5"],`) || !strings.Contains(body, `"failed":[]`) {
		t.Error("the failure was kept")
	}
	m.fail = "("
	if code, _ := m.get("/monitor/containers", "a-token"); code != 502 {
		t.Errorf("nothing could be read: %d", code)
	}
}

func TestMonitoringLogs(t *testing.T) {
	m := newMonitorWorld(t)
	code, body := m.get("/monitor/logs?range=1h&find=a%22%7D+%7C%3D+%60x", "a-token")
	var a struct{ Lines []logLine }
	_ = json.Unmarshal([]byte(body), &a)
	if code != 200 || len(a.Lines) != 2 || a.Lines[0].Text != "newer line" || a.Lines[1].Text != "older  line" || a.Lines[0].Container != "auth" {
		t.Fatalf("%d %s", code, body)
	}
	if q := m.asked[0]; q != `{container=~".+"} |~ "\\[(REJECTED|ERROR|WARN)\\]" |= "a\"} |= `+"`"+`x"` {
		t.Errorf("what was looked for got out of its string: %s", q)
	}
	m.get("/monitor/logs?range=24h&kind=all", "a-token")
	if m.asked[1] != `{container=~".+"}` {
		t.Errorf("every line: %s", m.asked[1])
	}
	for _, path := range []string{"/monitor/logs", "/monitor/logs?range=30d", "/monitor/logs?range=1h&find=" + strings.Repeat("a", 201)} {
		if code, _ := m.get(path, "a-token"); code != 400 {
			t.Errorf("%s: %d", path, code)
		}
	}
}

func TestMonitoringAlerts(t *testing.T) {
	m := newMonitorWorld(t)
	m.s.cfg.token = "relay"
	send := func(status string) {
		req := httptest.NewRequest("POST", "/alerts?level=urgent", strings.NewReader(`{"alerts":[{"status":"`+status+`","labels":{"alertname":"Disk"},"annotations":{"summary":"The disk is full"}}]}`))
		req.Header.Set("Authorization", "Bearer relay")
		m.s.handler().ServeHTTP(httptest.NewRecorder(), req)
	}
	send("firing")
	send("resolved")
	code, body := m.get("/monitor/alerts", "a-token")
	var a struct {
		Alerts []keptAlert
		Since  int64
		OnCall string `json:"on_call"`
	}
	_ = json.Unmarshal([]byte(body), &a)
	if code != 200 || len(a.Alerts) != 2 || a.Alerts[0].Firing || !a.Alerts[1].Firing || a.Alerts[1].Text != "The disk is full" || !a.Alerts[1].Urgent || a.Since != 1_799_999_000 || a.OnCall != "owner" {
		t.Errorf("%d %s", code, body)
	}
	for range 250 {
		send("firing")
	}
	if len(m.s.monitoring.alert.list) != 200 {
		t.Errorf("%d kept", len(m.s.monitoring.alert.list))
	}
}
