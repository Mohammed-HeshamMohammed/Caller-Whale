package main

// The dashboard's monitoring screens: who may look is decided here, and the numbers are read from the monitoring resource's alert-relay
// (STATUS_SOURCE_URL, AUTH_MONITOR_TOKEN), which alone reaches Prometheus and Loki. Nothing of it has a public address.

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

var monitoringPages = []string{"server", "containers", "services", "traffic", "logs", "alerts"}

// monitoringPage is GET /v1/admin/monitoring/{page}?range=&kind=&find= for those who manage, with the second step passed. A search in the
// logs is kept in the access history, since log lines can name people.
func (s *server) monitoringPage(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	page := r.PathValue("page")
	if !slices.Contains(monitoringPages, page) {
		return newError(http.StatusNotFound, "not_found", "No such monitoring page.")
	}
	if s.cfg.monitorToken == "" || s.cfg.statusSource == "" {
		return newError(http.StatusServiceUnavailable, "monitoring_off", "The monitoring screens are not switched on yet: set AUTH_MONITOR_TOKEN here and the same value as MONITOR_TOKEN on the monitoring resource.")
	}
	q := url.Values{}
	for _, name := range []string{"range", "kind", "find"} {
		if v := strings.TrimSpace(r.URL.Query().Get(name)); v != "" {
			if utf8.RuneCountInString(v) > 200 {
				return bad("Look for up to 200 characters.")
			}
			q.Set(name, v)
		}
	}
	unavailable := newError(http.StatusServiceUnavailable, "monitoring_unavailable", "The monitoring data could not be read. Try again in a moment.")
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, s.cfg.statusSource+"/monitor/"+page+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.monitorToken)
	res, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		log.Printf("WARN monitoring: %v", err)
		return unavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest:
		return bad("Choose one of the times offered.")
	default:
		log.Printf("WARN monitoring %s: the relay answered %d", page, res.StatusCode)
		return unavailable
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return unavailable
	}
	if page == "logs" && q.Get("find") != "" {
		s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.logs_searched", map[string]any{"what": q.Get("find")})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
	return nil
}
