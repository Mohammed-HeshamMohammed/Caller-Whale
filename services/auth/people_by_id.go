package main

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// account is what a list shows of a person.
type account struct {
	ID, Email, Name, Tag, Phone, PhoneVisible string
}

// accounts reads the people of a list at once, by their id. One without an account here (a bootstrap role that never signed in) is not in the answer.
func (s *server) accounts(ctx context.Context, ids []string) (map[string]account, error) {
	asked := []string{}
	for _, id := range ids {
		if uuid.Validate(id) == nil {
			asked = append(asked, id)
		}
	}
	rows, err := s.db.Query(ctx, `SELECT id::text, email, display_name, tag, phone, phone_visible FROM users WHERE id = ANY($1)`, asked)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[account])
	if err != nil {
		return nil, err
	}
	out := make(map[string]account, len(list))
	for _, a := range list {
		out[a.ID] = a
	}
	return out, nil
}
