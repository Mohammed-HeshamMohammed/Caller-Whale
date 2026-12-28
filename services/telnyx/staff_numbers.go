package telnyx

// Phone numbers are Caller Whale's (D436): its staff buy them, give them to agencies and take them back, on the agency's page in the
// staff dashboard. crm-core checks who asks and passes it on, with the secret the two share; an agency changes nothing here itself.
//
//   GET  /internal/v1/numbers?org=                 the agency's numbers, those nobody has, and what staff did
//   GET  /internal/v1/numbers/for-sale?area_code=  what Telnyx sells there, with its prices
//   POST /internal/v1/numbers/buy                  buys the numbers picked and gives them to the agency
//   PUT  /internal/v1/numbers/{phone}              gives a number Caller Whale has, or changes who uses it
//   POST /internal/v1/numbers/{phone}/take-back    the agency no longer has it; Caller Whale keeps it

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
func (t *telnyx) numbersForSale(ctx context.Context, area string) ([]forSale, error) {
	q := url.Values{"filter[country_code]": {"US"}, "filter[national_destination_code]": {area}, "filter[features][]": {"voice", "sms"},
		"filter[phone_number_type]": {"local"}, "filter[best_effort]": {"false"}, "filter[limit]": {"20"}}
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

// orderNumbers buys numbers. Their calls and texts come here from the start.
func (t *telnyx) orderNumbers(ctx context.Context, phones []string) error {
	list := []map[string]any{}
	for _, p := range phones {
		list = append(list, map[string]any{"phone_number": p})
	}
	body := map[string]any{"phone_numbers": list, "connection_id": t.connectionID}
	if t.profileID != "" {
		body["messaging_profile_id"] = t.profileID
	}
	var out struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := t.do(ctx, http.MethodPost, "/number_orders", body, "", &out); err != nil {
		return err
	}
	if out.Data.Status == "failure" {
		return &refusal{http.StatusOK, "the number order failed", "somebody else may have bought one of them"}
	}
	return nil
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
	Phone      string    `json:"phone_number"`
	UserID     string    `json:"user_id"`
	AssignedTo *string   `json:"assigned_to"`
	TeamID     *string   `json:"team_id"`
	Default    bool      `json:"default"`
	Resting    bool      `json:"resting"`
	DailyLimit int       `json:"daily_limit"`
	Texts      bool      `json:"texts"`
	Since      time.Time `json:"since"`
	Today      int       `json:"calls_today"`
	Calls      int       `json:"calls"`
	Answered   int       `json:"answered"`
	Health     string    `json:"health"`
}

func (s *server) staffNumbers(w http.ResponseWriter, r *http.Request) error {
	org, ctx := r.URL.Query().Get("org"), r.Context()
	if !validID(org) {
		return bad("Name the agency.")
	}
	health, err := s.numberHealth(ctx, org)
	if err != nil {
		return err
	}
	rows, _ := s.st.db.Query(ctx, `SELECT n.phone_number, n.user_id::text, n.assigned_to::text, n.team_id::text, n.is_default, n.resting, n.daily_limit, n.texts, n.created_at,
			`+callsToday+`, 0, 0, '' FROM numbers n WHERE n.org_id = $1 ORDER BY n.created_at, n.phone_number`, org)
	numbers, err := pgx.CollectRows(rows, pgx.RowToStructByPos[staffNumber])
	if err != nil {
		return err
	}
	for i, n := range numbers {
		for _, h := range health {
			if h.Phone == n.Phone {
				numbers[i].Calls, numbers[i].Answered, numbers[i].Health = h.Calls, h.Answered, h.Health
			}
		}
	}
	type done struct {
		At     time.Time `json:"at"`
		Phone  string    `json:"phone_number"`
		Action string    `json:"action"`
		Staff  string    `json:"staff"`
	}
	rows, _ = s.st.db.Query(ctx, `SELECT at, phone_number, action, staff FROM number_log WHERE org_id = $1 ORDER BY id DESC LIMIT 30`, org)
	history, err := pgx.CollectRows(rows, pgx.RowToStructByPos[done])
	if err != nil {
		return err
	}
	out := map[string]any{"numbers": numbers, "history": history, "health_days": healthDays, "simulated": s.cfg.simulate, "free": []string{}}
	// The carrier not answering leaves the free numbers out, not the page.
	if free, err := s.freeNumbers(ctx); err == nil {
		out["free"] = free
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
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number FROM numbers WHERE phone_number = ANY ($1)`, own)
	taken, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return slices.DeleteFunc(own, func(p string) bool { return p == s.cfg.fromNumber || slices.Contains(taken, p) }), err
}

func (s *server) numbersForSale(w http.ResponseWriter, r *http.Request) error {
	area := r.URL.Query().Get("area_code")
	if !areaCode.MatchString(area) {
		return bad("Type a US area code of three digits, like 512.")
	}
	list, err := s.carrier.numbersForSale(r.Context(), area)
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
	g, err := s.rules.grant(r.Context(), ask.UserID, ask.OrgID, false)
	if err != nil {
		return ask, err
	}
	if !g.Allowed {
		if g.Code == "not_member" || g.Reason == "" {
			return ask, bad("That person is not in this agency.")
		}
		return ask, conflictErr("The agency cannot work now: " + g.Reason)
	}
	return ask, nil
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
	if err := s.carrier.orderNumbers(ctx, ask.Phones); err != nil {
		log.Printf("WARN buying %d numbers: %v", len(ask.Phones), err)
		var no *refusal
		if errors.As(err, &no) && no.status < 500 {
			reason := no.reason
			if reason == "" {
				reason = "no reason given"
			}
			return carrierErr(err, "The phone company did not sell the numbers: "+strings.TrimRight(reason, ".")+". Nothing was bought.")
		}
		return carrierErr(err, "The phone company did not say whether it sold the numbers. Look among the numbers no agency has in a few minutes, before buying again.")
	}
	log.Printf("INFO %d phone numbers bought for %s", len(ask.Phones), ask.OrgID)
	for _, p := range ask.Phones {
		if err = saveGiven(ctx, tx, p, ask, "bought"); err != nil {
			break
		}
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		log.Printf("ERROR numbers were bought but not given to %s: %v", ask.OrgID, err)
		return &apiError{http.StatusInternalServerError, "not_given", "The numbers were bought but not given to the agency. They are among the numbers no agency has: give them from there."}
	}
	s.registerNumber(ctx, ask.OrgID)
	writeJSON(w, http.StatusOK, map[string]any{"bought": ask.Phones})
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
	_, err = tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff) VALUES ($1, $2, $3, $4)`, phone, ask.OrgID, action, ask.Staff)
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
	ctx, unlock, err := s.holdRegistration(ctx, ask.OrgID)
	if err != nil {
		return err
	}
	defer unlock()
	n := textNumber{phone: phone}
	err = s.st.db.QueryRow(ctx, `SELECT campaign_id, campaign_status FROM numbers WHERE phone_number = $1 AND org_id = $2`, phone, ask.OrgID).Scan(&n.campaign, &n.status)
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
	if _, err = tx.Exec(ctx, `DELETE FROM numbers WHERE phone_number = $1 AND org_id = $2`, phone, ask.OrgID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff) VALUES ($1, $2, 'taken_back', $3)`, phone, ask.OrgID, ask.Staff); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone})
	return nil
}
