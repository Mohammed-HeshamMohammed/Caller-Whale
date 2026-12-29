package telnyx

// Phone numbers are Caller Whale's (D436): its staff buy them, give them to agencies and take them back, on the agency's page in the
// staff dashboard. crm-core checks who asks and passes it on, with the secret the two share.
//
//   GET  /internal/v1/numbers?org=                 the agency's numbers, those nobody has, and what staff did
//   GET  /internal/v1/numbers/for-sale?area_code=  what Telnyx sells there, with its prices
//   POST /internal/v1/numbers/buy                  buys the numbers picked and gives them to the agency (number_purchases.go)
//   PUT  /internal/v1/numbers/{phone}              gives a number Caller Whale has, or changes who uses it
//   POST /internal/v1/numbers/{phone}/take-back    the agency no longer has it; Caller Whale keeps it
//   PUT  /internal/v1/numbers/{phone}/lock         staff stop its calls and texts out, whatever the agency wants
//
// What an agency does with its own numbers is in agency_numbers.go.

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// mostAtOnce is how many numbers one request may buy: a slip of the hand never spends much.
const mostAtOnce = 20

var (
	areaCode    = regexp.MustCompile(`^[2-9]\d{2}$`)
	northNumber = regexp.MustCompile(`^\+1[2-9]\d{9}$`)
)

func (s *server) staffNumberRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /internal/v1/numbers", s.fromCRM(s.staffNumbers))
	mux.HandleFunc("GET /internal/v1/numbers/for-sale", s.fromCRM(s.numbersForSale))
	mux.HandleFunc("POST /internal/v1/numbers/buy", s.fromCRM(s.buyNumbers))
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}", s.fromCRM(s.giveNumber))
	mux.HandleFunc("POST /internal/v1/numbers/{phone}/take-back", s.fromCRM(s.takeNumberBack))
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}/lock", s.fromCRM(s.lockNumber))
	mux.HandleFunc("GET /internal/v1/numbers/agency", s.fromCRM(s.agencyNumbers))
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}/use", s.fromCRM(s.useNumber))
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}/hold", s.fromCRM(s.holdNumber))
}

func (s *server) fromCRM(h func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		var err error = &apiError{http.StatusUnauthorized, "unauthorized", "Only the CRM may ask this."}
		if s.cfg.crmToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.cfg.crmToken)) == 1 {
			err = h(w, r)
		}
		if err != nil {
			writeError(w, err)
		}
	}
}

// ---- Telnyx ----

type forSale struct {
	Phone   string `json:"phone_number"`
	Place   string `json:"place"`
	Once    string `json:"upfront_cost"`
	Monthly string `json:"monthly_cost"`
}

