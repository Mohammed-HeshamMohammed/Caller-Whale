package telnyx

// A number that goes from one agency to another (D444). Both owners agree to it: the one who has it makes a code, the other types it in.
// Caller Whale's staff move one without a code. crm-core has checked who asks.
//
//   PUT    /internal/v1/numbers/{phone}/move   {org_id, staff}                               a code for it, for 7 days; the one before stops working
//   DELETE /internal/v1/numbers/{phone}/move   {org_id, staff}                               it stays after all
//   POST   /internal/v1/numbers/receive        {org_id, user_id, staff, included, code}      the other agency takes it
//   POST   /internal/v1/numbers/{phone}/move-to {org_id, to_org, user_id, staff}             staff move it
//
// Its callers go with it, so it does not rest. What the first agency texted from it does not: it comes off that agency's texting campaign
// first, and until the carriers say so it stays where it is.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	moveCodeLasts = 7 * 24 * time.Hour
	// 32 letters and digits, none of them easy to mistake for another.
	moveLetters    = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	moveCodeLength = 10
)

func (s *server) numberMoveRoutes(mux *http.ServeMux) {
	mux.HandleFunc("PUT /internal/v1/numbers/{phone}/move", s.fromCRM(s.offerNumber))
	mux.HandleFunc("DELETE /internal/v1/numbers/{phone}/move", s.fromCRM(s.keepNumber))
	mux.HandleFunc("POST /internal/v1/numbers/receive", s.fromCRM(s.receiveNumber))
	mux.HandleFunc("POST /internal/v1/numbers/{phone}/move-to", s.fromCRM(s.sendNumber))
}

// newMoveCode is ten letters, shown in two halves.
func newMoveCode() (string, error) {
	b := make([]byte, moveCodeLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = moveLetters[int(b[i])%len(moveLetters)] // 256 is a multiple of 32: every letter is as likely
	}
	return string(b[:5]) + "-" + string(b[5:]), nil
}

// moveCodeHash is what is kept of a code, however it was typed; nil when it cannot be one.
func moveCodeHash(code string) []byte {
	letters := strings.Map(func(r rune) rune {
		if strings.ContainsRune(moveLetters, r) {
			return r
		}
		return -1
	}, strings.ToUpper(code))
	if len(letters) != moveCodeLength {
		return nil
	}
	sum := sha256.Sum256([]byte(letters))
	return sum[:]
}

type moveAsk struct {
	OrgID    string `json:"org_id"`
	ToOrg    string `json:"to_org"`
	UserID   string `json:"user_id"` // takes the calls in from someone who is no lead: the new agency's owner
	Staff    string `json:"staff"`
	Code     string `json:"code"`
	Included int    `json:"included"`
}

func readMoveAsk(w http.ResponseWriter, r *http.Request) (moveAsk, error) {
	var ask moveAsk
	if err := readJSON(w, r, &ask); err != nil {
		return ask, err
	}
	ask.Staff = strings.TrimSpace(ask.Staff)
	if !validID(ask.OrgID) || ask.Staff == "" {
		return ask, bad("Name the agency and who asks.")
	}
	return ask, nil
}

var errOnItsWay = conflictErr("This number is already on its way to another agency.")

// movable is whether this number of the agency can go to another now; the row stays locked until the transaction ends.
func movable(ctx context.Context, tx pgx.Tx, phone, org string) error {
	var locked, unpaid, ending, going bool
	err := tx.QueryRow(ctx, `SELECT n.locked_at IS NOT NULL, n.unpaid_at IS NOT NULL, n.ends_at IS NOT NULL,
			EXISTS (SELECT 1 FROM number_moves m WHERE m.phone_number = n.phone_number AND m.to_org IS NOT NULL)
		FROM numbers n WHERE n.phone_number = $1 AND n.org_id = $2 FOR UPDATE`, phone, org).Scan(&locked, &unpaid, &ending, &going)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return errNotTheirNumber
	case err != nil:
		return err
	case going:
		return errOnItsWay
	case locked:
		return conflictErr("Caller Whale locked this number, so it can't move to another agency until it is unlocked.")
	case unpaid:
		return conflictErr("This number is not paid for, so it can't move to another agency. Pay for it first.")
	case ending:
		return conflictErr("This number was given back. Choose to keep it first, then move it.")
	}
	return nil
}

func logMove(ctx context.Context, tx pgx.Tx, phone, org, action, who string, byAgency bool) error {
	_, err := tx.Exec(ctx, `INSERT INTO number_log (phone_number, org_id, action, staff, by_agency) VALUES ($1, $2, $3, $4, $5)`, phone, org, action, who, byAgency)
	return err
}

