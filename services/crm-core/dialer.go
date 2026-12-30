package crm

// The dialer service's private door into the CRM (scaffolds/dialer-sms). The carrier (Telnyx, or its simulator) tells the
// dialer what happened on a call; the dialer asks here whether a lead may be called and records each finished call as the same
// `call.record` operation a person's device sends, run as the person who made the call. So permissions, do-not-call, stages,
// callback tasks, the audit trail, live updates and the team's numbers are exactly those of a call logged by hand.
//
// These routes are under /internal, which the gateway never forwards from outside, and need DIALER_TOKEN as well. The dialer
// uses its own call id as the operation id, so a webhook delivered twice, or a report retried, records one call.

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

func (s *server) dialerRoutes(mux *http.ServeMux) {
	if s.cfg.dialerToken == "" {
		return
	}
	mux.Handle("POST /internal/v1/dialer/lead", s.dialerOnly(s.dialerLead))
	mux.Handle("POST /internal/v1/dialer/leads-seen", s.dialerOnly(s.dialerLeadsSeen))
	mux.Handle("POST /internal/v1/dialer/number", s.dialerOnly(s.dialerNumber))
	mux.Handle("POST /internal/v1/dialer/find-lead", s.dialerOnly(s.dialerFindLead))
	mux.Handle("POST /internal/v1/dialer/caller", s.dialerForAgency(s.dialerCaller))
	mux.Handle("POST /internal/v1/dialer/strangers", s.dialerOnly(s.dialerStrangers)) // strangers.go
	mux.Handle("POST /internal/v1/dialer/stranger-lead", s.dialerOnly(s.dialerStrangerLead))
	mux.Handle("POST /internal/v1/dialer/calls", s.dialerOnly(s.dialerOp("call.record")))
	mux.Handle("POST /internal/v1/dialer/recording", s.dialerOnly(s.dialerOp("call.recording")))
	mux.Handle("POST /internal/v1/dialer/block", s.dialerForAgency(s.dialerBlock))
	mux.Handle("POST /internal/v1/dialer/status", s.dialerOnly(s.dialerStatus))
}

type dialerAsk struct {
	OrgID       string         `json:"org_id"`
	UserID      string         `json:"user_id"`
	LeadID      string         `json:"lead_id"`
	LeadIDs     []string       `json:"lead_ids"`
	Phone       string         `json:"phone"`
	Phones      []string       `json:"phones"`
	OperationID string         `json:"operation_id"`
	Payload     map[string]any `json:"payload"`
}

func (s *server) dialerOnly(h func(http.ResponseWriter, *http.Request, dialerAsk, scope) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.dialerToken)) != 1 {
			writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the dialer service may call this."})
			return
		}
		var ask dialerAsk
		if err := readJSON(w, r, &ask); err != nil {
			writeError(w, err)
			return
		}
		if !validID(ask.OrgID) || !validID(ask.UserID) {
			writeError(w, bad("org_id and user_id are required."))
			return
		}
		sc, err := s.dialerScope(r.Context(), ask.OrgID, ask.UserID)
		if err == nil {
			err = h(w, r, ask, sc)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

// dialerForAgency is dialerOnly for what a lead's own reply asks of the whole agency (an opt-out, or START lifting it): it holds
// whoever owns the number the lead texted, even one since removed or suspended, and reaches every lead with that number, not
// only the ones the number's owner may see (TEL-23 review).
func (s *server) dialerForAgency(h func(http.ResponseWriter, *http.Request, dialerAsk, scope) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(bearer(r)), []byte(s.cfg.dialerToken)) != 1 {
			writeError(w, &apiError{http.StatusUnauthorized, "unauthorized", "Only the dialer service may call this."})
			return
		}
		var ask dialerAsk
		if err := readJSON(w, r, &ask); err != nil {
			writeError(w, err)
			return
		}
		if !validID(ask.OrgID) {
			writeError(w, bad("org_id is required."))
			return
		}
		user := ""
		if validID(ask.UserID) {
			user = ask.UserID
		}
		sc := scope{userID: user, orgID: ask.OrgID, label: "The lead's reply", scopes: []string{"organization"}}
		if err := h(w, r, ask, sc); err != nil {
			writeError(w, err)
		}
	})
}

