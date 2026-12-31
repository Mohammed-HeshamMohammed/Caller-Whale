package crm

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

// phoneMarks are what people put between a phone number's digits (phoneText).
const phoneMarks = "+-()./ ,;:#*\u00a0\u2010\u2011\u2012\u2013\u2014\u2015"

// leadSearch is what a search of leads asks for, from the address: the rows (leads as l, their properties as p) it finds, among those the
// person sees. The Leads page's list and map read it the same way, so both show the same leads.
func leadSearch(q *req) (where string, args []any, term string, err error) {
	query := q.r.URL.Query()
	term = strings.TrimSpace(query.Get("q"))
	if term != "" && (len([]rune(term)) < 2 || len(term) > 100) {
		return "", nil, "", bad("Type at least two characters to search.")
	}
	if term != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
		args = append(args, "%"+escaped+"%", escaped+"%")
		// Letters are compared as plain ones, which is several times faster; a search with others (ñ, é) knows their capitals too.
		plain := ` COLLATE "C"`
		if strings.ContainsFunc(term, func(r rune) bool { return r > unicode.MaxASCII }) {
			plain = ``
		}
		phone := `l.phone` + plain + ` ILIKE $1`
		if digits := searchDigits(term); len(digits) >= 3 && !strings.ContainsFunc(term, isNotPhone) {
			// A phone typed any way (813 555-0100, +1 (813)...) is compared by its digits.
			args = append(args, "%"+digits+"%")
			phone = `translate(l.phone, '` + phoneMarks + `', '') LIKE $3`
		}
		name := `l.name` + plain + ` ILIKE $1`
		if q.sc.maskPhones {
			name, phone, args = searchMasked(q.sc, term, name, phone, args)
		}
		// Every lead of the workspace is looked at: the row rules keep an index from finding text (a rule comes before any test that could
		// show a hidden row), so what is read is kept small instead, in the indexes leads_search and properties_search (db.go), never the
		// leads themselves. The workspace is named here because the rules alone do not lead to its part of an index.
		where = `l.org_id = cw_org() AND l.deleted_at IS NULL AND (` + name + ` OR (l.email <> '' AND l.email` + plain + ` ILIKE $1) OR (l.phone <> '' AND ` + phone + `)
			OR l.property_id IN (SELECT a.id FROM properties a WHERE a.org_id = cw_org() AND (a.address` + plain + ` ILIKE $1 OR a.city` + plain + ` ILIKE $2 OR a.postal_code` + plain + ` ILIKE $2))) AND `
	}
	// The person's own scopes are written into the query (leadVisible): the cw_visible_lead function runs a query for every lead it is asked
	// about, which counted a workspace of hundreds of thousands in minutes while the page showed "0 leads".
	visible, args := leadSeen(q.sc, "l", args)
	where += visible
	if term == "" {
		where = `l.archived_at IS NULL AND ` + where
	}
	// What the Calls queue, a list's rows and the mail picker ask for: one list, leads that can be called (a phone number, not closed),
	// leads with an email.
	if project := strings.TrimSpace(query.Get("project")); project != "" {
		if !uuidPattern.MatchString(project) {
			return "", nil, "", bad("That list does not exist.")
		}
		args = append(args, project)
		where += ` AND l.project_id = $` + strconv.Itoa(len(args))
	}
	// One of the person's teams, from the CRM's team switch (WEB-03, D78, D180). leadSeen above already limits it to what the asker may
	// see, so a team outside their reach gives none.
	if team := strings.TrimSpace(query.Get("team")); team != "" {
		if !uuidPattern.MatchString(team) {
			return "", nil, "", bad("That team does not exist.")
		}
		args = append(args, team)
		where += ` AND l.team_id = $` + strconv.Itoa(len(args))
	}
	if query.Get("callable") == "1" {
		where += ` AND l.phone <> '' AND l.stage <> 'Closed' AND l.archived_at IS NULL`
	}
	// The callbacks whose time has come: what the Calls queue starts with.
	if query.Get("due") == "1" {
		where += ` AND l.next_action_at <= now()`
	}
	if query.Get("email") == "1" {
		where += ` AND l.email <> ''`
	}
	// One person's leads (the Team page's "Active leads"), or nobody's. leadSeen above already limits it to what the asker may see,
	// so a team lead filtering by someone outside their teams gets none.
	switch assignee := strings.TrimSpace(query.Get("assignee")); {
	case assignee == "unassigned":
		where += ` AND l.assignee_id IS NULL`
	case assignee != "":
		if !uuidPattern.MatchString(assignee) {
			return "", nil, "", bad("That person does not exist.")
		}
		args = append(args, assignee)
		where += ` AND l.assignee_id = $` + strconv.Itoa(len(args))
	}
	if stage := strings.TrimSpace(query.Get("stage")); stage != "" && len(stage) <= 40 {
		args = append(args, stage)
		where += ` AND l.stage = $` + strconv.Itoa(len(args))
	}
	return where, args, term, nil
}

