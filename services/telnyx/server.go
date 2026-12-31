package telnyx

import (
	"callerwhale/authverify"
	"callerwhale/runtimelog"
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

var version = "dev"

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	nonDigits   = regexp.MustCompile(`\D`)
)

func validID(id string) bool { return uuidPattern.MatchString(id) }

type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string { return e.message }

func bad(message string) error         { return &apiError{http.StatusBadRequest, "bad_request", message} }
func forbidden(message string) error   { return &apiError{http.StatusForbidden, "forbidden", message} }
func notFound(message string) error    { return &apiError{http.StatusNotFound, "not_found", message} }
func conflictErr(message string) error { return &apiError{http.StatusConflict, "refused", message} }

// leadRefused is a call refused because of the lead it was for, not of the person or their phone: Auto dial goes on to the next one.
func leadRefused(message string) error {
	return &apiError{http.StatusConflict, "lead_refused", message}
}

// carrierErr is what a person is told when the carrier did not do something. It is a 503, not a 502: Cloudflare puts its own page in
// place of a 502, without the headers that let the browser read it, so the CRM saw a CORS error instead of the words.
func carrierErr(err error, message string) error {
	var no *refusal
	if errors.As(err, &no) && strings.Contains(no.what, "billing_blocked") {
		message = "Calls and texts are paused: the phone company has blocked Caller Whale's account over billing. Tell Caller Whale support."
	}
	return &apiError{http.StatusServiceUnavailable, "carrier", message}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, err error) {
	var api *apiError
	switch {
	case errors.As(err, &api):
	case errors.Is(err, errUnavailable), errors.Is(err, errNoCaller):
		log.Printf("ERROR %v", err)
		api = &apiError{http.StatusServiceUnavailable, "unavailable", "Caller Whale cannot check your access right now. Try again in a moment."}
	case badInput(err):
		log.Printf("WARN refused input: %v", err)
		api = &apiError{http.StatusBadRequest, "bad_request", "Something you sent can't be used. Check it and try again."}
	default:
		log.Printf("ERROR %v", err)
		api = &apiError{http.StatusInternalServerError, "internal", "Something went wrong on our side."}
	}
	writeJSON(w, api.status, map[string]any{"error": map[string]any{"code": api.code, "message": api.message}})
}

// badInput is the database refusing a value someone sent: a character text cannot hold, or an id, number, date or length that is not
// one. It is their mistake, not a fault of ours.
func badInput(err error) bool {
	var refused interface{ SQLState() string }
	return errors.As(err, &refused) && slices.Contains([]string{"22021", "22P02", "22P05", "22001", "22003", "22007", "22008", "23514"}, refused.SQLState())
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(into); err != nil {
		return bad("Send a valid JSON body.")
	}
	return nil
}

type server struct {
	cfg        config
	st         *store
	keys       *authverify.Keyset
	rules      rules
	carrier    carrier
	crm        crm
	webhookKey ed25519.PublicKey
	sim        *simulator // simulate mode: the fake Telnyx this service talks to
	now        func() time.Time
	budget     budgets      // billing's budgets; nil: nothing is limited
	reg        registrar    // the carrier's 10DLC registration
	picked     *keptChoices // owner_choices.go
	teams      *sync.Map    // teamsOf in numbers.go
}