// offerNumber makes the code. It is answered once and only its hash is kept; asking again makes another, and the one before stops working.
func (s *server) offerNumber(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	ask, err := readMoveAsk(w, r)
	if err != nil {
		return err
	}
	code, err := newMoveCode()
	if err != nil {
		return err
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := movable(ctx, tx, phone, ask.OrgID); err != nil {
		return err
	}
	until := s.now().Add(moveCodeLasts)
	if _, err := tx.Exec(ctx, `INSERT INTO number_moves (phone_number, org_id, code_hash, expires_at, made_by) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (phone_number) DO UPDATE SET org_id = $2, code_hash = $3, expires_at = $4, made_by = $5`, phone, ask.OrgID, moveCodeHash(code), until, ask.Staff); err != nil {
		return err
	}
	if err := logMove(ctx, tx, phone, ask.OrgID, "moving", ask.Staff, true); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone, "code": code, "expires_at": until})
	return nil
}

// keepNumber ends a code nobody used yet. Without one there is nothing to end, and that is fine.
func (s *server) keepNumber(w http.ResponseWriter, r *http.Request) error {
	phone, ctx := e164(r.PathValue("phone")), r.Context()
	ask, err := readMoveAsk(w, r)
	if err != nil {
		return err
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var going bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM number_moves m WHERE m.phone_number = n.phone_number AND m.to_org IS NOT NULL)
		FROM numbers n WHERE n.phone_number = $1 AND n.org_id = $2 FOR UPDATE`, phone, ask.OrgID).Scan(&going)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return errNotTheirNumber
	case err != nil:
		return err
	case going:
		return errOnItsWay
	}
	tag, err := tx.Exec(ctx, `DELETE FROM number_moves WHERE phone_number = $1`, phone)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		if err := logMove(ctx, tx, phone, ask.OrgID, "not_moving", ask.Staff, true); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"phone_number": phone})
	return nil
}

var codeTries perHour

// receiveNumber is the other agency typing the code in. The number counts among those its plan and payments cover.
func (s *server) receiveNumber(w http.ResponseWriter, r *http.Request) error {
	ask, err := readMoveAsk(w, r)
	if err != nil {
		return err
	}
	if !codeTries.allow(ask.OrgID, s.now()) {
		return &apiError{http.StatusTooManyRequests, "rate_limited", "Too many codes tried. Try again in an hour."}
	}
	if err := s.worksIn(r.Context(), ask.UserID, ask.OrgID); err != nil {
		return err
	}
	// The person may close the page; what was taken still arrives.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 45*time.Second)
	defer cancel()
	tx, err := s.oneAtATime(ctx) // with buying and giving, so that two at once never pass the limit
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	var phone, from string
	err = tx.QueryRow(ctx, `SELECT phone_number, org_id::text FROM number_moves WHERE code_hash = $1 AND to_org IS NULL AND expires_at > $2`, moveCodeHash(ask.Code), s.now()).Scan(&phone, &from)
	if errors.Is(err, pgx.ErrNoRows) {
		return bad("That code does not work. It may be mistyped, used or older than 7 days: ask the other agency's owner for a new one.")
	}
	if err != nil {
		return err
	}
	if from == ask.OrgID {
		return conflictErr("That is a code for one of your own numbers. The other agency's owner types it in.")
	}
	if err := movable(ctx, tx, phone, from); err != nil {
		return err
	}
	var coming int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM number_moves WHERE to_org = $1`, ask.OrgID).Scan(&coming); err != nil {
		return err
	}
	if err := room(ctx, tx, ask.OrgID, ask.Included, coming+1); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE number_moves SET to_org = $2, to_user = $3, taken_by = $4, by_agency = true, code_hash = NULL WHERE phone_number = $1`, phone, ask.OrgID, ask.UserID, ask.Staff); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.answerMove(ctx, w, phone, from)
}

// sendNumber is staff moving a number: no code, and no limit, as when they give one.
func (s *server) sendNumber(w http.ResponseWriter, r *http.Request) error {
	phone := e164(r.PathValue("phone"))
	ask, err := readMoveAsk(w, r)
	if err != nil {
		return err
	}
	if !validID(ask.ToOrg) || ask.ToOrg == ask.OrgID {
		return bad("Choose another agency for the number.")
	}
	if err := s.worksIn(r.Context(), ask.UserID, ask.ToOrg); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 45*time.Second)
	defer cancel()
	tx, err := s.oneAtATime(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err := movable(ctx, tx, phone, ask.OrgID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO number_moves (phone_number, org_id, made_by, to_org, to_user, taken_by, by_agency) VALUES ($1, $2, $3, $4, $5, $3, false)
		ON CONFLICT (phone_number) DO UPDATE SET org_id = $2, made_by = $3, to_org = $4, to_user = $5, taken_by = $3, by_agency = false, code_hash = NULL, expires_at = NULL`,
		phone, ask.OrgID, ask.Staff, ask.ToOrg, ask.UserID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.answerMove(ctx, w, phone, ask.OrgID)
}

// answerMove moves a number that was just taken, and says whether it has arrived or is still on its way.
func (s *server) answerMove(ctx context.Context, w http.ResponseWriter, phone, from string) error {
	arrived, err := s.finishMove(ctx, phone)
	if err != nil {
		log.Printf("WARN moving %s, tried again by itself: %v", maskNumber(phone), err)
	}
	status := http.StatusOK
	if !arrived {
		status = http.StatusAccepted
	}
	writeJSON(w, status, map[string]any{"phone_number": phone, "from_org": from, "arrived": arrived})
	return nil
}