// searchMasked is a search's tests of a lead's name and phone for someone who may see its number masked: a search must not find out, digit by
// digit, a number that is hidden from them (nor a lead's name that is its number). The last four digits they see find it, and so does the
// whole number, which they then have already.
func searchMasked(sc scope, term, name, phone string, args []any) (string, string, []any) {
	args = append(args, uuidArray(sc.fullTeams))
	shown := `(NOT cw_external() AND coalesce(l.show_number, l.team_id = ANY($` + strconv.Itoa(len(args)) + `::uuid[]), false))`
	phone = `(` + shown + ` AND ` + phone + `)`
	digits := onlyDigits(term)
	if len(digits) < 3 || strings.ContainsFunc(term, isNotPhone) {
		return name, phone, args
	}
	plain := `translate(l.phone, '` + phoneMarks + `', '')`
	if len(digits) <= 4 {
		phone = `(` + phone + ` OR right(` + plain + `, 4) LIKE $3)`
	} else if len(digits) >= 10 {
		args = append(args, "%"+digits[len(digits)-10:])
		phone = `(` + phone + ` OR ` + plain + ` LIKE $` + strconv.Itoa(len(args)) + `)`
	}
	return `(` + shown + ` AND ` + name + `)`, phone, args
}

// leadPlace joins a lead's property. The workspace is named so that properties_search answers it, not the properties themselves.
const leadPlace = ` LEFT JOIN properties p ON p.id = l.property_id AND p.org_id = cw_org()`

// leadOrder is the order a list of leads comes in, and what it needs joined to the leads (l): "newest", the most recently added first (the
// Leads page, so an import's leads appear at the top batch by batch); one of that page's column titles, down or up, a blank always last;
// otherwise by name. Someone who may not see values cannot tell them from the order either.
func leadOrder(sort string, desc bool, sc scope) (from, order string) {
	way := ""
	if desc {
		way = " DESC"
	}
	by := ""
	switch sort {
	case "newest":
		return "", ` ORDER BY l.created_at DESC, l.id DESC`
	case "property":
		from, by = leadPlace, `lower(nullif(p.address, ''))`
	case "assignee":
		from, by = ` LEFT JOIN people w ON w.user_id = l.assignee_id`, `lower(nullif(w.name, ''))`
	case "phone":
		by = `nullif(l.phone, '')`
	case "email":
		by = `lower(nullif(l.email, ''))`
	case "stage":
		by = `array_position(ARRAY['` + strings.Join(leadStages, `', '`) + `'], l.stage)`
	case "priority":
		by = `array_position(ARRAY['Low', 'Normal', 'High'], l.priority)`
	case "next":
		by = `l.next_action_at`
	case "value":
		if !sc.can("finance") {
			return leadOrder("newest", false, sc)
		}
		by = `l.value_amount`
	default: // the property owner
		return "", ` ORDER BY l.name` + way + `, l.id` + way
	}
	return from, ` ORDER BY ` + by + way + ` NULLS LAST, l.created_at DESC, l.id DESC`
}

// searchLeads finds leads the person may see by name, phone, email or address, a page at a time. A snapshot carries only a window of a big
// workspace; this is how the rest is reached. Answers {"leads": [...], "total": n}: the leads as the snapshot sends them.
// Without `q` it browses every lead the person may see (archived ones left out), optionally of one `stage`: that is how the Leads page
// pages through a workspace of hundreds of thousands, in the order of `sort` and `dir` (leadOrder). `count=0` skips the total (the caller already knows it).
// A search finds names, emails and addresses by any part, phones by their digits whatever the format, city and ZIP from their start.
func (s *server) searchLeads(q *req) error {
	ctx := q.r.Context()
	query := q.r.URL.Query()
	where, args, term, err := leadSearch(q)
	if err != nil {
		return err
	}
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 50
	}
	offset, _ := strconv.Atoi(query.Get("offset"))
	offset = min(max(offset, 0), 100_000_000) // past any list, and still a number that can be added to
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	body := map[string]any{}
	count := query.Get("count") != "0"
	from, order := leadOrder(query.Get("sort"), query.Get("dir") == "desc", q.sc)
	if query.Get("due") == "1" {
		from, order = "", ` ORDER BY l.next_action_at, l.id`
	}
	most, skip := limit, offset
	if term != "" || from != "" {
		if err = roomToSearch(ctx, tx); err != nil {
			return err
		}
	}
	if term != "" {
		if count {
			// One look through the leads gives the count and the page. It counts up to 10,001 matches: enough to say "10,000+" without
			// finding every match of a very common term.
			most, skip = max(offset+limit, 10001), 0
		}
	} else if count {
		var total int64
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM leads l WHERE `+where, args...).Scan(&total); err != nil {
			return err
		}
		body["total"], body["total_capped"] = total, false
	}
	// First which leads, from the indexes alone, then the whole of only those: a list of hundreds of thousands read each one with its
	// property to show a hundred.
	rows, _ := tx.Query(ctx, `SELECT l.id::text FROM leads l`+from+` WHERE `+where+order+` LIMIT `+strconv.Itoa(most)+` OFFSET `+strconv.Itoa(skip), args...)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if term != "" && count {
		body["total"], body["total_capped"] = min(len(ids), 10001), len(ids) > 10000
		ids = ids[min(offset, len(ids)):min(offset+limit, len(ids))]
	}
	leads, err := queryJSON(ctx, tx, `SELECT to_jsonb(l) || jsonb_build_object('property', to_jsonb(p)) || `+readOnly(q.sc, "l")+` || `+leadTagsColumn("l")+` FROM leads l LEFT JOIN properties p ON p.id = l.property_id`+strings.Replace(from, leadPlace, "", 1)+` WHERE l.id = ANY($1::uuid[])`+order, ids)
	if err != nil {
		return err
	}
	for i, raw := range leads {
		if leads[i], err = redactRaw(raw, q.sc); err != nil {
			return err
		}
	}
	// The queue is in the order of who was never called, and Auto dial calls nobody too often: the calls come with its leads.
	if query.Get("callable") == "1" {
		if body["calls"], err = queryJSON(ctx, tx, `SELECT `+callAs(callsLead)+` FROM call_events c WHERE c.lead_id = ANY($1::uuid[]) AND (NOT cw_external() OR c.shared_with_client)`, ids); err != nil {
			return err
		}
	}
	// Paging through leads counts toward unusual access (D164): a page of 20 counts as one lead opened.
	s.noteAccess(q, "", (len(leads)+19)/20)
	body["leads"] = leads
	writeJSON(q.w, http.StatusOK, body)
	return nil
}

// roomToSearch lets this transaction keep the properties a search or the map finds in memory: past the server's usual few megabytes PostgreSQL
// would look for each lead's property in a list instead.
func roomToSearch(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT set_config('work_mem', '64MB', true)`)
	return err
}