type req struct {
	w  http.ResponseWriter
	r  *http.Request
	sc scope
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.st.ping(ctx) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "service": s.name()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": s.name(), "carrier": s.route()})
	})
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": s.name(), "version": version, "carrier": s.route()})
	})
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": s.name(), "version": version, "carrier": s.route(),
			"simulator_here": s.sim != nil, "timed_work": s.cfg.role.loops()})
	})
	mux.HandleFunc("POST /webhooks/telnyx", s.webhook)
	mux.HandleFunc("GET /internal/v1/settings-check", s.settingsCheck) // crm-core, for the staff dashboard (CRM-48)
	mux.HandleFunc("GET /internal/v1/phone-costs", s.phoneCosts)       // and what calls and texts really cost (phone_costs.go)
	s.purchaseRoutes(mux)
	s.numbersOverTimeRoutes(mux)
	s.numberMoveRoutes(mux)
	s.staffNumberRoutes(mux)                                                         // staff buy and give phone numbers, through crm-core
	mux.HandleFunc("POST /internal/v1/captions", s.captionsLine)                     // our captions server's lines (captions_stream.go)
	mux.HandleFunc("POST /internal/v1/detection", s.detectionHeard)                  // and what its voicemail detection heard (own_detection.go)
	mux.HandleFunc("GET /internal/v1/agency-data/{org}", s.agencyData)               // crm-core, for a closed agency (CRM-05)
	mux.HandleFunc("POST /internal/v1/agency-data/{org}/delete", s.deleteAgencyData) // agency_data.go

	mux.Handle("POST /api/v1/calls", s.member(func(q *req) error {
		var ask dialAsk
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		c, err := s.placeCall(q.r.Context(), q.sc, ask)
		if err == nil {
			writeJSON(q.w, http.StatusOK, c.shown())
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls", s.member(s.listCalls))
	mux.Handle("GET /api/v1/calls/typed", s.member(s.typedCalls)) // dial_pad.go
	mux.Handle("GET /api/v1/calls/ringing", s.member(s.ringing))  // incoming.go
	mux.Handle("GET /api/v1/calls/{id}", s.member(func(q *req) error {
		c, err := s.seenCall(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, c.shown())
		}
		return err
	}))
	// Live calls and recording.
	mux.Handle("POST /api/v1/calls/{id}/join", s.member(func(q *req) error {
		var body struct {
			Mode string `json:"mode"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		out, err := s.joinCall(q.r.Context(), q.sc, q.r.PathValue("id"), body.Mode)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls/{id}/joins", s.member(func(q *req) error {
		c, err := s.seenCall(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err != nil {
			return err
		}
		joins, err := s.joinsOf(q.r.Context(), c.ID)
		if err != nil {
			return err
		}
		pauses, err := s.pausesOf(q.r.Context(), c.ID)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"joins": joins, "recording_pauses": pauses})
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls/{id}/recording", s.member(s.playRecording)) // recordings.go
	mux.Handle("POST /api/v1/calls/{id}/recording", s.member(func(q *req) error {
		var body struct {
			Pause bool `json:"pause"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		err := s.pauseRecording(q.r.Context(), q.sc, q.r.PathValue("id"), body.Pause)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"paused": body.Pause})
		}
		return err
	}))
	// Budgets.
	mux.Handle("PUT /api/v1/budgets", s.member(func(q *req) error {
		var body budgetSet
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		err := s.putBudget(q.r.Context(), q.sc, body)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
		}
		return err
	}))
	mux.Handle("GET /api/v1/budgets", s.member(func(q *req) error {
		out, err := s.budgetList(q.r.Context(), q.sc)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("POST /api/v1/budgets/raise", s.member(func(q *req) error {
		var body raiseAsk
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		id, err := s.askForMore(q.r.Context(), q.sc, body)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"id": id})
		}
		return err
	}))
	mux.Handle("PUT /api/v1/recording", s.member(func(q *req) error {
		var body struct {
			TeamID string `json:"team_id"`
			On     bool   `json:"on"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		err := s.putRecording(q.r.Context(), q.sc, body.TeamID, body.On)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"on": body.On})
		}
		return err
	}))
	mux.Handle("POST /api/v1/voicemail-drops", s.member(func(q *req) error {
		var body voicemailDrop
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		d, err := s.saveDrop(q.r.Context(), q.sc, body)
		if err == nil {
			writeJSON(q.w, http.StatusOK, d)
		}
		return err
	}))
	mux.Handle("GET /api/v1/voicemail-drops", s.member(func(q *req) error {
		list, err := s.dropsFor(q.r.Context(), q.sc, q.r.URL.Query().Get("lead_id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"voicemail_drops": list})
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/{id}/hangup", s.member(func(q *req) error {
		c, err := s.hangupCall(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, c.shown())
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/{id}/transfer", s.member(func(q *req) error {
		var ask struct {
			To string `json:"to"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		c, err := s.transferCall(q.r.Context(), q.sc, q.r.PathValue("id"), ask.To)
		if err == nil {
			writeJSON(q.w, http.StatusOK, c.shown())
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/{id}/disposition", s.member(func(q *req) error {
		var ask wrapAsk
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		c, err := s.wrapUp(q.r.Context(), q.sc, q.r.PathValue("id"), ask)
		if err == nil {
			writeJSON(q.w, http.StatusOK, c.shown())
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/token", s.member(s.callingToken))

	// Captions and their signals.
	mux.Handle("GET /api/v1/calls/{id}/captions", s.member(func(q *req) error {
		out, err := s.callCaptions(q.r.Context(), q.sc, q.r.PathValue("id"), q.r.URL.Query().Get("after"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/{id}/signals/{signal}", s.member(func(q *req) error {
		var ask struct {
			Confirm bool `json:"confirm"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		out, err := s.decideSignal(q.r.Context(), q.sc, q.r.PathValue("id"), q.r.PathValue("signal"), ask.Confirm)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/{id}/summary", s.member(func(q *req) error {
		out, err := s.summarizeCall(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("GET /api/v1/leads/{id}/signals", s.member(func(q *req) error {
		out, err := s.leadSignals(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"signals": out})
		}
		return err
	}))
	mux.Handle("POST /api/v1/calls/captions-try", s.member(func(q *req) error {
		var ask struct {
			Language string `json:"language"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		out, err := s.tryCaptions(q.r.Context(), q.sc, ask.Language)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls/dial-pad", s.member(func(q *req) error {
		out, err := s.dialPad(q.r.Context(), q.sc)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("PUT /api/v1/calls/dial-pad", s.member(func(q *req) error {
		var ask dialPadSet
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.putDialPad(q.r.Context(), q.sc, ask)
		if err != nil {
			return err
		}
		out, err := s.dialPad(q.r.Context(), q.sc)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls/captions-settings", s.member(func(q *req) error {
		writeJSON(q.w, http.StatusOK, s.captionsSettings(q.r.Context(), q.sc))
		return nil
	}))
	mux.Handle("PUT /api/v1/calls/captions-translation", s.member(func(q *req) error {
		var ask struct {
			To string `json:"to"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.putCaptionsTranslation(q.r.Context(), q.sc, ask.To)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"to": ask.To})
		}
		return err
	}))
	mux.Handle("PUT /api/v1/calls/captions-language", s.member(func(q *req) error {
		var ask struct {
			Language string `json:"language"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.putCaptionsLanguage(q.r.Context(), q.sc, ask.Language)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"language": ask.Language})
		}
		return err
	}))
	mux.Handle("GET /api/v1/calls/settings", s.member(s.phoneSettings))
	mux.Handle("PUT /api/v1/calls/keep", s.member(func(q *req) error {
		var ask struct {
			Days *int `json:"days"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.putCallKeep(q.r.Context(), q.sc, ask.Days)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"days": ask.Days})
		}
		return err
	}))

	mux.Handle("POST /api/v1/sms", s.member(func(q *req) error {
		var ask textAsk
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		m, err := s.sendText(q.r.Context(), q.sc, ask)
		if err == nil {
			m.ToNumber = maskedNumber(m.ToNumber) // the lead's, which only the CRM shows whole
			writeJSON(q.w, http.StatusOK, m)
		}
		return err
	}))
	mux.Handle("GET /api/v1/sms", s.member(func(q *req) error {
		msgs, err := s.textThread(q.r.Context(), q.sc, q.r.URL.Query().Get("lead_id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"messages": msgs})
		}
		return err
	}))
	mux.Handle("POST /api/v1/sms/consent", s.member(func(q *req) error {
		var ask struct {
			LeadID string `json:"lead_id"`
			Source string `json:"source"`
			CallID string `json:"call_id"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.textConsent(q.r.Context(), q.sc, ask.LeadID, ask.Source, ask.CallID)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
		}
		return err
	}))
	// The agent's choice on a reply that may be an opt-out (D208).
	mux.Handle("POST /api/v1/sms/{id}/opt-out", s.member(func(q *req) error {
		var ask struct {
			OptOut bool `json:"opt_out"`
		}
		if err := readJSON(q.w, q.r, &ask); err != nil {
			return err
		}
		err := s.chooseOptOut(q.r.Context(), q.sc, q.r.PathValue("id"), ask.OptOut)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
		}
		return err
	}))

	// Lead threads: one sender, takeover by rank, notes, and the unanswered-text wait.
	mux.Handle("GET /api/v1/sms/threads", s.member(func(q *req) error {
		since, err := parseSince(q.r.URL.Query().Get("since"))
		if err != nil {
			return err
		}
		list, err := s.textList(q.r.Context(), q.sc, since)
		if err == nil {
			writeJSON(q.w, http.StatusOK, list)
		}
		return err
	}))
	mux.Handle("GET /api/v1/sms/threads/{lead}", s.member(func(q *req) error {
		view, err := s.threadView(q.r.Context(), q.sc, q.r.PathValue("lead"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, view)
		}
		return err
	}))
	mux.Handle("POST /api/v1/sms/threads/{lead}/{action}", s.member(func(q *req) error {
		var ask threadAsk
		action := q.r.PathValue("action")
		if action == "notes" || action == "add-lead" || action == "link-lead" {
			if err := readJSON(q.w, q.r, &ask); err != nil {
				return err
			}
		}
		view, err := s.threadAction(q.r.Context(), q.sc, q.r.PathValue("lead"), action, ask)
		if err == nil {
			writeJSON(q.w, http.StatusOK, view)
		}
		return err
	}))
	mux.Handle("GET /api/v1/sms/alerts", s.member(func(q *req) error {
		list, err := s.myAlerts(q.r.Context(), q.sc)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"alerts": list})
		}
		return err
	}))
	mux.Handle("POST /api/v1/sms/alerts/{id}/seen", s.member(func(q *req) error {
		err := s.seenAlert(q.r.Context(), q.sc, q.r.PathValue("id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
		}
		return err
	}))
	// Working hours, templates and one message to many leads.
	mux.Handle("PUT /api/v1/sms/hours", s.member(func(q *req) error {
		var body struct {
			TeamID   string          `json:"team_id"`
			TimeZone string          `json:"time_zone"`
			Days     json.RawMessage `json:"days"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		err := s.putHours(q.r.Context(), q.sc, body.TeamID, body.TimeZone, body.Days)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"ok": true})
		}
		return err
	}))
	mux.Handle("POST /api/v1/sms/templates", s.member(func(q *req) error {
		var body template
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		t, err := s.saveTemplate(q.r.Context(), q.sc, body)
		if err == nil {
			writeJSON(q.w, http.StatusOK, t)
		}
		return err
	}))
	mux.Handle("GET /api/v1/sms/templates", s.member(func(q *req) error {
		list, err := s.templatesFor(q.r.Context(), q.sc, q.r.URL.Query().Get("lead_id"))
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"templates": list})
		}
		return err
	}))
	mux.Handle("POST /api/v1/sms/bulk", s.member(func(q *req) error {
		var body struct {
			LeadIDs []string `json:"lead_ids"`
			Text    string   `json:"text"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		out, err := s.bulkText(q.r.Context(), q.sc, body.LeadIDs, body.Text)
		if err == nil {
			writeJSON(q.w, http.StatusOK, out)
		}
		return err
	}))
	mux.Handle("PUT /api/v1/sms/settings", s.member(func(q *req) error {
		var body struct {
			WaitMinutes   int   `json:"wait_minutes"`
			ContactFrom   int   `json:"contact_from"` // hours leads may be called and texted, inside 8 to 21
			ContactUntil  int   `json:"contact_until"`
			LocalPresence *bool `json:"local_presence,omitempty"` // call each lead from the agency's number nearest them
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		var err error
		if body.WaitMinutes != 0 {
			err = s.putTextSettings(q.r.Context(), q.sc, body.WaitMinutes)
		}
		if err == nil && (body.ContactFrom != 0 || body.ContactUntil != 0) {
			err = s.putContactHours(q.r.Context(), q.sc, body.ContactFrom, body.ContactUntil)
		}
		if err == nil && body.LocalPresence != nil {
			err = s.putLocalPresence(q.r.Context(), q.sc, *body.LocalPresence)
		}
		if err == nil {
			writeJSON(q.w, http.StatusOK, body)
		}
		return err
	}))

	// Agents' status (D152).
	mux.Handle("PUT /api/v1/status", s.member(func(q *req) error {
		var body struct {
			Status      string `json:"status"`
			IdleSeconds *int64 `json:"idle_seconds"` // the CRM's own switch to Break: this long with no activity
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		if body.IdleSeconds != nil {
			if body.Status != "break" {
				return bad("Only Break follows from no activity.")
			}
			idle, err := idleTime(*body.IdleSeconds)
			if err != nil {
				return err
			}
			mine, err := s.idleBreak(q.r.Context(), q.sc, idle)
			if err == nil {
				writeJSON(q.w, http.StatusOK, mine)
			}
			return err
		}
		err := s.setStatus(q.r.Context(), q.sc, body.Status)
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"status": body.Status})
		}
		return err
	}))
	mux.Handle("POST /api/v1/status/seen", s.member(func(q *req) error {
		var body struct {
			IdleSeconds int64 `json:"idle_seconds"`
		}
		if err := readJSON(q.w, q.r, &body); err != nil {
			return err
		}
		idle, err := idleTime(body.IdleSeconds)
		if err != nil {
			return err
		}
		mine, err := s.atWork(q.r.Context(), q.sc, idle)
		if err == nil {
			writeJSON(q.w, http.StatusOK, mine)
		}
		return err
	}))
	mux.Handle("GET /api/v1/status", s.member(func(q *req) error {
		ctx := q.r.Context()
		list, err := s.teamStatus(ctx, q.sc)
		if err != nil {
			return err
		}
		// The person's own, apart: the list is everybody they see, in no order.
		mine, err := s.statusesOf(ctx, q.sc.orgID, []string{q.sc.userID})
		if err != nil {
			return err
		}
		var none bool // the page says so before anybody presses Start call; numberFor refuses the call itself
		if s.cfg.fromNumber == "" {
			if err = s.st.db.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM numbers WHERE org_id = $1 AND calls)`, q.sc.orgID).Scan(&none); err != nil {
				return err
			}
		}
		writeJSON(q.w, http.StatusOK, map[string]any{"people": list, "mine": mine[0], "no_number": none})
		return nil
	}))

	// Unanswered texts from leads, for a team's leads (their team) or the owner and admins (D226).
	mux.Handle("GET /api/v1/sms/waiting", s.member(func(q *req) error {
		team := q.r.URL.Query().Get("team_id")
		if !q.sc.runsAgency() && (team == "" || !slices.Contains(q.sc.managed, team)) {
			return forbidden("A team's leads see its waiting texts (team_id); the owner and admins see all.")
		}
		rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('lead_id', lead_id, 'team_id', team_id, 'assignee_id', assignee_id, 'waiting_since', waiting_since)
			FROM sms_threads WHERE org_id = $1 AND waiting_since IS NOT NULL AND ($2 = '' OR team_id::text = $2) ORDER BY waiting_since`, q.sc.orgID, team)
		if err != nil {
			return err
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
		if err == nil {
			writeJSON(q.w, http.StatusOK, map[string]any{"waiting": list})
		}
		return err
	}))
	s.carrierRoutes(mux)
	mux.Handle("GET /api/v1/numbers", s.member(s.listNumbers)) // staff give them out (staff_numbers.go)
	mux.Handle("GET /api/v1/overview/card", s.member(s.overviewCard))

	if s.sim != nil {
		mux.Handle("/telnyx-sim/", http.StripPrefix("/telnyx-sim", s.sim.handler()))
	}
	return runtimelog.LogHTTP(withCORS(s.cfg.origins, roleFilter(s.cfg.role, mux)))
}

// name is the container's name in health answers ("dialer-sms" for every part in one).
func (s *server) name() string {
	if s.cfg.role == "" {
		return string(roleAll)
	}
	return string(s.cfg.role)
}

// webhook takes one Telnyx webhook. Anything not signed by Telnyx (or, in simulate mode, by the simulator) is refused. A
// failure to save answers 500, so Telnyx sends it again; everything else answers 200, a repeat included.
func (s *server) webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, bad("Unreadable body."))
		return
	}
	if err = verifyWebhook(s.webhookKey, body, r.Header.Get("telnyx-signature-ed25519"), r.Header.Get("telnyx-timestamp"), s.now()); err != nil {
		log.Printf("WARN webhook refused: %v", err)
		writeError(w, &apiError{http.StatusUnauthorized, "signature", err.Error()})
		return
	}
	var envelope struct {
		Data event `json:"data"`
	}
	if err = json.Unmarshal(body, &envelope); err != nil || envelope.Data.ID == "" || envelope.Data.EventType == "" {
		writeError(w, bad("Not a Telnyx event."))
		return
	}
	ev := envelope.Data
	ctx := r.Context()
	switch {
	case strings.HasPrefix(ev.EventType, "call."), ev.EventType == "streaming.failed":
		call, isNew, err := s.callEvent(ctx, ev)
		if err != nil {
			writeError(w, err)
			return
		}
		if isNew && call != nil {
			s.react(context.WithoutCancel(ctx), ev, call)
		}
	case strings.HasPrefix(ev.EventType, "message."):
		if err := s.textEvent(ctx, ev); err != nil {
			writeError(w, err)
			return
		}
	case strings.HasPrefix(ev.EventType, "10dlc."):
		// A registration changed: read it again. A carrier error is logged; the periodic check tries again.
		if err := s.registrationEvent(ctx, ev); err != nil {
			log.Printf("WARN registration event %s: %v", ev.EventType, err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *server) member(h func(*req) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, err := s.enter(w, r)
		if err == nil {
			err = h(q)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

func (s *server) enter(w http.ResponseWriter, r *http.Request) (*req, error) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	c, err := s.keys.Verify(strings.TrimSpace(token), s.now())
	if err != nil || !validID(c.Sub) {
		return nil, &apiError{http.StatusUnauthorized, "unauthorized", "Sign in again."}
	}
	org := r.Header.Get("x-callerwhale-org")
	if !validID(org) {
		return nil, bad("Choose a workspace (x-callerwhale-org).")
	}
	g, err := s.rules.grant(r.Context(), c.Sub, org, c.SecondFactor)
	if err != nil {
		return nil, err
	}
	if !g.Allowed {
		status := http.StatusForbidden
		if g.Code == "payment_required" {
			status = http.StatusPaymentRequired
		}
		return nil, &apiError{status, g.Code, g.Reason}
	}
	return &req{w: w, r: r, sc: scope{userID: c.Sub, orgID: org, scopes: g.Scopes, caps: g.Capabilities, roles: g.Roles, managed: g.ManagedTeamIDs, teams: g.TeamIDs}}, nil
}

// callsSeen keeps the person's own calls and those of the leads they see.
func (s *server) callsSeen(ctx context.Context, sc scope, calls []callRow) ([]callRow, error) {
	leads := []string{}
	for _, c := range calls {
		if c.UserID != sc.userID && c.LeadID != nil && !slices.Contains(leads, *c.LeadID) {
			leads = append(leads, *c.LeadID)
		}
	}
	seen := map[string]bool{}
	if len(leads) > 0 {
		shown, err := s.crm.leadsSeen(ctx, sc.orgID, sc.userID, leads)
		if err != nil {
			return nil, err
		}
		for _, l := range shown {
			seen[l.LeadID] = true
		}
	}
	return slices.DeleteFunc(calls, func(c callRow) bool { return c.UserID != sc.userID && (c.LeadID == nil || !seen[*c.LeadID]) }), nil
}

func (s *server) listCalls(q *req) error {
	lead := q.r.URL.Query().Get("lead_id")
	sql := `SELECT ` + callFields + ` FROM calls WHERE org_id = $1 AND ($2 OR user_id = $3) AND ($4 = '' OR lead_id::text = $4) ORDER BY created_at DESC LIMIT 100`
	rows, err := s.st.db.Query(q.r.Context(), sql, q.sc.orgID, q.sc.wide(), q.sc.userID, lead)
	if err != nil {
		return err
	}
	calls, err := pgx.CollectRows(rows, pgx.RowToStructByName[callRow])
	if err != nil {
		return err
	}
	if !slices.Contains(q.sc.scopes, "organization") {
		if calls, err = s.callsSeen(q.r.Context(), q.sc, calls); err != nil {
			return err
		}
	}
	for i := range calls {
		calls[i] = calls[i].shown()
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"calls": calls})
	return nil
}

func (s *server) listNumbers(q *req) error {
	if q.sc.external() {
		return forbidden("The agency's numbers are for its own people.")
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('phone_number', phone_number, 'user_id', user_id, 'calls', calls, 'texts', texts)
		FROM numbers WHERE org_id = $1 ORDER BY created_at`, q.sc.orgID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var raw json.RawMessage
		if err = rows.Scan(&raw); err != nil {
			return err
		}
		out = append(out, raw)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"numbers": out})
	return rows.Err()
}

// callingToken is the short-lived login the browser's calling kit uses (Telnyx WebRTC). The account key never leaves the
// server: the browser gets only this token.
func (s *server) callingToken(q *req) error {
	if !q.sc.can("call") {
		return forbidden("Your role does not allow calls.")
	}
	if s.cfg.sipConnectionID == "" && !s.cfg.simulate {
		return conflictErr("Browser calling is not set up (TELNYX_SIP_CONNECTION_ID).")
	}
	ctx := q.r.Context()
	// TEL-34 review: no token while a browser could dial out by itself.
	if out, err := s.carrier.browserDialsOut(ctx); err != nil {
		log.Printf("WARN checking the browser calling connection: %v", err)
		return carrierErr(err, "The carrier could not be asked about browser calling. Try again in a moment.")
	} else if out {
		log.Printf("WARN TELNYX_SIP_CONNECTION_ID has an outbound voice profile: browser calling tokens are refused")
		return conflictErr("Browser calling is off: the credential SIP connection can place calls on its own. Remove its outbound voice profile in the Telnyx portal.")
	}
	var credID string
	err := s.st.db.QueryRow(ctx, `SELECT credential_id FROM agent_credentials WHERE user_id = $1`, q.sc.userID).Scan(&credID)
	if err != nil {
		id, username, err := s.carrier.credential(ctx, "callerwhale-"+q.sc.userID)
		if err != nil {
			log.Printf("WARN making a calling login: %v", err)
			return carrierErr(err, "The carrier did not make a calling login. Try again in a moment.")
		}
		if _, err = s.st.db.Exec(ctx, `INSERT INTO agent_credentials (user_id, credential_id, sip_username, connection_id) VALUES ($1, $2, $3, $4) ON CONFLICT (user_id) DO NOTHING`,
			q.sc.userID, id, username, s.cfg.sipConnectionID); err != nil {
			return err
		}
		if err = s.st.db.QueryRow(ctx, `SELECT credential_id FROM agent_credentials WHERE user_id = $1`, q.sc.userID).Scan(&credID); err != nil {
			return err
		}
	}
	token, err := s.carrier.webrtcToken(ctx, credID)
	if err != nil {
		log.Printf("WARN issuing a calling token: %v", err)
		return carrierErr(err, "The carrier did not issue a calling token. Try again in a moment.")
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"token": token, "carrier": "telnyx", "simulated": s.cfg.simulate})
	return nil
}

// constantEqual compares two secrets without leaking where they differ.
func constantEqual(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
