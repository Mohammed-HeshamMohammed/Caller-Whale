package telnyx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeRecords stands in for Telnyx's GET /v2/detail_records: records by kind and range, two to a page.
type fakeRecords struct {
	t       *testing.T
	records map[string][]map[string]any // "sip-trunking today"
	refuse  map[string]int              // kind: the status it answers
	ranges  map[string]bool
}

func (f *fakeRecords) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind, dates := q.Get("filter[record_type]"), q.Get("filter[date_range]")
	f.ranges[dates] = true
	if r.URL.Path != "/detail_records" || r.Header.Get("Authorization") != "Bearer real-key" || q.Get("page[size]") != "50" {
		f.t.Errorf("asked %s", r.URL)
	}
	if status := f.refuse[kind]; status != 0 {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"errors":[{"code":"10011","title":"Bad Request","detail":"No matching record type was found"}]}`))
		return
	}
	if strings.HasPrefix(dates, "last_") {
		dates = "before"
	}
	all := f.records[kind+" "+dates]
	page := 1
	_, _ = fmt.Sscan(q.Get("page[number]"), &page)
	from := min((page-1)*2, len(all))
	_ = json.NewEncoder(w).Encode(map[string]any{"data": all[from:min(from+2, len(all))], "meta": map[string]any{"total_pages": (len(all) + 1) / 2, "page_number": page}})
}

// What Telnyx charged is added up by day and agency: a call by its session, a text by our number, and what names neither under no
// agency. A second reading changes nothing, a day read again takes the new amounts, and a reading without the calls keeps the old ones.
func TestWhatCallsAndTextsReallyCost(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	today := e.now().UTC().Truncate(24 * time.Hour)
	at := func(days int, clock string) string {
		return today.AddDate(0, 0, days).Format(time.DateOnly) + "T" + clock
	}
	if _, err := e.s.st.db.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, call_session_id) VALUES ($1, $2, $3, 'outgoing', $4, '+201000000000', 'session-1')`,
		newUUID(), e.org, e.user, e.number); err != nil {
		t.Fatal(err)
	}
	fake := &fakeRecords{t: t, refuse: map[string]int{"recording": 400}, ranges: map[string]bool{}, records: map[string][]map[string]any{
		"sip-trunking before": {
			{"started_at": at(-1, "22:44:00Z"), "call_session_id": "session-1", "cost": "19.125", "currency": "USD"}, // 90 minutes to Egypt
			{"started_at": at(-1, "23:00:00Z"), "telnyx_session_id": "someone-elses", "cost": 0.005, "currency": "USD"},
			{"started_at": at(0, "09:00:00Z"), "call_session_id": "session-1", "cost": "7", "currency": "USD"}, // today's, which the range may hold too
			{"started_at": at(-40, "09:00:00Z"), "call_session_id": "session-1", "cost": "7", "currency": "USD"},
			{"started_at": at(-2, "09:00:00Z"), "call_session_id": "session-1", "cost": "3", "currency": "EUR"},
			{"call_session_id": "session-1", "cost": "3"}, // no time
		},
		"sip-trunking today":  {{"started_at": at(0, "09:00:00Z"), "call_session_id": "session-1", "cost": "0.5"}},
		"call-control before": {{"started_at": at(-1, "22:44:00Z"), "call_session_id": "session-1", "cost": "0.18"}},
		"webrtc before":       {{"started_at": at(-1, "22:44:00"), "telnyx_session_id": "session-1", "cost": 0.18, "currency": "USD"}},
		"messaging today":     {{"created_at": at(0, "10:00:00Z"), "cli": e.number, "cld": "+15125550199", "cost": "0.004", "carrier_fee": "0.0045", "currency": "USD"}},
	}}
	ts := httptest.NewServer(fake)
	defer ts.Close()
	real := e.s.carrier
	e.s.carrier = &telnyx{base: ts.URL, key: "real-key", http: http.DefaultClient}
	defer func() { e.s.carrier = real }()

	costs := func() map[string]int64 {
		out := map[string]int64{}
		rows, err := e.s.st.db.Query(ctx, `SELECT to_char(day, 'YYYY-MM-DD') || ' ' || org_id::text, sum(cost_micros)::bigint FROM carrier_costs GROUP BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var n int64
			if err := rows.Scan(&k, &n); err != nil {
				t.Fatal(err)
			}
			out[k] = n
		}
		return out
	}
	yesterday, now := at(-1, "")[:10], at(0, "")[:10]
	want := map[string]int64{yesterday + " " + e.org: 19_485_000, yesterday + " " + nilTeam: 5_000, now + " " + e.org: 508_500}
	for range 2 {
		if err := e.s.readCosts(ctx); err != nil {
			t.Fatal(err)
		}
		if got := costs(); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if !fake.ranges["last_31_days"] || !fake.ranges["last_3_days"] || !fake.ranges["today"] {
		t.Errorf("a first reading takes a month and the next a few days: %v", fake.ranges)
	}
	fake.records["sip-trunking today"][0]["cost"] = "0.75"
	if err := e.s.readCosts(ctx); err != nil || costs()[now+" "+e.org] != 758_500 {
		t.Errorf("a day read again: %v %v", costs(), err)
	}
	fake.refuse["sip-trunking"] = 400
	if err := e.s.readCosts(ctx); err == nil || costs()[now+" "+e.org] != 758_500 {
		t.Errorf("without the calls: %v %v", costs(), err)
	}

	ask := func(token string) (int, map[string]any) {
		req := httptest.NewRequest("GET", "/internal/v1/phone-costs", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		e.s.handler().ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	e.s.cfg.crmToken = "crm"
	if status, _ := ask("else"); status != http.StatusUnauthorized {
		t.Errorf("with another token: %d", status)
	}
	status, out := ask("crm")
	var mine, none float64
	for _, c := range out["costs"].([]any) {
		row := c.(map[string]any)
		if row["org_id"] == e.org {
			mine += row["cost_micros"].(float64)
		} else {
			none += row["cost_micros"].(float64)
		}
	}
	numbers := out["numbers"].([]any)
	if status != 200 || out["currency"] != "USD" || mine != 20_243_500 || none != 5_000 || len(numbers) != 1 || numbers[0].(map[string]any)["count"] != 1.0 || numbers[0].(map[string]any)["org_id"] != e.org {
		t.Errorf("%d %v", status, out)
	}
}
