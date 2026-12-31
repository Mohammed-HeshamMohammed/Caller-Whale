package telnyx

// A call that comes in: who it rings, in turn, and the voicemail when nobody takes it. The service answers it first, so the caller hears
// something; someone "answered" only when their own phone did (agent_answered_at).

import (
	"context"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// ringFor is how many seconds each person is rung, in turn. The only one who can take the call (a Solo owner, say) is rung for ringAlone:
// nobody comes after them.
var ringFor = []int{12, 20}

const ringAlone = 30

const (
	voicemailNotice  = "Sorry, nobody can take your call right now. Please leave a message after the beep, and we will call you back."
	voicemailSeconds = 180
)

func clientState(state string) string { return base64.StdEncoding.EncodeToString([]byte(state)) }

// sipUser is the login of a person's browser phone; "" when they have none.
func (s *server) sipUser(ctx context.Context, user string) string {
	var login string
	_ = s.st.db.QueryRow(ctx, `SELECT sip_username FROM agent_credentials WHERE user_id = $1`, user).Scan(&login)
	return login
}

// inboundTarget is who a call rings next: the lead's own agent; then the team's other people, its leads and deputies, and the number's
// owner; "" when nobody is left. Someone rings once, and only when available with a calling login.
func (s *server) inboundTarget(ctx context.Context, org, numberOwner string, lead leadInfo, rung []string) (string, error) {
	candidates := []string{}
	if lead.Found {
		candidates = append(candidates, lead.AssigneeID)
		candidates = append(candidates, lead.TeamAgents...)
		candidates = append(candidates, lead.TeamLeads...)
		candidates = append(candidates, lead.TeamDeputies...)
	}
	candidates = append(candidates, numberOwner)
	seen := map[string]bool{"": true}
	for _, id := range rung {
		seen[id] = true
	}
	for _, id := range candidates {
		if seen[id] {
			continue
		}
		seen[id] = true
		status, err := s.statusOf(ctx, org, id)
		if err != nil {
			return "", err
		}
		if status != "available" || s.sipUser(ctx, id) == "" {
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

// takeIncoming starts a call that came in. When the owner has calls recorded (D276) the caller first hears so, before anyone is rung, and
// is recorded once someone takes the call (react); a caller who could not be told is not recorded.
func (s *server) takeIncoming(ctx context.Context, c *callRow) {
	if s.recordsIncoming(ctx, c) {
		_, err := s.st.db.Exec(ctx, `UPDATE calls SET record = true, updated_at = now() WHERE id = $1`, c.ID)
		if err == nil {
			if err = s.carrier.action(ctx, c.ccid(), "speak", map[string]any{"payload": recordingNotice, "voice": "female", "service_level": "basic", "language": "en-US"}); err == nil {
				return // its end rings the first person
			}
			_, _ = s.st.db.Exec(ctx, `UPDATE calls SET record = false, updated_at = now() WHERE id = $1`, c.ID)
		}
		log.Printf("WARN call %s: it is not recorded, the caller was not told: %v", c.ID, err)
	}
	s.ringNext(ctx, c)
}

// recordsIncoming says whether a call that came in is recorded: the agency's calls are, or those of the team of the lead who calls.
func (s *server) recordsIncoming(ctx context.Context, c *callRow) bool {
	var everyone, teams bool
	if err := s.st.db.QueryRow(ctx, `SELECT coalesce(bool_or(team_id = $2::uuid), false), count(*) > 0 FROM call_recording WHERE org_id = $1`, c.OrgID, nilTeam).Scan(&everyone, &teams); err != nil {
		log.Printf("WARN call %s: whether it is recorded: %v", c.ID, err)
		return false
	}
	if everyone || s.cfg.recordCalls || !teams {
		return everyone || s.cfg.recordCalls
	}
	lead, err := s.crm.caller(ctx, c.OrgID, c.UserID, c.FromNumber)
	if err != nil || !lead.Found {
		return false
	}
	on, err := s.recordingOn(ctx, c.OrgID, lead.TeamID)
	return err == nil && on
}

// ringNext rings the next person for a call nobody has taken yet, or asks the caller for a voicemail. The call is the person's while it
// rings them; one nobody takes goes back to the lead's own agent, or the number's owner.
func (s *server) ringNext(ctx context.Context, c *callRow) {
	owner := c.UserID
	_ = s.st.db.QueryRow(ctx, `SELECT user_id::text FROM numbers WHERE phone_number = $1 AND org_id = $2`, c.ToNumber, c.OrgID).Scan(&owner)
	lead, err := s.crm.caller(ctx, c.OrgID, owner, c.FromNumber)
	if err != nil {
		log.Printf("WARN call %s: the CRM did not say who calls: %v", c.ID, err)
	}
	// Whose the call is now, whom it rang and, when nobody is left, since when the caller is asked for a voicemail.
	theirs := func(user string, rung []string, voicemail *time.Time) {
		if _, err := s.st.db.Exec(ctx, `WITH theirs AS (UPDATE calls SET user_id = $2, updated_at = now() WHERE id = $1)
			INSERT INTO call_rings (call_id, rung, voicemail_at) VALUES ($1, coalesce($3::text[], '{}'), $4)
			ON CONFLICT (call_id) DO UPDATE SET rung = EXCLUDED.rung, voicemail_at = EXCLUDED.voicemail_at`, c.ID, user, rung, voicemail); err != nil {
			log.Printf("WARN call %s: %v", c.ID, err)
		}
	}
	if lead.Found && c.LeadID == nil {
		if _, err := s.st.db.Exec(ctx, `UPDATE calls SET lead_id = $2, updated_at = now() WHERE id = $1`, c.ID, lead.LeadID); err != nil {
			log.Printf("WARN call %s: %v", c.ID, err)
		}
	}
	rung := slices.Clone(c.Rung)
	for len(rung) < len(ringFor) {
		person, err := s.inboundTarget(ctx, c.OrgID, owner, lead, rung)
		if err != nil {
			log.Printf("WARN call %s: whom to ring: %v", c.ID, err)
		}
		if person == "" {
			break
		}
		seconds := ringFor[len(rung)]
		rung = append(rung, person)
		if len(rung) == 1 {
			if next, err := s.inboundTarget(ctx, c.OrgID, owner, lead, rung); err == nil && next == "" {
				seconds = ringAlone
			}
		}
		// Theirs before it rings, so their screen can say who calls (ringing).
		theirs(person, rung, nil)
		if err = s.carrier.action(ctx, c.ccid(), "transfer", map[string]any{"to": "sip:" + s.sipUser(ctx, person) + "@sip.telnyx.com", "timeout_secs": seconds,
			"target_leg_client_state": clientState(c.ID + ":agent:" + person)}); err == nil {
			return
		}
		log.Printf("WARN call %s: ringing: %v", c.ID, err)
	}
	if lead.AssigneeID != "" {
		owner = lead.AssigneeID
	}
	now := s.now()
	theirs(owner, rung, &now)
	if err = s.carrier.action(ctx, c.ccid(), "speak", map[string]any{"payload": voicemailNotice, "voice": "female", "service_level": "basic", "language": "en-US"}); err != nil {
		log.Printf("WARN call %s: the voicemail notice: %v", c.ID, err)
		s.recordVoicemail(ctx, c)
	}
}

func (s *server) recordVoicemail(ctx context.Context, c *callRow) {
	if err := s.carrier.action(ctx, c.ccid(), "record_start", map[string]any{"format": "mp3", "channels": "single", "play_beep": true, "max_length": voicemailSeconds}); err != nil {
		log.Printf("WARN call %s: recording the voicemail: %v", c.ID, err)
	}
}

// ringing is GET /api/v1/calls/ringing: the incoming call that rings the asker or that they took, and who calls, as they may see it.
func (s *server) ringing(q *req) error {
	ctx := q.r.Context()
	c, err := s.loadCall(ctx, nil, `id = (SELECT id FROM calls JOIN call_rings ON call_id = id WHERE org_id = $1 AND user_id = $2 AND direction = 'incoming' AND report_state = 'live'
		AND ended_at IS NULL AND rung <> '{}' AND voicemail_at IS NULL AND created_at > now() - interval '4 hours' ORDER BY created_at DESC LIMIT 1)`,
		q.sc.orgID, q.sc.userID)
	if err != nil {
		return err
	}
	if c == nil {
		writeJSON(q.w, http.StatusOK, map[string]any{"call": nil})
		return nil
	}
	// The CRM says how much of the number they see (D163), a lead's or not. Until it answers, none of it is shown.
	lead, err := s.crm.caller(ctx, q.sc.orgID, q.sc.userID, c.FromNumber)
	phone := lead.PhoneShown
	if err != nil {
		log.Printf("WARN call %s: the CRM did not say who calls: %v", c.ID, err)
		phone = ""
	} else if phone == "" {
		phone = maskedNumber(c.FromNumber)
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"call": map[string]any{"id": c.ID, "direction": c.Direction, "lead_id": optional(lead.LeadID), "name": lead.Name,
		"phone": phone, "to": c.ToNumber, "answered_at": c.AgentAnsweredAt}})
	return nil
}

// foundCaller makes sure an incoming call names its lead, asked again when it is settled: the CRM may have been away while it rang.
func (s *server) foundCaller(ctx context.Context, tx pgx.Tx, c *callRow) error {
	if c.LeadID != nil {
		return nil
	}
	lead, err := s.crm.caller(ctx, c.OrgID, c.UserID, c.FromNumber)
	var refused errCRMRefused
	if errors.As(err, &refused) { // a hidden number: nobody can look it up
		return nil
	}
	if err != nil || !lead.Found {
		return err
	}
	c.LeadID = &lead.LeadID
	_, err = tx.Exec(ctx, `UPDATE calls SET lead_id = $2, updated_at = now() WHERE id = $1`, c.ID, lead.LeadID)
	return err
}
