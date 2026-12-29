package telnyx

// Team numbers (D116), the number a lead already knows (D117), the hours leads may be called and texted
// (D151), agents' status (D152), and who an incoming call rings (D150).

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// callsToday is how many calls went out from number n in the last 24 hours.
const callsToday = `(SELECT count(*)::int FROM calls c WHERE c.org_id = n.org_id AND c.from_number = n.phone_number AND c.direction = 'outgoing' AND c.sip_code <> '403' AND c.created_at > now() - interval '24 hours')`

// numberFor is the number to call or text a lead from. In this order: the one asked for, if it is the agency's; the one the lead last
// spoke with, so their replies still arrive after a move (D117, D396); one the person may use (open to everyone, theirs, or the lead's
// team's, D395); the lead's team's (D116); with local presence on, one with the lead's area code, then one in the lead's time zone, so
// more people answer; the agency's default; then any of the agency's.
//
// Calls are also spread, so no number is labelled as spam (D436): a number that made its calls for the day, or that people stopped
// answering (overview.go), waits behind the others, and among equals the one that called least today goes first. A number staff rest is
// last. None of that ever stops a call: when every number is tired, the calls still go out.
//
// Some numbers are never used (D439, D442): one on hold, locked or not paid for, and, for a lead who does not know it yet, one given to somebody else or to
// another team. And once the agency has a number on its campaign, texts go only from those: the carriers block the others.
func (s *server) numberFor(ctx context.Context, sc scope, lead leadInfo, asked, kind string) (string, error) {
	to := e164(lead.Phone)
	code, near := "", []string{}
	if s.localPresence(ctx, sc.orgID) {
		code, near = nearbyAreaCodes(to)
	}
	var from string
	err := s.st.db.QueryRow(ctx, `SELECT n.phone_number FROM numbers n
		LEFT JOIN LATERAL (SELECT max(at) AS at FROM (
			SELECT max(created_at) AS at FROM sms_messages m WHERE m.org_id = n.org_id AND m.from_number = n.phone_number AND m.to_number = $4
			UNION ALL SELECT max(created_at) FROM sms_messages m WHERE m.org_id = n.org_id AND m.to_number = n.phone_number AND m.from_number = $4
			UNION ALL SELECT max(created_at) FROM calls c WHERE c.org_id = n.org_id AND c.from_number = n.phone_number AND c.to_number = $4
			UNION ALL SELECT max(created_at) FROM calls c WHERE c.org_id = n.org_id AND c.to_number = n.phone_number AND c.from_number = $4) x) known ON true
		LEFT JOIN LATERAL (SELECT `+callsToday+` AS today, count(*) >= $11 AND count(c.answered_at) < $12::float8 * count(*) AS unanswered
			FROM calls c WHERE c.org_id = n.org_id AND c.from_number = n.phone_number AND c.direction = 'outgoing' AND c.sip_code <> '403' AND c.created_at > now() - make_interval(days => $13)) used ON $10
		WHERE n.org_id = $1 AND n.`+kind+` AND n.held_at IS NULL AND n.locked_at IS NULL AND n.unpaid_at IS NULL
			AND (known.at IS NOT NULL OR ((n.team_id IS NULL OR n.team_id::text = $5) AND (n.assigned_to IS NULL OR n.assigned_to = $2)))
			AND (NOT $8 OR n.campaign_status = ANY($9) OR NOT EXISTS (SELECT 1 FROM numbers m WHERE m.org_id = $1 AND m.texts AND m.campaign_status = ANY($9)))
		ORDER BY ($10 AND n.resting), (n.phone_number = $3) DESC, known.at DESC NULLS LAST,
			($10 AND (used.today >= n.daily_limit OR used.unanswered)),
			(n.team_id IS NOT NULL AND n.team_id::text = $5) DESC,
			(n.phone_number LIKE '+1%' AND substr(n.phone_number, 3, 3) = $6) DESC,
			(n.phone_number LIKE '+1%' AND substr(n.phone_number, 3, 3) = ANY($7::text[])) DESC,
			coalesce(used.today, 0), n.is_default DESC, (n.user_id = $2) DESC, n.created_at, n.phone_number
		LIMIT 1`, sc.orgID, sc.userID, e164(asked), to, lead.TeamID, code, near, kind == "texts" && s.cfg.carrierCheck, onCampaign,
		kind == "calls", healthMinCalls, healthLowAnswer, healthDays).Scan(&from)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.noNumberFor(ctx, sc.orgID, kind)
	}
	return from, err
}

