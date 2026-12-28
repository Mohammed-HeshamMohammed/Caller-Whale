package telnyx

// What calls and texts really cost (D435). A minute has no one price: a call to Egypt costs many times one to Texas, and recording,
// voicemail detection and the browser's side are charged beside it. So the prices are not worked out here: every hour the carrier's own
// records are read (GET /v2/detail_records) and added up by day and agency in carrier_costs. crm-core asks for the months with the
// secret the two share (GET /internal/v1/phone-costs) and passes them on to the staff dashboard, as it does the AI's cost.

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	costsEvery    = time.Hour
	costDaysAgain = 3    // days read again on every pass
	costDaysMost  = 31   // read on the first pass, and the most after a long stop
	costPagesMost = 4000 // of 50 records, for one kind and range
)

// costRecords are the kinds of record that cover what this service uses. Without a needed one the pass is given up and what was read
// before stays: a total that lacks the calls themselves would look like a real one. The others may be unknown to the account.
var costRecords = []struct {
	kind   string
	needed bool
}{
	{"sip-trunking", true}, {"call-control", true}, {"webrtc", true}, {"messaging", true},
	{"amd", false}, {"recording", false}, {"media-streaming", false}, {"tts", false},
}

// costRecord is what is read from one record. The kinds name the same things differently.
type costRecord struct {
	at       time.Time
	micros   float64
	session  string
	numbers  []string
	currency string
}

func firstText(m map[string]any, keys ...string) string {
	for _, k := range keys {
		switch v := m[k].(type) {
		case string:
			if v != "" {
				return v
			}
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
	}
	return ""
}

func readCostRecord(m map[string]any) (costRecord, error) {
	r := costRecord{session: firstText(m, "call_session_id", "telnyx_session_id", "session_id"), currency: firstText(m, "currency")}
	for _, k := range []string{"cost", "carrier_fee"} { // a text's carrier fee is passed on beside its cost
		text := firstText(m, k)
		if text == "" {
			continue
		}
		n, err := strconv.ParseFloat(text, 64)
		if err != nil || n < 0 || math.IsInf(n, 0) || math.IsNaN(n) {
			return r, fmt.Errorf("%s is not an amount", k)
		}
		r.micros += n * 1e6
	}
	for _, k := range []string{"cli", "cld", "from", "to", "caller_number", "destination_number"} {
		if n := e164(firstText(m, k)); n != "" {
			r.numbers = append(r.numbers, n)
		}
	}
	when := firstText(m, "started_at", "created_at", "invoked_at", "sent_at", "finished_at", "completed_at")
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999"} {
		if t, err := time.Parse(layout, when); err == nil {
			r.at = t.UTC()
			return r, nil
		}
	}
	return r, errors.New("it has no time")
}

// detailRecords gives every record of a kind in one of the carrier's date ranges (today, last_3_days).
func (t *telnyx) detailRecords(ctx context.Context, kind, dates string, each func(map[string]any)) error {
	for page := 1; page <= costPagesMost; page++ {
		var out struct {
			Data []map[string]any `json:"data"`
			Meta struct {
				TotalPages int `json:"total_pages"`
			} `json:"meta"`
		}
		q := url.Values{"filter[record_type]": {kind}, "filter[date_range]": {dates}, "page[number]": {strconv.Itoa(page)}, "page[size]": {"50"}}
		if err := t.do(ctx, http.MethodGet, "/detail_records?"+q.Encode(), nil, "", &out); err != nil {
			return err
		}
		for _, m := range out.Data {
			each(m)
		}
		if len(out.Data) == 0 || page >= out.Meta.TotalPages {
			return nil
		}
	}
	return fmt.Errorf("more than %d pages of %s records for %s", costPagesMost, kind, dates)
}

type costKey struct {
	day     string
	org     string
	product string
}

