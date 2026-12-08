package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Personal chats (build steps 6 and 7; D6, D10, D11, D36, D42, D60, D73): conversations that belong to the people in them, not to an
// agency. They live in a database of their own and are reached only by the /personal routes, which never read a workspace: the route
// alone decides the database. Reading, editing, reactions, polls and search are the agency chats' own handlers run against that
// database; starting a chat, changing a group's members and sending differ, and are here.
//
// Who can be brought into a personal chat (D11, D30, D34, D73):
//   - someone one knows (shares an agency with, or already has a direct personal chat with) comes in at once;
//   - anyone else gets a message request first, and nothing more reaches them until they accept;
//   - their "who can message me" setting can narrow that to people they know, or to nobody;
//   - a block between the two closes every route.
//
// Requests, blocks, reports and staff decisions are in requests.go, blocks.go and reports.go.

const (
	maxPersonalGroup = 50 // how many people a personal group holds, asked people included (D60)
	newPeopleADay    = 20 // new people a day (D60)
	newPeopleSlowed  = 5  // the same while most of one's requests are declined or reported (D88)
	openRequestsMax  = 5  // requests waiting at a time (D60)
	messagesAMinute  = 30 // D60
)

// alone lets a request into Personal: a good sign-in token with a confirmed email address, and no workspace.
func (s *server) alone(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, err := s.identify(w, r)
		switch {
		case err != nil:
		case s.personal == nil:
			err = &apiError{http.StatusNotFound, "personal_off", "Personal chats are not open yet."}
		case !q.c.EmailVerified:
			err = &apiError{http.StatusForbidden, "email_unconfirmed", "Confirm your email address to use personal chats."}
		default:
			// Whatever workspace the app names is ignored: nothing here is an agency's.
			q.sc, q.st = scope{userID: strings.ToLower(q.c.Sub)}, s.personal
			err = h(q)
		}
		if err != nil {
			writeError(w, err)
		}
	})
}

func tooMany(code, message string) error { return &apiError{http.StatusTooManyRequests, code, message} }

// bringing is how each person can be brought into a personal chat: at once (people one knows) or with a request first.
type bringing struct {
	now, asked []string
}

func (b bringing) everyone() []string { return append(slices.Clone(b.now), b.asked...) }

// blockedError is what someone hears when a block stands between them and another person (D31).
func blockedError(iBlocked bool) error {
	if iBlocked {
		return &apiError{http.StatusForbidden, "you_blocked", "You blocked this person. Unblock them to message them."}
	}
	return &apiError{http.StatusForbidden, "blocked", "You cannot message this person."}
}

// blockBetween reads whether me blocked them, or they blocked me.
func blockBetween(ctx context.Context, tx pgx.Tx, me, them string) (iBlocked, theyBlocked bool, err error) {
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM blocks WHERE user_id = $1 AND blocked_id = $2), EXISTS (SELECT 1 FROM blocks WHERE user_id = $2 AND blocked_id = $1)`,
		me, them).Scan(&iBlocked, &theyBlocked)
	return
}

func directKey(a, b string) string {
	pair := []string{a, b}
	slices.Sort(pair)
	return pair[0] + "|" + pair[1]
}

// bring decides, for each id, whether the person comes in at once or with a request, or refuses with the reason. Ids come back once
// each, in lower case, without the person asking.
func (s *server) bring(ctx context.Context, tx pgx.Tx, me string, ids []string) (bringing, error) {
	var b bringing
	var mine []string
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if id == me || slices.Contains(b.now, id) || slices.Contains(b.asked, id) {
			continue
		}
		if !validID(id) {
			return b, bad("That person does not exist.")
		}
		iBlocked, theyBlocked, err := blockBetween(ctx, tx, me, id)
		if err != nil {
			return b, err
		}
		if iBlocked || theyBlocked {
			return b, blockedError(iBlocked)
		}
		// Someone one knows: an agency in common, or a direct personal chat the two are both in.
		if mine == nil {
			if mine, err = s.rules.workspaces(ctx, me); err != nil {
				return b, err
			}
		}
		theirs, err := s.rules.workspaces(ctx, id)
		if err != nil {
			return b, err
		}
		known := slices.ContainsFunc(theirs, func(org string) bool { return slices.Contains(mine, org) })
		if !known {
			if err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM conversations WHERE direct_key = $1 AND $2::uuid = ANY (member_ids) AND cw_user() = ANY (member_ids))`,
				directKey(me, id), id).Scan(&known); err != nil {
				return b, err
			}
		}
		if s.people == nil { // the auth service is not asked: only people one knows, as before step 7
			if !known {
				return b, &apiError{http.StatusForbidden, "request_needed", "You can start a personal chat with people you share an agency with. Message requests to anyone else are not open yet."}
			}
			b.now = append(b.now, id)
			continue
		}
		r, err := s.people.reach(ctx, id)
		if err != nil {
			return b, err
		}
		switch {
		case !r.Found || r.Disabled:
			return b, bad("That person does not exist.")
		case r.MessageMe == "nobody":
			return b, &apiError{http.StatusForbidden, "not_taking", "This person does not take new personal chats."}
		case known:
			b.now = append(b.now, id)
		case r.MessageMe == "agencies":
			return b, &apiError{http.StatusForbidden, "not_taking", "This person takes personal chats only from people they share an agency with."}
		default:
			b.asked = append(b.asked, id)
		}
	}
	return b, nil
}

