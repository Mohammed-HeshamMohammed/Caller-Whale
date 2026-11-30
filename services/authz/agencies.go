package main

// Every agency, for Caller Whale's staff dashboard (GET /v1/orgs): its owner, name, switches, how many people, and its standing.

import (
	"context"
	"net/http"
)

type agencyRow struct {
	OrgID       string   `json:"org_id"`
	OwnerID     string   `json:"owner_id"`
	Name        string   `json:"name"`
	Features    []string `json:"features"`
	Members     int      `json:"members"`
	Paused      bool     `json:"paused"`
	UnpaidSince *int64   `json:"unpaid_since"`
	ClosedAt    *int64   `json:"closed_at"`
}

func (p *postgres) agencies(ctx context.Context) ([]agencyRow, error) {
	rows, err := p.db.Query(ctx, `SELECT w.org_id, w.owner_id, w.name, w.features,
			(SELECT count(*) FROM authz_members m WHERE m.org_id = w.org_id),
			coalesce(s.paused, false), s.unpaid_since, s.closed_at
		FROM authz_workspaces w LEFT JOIN authz_standing s ON s.org_id = w.org_id ORDER BY w.name, w.org_id LIMIT 5000`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []agencyRow{}
	for rows.Next() {
		var a agencyRow
		if err := rows.Scan(&a.OrgID, &a.OwnerID, &a.Name, &a.Features, &a.Members, &a.Paused, &a.UnpaidSince, &a.ClosedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// listAgencies answers GET /v1/orgs: every agency, for the services that serve Caller Whale's staff.
func (s *server) listAgencies(w http.ResponseWriter, r *http.Request) error {
	list, err := s.rules.agencies(r.Context())
	if err != nil {
		return store(err)
	}
	for i := range list {
		if list[i].Features == nil {
			list[i].Features = []string{}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"agencies": list, "everywhere": s.cfg.featuresEverywhere, "at": s.now().Unix()})
	return nil
}
