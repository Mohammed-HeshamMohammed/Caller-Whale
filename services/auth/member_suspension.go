package main

// A whole account suspended by Caller Whale's staff (D50): disabling it on the person's page tells the owner of each agency they are
// in, by email and in their notification list, that the member is suspended, never why; enabling it again tells them too. Personal
// chat reports' own "suspend" covers personal chats only (messaging); a whole account is suspended here.

import (
	"context"
	"fmt"
	"log"
	"strings"
)

func (s *server) tellAgencyOwners(ctx context.Context, user string, suspended bool) {
	if s.mail == nil || s.cfg.authzURL == "" || s.cfg.authzToken == "" {
		return
	}
	profile, err := readAccess(ctx, s.cfg.authzURL, s.cfg.authzToken, user)
	if err != nil {
		log.Printf("WARN telling agency owners about a suspended member: %v", err)
		return
	}
	if len(profile.Workspaces) == 0 {
		return
	}
	var listed struct {
		Agencies []graceAgency `json:"agencies"`
	}
	if err := s.authzGet(ctx, "/v1/orgs", &listed); err != nil {
		log.Printf("WARN telling agency owners about a suspended member: %v", err)
		return
	}
	agencies := map[string]graceAgency{}
	for _, a := range listed.Agencies {
		agencies[a.OrgID] = a
	}
	var name, tag string
	_ = s.db.QueryRow(ctx, `SELECT display_name, coalesce(tag, '') FROM users WHERE id = $1`, user).Scan(&name, &tag)
	who := strings.TrimSpace(name)
	if who == "" {
		who = "A member"
	} else if tag != "" {
		who += "#" + tag
	}
	told := map[string]bool{}
	for _, space := range profile.Workspaces {
		a, ok := agencies[space.OrgID]
		if !ok || a.OwnerID == "" || a.OwnerID == user || told[a.OwnerID+"/"+a.OrgID] {
			continue // the person's own agency: there is nobody else to tell
		}
		told[a.OwnerID+"/"+a.OrgID] = true
		agency := strings.TrimSpace(a.Name)
		if agency == "" {
			agency = "your agency"
		}
		title := fmt.Sprintf("%s's Caller Whale account was suspended", who)
		message := fmt.Sprintf("Caller Whale suspended %s's account. They cannot sign in or work in %s until it is enabled again. Their leads and work stay where they are.", who, agency)
		text := fmt.Sprintf("%s's account was suspended by Caller Whale.", who)
		if !suspended {
			title = fmt.Sprintf("%s's Caller Whale account is active again", who)
			message = fmt.Sprintf("Caller Whale enabled %s's account again. They can sign in and work in %s as before.", who, agency)
			text = fmt.Sprintf("%s's account is active again.", who)
		}
		var email string
		if s.db.QueryRow(ctx, `SELECT email FROM users WHERE id::text = $1 AND disabled_at IS NULL`, a.OwnerID).Scan(&email) == nil && email != "" {
			if err := s.mail.sendTemplate(ctx, "member_account", email, map[string]any{"title": title, "message": message, "link": s.cfg.landingURL + "/dashboard"}); err != nil {
				log.Printf("WARN telling the owner of %s about a suspended member: %v", a.OrgID, err)
			}
		}
		_ = s.mail.sendNotice(ctx, map[string]any{"user_ids": []string{a.OwnerID}, "category": "work", "org_id": a.OrgID, "kind": "member.account",
			"text": text, "link": "team"})
	}
}