// finishMove moves a number that was taken, once it is off the first agency's texting campaign. False: not yet.
func (s *server) finishMove(ctx context.Context, phone string) (bool, error) {
	to, err := s.moveNow(ctx, phone)
	if err != nil || to == "" {
		return false, err
	}
	s.registerNumber(ctx, to) // on the new agency's texting campaign, if it has one
	return true, nil
}

// moveNow answers the agency the number went to, or "" when it has to wait.
func (s *server) moveNow(ctx context.Context, phone string) (string, error) {
	var from string
	if err := s.st.db.QueryRow(ctx, `SELECT org_id::text FROM number_moves WHERE phone_number = $1 AND to_org IS NOT NULL`, phone).Scan(&from); err != nil {
		return "", err
	}
	ctx, unlock, err := s.holdRegistration(ctx, from)
	if err != nil {
		return "", err
	}
	defer unlock()
	n := textNumber{phone: phone}
	if err := s.st.db.QueryRow(ctx, `SELECT campaign_id, campaign_status FROM numbers WHERE phone_number = $1`, phone).Scan(&n.campaign, &n.status); err != nil {
		return "", err
	}
	if n.campaign != "" && !s.takeOff(ctx, n) {
		// No more texts from it, so that the registration does not put it back on meanwhile.
		_, err := s.st.db.Exec(ctx, `UPDATE numbers SET texts = false WHERE phone_number = $1`, phone)
		return "", err
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var to, user, madeBy, takenBy string
	var byAgency bool
	if err := tx.QueryRow(ctx, `SELECT to_org::text, to_user::text, made_by, taken_by, by_agency FROM number_moves WHERE phone_number = $1 AND org_id = $2 AND to_org IS NOT NULL FOR UPDATE`, phone, from).
		Scan(&to, &user, &madeBy, &takenBy, &byAgency); err != nil {
		return "", err
	}
	var limit int
	// Staff may have locked it meanwhile: then it waits. The row in number_moves goes with it (ON DELETE CASCADE).
	err = tx.QueryRow(ctx, `DELETE FROM numbers WHERE phone_number = $1 AND org_id = $2 AND locked_at IS NULL RETURNING daily_limit`, phone, from).Scan(&limit)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO numbers (phone_number, org_id, user_id, calls, texts, is_default, daily_limit, by_agency)
		VALUES ($1, $2, $3, true, true, NOT EXISTS (SELECT 1 FROM numbers WHERE org_id = $2), $4, $5)`, phone, to, user, limit, byAgency); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM number_rests WHERE phone_number = $1`, phone); err != nil {
		return "", err
	}
	if err := logMove(ctx, tx, phone, from, "moved_out", madeBy, byAgency); err != nil {
		return "", err
	}
	if err := logMove(ctx, tx, phone, to, "moved_in", takenBy, byAgency); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	log.Printf("INFO phone number %s moved from %s to %s", maskNumber(phone), from, to)
	return to, nil
}

// stopForThoseBefore keeps a lead's opt-out for the agencies that had this number before and texted the lead from it: the lead answers
// them as much as the agency that has it now (D444). The timer hands the blocks to the CRM.
func (s *server) stopForThoseBefore(ctx context.Context, tx pgx.Tx, org, number, lead, word string, reading optOutReading) error {
	rows, _ := tx.Query(ctx, `SELECT DISTINCT l.org_id::text FROM number_log l WHERE l.phone_number = $1 AND l.action = 'moved_out' AND l.org_id <> $2
		AND EXISTS (SELECT 1 FROM sms_messages m WHERE m.org_id = l.org_id AND m.to_number = $3 AND m.from_number = $1 AND m.direction = 'outgoing')`, number, org, lead)
	before, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, had := range before {
		if reading.texts {
			if _, err := tx.Exec(ctx, `INSERT INTO sms_opt_outs (org_id, phone_number, keyword) VALUES ($1, $2, $3) ON CONFLICT (org_id, phone_number) DO UPDATE SET keyword = EXCLUDED.keyword, at = now()`, had, lead, word); err != nil {
				return err
			}
		}
		if _, err := queueBlock(ctx, tx, had, "", lead, map[string]any{"calls": reading.calls, "texts": reading.texts, "note": "Replied to a number you moved to another agency: " + word}); err != nil {
			return err
		}
	}
	return nil
}

// finishMoves goes on with the numbers that wait for the carriers.
func (s *server) finishMoves(ctx context.Context) error {
	rows, _ := s.st.db.Query(ctx, `SELECT phone_number FROM number_moves WHERE to_org IS NOT NULL ORDER BY 1 LIMIT 50`)
	phones, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, phone := range phones {
		if _, err := s.finishMove(ctx, phone); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("WARN a number has not moved yet: %v", err)
		}
	}
	return ctx.Err()
}
