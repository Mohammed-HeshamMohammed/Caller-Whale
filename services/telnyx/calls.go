package telnyx

// Calls: dialling a lead, folding the carrier's webhooks into one record per call, acting on them (recording, voicemail drop,
// hanging up on a machine, answering an inbound call), and reporting each finished call to the CRM once.
//
// A call goes live -> (hangup) due -> [wrapup, when a person answered and the caller has not said how it went] -> reported.
// Webhooks may come twice or in any order: each is stored once by its event id, each fact keeps its first or strongest value,
// and the outcome is decided from all the facts only when the call is settled, a few seconds after its hangup.

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type callRow struct {
	ID                 string     `db:"id" json:"id"`
	OrgID              string     `db:"org_id" json:"org_id"`
	UserID             string     `db:"user_id" json:"user_id"`
	LeadID             *string    `db:"lead_id" json:"lead_id"`
	Direction          string     `db:"direction" json:"direction"`
	FromNumber         string     `db:"from_number" json:"from"`
	ToNumber           string     `db:"to_number" json:"to"`
	Route              string     `db:"route" json:"route"`
	Scenario           string     `db:"scenario" json:"scenario,omitempty"`
	CallControlID      *string    `db:"call_control_id" json:"call_control_id"`
	CallSessionID      string     `db:"call_session_id" json:"call_session_id"`
	AMDMode            string     `db:"amd_mode" json:"amd_mode"`
	Record             bool       `db:"record" json:"record"`
	VoicemailDropURL   string     `db:"voicemail_drop_url" json:"voicemail_drop_url"`
	TransferTo         string     `db:"transfer_to" json:"transfer_to"`
	InitiatedAt        *time.Time `db:"initiated_at" json:"initiated_at"`
	AnsweredAt         *time.Time `db:"answered_at" json:"answered_at"`
	EndedAt            *time.Time `db:"ended_at" json:"ended_at"`
	AMDResult          string     `db:"amd_result" json:"amd_result"`
	Greeting           string     `db:"greeting" json:"greeting"`
	HangupCause        string     `db:"hangup_cause" json:"hangup_cause"`
	HangupSource       string     `db:"hangup_source" json:"hangup_source"`
	SIPCode            string     `db:"sip_code" json:"sip_code"`
	TransferAnsweredAt *time.Time `db:"transfer_answered_at" json:"transfer_answered_at"`
	PlaybackEndedAt    *time.Time `db:"playback_ended_at" json:"playback_ended_at"`
	VoicemailDropped   bool       `db:"voicemail_dropped" json:"voicemail_dropped"`
	RecordingURL       string     `db:"recording_url" json:"recording_url"`
	RecordingStartedAt *time.Time `db:"recording_started_at" json:"recording_started_at"`
	RecordingEndedAt   *time.Time `db:"recording_ended_at" json:"recording_ended_at"`
	Disposition        string     `db:"disposition" json:"disposition"`
	CallbackAt         *time.Time `db:"callback_at" json:"callback_at"`
	Notes              string     `db:"notes" json:"notes"`
	ReportState        string     `db:"report_state" json:"report_state"`
	SettleAfter        *time.Time `db:"settle_after" json:"settle_after"`
	Attempts           int        `db:"attempts" json:"attempts"`
	Outcome            string     `db:"outcome" json:"outcome"`
	CRMStatus          string     `db:"crm_status" json:"crm_status"`
	CRMMessage         string     `db:"crm_message" json:"crm_message"`
	RecordingReported  bool       `db:"recording_reported" json:"recording_reported"`
	// Captions and the AI's suggestions on this call, and what the captions pre-selected.
	Captions         bool   `db:"captions" json:"captions"`
	Suggestions      bool   `db:"suggestions" json:"suggestions"`
	CaptionsPaused   bool   `db:"captions_paused" json:"captions_paused"`
	SuggestedOutcome string `db:"suggested_outcome" json:"suggested_outcome"`
	DNCKind          string `db:"dnc_kind" json:"dnc_kind"`
	AISummary        string `db:"ai_summary" json:"ai_summary"`
	// An incoming call: who it rang, when one of them answered, and when the caller was asked for a voicemail (call_rings; incoming.go).
	Rung            []string   `db:"-" json:"-"`
	AgentAnsweredAt *time.Time `db:"-" json:"-"`
	VoicemailAt     *time.Time `db:"-" json:"-"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

// fieldsOf names the columns a row is read from. Never SELECT *: a column a later version adds would then stop this one, while a release
// is under way or after going back to it.
func fieldsOf[T any]() string {
	var names []string
	for _, f := range reflect.VisibleFields(reflect.TypeFor[T]()) {
		if name := f.Tag.Get("db"); name != "" && name != "-" {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

var callFields = fieldsOf[callRow]()

func (c callRow) facts(now time.Time) facts {
	return facts{
		Direction: c.Direction, Answered: c.AnsweredAt != nil, Ended: c.EndedAt != nil, AMD: c.AMDResult,
		HangupCause: c.HangupCause, HangupSource: c.HangupSource, SIPCode: c.SIPCode, Transferred: c.TransferAnsweredAt != nil,
		Disposition: c.Disposition, VoicemailDropped: c.VoicemailDropped,
		TakenByPerson: c.AgentAnsweredAt != nil, WrapupTimedOut: c.ReportState == "wrapup" && c.SettleAfter != nil && !now.Before(*c.SettleAfter),
	}
}

func (c callRow) ccid() string {
	if c.CallControlID == nil {
		return ""
	}
	return *c.CallControlID
}

// shown is a call as the phone service answers it to anyone: a lead's number, and any number that called in, keep the last four digits.
// Who may see the whole number is the CRM's to say (D163): on the lead's own page, while it rings (ringing) and in the call log (typedCalls).
func (c callRow) shown() callRow {
	if c.Direction == "incoming" {
		c.FromNumber = maskedNumber(c.FromNumber)
	} else if c.LeadID != nil {
		c.ToNumber = maskedNumber(c.ToNumber)
	}
	return c
}

func (s *server) loadCall(ctx context.Context, q pgx.Tx, where string, args ...any) (*callRow, error) {
	db := queryer(s.st.db)
	if q != nil {
		db = q
	}
	rows, err := db.Query(ctx, `SELECT `+callFields+` FROM calls WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	c, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[callRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err == nil && c.Direction == "incoming" {
		// Asked after the call itself: once its lock is held, what the event before this one wrote is there.
		if err = db.QueryRow(ctx, `SELECT rung, agent_answered_at, voicemail_at FROM call_rings WHERE call_id = $1`, c.ID).Scan(&c.Rung, &c.AgentAnsweredAt, &c.VoicemailAt); errors.Is(err, pgx.ErrNoRows) {
			err = nil // nobody was rung yet
		}
	}
	return &c, err
}

// ------------------------------------------------------------------------------------------------------------- dialling

type dialAsk struct {
	LeadID           string `json:"lead_id"`
	Phone            string `json:"phone"` // instead of a lead: a number typed on the dial pad (dial_pad.go)
	From             string `json:"from"`
	DetectMachine    *bool  `json:"detect_machine"` // default true: the dialer skips machines
	Record           bool   `json:"record"`
	VoicemailDropURL string `json:"voicemail_drop_url"`
	Scenario         string `json:"scenario"` // simulate mode only
	// One of the agency's recorded voicemail messages, instead of an address (D278).
	VoicemailDropID string `json:"voicemail_drop_id"`
}

func (s *server) placeCall(ctx context.Context, sc scope, ask dialAsk) (*callRow, error) {
	if !sc.can("call") {
		return nil, forbidden("Your role does not allow calls.")
	}
	// Only someone Taking calls places one (D427): Break, Meeting and Off do not. Someone who never chose a status is not stopped.
	if err := s.takingCalls(ctx, sc); err != nil {
		return nil, err
	}
	lead, err := s.whoToCall(ctx, sc, &ask)
	if err != nil {
		return nil, err
	}
	if !lead.MayCall {
		return nil, conflictErr(lead.Reason)
	}
	to := e164(lead.Phone)
	if to == "" {
		return nil, conflictErr("The lead's phone number is not a number that can be dialled.")
	}
	if !numberAllowed(to, s.cfg.allowedPrefixes) {
		return nil, conflictErr("Calls to this country are switched off.")
	}
	if err := s.withinCaps(ctx, sc, lead, to); err != nil {
		return nil, err
	}
	if lead.CallsAtOnce > 0 {
		var live int
		if err := s.st.db.QueryRow(ctx, `SELECT count(*) FROM calls WHERE org_id = $1 AND report_state = 'live' AND ended_at IS NULL AND created_at > now() - interval '4 hours'`, sc.orgID).Scan(&live); err != nil {
			return nil, err
		}
		if live >= lead.CallsAtOnce {
			return nil, conflictErr("Your agency already has as many calls going as it may.")
		}
	}
	// Only inside the hours leads may be called (D151), from the number the lead knows or their team's (D116, D117).
	if err := s.mayContactNow(ctx, sc.orgID, to); err != nil {
		return nil, err
	}
	// Within the lead's team's, the person's and the agency's budgets.
	if err := s.mayUse(ctx, sc.orgID, sc.userID, lead, "minutes"); err != nil {
		return nil, err
	}
	from, err := s.numberFor(ctx, sc, lead, ask.From, "calls")
	if err != nil {
		return nil, err
	}
	if ask.VoicemailDropID != "" {
		if ask.VoicemailDropURL, err = s.dropURL(ctx, sc.orgID, ask.VoicemailDropID); err != nil {
			return nil, err
		}
	}
	// Recording the owner switched on for the agency or the lead's team (D276).
	recordOn, err := s.recordingOn(ctx, sc.orgID, lead.TeamID)
	if err != nil {
		return nil, err
	}
	ask.Record = ask.Record || recordOn
	if ask.VoicemailDropURL != "" && !strings.HasPrefix(ask.VoicemailDropURL, "https://") {
		return nil, bad("voicemail_drop_url must be an https address of the recording to play.")
	}
	amd := ""
	if ask.DetectMachine == nil || *ask.DetectMachine {
		amd = s.amd(ctx)
		if ask.VoicemailDropURL != "" && amd == "detect" { // ours and premium always hear the beep
			amd = "detect_beep" // the message must start after the beep
		}
	}
	scenario := ""
	if s.cfg.simulate {
		scenario = strings.TrimSpace(ask.Scenario)
	}
	id := newUUID()
	until := time.Now().Add(s.cfg.lineWait)
	if err = s.takeLine(ctx, sc.orgID, sc.userID, until, func(tx pgx.Tx) error {
		// Captions when the agency requires them or the AI's suggestions are on for this person (D148).
		_, err := tx.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, lead_id, direction, from_number, to_number, route, scenario, amd_mode, record, voicemail_drop_url,
				captions, suggestions)
			VALUES ($1, $2, $3, $4, 'outgoing', $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
			id, sc.orgID, sc.userID, optional(ask.LeadID), from, to, s.route(), scenario, amd, ask.Record || s.cfg.recordCalls, ask.VoicemailDropURL,
			lead.CaptionsRequired || lead.AISuggestions, lead.AISuggestions)
		return err
	}); err != nil {
		return nil, err
	}
	if amd == amdOwn {
		amd = "" // nothing is asked of Telnyx
	}
	answer, err := s.dialWhenFree(ctx, until, dialRequest{From: from, To: to, ClientState: id, AMD: amd, TimeoutSecs: s.cfg.ringSeconds, TimeLimitSecs: timeLimit(to), Scenario: scenario})
	if err != nil {
		log.Printf("WARN dial %s: %v", id, err)
		full, sip, write := tooManyCalls(err), "", ctx
		if full {
			// It counts as no call of the number's, and holds no line, also when the caller stopped waiting.
			sip, write = refusedBeforeRinging, context.WithoutCancel(ctx)
		}
		_, _ = s.st.db.Exec(write, `UPDATE calls SET report_state = 'skipped', crm_message = $2, sip_code = $3, updated_at = now() WHERE id = $1`, id, "The carrier refused the call.", sip)
		if full {
			return nil, errLinesBusy
		}
		return nil, carrierErr(err, "The carrier did not place the call. Try again in a moment.")
	}
	// A webhook may have come first and set these from the call's client state: keep whatever is there.
	if _, err = s.st.db.Exec(ctx, `UPDATE calls SET call_control_id = coalesce(call_control_id, $2),
			call_session_id = CASE WHEN call_session_id = '' THEN $3 ELSE call_session_id END, updated_at = now() WHERE id = $1`,
		id, answer.CallControlID, answer.CallSessionID); err != nil {
		return nil, err
	}
	return s.loadCall(ctx, nil, `id = $1`, id)
}

