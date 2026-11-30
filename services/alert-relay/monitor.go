package main

// GET /monitor/{page}: the numbers and logs the staff dashboard's monitoring screens show, read from Prometheus and Loki, which stay on
// the monitoring resource's private network. Only auth asks, with MONITOR_TOKEN, after it checked the person. The questions are the fixed
// ones below: nobody can send their own. The only text from outside is what to look for in the logs, sent as a plain string.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// A chart is one question. $step is the seconds between points, $win the same but at least five minutes (what rate() needs), $range the
// whole time shown.
type chart struct {
	id, query string
	loki      bool
	now       bool // one value for now instead of a line
}

// requestLog reads the fields out of a service's "HTTP request" line (shared/runtime-log).
const requestLog = `{container=~".+"} |= "HTTP request" | regexp ` + "`" + `\|\s*\[(?P<result>[A-Z]+)\]\s*\|\s*(?P<service>[^|]+?)\s*\|\s*HTTP request\s*\|\s*(?P<method>[A-Z]+)\s*\|\s*(?P<status>\d+)\s*\|\s*(?P<seconds>[0-9.]+) s\s*\|\s*(?P<path>\S*)` + "`"

const realNetworks = `device!~"lo|veth.*|docker.*|br-.*"`
const rootDisk = `mountpoint="/",fstype!="rootfs"`

var pages = map[string][]chart{
	"server": {
		{id: "cpu", query: `100 - (avg(rate(node_cpu_seconds_total{mode="idle"}[$win])) * 100)`},
		{id: "memory_used", query: `node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes`},
		{id: "memory_total", query: `node_memory_MemTotal_bytes`},
		{id: "swap", query: `(1 - node_memory_SwapFree_bytes / node_memory_SwapTotal_bytes) * 100`, now: true},
		{id: "disk_used", query: `node_filesystem_size_bytes{` + rootDisk + `} - node_filesystem_avail_bytes{` + rootDisk + `}`},
		{id: "disk_total", query: `node_filesystem_size_bytes{` + rootDisk + `}`},
		{id: "disk_read", query: `sum(rate(node_disk_read_bytes_total[$win]))`},
		{id: "disk_write", query: `sum(rate(node_disk_written_bytes_total[$win]))`},
		{id: "net_in", query: `sum(rate(node_network_receive_bytes_total{` + realNetworks + `}[$win]))`},
		{id: "net_out", query: `sum(rate(node_network_transmit_bytes_total{` + realNetworks + `}[$win]))`},
		{id: "load1", query: `node_load1`}, {id: "load5", query: `node_load5`}, {id: "load15", query: `node_load15`},
		{id: "uptime", query: `time() - node_boot_time_seconds`, now: true},
		{id: "cores", query: `count(count by (cpu) (node_cpu_seconds_total))`, now: true},
	},
	"containers": {
		{id: "cpu", query: `sum by (name) (rate(container_cpu_usage_seconds_total{name!=""}[$win])) * 100`},
		{id: "memory", query: `sum by (name) (container_memory_working_set_bytes{name!=""})`},
		{id: "net_in", query: `sum by (name) (rate(container_network_receive_bytes_total{name!=""}[5m]))`, now: true},
		{id: "net_out", query: `sum by (name) (rate(container_network_transmit_bytes_total{name!=""}[5m]))`, now: true},
		{id: "disk_read", query: `sum by (name) (rate(container_fs_reads_bytes_total{name!=""}[5m]))`, now: true},
		{id: "disk_write", query: `sum by (name) (rate(container_fs_writes_bytes_total{name!=""}[5m]))`, now: true},
		{id: "restarts", query: `sum by (name) (changes(container_start_time_seconds{name!=""}[1d]))`, now: true},
	},
	"services": {
		// The worst and the slowest within each step, so a short outage is not stepped over.
		{id: "up", query: `min_over_time(probe_success[${step}s])`},
		{id: "seconds", query: `max_over_time(probe_duration_seconds[${step}s])`},
		{id: "code", query: `probe_http_status_code`, now: true},
		{id: "up_now", query: `probe_success`, now: true},
		{id: "certificate_days", query: `(probe_ssl_earliest_cert_expiry{job="public"} - time()) / 86400`, now: true},
		{id: "collectors", query: `min by (job) (up)`, now: true},
	},
	"traffic": {
		{id: "requests", loki: true, query: `sum by (service, status) (count_over_time(` + requestLog + ` [${step}s]))`},
		{id: "slow", loki: true, now: true, query: `topk(15, avg_over_time(` + requestLog + ` | unwrap seconds [${range}s]) by (service, method, path))`},
	},
}

// The times a page can show and the seconds between points. The logs are read line by line for traffic, so it shows at most a day.
var ranges = map[string]struct{ span, step int64 }{"1h": {3600, 60}, "6h": {6 * 3600, 180}, "24h": {86_400, 720}, "7d": {7 * 86_400, 5040}, "30d": {30 * 86_400, 21_600}}

