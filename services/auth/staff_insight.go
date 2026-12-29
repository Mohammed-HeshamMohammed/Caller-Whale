package main

// What the staff dashboard knows beyond single agencies: usage and money by agency and month, who is near their minutes, how revenue
// moves, shared devices, connected apps, terms, planned maintenance, access reviews, and the things that should report in.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ---- usage and money ----

type usageRow struct {
	OrgID  string `json:"org_id"`
	Month  string `json:"month"`
	Kind   string `json:"kind"`
	Amount int64  `json:"amount"`
}

type paymentRow struct {
	OrgID       string `json:"org_id"`
	At          string `json:"at"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	Status      string `json:"status"`
	Provider    string `json:"provider"`
	First       bool   `json:"first"`
}

type billingUsage struct {
	Usage    []usageRow   `json:"usage"`
	Payments []paymentRow `json:"payments"`
	PastDue  []struct {
		OrgID     string `json:"org_id"`
		Plan      string `json:"plan_key"`
		Status    string `json:"status"`
		PeriodEnd string `json:"period_end"`
	} `json:"past_due"`
}

// billingUsageFor reads a year of usage and payments from billing.
func (s *server) billingUsageFor(ctx context.Context) (*billingUsage, error) {
	if !s.billingConnected() {
		return nil, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.billingURL+"/v1/admin/usage", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.billingToken)
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("billing answered %d", res.StatusCode)
	}
	var out billingUsage
	return &out, json.NewDecoder(io.LimitReader(res.Body, 32<<20)).Decode(&out)
}

// aiCostsFor reads every agency's real AI cost by month from crm-core (CRM-48), in millionths of a US dollar. nil when crm-core is not
// set up here or does not answer; the page then says the AI is not counted.
func (s *server) aiCostsFor(ctx context.Context) []map[string]any {
	if s.cfg.crmURL == "" || s.cfg.crmAgencyDataToken == "" {
		return nil
	}
	var out struct {
		Costs []map[string]any `json:"costs"`
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := getJSON(ctx, s.cfg.crmURL+"/internal/v1/ai-costs", s.cfg.crmAgencyDataToken, &out); err != nil {
		log.Printf("WARN ai costs: %v", err)
		return nil
	}
	return nonNilSlice(out.Costs)
}

// goodPayment is a payment that was taken.
func goodPayment(status string) bool {
	return slices.Contains([]string{"completed", "paid", "billed"}, status)
}

// revenueMoves says, for each month, what came from new agencies, what more or less the others paid than the month before, and what was
// lost with those who paid nothing. One currency; the others are left out and counted.
type revenueMove struct {
	Month     string `json:"month"`
	New       int64  `json:"new_minor"`
	Grown     int64  `json:"grown_minor"`
	Shrunk    int64  `json:"shrunk_minor"`
	Lost      int64  `json:"lost_minor"`
	Total     int64  `json:"total_minor"`
	Agencies  int    `json:"agencies"`
	Returning int64  `json:"returning_minor"` // from agencies that paid before and stopped
}

func revenueMoves(payments []paymentRow, currency string, months []string) []revenueMove {
	paid := map[string]map[string]int64{} // month: agency: paid
	for _, p := range payments {
		if p.Currency == currency && goodPayment(p.Status) && p.OrgID != "" && len(p.At) >= 7 {
			m := p.At[:7]
			if paid[m] == nil {
				paid[m] = map[string]int64{}
			}
			paid[m][p.OrgID] += p.AmountMinor
		}
	}
	ever := map[string]bool{}
	out := []revenueMove{}
	for i, m := range months {
		move := revenueMove{Month: m, Agencies: len(paid[m])}
		var before map[string]int64
		if i > 0 {
			before = paid[months[i-1]]
		}
		for org, amount := range paid[m] {
			move.Total += amount
			was, had := before[org]
			switch {
			case had && amount > was:
				move.Grown += amount - was
			case had:
				move.Shrunk += was - amount
			case ever[org]:
				move.Returning += amount
			default:
				move.New += amount
			}
		}
		for org, was := range before {
			if _, still := paid[m][org]; !still {
				move.Lost += was
			}
		}
		for org := range paid[m] {
			ever[org] = true
		}
		out = append(out, move)
	}
	return out
}

// staffUsage is GET /v1/admin/usage: each agency's usage by month, its payments, what its calls, numbers and AI cost, failed payments, how revenue
// moves, and how many agencies of each signing-up month still pay.
func (s *server) staffUsage(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	ctx := r.Context()
	agencies, _, err := s.readAgencies(r)
	if err != nil {
		return err
	}
	usage, err := s.billingUsageFor(ctx)
	if err != nil {
		log.Printf("WARN usage: %v", err)
		return newError(http.StatusServiceUnavailable, "billing_unavailable", "Billing did not answer. Try again in a moment.")
	}
	if usage == nil {
		writeJSON(w, http.StatusOK, map[string]any{"connected": false, "agencies": []any{}, "usage": []any{}, "payments": []any{}, "past_due": []any{}, "moves": []any{}, "cohorts": []any{}, "months": []any{}})
		return nil
	}
	at := time.Unix(now(), 0).UTC()
	months := []string{}
	for i := 11; i >= 0; i-- {
		months = append(months, time.Date(at.Year(), at.Month()-time.Month(i), 1, 0, 0, 0, 0, time.UTC).Format("2006-01"))
	}
	// The currency that takes the most, as the overview does.
	totals := map[string]int64{}
	for _, p := range usage.Payments {
		if goodPayment(p.Status) {
			totals[p.Currency] += p.AmountMinor
		}
	}
	currency := "USD"
	for c, n := range totals {
		if n > totals[currency] || (n == totals[currency] && c < currency && totals[currency] > 0) {
			currency = c
		}
	}
	rates, err := s.readRates(ctx)
	if err != nil {
		return err
	}
	micros := func(kind string) int64 { // millionths of the currency
		if rate := rateOf(rates, kind, currency); rate != nil {
			return rate.RateMicros
		}
		return 0
	}
	names := []map[string]any{}
	for _, a := range agencies {
		names = append(names, map[string]any{"org_id": a.OrgID, "name": a.Name, "owner_name": a.OwnerName, "plan": a.Plan, "created_at": a.CreatedAt})
	}
	real := s.realCostsFor(ctx)
	phone := real.phone
	if phone == nil {
		phone = &phoneCosts{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"connected": true, "agencies": names, "usage": nonNilSlice(usage.Usage), "payments": nonNilSlice(usage.Payments), "past_due": nonNilSlice(usage.PastDue),
		"months": months, "currency": currency, "minute_micros": micros("minute"), "number_micros": micros("number"), "moves": revenueMoves(usage.Payments, currency, months), "cohorts": paymentCohorts(usage.Payments, months),
		"ai_counted": real.ai != nil, "ai_costs": nonNilSlice(real.ai), "phone_counted": real.phone != nil, "phone_costs": nonNilSlice(phone.Costs), "phone_numbers": nonNilSlice(phone.Numbers)})
	return nil
}

func nonNilSlice[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// paymentCohorts groups agencies by the month of their first payment and counts how many of them paid in each later month. An agency
// whose first payment is older than the list reaches (first is false for all of its payments) is left out.
func paymentCohorts(payments []paymentRow, months []string) []map[string]any {
	start := map[string]string{}
	paidIn := map[string]map[string]bool{}
	for _, p := range payments {
		if !goodPayment(p.Status) || p.OrgID == "" || len(p.At) < 7 {
			continue
		}
		if p.First {
			start[p.OrgID] = p.At[:7]
		}
		if paidIn[p.OrgID] == nil {
			paidIn[p.OrgID] = map[string]bool{}
		}
		paidIn[p.OrgID][p.At[:7]] = true
	}
	out := []map[string]any{}
	for i, m := range months {
		size, later := 0, make([]int, len(months)-i)
		for org, first := range start {
			if first != m {
				continue
			}
			size++
			for j := range later {
				if paidIn[org][months[i+j]] {
					later[j]++
				}
			}
		}
		if size > 0 {
			out = append(out, map[string]any{"month": m, "agencies": size, "paid": later})
		}
	}
	return out
}

// ---- background: usage alerts and silent heartbeats ----

// watchStaffAlerts looks every hour at who is near their minutes and what should have reported in, and emails the founders once for each.
func (s *server) watchStaffAlerts(ctx context.Context) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		s.usageAlerts(ctx)
		s.silentHeartbeats(ctx)
		s.weeklyEmail(ctx)
		s.overdueReportReminders(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *server) tellFounders(ctx context.Context, title string, lines []string) bool {
	if s.mail == nil || s.cfg.authzURL == "" {
		return false
	}
	founders, err := s.founderEmails(ctx, "")
	if err != nil {
		log.Printf("WARN telling the founders: %v", err)
		return false
	}
	sent := false
	for _, to := range founders {
		if err := s.mail.sendTemplate(ctx, "staff_alert", to, map[string]any{"title": title, "message": strings.Join(lines, "\n"), "link": s.cfg.landingURL + "/dashboard"}); err != nil {
			log.Printf("WARN telling the founders: %v", err)
			continue
		}
		sent = true
	}
	return sent
}

// usageAlerts tells the founders, in one email, which agencies passed 80% or all of their minutes since the last look.
func (s *server) usageAlerts(ctx context.Context) {
	b := s.billing(ctx)
	if b == nil {
		return
	}
	month := time.Unix(now(), 0).UTC().Format("2006-01")
	lines := []string{}
	type passed struct {
		org   string
		level int
	}
	marks := []passed{}
	for _, a := range b.Allowances {
		if a.Allowed <= 0 {
			continue
		}
		level := 0
		switch share := a.Used * 100 / a.Allowed; {
		case share >= 100:
			level = 100
		case share >= 80:
			level = 80
		default:
			continue
		}
		var told bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM usage_alerts WHERE org_id = $1 AND month = $2 AND level >= $3)`, a.OrgID, month, level).Scan(&told); err != nil || told {
			continue
		}
		name := ""
		var about struct {
			Name string `json:"name"`
		}
		if s.authzGet(ctx, "/v1/orgs/"+a.OrgID, &about) == nil {
			name = about.Name
		}
		if name == "" {
			name = "Workspace " + shortID(a.OrgID)
		}
		lines = append(lines, fmt.Sprintf("%s: %d of %d minutes (%d%%)", name, a.Used, a.Allowed, a.Used*100/a.Allowed))
		marks = append(marks, passed{a.OrgID, level})
	}
	if len(lines) == 0 || !s.tellFounders(ctx, "Caller Whale: agencies near or past their minutes", lines) {
		return
	}
	for _, m := range marks {
		if _, err := s.db.Exec(ctx, `INSERT INTO usage_alerts (org_id, month, level, at) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, m.org, month, m.level, now()); err != nil {
			log.Printf("WARN marking a usage alert: %v", err)
		}
	}
}

// ---- heartbeats ----

var heartbeatName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,39}$`)

// heartbeat is POST /v1/heartbeats/{name} {ok, note, every_hours} with AUTH_HEARTBEAT_TOKEN: a backup, a restore test or a test call says
// it ran. Off until the token is set. The name "coolify" takes what Coolify's own webhook sends (coolifyBackup).
func (s *server) heartbeat(w http.ResponseWriter, r *http.Request) error {
	given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if _, password, basic := r.BasicAuth(); basic {
		given = password // Coolify's webhook can only carry a key inside its address: https://coolify:<token>@auth...
	}
	if s.cfg.heartbeatToken == "" || subtle.ConstantTimeCompare([]byte(given), []byte(s.cfg.heartbeatToken)) != 1 {
		return errUnauthenticated
	}
	name := r.PathValue("name")
	if !heartbeatName.MatchString(name) {
		return bad("A heartbeat's name is 2 to 40 small letters, digits, - or _.")
	}
	if name == "coolify" {
		var sent coolifyEvent
		if err := readJSON(w, r, &sent); err != nil {
			return err
		}
		// Its other events (a test, a deployment) are answered and not kept: they are not something that reports in on time.
		if name, note, every, backup := sent.backup(); backup {
			if err := s.keepHeartbeat(r.Context(), name, sent.Success, note, every); err != nil {
				return err
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return nil
	}
	body := struct {
		OK         *bool  `json:"ok"`
		Note       string `json:"note"`
		EveryHours int    `json:"every_hours"`
	}{EveryHours: 26}
	if r.ContentLength != 0 {
		if err := readJSON(w, r, &body); err != nil {
			return err
		}
	}
	ok := body.OK == nil || *body.OK
	if body.EveryHours < 1 || body.EveryHours > 24*60 {
		return bad("every_hours is 1 to 1440.")
	}
	if err := s.keepHeartbeat(r.Context(), name, ok, body.Note, body.EveryHours); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// coolifyEvent is what Coolify's webhook notification sends (its app/Notifications/Database/BackupSuccess.php and BackupFailed.php).
type coolifyEvent struct {
	Success   bool   `json:"success"`
	Event     string `json:"event"`
	Resource  string `json:"database_name"` // the database resource's name in Coolify
	Database  string `json:"database_type"` // despite its name, the database inside it that was backed up
	Frequency string `json:"frequency"`
	Trigger   string `json:"trigger"`
	Output    string `json:"error_output"`
}

var notInName = regexp.MustCompile(`[^a-z0-9]+`)

// backup is the heartbeat a backup's event makes. Each database has its own, so one that works never hides one that fails.
func (e coolifyEvent) backup() (name, note string, everyHours int, is bool) {
	if e.Event != "backup_success" && e.Event != "backup_failed" {
		return "", "", 0, false
	}
	name = "backup"
	for _, part := range []string{e.Resource, e.Database} {
		if part = strings.Trim(notInName.ReplaceAllString(strings.ToLower(part), "-"), "-"); part != "" && !strings.HasSuffix(name, "-"+part) {
			name += "-" + part
		}
	}
	if len(name) > 120 {
		name = name[:120]
	}
	if note = e.Output; e.Success && e.Trigger == "manual" {
		note = "Started by hand."
	}
	return name, note, backupEvery(e.Frequency), true
}

// backupEvery is how many hours may pass before a backup counts as silent: its schedule in Coolify, a word or a cron line, and some room.
func backupEvery(frequency string) int {
	switch f := strings.Fields(frequency); {
	case frequency == "monthly", len(f) == 5 && f[2] != "*":
		return 32 * 24
	case frequency == "weekly", len(f) == 5 && f[4] != "*":
		return 8 * 24
	}
	return 26 // daily, or more often
}

// keepHeartbeat keeps the last report of one name, and tells the founders of a failure once, not at each try.
func (s *server) keepHeartbeat(ctx context.Context, name string, ok bool, note string, everyHours int) error {
	if len(note) > 500 {
		note = note[:500]
	}
	note = strings.ToValidUTF8(strings.ReplaceAll(note, "\x00", ""), "")
	var wasOK bool
	err := s.db.QueryRow(ctx, `SELECT ok FROM heartbeats WHERE name = $1`, name).Scan(&wasOK)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	known := err == nil
	if _, err := s.db.Exec(ctx, `INSERT INTO heartbeats (name, at, ok, note, every_h) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (name) DO UPDATE SET at = $2, ok = $3, note = $4, every_h = $5, alerted_at = 0`, name, now(), ok, note, everyHours); err != nil {
		return err
	}
	if !ok && (!known || wasOK) {
		go s.tellFounders(context.WithoutCancel(ctx), "Caller Whale: "+name+" failed", []string{name + " reported that it did not work.", note})
	}
	return nil
}

func (s *server) silentHeartbeats(ctx context.Context) {
	rows, err := s.db.Query(ctx, `SELECT name, at FROM heartbeats WHERE at + every_h * 3600 < $1 AND alerted_at = 0`, now())
	if err != nil {
		log.Printf("WARN looking for silent heartbeats: %v", err)
		return
	}
	type silent struct {
		Name string
		At   int64
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[silent])
	if err != nil || len(list) == 0 {
		return
	}
	lines := []string{}
	for _, h := range list {
		lines = append(lines, h.Name+" last reported "+time.Unix(h.At, 0).UTC().Format("2 January 2006, 15:04 UTC"))
	}
	if !s.tellFounders(ctx, "Caller Whale: something stopped reporting in", lines) {
		return
	}
	for _, h := range list {
		_, _ = s.db.Exec(ctx, `UPDATE heartbeats SET alerted_at = $2 WHERE name = $1`, h.Name, now())
	}
}

// ---- signals: shared devices, connected apps, terms, heartbeats ----

// staffSignals is GET /v1/admin/signals: what is worth a look and has no list of its own.
func (s *server) staffSignals(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	ctx := r.Context()
	one := func(sql string, args ...any) (json.RawMessage, error) {
		var out json.RawMessage
		err := s.db.QueryRow(ctx, sql, args...).Scan(&out)
		return out, err
	}
	// The same device signed in to several accounts in 90 days: an office shares one innocently, a repeat trial shares one too.
	devices, err := one(`SELECT coalesce(jsonb_agg(x ORDER BY x.people_count DESC), '[]') FROM (
		SELECT max(s.device) AS device, count(DISTINCT s.user_id) AS people_count, max(s.last_seen_at) AS last_seen_at,
			jsonb_agg(DISTINCT jsonb_build_object('user_id', u.id, 'name', u.display_name, 'email', u.email, 'joined_at', u.created_at)) AS people
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.device_key <> '' AND s.last_seen_at > $1 GROUP BY s.device_key HAVING count(DISTINCT s.user_id) > 1 ORDER BY count(DISTINCT s.user_id) DESC LIMIT 100) x`, now()-90*86_400)
	if err != nil {
		return err
	}
	apps, err := one(`SELECT coalesce(jsonb_agg(jsonb_build_object('id', g.id, 'app', g.client_name, 'scope', g.scope, 'user_id', u.id, 'name', u.display_name, 'email', u.email, 'created_at', g.created_at, 'last_used_at', g.last_used_at)
		ORDER BY g.created_at DESC), '[]') FROM connector_grants g JOIN users u ON u.id = g.user_id WHERE g.revoked_at IS NULL`)
	if err != nil {
		return err
	}
	terms, err := one(`SELECT coalesce(jsonb_agg(x ORDER BY x.version DESC), '[]') FROM (SELECT terms_version AS version, count(*) AS people, max(terms_accepted_at) AS last_at FROM users WHERE disabled_at IS NULL GROUP BY terms_version) x`)
	if err != nil {
		return err
	}
	beats, err := one(`SELECT coalesce(jsonb_agg(jsonb_build_object('name', name, 'at', at, 'ok', ok, 'note', note, 'every_hours', every_h, 'silent', at + every_h * 3600 < $1) ORDER BY name), '[]') FROM heartbeats`, now())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices, "apps": apps, "terms": terms, "terms_current": termsVersion, "heartbeats": beats, "heartbeats_on": s.cfg.heartbeatToken != ""})
	return nil
}

// staffRevokeApp is DELETE /v1/admin/connections/{id}: an app someone connected stops working at once.
func (s *server) staffRevokeApp(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	var app, user string
	err = s.db.QueryRow(r.Context(), `UPDATE connector_grants SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL RETURNING client_name, user_id`, r.PathValue("id"), now()).Scan(&app, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "That connection is already closed.")
	}
	if err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, user, "", "staff.app_disconnected", map[string]any{"app": app})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// ---- access reviews ----

// accessReviews is GET (the past ones) and POST {decisions: [{user_id, keep, note}], note} on /v1/admin/access-reviews. A review decides
// for every member of staff whose role can be taken away, and whoever is not kept loses it at once.
func (s *server) accessReviews(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if r.Method == http.MethodGet {
		if _, err := s.staffActor(r, true); err != nil {
			return err
		}
		rows, err := s.db.Query(ctx, `SELECT jsonb_build_object('id', v.id, 'at', v.at, 'by', coalesce(u.display_name, ''), 'decisions', v.decisions, 'note', v.note) FROM access_reviews v LEFT JOIN users u ON u.id::text = v.by_id ORDER BY v.at DESC LIMIT 40`)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, map[string]any{"reviews": nonNilSlice(list)})
		return nil
	}
	c, err := s.ownerActor(r)
	if err != nil {
		return err
	}
	var body struct {
		Decisions []struct {
			UserID string `json:"user_id"`
			Keep   bool   `json:"keep"`
			Note   string `json:"note"`
		} `json:"decisions"`
		Note string `json:"note"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return err
	}
	mine, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return errAccessUnavailable
	}
	if !founderRole(mine.PlatformRole) {
		return forbidden("The owner or cofounder signs the access review.")
	}
	var listed struct {
		Staff []adminStaffMember `json:"staff"`
	}
	if _, err := s.authzCall(r, http.MethodGet, "/v1/staff", nil, &listed); err != nil {
		return err
	}
	decided := map[string]int{}
	for i, d := range body.Decisions {
		if len(d.Note) > 500 {
			return bad("A note can be up to 500 characters.")
		}
		decided[d.UserID] = i + 1
	}
	ids := []string{}
	for _, m := range listed.Staff {
		ids = append(ids, m.UserID)
	}
	accounts, err := s.accounts(ctx, ids)
	if err != nil {
		return err
	}
	kept := []map[string]any{}
	for _, m := range listed.Staff {
		if !endableStaffRole(m.Role) {
			continue
		}
		i := decided[m.UserID]
		if i == 0 {
			return bad("Decide for everyone on the list: someone was added since it was opened. Load it again.")
		}
		d := body.Decisions[i-1]
		kept = append(kept, map[string]any{"user_id": m.UserID, "name": accounts[m.UserID].Name, "email": accounts[m.UserID].Email, "role": m.Role, "keep": d.Keep, "note": strings.TrimSpace(d.Note)})
	}
	// Each removal is tried, and the review is kept with what happened: one that authorization refuses does not undo or hide the
	// ones already done.
	failed := []string{}
	for _, d := range kept {
		if d["keep"] == false {
			if _, err := s.setStaffRole(r, c, staffRoleBody{Email: d["email"].(string), Role: ""}); err != nil {
				why := "It could not be done."
				var api *apiError
				if errors.As(err, &api) {
					why = api.message
				}
				d["failure"] = why
				failed = append(failed, fmt.Sprint(d["email"]))
			}
		}
	}
	raw, _ := json.Marshal(kept)
	id := uuid.NewString()
	if _, err := s.db.Exec(ctx, `INSERT INTO access_reviews (id, at, by_id, decisions, note) VALUES ($1, $2, $3, $4, $5)`, id, now(), c.Sub, string(raw), strings.TrimSpace(body.Note)); err != nil {
		return err
	}
	removed := 0
	for _, d := range kept {
		if d["keep"] == false && d["failure"] == nil {
			removed++
		}
	}
	s.logAccess(ctx, "platform", "", c.Sub, "", "", "staff.access_review", map[string]any{"people": len(kept), "removed": removed, "failed": len(failed)})
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "people": len(kept), "removed": removed, "failed": failed})
	return nil
}

// ---- planned maintenance ----

type maintenance struct {
	ID         string   `json:"id"`
	Components []string `json:"components"`
	Title      string   `json:"title"`
	Message    string   `json:"message"`
	StartsAt   int64    `json:"starts_at"`
	EndsAt     int64    `json:"ends_at"`
}

// plannedMaintenance is what is coming or going on.
func (s *server) plannedMaintenance(ctx context.Context) ([]maintenance, error) {
	rows, err := s.db.Query(ctx, `SELECT id, components, title, message, starts_at, ends_at FROM status_maintenance WHERE cancelled_at IS NULL AND ends_at > $1 ORDER BY starts_at LIMIT 20`, now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []maintenance{}
	for rows.Next() {
		var m maintenance
		var parts string
		if err := rows.Scan(&m.ID, &parts, &m.Title, &m.Message, &m.StartsAt, &m.EndsAt); err != nil {
			return nil, err
		}
		m.Components = strings.Split(parts, ",")
		out = append(out, m)
	}
	return out, rows.Err()
}

// planMaintenance is POST /v1/admin/status/maintenance; those who chose status emails are told.
func (s *server) planMaintenance(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	var m maintenance
	if err := readJSON(w, r, &m); err != nil {
		return err
	}
	m.Title, m.Message = strings.TrimSpace(m.Title), strings.TrimSpace(m.Message)
	if len(m.Components) == 0 || slices.ContainsFunc(m.Components, func(x string) bool { return !statusPart(x) }) || m.Title == "" || utf8.RuneCountInString(m.Title) > 120 || utf8.RuneCountInString(m.Message) > 2000 {
		return bad("Choose the parts and give a short title.")
	}
	if m.StartsAt < now()-3600 || m.EndsAt <= m.StartsAt || m.EndsAt > m.StartsAt+7*86_400 {
		return bad("It starts in the future and ends after that, within a week.")
	}
	m.ID = uuid.NewString()
	sort.Strings(m.Components)
	if _, err := s.db.Exec(r.Context(), `INSERT INTO status_maintenance (id, components, title, message, starts_at, ends_at, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		m.ID, strings.Join(m.Components, ","), m.Title, m.Message, m.StartsAt, m.EndsAt, c.Sub); err != nil {
		return err
	}
	when := func(at int64) string { return time.Unix(at, 0).UTC().Format("2 January 2006, 15:04 UTC") }
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.maintenance_planned", map[string]any{"title": m.Title})
	s.tellSubscribers(r.Context(), "Planned maintenance: "+m.Title, "From "+when(m.StartsAt)+" to "+when(m.EndsAt)+".\n\n"+m.Message, "maintenance")
	writeJSON(w, http.StatusCreated, m)
	return nil
}

// cancelMaintenance is DELETE /v1/admin/status/maintenance/{id}.
func (s *server) cancelMaintenance(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, false)
	if err != nil {
		return err
	}
	// Only maintenance that is not over yet: one under way ends early, and subscribers are told which.
	var title string
	var startsAt int64
	at := now()
	err = s.db.QueryRow(r.Context(), `UPDATE status_maintenance SET cancelled_at = $2 WHERE id = $1 AND cancelled_at IS NULL AND ends_at > $2 RETURNING title, starts_at`, r.PathValue("id"), at).Scan(&title, &startsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return newError(http.StatusNotFound, "not_found", "No such maintenance waiting or under way: it may be over or cancelled already.")
	}
	if err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.maintenance_cancelled", map[string]any{"title": title})
	if startsAt > at {
		s.tellSubscribers(r.Context(), "Cancelled: "+title, "This planned maintenance will not happen.", "maintenance")
	} else {
		s.tellSubscribers(r.Context(), "Finished: "+title, "This maintenance is over, earlier than planned.", "maintenance")
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}
