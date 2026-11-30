package main

// The announcement banner at the top of the site, for everyone or for some agencies. Anyone may read it, and gets the message only when
// it is for them; platform staff (owner, cofounder, system admin, after a second step) change it from the dashboard.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type announcement struct {
	Enabled   bool   `json:"enabled"`
	Message   string `json:"message"`
	LinkLabel string `json:"link_label"`
	LinkURL   string `json:"link_url"`
	Tone      string `json:"tone"` // info, promo, warning
	UpdatedAt int64  `json:"updated_at"`

	// The tab on the right edge of the home page hero.
	TabEnabled bool   `json:"tab_enabled"`
	TabText    string `json:"tab_text"`
	TabURL     string `json:"tab_url"`

	// Who the banner is for (the side tab is always for every visitor). Only staff read these; others get Targeted.
	Audience     string   `json:"audience,omitempty"` // everyone, trial, plan, agencies
	AudiencePlan string   `json:"audience_plan,omitempty"`
	AudienceOrgs []string `json:"audience_orgs,omitempty"`
	Targeted     bool     `json:"targeted,omitempty"` // the message is for some agencies, and the reader is in one
}

var announcementTones = map[string]bool{"info": true, "promo": true, "warning": true}

// validLink is true for a page on this site (starts with one /) or an https address.
func validLink(u string) bool {
	return (strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//")) || strings.HasPrefix(u, "https://")
}

// clean trims the text and refuses anything the banner should not show. A link may only go to a page on this site or to https.
func (a *announcement) clean() error {
	a.Message = strings.TrimSpace(a.Message)
	a.LinkLabel = strings.TrimSpace(a.LinkLabel)
	a.LinkURL = strings.TrimSpace(a.LinkURL)
	a.TabText = strings.TrimSpace(a.TabText)
	a.TabURL = strings.TrimSpace(a.TabURL)
	switch {
	case utf8.RuneCountInString(a.Message) > 200:
		return bad("The message can be up to 200 characters.")
	case a.Enabled && a.Message == "":
		return bad("Write the message before turning the banner on.")
	case !announcementTones[a.Tone]:
		return bad("Choose a style: info, promo or warning.")
	case utf8.RuneCountInString(a.LinkLabel) > 30:
		return bad("The link text can be up to 30 characters.")
	case a.LinkURL != "" && a.LinkLabel == "":
		return bad("Add the text for the link.")
	case a.LinkURL != "" && !validLink(a.LinkURL):
		return bad("The link must start with / (a page on this site) or https://.")
	case len(a.LinkURL) > 300 || len(a.TabURL) > 300:
		return bad("The link is too long.")
	case utf8.RuneCountInString(a.TabText) > 30:
		return bad("The tab text can be up to 30 characters.")
	case a.TabEnabled && (a.TabText == "" || !validLink(a.TabURL)):
		return bad("The side tab needs its text and a link that starts with / or https://.")
	}
	if a.LinkURL == "" {
		a.LinkLabel = ""
	}
	if a.Audience == "" {
		a.Audience = "everyone"
	}
	a.Targeted, a.AudiencePlan = false, strings.TrimSpace(a.AudiencePlan)
	switch a.Audience {
	case "everyone", "trial":
		a.AudiencePlan, a.AudienceOrgs = "", []string{}
	case "plan":
		a.AudienceOrgs = []string{}
		if a.AudiencePlan == "" || len(a.AudiencePlan) > 40 {
			return bad("Choose the plan the banner is for.")
		}
	case "agencies":
		a.AudiencePlan = ""
		if len(a.AudienceOrgs) == 0 || len(a.AudienceOrgs) > 500 {
			return bad("Choose the agencies the banner is for (up to 500).")
		}
		for _, org := range a.AudienceOrgs {
			if _, err := uuid.Parse(org); err != nil {
				return bad("Choose valid agencies.")
			}
		}
	default:
		return bad("The banner is for everyone, agencies on a trial, one plan, or a list of agencies.")
	}
	return nil
}

// readAnnouncement is what staff saved, or the defaults before they have.
func (s *server) readAnnouncement(ctx context.Context) (announcement, error) {
	a := announcement{Audience: "everyone", Tone: "info", TabEnabled: true, TabText: "Start for free", TabURL: "/signup"}
	var enabled, tab int
	err := s.db.QueryRow(ctx, `SELECT enabled, message, link_label, link_url, tone, updated_at, tab_enabled, tab_text, tab_url, audience, audience_plan, audience_orgs
		FROM site_announcement WHERE id = 'site'`).
		Scan(&enabled, &a.Message, &a.LinkLabel, &a.LinkURL, &a.Tone, &a.UpdatedAt, &tab, &a.TabText, &a.TabURL, &a.Audience, &a.AudiencePlan, &a.AudienceOrgs)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil
	}
	a.TabEnabled, a.Enabled = tab == 1, enabled == 1
	return a, err
}

