package main

import (
	"callerwhale/authverify"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

var version = "dev"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func validID(id string) bool { return uuidPattern.MatchString(id) }

// apiError is an answer a person can act on: a status, a code programs read, a sentence people read.
type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string { return e.message }

func bad(message string) error       { return &apiError{http.StatusBadRequest, "bad_request", message} }
func forbidden(message string) error { return &apiError{http.StatusForbidden, "forbidden", message} }
func notFound(message string) error  { return &apiError{http.StatusNotFound, "not_found", message} }
func conflict(message string) error  { return &apiError{http.StatusConflict, "conflict", message} }

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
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
	cfg      config
	keys     *authverify.Keyset
	rules    rules
	people   people // the auth service's "who can message me" (D30); nil: personal chats keep to people who share an agency
	st       *store // agency chats
	personal *store // personal chats, in their own database (D10); nil until PERSONAL_DATABASE_URL is set
	live     *live
	legacy   *legacySender // the switch-over only (LIVE_API_URL); nil: the live server reads the outbox itself
	now      func() time.Time

	synced sync.Map // workspace id → syncedAt: when its team chats were last brought in step, and with what roster
	named  sync.Map // workspace id|person → syncedAt: the name last kept for them (remember)
}

// req is one signed-in request. sc and st are filled for chat requests: the workspace (none in Personal) and the database the route
// chose. Which database is decided by the route alone, never by anything the app sends.
type req struct {
	w  http.ResponseWriter
	r  *http.Request
	c  authverify.Claims
	sc scope
	st *store
}

type handler func(*req) error

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.st.ping(ctx) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "service": "messaging"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "messaging"})
	})
	mux.HandleFunc("GET /internal/v1/agency-data/{org}", s.agencyData) // the sign-in service, before deleting a closed agency (CRM-05)
	mux.HandleFunc("POST /internal/v1/agency-data/{org}/delete", s.deleteAgencyData)
	mux.HandleFunc("GET /internal/v1/settings-check", s.settingsCheck) // the sign-in service, for the staff dashboard (CRM-48)
	mux.HandleFunc("GET /internal/v1/personal/blocks/{user}", s.personalBlocks)    // the sign-in service: people search leaves them out (D34)
	mux.HandleFunc("POST /internal/v1/personal/overdue-reports", s.overdueReports) // the sign-in service: one reminder each to the founders (D196)
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"service": "messaging", "version": version})
	})

	const base = "/api/v1/messaging"
	mux.Handle("GET "+base+"/live", s.user(s.liveToken))
	mux.Handle("GET "+base+"/conversations", s.member(s.listConversations))
	mux.Handle("POST "+base+"/conversations", s.member(s.createConversation))
	mux.Handle("GET "+base+"/conversations/{id}", s.member(s.getConversation))
	mux.Handle("PATCH "+base+"/conversations/{id}", s.member(s.changeConversation))
	mux.Handle("POST "+base+"/conversations/{id}/members", s.member(s.changeMembers))
	mux.Handle("POST "+base+"/conversations/{id}/read", s.member(s.markRead))
	mux.Handle("GET "+base+"/conversations/{id}/messages", s.member(s.listMessages))
	mux.Handle("POST "+base+"/conversations/{id}/messages", s.member(s.sendMessage))
	mux.Handle("GET "+base+"/messages/search", s.member(s.searchMessages))
	mux.Handle("PATCH "+base+"/messages/{id}", s.member(s.editMessage))
	mux.Handle("DELETE "+base+"/messages/{id}", s.member(s.deleteMessage))
	mux.Handle("PUT "+base+"/messages/{id}/reactions/{emoji}", s.member(s.react(true)))
	mux.Handle("DELETE "+base+"/messages/{id}/reactions/{emoji}", s.member(s.react(false)))
	mux.Handle("POST "+base+"/messages/{id}/vote", s.member(s.vote))

	// Personal chats (D6, D10): the same requests without a workspace, against the personal database only.
	const personal = base + "/personal"
	mux.Handle("GET "+personal+"/conversations", s.alone(s.listConversations))
	mux.Handle("POST "+personal+"/conversations", s.alone(s.createPersonal))
	mux.Handle("GET "+personal+"/conversations/{id}", s.alone(s.getConversation))
	mux.Handle("PATCH "+personal+"/conversations/{id}", s.alone(s.changeConversation))
	mux.Handle("POST "+personal+"/conversations/{id}/members", s.alone(s.changePersonalMembers))
	mux.Handle("PUT "+personal+"/conversations/{id}/members/{user}/role", s.alone(s.setPersonalRole))
	mux.Handle("POST "+personal+"/conversations/{id}/read", s.alone(s.markRead))
	mux.Handle("GET "+personal+"/conversations/{id}/messages", s.alone(s.listMessages))
	mux.Handle("POST "+personal+"/conversations/{id}/messages", s.alone(s.sendPersonal))
	mux.Handle("GET "+personal+"/messages/search", s.alone(s.searchMessages))
	mux.Handle("PATCH "+personal+"/messages/{id}", s.alone(s.editMessage))
	mux.Handle("DELETE "+personal+"/messages/{id}", s.alone(s.deleteMessage))
	mux.Handle("PUT "+personal+"/messages/{id}/reactions/{emoji}", s.alone(s.react(true)))
	mux.Handle("DELETE "+personal+"/messages/{id}/reactions/{emoji}", s.alone(s.react(false)))
	mux.Handle("POST "+personal+"/messages/{id}/vote", s.alone(s.vote))
	// Requests, blocks, reports and standing (build step 7).
	mux.Handle("GET "+personal+"/requests", s.alone(s.listRequests))
	mux.Handle("POST "+personal+"/requests/{id}/accept", s.alone(s.acceptRequest))
	mux.Handle("POST "+personal+"/requests/{id}/decline", s.alone(s.declineRequest))
	mux.Handle("GET "+personal+"/blocks", s.alone(s.listBlocks))
	mux.Handle("PUT "+personal+"/blocks/{user}", s.alone(s.block))
	mux.Handle("DELETE "+personal+"/blocks/{user}", s.alone(s.unblock))
	mux.Handle("POST "+personal+"/reports", s.alone(s.report))
	mux.Handle("GET "+personal+"/reports", s.alone(s.myReports))
	mux.Handle("GET "+personal+"/standing", s.alone(s.myStanding))
	mux.Handle("POST "+personal+"/standing/{id}/appeal", s.alone(s.appeal))
	// The platform owner and cofounder review reports (D61).
	staff := base + "/staff/personal"
	mux.Handle("GET "+staff+"/reports", s.staff(s.reportQueue))
	mux.Handle("GET "+staff+"/reports/{id}", s.staff(s.staffReport))
	mux.Handle("POST "+staff+"/people/{user}/decision", s.staff(s.decide))
	mux.Handle("POST "+staff+"/appeals/{id}", s.staff(s.decideAppeal))
	return logHTTP(withCORS(s.cfg.origins, mux))
}