func rangeAllowed(page, name string) bool {
	if _, ok := ranges[name]; !ok {
		return false
	}
	return page != "traffic" || name == "1h" || name == "6h" || name == "24h"
}

// series is a line: its labels and a value at each step from the answer's start (null where there is none), or one value for now.
type series struct {
	Labels map[string]string `json:"labels"`
	Values []*float64        `json:"values"`
}

type pageAnswer struct {
	Page   string              `json:"page"`
	Start  int64               `json:"start"`
	Step   int64               `json:"step"`
	Points int                 `json:"points"`
	Charts map[string][]series `json:"charts"`
	Failed []string            `json:"failed"` // charts that could not be read: shown as such, never as empty
}

type monitorCache struct {
	mu    sync.Mutex
	kept  map[string]pageAnswer
	at    map[string]time.Time
	alert struct {
		mu   sync.Mutex
		list []keptAlert
	}
}

func (s *server) monitorAllowed(w http.ResponseWriter, r *http.Request) bool {
	given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.monitorToken == "" || subtle.ConstantTimeCompare([]byte(given), []byte(s.cfg.monitorToken)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	return true
}

func answerJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(body)
}

// monitor is GET /monitor/{page}?range=1h|6h|24h|7d|30d, from a copy at most 15 seconds old.
func (s *server) monitor(w http.ResponseWriter, r *http.Request) {
	if !s.monitorAllowed(w, r) {
		return
	}
	page, span := r.PathValue("page"), r.URL.Query().Get("range")
	if span == "" {
		span = "1h"
	}
	charts, ok := pages[page]
	if !ok || !rangeAllowed(page, span) {
		http.Error(w, "no such page or range", http.StatusBadRequest)
		return
	}
	key := page + " " + span
	s.monitoring.mu.Lock() // one page is read at a time: the screens are for a few people, and reading is heavy
	defer s.monitoring.mu.Unlock()
	if kept, ok := s.monitoring.kept[key]; ok && s.now().Sub(s.monitoring.at[key]) < 15*time.Second {
		answerJSON(w, kept)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	answer := s.readPage(ctx, page, charts, ranges[span].span, ranges[span].step)
	if len(answer.Failed) == len(charts) {
		http.Error(w, "the monitoring data could not be read", http.StatusBadGateway)
		return
	}
	if s.monitoring.kept == nil {
		s.monitoring.kept, s.monitoring.at = map[string]pageAnswer{}, map[string]time.Time{}
	}
	if len(answer.Failed) == 0 {
		s.monitoring.kept[key], s.monitoring.at[key] = answer, s.now()
	}
	answerJSON(w, answer)
}

func (s *server) readPage(ctx context.Context, page string, charts []chart, span, step int64) pageAnswer {
	end := s.now().Unix() / step * step // whole steps, so the same moments are asked for again
	start := end - span + step
	out := pageAnswer{Page: page, Start: start, Step: step, Points: int(span / step), Charts: map[string][]series{}, Failed: []string{}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	gate := make(chan struct{}, 5)
	for _, c := range charts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			gate <- struct{}{}
			defer func() { <-gate }()
			list, err := s.readChart(ctx, c, start, end, span, step)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				log.Printf("WARN monitoring %s %s: %v", page, c.id, err)
				out.Failed = append(out.Failed, c.id)
				return
			}
			out.Charts[c.id] = list
		}()
	}
	wg.Wait()
	slices.Sort(out.Failed)
	return out
}

func (s *server) readChart(ctx context.Context, c chart, start, end, span, step int64) ([]series, error) {
	n := func(v int64) string { return strconv.FormatInt(v, 10) }
	query := strings.NewReplacer("${step}", n(step), "$win", n(max(300, step))+"s", "${range}", n(span)).Replace(c.query)
	base, path := s.cfg.prometheus, "/api/v1/query"
	if c.loki {
		base, path = s.cfg.loki, "/loki/api/v1/query"
	}
	q := url.Values{"query": {query}}
	if c.now {
		q.Set("time", n(s.now().Unix()))
	} else {
		path += "_range"
		q.Set("start", n(start))
		q.Set("end", n(end))
		q.Set("step", n(step))
	}
	var body struct {
		Status string `json:"status"`
		Data   struct {
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  []any             `json:"value"`
				Values [][]any           `json:"values"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := s.getJSON(ctx, base+path+"?"+q.Encode(), &body); err != nil {
		return nil, err
	}
	if body.Status != "success" {
		return nil, fmt.Errorf("answered %q", body.Status)
	}
	out := []series{}
	for _, r := range body.Data.Result {
		one := series{Labels: r.Metric}
		if one.Labels == nil {
			one.Labels = map[string]string{}
		}
		delete(one.Labels, "__name__")
		if c.now {
			one.Values = []*float64{nil}
			if len(r.Value) == 2 {
				one.Values[0] = number(r.Value[1])
			}
		} else {
			one.Values = make([]*float64, span/step)
			for _, p := range r.Values {
				if len(p) != 2 {
					continue
				}
				if at, ok := p[0].(float64); ok {
					if i := (int64(at) - start) / step; i >= 0 && i < int64(len(one.Values)) {
						one.Values[i] = number(p[1])
					}
				}
			}
		}
		out = append(out, one)
	}
	return out, nil
}

// number is a value as Prometheus and Loki write it ("12.5"), to four figures; NaN and Inf are no value.
func number(v any) *float64 {
	text, _ := v.(string)
	f, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	f, _ = strconv.ParseFloat(strconv.FormatFloat(f, 'g', 5, 64), 64)
	return &f
}

func (s *server) getJSON(ctx context.Context, address string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	res, err := (&http.Client{Timeout: 25 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		text, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return fmt.Errorf("answered %d: %s", res.StatusCode, plain(string(text), 200))
	}
	return json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(into)
}

// ---- logs ----

const logLines = 300

type logLine struct {
	At        int64  `json:"at"` // milliseconds
	Container string `json:"container"`
	Text      string `json:"text"`
}

// monitorLogs is GET /monitor/logs?range=&kind=problems|all&find=: the newest lines, with the words looked for anywhere in them.
func (s *server) monitorLogs(w http.ResponseWriter, r *http.Request) {
	if !s.monitorAllowed(w, r) {
		return
	}
	q := r.URL.Query()
	span, ok := ranges[q.Get("range")]
	find := strings.TrimSpace(q.Get("find"))
	if !ok || span.span > 7*86_400 || utf8.RuneCountInString(find) > 200 || !utf8.ValidString(find) {
		http.Error(w, "range is 1h, 6h, 24h or 7d, and find is up to 200 characters", http.StatusBadRequest)
		return
	}
	query := `{container=~".+"}`
	if q.Get("kind") != "all" {
		query += ` |~ "\\[(REJECTED|ERROR|WARN)\\]"`
	}
	if find != "" {
		query += " |= " + strconv.Quote(find) // a plain string to LogQL, whatever is in it
	}
	now := s.now()
	ask := url.Values{"query": {query}, "start": {strconv.FormatInt(now.Unix()-span.span, 10)}, "end": {strconv.FormatInt(now.Unix()+1, 10)}, "limit": {strconv.Itoa(logLines)}, "direction": {"backward"}}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	var body struct {
		Data struct {
			Result []struct {
				Stream map[string]string `json:"stream"`
				Values [][2]string       `json:"values"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := s.getJSON(ctx, s.cfg.loki+"/loki/api/v1/query_range?"+ask.Encode(), &body); err != nil {
		log.Printf("WARN monitoring logs: %v", err)
		http.Error(w, "the logs could not be read", http.StatusBadGateway)
		return
	}
	lines := []logLine{}
	for _, stream := range body.Data.Result {
		for _, v := range stream.Values {
			ns, err := strconv.ParseInt(v[0], 10, 64)
			if err != nil {
				continue
			}
			lines = append(lines, logLine{At: ns / 1_000_000, Container: stream.Stream["container"], Text: plain(v[1], 1000)})
		}
	}
	slices.SortStableFunc(lines, func(a, b logLine) int { return int(b.At - a.At) })
	answerJSON(w, map[string]any{"lines": lines, "more": len(lines) >= logLines})
}

// ---- alerts ----

type keptAlert struct {
	At     int64  `json:"at"`
	Name   string `json:"name"`
	Text   string `json:"text"`
	Urgent bool   `json:"urgent"`
	Firing bool   `json:"firing"`
}

// keepAlert remembers an alert Grafana sent, in memory: the newest 200 since this program started.
func (s *server) keepAlert(a keptAlert) {
	s.monitoring.alert.mu.Lock()
	defer s.monitoring.alert.mu.Unlock()
	s.monitoring.alert.list = append(s.monitoring.alert.list, a)
	if n := len(s.monitoring.alert.list); n > 200 {
		s.monitoring.alert.list = slices.Clone(s.monitoring.alert.list[n-200:])
	}
}

// monitorAlerts is GET /monitor/alerts: who is on call and what was sent, newest first.
func (s *server) monitorAlerts(w http.ResponseWriter, r *http.Request) {
	if !s.monitorAllowed(w, r) {
		return
	}
	s.monitoring.alert.mu.Lock()
	list := slices.Clone(s.monitoring.alert.list)
	s.monitoring.alert.mu.Unlock()
	slices.Reverse(list)
	if list == nil {
		list = []keptAlert{}
	}
	answerJSON(w, map[string]any{"alerts": list, "since": s.started.Unix(), "on_call": s.cfg.onCall(s.now())})
}