// noNumberFor says why none of the agency's numbers can be used. The platform's spare number is only for an agency that has none at all:
// it must never carry calls that a hold or a lock stopped.
func (s *server) noNumberFor(ctx context.Context, org, kind string) (string, error) {
	var has, usable int
	if err := s.st.db.QueryRow(ctx, `SELECT count(*)::int, count(*) FILTER (WHERE held_at IS NULL AND locked_at IS NULL AND unpaid_at IS NULL)::int FROM numbers WHERE org_id = $1 AND `+kind, org).Scan(&has, &usable); err != nil {
		return "", err
	}
	switch {
	case has == 0 && s.cfg.fromNumber != "":
		return s.cfg.fromNumber, nil
	case has == 0:
		return "", conflictErr("Your agency has no phone number yet. Caller Whale gives agencies their numbers: write to support.")
	case usable == 0:
		return "", conflictErr("All of your agency's phone numbers are on hold or locked, or not paid for. Its owner sees why under Phone numbers in their dashboard.")
	}
	return "", conflictErr("None of your agency's phone numbers can be used for this. Its owner can give you one, or open one to everyone, under Phone numbers in their dashboard.")
}

// localPresence says whether the agency calls each lead from its number nearest them (on unless switched off).
func (s *server) localPresence(ctx context.Context, org string) bool {
	on := true
	_ = s.st.db.QueryRow(ctx, `SELECT local_presence FROM sms_settings WHERE org_id = $1`, org).Scan(&on)
	return on
}

// putLocalPresence is part of PUT /api/v1/sms/settings: the owner or an admin switches local presence on or off.
func (s *server) putLocalPresence(ctx context.Context, sc scope, on bool) error {
	if !sc.can("admin") {
		return forbidden("Only the owner or an admin changes this.")
	}
	_, err := s.st.db.Exec(ctx, `INSERT INTO sms_settings (org_id, local_presence) VALUES ($1, $2)
		ON CONFLICT (org_id) DO UPDATE SET local_presence = EXCLUDED.local_presence`, sc.orgID, on)
	return err
}

// contactWindow is the agency's hours for calling and texting leads (8:00 to 21:00 unless it chose shorter), in its time zone (D151).
func (s *server) contactWindow(ctx context.Context, org string) (from, until int, zone *time.Location) {
	from, until = textFromHour, textUntilHour
	_ = s.st.db.QueryRow(ctx, `SELECT contact_from, contact_until FROM sms_settings WHERE org_id = $1`, org).Scan(&from, &until)
	return from, until, s.agencyZone(ctx, org)
}

// mayContactNow refuses a call or text outside those hours in the lead's own time (lead_zones.go: from their number's area code, in
// every zone it spans), or the agency's when the number does not say. A number the server opened by itself has no hours (anyHour).
func (s *server) mayContactNow(ctx context.Context, org, phone string) error {
	if (s.cfg.simulate && s.cfg.anyHours) || s.anyHour(phone) {
		return nil
	}
	from, until, zones, state := s.leadWindow(ctx, org, phone)
	if !insideHours(s.now(), zones, state, from, until) {
		if len(leadZones(phone)) == 0 { // the clock is the agency's, not the lead's
			return &apiError{http.StatusConflict, "outside_hours", "It is " + s.now().In(zones[0]).Format("Monday 15:04") + " in your agency's time zone. This number does not say where it is, so it is called and texted only between " + windowLabel(s.now(), zones[0], state, from, until) + " your agency's time."}
		}
		return &apiError{http.StatusConflict, "outside_hours", "It is " + s.now().In(zones[0]).Format("Monday 15:04") + " where this lead lives. On that day the law there lets them be called and texted only between " + windowLabel(s.now(), zones[0], state, from, until) + " their time."}
	}
	return nil
}

// anyHour is whether a number may be called and texted at any hour: one outside +1 that TELNYX_ALLOWED_PREFIXES lists whole, as the
// owner of the platform chose it by itself. The United States and Canada, and countries opened by their prefix, keep the hours.
func (s *server) anyHour(phone string) bool {
	to := e164(phone)
	return len(to) > maxPrefix && !strings.HasPrefix(to, "+1") && slices.Contains(s.cfg.allowedPrefixes, to)
}