// dialerScope is the person who made (or took) the call, with the rights authz gives them now: a removed or suspended person's
// calls are refused like their own requests would be.
func (s *server) dialerScope(ctx context.Context, org, user string) (scope, error) {
	g, err := s.rules.grant(ctx, user, org, false)
	if err != nil {
		return scope{}, err
	}
	if !g.Allowed {
		return scope{}, refusal(g)
	}
	var name string
	_ = s.st.db.QueryRow(ctx, `SELECT coalesce(nullif(name, ''), email) FROM people WHERE user_id = $1`, user).Scan(&name)
	if name == "" {
		name = "Dialer"
	}
	return scope{userID: user, orgID: org, label: name, roles: g.Roles, scopes: g.Scopes, teamIDs: g.TeamIDs, seeTeams: g.seeTeams(), projectIDs: g.ProjectIDs, caps: g.Capabilities,
		managed: g.ManagedTeamIDs, deputyOf: g.DeputyTeamIDs}, nil
}

// dialerLead answers "may this person call this lead, and on which number": the dialer dials the CRM's number, never one a
// browser sent.
func (s *server) dialerLead(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	if !validID(ask.LeadID) {
		return bad("lead_id is required.")
	}
	ctx := r.Context()
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	run := &run{s: s, ctx: ctx, sc: sc, tx: tx}
	lead, err := run.lead(strings.ToLower(ask.LeadID), false)
	if err != nil {
		return err
	}
	if lead == nil || sc.external() { // a lead shared with a client brings neither its number nor its texts
		return notFound("The lead was not found, was deleted, or is outside this person's access.")
	}
	reply := dialerLeadReply(lead, sc)
	// The dialer dials the whole number; the person is shown it as everywhere else (D163).
	shown, err := s.shownTo(ctx, sc)
	if err != nil {
		return err
	}
	reply["phone_shown"] = lead["phone"]
	if masksFor(shown, lead) {
		reply["phone_shown"] = maskPhone(asString(lead["phone"]))
		reply["name"] = shownName(asString(lead["name"]), asString(lead["phone"]))
	}
	// The number's blocks: calls and texts each, with why; and whether its list carries the agency's consent to text (D355).
	b, err := numberBlocked(ctx, tx, asString(lead["phone"]))
	if err != nil {
		return err
	}
	if lead["do_not_call"] == true && !b.Calls && !b.Texts { // a lead marked before blocks were kept by number
		b.Calls, b.Texts, b.Why = true, true, "This lead is do-not-call."
	}
	reply["blocked_calls"], reply["blocked_texts"], reply["block_reason"] = b.Calls, b.Texts, b.Why
	if b.Calls && reply["may_call"] == true {
		reply["may_call"], reply["reason"] = false, b.Why
	}
	var listConsent bool
	if project := asString(lead["project_id"]); project != "" {
		_ = tx.QueryRow(ctx, `SELECT text_consent_at IS NOT NULL FROM projects WHERE id = $1`, project).Scan(&listConsent)
	}
	// A website form the person agreed on, for this client's work, counts the same (D247).
	reply["list_consent"] = listConsent || formConsent(ctx, tx, asString(lead["phone"]), asString(lead["client_id"]))
	// The AI's call suggestions for this person on this lead's team, and whether captions must run (D148).
	if suggest, captions, err := callAI(ctx, tx, sc.userID, asString(lead["team_id"])); err == nil {
		reply["ai_suggestions"], reply["captions_required"] = suggest, captions
	}
	// A list waiting for its client's approval is not worked yet (D138).
	if waiting, err := waitingApproval(ctx, tx, asString(lead["id"])); err == nil && waiting {
		reply["may_call"], reply["reason"], reply["waiting_approval"] = false, "This list is waiting for its client's approval.", true
	}
	// What Caller Whale's staff stopped or capped for this agency.
	if err := limitLead(ctx, tx, sc.orgID, asString(lead["id"]), asString(lead["phone"]), reply); err != nil {
		return err
	}
	// The calling rules of the number's area code.
	if err := ruleLead(ctx, tx, asString(lead["phone"]), reply, time.Now()); err != nil {
		return err
	}
	// For the lead's text thread: who works the lead, its team's leads and deputies (told when a text waits too long), and
	// the asker's rank toward it, for who may send and take over.
	reply["assignee_id"], reply["team_id"], reply["client_id"] = lead["assignee_id"], lead["team_id"], lead["client_id"]
	reply["rank"] = threadRank(sc, lead)
	reply["team_leads"], reply["team_deputies"], reply["team_agents"] = s.teamPeople(ctx, sc.orgID, asString(lead["team_id"]))
	writeJSON(w, http.StatusOK, reply)
	return nil
}

