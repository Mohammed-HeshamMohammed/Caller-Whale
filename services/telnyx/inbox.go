package telnyx

// The text conversations the CRM's Inbox lists, and why a text may not go to a lead now, asked before anyone writes one (D446).

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	textListRows  = 100 // conversations sent
	textListPage  = 500 // and looked through at a time, for the ones the person may see
	textListPages = 10
)

// seenLead is a lead the person may see, as the CRM shows it to them: a caller gets the phone number masked (D163).
type seenLead struct {
	LeadID     string `json:"lead_id"`
	Name       string `json:"name"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	AssigneeID string `json:"assignee_id"`
}

func (c *crmClient) leadsSeen(ctx context.Context, org, user string, leads []string) ([]seenLead, error) {
	var out struct {
		Leads []seenLead `json:"leads"`
	}
	return out.Leads, c.post(ctx, "/internal/v1/dialer/leads-seen", map[string]any{"org_id": org, "user_id": user, "lead_ids": leads}, &out)
}

// texting is whether the person may text the lead now, and when not, why: code for the page (a link or a button that helps), message
// for the person.
type texting struct {
	Allowed bool   `json:"allowed"`
	Code    string `json:"code"`
	Message string `json:"message"`
	// Outside the lead's hours: when they open. A text written now can wait for it (send_at).
	OpensAt *time.Time `json:"opens_at,omitempty"`
}

func (s *server) texting(ctx context.Context, sc scope, lead leadInfo, thread threadRow, id string) (texting, error) {
	err := s.mayTextAtAll(ctx, sc, false)
	to := ""
	if err == nil {
		to, err = s.mayTextLead(ctx, sc, lead, thread, id, false)
	}
	if err == nil {
		var none *apiError
		if _, err = s.numberFor(ctx, sc, lead, "", "texts"); errors.As(err, &none) && none.code == "refused" {
			err = textRefused("no_number", none.message)
		}
	}
	if err == nil {
		err = s.mayContactNow(ctx, sc.orgID, to)
	}
	var refused *apiError
	if errors.As(err, &refused) && refused.status < http.StatusInternalServerError {
		out := texting{Code: refused.code, Message: refused.message}
		if refused.code == "outside_hours" {
			from, until, zones, state := s.leadWindow(ctx, sc.orgID, to)
			if at := nextInsideHours(s.now(), zones, state, from, until); insideHours(at, zones, state, from, until) {
				out.OpensAt = &at
			}
		}
		return out, nil
	}
	return texting{Allowed: err == nil}, err
}

// shown is a text as the person may see it: the lead's number as the CRM shows it to them.
func (l leadInfo) shown(m smsRow) smsRow {
	if l.PhoneShown == "" || l.PhoneShown == l.Phone {
		return m
	}
	if m.Direction == "incoming" {
		m.FromNumber = l.PhoneShown
	} else {
		m.ToNumber = l.PhoneShown
	}
	return m
}

// textConversation is one line of the Inbox.
type textConversation struct {
	LeadID       string     `json:"lead_id"`
	StrangerID   string     `json:"stranger_id,omitempty"` // instead of lead_id: a number that is no lead yet (strangers.go)
	Name         string     `json:"name"`
	Address      string     `json:"address"`
	Phone        string     `json:"phone"`
	Direction    string     `json:"direction"` // of the latest text
	Body         string     `json:"body"`
	Status       string     `json:"status"`
	UserID       *string    `json:"user_id"`
	At           time.Time  `json:"at"`
	SenderID     string     `json:"sender_id"` // who answers the lead
	WaitingSince *time.Time `json:"waiting_since"`
	Unread       bool       `json:"unread"`
	Archived     bool       `json:"archived"`
}

// textList is GET /api/v1/sms/threads?since=: the latest conversations of the leads the person sees, and of the unknown numbers, newest
// first, or with since only those that changed after it. "at" is what to ask from next time; "linked" are unknown numbers that became
// leads.
func (s *server) textList(ctx context.Context, sc scope, since *time.Time) (map[string]any, error) {
	// Ten seconds are asked twice: a text saved just before this may only show up just after.
	var at time.Time
	if err := s.st.db.QueryRow(ctx, `SELECT now() - interval '10 seconds'`).Scan(&at); err != nil {
		return nil, err
	}
	// The unknown numbers first: one that is a lead by now is linked to it, and listed as the lead's.
	list, more, err := s.strangerList(ctx, sc, since)
	if err != nil {
		return nil, err
	}
	linked, err := s.linkedSince(ctx, sc.orgID, since)
	if err != nil {
		return nil, err
	}
	seen, order := map[string]seenLead{}, []string{}
	for page := 0; page < textListPages && len(order) < textListRows; page++ {
		var rows pgx.Rows
		var err error
		if since == nil {
			rows, err = s.st.db.Query(ctx, `SELECT lead_id::text FROM sms_messages WHERE org_id = $1 AND lead_id IS NOT NULL
				GROUP BY lead_id ORDER BY max(created_at) DESC, lead_id LIMIT $2 OFFSET $3`, sc.orgID, textListPage, page*textListPage)
		} else {
			rows, err = s.st.db.Query(ctx, `SELECT lead_id::text FROM (
					SELECT lead_id FROM sms_messages WHERE org_id = $1 AND updated_at >= $4 AND lead_id IS NOT NULL
					UNION SELECT lead_id FROM sms_alerts WHERE org_id = $1 AND created_at >= $4 AND kind <> 'callback' AND $5::uuid = ANY(to_users)) x
				ORDER BY lead_id LIMIT $2 OFFSET $3`, sc.orgID, textListPage, page*textListPage, *since, sc.userID)
		}
		if err != nil {
			return nil, err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		if len(ids) > 0 {
			leads, err := s.crm.leadsSeen(ctx, sc.orgID, sc.userID, ids)
			if err != nil {
				return nil, err
			}
			for _, l := range leads {
				seen[l.LeadID] = l
			}
			for _, id := range ids {
				if _, ok := seen[id]; ok {
					order = append(order, id)
				}
			}
		}
		if len(ids) < textListPage {
			break
		}
	}
	if len(order) > textListRows {
		order, more = order[:textListRows], true
	}
	rows, err := s.st.db.Query(ctx, `SELECT l.id::text, m.direction, left(m.body, 300), m.status, m.user_id::text, m.created_at, coalesce(t.holder_id::text, ''), t.waiting_since,
			m.direction = 'incoming' AND m.created_at > coalesce(k.read_at, '-infinity'),
			k.archived_at IS NOT NULL AND NOT (m.direction = 'incoming' AND m.created_at > k.archived_at),
			EXISTS (SELECT 1 FROM sms_alerts a WHERE a.org_id = $1 AND a.lead_id = l.id AND a.kind <> 'callback' AND $3::uuid = ANY(a.to_users) AND NOT ($3::uuid = ANY(a.seen_by)))
		FROM unnest($2::text[]::uuid[]) l(id)
		JOIN LATERAL (SELECT * FROM sms_messages m WHERE m.org_id = $1 AND m.lead_id = l.id ORDER BY m.created_at DESC, m.id DESC LIMIT 1) m ON true
		LEFT JOIN sms_threads t ON t.org_id = $1 AND t.lead_id = l.id
		LEFT JOIN sms_marks k ON k.org_id = $1 AND k.user_id = $3 AND k.lead_id = l.id
		ORDER BY m.created_at DESC, l.id`, sc.orgID, order, sc.userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c textConversation
		var fresh, told bool
		if err := rows.Scan(&c.LeadID, &c.Direction, &c.Body, &c.Status, &c.UserID, &c.At, &c.SenderID, &c.WaitingSince, &fresh, &c.Archived, &told); err != nil {
			return nil, err
		}
		l := seen[c.LeadID]
		c.Name, c.Address, c.Phone = l.Name, l.Address, l.Phone
		if c.SenderID == "" {
			c.SenderID = l.AssigneeID
		}
		// New to whoever answers the lead, and to the leads and deputies once it waited too long. Everyone else only reads along.
		c.Unread = told || fresh && (c.SenderID == sc.userID || c.SenderID == "" && sc.can("message"))
		c.Archived = c.Archived && !told
		list = append(list, c)
	}
	slices.SortStableFunc(list, func(a, b textConversation) int { return b.At.Compare(a.At) })
	return map[string]any{"at": at, "conversations": list, "linked": linked, "more": more}, rows.Err()
}

// markThread keeps that the person read the conversation, or put it away (until the lead writes again).
func (s *server) markThread(ctx context.Context, sc scope, lead, action string) error {
	set := map[string]string{"read": "read_at = now()", "archive": "read_at = now(), archived_at = now()", "unarchive": "archived_at = NULL"}[action]
	if _, err := s.st.db.Exec(ctx, `INSERT INTO sms_marks (org_id, user_id, lead_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, sc.orgID, sc.userID, lead); err != nil {
		return err
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE sms_marks SET `+set+` WHERE org_id = $1 AND user_id = $2 AND lead_id = $3`, sc.orgID, sc.userID, lead); err != nil {
		return err
	}
	if action == "unarchive" {
		return nil
	}
	_, err := s.st.db.Exec(ctx, `UPDATE sms_alerts SET seen_by = array_append(seen_by, $3::uuid)
		WHERE org_id = $1 AND lead_id = $2 AND kind <> 'callback' AND $3::uuid = ANY(to_users) AND NOT ($3::uuid = ANY(seen_by))`, sc.orgID, lead, sc.userID)
	return err
}

// parseSince reads ?since=.
func parseSince(given string) (*time.Time, error) {
	if given = strings.TrimSpace(given); given == "" {
		return nil, nil
	}
	at, err := time.Parse(time.RFC3339, given)
	if err != nil {
		return nil, bad("since is a moment, like 2026-12-01T00:00:00Z.")
	}
	return &at, nil
}
