package telnyx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Translated captions (AI-19): the lead's finished lines, also in the agency's chosen language, from our own translation server
// (services/translate). Nothing goes to an outside service.

func checkTranslate(c config) error {
	if c.translateURL == "" && c.translateToken == "" {
		return nil
	}
	if c.translateURL == "" || len(c.translateToken) < 32 {
		return errors.New("translated captions need TRANSLATE_URL (the translation server's private address) and TRANSLATE_TOKEN (at least 32 characters, the same as the translation server's)")
	}
	u, err := url.Parse(c.translateURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("TRANSLATE_URL is the translation server's http(s) address, like http://translate:8131")
	}
	return nil
}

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

// translateCaption asks our translation server for one line in another language.
func (s *server) translateCaption(ctx context.Context, text, from, to string) (string, error) {
	body, _ := json.Marshal(map[string]string{"text": text, "from": from, "to": to})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(s.cfg.translateURL, "/")+"/v1/translate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.translateToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("translation server answered %d", res.StatusCode)
	}
	var out struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 64<<10)).Decode(&out); err != nil {
		return "", err
	}
	return truncate(strings.TrimSpace(out.Text), 4000), nil
}

// translateLine adds a finished line's translation once it is made. The line is already shown; the translation follows it, so a slow
// or missing translation server never holds a caption back.
func (s *server) translateLine(id int64, text, from, to string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := s.translateCaption(ctx, text, from, to)
	if err != nil {
		log.Printf("WARN translating caption %d (%s to %s): %v", id, from, to, err)
		return
	}
	if out == "" {
		return
	}
	if _, err := s.st.db.Exec(ctx, `UPDATE call_captions SET translation = $2 WHERE id = $1`, id, out); err != nil {
		log.Printf("WARN keeping caption %d's translation: %v", id, err)
	}
}
