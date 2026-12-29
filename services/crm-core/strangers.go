package crm

// Texts from numbers that are no lead (D447): what the phone service asks about them. It holds the texts; the CRM says how numbers are
// shown to a person, which numbers are leads of the agency after all, and makes one a lead when somebody answers.

import (
	"net/http"
	"slices"
	"strings"
)

// dialerStrangers is POST /internal/v1/dialer/strangers {org_id, user_id, phones}: whether the person sees numbers masked (D163) and may
// add leads, and which of the numbers are leads of the agency. Also those the person may not see: only the lead is named, so its texts
// reach whoever works it.
func (s *server) dialerStrangers(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	if sc.external() {
		return forbidden("Texts from unknown numbers are for the agency's own people.")
	}
	if len(ask.Phones) > 1000 {
		return bad("Ask about 1,000 numbers at a time.")
	}
	ctx := r.Context()
	shown, err := s.shownTo(ctx, sc)
	if err != nil {
		return err
	}
	byKey, keys := map[string][]string{}, []string{}
	for _, phone := range ask.Phones {
		if key := phoneKey(phone); key != "" {
			byKey[key] = append(byKey[key], phone)
			keys = append(keys, key)
		}
	}
	tx, err := s.st.begin(ctx, sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT DISTINCT ON (n.phone_key) n.phone_key, l.id::text, coalesce(l.assignee_id::text, '')
		FROM lead_numbers n JOIN leads l ON l.id = n.lead_id WHERE n.org_id = cw_org() AND n.phone_key = ANY($1::text[]) AND l.deleted_at IS NULL
		ORDER BY n.phone_key, l.updated_at DESC, l.id`, keys)
	if err != nil {
		return err
	}
	defer rows.Close()
	leads := []map[string]any{}
	for rows.Next() {
		var key, id, assignee string
		if err := rows.Scan(&key, &id, &assignee); err != nil {
			return err
		}
		for _, phone := range byKey[key] {
			leads = append(leads, map[string]any{"phone": phone, "lead_id": id, "assignee_id": assignee})
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"masked": masksStrangers(shown), "may_add": sc.can("edit"), "leads": leads})
	return nil
}

// masksStrangers is whether a person (shownTo) sees a number that is no lead's masked: as a lead of their own team would be.
func masksStrangers(sc scope) bool {
	return sc.maskPhones && !slices.ContainsFunc(sc.teamIDs, func(team string) bool { return slices.Contains(sc.fullTeams, team) })
}

// dialerStrangerLead is POST /internal/v1/dialer/stranger-lead {org_id, user_id, operation_id, phone, lead_id, payload: {name}}: the number
// becomes a lead, as the person: a new one by that name, or with lead_id the number of a lead there is, who writes from another phone.
// The same rules hold as for a lead added or changed in the app.
func (s *server) dialerStrangerLead(w http.ResponseWriter, r *http.Request, ask dialerAsk, sc scope) error {
	if phoneKey(ask.Phone) == "" {
		return bad("phone is required.")
	}
	sc, err := s.shownTo(r.Context(), sc)
	if err != nil {
		return err
	}
	o := op{ID: strings.ToLower(ask.OperationID), DeviceID: "dialer", internal: true}
	if ask.LeadID == "" {
		o.Kind, o.Payload = "lead.create", map[string]any{"name": asString(ask.Payload["name"]), "phone": ask.Phone, "source": "Texted us"}
	} else {
		o.Kind, o.Payload = "lead.update", map[string]any{"id": strings.ToLower(ask.LeadID), "changes": map[string]any{"phone": ask.Phone}}
	}
	res, err := s.apply(r.Context(), sc, o)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, res)
	return nil
}
