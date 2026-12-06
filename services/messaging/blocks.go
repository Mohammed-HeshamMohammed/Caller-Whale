package main

import (
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Blocking (D24, D31-D35): personal chats only; agency chats are muted or hidden, never blocked. A block closes every route between
// the two: a direct message, a request, being added to a group together. In a group they are both in, both stay and each one's
// messages are hidden from the other (message_json's 'hidden'). Unblocking brings the old conversation back; nothing tried during the
// block was kept. The person blocked is told only that they cannot message (D31).

func (s *server) listBlocks(q *req) error {
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, err := manyJSON(ctx, tx, `SELECT jsonb_build_object('user_id', blocked_id, 'created_at', created_at) FROM blocks WHERE user_id = cw_user() ORDER BY created_at DESC`)
	if err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"blocks": rows})
	return nil
}

// blockTarget is the person named in the path, who must be someone else.
func blockTarget(q *req) (string, error) {
	them := strings.ToLower(q.r.PathValue("user"))
	if !validID(them) || them == q.sc.userID {
		return "", bad("Choose someone else to block.")
	}
	return them, nil
}

// block answers PUT /personal/blocks/{user}. Requests between the two are taken away. The answer says whether they share an agency:
// their work chats there continue, and the person blocking is told so (D33).
func (s *server) block(q *req) error {
	them, err := blockTarget(q)
	if err != nil {
		return err
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `INSERT INTO blocks (user_id, blocked_id) VALUES (cw_user(), $1) ON CONFLICT DO NOTHING`, them); err != nil {
		return err
	}
	// Their requests to me go, and so do mine to them.
	var mine, theirs []string
	if err = tx.QueryRow(ctx, `WITH gone AS (UPDATE requests SET removed_at = now() WHERE answer IS NULL AND removed_at IS NULL AND conversation_id IS NOT NULL
			AND ((user_id = cw_user() AND asked_by = $1) OR (user_id = $1 AND asked_by = cw_user())) RETURNING conversation_id, user_id)
		SELECT coalesce(array_agg(conversation_id::text) FILTER (WHERE user_id <> cw_user()), '{}'), coalesce(array_agg(conversation_id::text) FILTER (WHERE user_id = cw_user()), '{}') FROM gone`,
		them).Scan(&mine, &theirs); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE conversations SET asked_ids = array_remove(asked_ids, $1::uuid) WHERE id::text = ANY ($2)`, them, mine); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE conversations SET asked_ids = array_remove(asked_ids, cw_user()), former_ids = array_append(array_remove(former_ids, cw_user()), cw_user())
		WHERE id::text = ANY ($1)`, theirs); err != nil {
		return err
	}
	if err = s.tellDirect(q, tx, them); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	shared, err := s.shareAnAgency(q, them)
	if err != nil {
		shared = false // the block is made; only the note about work chats is left out
	}
	body := map[string]any{"blocked": true, "shared_agency": shared}
	if shared {
		body["note"] = "Your work chats with this person in the agency you share continue. Blocking covers personal chats only."
	}
	writeJSON(q.w, 200, body)
	return nil
}

// unblock answers DELETE /personal/blocks/{user}: the old conversation comes back as it was.
func (s *server) unblock(q *req) error {
	them, err := blockTarget(q)
	if err != nil {
		return err
	}
	ctx := q.r.Context()
	tx, err := q.st.begin(ctx, q.sc)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM blocks WHERE user_id = cw_user() AND blocked_id = $1`, them); err != nil {
		return err
	}
	if err = s.tellDirect(q, tx, them); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	writeJSON(q.w, 200, map[string]any{"blocked": false})
	return nil
}

// tellDirect tells both people of their direct chat, if they have one, that it changed: blocked, or open again.
func (s *server) tellDirect(q *req, tx pgx.Tx, them string) error {
	ctx := q.r.Context()
	var conversation string
	err := tx.QueryRow(ctx, `SELECT id::text FROM conversations WHERE direct_key = $1`, directKey(q.sc.userID, them)).Scan(&conversation)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return tell(ctx, tx, q.sc, conversation, "conversation", nil, q.sc.userID, them)
}

func (s *server) shareAnAgency(q *req, them string) (bool, error) {
	mine, err := s.rules.workspaces(q.r.Context(), q.sc.userID)
	if err != nil {
		return false, err
	}
	theirs, err := s.rules.workspaces(q.r.Context(), them)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(theirs, func(org string) bool { return slices.Contains(mine, org) }), nil
}