// groupBlocks refuses a group in which two of the people blocked one another: a block closes being in a new group together (D34).
func groupBlocks(ctx context.Context, tx pgx.Tx, together, newcomers []string) error {
	var found bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM blocks WHERE (user_id = ANY ($1::uuid[]) AND blocked_id = ANY ($2::uuid[])) OR (user_id = ANY ($2::uuid[]) AND blocked_id = ANY ($1::uuid[])))`,
		together, newcomers).Scan(&found); err != nil {
		return err
	}
	if found {
		return forbidden("These people cannot be in a group together.")
	}
	return nil
}

// restriction is a limit or suspension on the person's personal chats now, if any (D50, D88).
type restriction struct {
	kind  string
	until *time.Time
}

func restricted(ctx context.Context, tx pgx.Tx) (*restriction, error) {
	var r restriction
	err := tx.QueryRow(ctx, `SELECT kind, until FROM standing WHERE user_id = cw_user() AND kind IN ('limit', 'suspend', 'automatic') AND lifted_at IS NULL
		AND (until IS NULL OR until > now()) ORDER BY (kind = 'suspend') DESC, until DESC NULLS FIRST LIMIT 1`).Scan(&r.kind, &r.until)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (r *restriction) err() error {
	switch {
	case r.kind == "suspend":
		return &apiError{http.StatusForbidden, "suspended", "Your personal chats are suspended after a report. You can appeal once, under your standing."}
	case r.until != nil:
		return &apiError{http.StatusForbidden, "limited", "You cannot start new personal chats or send requests until " + r.until.UTC().Format("2 January 2006") + "."}
	default:
		return &apiError{http.StatusForbidden, "limited", "You cannot start new personal chats or send requests until staff have looked at your account."}
	}
}

// notSuspended refuses anything in Personal from someone whose personal chats are suspended.
func notSuspended(ctx context.Context, tx pgx.Tx) error {
	r, err := restricted(ctx, tx)
	if err == nil && r != nil && r.kind == "suspend" {
		err = r.err()
	}
	return err
}

// requestCounts are one's requests of the last 30 days and how many were declined or reported: all the spam protection reads (D88).
func requestCounts(ctx context.Context, tx pgx.Tx) (asked, turnedDown int, err error) {
	err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE answer IN ('declined', 'reported')) FROM requests
		WHERE asked_by = cw_user() AND created_at > now() - interval '30 days'`).Scan(&asked, &turnedDown)
	return
}

