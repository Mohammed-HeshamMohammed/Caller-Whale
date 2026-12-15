package crm

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// checkPage is how many leads one answer of checkLeads holds at most.
const checkPage = 1000

// checkLeads is GET /internal/v1/projects/{id}/check-leads?after=&limit=: one page of a list's leads, in id order, for the Skip Tracing
// service (services/skip-tracing, DAT-11). A browser holds at most the 3,000 newest leads, so the check reads the whole list here. The
// service passes on the sign-in and agency of the person who asked, and gets only the leads that person sees. The gateway never lets
// /internal/ in from outside (classify): the page itself cannot page through a whole list this way (D164).
//
// The answer is {leads, next, total}: next is the last id while more may follow, total is counted on the first page only. last_call is
// what the last call to the lead's own number came to (call_events.meaning) and when: an answer long ago proves less than a recent one.
func (s *server) checkLeads(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("That list does not exist.")
	}
	if !q.sc.can("import") && !q.sc.can("review") {
		return forbidden("Your role cannot check lists.")
	}
	after := q.r.URL.Query().Get("after")
	if after != "" && !validID(after) {
		return bad("Send the last id of the page before in after.")
	}
	limit, _ := strconv.Atoi(q.r.URL.Query().Get("limit"))
	if limit < 1 || limit > checkPage {
		limit = checkPage
	}
	ctx := q.r.Context()
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	visible, args := leadVisible(q.sc, "l", []any{id})
	answer := map[string]any{}
	if after == "" {
		var total int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM leads l WHERE l.project_id = $1 AND `+visible, args...).Scan(&total); err != nil {
			return err
		}
		answer["total"] = total
	}
	args = append(args, after, limit)
	a, n := "$"+strconv.Itoa(len(args)-1), "$"+strconv.Itoa(len(args))
	leads, err := queryJSON(ctx, tx, `SELECT jsonb_build_object('id', l.id, 'name', l.name, 'phone', l.phone, 'email', l.email, 'verdict', l.verdict,
			'do_not_call', l.do_not_call, 'team_id', l.team_id, 'contacts', l.contacts, 'property', to_jsonb(p),
			'last_call', (SELECT jsonb_build_object('meaning', c.meaning, 'on', to_char(c.occurred_at AT TIME ZONE 'UTC', 'YYYY-MM-DD'))
				FROM call_events c WHERE c.lead_id = l.id AND (c.phone = '' OR c.phone = l.phone) ORDER BY c.occurred_at DESC LIMIT 1))
		FROM leads l LEFT JOIN properties p ON p.id = l.property_id
		WHERE l.project_id = $1 AND `+visible+` AND l.id > coalesce(nullif(`+a+`, '')::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
		ORDER BY l.id LIMIT `+n, args...)
	if err != nil {
		return err
	}
	last := ""
	for _, raw := range leads {
		var l struct {
			ID   string  `json:"id"`
			Team *string `json:"team_id"`
		}
		if err = json.Unmarshal(raw, &l); err != nil {
			return err
		}
		team := ""
		if l.Team != nil {
			team = *l.Team
		}
		// A masked number would be judged a wrong one, and the full one is not theirs to check (D163).
		if masksFor(q.sc, team) {
			return forbidden("Phone numbers are masked for you, so you cannot check this list. Ask the owner, an admin or a team lead to check it.")
		}
		last = l.ID
	}
	answer["leads"], answer["next"] = leads, ""
	if len(leads) == limit {
		answer["next"] = last
	}
	writeJSON(q.w, http.StatusOK, answer)
	return nil
}
