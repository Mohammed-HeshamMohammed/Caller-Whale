package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Personal chats (build step 6; D6, D10, D36, D42): conversations that belong to the people in them, not to an agency. They live in a
// database of their own and are reached only by the /personal routes, which never read a workspace: the route alone decides the
// database. Reading, editing, reactions, polls and search are the agency chats' own handlers run against that database; starting a
// chat, changing a group's members and sending differ, and are here.
//
// For now a personal chat can be started only with people one shares an agency with. Message requests to anyone else, blocking,
// reports, the daily limits and the "who can message me" setting come with build step 7 (CRM-02).

// maxPersonalGroup is how many people a personal group holds (D60).
const maxPersonalGroup = 50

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

// acquaintances checks that each id is someone the person shares an agency with, and returns them once each, in lower case.
func (s *server) acquaintances(ctx context.Context, me string, ids []string) ([]string, error) {
	mine, err := s.rules.workspaces(ctx, me)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if id == me || slices.Contains(out, id) {
			continue
		}
		if !validID(id) {
			return nil, bad("That person does not exist.")
		}
		theirs, err := s.rules.workspaces(ctx, id)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(theirs, func(org string) bool { return slices.Contains(mine, org) }) {
			return nil, &apiError{http.StatusForbidden, "request_needed", "You can start a personal chat with people you share an agency with. Message requests to anyone else are not open yet."}
		}
		out = append(out, id)
	}
	return out, nil
}

// refreshMembers copies who is in the conversation now, and who has left, into conversations.member_ids and former_ids, which row
// security reads.
func refreshMembers(ctx context.Context, tx pgx.Tx, conversation string) error {
	_, err := tx.Exec(ctx, `UPDATE conversations SET
		member_ids = (SELECT coalesce(array_agg(user_id ORDER BY joined_at, user_id), '{}') FROM members WHERE conversation_id = $1 AND left_at IS NULL),
		former_ids = (SELECT coalesce(array_agg(user_id ORDER BY user_id), '{}') FROM members WHERE conversation_id = $1 AND left_at IS NOT NULL)
		WHERE id = $1`, conversation)
	return err
}

// createPersonal answers POST /personal/conversations {kind: "direct" | "group", title, member_ids}. A direct chat that exists is
// answered, not duplicated.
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
	switch body.Kind {
	case "direct":
		if len(lower(body.MemberIDs)) != 1 {
			return bad("A direct chat is with one other person.")
		}
	case "group":
		if title == "" || utf8.RuneCountInString(title) > maxTitle {
			return bad("Name the group (up to 120 characters).")
		}
	default:
		return bad("Start a direct chat or a group.")
	}
	others, err := s.acquaintances(ctx, q.sc.userID, body.MemberIDs)
	if err != nil {
		return err
	}
	var directKey *string
	if body.Kind == "direct" {
		if len(others) != 1 {
			return bad("A direct chat is with one other person.")
		}
		pair := []string{q.sc.userID, others[0]}
		slices.Sort(pair)
		key := pair[0] + "|" + pair[1]
		directKey, title = &key, ""
	} else if len(others) < 1 || len(others) >= maxPersonalGroup {
		return bad("A personal group needs at least two members, and at most 50.")
	}
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id string
	status := http.StatusCreated
	everyone := append([]string{q.sc.userID}, others...)
	err = tx.QueryRow(ctx, `INSERT INTO conversations (kind, title, direct_key, member_ids, created_by) VALUES ($1, $2, $3, $4::uuid[], cw_user())
		ON CONFLICT (direct_key) DO NOTHING RETURNING id::text`, body.Kind, title, directKey, everyone).Scan(&id)
	switch {
	case errors.Is(err, pgx.ErrNoRows): // the two already have their chat: answer with it
		status = http.StatusOK
		if err = tx.QueryRow(ctx, `SELECT id::text FROM conversations WHERE direct_key = $1`, directKey).Scan(&id); err != nil {
			return err
		}
	case err != nil:
		return err
	default:
		role := "member"
		if body.Kind == "group" {
			role = "owner"
		}
		if _, err = tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id, role) VALUES ($1, cw_user(), $2)`, id, role); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id) SELECT $1, u::uuid FROM unnest($2::text[]) AS u`, id, others); err != nil {
			return err
		}
		if err = announce(ctx, tx, q.sc, id, "conversation", nil); err != nil {
			return err
		}
	}
	raw, err := conversationJSON(ctx, tx, id)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, status, raw)
	return nil
}

// changePersonalMembers answers POST /personal/conversations/{id}/members {add, remove}: the group's owner adds people they share an
// agency with or removes people; anyone may leave. The conversation says so in a line.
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
	add, err := s.acquaintances(ctx, q.sc.userID, body.Add)
	if err != nil {
		return err
	}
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
	leavingOnly := len(add) == 0 && len(remove) == 1 && remove[0] == q.sc.userID
	if role != "owner" && !leavingOnly {
		return forbidden("Only the group's owner adds or removes people. You can leave the group yourself.")
	}
	if len(add) > 0 {
		var count int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM members WHERE conversation_id = $1 AND left_at IS NULL`, id).Scan(&count); err != nil {
			return err
		}
		if count+len(add) > maxPersonalGroup {
			return bad("A personal group has at most 50 members.")
		}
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
	if len(remove) > 0 {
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
			if _, err = tx.Exec(ctx, `UPDATE members SET role = 'owner' WHERE conversation_id = $1 AND user_id = (
				SELECT user_id FROM members WHERE conversation_id = $1 AND left_at IS NULL ORDER BY joined_at, user_id LIMIT 1)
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
	writeJSON(q.w, 200, map[string]any{"added": add, "removed": remove})
	return nil
}

// sendPersonal answers POST /personal/conversations/{id}/messages {id, body, reply_to, mentions, poll}. A personal chat carries what an
// agency chat does except the lead card and lead location (D36): any other field is refused, not ignored.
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
	if _, _, err = membership(ctx, tx, conversation); err != nil {
		return err
	}
	if err = replyAndMentions(ctx, tx, conversation, &m, body.Mentions); err != nil {
		return err
	}
	return commitMessage(ctx, q, tx, conversation, m)
}