// mayReachOut checks the person may bring these people in: no limit on them, 20 new people a day (5 while slowed), 5 requests
// waiting at a time, and a new request to the same person only 30 days after the last one went (D60, D88, D191). It counts the new
// people in. tooFar is true when the spam protection limits the person now: the caller rolls back and writes the limit (autoLimit).
func (s *server) mayReachOut(ctx context.Context, tx pgx.Tx, b bringing) (tooFar bool, err error) {
	if r, err := restricted(ctx, tx); err != nil || r != nil {
		if err == nil {
			err = r.err()
		}
		return false, err
	}
	everyone := b.everyone()
	if len(everyone) == 0 {
		return false, nil
	}
	asked, turnedDown, err := requestCounts(ctx, tx)
	if err != nil {
		return false, err
	}
	if len(b.asked) > 0 && asked >= 20 && turnedDown*5 >= asked*4 {
		return true, nil
	}
	limit := newPeopleADay
	if asked >= 10 && turnedDown*2 >= asked {
		limit = newPeopleSlowed
	}
	var counted []string
	if err = tx.QueryRow(ctx, `SELECT coalesce(array_agg(DISTINCT person_id::text), '{}') FROM new_people WHERE user_id = cw_user() AND at > now() - interval '1 day'`).Scan(&counted); err != nil {
		return false, err
	}
	fresh := slices.DeleteFunc(slices.Clone(everyone), func(id string) bool { return slices.Contains(counted, id) })
	if len(counted)+len(fresh) > limit {
		return false, tooMany("new_people_limit", "You have started chats with as many new people as you can today. Try again tomorrow.")
	}
	if len(b.asked) > 0 {
		var open int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM requests WHERE asked_by = cw_user() AND removed_at IS NULL AND answer IS DISTINCT FROM 'accepted'
			AND answer IS DISTINCT FROM 'reported' AND created_at > now() - interval '30 days'`).Scan(&open); err != nil {
			return false, err
		}
		if open+len(b.asked) > openRequestsMax {
			return false, tooMany("requests_limit", "You have 5 requests waiting. You can ask someone else once one is answered.")
		}
		for _, id := range b.asked {
			var last *time.Time
			if err = tx.QueryRow(ctx, `SELECT max(created_at) FROM requests WHERE asked_by = cw_user() AND user_id = $1 AND kind = 'direct' AND answer IS DISTINCT FROM 'accepted'`,
				id).Scan(&last); err != nil {
				return false, err
			}
			if last != nil && time.Since(*last) < 60*24*time.Hour {
				return false, tooMany("request_again_later", "You can send this person a new request from "+last.AddDate(0, 0, 60).UTC().Format("2 January 2006")+".")
			}
		}
	}
	if len(fresh) > 0 {
		if _, err = tx.Exec(ctx, `INSERT INTO new_people (user_id, person_id) SELECT cw_user(), u::uuid FROM unnest($1::text[]) AS u`, fresh); err != nil {
			return false, err
		}
	}
	return false, nil
}

// autoLimit writes the spam protection's limit in a transaction of its own (the one that found it was rolled back), with an entry in
// the staff's report queue, and answers the refusal (D88).
func (s *server) autoLimit(ctx context.Context, q *req) error {
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	r, err := restricted(ctx, tx)
	if err != nil {
		return err
	}
	if r == nil {
		asked, turnedDown, err := requestCounts(ctx, tx)
		if err != nil {
			return err
		}
		counts, _ := json.Marshal(map[string]any{"requests_30_days": asked, "declined_or_reported": turnedDown})
		if _, err = tx.Exec(ctx, `INSERT INTO standing (user_id, kind, note) VALUES (cw_user(), 'automatic', 'Most requests of the last 30 days were declined or reported.')`); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO reports (reporter_id, reported_id, reason, copy) VALUES (cw_user(), cw_user(), 'automatic', $1::jsonb)`, string(counts)); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
		r = &restriction{kind: "automatic"}
	}
	return r.err()
}

// ask writes a request for each asked person in the conversation and tells them.
func ask(ctx context.Context, q *req, tx pgx.Tx, conversation, kind, title string, asked []string) error {
	if len(asked) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `INSERT INTO requests (conversation_id, kind, user_id, asked_by, asker_name, asker_tag, group_title)
		SELECT $1, $2, u::uuid, cw_user(), $3, $4, $5 FROM unnest($6::text[]) AS u`, conversation, kind, q.c.Name, q.c.Tag, title, asked); err != nil {
		return err
	}
	return tell(ctx, tx, q.sc, conversation, "request", nil, asked...)
}

