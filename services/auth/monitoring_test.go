package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Only those who manage see the monitoring, only its pages, and only what they asked for is passed on; a search in the logs is kept.
func TestMonitoringScreens(t *testing.T) {
	w, _, token := staffWorld(t, map[string]string{"owner@example.com": "owner", "admin@example.com": "system_admin", "support@example.com": "support", "viewer@example.com": "viewer"})
	asked := ""
	relay := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		switch {
		case r.Header.Get("Authorization") != "Bearer monitor":
			rw.WriteHeader(401)
		case strings.Contains(asked, "1y"):
			rw.WriteHeader(400)
		default:
			_, _ = rw.Write([]byte(`{"page":"server","lines":[]}`))
		}
	}))
	defer relay.Close()
	w.s.cfg.statusSource = relay.URL
	get := func(who, path string) answer { return w.call("GET", "/v1/admin/monitoring/"+path, nil, token[who]) }
	if a := get("owner@example.com", "server"); a.status != 503 || a.str("code") != "monitoring_off" || asked != "" {
		t.Errorf("without its token: %d %v", a.status, a.body)
	}
	w.s.cfg.monitorToken = "monitor"
	for _, who := range []string{"support@example.com", "viewer@example.com"} {
		if a := get(who, "server"); a.status != 403 {
			t.Errorf("%s looks: %d", who, a.status)
		}
	}
	if a := get("", "server"); a.status != 401 {
		t.Errorf("a stranger looks: %d", a.status)
	}
	if a := get("owner@example.com", "passwords"); a.status != 404 || asked != "" {
		t.Errorf("another page: %d, asked %q", a.status, asked)
	}
	if a := get("admin@example.com", "server?range=6h&query=secret"); a.status != 200 || a.body["page"] != "server" || asked != "/monitor/server?range=6h" {
		t.Errorf("%d %v, asked %q", a.status, a.body, asked)
	}
	if a := get("owner@example.com", "server?range=1y"); a.status != 400 {
		t.Errorf("a range that is not offered: %d", a.status)
	}
	if a := get("owner@example.com", "logs?range=1h&find=dana%40example.com"); a.status != 200 || asked != "/monitor/logs?find=dana%40example.com&range=1h" {
		t.Errorf("%d, asked %q", a.status, asked)
	}
	get("owner@example.com", "logs?range=1h")
	if n := w.count("SELECT count(*) FROM access_log WHERE action = 'staff.logs_searched' AND detail->>'what' = 'dana@example.com'"); n != 1 {
		t.Errorf("%d searches kept", n)
	}
	w.s.cfg.monitorToken = "another"
	if a := get("owner@example.com", "server"); a.status != 503 {
		t.Errorf("refused by the relay: %d", a.status)
	}
}