// teamPeople are a team's leads, its deputies and its other people; without a team, or without a lead, the owner stands in (D20).
func (s *server) teamPeople(ctx context.Context, org, team string) (leads, deputies, agents []string) {
	leads, deputies, agents = []string{}, []string{}, []string{}
	if team != "" {
		if teams, err := s.rules.teams(ctx, org); err == nil {
			for _, t := range teams {
				if t.TeamID == team {
					leads, deputies = nonNil(t.leads()), nonNil(t.DeputyIDs)
				}
			}
		}
	}
	members, err := s.rules.members(ctx, org)
	if err != nil {
		return leads, deputies, agents
	}
	if len(leads) == 0 {
		for _, m := range members {
			if slices.Contains(m.Roles, "owner") || slices.Contains(m.Roles, "solo") {
				leads = append(leads, m.UserID)
			}
		}
	}
	for _, m := range members {
		if team != "" && slices.Contains(m.TeamIDs, team) && !slices.Contains(leads, m.UserID) {
			agents = append(agents, m.UserID)
		}
	}
	return leads, deputies, agents
}

// dialerCaller is POST /internal/v1/dialer/caller {org_id, user_id, phone}: the lead who calls from this number, whoever works it, with
// who may be rung, and the number as user_id may see it. One that is no lead's is shown as a lead's of their own team is.
func (s *server) dialerCaller(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	key := phoneKey(ask.Phone)
	if key == "" {
		return bad("phone is required.")
	}
	ctx := r.Context()
	shown := func(phone string, masks func(scope) bool) string {
		if person, err := s.dialerScope(ctx, ask.OrgID, ask.UserID); err == nil {
			if person, err = s.shownTo(ctx, person); err == nil && !masks(person) {
				return phone
			}
		}
		return maskPhone(phone)
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	lead, err := queryOne(ctx, tx, `SELECT to_jsonb(l) FROM leads l WHERE l.org_id = cw_org() AND l.deleted_at IS NULL AND l.id IN (`+leadsWithNumber("$1")+`)
		ORDER BY l.archived_at IS NOT NULL, l.updated_at DESC LIMIT 1`, key)
	if err != nil {
		return err
	}
	tx.Rollback(ctx) // what follows asks on connections of its own
	if lead == nil {
		writeJSON(w, http.StatusOK, map[string]any{"found": false, "phone_shown": shown(ask.Phone, masksStrangers)})
		return nil
	}
	team := asString(lead["team_id"])
	reply := map[string]any{"found": true, "lead_id": lead["id"], "name": lead["name"], "phone": lead["phone"], "stage": lead["stage"], "verdict": lead["verdict"],
		"do_not_call": lead["do_not_call"] == true, "assignee_id": lead["assignee_id"], "team_id": lead["team_id"], "client_id": lead["client_id"],
		"phone_shown": shown(asString(lead["phone"]), func(person scope) bool { return masksFor(person, lead) })}
	if reply["phone_shown"] != lead["phone"] {
		reply["name"] = shownName(asString(lead["name"]), asString(lead["phone"]))
	}
	reply["team_leads"], reply["team_deputies"], reply["team_agents"] = s.teamPeople(ctx, sc.orgID, team)
	writeJSON(w, http.StatusOK, reply)
	return nil
}

// dialerNumber answers "may this person call this number", for one typed on the dial pad (D402). A number that is a lead is called as
// that lead: the answer names it (lead_id) and the dialer asks about the lead. Any other number has the same blocks, staff limits and
// area rules as a lead's.
func (s *server) dialerNumber(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	key := phoneKey(ask.Phone)
	if key == "" {
		return bad("phone is required.")
	}
	reply := map[string]any{"phone": ask.Phone, "may_call": true, "reason": ""}
	refuse := func(why string) error {
		reply["may_call"], reply["reason"] = false, why
		writeJSON(w, http.StatusOK, reply)
		return nil
	}
	if !sc.can("call") {
		return refuse("This person's role does not allow calls.")
	}
	ctx := r.Context()
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Every lead of the agency with this number, also those this person may not see: typing a number is not a way around who works it.
	rows, err := tx.Query(ctx, `SELECT to_jsonb(l), cw_visible_lead(l.id) FROM leads l WHERE l.org_id = cw_org() AND l.deleted_at IS NULL
		AND l.id IN (`+leadsWithNumber("$1")+`) ORDER BY l.updated_at DESC LIMIT 50`, key)
	if err != nil {
		return err
	}
	var found, stopped bool
	var lead map[string]any
	for rows.Next() {
		var row map[string]any
		var visible bool
		if err = rows.Scan(&row, &visible); err != nil {
			rows.Close()
			return err
		}
		found, stopped = true, stopped || row["do_not_call"] == true
		if lead == nil && visible && dialerLeadReply(row, sc)["may_call"] == true {
			lead = row
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	b, err := numberBlocked(ctx, tx, ask.Phone)
	if err != nil {
		return err
	}
	switch {
	case b.Calls:
		return refuse(b.Why)
	case stopped: // a lead marked before blocks were kept by number
		return refuse("This number is do-not-call.")
	case lead != nil:
		reply["lead_id"] = lead["id"]
		writeJSON(w, http.StatusOK, reply)
		return nil
	case found:
		return refuse("This number is a lead that is not assigned to you. Ask your manager for it.")
	}
	if suggest, captions, err := callAI(ctx, tx, sc.userID, ""); err == nil {
		reply["ai_suggestions"], reply["captions_required"] = suggest, captions
	}
	if err := limitLead(ctx, tx, sc.orgID, "", ask.Phone, reply); err != nil {
		return err
	}
	// The rules go by US and Canadian area codes: another country's number is none of theirs.
	if strings.HasPrefix(ask.Phone, "+1") {
		if err := ruleLead(ctx, tx, ask.Phone, reply, time.Now()); err != nil {
			return err
		}
	}
	writeJSON(w, http.StatusOK, reply)
	return nil
}

// threadRank is the asker's place toward a lead's text thread, highest first (D76): the owner or an admin, a lead of the lead's team,
// its deputy, the agent it is assigned to; "" for anyone else who may see it.
func threadRank(sc scope, lead map[string]any) string {
	team := asString(lead["team_id"])
	switch {
	case slices.Contains(sc.roles, "owner") || slices.Contains(sc.roles, "solo") || slices.Contains(sc.roles, "admin"):
		return "owner"
	case team != "" && slices.Contains(sc.managed, team):
		return "lead"
	case team != "" && slices.Contains(sc.deputyOf, team):
		return "deputy"
	case asString(lead["assignee_id"]) == sc.userID:
		return "agent"
	}
	return ""
}

// dialerLeadsSeen is POST /internal/v1/dialer/leads-seen {org_id, user_id, lead_ids}: those of these leads the person may see, as they
// are shown to them, for the list of text conversations (D446).
func (s *server) dialerLeadsSeen(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	if len(ask.LeadIDs) > 1000 {
		return bad("Ask about 1,000 leads at a time.")
	}
	leads := []map[string]any{}
	if sc.external() {
		writeJSON(w, http.StatusOK, map[string]any{"leads": leads})
		return nil
	}
	ctx := r.Context()
	shown, err := s.shownTo(ctx, sc)
	if err != nil {
		return err
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	f := reach(sc)
	f.and(`l.id = ANY(` + f.value(uuidArray(ask.LeadIDs)) + `::uuid[])`)
	rows, err := tx.Query(ctx, `SELECT l.id::text, l.name, coalesce(p.address, ''), coalesce(l.phone, ''), coalesce(l.assignee_id::text, ''), coalesce(l.team_id::text, ''), l.show_number
		FROM leads l LEFT JOIN properties p ON p.id = l.property_id WHERE `+f.where, f.args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, address, phone, assignee, team string
		var show *bool
		if err := rows.Scan(&id, &name, &address, &phone, &assignee, &team, &show); err != nil {
			return err
		}
		lead := map[string]any{"team_id": team}
		if show != nil {
			lead["show_number"] = *show
		}
		if masksFor(shown, lead) {
			name, phone = shownName(name, phone), maskPhone(phone)
		}
		leads = append(leads, map[string]any{"lead_id": id, "name": name, "address": address, "phone": phone, "assignee_id": assignee})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"leads": leads})
	return nil
}

func dialerLeadReply(lead map[string]any, sc scope) map[string]any {
	reason := ""
	switch {
	case !sc.can("call"):
		reason = "This person's role does not allow calls."
	case !canEditLead(sc, lead):
		reason = "This person can only call leads assigned to them."
	case lead["do_not_call"] == true:
		reason = "This lead is do-not-call."
	case strings.TrimSpace(asString(lead["phone"])) == "":
		reason = "This lead has no phone number."
	}
	return map[string]any{"lead_id": lead["id"], "name": lead["name"], "phone": lead["phone"], "stage": lead["stage"],
		"verdict": lead["verdict"], "do_not_call": lead["do_not_call"] == true, "may_call": reason == "", "reason": reason}
}

var nonDigits = regexp.MustCompile(`\D`)

// lastTen is a phone number's last ten digits: how a US number is matched whatever its formatting.
func lastTen(phone string) string {
	d := nonDigits.ReplaceAllString(phone, "")
	if len(d) > 10 {
		d = d[len(d)-10:]
	}
	return d
}

// dialerFindLead finds the lead an inbound call or text came from, among the leads the number's owner may see.
func (s *server) dialerFindLead(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	digits := lastTen(ask.Phone)
	if len(digits) < 7 {
		return bad("phone is required.")
	}
	ctx := r.Context()
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	lead, err := queryOne(ctx, tx, `SELECT to_jsonb(l) FROM leads l WHERE l.org_id = cw_org() AND l.deleted_at IS NULL AND cw_visible_lead(l.id)
		AND right(regexp_replace(l.phone, '\D', '', 'g'), 10) = $1 ORDER BY l.updated_at DESC LIMIT 1`, digits)
	if err != nil {
		return err
	}
	if lead == nil {
		writeJSON(w, http.StatusOK, map[string]any{"found": false})
		return nil
	}
	reply := dialerLeadReply(lead, sc)
	reply["found"] = true
	writeJSON(w, http.StatusOK, reply)
	return nil
}

// dialerOp applies one operation as the person, with the dialer's id for it: asking again answers "duplicate".
func (s *server) dialerOp(kind string) func(http.ResponseWriter, *http.Request, dialerAsk, scope) error {
	return func(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
		res, err := s.apply(r.Context(), sc, op{ID: strings.ToLower(ask.OperationID), Kind: kind, Payload: ask.Payload, DeviceID: "dialer", internal: true})
		if err != nil {
			return err
		}
		if lead := str(ask.Payload, "lead_id"); kind == "call.record" && res.Status == "applied" && str(ask.Payload, "outcome") == missedCall {
			s.tellMissedCall(r.Context(), sc.orgID, lead)
		}
		writeJSON(w, http.StatusOK, res)
		return nil
	}
}

// tellMissedCall puts a lead's call nobody took on the notification list of their agent, or of their team's leads when nobody works them.
func (s *server) tellMissedCall(ctx context.Context, org, lead string) {
	tx, err := s.st.begin(ctx, scope{orgID: org, scopes: []string{"organization"}})
	if err != nil {
		log.Printf("WARN missed call notice: %v", err)
		return
	}
	defer tx.Rollback(ctx)
	var agent, team string
	if err := tx.QueryRow(ctx, `SELECT coalesce(assignee_id::text, ''), coalesce(team_id::text, '') FROM leads WHERE id = $1 AND org_id = cw_org()`, lead).Scan(&agent, &team); err != nil {
		log.Printf("WARN missed call notice: %v", err)
		return
	}
	to := []string{agent}
	if agent == "" {
		to, _, _ = s.teamPeople(ctx, org, team)
	}
	if len(to) == 0 {
		return
	}
	send := s.noticer
	if send == nil {
		send = s.sendNotice
	}
	if err := send(ctx, map[string]any{"user_ids": to, "category": "work", "org_id": org, "kind": "call.missed", "group": "missed-calls",
		"text": "A lead called and nobody answered. Call them back.", "text_many": "{n} leads called and nobody answered. Call them back.",
		"link": "work/leads/" + lead, "link_many": "work/calls"}); err != nil {
		log.Printf("WARN missed call notice: %v", err)
	}
}

// callRecording adds a recording that the carrier saved after the call was already logged (operation_id names that call).
func (r *run) callRecording(p map[string]any) (any, error) {
	callOp, err := uuidField(p, "call_operation_id")
	if err != nil {
		return nil, err
	}
	url := str(p, "recording_url")
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return nil, reject("recording_url must be a web address")
	}
	start, err := optTime(p, "recording_started_at")
	if err != nil {
		return nil, err
	}
	end, err := optTime(p, "recording_ended_at")
	if err != nil {
		return nil, err
	}
	event, err := r.one(`UPDATE call_events SET details = details || jsonb_build_object('recording_url', $2::text),
			recording_started_at = coalesce($3, recording_started_at), recording_ended_at = coalesce($4, recording_ended_at)
		WHERE operation_id = $1 AND org_id = cw_org() RETURNING to_jsonb(call_events.*)`, callOp, url, start, end)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, reject("That call is not logged")
	}
	leadID := asString(event["lead_id"])
	return event, r.record(change{entity: "call", kind: "call.recording_added", id: asString(event["id"]), leadID: leadID, after: event})
}

// dialerBlock is a lead's own opt-out reply (D207, D209): payload {calls, texts, note} blocks the number for the agency, as
// the lead's doing (no person marked it); {lift: true} is the lead texting START, which lifts only a block their own reply made.
// {asked_on_call: true, kind} is someone on a dial-pad call asking it, marked by the person who called them (D351, D402).
func (s *server) dialerBlock(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	if phoneKey(ask.Phone) == "" {
		return bad("phone is required.")
	}
	ctx := r.Context()
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if ask.Payload["lift"] == true {
		key := phoneKey(ask.Phone)
		tag, err := tx.Exec(ctx, `UPDATE number_blocks SET lifted_at = now(), lift_reason = 'The lead texted START.'
			WHERE org_id = cw_org() AND phone_key = $1 AND lifted_at IS NULL AND reason = 'opt_out_reply'`, key)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if b, err := numberBlocked(ctx, tx, ask.Phone); err != nil {
				return err
			} else if !b.Calls {
				if err = logLeads(ctx, tx, `UPDATE leads SET do_not_call = false, version = version + 1, updated_at = now()
					WHERE org_id = cw_org() AND deleted_at IS NULL AND do_not_call AND crm.phone_key(phone) = $1 RETURNING id::text`, key); err != nil {
					return err
				}
			}
		}
	} else {
		calls, _ := ask.Payload["calls"].(bool)
		texts, _ := ask.Payload["texts"].(bool)
		note, _ := ask.Payload["note"].(string)
		if len(note) > 500 {
			note = note[:500]
		}
		lead := ""
		if validID(ask.LeadID) {
			lead = ask.LeadID
		}
		by, a := scope{orgID: sc.orgID}, blockAsk{Phone: ask.Phone, Calls: calls, Texts: texts, Reason: "opt_out_reply", Source: "text", Note: note, LeadID: lead}
		if ask.Payload["asked_on_call"] == true {
			by, a.Reason, a.Source = sc, "asked_agency", "call"
			a.Kind, _ = ask.Payload["kind"].(string)
		}
		if err = block(ctx, tx, by, a); err != nil {
			return err
		}
	}
	b, err := numberBlocked(ctx, tx, ask.Phone)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, b)
	return nil
}
