package main

// Email: the one place in Caller Whale that talks to the mail server and the one place the email templates live. Other services
// send {template, to, data} to POST /v1/mail with their service token; they never see the SMTP login or write a message.

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Message is one email, ready to send.
type Message struct {
	To      string
	ReplyTo string // optional: where a reply goes (the person who wrote through the contact form)
	Subject string
	Text    string
	HTML    string
}

// Sender sends a message. The real one is SMTP; tests use a fake that records it.
type Sender interface {
	Send(Message) error
}

// SMTP sends through the mail server: STARTTLS on 587 (or any port but 465), TLS on 465, never in the clear.
type SMTP struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

// Configured says whether the mail server and the sender address are both set.
func (s SMTP) Configured() bool {
	return strings.TrimSpace(s.Host) != "" && strings.TrimSpace(s.From) != ""
}

func (s SMTP) Send(m Message) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("the sender address is not an address: %w", err)
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil {
		return fmt.Errorf("%w: the recipient is not an address: %w", errPermanent, err)
	}
	body, err := build(from, to, m)
	if err != nil {
		// A message that cannot be written never can be: trying it again for a day changes nothing (CRM-33 review).
		return fmt.Errorf("%w: %w", errPermanent, err)
	}
	addr := net.JoinHostPort(s.Host, s.Port)
	dialer := &net.Dialer{Timeout: 20 * time.Second}
	var conn net.Conn
	if s.Port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("could not reach the mail server: %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(40 * time.Second))
	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("the mail server did not greet us: %w", err)
	}
	defer client.Close()
	if s.Port != "465" {
		if err := client.StartTLS(&tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("the mail server would not start TLS: %w", err)
		}
	}
	if s.User != "" {
		if err := client.Auth(smtp.PlainAuth("", s.User, s.Password, s.Host)); err != nil {
			return fmt.Errorf("the mail server refused the login: %w", err)
		}
	}
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("the mail server refused the sender: %w", err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return refusal("the mail server refused the recipient", err)
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return refusal("the mail server refused the message", err)
	}
	_ = client.Quit() // the message was accepted; a failed goodbye does not change that
	return nil
}

// refusal is the error for a mail server that said no to one message. A 5xx answer (no such recipient, the content refused) is
// marked errPermanent, since no retry changes it; anything else ("try later", a lost connection) is left to be tried again.
func refusal(what string, err error) error {
	var answer *textproto.Error
	if errors.As(err, &answer) && answer.Code >= 500 {
		return fmt.Errorf("%w: %s: %w", errPermanent, what, err)
	}
	return fmt.Errorf("%s: %w", what, err)
}