// user lets a request through when its sign-in token is good.
func (s *server) user(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, err := s.identify(w, r)
		if err == nil {
			err = h(q)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

// member lets a request through when the person is in the workspace named by x-callerwhale-org, may work there, and is one of
// its own people, or a client's person, who is only ever in their client's conversation (D137).
func (s *server) member(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, err := s.identify(w, r)
		if err == nil {
			err = s.enter(r.Context(), q, r.Header.Get("x-callerwhale-org"))
		}
		if err == nil && !q.sc.external() {
			err = s.follow(r.Context(), q.sc) // team, announcement and client chats follow the roster before anything is read or sent
		}
		if err == nil {
			err = s.remember(r.Context(), q)
		}
		if err == nil {
			err = h(q)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

func (s *server) identify(w http.ResponseWriter, r *http.Request) (*req, error) {
	unauth := &apiError{http.StatusUnauthorized, "unauthorized", "Sign in again."}
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if token = strings.TrimSpace(token); token == "" {
		return nil, unauth
	}
	c, err := s.keys.Verify(token, s.now())
	if err != nil || !validID(c.Sub) {
		return nil, unauth
	}
	return &req{w: w, r: r, c: c}, nil
}

func (s *server) enter(ctx context.Context, q *req, org string) error {
	if !validID(org) {
		return bad("Choose a workspace (x-callerwhale-org).")
	}
	g, err := s.rules.grant(ctx, q.c.Sub, org, q.c.SecondFactor)
	if err != nil {
		return err
	}
	if !g.Allowed {
		status := http.StatusForbidden
		if g.Code == "payment_required" {
			status = http.StatusPaymentRequired
		}
		return &apiError{status, g.Code, g.Reason}
	}
	q.sc = scope{userID: strings.ToLower(q.c.Sub), orgID: strings.ToLower(org), scopes: g.Scopes, caps: g.Capabilities}
	q.st = s.st
	if q.sc.external() {
		// A client's person (linked to a client in authz) uses their client's conversation, kept by the agency's own requests.
		r, err := s.rules.roster(ctx, q.sc.orgID)
		if err != nil {
			return err
		}
		if r.clientOf(q.sc.userID) == "" {
			return forbidden("Your role cannot use conversations in this workspace.")
		}
		return nil
	}
	if !q.sc.can("message") {
		return forbidden("Your role cannot use conversations in this workspace.")
	}
	return nil
}

// logHTTP records one line per request: the path without its query.
func logHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %dms", r.Method, r.URL.Path, rec.status, time.Since(start).Milliseconds())
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int)        { s.status = code; s.ResponseWriter.WriteHeader(code) }
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }
