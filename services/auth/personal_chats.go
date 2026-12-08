package main

// What this service asks the messaging service about personal chats (CRM-02), with AUTH_MESSAGING_URL and the current
// AUTH_MESSAGING_TOKEN: who a person blocked or was blocked by, for people search (D34), and the reports waiting past their day, for
// the founders' reminder (D196).

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

func (s *server) messagingCall() (url, token string, ok bool) {
	current, _, _ := strings.Cut(s.cfg.messagingToken, ",")
	current = strings.TrimSpace(current)
	return s.cfg.messagingURL, current, s.cfg.messagingURL != "" && current != ""
}

// blockedWith is everyone the person blocked or was blocked by. Without messaging, or when it cannot answer, nobody is left out of
// search: a block still stops every message and request there.
func (s *server) blockedWith(ctx context.Context, user string) map[string]bool {
	out := map[string]bool{}
	url, token, ok := s.messagingCall()
	if !ok {
		return out
	}
	var got struct {
		UserIDs []string `json:"user_ids"`
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := getJSON(ctx, url+"/internal/v1/personal/blocks/"+user, token, &got); err != nil {
		log.Printf("WARN people search could not read blocks: %v", err)
		return out
	}
	for _, id := range got.UserIDs {
		out[strings.ToLower(id)] = true
	}
	return out
}

// overdueReportReminders emails the owner and cofounder once for each personal chat report that waited past its day (D196).
func (s *server) overdueReportReminders(ctx context.Context) {
	url, token, ok := s.messagingCall()
	if !ok || s.mail == nil {
		return
	}
	var got struct {
		Reports, Threats, People int
	}
	status, err := postJSONStatus(ctx, url+"/internal/v1/personal/overdue-reports", token, &got)
	if err != nil || status != 200 {
		log.Printf("WARN overdue personal chat reports: %v %d", err, status)
		return
	}
	if got.Reports == 0 {
		return
	}
	lines := []string{fmt.Sprintf("%d personal chat report(s) about %d person(s) waited past their day: threats are looked at within a day, others within 3.", got.Reports, got.People)}
	if got.Threats > 0 {
		lines = append(lines, fmt.Sprintf("%d of them are harassment or threats.", got.Threats))
	}
	lines = append(lines, "They come first in the personal chat report queue; each one is reminded about once.")
	s.tellFounders(ctx, "Caller Whale staff: personal chat reports are overdue", lines)
}
