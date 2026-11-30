package main

// The access check-up: when each person last used Caller Whale, so the member and staff lists can point out who has not been
// active for a while and may no longer need their access.

import "context"

// lastActive is the last time each of these people used a session (0 when never), from the sessions table.
func (s *server) lastActive(ctx context.Context, users []string) (map[string]int64, error) {
	out := map[string]int64{}
	if len(users) == 0 {
		return out, nil
	}
	rows, err := s.db.Query(ctx, `SELECT user_id, MAX(last_seen_at) FROM sessions WHERE user_id = ANY($1) GROUP BY user_id`, users)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var user string
		var at int64
		if err := rows.Scan(&user, &at); err != nil {
			return nil, err
		}
		out[user] = at
	}
	return out, rows.Err()
}