// refreshMembers copies who is in the conversation now, and who has left, into conversations.member_ids and former_ids, which row
// security reads. Someone who turned a request down stays in former_ids until they join.
func refreshMembers(ctx context.Context, tx pgx.Tx, conversation string) error {
	_, err := tx.Exec(ctx, `UPDATE conversations SET
		member_ids = (SELECT coalesce(array_agg(user_id ORDER BY joined_at, user_id), '{}') FROM members WHERE conversation_id = $1 AND left_at IS NULL),
		former_ids = (SELECT coalesce(array_agg(DISTINCT x.u ORDER BY x.u), '{}') FROM (
			SELECT user_id AS u FROM members WHERE conversation_id = $1 AND left_at IS NOT NULL
			UNION SELECT f FROM conversations c, unnest(c.former_ids) AS f WHERE c.id = $1) AS x
			WHERE NOT EXISTS (SELECT 1 FROM members WHERE conversation_id = $1 AND user_id = x.u AND left_at IS NULL))
		WHERE id = $1`, conversation)
	return err
}

// createPersonal answers POST /personal/conversations {kind: "direct" | "group", title, member_ids}. A direct chat the person is in
// already is answered, not duplicated; with someone they do not know it starts as a message request, and its first message is what
// the other person reads before accepting (D11, D190). A group brings people one knows in at once and asks everyone else (D73).
func (s *server) createPersonal(q *req) error {
	var body struct {
		Kind      string   `json:"kind"`
		Title     string   `json:"title"`
		MemberIDs []string `json:"member_ids"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	title := strings.TrimSpace(body.Title)
	ids := lower(body.MemberIDs)
	switch body.Kind {
	case "direct":
		if len(ids) != 1 || !validID(ids[0]) || ids[0] == q.sc.userID {
			return bad("A direct chat is with one other person.")
		}
	case "group":
		if title == "" || utf8.RuneCountInString(title) > maxTitle {
			return bad("Name the group (up to 120 characters).")
		}
	default:
		return bad("Start a direct chat or a group.")
	}
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = notSuspended(ctx, tx); err != nil {
		return err
	}
	var directKeyValue *string
	if body.Kind == "direct" {
		key := directKey(q.sc.userID, ids[0])
		directKeyValue, title = &key, ""
		// The two have their chat already (or this person asked, and is waiting): answer with it.
		var id string
		var mine, askedMe bool
		err = tx.QueryRow(ctx, `SELECT id::text, cw_user() = ANY (member_ids), cw_user() = ANY (asked_ids) OR cw_user() = ANY (former_ids) FROM conversations WHERE direct_key = $1`,
			key).Scan(&id, &mine, &askedMe)
		switch {
		case err == nil && mine:
			raw, err := conversationJSON(ctx, tx, id)
			if err != nil {
				return err
			}
			writeJSON(q.w, http.StatusOK, raw)
			return nil
		case err == nil && askedMe:
			return &apiError{http.StatusConflict, "request_waiting", "This person sent you a request. Accept it under Requests to chat."}
		case err != nil && !errors.Is(err, pgx.ErrNoRows):
			return err
		}
	}
	b, err := s.bring(ctx, tx, q.sc.userID, ids)
	if err != nil {
		return err
	}
	if body.Kind == "group" {
		if len(b.everyone()) < 1 || len(b.everyone()) >= maxPersonalGroup {
			return bad("A personal group needs at least two members, and at most 50.")
		}
		if err = groupBlocks(ctx, tx, append([]string{q.sc.userID}, b.everyone()...), b.everyone()); err != nil {
			return err
		}
	}
	tooFar, err := s.mayReachOut(ctx, tx, b)
	if err != nil {
		return err
	}
	if tooFar {
		tx.Rollback(ctx)
		return s.autoLimit(ctx, q)
	}
	var id string
	members := append([]string{q.sc.userID}, b.now...)
	asked := b.asked
	if asked == nil {
		asked = []string{}
	}
	if err = tx.QueryRow(ctx, `INSERT INTO conversations (kind, title, direct_key, member_ids, asked_ids, created_by) VALUES ($1, $2, $3, $4::uuid[], $5::uuid[], cw_user())
		RETURNING id::text`, body.Kind, title, directKeyValue, members, asked).Scan(&id); err != nil {
		return err
	}
	role := "member"
	if body.Kind == "group" {
		role = "owner"
	}
	if _, err = tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id, role) VALUES ($1, cw_user(), $2)`, id, role); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id) SELECT $1, u::uuid FROM unnest($2::text[]) AS u`, id, b.now); err != nil {
		return err
	}
	if err = announce(ctx, tx, q.sc, id, "conversation", nil); err != nil {
		return err
	}
	if err = ask(ctx, q, tx, id, body.Kind, title, asked); err != nil {
		return err
	}
	raw, err := conversationJSON(ctx, tx, id)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, http.StatusCreated, raw)
	return nil
}

// changePersonalMembers answers POST /personal/conversations/{id}/members {add, remove}: the group's owner and admins add people
// (those they do not know are asked first) or remove people, including someone still asked; an admin cannot remove the owner; anyone
// may leave (D73). The conversation says so in a line.
func (s *server) changePersonalMembers(q *req) error {
	id := q.r.PathValue("id")
	var body struct {
		Add    []string `json:"add"`
		Remove []string `json:"remove"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	ctx := q.r.Context()
	remove := []string{}
	for _, u := range lower(body.Remove) {
		if validID(u) && !slices.Contains(remove, u) {
			remove = append(remove, u)
		}
	}
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	kind, role, err := membership(ctx, tx, id)
	if err != nil {
		return err
	}
	if kind != "group" {
		return bad("Only a group's members can change.")
	}
	leavingOnly := len(body.Add) == 0 && len(remove) == 1 && remove[0] == q.sc.userID
	if role != "owner" && role != "admin" && !leavingOnly {
		return forbidden("Only the group's owner and admins add or remove people. You can leave the group yourself.")
	}
	if role == "admin" && len(remove) > 0 {
		var ownerRemoved bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM members WHERE conversation_id = $1 AND role = 'owner' AND left_at IS NULL AND user_id::text = ANY($2))`,
			id, remove).Scan(&ownerRemoved); err != nil {
			return err
		}
		if ownerRemoved {
			return forbidden("An admin cannot remove the group's owner.")
		}
	}
	add, asked := []string{}, []string{}
	if len(body.Add) > 0 {
		if err = notSuspended(ctx, tx); err != nil {
			return err
		}
		b, err := s.bring(ctx, tx, q.sc.userID, body.Add)
		if err != nil {
			return err
		}
		var current, waiting []string
		if err = tx.QueryRow(ctx, `SELECT member_ids::text[], asked_ids::text[] FROM conversations WHERE id = $1`, id).Scan(&current, &waiting); err != nil {
			return err
		}
		already := func(u string) bool { return slices.Contains(current, u) || slices.Contains(waiting, u) }
		b.now, b.asked = slices.DeleteFunc(b.now, already), slices.DeleteFunc(b.asked, already)
		if len(current)+len(waiting)+len(b.everyone()) > maxPersonalGroup {
			return bad("A personal group has at most 50 members.")
		}
		if len(b.everyone()) > 0 {
			if err = groupBlocks(ctx, tx, append(current, b.everyone()...), b.everyone()); err != nil {
				return err
			}
		}
		tooFar, err := s.mayReachOut(ctx, tx, b)
		if err != nil {
			return err
		}
		if tooFar {
			tx.Rollback(ctx)
			return s.autoLimit(ctx, q)
		}
		if b.now != nil {
			add = b.now
		}
		if b.asked != nil {
			asked = b.asked
		}
	}
	if len(add) > 0 {
		tag, err := tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id, last_read_seq)
			SELECT $1, u::uuid, (SELECT last_seq FROM conversations WHERE id = $1) FROM unnest($2::text[]) AS u
			ON CONFLICT (conversation_id, user_id) DO UPDATE SET left_at = NULL, joined_at = now(), last_read_seq = EXCLUDED.last_read_seq, role = 'member'
			WHERE members.left_at IS NOT NULL`, id, add)
		if err != nil {
			return err
		}
		if tag.RowsAffected() > 0 {
			if err = refreshMembers(ctx, tx, id); err != nil {
				return err
			}
			if _, _, err = addMessage(ctx, tx, q.sc, id, newMessage{kind: "system", body: "added", mentions: add}); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `UPDATE members m SET last_read_seq = c.last_seq FROM conversations c
				WHERE c.id = m.conversation_id AND m.conversation_id = $1 AND m.user_id::text = ANY($2)`, id, add); err != nil {
				return err
			}
		}
	}
	if len(asked) > 0 {
		var title string
		if err = tx.QueryRow(ctx, `UPDATE conversations SET asked_ids = asked_ids || $2::uuid[] WHERE id = $1 RETURNING title`, id, asked).Scan(&title); err != nil {
			return err
		}
		if err = ask(ctx, q, tx, id, "group", title, asked); err != nil {
			return err
		}
	}
	if len(remove) > 0 {
		// Someone still asked is simply not asked any more.
		if _, err = tx.Exec(ctx, `UPDATE requests SET removed_at = now() WHERE conversation_id = $1 AND user_id::text = ANY($2) AND answer IS NULL AND removed_at IS NULL`, id, remove); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `UPDATE conversations SET asked_ids = (SELECT coalesce(array_agg(a), '{}') FROM unnest(asked_ids) AS a WHERE NOT (a::text = ANY($2))) WHERE id = $1`, id, remove); err != nil {
			return err
		}
		var gone []string
		if err = tx.QueryRow(ctx, `SELECT coalesce(array_agg(user_id::text), '{}') FROM members WHERE conversation_id = $1 AND left_at IS NULL AND user_id::text = ANY($2)`, id, remove).Scan(&gone); err != nil {
			return err
		}
		if len(gone) > 0 {
			word := "removed"
			if leavingOnly {
				word = "left"
			}
			if _, _, err = addMessage(ctx, tx, q.sc, id, newMessage{kind: "system", body: word, mentions: gone}); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `UPDATE members SET left_at = now() WHERE conversation_id = $1 AND user_id::text = ANY($2)`, id, gone); err != nil {
				return err
			}
			// An owner who leaves hands the group on: to the admin who joined first, or else to whoever joined first.
			if _, err = tx.Exec(ctx, `UPDATE members SET role = 'owner' WHERE conversation_id = $1 AND user_id = (
				SELECT user_id FROM members WHERE conversation_id = $1 AND left_at IS NULL ORDER BY role = 'admin' DESC, joined_at, user_id LIMIT 1)
				AND NOT EXISTS (SELECT 1 FROM members WHERE conversation_id = $1 AND left_at IS NULL AND role = 'owner')`, id); err != nil {
				return err
			}
		}
		remove = gone
	}
	// Told while the person leaving can still see who is in it; member_ids is brought in step last, after which they cannot.
	if err = announce(ctx, tx, q.sc, id, "conversation", nil, remove...); err != nil {
		return err
	}
	if len(remove) > 0 {
		if err = refreshMembers(ctx, tx, id); err != nil {
			return err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"added": add, "asked": asked, "removed": remove})
	return nil
}