// numbersForSale is what the carrier sells in an area code, for calls and texts.
func (t *telnyx) numbersForSale(ctx context.Context, area string, reservable bool) ([]forSale, error) {
	q := url.Values{"filter[country_code]": {"US"}, "filter[national_destination_code]": {area}, "filter[features][]": {"voice", "sms"},
		"filter[phone_number_type]": {"local"}, "filter[best_effort]": {"false"}, "filter[limit]": {"20"},
		"filter[exclude_held_numbers]": {"true"}} // those an agency's owner is taking just now
	if reservable {
		q.Set("filter[reservable]", "true")
	}
	var out struct {
		Data []struct {
			Phone  string `json:"phone_number"`
			Region []struct {
				Type string `json:"region_type"`
				Name string `json:"region_name"`
			} `json:"region_information"`
			Cost struct {
				Once    string `json:"upfront_cost"`
				Monthly string `json:"monthly_cost"`
			} `json:"cost_information"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodGet, "/available_phone_numbers?"+q.Encode(), nil, "", &out); err != nil {
		return nil, err
	}
	list := []forSale{}
	for _, n := range out.Data {
		place := map[string]string{}
		for _, r := range n.Region {
			place[r.Type] = r.Name
		}
		where := []string{}
		for _, part := range []string{place["rate_center"], place["state"]} {
			if part != "" {
				where = append(where, part)
			}
		}
		list = append(list, forSale{n.Phone, strings.Join(where, ", "), n.Cost.Once, n.Cost.Monthly})
	}
	return list, nil
}

// ownNumbers is every number on the account that is this service's or nothing's: one another application uses is left alone.
func (t *telnyx) ownNumbers(ctx context.Context) ([]string, error) {
	list, err := t.accountNumbers(ctx, "")
	phones := []string{}
	for _, n := range list {
		if (n.Connection == "" || n.Connection == t.connectionID) && (n.Profile == "" || n.Profile == t.profileID) {
			phones = append(phones, n.Phone)
		}
	}
	return phones, err
}

// ---- what staff ask ----

type staffNumber struct {
	Phone      string     `json:"phone_number"`
	UserID     string     `json:"user_id"`
	AssignedTo *string    `json:"assigned_to"`
	TeamID     *string    `json:"team_id"`
	Default    bool       `json:"default"`
	Resting    bool       `json:"resting"`
	DailyLimit int        `json:"daily_limit"`
	Texts      bool       `json:"texts"`
	Since      time.Time  `json:"since"`
	Today      int        `json:"calls_today"`
	Calls      int        `json:"calls"`
	Answered   int        `json:"answered"`
	Health     string     `json:"health"`
	Held       bool       `json:"held"`
	Locked     bool       `json:"locked"`
	LockReason string     `json:"lock_reason"`
	ByAgency   bool       `json:"by_agency"`
	Unpaid     bool       `json:"unpaid"`
	EndsAt     *time.Time `json:"ends_at"`
	CodeUntil  *time.Time `json:"move_code_until"` // it can move to another agency with a code that works until then
	Moving     bool       `json:"moving"`          // taken by another agency: it goes once it is off this one's texting campaign
}

// numberDone is a line of the numbers' history. By is "agency" or "caller_whale".
type numberDone struct {
	At     time.Time `json:"at"`
	Phone  string    `json:"phone_number"`
	Action string    `json:"action"`
	Staff  string    `json:"staff"`
	By     string    `json:"by"`
	Note   string    `json:"note"`
}

// numbersOf is an agency's numbers with how each is doing, and the last things done with them.
func (s *server) numbersOf(ctx context.Context, org string) ([]staffNumber, []numberDone, error) {
	health, err := s.numberHealth(ctx, org)
	if err != nil {
		return nil, nil, err
	}
	rows, _ := s.st.db.Query(ctx, `SELECT n.phone_number, n.user_id::text, n.assigned_to::text, n.team_id::text, n.is_default, n.resting, n.daily_limit, n.texts, n.created_at,
			`+callsToday+`, 0, 0, '', n.held_at IS NOT NULL, n.locked_at IS NOT NULL, n.lock_reason, n.by_agency, n.unpaid_at IS NOT NULL, n.ends_at,
			CASE WHEN m.to_org IS NULL AND m.expires_at > $2 THEN m.expires_at END, m.to_org IS NOT NULL
		FROM numbers n LEFT JOIN number_moves m USING (phone_number) WHERE n.org_id = $1 ORDER BY n.created_at, n.phone_number`, org, s.now())
	numbers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[staffNumber])
	if err != nil {
		return nil, nil, err
	}
	for i, n := range numbers {
		for _, h := range health {
			if h.Phone == n.Phone {
				numbers[i].Calls, numbers[i].Answered, numbers[i].Health = h.Calls, h.Answered, h.Health
			}
		}
	}
	rows, _ = s.st.db.Query(ctx, `SELECT at, phone_number, action, staff, CASE WHEN by_agency THEN 'agency' ELSE 'caller_whale' END, note FROM number_log WHERE org_id = $1 ORDER BY id DESC LIMIT 30`, org)
	history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[numberDone])
	return numbers, history, err
}

func (s *server) staffNumbers(w http.ResponseWriter, r *http.Request) error {
	org, ctx := r.URL.Query().Get("org"), r.Context()
	if !validID(org) {
		return bad("Name the agency.")
	}
	numbers, history, err := s.numbersOf(ctx, org)
	if err != nil {
		return err
	}
	out := map[string]any{"numbers": numbers, "history": history, "health_days": healthDays, "simulated": s.cfg.simulate, "free": []string{}}
	// The carrier not answering leaves the free numbers out, not the page.
	free, err := s.freeNumbers(ctx)
	resting := 0
	if err == nil {
		free, resting, err = s.notResting(ctx, free, org)
	}
	if err == nil {
		out["free"], out["free_resting"] = free, resting
	} else {
		log.Printf("WARN reading the account's numbers: %v", err)
		out["free_unavailable"] = true
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// freeNumbers are the numbers Caller Whale pays for that no agency has.
func (s *server) freeNumbers(ctx context.Context) ([]string, error) {
	own, err := s.carrier.ownNumbers(ctx)
	if err != nil {
		return nil, err
	}
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number FROM numbers WHERE phone_number = ANY ($1) UNION SELECT unnest(phones) FROM number_purchases WHERE state = 'buying'`, own)
	taken, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return slices.DeleteFunc(own, func(p string) bool { return p == s.cfg.fromNumber || slices.Contains(taken, p) }), err
}

func (s *server) numbersForSale(w http.ResponseWriter, r *http.Request) error {
	area := r.URL.Query().Get("area_code")
	if !areaCode.MatchString(area) {
		return bad("Type a US area code of three digits, like 512.")
	}
	list, err := s.carrier.numbersForSale(r.Context(), area, false)
	if err != nil {
		log.Printf("WARN looking for numbers to buy: %v", err)
		return carrierErr(err, "The phone company did not say which numbers it sells. Try again in a moment.")
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": list})
	return nil
}

// numberAsk is who a number is for. UserID takes incoming calls and texts when no lead has the caller's number: the person it is
// assigned to, else the agency's owner.
type numberAsk struct {
	OrgID      string   `json:"org_id"`
	UserID     string   `json:"user_id"`
	AssignedTo string   `json:"assigned_to"`
	TeamID     string   `json:"team_id"`
	Default    bool     `json:"default"`
	Resting    bool     `json:"resting"`
	DailyLimit int      `json:"daily_limit"`
	Calls      *bool    `json:"calls"`
	Texts      *bool    `json:"texts"`
	Phones     []string `json:"phone_numbers"` // to buy
	Staff      string   `json:"staff"`
	Included   int      `json:"included"` // how many the agency's plan comes with, when the agency takes some itself
	Paid       bool     `json:"paid"`     // buying what is held: the agency paid for it, so it is bought whatever the plan has (D441)

	byAgency bool // the agency itself asks (agency_numbers.go)
}

func (s *server) readNumberAsk(w http.ResponseWriter, r *http.Request) (numberAsk, error) {
	var ask numberAsk
	if err := readJSON(w, r, &ask); err != nil {
		return ask, err
	}
	if ask.AssignedTo != "" {
		ask.UserID = ask.AssignedTo
	}
	if ask.DailyLimit == 0 {
		ask.DailyLimit = 100
	}
	switch {
	case !validID(ask.OrgID) || strings.TrimSpace(ask.Staff) == "":
		return ask, bad("Name the agency and who asks.")
	case !validID(ask.UserID):
		return ask, bad("Choose who takes the number's incoming calls.")
	case ask.TeamID != "" && !validID(ask.TeamID):
		return ask, bad("Choose a team.")
	case ask.TeamID != "" && ask.AssignedTo != "":
		return ask, bad("Give the number to a team or to one person, not both.")
	case ask.DailyLimit < 1 || ask.DailyLimit > 1000:
		return ask, bad("The daily limit is between 1 and 1,000 calls.")
	}
	return ask, s.worksIn(r.Context(), ask.UserID, ask.OrgID)
}

// worksIn is nil when this person is in the agency and the agency can work now.
func (s *server) worksIn(ctx context.Context, user, org string) error {
	if !validID(user) {
		return bad("Choose who takes the number's incoming calls.")
	}
	g, err := s.rules.grant(ctx, user, org, false)
	if err != nil || g.Allowed {
		return err
	}
	if g.Code == "not_member" || g.Reason == "" {
		return bad("That person is not in this agency.")
	}
	return conflictErr("The agency cannot work now: " + g.Reason)
}

// oneAtATime makes buying and giving take turns, so two clicks at once never buy or give a number twice.
func (s *server) oneAtATime(ctx context.Context) (pgx.Tx, error) {
	tx, err := s.st.db.Begin(ctx)
	if err == nil {
		if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('staff numbers'))`); err != nil {
			_ = tx.Rollback(ctx)
		}
	}
	return tx, err
}

func (s *server) buyNumbers(w http.ResponseWriter, r *http.Request) error {
	ask, err := s.readNumberAsk(w, r)
	if err != nil {
		return err
	}
	slices.Sort(ask.Phones)
	ask.Phones = slices.Compact(ask.Phones)
	if len(ask.Phones) == 0 || len(ask.Phones) > mostAtOnce {
		return bad(fmt.Sprintf("Choose between 1 and %d numbers to buy.", mostAtOnce))
	}
	for _, p := range ask.Phones {
		if !northNumber.MatchString(p) {
			return bad("Only US and Canadian numbers are bought here.")
		}
	}
	ask.Default = false // the agency's first number is its default by itself
	// Paid for once it starts, so it is finished and saved even when the page is closed meanwhile.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 45*time.Second)
	defer cancel()
	tx, err := s.oneAtATime(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	own, err := s.carrier.ownNumbers(ctx)
	if err != nil {
		log.Printf("WARN reading the account's numbers: %v", err)
		return carrierErr(err, "The phone company did not answer, so nothing was bought. Try again in a moment.")
	}
	if slices.ContainsFunc(ask.Phones, func(p string) bool { return slices.Contains(own, p) }) {
		return conflictErr("Caller Whale already has one of these numbers. Nothing was bought.")
	}
	id, err := s.openForStaff(ctx, tx, ask)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if err := s.finishPurchase(ctx, id); err != nil {
		log.Printf("WARN buying numbers, tried again by itself: %v", err)
	}
	p, err := loadPurchase(ctx, s.st.db, `id = $1`, id)
	if err != nil {
		return err
	}
	switch p.State {
	case "buying":
		writeJSON(w, http.StatusAccepted, map[string]any{"pending": p.Phones})
	case "failed":
		reason := p.Note
		if reason == "" {
			reason = "no reason given"
		}
		return &apiError{http.StatusServiceUnavailable, "carrier_unavailable", "The phone company did not sell the numbers: " + strings.TrimRight(reason, ".") + ". Nothing was bought."}
	default:
		writeJSON(w, http.StatusOK, map[string]any{"bought": slices.DeleteFunc(p.Phones, func(phone string) bool { return slices.Contains(p.Missed, phone) }), "missed": p.Missed})
	}
	return nil
}

// saveGiven keeps who has a number. The first number an agency gets is its default. One another agency has is refused.
func saveGiven(ctx context.Context, tx pgx.Tx, phone string, ask numberAsk, action string) error {
	if ask.Default {
		if _, err := tx.Exec(ctx, `UPDATE numbers SET is_default = false WHERE org_id = $1 AND phone_number <> $2`, ask.OrgID, phone); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `INSERT INTO numbers (phone_number, org_id, user_id, calls, texts, team_id, is_default, assigned_to, resting, daily_limit)
		VALUES ($1, $2, $3, coalesce($4, true), coalesce($5, true), nullif($6, '')::uuid, $7 OR NOT EXISTS (SELECT 1 FROM numbers WHERE org_id = $2), nullif($8, '')::uuid, $9, $10)
		ON CONFLICT (phone_number) DO UPDATE SET user_id = EXCLUDED.user_id, calls = coalesce($4, numbers.calls), texts = coalesce($5, numbers.texts), team_id = EXCLUDED.team_id,
			is_default = $7, assigned_to = EXCLUDED.assigned_to, resting = EXCLUDED.resting, daily_limit = EXCLUDED.daily_limit, campaign_refused_at = NULL
		WHERE numbers.org_id = EXCLUDED.org_id`,
		phone, ask.OrgID, ask.UserID, ask.Calls, ask.Texts, ask.TeamID, ask.Default, ask.AssignedTo, ask.Resting, ask.DailyLimit)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflictErr("Another agency has that number. Take it back from there first.")
	}
	_, err = tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff, by_agency) VALUES ($1, $2, $3, $4, $5)`, phone, ask.OrgID, action, ask.Staff, ask.byAgency)
	return err
}

func (s *server) giveNumber(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	if phone == "" {
		return bad("That is not a phone number.")
	}
	ask, err := s.readNumberAsk(w, r)
	if err != nil {
		return err
	}
	tx, err := s.oneAtATime(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var holder string
	if err := tx.QueryRow(ctx, `SELECT org_id::text FROM numbers WHERE phone_number = $1`, phone).Scan(&holder); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	action := "changed"
	if holder == "" {
		action = "given"
		var buying bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM number_purchases WHERE state = 'buying' AND $1 = ANY (phones))`, phone).Scan(&buying); err != nil {
			return err
		}
		if buying {
			return conflictErr("That number is being bought for an agency right now.")
		}
		if rest, err := s.restingFrom(ctx, []string{phone}, ask.OrgID); err != nil {
			return err
		} else if len(rest) > 0 {
			return conflictErr("Another agency had that number in the last 90 days, so its callers still ring it. It rests until then.")
		}
		if !s.cfg.simulate {
			if err := s.carrier.attachNumber(ctx, phone); errors.Is(err, errNotOurNumber) {
				return conflictErr("That number is not on the Telnyx account yet. Buy it first.")
			} else if err != nil {
				log.Printf("WARN setting up %s: %v", maskNumber(phone), err)
				return carrierErr(err, "The carrier did not set the number up. Try again in a moment.")
			}
		}
	}
	if err := saveGiven(ctx, tx, phone, ask, action); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.registerNumber(ctx, ask.OrgID)
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone})
	return nil
}

// takeNumberBack takes a number from an agency, off its texting campaign first: the next agency's texts must never go out under it.
func (s *server) takeNumberBack(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), context.WithoutCancel(r.Context())
	var ask struct {
		OrgID string `json:"org_id"`
		Staff string `json:"staff"`
	}
	if err := readJSON(w, r, &ask); err != nil {
		return err
	}
	if phone == "" || !validID(ask.OrgID) || strings.TrimSpace(ask.Staff) == "" {
		return bad("Name the number, the agency and who asks.")
	}
	if err := s.leaveAgency(ctx, phone, ask.OrgID, ask.Staff, "taken_back", false); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone})
	return nil
}

// leaveAgency takes a number from an agency, once it is off the agency's texting campaign. ending: only if it is still given back.
func (s *server) leaveAgency(ctx context.Context, phone, org, staff, action string, ending bool) error {
	ctx, unlock, err := s.holdRegistration(ctx, org)
	if err != nil {
		return err
	}
	defer unlock()
	n := textNumber{phone: phone}
	err = s.st.db.QueryRow(ctx, `SELECT campaign_id, campaign_status FROM numbers WHERE phone_number = $1 AND org_id = $2 AND (NOT $3 OR ends_at <= $4)`, phone, org, ending, s.now()).Scan(&n.campaign, &n.status)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound("This agency does not have that number.")
	}
	if err != nil {
		return err
	}
	if n.campaign != "" && !s.takeOff(ctx, n) {
		// Nothing more goes out from it, and the registration's own timer goes on taking it off.
		if _, err := s.st.db.Exec(ctx, `UPDATE numbers SET texts = false, resting = true WHERE phone_number = $1`, phone); err != nil {
			return err
		}
		return conflictErr("The carriers are still taking this number off the agency's texting registration. It is resting meanwhile: take it back again in a few minutes.")
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Kept after all while the carriers were asked: it stays.
	if tag, err := tx.Exec(ctx, `DELETE FROM numbers WHERE phone_number = $1 AND org_id = $2 AND (NOT $3 OR ends_at <= $4)`, phone, org, ending, s.now()); err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff) VALUES ($1, $2, $3, $4)`, phone, org, action, staff); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
