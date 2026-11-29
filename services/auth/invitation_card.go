package main

// The invitation card: what an invitation link's preview says when it is sent on WhatsApp, Telegram, Slack and the like. Its sender
// can write the invited person's name and a short message; the website's server asks for the card when a link previewer opens the
// link (GET /v1/invitations/{id}/card?key=, the same id or link name and key as the preview) and puts it into the page's tags.

import (
	"html"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	cardNameMax    = 60
	cardMessageMax = 200
	cardTitleTail  = "you're invited to Caller Whale"
	cardPlainLine  = "Open the link to see who invited you and what you get. It works once."
)

// cardText is a card name or message as it is kept: one line, no control characters, at most max characters.
func cardText(raw string, max int, what string) (string, error) {
	text := strings.Join(strings.FieldsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	if utf8.RuneCountInString(text) > max {
		return "", bad(what + " can be at most " + strconv.Itoa(max) + " characters.")
	}
	return text, nil
}

// cardTitle is the card's title: the name its sender wrote, else the link's name in words (rana-the-cupid.e8d4: "rana the cupid"),
// with "you're invited to Caller Whale".
func cardTitle(name, linkName string) string {
	if name == "" && linkName != "" {
		if dot := strings.IndexByte(linkName, '.'); dot > 0 {
			linkName = linkName[:dot]
		}
		name = strings.ReplaceAll(linkName, "-", " ")
	}
	if name == "" {
		return "You're invited to Caller Whale"
	}
	return name + ", " + cardTitleTail
}

// invitationCard answers GET /v1/invitations/{id}/card?key=: the card's tags, ready to go into a page's head, for a waiting
// invitation whose link this is; nothing (204) for any other, so the page keeps its own.
func (s *server) invitationCard(w http.ResponseWriter, r *http.Request) error {
	inv, err := s.invitationByKey(r.Context(), r.PathValue("id"), r.URL.Query().Get(invitationKeyParam))
	if err != nil {
		return err
	}
	if inv == nil {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	title := cardTitle(inv.cardName, inv.linkName)
	line := inv.cardMessage
	if line == "" {
		line = cardPlainLine
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write([]byte(`<meta property="og:title" content="` + html.EscapeString(title) + `" />` + "\n" +
		`<meta property="og:description" content="` + html.EscapeString(line) + `" />` + "\n" +
		`<meta name="description" content="` + html.EscapeString(line) + `" />` + "\n"))
	return err
}