// timeLimit is how long a call, or the leg it is transferred to, may last before Telnyx ends it, in seconds: 4 hours, or 30 minutes to a
// number outside +1, which costs many times more a minute. The CRM's dial pad says so (callLimitNote in apps/crm/src/dialer.ts).
func timeLimit(to string) int {
	if strings.HasPrefix(to, "+") && !strings.HasPrefix(to, "+1") {
		return 30 * 60
	}
	return 4 * 3600
}

// oneCallAtATime refuses a call to someone who has one going, so two tabs, or a click sent twice, never ring two leads for one person.
// The lock makes two at the same moment take turns. A call handed to someone else is no longer theirs. One that was never answered
// counts only while it can still be ringing, so a lost event from the carrier does not stop the person for long.
func (s *server) oneCallAtATime(ctx context.Context, tx pgx.Tx, user string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('dial:' || $1))`, user); err != nil {
		return err
	}
	var going bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM calls WHERE user_id = $1 AND direction = 'outgoing' AND report_state = 'live'
			AND ended_at IS NULL AND transfer_to = ''
			AND created_at > now() - CASE WHEN answered_at IS NULL THEN make_interval(secs => $2) ELSE interval '4 hours' END)`,
		user, float64(s.cfg.ringSeconds+60)).Scan(&going); err != nil {
		return err
	}
	if going {
		return conflictErr("You already have a call going. Hang it up first.")
	}
	return nil
}