// leadDetails answers what hangs off one lead: its tasks, notes, calls, handoffs and deals. A device holding only a window of a big workspace
// asks for them when a lead outside the window is opened, instead of the snapshot carrying the details of every lead. The same rules as the
// snapshot apply: a lead the person cannot see answers as if it did not exist, and an outside viewer gets only what was shared with them.
func (s *server) leadDetails(q *req) error {
	ctx := q.r.Context()
	id := q.r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		return notFound("That lead does not exist.")
	}
	tx, err := s.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var visible bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM leads l WHERE l.id = $1 AND cw_seen_lead(l.id))`, id).Scan(&visible); err != nil {
		return err
	}
	if !visible {
		return notFound("That lead does not exist.")
	}
	body := map[string]any{"deals": []json.RawMessage{}}
	// The lead itself comes too: a page that lost it from this device's window (a fresh snapshot, a reset) gets it back.
	lead, err := queryJSON(ctx, tx, `SELECT to_jsonb(l) || jsonb_build_object('property', to_jsonb(p)) || `+readOnly(q.sc, "l")+` || `+leadTagsColumn("l")+` FROM leads l LEFT JOIN properties p ON p.id = l.property_id WHERE l.id = $1`, id)
	if err != nil {
		return err
	}
	for i, raw := range lead {
		if lead[i], err = redactRaw(raw, q.sc); err != nil {
			return err
		}
	}
	// Who opened which lead (D165), and far more than usual (D164).
	if len(lead) > 0 {
		s.noteAccess(q, id, 1)
	}
	body["leads"] = lead
	for name, sql := range map[string]string{
		"tasks":    taskVisible + ` AND t.lead_id = $1`,
		"notes":    `SELECT to_jsonb(n) FROM notes n WHERE n.lead_id = $1 AND cw_note_seen(n.visibility)`,
		"calls":    `SELECT ` + callAs(callsLead) + ` FROM call_events c WHERE c.lead_id = $1 AND (NOT cw_external() OR c.shared_with_client)`,
		"handoffs": `SELECT to_jsonb(h) FROM handoffs h WHERE h.lead_id = $1 AND NOT cw_external()`,
		// Co-owners: other leads at the same property under another name, each kept as its own lead (linkCoOwners).
		"related": `SELECT jsonb_build_object('id', b.id, 'name', b.name, 'kind', k.kind) FROM lead_links k JOIN leads b ON b.id = k.related_id
			WHERE k.lead_id = $1 AND b.deleted_at IS NULL AND cw_seen_lead(b.id) ORDER BY b.name`,
	} {
		if body[name], err = queryJSON(ctx, tx, sql, id); err != nil {
			return err
		}
	}
	if deals := dealsFor(q.sc); deals != "" {
		if body["deals"], err = queryJSON(ctx, tx, deals+`d.lead_id = $1 AND cw_visible_lead(d.lead_id)`, id); err != nil {
			return err
		}
	}
	writeJSON(q.w, http.StatusOK, body)
	return nil
}

// searchDigits are the digits a phone typed into a search is looked for by. The 1 before a whole US number is its country, which many
// lists leave out.
func searchDigits(term string) string {
	digits := onlyDigits(term)
	if len(digits) == 11 && digits[0] == '1' {
		return digits[1:]
	}
	return digits
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// isNotPhone is a character a typed phone number does not have (digits, spaces, +, -, dots and brackets are fine).
func isNotPhone(r rune) bool { return !strings.ContainsRune("0123456789 +-().", r) }