// leadWindow is the hours and the zones that count for one lead's number.
func (s *server) leadWindow(ctx context.Context, org, phone string) (from, until int, zones []*time.Location, state string) {
	from, until, zone := s.contactWindow(ctx, org)
	if zones = leadZones(phone); len(zones) == 0 {
		zones = []*time.Location{zone}
	}
	return from, until, zones, leadState(phone)
}

func hourLabel(h int) string { return time.Date(2000, 1, 1, h, 0, 0, 0, time.UTC).Format("15:04") }

// windowLabel is the hours that count in a zone on t's day there, as "09:00 and 21:00".
func windowLabel(t time.Time, zone *time.Location, state string, from, until int) string {
	lo, hi := localWindow(t, zone, state, from, until)
	if lo >= hi {
		return "no time at all"
	}
	clock := func(m int) string { return time.Date(2000, 1, 1, m/60, m%60, 0, 0, time.UTC).Format("15:04") }
	return clock(lo) + " and " + clock(hi)
}

// putContactHours is part of PUT /api/v1/sms/settings: the owner or an admin shortens the hours, never past 8:00 to 21:00.
func (s *server) putContactHours(ctx context.Context, sc scope, from, until int) error {
	if !sc.can("admin") {
		return forbidden("Only the owner or an admin changes this.")
	}
	if from < textFromHour || until > textUntilHour || until <= from {
		return bad("Choose hours inside 8:00 to 21:00.")
	}
	_, err := s.st.db.Exec(ctx, `INSERT INTO sms_settings (org_id, contact_from, contact_until) VALUES ($1, $2, $3)
		ON CONFLICT (org_id) DO UPDATE SET contact_from = EXCLUDED.contact_from, contact_until = EXCLUDED.contact_until`, sc.orgID, from, until)
	return err
}

// ---- agents' status (D152) ----

// statusOf is a person's status: on a call when a call of theirs has not ended, else what they set (off when they set nothing).
func (s *server) statusOf(ctx context.Context, org, user string) (string, error) {
	var onCall bool
	if err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM calls WHERE org_id = $1 AND user_id = $2 AND ended_at IS NULL AND created_at > $3)`,
		org, user, s.now().Add(-4*time.Hour)).Scan(&onCall); err != nil {
		return "", err
	}
	if onCall {
		return "on_call", nil
	}
	status := "off"
	err := s.st.db.QueryRow(ctx, `SELECT status FROM agent_status WHERE org_id = $1 AND user_id = $2`, org, user).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return status, err
}

func (s *server) setStatus(ctx context.Context, sc scope, status string) error {
	if !slices.Contains([]string{"available", "break", "meeting", "off"}, status) {
		return bad("A status is available, break, meeting or off; on a call is set by itself.")
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO agent_status (org_id, user_id, status, updated_at) VALUES ($1, $2, $3, now())
		ON CONFLICT (org_id, user_id) DO UPDATE SET status = EXCLUDED.status, updated_at = now()`, sc.orgID, sc.userID, status); err != nil {
		return err
	}
	// The CRM keeps each change, with when it was made, for attendance and timesheets. A failure there never stops the status:
	// the change waits and is sent again (sendStatuses) until the CRM takes it.
	if _, err := s.st.db.Exec(ctx, `INSERT INTO waiting_statuses (org_id, user_id, status, at) VALUES ($1, $2, $3, $4)`,
		sc.orgID, sc.userID, status, s.now()); err != nil {
		return err
	}
	if err := s.sendStatuses(ctx, sc.orgID, sc.userID); err != nil {
		log.Printf("WARN telling the CRM a status change: %v", err)
	}
	return nil
}

