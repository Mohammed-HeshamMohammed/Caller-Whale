package crm

// How live captions are heard, for every agency: Caller Whale's owner picks one of the speech engine's levels (package pace in
// engines/speech-engine), or leaves it automatic. The dialer asks for it and names it in each call's signed captions address.

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// captionsLevels: "" is automatic.
var captionsLevels = []string{"", "light", "fast", "best"}

func (s *server) platformCaptionsRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/platform/captions", s.user(s.staffCaptions))
	mux.Handle("PUT /api/v1/platform/captions", s.user(s.staffSetCaptions))
	mux.HandleFunc("GET /internal/v1/dialer/captions-level", s.dialerCaptionsLevel)
}

type platformCaptions struct {
	Level     string     `json:"level"`
	ChangedBy string     `json:"changed_by"`
	ChangedAt *time.Time `json:"changed_at"`
	CanChange bool       `json:"can_change"`
}

func (s *server) platformCaptions(ctx context.Context) (out platformCaptions, err error) {
	err = s.st.db.QueryRow(ctx, `SELECT level, changed_by, changed_at FROM platform_captions`).Scan(&out.Level, &out.ChangedBy, &out.ChangedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return out, err
}

// staffCaptions is GET /api/v1/platform/captions: the level, who set it, and whether this person may change it.
func (s *server) staffCaptions(q *req) error {
	if err := s.staff(q); err != nil {
		return err
	}
	p, err := s.rules.people(q.r.Context(), q.c.Sub)
	if err != nil {
		return err
	}
	out, err := s.platformCaptions(q.r.Context())
	if err != nil {
		return err
	}
	out.CanChange = p.PlatformRole == "owner"
	writeJSON(q.w, http.StatusOK, out)
	return nil
}

// staffSetCaptions is PUT /api/v1/platform/captions {level}: the platform's owner, with the second step passed. It works from the next call.
func (s *server) staffSetCaptions(q *req) error {
	if err := s.crossAgencyStaff(q); err != nil {
		return err
	}
	ctx := q.r.Context()
	p, err := s.rules.people(ctx, q.c.Sub)
	if err != nil {
		return err
	}
	if p.PlatformRole != "owner" {
		return forbidden("Only Caller Whale's owner picks how captions are heard.")
	}
	var body struct {
		Level *string `json:"level"`
	}
	if err := readJSON(q.w, q.r, &body); err != nil {
		return err
	}
	if body.Level == nil || !slices.Contains(captionsLevels, *body.Level) {
		return bad("Choose light, fast or best, or leave it empty for automatic.")
	}
	if _, err := s.st.db.Exec(ctx, `INSERT INTO platform_captions (level, changed_by, changed_at) VALUES ($1, $2, now())
		ON CONFLICT (only_row) DO UPDATE SET level = excluded.level, changed_by = excluded.changed_by, changed_at = excluded.changed_at`, *body.Level, label(q.c)); err != nil {
		return err
	}
	log.Printf("INFO captions level set to %q by %s", *body.Level, q.c.Sub)
	return s.staffCaptions(q)
}

// dialerCaptionsLevel is GET /internal/v1/dialer/captions-level, for the dialer only.
func (s *server) dialerCaptionsLevel(w http.ResponseWriter, r *http.Request) {
	if !s.fromDialer(w, r) {
		return
	}
	got, err := s.platformCaptions(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"level": got.Level})
}