// setPersonalRole answers PUT /personal/conversations/{id}/members/{user}/role {role: "admin" | "member"}: the group's owner names
// admins, or takes it back (D73).
func (s *server) setPersonalRole(q *req) error {
	id, user := q.r.PathValue("id"), strings.ToLower(q.r.PathValue("user"))
	var body struct {
		Role string `json:"role"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Role != "admin" && body.Role != "member" {
		return bad("A member is an admin or a member.")
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	kind, role, err := membership(ctx, tx, id)
	if err != nil {
		return err
	}
	if kind != "group" || role != "owner" {
		return forbidden("Only the group's owner names admins.")
	}
	if !validID(user) || user == q.sc.userID {
		return bad("Choose another member of the group.")
	}
	tag, err := tx.Exec(ctx, `UPDATE members SET role = $3 WHERE conversation_id = $1 AND user_id = $2::uuid AND left_at IS NULL AND role <> 'owner'`, id, user, body.Role)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return notFound("That person is not in the group.")
	}
	if err = announce(ctx, tx, q.sc, id, "conversation", nil); err != nil {
		return err
	}
	raw, err := conversationJSON(ctx, tx, id)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, raw)
	return nil
}

// sendPersonal answers POST /personal/conversations/{id}/messages {id, body, reply_to, mentions, poll}. A personal chat carries what an
// agency chat does except the lead card and lead location (D36): any other field is refused, not ignored. 30 messages a minute (D60).
// In a direct chat a block stops both (D31, D35: nothing tried during a block is kept), and while a request waits its asker sends
// the one first message and nothing more (D11).
func (s *server) sendPersonal(q *req) error {
	var body struct {
		ID       string    `json:"id"`
		Body     string    `json:"body"`
		ReplyTo  *string   `json:"reply_to"`
		Mentions []string  `json:"mentions"`
		Poll     *pollBody `json:"poll"`
	}
	q.r.Body = http.MaxBytesReader(q.w, q.r.Body, 1<<20)
	dec := json.NewDecoder(q.r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return bad("A personal message has words, a reply, mentions or a poll, and nothing else: no lead card or lead location.")
	}
	m := newMessage{id: strings.ToLower(body.ID), kind: "text", body: strings.TrimSpace(body.Body), replyTo: body.ReplyTo, poll: body.Poll}
	if err := checkMessage(&m); err != nil {
		return err
	}
	conversation := q.r.PathValue("id")
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	kind, _, err := membership(ctx, tx, conversation)
	if err != nil {
		return err
	}
	if err = notSuspended(ctx, tx); err != nil {
		return err
	}
	var again bool // the same message sent twice is answered as saved, whatever the limits say now
	if err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM messages WHERE id = $1 AND sender_id = cw_user())`, m.id).Scan(&again); err != nil {
		return err
	}
	firstOfRequest := ""
	if !again {
		var lastMinute int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM messages WHERE sender_id = cw_user() AND created_at > now() - interval '1 minute'`).Scan(&lastMinute); err != nil {
			return err
		}
		if lastMinute >= messagesAMinute {
			return tooMany("slow_down", "You are sending messages very fast. Wait a moment before sending more.")
		}
		if kind == "direct" {
			if firstOfRequest, err = directMayCarry(ctx, tx, q.sc.userID, conversation, m); err != nil {
				return err
			}
		}
	}
	if err = replyAndMentions(ctx, tx, conversation, &m, body.Mentions); err != nil {
		return err
	}
	if firstOfRequest != "" {
		if err = tell(ctx, tx, q.sc, conversation, "request", nil, firstOfRequest); err != nil {
			return err
		}
	}
	return commitMessage(ctx, q, tx, conversation, m)
}

// directMayCarry checks a direct chat may carry this message: no block between the two, and while a request waits only its asker's
// one first message, which is copied onto the request for the other person to read (D11, D190). It returns the person to tell when
// it was that first message.
func directMayCarry(ctx context.Context, tx pgx.Tx, me, conversation string, m newMessage) (string, error) {
	var other string
	var joined bool
	if err := tx.QueryRow(ctx, `SELECT u, u::uuid = ANY (member_ids) FROM conversations, unnest(string_to_array(direct_key, '|')) AS u WHERE id = $1 AND u <> cw_user()::text`,
		conversation).Scan(&other, &joined); err != nil {
		return "", err
	}
	iBlocked, theyBlocked, err := blockBetween(ctx, tx, me, other)
	if err != nil {
		return "", err
	}
	if iBlocked || theyBlocked {
		return "", blockedError(iBlocked)
	}
	waiting := &apiError{http.StatusForbidden, "request_waiting", "Your request is waiting. You can write again once they accept."}
	if joined {
		return "", nil
	}
	// A declined request looks the same as a waiting one (D192): the asker still sees it waiting, and still cannot write more.
	var request, first string
	err = tx.QueryRow(ctx, `SELECT id::text, first_message FROM requests WHERE conversation_id = $1 AND asked_by = cw_user() AND answer IS NULL AND removed_at IS NULL`,
		conversation).Scan(&request, &first)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", waiting
	case err != nil:
		return "", err
	case first != "" || m.kind != "text":
		return "", waiting
	}
	if _, err = tx.Exec(ctx, `UPDATE requests SET first_message = $2 WHERE id = $1`, request, m.body); err != nil {
		return "", err
	}
	return other, nil
}
