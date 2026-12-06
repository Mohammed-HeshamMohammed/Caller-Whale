package main

// The daily email in an unpaid plan's grace period (D80, D204; CRM-04). Authorization keeps the day a plan went unpaid and works out
// the stage (grace for 7 days, then read-only, then closed). While an agency is in grace, its owner and admins get one email a day
// and a line in their notification list; members are told nothing until the agency is read-only, which the app's banner covers.

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// watchPlanGrace looks every hour for agencies in their grace period and sends that day's email to any not yet sent.
func (s *server) watchPlanGrace(ctx context.Context) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		s.planGraceEmails(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

type graceAgency struct {
	OrgID       string `json:"org_id"`
	OwnerID     string `json:"owner_id"`
	Name        string `json:"name"`
	UnpaidSince *int64 `json:"unpaid_since"`
	ClosedAt    *int64 `json:"closed_at"`
}

// planGraceEmails sends today's grace email for every agency in grace that has not had it.
func (s *server) planGraceEmails(ctx context.Context) {
	if s.mail == nil || s.cfg.authzURL == "" || s.cfg.authzToken == "" {
		return
	}
	var listed struct {
		Agencies []graceAgency `json:"agencies"`
	}
	if err := s.authzGet(ctx, "/v1/orgs", &listed); err != nil {
		log.Printf("WARN the grace emails could not list the agencies: %v", err)
		return
	}
	for _, a := range listed.Agencies {
		if a.UnpaidSince == nil || a.ClosedAt != nil {
			continue
		}
		if err := s.planGraceEmail(ctx, a); err != nil {
			log.Printf("WARN the grace email for %s: %v", a.OrgID, err)
		}
	}
}

func (s *server) planGraceEmail(ctx context.Context, a graceAgency) error {
	// Authorization decides the stage, so the length of grace is kept in one place.
	var standing struct {
		Stage     string `json:"stage"`
		GraceEnds int64  `json:"grace_ends"`
	}
	if err := s.authzGet(ctx, "/v1/orgs/"+a.OrgID+"/plan-stage", &standing); err != nil {
		return err
	}
	if standing.Stage != "grace" {
		return nil
	}
	t := now()
	day := int((t-*a.UnpaidSince)/86_400) + 1
	var taken bool
	if err := s.db.QueryRow(ctx, `INSERT INTO plan_grace_emails (org_id, unpaid_since, day, at) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING RETURNING true`, a.OrgID, *a.UnpaidSince, day, t).Scan(&taken); err != nil || !taken {
		return nil // sent already today (no row comes back), or the database will be asked again next hour
	}
	people, err := s.ownerAndAdmins(ctx, a)
	if err == nil && len(people) == 0 {
		err = fmt.Errorf("no owner or admin with an email address")
	}
	if err != nil {
		s.releaseGraceDay(ctx, a, day)
		return err
	}
	name := strings.TrimSpace(a.Name)
	if name == "" {
		name = "Your agency"
	}
	left := (standing.GraceEnds - t + 86_399) / 86_400
	when := "today"
	if left > 1 {
		when = fmt.Sprintf("in %d days", left)
	} else if left == 1 {
		when = "tomorrow"
	}
	ends := time.Unix(standing.GraceEnds, 0).UTC().Format("Monday 2 January")
	title := fmt.Sprintf("%s: the plan payment did not go through", name)
	message := fmt.Sprintf("The payment for %s's plan did not go through. Everything keeps working until %s (UTC), %s.\n\n"+
		"After that, the people in the agency can still read and export, but cannot call, text, import or invite anyone until the plan is paid. "+
		"Only the owner and admins get this email.", name, ends, when)
	sent := 0
	ids := []string{}
	for _, p := range people {
		if err := s.mail.sendTemplate(ctx, "plan_grace", p.email, map[string]any{"title": title, "message": message, "link": s.cfg.landingURL + "/dashboard"}); err != nil {
			log.Printf("WARN the grace email to an owner or admin of %s: %v", a.OrgID, err)
			continue
		}
		sent++
		ids = append(ids, p.id)
	}
	if sent == 0 {
		s.releaseGraceDay(ctx, a, day)
		return fmt.Errorf("the notification service took none of the %d emails", len(people))
	}
	_, _ = s.db.Exec(ctx, `UPDATE plan_grace_emails SET sent_to = $4 WHERE org_id = $1 AND unpaid_since = $2 AND day = $3`, a.OrgID, *a.UnpaidSince, day, sent)
	// The same in their notification list, as one line a day (the list is optional: without it only the email goes).
	_ = s.mail.sendNotice(ctx, map[string]any{"user_ids": ids, "category": "work", "org_id": a.OrgID, "kind": "plan.grace",
		"group": fmt.Sprint(day), "text": fmt.Sprintf("The plan payment did not go through. Everything works until %s.", ends), "link": "settings/billing"})
	return nil
}

// releaseGraceDay gives the day back when nothing was sent, so the next hour tries again.
func (s *server) releaseGraceDay(ctx context.Context, a graceAgency, day int) {
	_, _ = s.db.Exec(ctx, `DELETE FROM plan_grace_emails WHERE org_id = $1 AND unpaid_since = $2 AND day = $3`, a.OrgID, *a.UnpaidSince, day)
}

type gracePerson struct{ id, email string }

// ownerAndAdmins is the agency's owner and admins who are not suspended, with an address that works.
func (s *server) ownerAndAdmins(ctx context.Context, a graceAgency) ([]gracePerson, error) {
	var listed struct {
		Members []member `json:"members"`
	}
	if err := s.authzGet(ctx, "/v1/orgs/"+a.OrgID+"/members", &listed); err != nil {
		return nil, err
	}
	ids := []string{}
	if a.OwnerID != "" {
		ids = append(ids, a.OwnerID)
	}
	for _, m := range listed.Members {
		if m.SuspendedAt == nil && slices.ContainsFunc(m.Roles, func(r string) bool { return r == "owner" || r == "admin" }) && !slices.Contains(ids, m.UserID) {
			ids = append(ids, m.UserID)
		}
	}
	out := []gracePerson{}
	for _, id := range ids {
		var email string
		if s.db.QueryRow(ctx, `SELECT email FROM users WHERE id = $1 AND disabled_at IS NULL`, id).Scan(&email) == nil && email != "" {
			out = append(out, gracePerson{id, email})
		}
	}
	return out, nil
}
