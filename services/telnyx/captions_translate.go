package telnyx

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
)

// Translated captions (AI-19): the lead's finished lines, also in the agency's chosen language. The speech engine
// (engines/speech-engine) translates each finished line in-process and sends it with the line; the language is named in the
// signed stream address (captionsStreamURL).

// captionsTranslateTo is the language the agency's lead lines are also shown in, or "" for none.
func (s *server) captionsTranslateTo(ctx context.Context, org string) string {
	var to *string
	err := s.st.db.QueryRow(ctx, `SELECT captions_translate_to FROM sms_settings WHERE org_id = $1`, org).Scan(&to)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("WARN captions translation for %s: %v", org, err)
	}
	if to == nil {
		return ""
	}
	return *to
}

func (s *server) putCaptionsTranslation(ctx context.Context, sc scope, to string) error {
	if !sc.can("admin") {
		return forbidden("The owner or an admin picks the language captions are translated into.")
	}
	if to != "" && !captionLanguages[to] {
		return bad("Captions are translated into English (en) or Spanish (es), or not at all (an empty to).")
	}
	var value any
	if to != "" {
		value = to
	}
	_, err := s.st.db.Exec(ctx, `INSERT INTO sms_settings (org_id, captions_translate_to) VALUES ($1, $2)
		ON CONFLICT (org_id) DO UPDATE SET captions_translate_to = EXCLUDED.captions_translate_to`, sc.orgID, value)
	return err
}

// captionsSettings is GET /api/v1/calls/captions-settings: the language the agency's calls are heard in, the language lead lines are
// also shown in ("" for none), the languages there are, the captions level ("" for automatic), and whether this person may change them (the owner or an admin).
func (s *server) captionsSettings(ctx context.Context, sc scope) map[string]any {
	return map[string]any{
		"language":     s.captionsLanguage(ctx, sc.orgID),
		"translate_to": s.captionsTranslateTo(ctx, sc.orgID),
		"languages":    []string{"en", "es"},
		"level":        s.captionsLevel(ctx, sc.orgID),
		"can_change":   sc.can("admin"),
	}
}
