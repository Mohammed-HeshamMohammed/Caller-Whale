package main

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// Message requests (D11, D73, D190-D192): someone a person does not know asks to chat, or adds them to a group. The person asked
// reads who asked, when, and the first message as plain text, then accepts or declines. A request left unanswered goes quietly
// after 30 days (the sweep, reports.go); a declined one looks to the asker exactly like one still waiting.

// listRequests answers GET /personal/requests: the requests waiting for the person, newest first. Requests from someone they blocked
// are left out.
func (s *server) listRequests(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := manyJSON(ctx, tx, `SELECT jsonb_build_object('id', r.id, 'kind', r.kind, 'conversation_id', r.conversation_id,
			'from', jsonb_build_object('user_id', r.asked_by, 'name', r.asker_name, 'tag', r.asker_tag),
			'group_title', r.group_title, 'first_message', r.first_message, 'plain_text', true,
			'created_at', r.created_at, 'expires_at', r.created_at + interval '30 days')
		FROM requests r WHERE r.user_id = cw_user() AND r.answer IS NULL AND r.removed_at IS NULL AND r.conversation_id IS NOT NULL
			AND r.created_at > now() - interval '30 days' AND NOT blocked(r.asked_by, cw_user())
		ORDER BY r.created_at DESC LIMIT 200`)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"requests": rows})
	return nil
}

// openRequest locks one request waiting for the person and returns its conversation, kind and asker.
func openRequest(q *req, tx pgx.Tx) (conversation, kind, asker string, err error) {
	id := q.r.PathValue("id")
	if !validID(id) {
		return "", "", "", notFound("That request does not exist.")
	}
	err = tx.QueryRow(q.r.Context(), `SELECT conversation_id::text, kind, asked_by::text FROM requests WHERE id = $1 AND user_id = cw_user() AND answer IS NULL
		AND removed_at IS NULL AND conversation_id IS NOT NULL AND created_at > now() - interval '30 days' FOR UPDATE`, id).Scan(&conversation, &kind, &asker)
	if errors.Is(err, pgx.ErrNoRows) {
		err = notFound("That request does not exist any more.")
	}
	return
}

// acceptRequest answers POST /personal/requests/{id}/accept: the person joins the conversation. In a group, the line "joined" says so
// and they start from now; in a direct chat they read the first message.
func (s *server) acceptRequest(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = notSuspended(ctx, tx); err != nil {
		return err
	}
	conversation, kind, asker, err := openRequest(q, tx)
	if err != nil {
		return err
	}
	iBlocked, theyBlocked, err := blockBetween(ctx, tx, q.sc.userID, asker)
	if err != nil {
		return err
	}
	if iBlocked || theyBlocked {
		return blockedError(iBlocked)
	}
	if kind == "group" {
		var members []string
		if err = tx.QueryRow(ctx, `SELECT member_ids::text[] FROM conversations WHERE id = $1`, conversation).Scan(&members); err != nil {
			return err
		}
		if err = groupBlocks(ctx, tx, members, []string{q.sc.userID}); err != nil {
			return err
		}
	}
	// In the conversation first (the members row is checked against it), then their own row.
	if _, err = tx.Exec(ctx, `UPDATE conversations SET member_ids = array_append(array_remove(member_ids, cw_user()), cw_user()),
		asked_ids = array_remove(asked_ids, cw_user()), former_ids = array_remove(former_ids, cw_user()) WHERE id = $1`, conversation); err != nil {
		return err
	}
	// A group is read from now on, like someone added; a direct chat from its first message.
	if _, err = tx.Exec(ctx, `INSERT INTO members (conversation_id, user_id, last_read_seq)
		SELECT $1, cw_user(), CASE WHEN kind = 'group' THEN last_seq ELSE 0 END FROM conversations WHERE id = $1
		ON CONFLICT (conversation_id, user_id) DO UPDATE SET left_at = NULL, joined_at = now(), role = 'member', last_read_seq = EXCLUDED.last_read_seq`, conversation); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE requests SET answer = 'accepted', answered_at = now() WHERE id = $1`, q.r.PathValue("id")); err != nil {
		return err
	}
	if kind == "group" {
		if _, _, err = addMessage(ctx, tx, q.sc, conversation, newMessage{kind: "system", body: "joined", mentions: []string{q.sc.userID}}); err != nil {
			return err
		}
	}
	if err = announce(ctx, tx, q.sc, conversation, "conversation", nil); err != nil {
		return err
	}
	raw, err := conversationJSON(ctx, tx, conversation)
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, raw)
	return nil
}

// declineRequest answers POST /personal/requests/{id}/decline. Nobody is told: the asker keeps seeing it as waiting (D192), and the
// decline counts toward the spam protection (D88).
func (s *server) declineRequest(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	conversation, _, _, err := openRequest(q, tx)
	if err != nil {
		return err
	}
	if err = turnDown(q, tx, q.r.PathValue("id"), conversation, "declined"); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"declined": true})
	return nil
}

// turnDown answers a request with "declined" or "reported" and takes the person out of the conversation's asked people.
func turnDown(q *req, tx pgx.Tx, request, conversation, answer string) error {
	ctx := q.r.Context()
	if _, err := tx.Exec(ctx, `UPDATE requests SET answer = $2, answered_at = now() WHERE id = $1`, request, answer); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE conversations SET asked_ids = array_remove(asked_ids, cw_user()),
		former_ids = array_append(array_remove(former_ids, cw_user()), cw_user()) WHERE id = $1`, conversation)
	return err
}
