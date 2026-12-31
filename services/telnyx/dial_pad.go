package telnyx

// The dial pad: a call to a number that is not a lead (D402). It is off until someone who manages callers turns it on. Every calling
// rule still applies: do not call, the staff's stops and caps, the area's rules, the hours, the countries and the budgets. The CRM
// answers for the number as it does for a lead (services/crm-core/dialer.go, dialerNumber). A number that is a lead is called as that
// lead. The call itself is kept here only: the CRM logs calls on leads, and its call log reads these from here (typedCalls).

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
)

// dialPadOn says whether this person may call numbers that are not leads: it is on for everyone who calls, for a team of theirs or
// one they lead, or for them.
func (s *server) dialPadOn(ctx context.Context, sc scope) (bool, error) {
	var on bool
	err := s.st.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM dial_pad WHERE org_id = $1 AND subject_id::text = ANY($2))`, sc.orgID,
		slices.Concat([]string{nilTeam, sc.userID}, sc.teams, sc.managed)).Scan(&on)
	return on, err
}

// dialPad is GET /api/v1/calls/dial-pad: whether it is on for the person, and, for someone who manages callers, who it is on for.
func (s *server) dialPad(ctx context.Context, sc scope) (map[string]any, error) {
	on, err := s.dialPadOn(ctx, sc)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"on": on && sc.can("call"), "can_change": sc.runsAgency() || len(sc.managed) > 0}
	if out["can_change"] == false {
		return out, nil
	}
	var subjects []string
	if err := s.st.db.QueryRow(ctx, `SELECT coalesce(array_agg(subject_id::text), '{}') FROM dial_pad WHERE org_id = $1 AND (NOT person OR subject_id = $2)`, sc.orgID, sc.userID).Scan(&subjects); err != nil {
		return nil, err
	}
	out["everyone"], out["me"] = slices.Contains(subjects, nilTeam), slices.Contains(subjects, sc.userID)
	out["can_change_everyone"] = sc.runsAgency()
	teams := []string{} // the agency's for the owner and admins, else those the person leads
	for _, id := range subjects {
		if id != nilTeam && id != sc.userID && (sc.runsAgency() || sc.leadsTeam(id)) {
			teams = append(teams, id)
		}
	}
	out["teams"], out["leads"] = teams, slices.Concat([]string{}, sc.managed)
	return out, nil
}

type dialPadSet struct {
	For    string `json:"for"` // everyone, team or me
	TeamID string `json:"team_id"`
	On     bool   `json:"on"`
}

// putDialPad is PUT /api/v1/calls/dial-pad {for, team_id, on}.
func (s *server) putDialPad(ctx context.Context, sc scope, ask dialPadSet) error {
	subject, allowed := "", false
	switch ask.For {
	case "everyone":
		subject, allowed = nilTeam, sc.runsAgency()
	case "team":
		if !validID(ask.TeamID) {
			return bad("Choose a team.")
		}
		subject, allowed = ask.TeamID, sc.runsAgency() || sc.leadsTeam(ask.TeamID)
	case "me":
		subject, allowed = sc.userID, sc.runsAgency() || len(sc.managed) > 0
	default:
		return bad("for is everyone, team or me.")
	}
	if !allowed {
		return forbidden("The owner and admins turn this on for the agency; a team lead for their team and themself.")
	}
	var err error
	if ask.On {
		_, err = s.st.db.Exec(ctx, `INSERT INTO dial_pad (org_id, subject_id, person, set_by) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, sc.orgID, subject, ask.For == "me", sc.userID)
	} else {
		_, err = s.st.db.Exec(ctx, `DELETE FROM dial_pad WHERE org_id = $1 AND subject_id = $2`, sc.orgID, subject)
	}
	return err
}