func (s *server) getAnnouncement(w http.ResponseWriter, r *http.Request) error {
	a, err := s.readAnnouncement(r.Context())
	if err != nil {
		return err
	}
	if a.Audience != "everyone" && a.Enabled {
		if s.inAudience(r, a) {
			a.Targeted = true
		} else {
			a.Enabled, a.Message, a.LinkLabel, a.LinkURL = false, "", "", ""
		}
	}
	a.Audience, a.AudiencePlan, a.AudienceOrgs = "", "", nil // not the reader's business
	w.Header().Set("Cache-Control", "no-store")             // the answer depends on who asks
	writeJSON(w, http.StatusOK, a)
	return nil
}

// inAudience is whether the person asking is in an agency the banner is for. A visitor, or anything that cannot be read now, is not.
func (s *server) inAudience(r *http.Request, a announcement) bool {
	c, err := s.person(r)
	if err != nil {
		return false
	}
	profile, err := readAccess(r.Context(), s.cfg.authzURL, s.cfg.authzToken, c.Sub)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(profile.Workspaces, func(space workspaceAccess) bool {
		if a.Audience == "agencies" {
			return slices.Contains(a.AudienceOrgs, space.OrgID)
		}
		plan, err := s.standingFor(r.Context(), space.OrgID)
		if err != nil {
			return false
		}
		if a.Audience == "trial" {
			return plan.Status == "trialing"
		}
		return plan.Plan == a.AudiencePlan
	})
}

// adminAnnouncement is GET /v1/admin/announcement: all of it, with who it is for, for the editor.
func (s *server) adminAnnouncement(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.staffActor(r, true); err != nil {
		return err
	}
	a, err := s.readAnnouncement(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, a)
	return nil
}

func (s *server) setAnnouncement(w http.ResponseWriter, r *http.Request) error {
	c, err := s.staffActor(r, true)
	if err != nil {
		return err
	}
	var a announcement
	if err := readJSON(w, r, &a); err != nil {
		return err
	}
	if err := a.clean(); err != nil {
		return err
	}
	enabled := 0
	if a.Enabled {
		enabled = 1
	}
	tab := 0
	if a.TabEnabled {
		tab = 1
	}
	a.UpdatedAt = now()
	if _, err := s.db.Exec(r.Context(), `INSERT INTO site_announcement (id, enabled, message, link_label, link_url, tone, updated_at, tab_enabled, tab_text, tab_url, audience, audience_plan, audience_orgs)
		VALUES ('site', $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (id) DO UPDATE SET enabled = $1, message = $2, link_label = $3, link_url = $4, tone = $5, updated_at = $6, tab_enabled = $7, tab_text = $8, tab_url = $9,
			audience = $10, audience_plan = $11, audience_orgs = $12`,
		enabled, a.Message, a.LinkLabel, a.LinkURL, a.Tone, a.UpdatedAt, tab, a.TabText, a.TabURL, a.Audience, a.AudiencePlan, a.AudienceOrgs); err != nil {
		return err
	}
	s.logAccess(r.Context(), "platform", "", c.Sub, "", "", "staff.announcement_set", map[string]any{"on": a.Enabled, "message": a.Message, "audience": a.Audience, "plan": a.AudiencePlan, "agencies": len(a.AudienceOrgs)})
	writeJSON(w, http.StatusOK, a)
	return nil
}