// readCosts reads the days since the last reading (three at least) and writes them again, in one transaction.
func (s *server) readCosts(ctx context.Context) error {
	today := s.now().UTC().Truncate(24 * time.Hour)
	var last *time.Time
	if err := s.st.db.QueryRow(ctx, `SELECT max(day) FROM carrier_costs`).Scan(&last); err != nil {
		return err
	}
	days := costDaysMost
	if last != nil {
		days = min(max(int(today.Sub(*last).Hours()/24)+2, costDaysAgain), costDaysMost)
	}
	// The carrier's "last N days" may or may not hold today, and its first day may be cut short: today is asked for on its own, and
	// from the other range only the whole days before it are taken.
	first := today.AddDate(0, 0, 1-days)
	type found struct {
		product string
		costRecord
	}
	var all []found
	unread, otherMoney := 0, 0
	for _, c := range costRecords {
		for _, dates := range []string{fmt.Sprintf("last_%d_days", days), "today"} {
			err := s.carrier.detailRecords(ctx, c.kind, dates, func(m map[string]any) {
				r, err := readCostRecord(m)
				if err != nil {
					unread++
					return
				}
				if r.at.Before(today) != (dates != "today") || r.at.Before(first) || r.micros == 0 {
					return
				}
				if r.currency != "" && r.currency != "USD" {
					otherMoney++
					return
				}
				all = append(all, found{c.kind, r})
			})
			var no *refusal
			if errors.As(err, &no) && (no.status == http.StatusBadRequest || no.status == http.StatusNotFound) && !c.needed {
				log.Printf("WARN phone costs: %s is not counted: %v", c.kind, err)
				break
			}
			if err != nil {
				return fmt.Errorf("%s: %w", c.kind, err)
			}
		}
	}
	if unread > 0 || otherMoney > 0 {
		log.Printf("WARN phone costs: %d records without a time or an amount and %d not in US dollars are not counted", unread, otherMoney)
	}

	var sessions, numbers []string
	for _, r := range all {
		if r.session != "" {
			sessions = append(sessions, r.session)
		}
		numbers = append(numbers, r.numbers...)
	}
	bySession, err := s.orgsBy(ctx, `SELECT DISTINCT call_session_id, org_id::text FROM calls WHERE call_session_id = ANY ($1)`, sessions)
	if err != nil {
		return err
	}
	byNumber, err := s.orgsBy(ctx, `SELECT phone_number, org_id::text FROM numbers WHERE phone_number = ANY ($1)`, numbers)
	if err != nil {
		return err
	}
	sums := map[costKey]float64{}
	for _, r := range all {
		org := bySession[r.session]
		for _, n := range r.numbers {
			if org == "" {
				org = byNumber[n]
			}
		}
		if org == "" {
			org = nilTeam // the nil id: no agency
		}
		sums[costKey{r.at.Format(time.DateOnly), org, r.product}] += r.micros
	}
	return pgx.BeginFunc(ctx, s.st.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM carrier_costs WHERE day >= $1::date`, first.Format(time.DateOnly)); err != nil {
			return err
		}
		for k, micros := range sums {
			if _, err := tx.Exec(ctx, `INSERT INTO carrier_costs (day, org_id, product, cost_micros, read_at) VALUES ($1::date, $2, $3, $4, $5)`,
				k.day, k.org, k.product, int64(math.Round(micros)), s.now()); err != nil {
				return err
			}
		}
		return nil
	})
}

// orgsBy reads which agency each of these sessions or numbers is.
func (s *server) orgsBy(ctx context.Context, sql string, keys []string) (map[string]string, error) {
	out := map[string]string{}
	rows, err := s.st.db.Query(ctx, sql, keys)
	if err != nil {
		return nil, err
	}
	var key, org string
	_, err = pgx.ForEachRow(rows, []any{&key, &org}, func() error { out[key] = org; return nil })
	return out, err
}

// readCostsPeriodically reads them a minute after the start and then every hour. The simulator charges nothing.
func (s *server) readCostsPeriodically(ctx context.Context) {
	if s.cfg.simulate {
		return
	}
	next := time.NewTimer(time.Minute)
	defer next.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-next.C:
			s.onlyOne(ctx, "phone_costs", func(ctx context.Context) {
				ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
				defer cancel()
				if err := s.readCosts(ctx); err != nil && ctx.Err() != context.Canceled {
					log.Printf("WARN phone costs, tried again in an hour: %v", err)
				}
			})
			next.Reset(costsEvery)
		}
	}
}

// phoneCosts answers GET /internal/v1/phone-costs, for crm-core only: what the carrier charged each agency by month, the last twelve
// months, and the phone numbers each holds with the month it got them.
func (s *server) phoneCosts(w http.ResponseWriter, r *http.Request) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.cfg.crmToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.crmToken)) != 1 {
		writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the CRM may ask this."})
		return
	}
	type cost struct {
		OrgID      string `json:"org_id"`
		Month      string `json:"month"`
		CostMicros int64  `json:"cost_micros"`
	}
	type held struct {
		OrgID string `json:"org_id"`
		Since string `json:"since"`
		Count int64  `json:"count"`
	}
	now := s.now().UTC()
	since := time.Date(now.Year(), now.Month()-11, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	rows, _ := s.st.db.Query(r.Context(), `SELECT org_id::text, to_char(day, 'YYYY-MM'), sum(cost_micros)::bigint FROM carrier_costs
		WHERE day >= $1::date GROUP BY 1, 2 ORDER BY 2, 1`, since)
	costs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[cost])
	if err != nil {
		writeError(w, err)
		return
	}
	rows, _ = s.st.db.Query(r.Context(), `SELECT org_id::text, to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM'), count(*) FROM numbers GROUP BY 1, 2 ORDER BY 2, 1`)
	numbers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[held])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"currency": "USD", "costs": costs, "numbers": numbers})
}