// whoToCall is the lead a call is for, or the typed number: with no lead_id, the CRM says whether the number may be called, and a
// number that is a lead the person may call is called as that lead.
func (s *server) whoToCall(ctx context.Context, sc scope, ask *dialAsk) (leadInfo, error) {
	if ask.LeadID == "" && ask.Phone != "" {
		to := e164(ask.Phone)
		if to == "" {
			return leadInfo{}, bad("That is not a number that can be dialled. For a number outside the US and Canada, start with + and the country code.")
		}
		number, err := s.crm.number(ctx, sc.orgID, sc.userID, to)
		var refused errCRMRefused
		if errors.As(err, &refused) {
			return leadInfo{}, conflictErr(refused.message)
		}
		if err != nil {
			return leadInfo{}, err
		}
		if number.LeadID == "" || !number.MayCall {
			if number.MayCall {
				on, err := s.dialPadOn(ctx, sc)
				if err != nil {
					return leadInfo{}, err
				}
				if !on {
					return leadInfo{}, &apiError{403, "dial_pad_off", "Calls to numbers that are not leads are off. The owner, an admin or your team lead can turn them on."}
				}
			}
			number.LeadID, number.Phone = "", to
			off := false
			ask.DetectMachine = &off // the person hears who or what answers (D418)
			return number, nil
		}
		ask.LeadID = number.LeadID
	}
	if !validID(ask.LeadID) {
		return leadInfo{}, bad("Choose a lead (lead_id) or type a number (phone).")
	}
	lead, err := s.crm.lead(ctx, sc.orgID, sc.userID, ask.LeadID)
	var refused errCRMRefused
	if errors.As(err, &refused) {
		return lead, notFound(refused.message)
	}
	return lead, err
}

// withinCaps counts the calls to numbers that are not leads toward the caps the CRM named: it has no record of these calls, so it
// says how many each cap leaves without them.
func (s *server) withinCaps(ctx context.Context, sc scope, lead leadInfo, to string) error {
	if lead.CallsLeftToday == nil && lead.CallsLeftNumber == nil {
		return nil
	}
	var toNumber, all int
	if err := s.st.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE to_number = $2), count(*) FROM calls WHERE org_id = $1 AND lead_id IS NULL
		AND direction = 'outgoing' AND call_control_id IS NOT NULL AND sip_code <> '403' AND created_at > now() - interval '24 hours'`, sc.orgID, to).Scan(&toNumber, &all); err != nil {
		return err
	}
	if lead.CallsLeftToday != nil && all >= *lead.CallsLeftToday {
		return conflictErr("This agency made as many calls as allowed in 24 hours.")
	}
	if lead.CallsLeftNumber != nil && toNumber >= *lead.CallsLeftNumber {
		return leadRefused("This number was called as often as allowed in 24 hours.")
	}
	return nil
}

// typedCalls is GET /api/v1/calls/typed: the finished calls to and from numbers that are not leads, for the CRM's call log, which has no lead to
// keep them on: the person's own, or everyone's for someone who sees the whole agency's leads (not only a team's); the last 90 days,
// newest first. Whoever called in is masked for someone who sees numbers masked, as in the Inbox (D163, D447), and until the CRM says
// how they see them; a number the person typed themselves is theirs to see.
func (s *server) typedCalls(q *req) error {
	seen, err := s.crm.strangers(q.r.Context(), q.sc.orgID, q.sc.userID, nil)
	if err != nil {
		log.Printf("WARN the CRM did not say how %s sees numbers: %v", q.sc.userID, err)
		seen.Masked = true
	}
	rows, err := s.st.db.Query(q.r.Context(), `SELECT jsonb_build_object('id', id, 'user_id', user_id, 'direction', direction,
			'phone', CASE WHEN direction = 'outgoing' THEN to_number WHEN $5 AND length(from_number) > 4 THEN '••• ' || right(from_number, 4) ELSE from_number END, 'started_at', coalesce(initiated_at, created_at),
			'answered_at', CASE direction WHEN 'incoming' THEN agent_answered_at ELSE answered_at END, 'ended_at', ended_at,
			'ended_by_contact', hangup_source = CASE direction WHEN 'incoming' THEN 'caller' ELSE 'callee' END,
			'outcome', outcome, 'recording_url', recording_url)
		FROM calls LEFT JOIN call_rings ON call_id = id WHERE org_id = $1 AND ($2 OR user_id = $3) AND lead_id IS NULL AND ended_at IS NOT NULL
			AND created_at > $4::timestamptz - interval '90 days' ORDER BY created_at DESC LIMIT 1000`, q.sc.orgID, slices.Contains(q.sc.scopes, "organization"), q.sc.userID, s.now(), seen.Masked)
	if err != nil {
		return err
	}
	calls, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return err
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"calls": calls})
	return nil
}