// sendStatuses hands waiting status changes to the CRM, each person's in the order they were made, and removes each it takes. A
// person whose change the CRM did not take keeps their later ones waiting too, so the CRM never sees them out of order. One the
// CRM refuses as wrong is dropped. With org and user empty it sends everyone's.
func (s *server) sendStatuses(ctx context.Context, org, user string) error {
	rows, err := s.st.db.Query(ctx, `SELECT id, org_id::text, user_id::text, status, at FROM waiting_statuses
		WHERE ($1 = '' OR (org_id::text = $1 AND user_id::text = $2)) ORDER BY id LIMIT 500`, org, user)
	if err != nil {
		return err
	}
	type waiting struct {
		id                int64
		org, user, status string
		at                time.Time
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (waiting, error) {
		var w waiting
		err := r.Scan(&w.id, &w.org, &w.user, &w.status, &w.at)
		return w, err
	})
	if err != nil {
		return err
	}
	stuck := map[string]bool{}
	var first error
	for _, w := range list {
		if stuck[w.org+"|"+w.user] {
			continue
		}
		err := s.crm.status(ctx, w.org, w.user, w.status, w.at)
		var refused errCRMRefused
		if err == nil || errors.As(err, &refused) {
			if err != nil {
				log.Printf("WARN the CRM refused a status change, dropped: %v", err)
			}
			if _, err := s.st.db.Exec(ctx, `DELETE FROM waiting_statuses WHERE id = $1`, w.id); err != nil {
				return err
			}
			continue
		}
		stuck[w.org+"|"+w.user] = true
		if first == nil {
			first = err
		}
		if _, err := s.st.db.Exec(ctx, `UPDATE waiting_statuses SET tries = tries + 1, error = $2, tried_at = now() WHERE id = $1`, w.id, truncate(err.Error(), 300)); err != nil {
			return err
		}
	}
	return first
}

// teamStatus is GET /api/v1/status: everyone's status for the owner, admins and team leads (who see their team's at work, D152);
// the person's own for anyone else.
func (s *server) teamStatus(ctx context.Context, sc scope) ([]map[string]any, error) {
	ids := []string{sc.userID}
	if sc.runsAgency() || len(sc.managed) > 0 {
		rows, err := s.st.db.Query(ctx, `SELECT user_id::text FROM agent_status WHERE org_id = $1 UNION SELECT DISTINCT user_id::text FROM calls WHERE org_id = $1 AND ended_at IS NULL`, sc.orgID)
		if err != nil {
			return nil, err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
	}
	out := []map[string]any{}
	for _, id := range ids {
		status, err := s.statusOf(ctx, sc.orgID, id)
		if err != nil {
			return nil, err
		}
		// Since when, for the live board's "for 12 min" (D427): the live call's start, else the last status change.
		var since *time.Time
		if err := s.st.db.QueryRow(ctx, `SELECT CASE WHEN $3 = 'on_call'
				THEN (SELECT min(created_at) FROM calls WHERE org_id = $1 AND user_id = $2 AND ended_at IS NULL)
				ELSE (SELECT updated_at FROM agent_status WHERE org_id = $1 AND user_id = $2) END`, sc.orgID, id, status).Scan(&since); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"user_id": id, "status": status, "since": since})
	}
	return out, nil
}

// ---- who an incoming call rings (D150) ----

// inboundTarget is who a lead's call rings: the lead's own agent; if they are not available, the team's other available agents; then
// its leads and deputies; "" sends it to voicemail in the lead's thread. Someone rings only when available with a calling login.
func (s *server) inboundTarget(ctx context.Context, org, numberOwner, from string) (string, error) {
	candidates := []string{}
	if found, err := s.crm.findLead(ctx, org, numberOwner, from); err == nil && found.Found {
		if lead, err := s.crm.lead(ctx, org, numberOwner, found.LeadID); err == nil {
			candidates = append(candidates, lead.AssigneeID)
			candidates = append(candidates, lead.TeamAgents...)
			candidates = append(candidates, lead.TeamLeads...)
			candidates = append(candidates, lead.TeamDeputies...)
		}
	} else {
		candidates = append(candidates, numberOwner) // a number with no lead behind it: the number's owner
	}
	seen := map[string]bool{}
	for _, id := range candidates {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		status, err := s.statusOf(ctx, org, id)
		if err != nil {
			return "", err
		}
		var login string
		_ = s.st.db.QueryRow(ctx, `SELECT sip_username FROM agent_credentials WHERE user_id = $1`, id).Scan(&login)
		if status != "available" || login == "" {
			continue
		}
		// Their status outlives their place: someone removed from the workspace, or no longer allowed to call, is not rung. If
		// the rules cannot be asked, the call goes on down the list and, at worst, to voicemail.
		if g, err := s.rules.grant(ctx, id, org, false); err != nil || !g.Allowed || !slices.Contains(g.Capabilities, "call") {
			continue
		}
		return id, nil
	}
	return "", nil
}