// build writes the message with a plain-text part and, when there is one, an HTML part.
func build(from, to *mail.Address, m Message) ([]byte, error) {
	if strings.ContainsAny(m.Subject, "\r\n") {
		return nil, errors.New("the subject has a line break")
	}
	var out bytes.Buffer
	header := func(k, v string) { fmt.Fprintf(&out, "%s: %s\r\n", k, v) }
	header("From", address(from))
	header("To", address(to))
	if m.ReplyTo != "" {
		reply, err := mail.ParseAddress(m.ReplyTo)
		if err != nil {
			return nil, errors.New("the reply address is not an address")
		}
		header("Reply-To", address(reply))
	}
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", time.Now().UTC().Format(time.RFC1123Z))
	header("MIME-Version", "1.0")
	// Each part is quoted-printable: a line of the message may be longer than a mail server takes (998 characters; a contact message
	// or a one-line HTML page often is), and quoted-printable wraps it without changing what the reader sees (CRM-33 review). It also
	// writes every line break as CRLF and encodes a lone CR or LF, so nothing in the text can end the message early.
	if m.HTML == "" {
		header("Content-Type", "text/plain; charset=utf-8")
		header("Content-Transfer-Encoding", "quoted-printable")
		out.WriteString("\r\n")
		if err := writeQuoted(&out, m.Text); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	}
	mp := multipart.NewWriter(&out)
	header("Content-Type", "multipart/alternative; boundary="+mp.Boundary())
	out.WriteString("\r\n")
	for _, part := range []struct{ kind, body string }{{"text/plain", m.Text}, {"text/html", m.HTML}} {
		w, err := mp.CreatePart(textproto.MIMEHeader{"Content-Type": {part.kind + "; charset=utf-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return nil, err
		}
		if err := writeQuoted(w, part.body); err != nil {
			return nil, err
		}
	}
	if err := mp.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// webLink says whether a link is a web address, the only kind an email's button may open (not javascript: or data:; CRM-33 review).
func webLink(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Host != "" && (strings.EqualFold(u.Scheme, "https") || strings.EqualFold(u.Scheme, "http"))
}

// oneLine says whether each value is one short line: a name or role that goes into a subject or a sentence (CRM-33 review).
func oneLine(values ...string) bool {
	for _, v := range values {
		if utf8.RuneCountInString(v) > 200 || strings.ContainsAny(v, "\r\n") {
			return false
		}
	}
	return true
}

// address writes an address for a header, with its name when the line stays well within what a mail server takes (998 characters);
// a very long name is left out, the address alone always fits (CRM-33 review).
func address(a *mail.Address) string {
	if s := a.String(); len(s) <= 900 {
		return s
	}
	return (&mail.Address{Address: a.Address}).String()
}

// writeQuoted writes text as quoted-printable, its line breaks (\n or \r\n) as CRLF.
func writeQuoted(w io.Writer, text string) error {
	q := quotedprintable.NewWriter(w)
	if _, err := q.Write([]byte(strings.ReplaceAll(text, "\r\n", "\n"))); err != nil {
		return err
	}
	return q.Close()
}

// Render turns a template name and its data into a message for one recipient. Templates live here and nowhere else.
func Render(template, to string, data map[string]any) (Message, error) {
	str := func(k string) string {
		v, _ := data[k].(string)
		return strings.TrimSpace(v)
	}
	switch template {
	case "mfa_code":
		code := str("code")
		if code == "" || len(code) > 12 || strings.ContainsAny(code, " \r\n") {
			return Message{}, errors.New("mfa_code needs a short code")
		}
		return Message{
			To:      to,
			Subject: "Your Caller Whale code",
			Text:    code + " is your Caller Whale code. It works for 10 minutes. If you did not just try to sign in, ignore this and change your password.",
		}, nil
	case "confirm_email":
		link := str("link")
		if link == "" || !strings.HasPrefix(link, "https://") && !strings.HasPrefix(link, "http://") {
			return Message{}, errors.New("confirm_email needs a link")
		}
		name := str("name")
		greeting := "Hello,"
		if name != "" {
			greeting = "Hello " + name + ","
		}
		text := greeting + "\n\nConfirm your email address to finish setting up your Caller Whale account:\n\n" + link + "\n\nThe link works once and expires in 2 days. If you did not create an account, ignore this email.\n\n— Caller Whale"
		e := html.EscapeString
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px">` +
			"<p>" + e(greeting) + "</p><p>Confirm your email address to finish setting up your Caller Whale account.</p>" +
			`<p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Confirm my email</a></p>` +
			`<p style="color:#666;font-size:13px">The link works once and expires in 2 days. If you did not create an account, ignore this email.</p></div>`
		return Message{To: to, Subject: "Confirm your Caller Whale email", Text: text, HTML: page}, nil
	case "invitation":
		inviter, link := str("inviter"), str("link")
		if inviter == "" || !webLink(link) || !oneLine(inviter, str("name")) {
			return Message{}, errors.New("invitation needs inviter and link")
		}
		credits, _ := data["monthly_credits"].(float64)
		name := str("name")
		greeting := "Hello,"
		if name != "" {
			greeting = "Hello " + name + ","
		}
		n := thousands(int64(credits))
		text := greeting + "\n\n" + inviter + " has invited you to Caller Whale, the desktop app for your lists, Skip Tracing and calls.\n\n" +
			"Your account comes with " + n + " credits a month.\n\n" +
			"1. Create your account at " + link + " with this email address (" + to + "), or sign in with Google if it is a Google account.\n" +
			"2. Open your dashboard and download the desktop app.\n" +
			"3. Sign in to the app with the same account.\n\n" +
			"Only this email address can use the invitation.\n\n— Caller Whale"
		e := html.EscapeString
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px">` +
			"<p>" + e(greeting) + "</p>" +
			"<p><strong>" + e(inviter) + "</strong> has invited you to Caller Whale, the desktop app for your lists, Skip Tracing and calls.</p>" +
			"<p>Your account comes with <strong>" + n + " credits a month</strong>.</p>" +
			"<ol><li>Create your account with this email address (" + e(to) + "), or sign in with Google if it is a Google account.</li>" +
			"<li>Open your dashboard and download the desktop app.</li><li>Sign in to the app with the same account.</li></ol>" +
			`<p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Accept the invitation</a></p>` +
			`<p style="color:#666;font-size:13px">Only this email address can use the invitation.</p></div>`
		return Message{To: to, Subject: inviter + " invited you to Caller Whale", Text: text, HTML: page}, nil
	case "team_invitation":
		inviter, role, link := str("inviter"), str("role"), str("link")
		if inviter == "" || !webLink(link) || !oneLine(inviter, role, str("role_name"), str("expires")) {
			return Message{}, errors.New("team invitation needs inviter and link")
		}
		// role_name is the role in words ("Team lead"); expires says how long the invitation works ("72 hours"). Without a role the
		// invitation gives something else ("an agency of your own"), which role_name then says.
		gives := ""
		if name := str("role_name"); name != "" && role != "" {
			role = name
		} else {
			gives = name
		}
		expires := str("expires")
		if expires == "" {
			expires = "one hour"
		}
		// agency is the name of the agency inviting ("Blue Door Homes"); without it the email says Caller Whale, as before.
		agency := strings.TrimSpace(str("agency"))
		if strings.ContainsAny(agency, "\r\n") || len(agency) > 200 {
			agency = ""
		}
		where, subject := "Caller Whale", "Your Caller Whale invitation"
		if agency != "" && agency != "Caller Whale" {
			where, subject = agency+" on Caller Whale", "Join "+agency+" on Caller Whale"
		}
		e := html.EscapeString
		joins := " invited you to join " + where + " as " + role + "."
		joinsHTML := " invited you to join <strong>" + e(where) + "</strong> as <strong>" + e(role) + "</strong>."
		if role == "" {
			joins, joinsHTML = " invited you to "+where+".", " invited you to <strong>"+e(where)+"</strong>."
			if gives != "" {
				joins += " You get " + gives + "."
				joinsHTML += " You get <strong>" + e(gives) + "</strong>."
			}
		}
		text := inviter + joins + "\n\nOpen the invitation: " + link + "\n\nSign in or create an account with " + to + ", confirm your email, then accept it. This invitation expires " + expires + " after it was created.\n\nOnly this email address can accept it. If you did not expect it, you can report it from the invitation page."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` + e(inviter) + `</strong>` + joinsHTML + `</p><p>Sign in or create an account with ` + e(to) + `, confirm your email, then accept it. This invitation expires ` + e(expires) + ` after it was created.</p><p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Open the invitation</a></p><p style="color:#666;font-size:13px">Only this email address can accept it. If you did not expect it, you can report it from the invitation page.</p></div>`
		return Message{To: to, Subject: subject, Text: text, HTML: page}, nil
	case "contact":
		// A message from the website's contact form, sent to the team's inbox (the "to"). The writer's address is the reply address.
		from, message := str("email"), str("message")
		writer, err := mail.ParseAddress(from)
		if err != nil || writer.Name != "" || message == "" || len(message) > 4000 {
			return Message{}, errors.New("contact needs the writer's email and a message")
		}
		name := str("name")
		if len(name) > 120 || strings.ContainsAny(name, "\r\n") {
			return Message{}, errors.New("contact needs a short name")
		}
		label := writer.Address
		if name != "" {
			label = name + " <" + writer.Address + ">"
		}
		text := "From the contact form on the website:\n\n" + label + "\n\n" + message + "\n\nReply to this email to answer them."
		e := html.EscapeString
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:560px">` +
			"<p><strong>" + e(label) + "</strong> wrote through the contact form:</p>" +
			`<p style="white-space:pre-wrap">` + e(message) + "</p>" +
			`<p style="color:#666;font-size:13px">Reply to this email to answer them.</p></div>`
		return Message{To: to, ReplyTo: writer.Address, Subject: "Contact form: " + subjectOf(name, writer.Address), Text: text, HTML: page}, nil
	case "report":
		// A scheduled report from the CRM: totals only; the details open in Caller Whale (D227). No lead is named here.
		agency, period, link := str("agency"), str("period"), str("link")
		lines, _ := data["lines"].([]any)
		if agency == "" || period == "" || !strings.HasPrefix(link, "https://") || len(lines) == 0 || len(lines) > 20 ||
			strings.ContainsAny(agency+period, "\r\n") || len(agency) > 200 || len(period) > 80 {
			return Message{}, errors.New("report needs agency, period, lines and an https link")
		}
		e := html.EscapeString
		var text, rows strings.Builder
		for _, l := range lines {
			m, _ := l.(map[string]any)
			label, _ := m["label"].(string)
			value := fmt.Sprint(m["value"])
			if v, ok := m["value"].(float64); ok {
				value = thousands(int64(v))
			}
			if label == "" || len(label) > 80 {
				return Message{}, errors.New("each report line needs a short label")
			}
			text.WriteString(label + ": " + value + "\n")
			rows.WriteString(`<tr><td style="padding:4px 16px 4px 0">` + e(label) + `</td><td style="text-align:right"><strong>` + e(value) + `</strong></td></tr>`)
		}
		body := agency + ", " + period + "\n\n" + text.String() + "\nThe details: " + link + "\n\nYou get this because a report was scheduled for you in Caller Whale."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(agency) + `</strong>, ` + e(period) + `</p><table>` + rows.String() + `</table><p><a href="` + e(link) +
			`" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Open the details</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because a report was scheduled for you in Caller Whale.</p></div>`
		return Message{To: to, Subject: agency + ": " + period, Text: body, HTML: page}, nil
	case "status":
		// Something is down, or back (D235): to the people who chose these emails.
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || len(message) > 2000 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("status needs a title and an https link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nSee the status page: " + link + "\n\nYou get this because you chose status emails in Caller Whale."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">See the status page</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because you chose status emails in Caller Whale.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "access_ending":
		// Access set to end on a date ends in two days: to the person who set it and the person (access_ends.go).
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || message == "" || len(message) > 2000 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("access_ending needs a title, the message and an https link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nOpen the dashboard: " + link + "\n\nYou get this because someone's Caller Whale access is set to end."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">Open the dashboard</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because someone's Caller Whale access is set to end.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "member_account":
		// Caller Whale's staff suspended a member's whole account, or enabled it again: to the owner of each agency they are in, never
		// why (D50, people_admin.go in auth).
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || message == "" || len(message) > 2000 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("member_account needs a title, the message and an https link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nOpen the dashboard: " + link + "\n\nYou get this because you own an agency in Caller Whale that this person is in."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">Open the dashboard</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because you own an agency in Caller Whale that this person is in.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "plan_grace":
		// An agency's plan payment failed and it is in its grace period: once a day to its owner and admins (D204, plan_grace.go in auth).
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || message == "" || len(message) > 2000 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("plan_grace needs a title, the message and an https link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nPay or change the plan: " + link + "\n\nYou get this because you own or run this agency in Caller Whale."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">Pay or change the plan</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because you own or run this agency in Caller Whale.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "staff_alert":
		// Something sensitive was done in the staff dashboard, or waits there: to the founders.
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || message == "" || len(message) > 2000 || !strings.HasPrefix(link, "http") {
			return Message{}, errors.New("staff_alert needs a title, the message and a link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nOpen the dashboard: " + link + "\n\nYou get this because you are a founder of Caller Whale. If you did not expect it, look at the access history."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">Open the dashboard</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because you are a founder of Caller Whale. If you did not expect it, look at the access history.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "support_reply":
		// Caller Whale's staff answered an agency's support conversation (D292).
		title, message, link := str("title"), str("message"), str("link")
		if title == "" || len(title) > 160 || strings.ContainsAny(title, "\r\n") || message == "" || len(message) > 2000 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("support_reply needs a title, the message and an https link")
		}
		e := html.EscapeString
		text := title + "\n\n" + message + "\n\nRead and reply: " + link + "\n\nYou get this because you wrote to Caller Whale support."
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p><strong>` +
			e(title) + `</strong></p><p style="white-space:pre-wrap">` + e(message) + `</p><p><a href="` + e(link) + `">Read and reply</a></p>` +
			`<p style="color:#666;font-size:13px">You get this because you wrote to Caller Whale support.</p></div>`
		return Message{To: to, Subject: title, Text: text, HTML: page}, nil
	case "breach_notice":
		// A security breach affecting the agency's data, to its owner within 72 hours (D236). The words are staff's; the
		// lawyer sets what else must be said.
		what, toDo, discovered := str("what"), str("to_do"), str("discovered")
		if what == "" || toDo == "" || discovered == "" || len(what) > 5000 || len(toDo) > 5000 {
			return Message{}, errors.New("breach_notice needs what happened, what to do and when it was found")
		}
		e := html.EscapeString
		text := "We are writing to tell you about a security incident that affected your agency's data in Caller Whale.\n\nWhen we learned of it: " + discovered +
			"\n\nWhat happened:\n" + what + "\n\nWhat you should do:\n" + toDo + "\n\nReply to this email with any question. We will tell you of anything new we learn.\n\n— Caller Whale"
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:560px">` +
			`<p>We are writing to tell you about a security incident that affected your agency's data in Caller Whale.</p>` +
			`<p><strong>When we learned of it:</strong> ` + e(discovered) + `</p><p><strong>What happened</strong></p><p style="white-space:pre-wrap">` + e(what) +
			`</p><p><strong>What you should do</strong></p><p style="white-space:pre-wrap">` + e(toDo) + `</p><p>Reply to this email with any question. We will tell you of anything new we learn.</p></div>`
		return Message{To: to, Subject: "Important: a security incident affecting your Caller Whale data", Text: text, HTML: page}, nil
	case "new_sign_in":
		// A sign-in from a device the person never used (D242), with a way to end it.
		device, place, at, link := str("device"), str("place"), str("at"), str("link")
		if device == "" || at == "" || !strings.HasPrefix(link, "http") || len(device) > 80 || len(place) > 80 || strings.ContainsAny(device+place, "\r\n") {
			return Message{}, errors.New("new_sign_in needs the device, the time and a link")
		}
		e := html.EscapeString
		text := "Someone signed in to your Caller Whale account from a new device.\n\nDevice: " + device + "\nWhere: " + place + "\nWhen: " + at +
			"\n\nIf it was you, there is nothing to do.\n\nIf it wasn't you, sign that device out and choose a new password: " + link + "\n\n— Caller Whale"
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px">` +
			`<p>Someone signed in to your Caller Whale account from a new device.</p><p><strong>Device:</strong> ` + e(device) + `<br><strong>Where:</strong> ` + e(place) +
			`<br><strong>When:</strong> ` + e(at) + `</p><p>If it was you, there is nothing to do.</p>` +
			`<p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">This wasn't me</a></p>` +
			`<p style="color:#666;font-size:13px">The button signs that device out and emails you a link to choose a new password.</p></div>`
		return Message{To: to, Subject: "New sign-in to your Caller Whale account", Text: text, HTML: page}, nil
	case "notice":
		// One notice from the list, emailed at once because the person chose email for its category (CRM-39, outside.go).
		message, category, link := str("text"), str("category"), str("link")
		if message == "" || len(message) > 300 || strings.ContainsAny(message, "\r\n") || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("notice needs the text and an https link")
		}
		e := html.EscapeString
		why := "You get this because you chose email for " + categoryWords(category) + " notifications in Caller Whale. Change it in Settings, Notifications."
		text := message + "\n\nOpen Caller Whale: " + link + "\n\n" + why
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p>` +
			e(message) + `</p><p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Open Caller Whale</a></p>` +
			`<p style="color:#666;font-size:13px">` + e(why) + `</p></div>`
		subject := message
		if len(subject) > 120 {
			subject = strings.TrimSpace(subject[:117]) + "..."
		}
		return Message{To: to, Subject: subject, Text: text, HTML: page}, nil
	case "digest":
		// Once a day: what is still unread in the categories the person gets the digest for (CRM-39, outside.go).
		lines, _ := data["lines"].([]any)
		link := str("link")
		more, _ := data["more"].(bool)
		if len(lines) == 0 || len(lines) > 20 || !strings.HasPrefix(link, "https://") {
			return Message{}, errors.New("digest needs 1 to 20 lines and an https link")
		}
		e := html.EscapeString
		var text, items strings.Builder
		for _, l := range lines {
			line, _ := l.(string)
			line = strings.TrimSpace(line)
			if line == "" || len(line) > 300 || strings.ContainsAny(line, "\r\n") {
				return Message{}, errors.New("each digest line is one line of text")
			}
			text.WriteString("- " + line + "\n")
			items.WriteString("<li>" + e(line) + "</li>")
		}
		if more {
			text.WriteString("- and more\n")
			items.WriteString("<li>and more</li>")
		}
		why := "You get this daily email because you have unread notifications in Caller Whale. Change it in Settings, Notifications."
		body := "Still unread in Caller Whale:\n\n" + text.String() + "\nOpen Caller Whale: " + link + "\n\n" + why
		page := `<div style="font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;font-size:15px;line-height:1.5;color:#1b1b1b;max-width:520px"><p>Still unread in Caller Whale:</p><ul>` +
			items.String() + `</ul><p><a href="` + e(link) + `" style="display:inline-block;background:#111;color:#fff;padding:10px 18px;border-radius:999px;text-decoration:none">Open Caller Whale</a></p>` +
			`<p style="color:#666;font-size:13px">` + e(why) + `</p></div>`
		return Message{To: to, Subject: "Your unread Caller Whale notifications", Text: body, HTML: page}, nil
	}
	return Message{}, errors.New("unknown template")
}

// categoryWords names a notification category in a sentence.
func categoryWords(category string) string {
	switch category {
	case "work":
		return "work"
	case "personal":
		return "personal chat"
	}
	return "account and security"
}

// subjectOf names the writer in a subject line: their name when given, else their address.
func subjectOf(name, address string) string {
	if name != "" {
		return name
	}
	return address
}

// thousands writes 12500 as "12,500".
func thousands(v int64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	digits := fmt.Sprintf("%d", v)
	var b strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
