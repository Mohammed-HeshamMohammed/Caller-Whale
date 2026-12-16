package telnyx

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
)

// captionLevels are the speech engine's levels (package pace in engines/speech-engine) an agency may pick for its calls: light is the
// quickest, best the most accurate and the most work for the server. Without a choice the engine starts light and goes up while the
// server has room.
var captionLevels = map[string]bool{"light": true, "fast": true, "best": true}

// captionsLevel is the level the agency picked, or "" for automatic.
func (s *server) captionsLevel(ctx context.Context, org string) string {
	var level *string
	err := s.st.db.QueryRow(ctx, `SELECT captions_level FROM sms_settings WHERE org_id = $1`, org).Scan(&level)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("WARN captions level for %s: %v", org, err)
	}
	if level == nil {
		return ""
	}
	return *level
}

// putCaptionsLevel is PUT /api/v1/calls/captions-level {level}: from the next answered call on.
func (s *server) putCaptionsLevel(ctx context.Context, sc scope, level string) error {
	if !sc.can("admin") {
		return forbidden("The owner or an admin picks how captions are heard.")
	}
	if level != "" && !captionLevels[level] {
		return bad("Captions are heard at light, fast or best, or automatically (an empty level).")
	}
	_, err := s.st.db.Exec(ctx, `INSERT INTO sms_settings (org_id, captions_level) VALUES ($1, NULLIF($2, ''))
		ON CONFLICT (org_id) DO UPDATE SET captions_level = EXCLUDED.captions_level`, sc.orgID, level)
	return err
}
