package telnyx

// Playing a call's recording. The link Telnyx sends when a recording is saved is good for ten minutes, so a fresh one is asked for each time
// somebody wants to listen.

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"slices"
)

// recording is a link to a call's recording that works now, or "" when the carrier has none.
func (t *telnyx) recording(ctx context.Context, callControlID, session string) (string, error) {
	var out struct {
		Data []struct {
			CallControlID string `json:"call_control_id"`
			Links         struct {
				MP3 string `json:"mp3"`
				WAV string `json:"wav"`
			} `json:"download_urls"`
		} `json:"data"`
	}
	ask := url.Values{"filter[call_session_id]": {session}, "page[size]": {"50"}}
	if err := t.do(ctx, http.MethodGet, "/recordings?"+ask.Encode(), nil, "", &out); err != nil {
		return "", err
	}
	link := ""
	for _, r := range out.Data {
		l := firstNonEmpty(r.Links.MP3, r.Links.WAV)
		if l != "" && r.CallControlID == callControlID {
			return l, nil
		}
		link = firstNonEmpty(link, l) // a leg of the same call
	}
	return link, nil
}

// playRecording is GET /api/v1/calls/{id}/recording: a link that plays the call's recording, for the person who made or took the call and
// for those who read the lead's texts: its agent, its team's leads and deputies, admins and the owner (D118).
func (s *server) playRecording(q *req) error {
	id := q.r.PathValue("id")
	if !validID(id) {
		return notFound("No such call.")
	}
	ctx := q.r.Context()
	c, err := s.loadCall(ctx, nil, `id = $1 AND org_id = $2`, id, q.sc.orgID)
	if err != nil {
		return err
	}
	if c == nil {
		return notFound("No such call.")
	}
	if c.UserID != q.sc.userID && !slices.Contains(q.sc.scopes, "organization") { // a team's managers go by the lead, not by managing some team
		allowed := false
		if c.LeadID != nil {
			lead, err := s.crm.lead(ctx, q.sc.orgID, q.sc.userID, *c.LeadID)
			allowed = err == nil && lead.Rank != ""
		}
		if !allowed {
			return forbidden("This call's recording is for the person who made it, whoever has the lead now, and their managers.")
		}
	}
	if c.RecordingURL == "" { // never recorded, or past the time the agency keeps recordings (forgetOldCalls)
		return notFound("This call has no recording, or it is no longer kept.")
	}
	link, err := s.carrier.recording(ctx, c.ccid(), c.CallSessionID)
	if err != nil {
		log.Printf("WARN call %s: its recording: %v", c.ID, err)
		return &apiError{http.StatusServiceUnavailable, "recording_away", "The recording can't be played right now. Try again in a moment."}
	}
	if link == "" {
		return notFound("The phone company no longer has this recording.")
	}
	writeJSON(q.w, http.StatusOK, map[string]any{"url": link})
	return nil
}