// callerID is the number a call or text goes out from: the one asked for if it is the workspace's, else the person's own,
// else the workspace's first, else TELNYX_FROM_NUMBER.
func (s *server) callerID(ctx context.Context, sc scope, asked, kind string) (string, error) {
	var from string
	err := s.st.db.QueryRow(ctx, `SELECT phone_number FROM numbers WHERE org_id = $1 AND `+kind+`
		ORDER BY (phone_number = $3) DESC, (user_id = $2) DESC, created_at LIMIT 1`, sc.orgID, sc.userID, e164(asked)).Scan(&from)
	if errors.Is(err, pgx.ErrNoRows) {
		if s.cfg.fromNumber == "" {
			return "", conflictErr("This workspace has no phone number yet.")
		}
		return s.cfg.fromNumber, nil
	}
	return from, err
}

func (s *server) route() string {
	if s.cfg.simulate {
		return "telnyx-sim"
	}
	return "telnyx"
}

// ------------------------------------------------------------------------------------------------------------- webhooks

// callEvent folds one call webhook into its call. It answers the call it belongs to (nil when none does) and whether this
// event was new; a repeat changes nothing.
func (s *server) callEvent(ctx context.Context, ev event) (*callRow, bool, error) {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)
	ccid := ev.str("call_control_id")
	state := ev.clientState()
	ourID, leg, _ := strings.Cut(state, ":")
	if !validID(ourID) {
		ourID, leg = "", ""
	}
	leg, person, _ := strings.Cut(leg, ":") // "agent:<who it rings>" for an incoming call
	var call *callRow
	if leg == "" && ccid != "" {
		if call, err = s.loadCall(ctx, tx, `call_control_id = $1 FOR UPDATE`, ccid); err != nil {
			return nil, false, err
		}
	}
	if call == nil && ourID != "" {
		if call, err = s.loadCall(ctx, tx, `id = $1 FOR UPDATE`, ourID); err != nil {
			return nil, false, err
		}
	}
	if call == nil && leg == "" && ev.str("direction") == "incoming" {
		if call, err = s.inboundCall(ctx, tx, ev); err != nil {
			return nil, false, err
		}
	}
	var callID *string
	if call != nil {
		callID = &call.ID
	}
	raw, _ := json.Marshal(ev)
	tag, err := tx.Exec(ctx, `INSERT INTO webhook_events (id, event_type, occurred_at, call_id, payload) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
		ev.ID, ev.EventType, ev.OccurredAt, callID, raw)
	if err != nil {
		return nil, false, err
	}
	if tag.RowsAffected() == 0 || call == nil {
		return call, false, tx.Commit(ctx)
	}
	at := ev.OccurredAt
	if at.IsZero() {
		at = s.now()
	}
	upd := func(sql string, args ...any) {
		if err == nil {
			_, err = tx.Exec(ctx, `UPDATE calls SET `+sql+`, updated_at = now() WHERE id = $1`, append([]any{call.ID}, args...)...)
		}
	}
	if leg == "" && ccid != "" {
		upd(`call_control_id = coalesce(call_control_id, $2), call_session_id = CASE WHEN call_session_id = '' THEN $3 ELSE call_session_id END`, ccid, ev.str("call_session_id"))
	}
	switch ev.EventType {
	case "call.initiated":
		if leg == "" {
			upd(`initiated_at = least(coalesce(initiated_at, $2), $2)`, at)
		}
	case "call.answered":
		if leg == "transfer" {
			upd(`transfer_answered_at = least(coalesce(transfer_answered_at, $2), $2)`, at)
		} else if leg == "agent" && call.Direction == "incoming" {
			upd(`user_id = coalesce($2, user_id)`, optional(person))
			if err == nil {
				_, err = tx.Exec(ctx, `INSERT INTO call_rings (call_id, agent_answered_at) VALUES ($1, $2)
					ON CONFLICT (call_id) DO UPDATE SET agent_answered_at = least(call_rings.agent_answered_at, EXCLUDED.agent_answered_at)`, call.ID, at)
			}
		} else if leg == "" {
			upd(`answered_at = least(coalesce(answered_at, $2), $2), initiated_at = least(coalesce(initiated_at, $2), $2)`, at)
		}
	case "call.machine.detection.ended", "call.machine.premium.detection.ended":
		result := amdResult(ev.str("result"))
		// A sure answer is never replaced by an unsure one.
		upd(`amd_result = CASE WHEN amd_result IN ('human', 'machine', 'fax', 'silence') AND $2 = 'not_sure' THEN amd_result ELSE $2 END`, result)
	case "call.machine.greeting.ended", "call.machine.premium.greeting.ended":
		upd(`greeting = CASE WHEN greeting = 'beep_detected' THEN greeting ELSE $2 END`, ev.str("result"))
	case "call.playback.ended":
		upd(`playback_ended_at = coalesce(playback_ended_at, $2), voicemail_dropped = voicemail_dropped OR voicemail_drop_url <> ''`, at)
	case "call.recording.saved":
		url := recordingURL(ev)
		upd(`recording_url = CASE WHEN recording_url = '' THEN $2 ELSE recording_url END, recording_started_at = coalesce(recording_started_at, $3),
			recording_ended_at = coalesce(recording_ended_at, $4)`, url, ev.time("recording_started_at"), ev.time("recording_ended_at"))
	case "call.hangup":
		if leg == "" {
			end := at
			if t := ev.time("end_time"); t != nil {
				end = *t
			}
			upd(`ended_at = coalesce(ended_at, $2), hangup_cause = CASE WHEN hangup_cause = '' THEN $3 ELSE hangup_cause END,
				hangup_source = CASE WHEN hangup_source = '' THEN $4 ELSE hangup_source END, sip_code = CASE WHEN sip_code = '' THEN $5 ELSE sip_code END,
				initiated_at = coalesce(initiated_at, $6),
				report_state = CASE WHEN report_state = 'live' THEN 'due' ELSE report_state END,
				settle_after = CASE WHEN report_state = 'live' THEN $7::timestamptz ELSE settle_after END`,
				end, ev.str("hangup_cause"), ev.str("hangup_source"), ev.str("sip_hangup_cause"), ev.time("start_time"), s.now().Add(s.cfg.settleDelay))
		}
	}
	if err != nil {
		return nil, false, err
	}
	if call, err = s.loadCall(ctx, tx, `id = $1`, call.ID); err != nil {
		return nil, false, err
	}
	return call, true, tx.Commit(ctx)
}

// inboundCall makes the record for a call to one of a workspace's numbers. An unknown number is not ours: nil.
func (s *server) inboundCall(ctx context.Context, tx pgx.Tx, ev event) (*callRow, error) {
	to, from := e164(ev.phone("to")), e164(ev.phone("from"))
	var org, user string
	err := tx.QueryRow(ctx, `SELECT org_id::text, user_id::text FROM numbers WHERE phone_number = $1 AND calls`, to).Scan(&org, &user)
	if errors.Is(err, pgx.ErrNoRows) {
		log.Printf("WARN inbound call to %s, which no workspace has", maskNumber(to))
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	id := newUUID()
	if _, err = tx.Exec(ctx, `INSERT INTO calls (id, org_id, user_id, direction, from_number, to_number, route, call_control_id, call_session_id)
		VALUES ($1, $2, $3, 'incoming', $4, $5, $6, $7, $8) ON CONFLICT (call_control_id) DO NOTHING`,
		id, org, user, from, to, s.route(), ev.str("call_control_id"), ev.str("call_session_id")); err != nil {
		return nil, err
	}
	return s.loadCall(ctx, tx, `call_control_id = $1 FOR UPDATE`, ev.str("call_control_id"))
}

func amdResult(r string) string {
	switch r {
	case "human", "human_residence", "human_business":
		return "human"
	case "machine":
		return "machine"
	case "silence":
		return "silence"
	case "fax_detected", "fax":
		return "fax"
	}
	return "not_sure"
}

func recordingURL(ev event) string {
	for _, name := range []string{"recording_urls", "public_recording_urls"} {
		if m, ok := ev.Payload[name].(map[string]any); ok {
			for _, f := range []string{"mp3", "wav"} {
				if u, _ := m[f].(string); u != "" {
					return u
				}
			}
		}
	}
	return ""
}

// react does what a new event asks of the dialer. It runs after the event is saved; a failed command is logged, and the call
// still settles from what the carrier reports.
func (s *server) react(ctx context.Context, ev event, c *callRow) {
	leg := ""
	if _, l, ok := strings.Cut(ev.clientState(), ":"); ok {
		leg, _, _ = strings.Cut(l, ":")
	}
	do := func(action string, body map[string]any) {
		if err := s.carrier.action(ctx, ev.str("call_control_id"), action, body); err != nil {
			log.Printf("WARN call %s: %s: %v", c.ID, action, err)
		}
	}
	live := c.EndedAt == nil
	// Captions and our own voicemail detection: started on the answered call.
	if ev.EventType == "call.answered" && leg == "" && live {
		captions, own := c.Captions && !c.CaptionsPaused, c.AMDMode == amdOwn
		if captions || own {
			if err := s.startStream(ctx, c, captions, own); err != nil {
				log.Printf("WARN call %s: its audio is not heard: %v", c.ID, err)
				if own {
					defer s.ownFailed(ctx, c, "no stream")
				}
			} else if own && !s.cfg.noTimers {
				time.AfterFunc(ownAnswerWait, func() { s.ownOverdue(c.ID) })
			}
		}
	}
	if strings.HasSuffix(ev.EventType, "streaming.failed") && live && c.AMDMode == amdOwn && c.AMDResult == "" {
		s.ownFailed(ctx, c, "the stream failed")
	}
	switch {
	case ev.EventType == "call.initiated" && c.Direction == "incoming" && leg == "" && live:
		do("answer", map[string]any{"client_state": base64.StdEncoding.EncodeToString([]byte(c.ID))})
	case ev.EventType == "call.answered" && leg == "" && live && c.Direction == "outgoing" && c.Record:
		// The lead hears that the call is recorded before it is (D276; the wording per state is the lawyer's).
		do("speak", map[string]any{"payload": recordingNotice, "voice": "female", "service_level": "basic", "language": "en-US"})
		do("record_start", map[string]any{"format": "mp3", "channels": "single"})
	case ev.EventType == "call.answered" && leg == "" && live && c.Direction == "incoming":
		s.takeIncoming(ctx, c)
	case ev.EventType == "call.speak.ended" && leg == "" && live && c.Direction == "incoming" && c.Record && len(c.Rung) == 0 && c.VoicemailAt == nil:
		s.ringNext(ctx, c) // the caller has heard that the call may be recorded
	case ev.EventType == "call.answered" && leg == "agent" && live && c.Direction == "incoming" && c.Record:
		// From when the two of them talk, on the caller's own leg: it goes on when the call is passed to someone else.
		if err := s.carrier.action(ctx, c.ccid(), "record_start", map[string]any{"format": "mp3", "channels": "single"}); err != nil {
			log.Printf("WARN call %s: recording it: %v", c.ID, err)
		}
	case ev.EventType == "call.hangup" && leg == "agent" && live && c.Direction == "incoming" && c.AgentAnsweredAt == nil && c.VoicemailAt == nil:
		s.ringNext(ctx, c) // they did not pick up, or declined
	case ev.EventType == "call.speak.ended" && leg == "" && live && c.VoicemailAt != nil:
		s.recordVoicemail(ctx, c)
	case ev.EventType == "call.recording.saved" && leg == "" && live && c.VoicemailAt != nil:
		do("hangup", nil) // the voicemail reached its longest
	case strings.HasSuffix(ev.EventType, "detection.ended") && live && c.AMDResult == "machine" && c.VoicemailDropURL == "":
		do("hangup", nil) // the auto dialer skips machines
	case strings.HasSuffix(ev.EventType, "greeting.ended") && live && c.AMDResult == "machine" && c.VoicemailDropURL != "" && c.PlaybackEndedAt == nil:
		do("playback_start", map[string]any{"audio_url": c.VoicemailDropURL})
	case ev.EventType == "call.playback.ended" && live:
		do("hangup", nil)
	case ev.EventType == "call.hangup" && leg == "":
		s.settleSoon(c.ID)
	case ev.EventType == "call.recording.saved" && c.ReportState == "reported" && !c.RecordingReported && c.RecordingURL != "":
		s.reportRecording(ctx, c)
	}
	// Someone answered a call the caller placed: connect the caller's browser phone at once. Machine detection, Telnyx's or ours, and
	// the captions listen beside the call and never hold it up: nobody who answers waits in silence for them. When a machine is heard,
	// the call is ended (above), so the caller may hear a voicemail's first seconds.
	if c.Direction == "outgoing" && leg == "" && live && c.TransferTo == "" && ev.EventType == "call.answered" {
		username := s.sipUser(ctx, c.UserID)
		if username == "" {
			log.Printf("WARN call %s: the caller has no browser phone login, so nobody hears the lead", c.ID)
			return
		}
		do("transfer", map[string]any{"to": "sip:" + username + "@sip.telnyx.com", "target_leg_client_state": base64.StdEncoding.EncodeToString([]byte(c.ID + ":agent"))})
	}
}

// ------------------------------------------------------------------------------------------------------------- the person's part

func (s *server) hangupCall(ctx context.Context, sc scope, id string) (*callRow, error) {
	c, err := s.ownCall(ctx, sc, id)
	if err != nil {
		return nil, err
	}
	if c.EndedAt == nil && c.ccid() != "" {
		if err = s.carrier.action(ctx, c.ccid(), "hangup", nil); err != nil {
			log.Printf("WARN hanging up call %s: %v", id, err)
			return nil, carrierErr(err, "The carrier did not end the call. Try again in a moment.")
		}
	}
	return c, nil
}

func (s *server) transferCall(ctx context.Context, sc scope, id, to string) (*callRow, error) {
	c, err := s.ownCall(ctx, sc, id)
	if err != nil {
		return nil, err
	}
	// The agency pays for the transferred leg: a number passes the same country and premium-rate check as a call it places, and a
	// sip: address is the browser phone of someone in the workspace, never one elsewhere.
	target := e164(to)
	if strings.HasPrefix(to, "sip:") {
		target = ""
		if login, ok := strings.CutSuffix(strings.TrimPrefix(to, "sip:"), "@sip.telnyx.com"); ok && login != "" {
			var user string
			_ = s.st.db.QueryRow(ctx, `SELECT user_id::text FROM agent_credentials WHERE sip_username = $1`, login).Scan(&user)
			if user != "" {
				if g, err := s.rules.grant(ctx, user, sc.orgID, false); err == nil && g.Allowed {
					target = to
				}
			}
		}
		if target == "" {
			return nil, bad("Transfer to the browser phone of someone in this workspace (sip:login@sip.telnyx.com) or to a phone number.")
		}
	} else if target != "" && !numberAllowed(target, s.cfg.allowedPrefixes) {
		return nil, conflictErr("Calls to this number are switched off: transfers go to the same places calls may.")
	}
	if target == "" {
		return nil, bad("Transfer to a phone number or a sip: address.")
	}
	if c.EndedAt != nil || c.AnsweredAt == nil {
		return nil, conflictErr("Only a call in progress can be transferred.")
	}
	if _, err = s.st.db.Exec(ctx, `UPDATE calls SET transfer_to = $2, updated_at = now() WHERE id = $1`, c.ID, target); err != nil {
		return nil, err
	}
	if err = s.carrier.action(ctx, c.ccid(), "transfer", map[string]any{"to": target, "from": c.FromNumber, "time_limit_secs": timeLimit(target),
		"target_leg_client_state": base64.StdEncoding.EncodeToString([]byte(c.ID + ":transfer"))}); err != nil {
		log.Printf("WARN transferring call %s: %v", id, err)
		return nil, carrierErr(err, "The carrier did not transfer the call. Try again in a moment.")
	}
	return s.loadCall(ctx, nil, `id = $1`, c.ID)
}

type wrapAsk struct {
	Outcome    string `json:"outcome"`
	CallbackAt string `json:"callback_at"`
	Notes      string `json:"notes"`
	// With "Do not call": agency (default), or anyone when the lead wants no calls from anyone, confirmed by the agent (D351).
	DNCKind string `json:"dnc_kind"`
}

// wrapUp is the person saying how a call went. "auto" means "use what the carrier said". It can come before the hangup, and after the
// call was logged without them (wrapUpLogged).
func (s *server) wrapUp(ctx context.Context, sc scope, id string, ask wrapAsk) (*callRow, error) {
	c, err := s.ownCall(ctx, sc, id)
	if err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(ask.Notes) > 20000 {
		return nil, bad("A call note is up to 20,000 characters.")
	}
	label := validDisposition(ask.Outcome)
	if strings.EqualFold(ask.Outcome, "auto") {
		label = "auto"
	}
	if label == "" {
		return nil, bad(fmt.Sprintf("Choose one of: %s, or auto.", strings.Join(dispositions, ", ")))
	}
	var callback *time.Time
	if label == "Callback" {
		t, err := time.Parse(time.RFC3339, ask.CallbackAt)
		if err != nil {
			return nil, bad("A callback needs a time (callback_at, like 2026-11-16T15:00:00-05:00).")
		}
		callback = &t
	}
	switch ask.DNCKind {
	case "", "agency", "anyone", "complainer":
	default:
		return nil, bad("dnc_kind is agency, anyone or complainer.")
	}
	// Asked in the same step: the call may be logged between reading it above and saving this.
	saved, err := s.st.db.Exec(ctx, `UPDATE calls SET disposition = $2, callback_at = $3, notes = $4,
			dnc_kind = CASE WHEN $2 = 'Do not call' THEN $6 ELSE dnc_kind END,
			settle_after = CASE WHEN report_state IN ('due', 'wrapup') THEN $5::timestamptz ELSE settle_after END,
			report_state = CASE WHEN report_state = 'wrapup' THEN 'due' ELSE report_state END, updated_at = now()
		WHERE id = $1 AND report_state NOT IN ('reported', 'failed', 'skipped')`,
		c.ID, label, callback, strings.TrimSpace(ask.Notes), s.now(), ask.DNCKind)
	if err != nil {
		return nil, err
	}
	if saved.RowsAffected() == 0 {
		return s.wrapUpLogged(ctx, sc, c.ID, label, ask)
	}
	if c.EndedAt != nil {
		s.settleCall(ctx, c.ID)
	}
	return s.loadCall(ctx, nil, `id = $1`, c.ID)
}

// wrapUpLogged answers someone who says how a call went after it was logged: an unanswered call is within seconds, an answered one when
// the wrap-up time runs out. Leaving it to the carrier, or saying what was logged, changes nothing and is no mistake. "Do not call" is
// kept however late it comes. Any other outcome is refused: the CRM has the call already.
func (s *server) wrapUpLogged(ctx context.Context, sc scope, id, label string, ask wrapAsk) (*callRow, error) {
	c, err := s.loadCall(ctx, nil, `id = $1`, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, notFound("No such call.")
	}
	if label == "auto" || (label == c.Outcome && c.ReportState != "failed") {
		return c, nil
	}
	if label != "Do not call" {
		return nil, conflictErr("This call is already logged.")
	}
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	// The outcome of a lead's call stays what the CRM logged; a call to a typed number is only here.
	if _, err = tx.Exec(ctx, `UPDATE calls SET disposition = $2, dnc_kind = $3, outcome = CASE WHEN lead_id IS NULL THEN $2 ELSE outcome END, updated_at = now() WHERE id = $1`,
		c.ID, label, ask.DNCKind); err != nil {
		return nil, err
	}
	number, err := queueAskedOnCall(ctx, tx, c, sc.userID, ask.DNCKind, strings.TrimSpace(ask.Notes))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.sendAskedOnCall(ctx, c, number)
	return s.loadCall(ctx, nil, `id = $1`, c.ID)
}

// queueAskedOnCall puts the number of someone who asked for no more calls on its way to the agency's do-not-call list, marked by user.
func queueAskedOnCall(ctx context.Context, tx pgx.Tx, c *callRow, user, kind, notes string) (string, error) {
	number := c.ToNumber
	if c.Direction == "incoming" {
		number = c.FromNumber
	}
	_, err := queueBlock(ctx, tx, c.OrgID, user, number, map[string]any{"calls": true, "texts": true, "asked_on_call": true, "kind": kind, "note": truncate(notes, 500)})
	return number, err
}

func (s *server) sendAskedOnCall(ctx context.Context, c *callRow, number string) {
	if err := s.sendBlocks(ctx, c.OrgID, number); err != nil {
		log.Printf("WARN call %s: the do-not-call request waits for the CRM: %v", c.ID, err)
	}
}

// seenCall is a call this person may read: their own, any for someone who sees the whole agency, and the lead's for someone who sees a
// team's or a list's leads (they go by the lead, never by seeing some other team).
func (s *server) seenCall(ctx context.Context, sc scope, id string) (*callRow, error) {
	c, _, err := s.reachCall(ctx, sc, id)
	return c, err
}

// ownCall is a call this person may act on (end it, transfer it, say how it went): their own, or one of a lead they manage.
func (s *server) ownCall(ctx context.Context, sc scope, id string) (*callRow, error) {
	c, rank, err := s.reachCall(ctx, sc, id)
	if err != nil {
		return nil, err
	}
	if c.UserID != sc.userID && !sc.runsAgency() && rankOrder[rank] < rankOrder["deputy"] {
		return nil, forbidden("Only the person on this call, their team lead, an admin or the owner does that.")
	}
	return c, nil
}

// reachCall is a call and, for a lead of a team or a list this person sees, their rank over it.
func (s *server) reachCall(ctx context.Context, sc scope, id string) (*callRow, string, error) {
	if !validID(id) {
		return nil, "", notFound("No such call.")
	}
	c, err := s.loadCall(ctx, nil, `id = $1 AND org_id = $2`, id, sc.orgID)
	if err != nil {
		return nil, "", err
	}
	if c == nil {
		return nil, "", notFound("No such call.")
	}
	if c.UserID == sc.userID || slices.Contains(sc.scopes, "organization") {
		return c, "", nil
	}
	if !sc.wide() || c.LeadID == nil {
		return nil, "", notFound("No such call.")
	}
	lead, err := s.crm.lead(ctx, sc.orgID, sc.userID, *c.LeadID)
	var refused errCRMRefused
	if errors.As(err, &refused) {
		return nil, "", notFound("No such call.")
	}
	if err != nil {
		return nil, "", err
	}
	return c, lead.Rank, nil
}

// ------------------------------------------------------------------------------------------------------------- settling

// settleSoon settles a call once its settle delay has passed; the periodic sweep catches any it misses.
func (s *server) settleSoon(id string) {
	if s.cfg.noTimers {
		return
	}
	if s.cfg.settleDelay <= 0 {
		s.settleCall(context.Background(), id)
		return
	}
	time.AfterFunc(s.cfg.settleDelay+50*time.Millisecond, func() { s.settleCall(context.Background(), id) })
}

func (s *server) settleDue(ctx context.Context) {
	rows, err := s.st.db.Query(ctx, `SELECT id::text FROM calls WHERE report_state IN ('due', 'wrapup') AND settle_after <= $1 ORDER BY settle_after LIMIT 100`, s.now())
	if err != nil {
		log.Printf("ERROR settle: %v", err)
		return
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		log.Printf("ERROR settle: %v", err)
		return
	}
	for _, id := range ids {
		s.settleCall(ctx, id)
	}
}

func (s *server) settlePeriodically(ctx context.Context) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.settleDue(ctx)
		}
	}
}

// settling holds a place for each call being settled now; settleWait is how long one waits for a place.
var settling = make(chan struct{}, 4)

const settleWait = 5 * time.Second

// settleCall decides a finished call's outcome and logs it in the CRM. One copy works on a call at a time (the row lock);
// the CRM's operation id is the call id, so even a report sent twice is logged once.
func (s *server) settleCall(ctx context.Context, id string) {
	// Settling keeps a database connection while the CRM answers. A few at a time: when the CRM is slow, the rest wait here without
	// one, and calls go on. One that waits too long is taken by a later pass of settleDue.
	wait := time.NewTimer(settleWait)
	defer wait.Stop()
	select {
	case settling <- struct{}{}:
		defer func() { <-settling }()
	case <-wait.C:
		return
	case <-ctx.Done():
		return
	}
	if err := s.settle(ctx, id); err != nil {
		log.Printf("ERROR settle call %s: %v", id, err)
	}
}

func (s *server) settle(ctx context.Context, id string) error {
	tx, err := s.st.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	c, err := s.loadCall(ctx, tx, `id = $1 AND report_state IN ('due', 'wrapup') AND settle_after <= $2 FOR UPDATE SKIP LOCKED`, id, s.now())
	if err != nil || c == nil {
		return err
	}
	set := func(sql string, args ...any) error {
		_, err := tx.Exec(ctx, `UPDATE calls SET `+sql+`, updated_at = now() WHERE id = $1`, append([]any{c.ID}, args...)...)
		return err
	}
	if c.neverRang() {
		log.Printf("WARN call %s: Telnyx refused it before it rang (%s %s)", c.ID, c.SIPCode, c.HangupCause)
		if err = set(`report_state = 'skipped', crm_message = $2`, "The phone company refused the call before it rang: not logged on a lead"); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	f := c.facts(s.now())
	label, wait := classify(f)
	if wait {
		if c.ReportState == "due" {
			if err = set(`report_state = 'wrapup', settle_after = $2`, s.now().Add(s.cfg.wrapup)); err != nil {
				return err
			}
		}
		return tx.Commit(ctx)
	}
	if label == "" {
		if err = set(`report_state = 'skipped', crm_message = $2`, reason(f)+": not logged on a lead"); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if c.Direction == "incoming" {
		if err := s.foundCaller(ctx, tx, c); err != nil && c.Attempts < 30 {
			log.Printf("WARN call %s: the CRM did not say who called (attempt %d): %v", c.ID, c.Attempts+1, err)
			if err = set(`attempts = attempts + 1, settle_after = $2, outcome = $3, crm_message = $4`, s.now().Add(retryWait(c.Attempts)), label, err.Error()); err != nil {
				return err
			}
			return tx.Commit(ctx)
		}
	}
	lead := ""
	if c.LeadID != nil {
		lead = *c.LeadID
	} else {
		return s.settleTyped(ctx, tx, c, label)
	}
	payload := s.callPayload(c, f, label, lead)
	answer, err := s.crm.recordCall(ctx, c.OrgID, c.UserID, c.ID, payload)
	var refused errCRMRefused
	switch {
	case errors.As(err, &refused):
		err = set(`report_state = 'failed', outcome = $2, crm_status = 'refused', crm_message = $3`, label, refused.message)
	case err != nil:
		// The CRM is away: try again later, less often each time, and give up after a day.
		wait := retryWait(c.Attempts)
		state := "due"
		if c.Attempts >= 30 {
			state = "failed"
		}
		log.Printf("WARN call %s: the CRM did not take the report (attempt %d): %v", c.ID, c.Attempts+1, err)
		err = set(`report_state = $2, attempts = attempts + 1, settle_after = $3, outcome = $4, crm_message = $5`, state, s.now().Add(wait), label, err.Error())
	case answer.Status == "applied" || answer.Status == "duplicate":
		err = set(`report_state = 'reported', outcome = $2, crm_status = $3, crm_message = '', recording_reported = recording_url <> ''`, label, answer.Status)
	default:
		err = set(`report_state = 'failed', outcome = $2, crm_status = $3, crm_message = $4`, label, answer.Status, answer.Message)
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	// The talk time is charged to the lead's team and the caller, once.
	s.chargeCall(ctx, c)
	return nil
}

// retryWait is how long a call waits for the CRM before it is tried again: longer each time, up to an hour.
func retryWait(attempts int) time.Duration {
	return min(time.Hour, time.Duration(1<<min(attempts, 12))*5*time.Second)
}

// settleTyped finishes a call to or from a number that is not a lead (dial_pad.go): there is no lead to log it on, so it stays here, and the
// CRM's call log reads it from here (typedCalls). When the
// person asked for no more calls, their number goes on the agency's do-not-call list, which waits here while the CRM is away.
func (s *server) settleTyped(ctx context.Context, tx pgx.Tx, c *callRow, label string) error {
	if _, err := tx.Exec(ctx, `UPDATE calls SET report_state = 'skipped', outcome = $2, crm_message = 'The number is not a lead', updated_at = now() WHERE id = $1`, c.ID, label); err != nil {
		return err
	}
	block, number := label == "Do not call", ""
	if block {
		var err error
		if number, err = queueAskedOnCall(ctx, tx, c, c.UserID, c.DNCKind, c.Notes); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if block {
		s.sendAskedOnCall(ctx, c, number)
	}
	s.chargeCall(ctx, c)
	return nil
}

// callPayload is the CRM's call.record operation for the call (services/crm-core/ops.go, callRecord).
func (s *server) callPayload(c *callRow, f facts, label, lead string) map[string]any {
	phone := c.ToNumber
	if c.Direction == "incoming" {
		phone = c.FromNumber
	}
	occurred := c.CreatedAt
	if c.InitiatedAt != nil {
		occurred = *c.InitiatedAt
	}
	seconds := func(a, b *time.Time) int {
		if a == nil || b == nil || b.Before(*a) {
			return 0
		}
		return int(b.Sub(*a).Round(time.Second) / time.Second)
	}
	// A call that came in was answered when a person did; until then it rang, whatever this service said to the caller.
	answeredAt := c.AnsweredAt
	if c.Direction == "incoming" {
		answeredAt = c.AgentAnsweredAt
	}
	talk := seconds(answeredAt, c.EndedAt)
	ring := seconds(c.InitiatedAt, answeredAt)
	if answeredAt == nil {
		ring = seconds(c.InitiatedAt, c.EndedAt)
	}
	details := map[string]any{
		"carrier": "telnyx", "route": c.Route, "simulated": c.Route == "telnyx-sim", "direction": c.Direction,
		"from": c.FromNumber, "to": c.ToNumber, "call_control_id": c.ccid(), "call_session_id": c.CallSessionID,
		"ring_seconds": ring, "talk_seconds": talk, "duration_seconds": seconds(c.InitiatedAt, c.EndedAt),
		"billed_minutes": int(math.Ceil(float64(seconds(c.AnsweredAt, c.EndedAt)) / 60)),
		"hangup_cause":   c.HangupCause, "hangup_source": c.HangupSource, "sip_code": c.SIPCode,
		"answered": answeredAt != nil, "voicemail": c.VoicemailAt != nil, "machine_detection": c.AMDResult, "greeting": c.Greeting,
		"voicemail_dropped": c.VoicemailDropped, "transferred_to": c.TransferTo, "reason": reason(f),
	}
	if c.Scenario != "" {
		details["scenario"] = c.Scenario
	}
	if c.RecordingURL != "" {
		details["recording_url"] = c.RecordingURL
	}
	payload := map[string]any{
		"lead_id": lead, "outcome": label, "phone": phone, "occurred_at": occurred.UTC().Format(time.RFC3339),
		"source": c.Route, "source_record_id": firstNonEmpty(c.CallSessionID, c.ccid()), "notes": c.Notes, "details": details,
	}
	if c.CallbackAt != nil {
		payload["callback_at"] = c.CallbackAt.Format(time.RFC3339)
	}
	if label == "Do not call" && c.DNCKind != "" {
		payload["dnc_kind"] = c.DNCKind
	}
	if c.RecordingStartedAt != nil {
		payload["recording_started_at"] = c.RecordingStartedAt.UTC().Format(time.RFC3339)
	}
	if c.RecordingEndedAt != nil {
		payload["recording_ended_at"] = c.RecordingEndedAt.UTC().Format(time.RFC3339)
	}
	return payload
}

// reportRecording adds a recording that was saved after the call was logged.
func (s *server) reportRecording(ctx context.Context, c *callRow) {
	payload := map[string]any{"call_operation_id": c.ID, "recording_url": c.RecordingURL}
	if c.RecordingStartedAt != nil {
		payload["recording_started_at"] = c.RecordingStartedAt.UTC().Format(time.RFC3339)
	}
	if c.RecordingEndedAt != nil {
		payload["recording_ended_at"] = c.RecordingEndedAt.UTC().Format(time.RFC3339)
	}
	answer, err := s.crm.addRecording(ctx, c.OrgID, c.UserID, derivedID(c.ID, "recording"), payload)
	if err != nil || (answer.Status != "applied" && answer.Status != "duplicate") {
		log.Printf("WARN call %s: the recording was not added to the CRM: %v %s", c.ID, err, answer.Message)
		return
	}
	_, _ = s.st.db.Exec(ctx, `UPDATE calls SET recording_reported = true, updated_at = now() WHERE id = $1`, c.ID)
}

// ------------------------------------------------------------------------------------------------------------- helpers

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// derivedID is a fixed id made from another (a name-based UUID), so a retried request carries the same id.
func derivedID(id, name string) string {
	h := sha1.Sum([]byte(id + ":" + name))
	h[6] = h[6]&0x0f | 0x50
	h[8] = h[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", h[0:4], h[4:6], h[6:8], h[8:10], h[10:16])
}

// e164 turns a US or international number into +<digits>; an empty answer means it is not a number.
func e164(phone string) string {
	phone = strings.TrimSpace(phone)
	digits := nonDigits.ReplaceAllString(phone, "")
	switch {
	case len(digits) == 10:
		return "+1" + digits
	case len(digits) == 11 && digits[0] == '1':
		return "+" + digits
	case strings.HasPrefix(phone, "+") && len(digits) >= 8 && len(digits) <= 15:
		return "+" + digits
	}
	return ""
}

// maskNumber keeps a number's last four digits for the log.
func maskNumber(n string) string {
	if len(n) <= 4 {
		return n
	}
	return strings.Repeat("*", len(n)-4) + n[len(n)-4:]
}

// takingCalls refuses a call from someone whose chosen status is Break, Meeting or Off (D427).
func (s *server) takingCalls(ctx context.Context, sc scope) error {
	var chosen string
	err := s.st.db.QueryRow(ctx, `SELECT status FROM agent_status WHERE org_id = $1 AND user_id = $2`, sc.orgID, sc.userID).Scan(&chosen)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	words := map[string]string{"break": "on Break", "meeting": "in a Meeting", "off": "Off"}
	if w, ok := words[chosen]; ok {
		return conflictErr("You are " + w + ". Choose Taking calls in your menu to call.")
	}
	return nil
}
