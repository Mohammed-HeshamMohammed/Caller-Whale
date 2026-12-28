package telnyx

// The Telnyx account's limit on calls at once (D437), one for every agency together: 10 until Telnyx's support raises it, and more
// phone numbers do not. Past it Telnyx refuses calls with SIP 403. So the calls going out are counted first, one more waits a few
// seconds for a line, and staff hear of it before the lines are full.

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	usualCallsAtOnce = 10                     // TELNYX_CALLS_AT_ONCE when it is not set, in live mode
	usualLineWait    = 10 * time.Second       // how long a call waits for a line; the CRM gives placing a call 30 seconds
	lineLook         = 500 * time.Millisecond // how often it looks
)

// refusedBeforeRinging is Telnyx's own answer to a call it does not put through: the limit, or something in the account's settings
// (its codes D1 to D29). The lead's phone never rang.
const refusedBeforeRinging = "403"

var errLinesBusy = &apiError{http.StatusServiceUnavailable, "lines_busy", "All phone lines are busy right now. Try again in a moment."}

// takeLine keeps a line for a person's call: insert makes its record, once the account has room. It waits for that until the time given.
func (s *server) takeLine(ctx context.Context, user string, until time.Time, insert func(pgx.Tx) error) error {
	for {
		took, err := s.tryLine(ctx, user, insert)
		if took || err != nil {
			return err
		}
		if !sleepUntil(ctx, until, lineLook) {
			log.Printf("WARN account_calls_high: a call found no free line, all %d are taken", s.cfg.callsAtOnce)
			return errLinesBusy
		}
	}
}

func (s *server) tryLine(ctx context.Context, user string, insert func(pgx.Tx) error) (bool, error) {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if err = s.oneCallAtATime(ctx, tx, user); err != nil {
		return false, err
	}
	going, limit := 0, s.cfg.callsAtOnce
	if limit > 0 {
		// Two calls at the same moment take turns, so they never share the last line.
		if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('telnyx:lines'))`); err != nil {
			return false, err
		}
		if going, err = s.linesTaken(ctx, tx); err != nil || going >= limit {
			return false, err
		}
	}
	if err = insert(tx); err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	// Staff's alert watches the log for these words (deploy/monitoring/alerts.mjs, calls-near-limit).
	if going++; limit > 0 && going*5 >= limit*4 {
		log.Printf("WARN account_calls_high: %d of %d calls at once", going, limit)
	}
	return true, nil
}

// linesTaken is how many calls go out on the account now, every agency's: each call to a lead, and each call passed on to a phone
// number, which is a second one. As in oneCallAtATime, one that was never answered counts only while it can still be ringing. A call's
// way to the agent's browser is not counted.
func (s *server) linesTaken(ctx context.Context, tx pgx.Tx) (n int, err error) {
	err = tx.QueryRow(ctx, `SELECT coalesce(sum((direction = 'outgoing')::int + (transfer_to <> '' AND transfer_to NOT LIKE 'sip:%')::int), 0)::int FROM calls
		WHERE report_state = 'live' AND ended_at IS NULL
			AND created_at > now() - CASE WHEN answered_at IS NULL THEN make_interval(secs => $1) ELSE interval '4 hours' END`,
		float64(s.cfg.ringSeconds+60)).Scan(&n)
	return n, err
}

// dialWhenFree dials, and asks again after 1, 2, 4... seconds while Telnyx says the account has too many calls. Any other answer, or
// none, is final: the call may have gone out.
func (s *server) dialWhenFree(ctx context.Context, until time.Time, d dialRequest) (dialAnswer, error) {
	for pause := time.Second; ; pause *= 2 {
		answer, err := s.carrier.dial(ctx, d)
		if !tooManyCalls(err) {
			return answer, err
		}
		log.Printf("WARN account_calls_high: Telnyx takes no more calls at once: %v", err)
		if !sleepUntil(ctx, until, pause) {
			return answer, err
		}
	}
}

// tooManyCalls says whether Telnyx refused a call because the account has too many: at once, or started within a second.
func tooManyCalls(err error) bool {
	var no *refusal
	if !errors.As(err, &no) {
		return false
	}
	what := strings.ToLower(no.what)
	return no.status == http.StatusTooManyRequests || strings.Contains(what, "channel limit") || strings.Contains(what, "concurrent")
}

// sleepUntil waits for d and answers true, or false at once when that would pass the time given or nobody waits any more.
func sleepUntil(ctx context.Context, until time.Time, d time.Duration) bool {
	if time.Now().Add(d).After(until) {
		return false
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// neverRang is a call Telnyx refused before the lead's phone rang. It is no attempt to reach the lead, so the CRM does not hear of it.
func (c callRow) neverRang() bool {
	return c.Direction == "outgoing" && c.AnsweredAt == nil && c.SIPCode == refusedBeforeRinging
}
