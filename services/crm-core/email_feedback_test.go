package crm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"regexp"
	"strings"
	"testing"
	"time"
)

// htmlOf is an email's HTML version.
func htmlOf(t *testing.T, raw []byte) string {
	t.Helper()
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	media, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if media != "multipart/alternative" {
		t.Fatalf("not a text and HTML email: %s", media)
	}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err != nil {
			t.Fatal("no HTML version")
		}
		if strings.HasPrefix(p.Header.Get("Content-Type"), "text/html") {
			b, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, p))
			return string(b)
		}
	}
}

// CRM-10: the agency sets how long a reply may wait (D318); emails go as text and HTML; SES's bounces and complaints mark the email
// and stop email to the address; the agency's rates raise warned, limited and suspended, the owner is told and appeals, and staff
// see the rates and clear the step (D269).
func TestEmailWaitHTMLBouncesComplaintsAndStanding(t *testing.T) {
	e := newEnv(t)
	e.seed()
	ctx := context.Background()
	provider := &fakeMail{}
	signer := newSNSSigner(t)
	e.s.mail = provider
	e.s.fetchCert = func(context.Context, string) ([]byte, error) { return signer.cert, nil }
	e.s.cfg.emailPublicURL, e.s.cfg.emailReplyDomain, e.s.cfg.emailTopic = "https://api.test", "reply.test", "arn:aws:sns:us-east-1:1:inbound"
	g := owner()
	g.Roles = []string{"owner"}
	e.rules.grants[alice+"|"+orgA] = g
	e.rules.grants[bob+"|"+orgA] = grantReply{Allowed: true, Scopes: []string{"own"}, Capabilities: []string{"edit", "call", "message"}, Roles: []string{"caller"}}
	lead, other := newID(t), newID(t)
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": lead, "name": "Pat", "phone": "512-555-0811", "email": "pat@example.com"}), "applied")
	e.want(e.op(alice, orgA, "lead.create", map[string]any{"id": other, "name": "Lee", "phone": "512-555-0812", "email": "lee@example.com"}), "applied")
	if _, err := e.admin.Exec(ctx, `UPDATE crm.leads SET assignee_id = $1 WHERE id IN ($2, $3)`, bob, lead, other); err != nil {
		t.Fatal(err)
	}
	send := func(to string) (int, map[string]any) {
		return e.call(bob, orgA, "POST", "/api/v1/leads/"+to+"/emails", map[string]any{"subject": "Your house", "body": "Hi, see https://example.com/offer <now>.\n\nThanks"})
	}
	post := func(message any) {
		t.Helper()
		b, _ := json.Marshal(message)
		raw, _ := json.Marshal(signer.notification(e.s.cfg.emailTopic, string(b)))
		rec := httptest.NewRecorder()
		e.s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/public/email/inbound", bytes.NewReader(raw)))
		if rec.Code != 200 {
			t.Fatalf("notification: %d", rec.Code)
		}
	}

	// The agency's own wait time.
	if status, _ := e.call(alice, orgA, "PUT", "/api/v1/email/settings", map[string]any{"wait_minutes": 3}); status != 400 {
		t.Fatalf("a 3-minute wait: %d", status)
	}
	if status, _ := e.call(bob, orgA, "PUT", "/api/v1/email/settings", map[string]any{"wait_minutes": 60}); status != 403 {
		t.Fatalf("a caller sets the wait: %d", status)
	}
	e.call(alice, orgA, "PUT", "/api/v1/email/settings", map[string]any{"postal_address": "1 Main St, Austin TX 78701"})
	if _, set := e.call(alice, orgA, "PUT", "/api/v1/email/settings", map[string]any{"wait_minutes": 60}); set["wait_minutes"] != float64(60) || set["postal_address"] != "1 Main St, Austin TX 78701" {
		t.Fatalf("settings: %v", set)
	}
	_, dom := e.call(alice, orgA, "POST", "/api/v1/email/domains", map[string]any{"domain": "mail.green-door.test"})
	e.call(alice, orgA, "POST", "/api/v1/email/domains/"+dom["id"].(string)+"/check", nil)

	// Text and HTML: the HTML escapes what was written, keeps its paragraphs, links the tracked link and carries the address.
	if status, out := send(lead); status != 200 {
		t.Fatalf("send: %d %v", status, out)
	}
	provider.mu.Lock()
	first := provider.sent[0]
	provider.mu.Unlock()
	page := htmlOf(t, first)
	if !strings.Contains(page, `<a href="https://api.test/api/v1/public/email/l/`) || strings.Contains(page, "https://example.com/offer") ||
		!strings.Contains(page, "&lt;now&gt;") || strings.Count(page, "<p>") < 2 || !strings.Contains(page, "1 Main St, Austin TX 78701") ||
		!strings.Contains(page, "/api/v1/public/email/u/") {
		t.Fatalf("the HTML version:\n%s", page)
	}

	// A reply waits the agency's 60 minutes before the team's leads are told.
	msg, _ := mail.ReadMessage(bytes.NewReader(first))
	replyTo := strings.Trim(msg.Header.Get("Reply-To"), "<>")
	reply := "From: Pat <pat@example.com>\r\nTo: " + replyTo + "\r\nSubject: Re\r\nContent-Type: text/plain\r\n\r\nCall me.\r\n"
	post(map[string]any{"notificationType": "Received", "mail": map[string]any{"destination": []string{replyTo}, "source": "pat@example.com"},
		"receipt": map[string]any{"action": map[string]any{"type": "SNS", "encoding": "BASE64"}}, "content": base64.StdEncoding.EncodeToString([]byte(reply))})
	var due time.Time
	if err := e.admin.QueryRow(ctx, `SELECT due_at FROM crm.email_waits WHERE org_id = $1`, orgA).Scan(&due); err != nil || time.Until(due) < 55*time.Minute {
		t.Fatalf("the reply's wait: %v %v", due, err)
	}
	// Due while the sign-in rules cannot be read: nobody can be told, so the wait stays and is tried again (CRM-10 review).
	if _, err := e.admin.Exec(ctx, `UPDATE crm.email_waits SET due_at = now() - interval '1 minute' WHERE org_id = $1`, orgA); err != nil {
		t.Fatal(err)
	}
	e.rules.down = true
	if err := e.s.checkEmailWaits(ctx); err != nil {
		t.Fatal(err)
	}
	e.rules.down = false
	var waits int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.email_waits WHERE org_id = $1`, orgA).Scan(&waits); err != nil || waits != 1 {
		t.Fatalf("a wait nobody could be told about was dropped: %d %v", waits, err)
	}
	if err := e.s.checkEmailWaits(ctx); err != nil {
		t.Fatal(err)
	}
	var waitTasks int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.tasks WHERE assignee_id = $1 AND title LIKE 'An email from Pat%'`, alice).Scan(&waitTasks); err != nil || waitTasks != 1 {
		t.Fatalf("the owner was told once the rules answered: %d %v", waitTasks, err)
	}
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.email_waits WHERE org_id = $1`, orgA).Scan(&waits); err != nil || waits != 0 {
		t.Fatalf("the wait stayed after its people were told: %d %v", waits, err)
	}

	// A passing bounce changes nothing; a permanent one marks the email and stops email to the address.
	post(map[string]any{"eventType": "Bounce", "mail": map[string]any{"messageId": "ses-1"},
		"bounce": map[string]any{"bounceType": "Transient", "bouncedRecipients": []any{map[string]any{"emailAddress": "pat@example.com"}}}})
	if status, _ := send(lead); status != 200 {
		t.Fatalf("a passing bounce stopped email: %d", status)
	}
	post(map[string]any{"eventType": "Bounce", "mail": map[string]any{"messageId": "ses-1"},
		"bounce": map[string]any{"bounceType": "Permanent", "bouncedRecipients": []any{map[string]any{"emailAddress": "pat@example.com"}}}})
	if status, _ := send(lead); status != 409 {
		t.Fatalf("emailed a bounced address: %d", status)
	}
	var status string
	if err := e.admin.QueryRow(ctx, `SELECT e.status FROM crm.lead_emails e JOIN crm.email_sent s ON s.email_id = e.id WHERE s.provider_id = 'ses-1'`).Scan(&status); err != nil || status != "bounced" {
		t.Fatalf("the bounced email: %q %v", status, err)
	}

	// Rates: 100 emails in the window. A 5% bounce rate warns, a 1% complaint rate suspends; the owner is told each time.
	for i := 0; i < 98; i++ {
		id := newID(t)
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_emails (id, org_id, lead_id, direction, from_addr, to_addr, body, status, provider_id)
			VALUES ($1, $2, $3, 'outgoing', 'team@mail.green-door.test', $4, 'x', 'sent', $5)`, id, orgA, other, fmt.Sprintf("p%d@example.com", i), fmt.Sprintf("bulk-%d", i)); err != nil {
			t.Fatal(err)
		}
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.email_sent (provider_id, org_id, email_id) VALUES ($1, $2, $3)`, fmt.Sprintf("bulk-%d", i), orgA, id); err != nil {
			t.Fatal(err)
		}
	}
	bounce := func(id string, to string) {
		post(map[string]any{"eventType": "Bounce", "mail": map[string]any{"messageId": id},
			"bounce": map[string]any{"bounceType": "Permanent", "bouncedRecipients": []any{map[string]any{"emailAddress": to}}}})
	}
	for i := 0; i < 3; i++ {
		bounce(fmt.Sprintf("bulk-%d", i), fmt.Sprintf("p%d@example.com", i))
	}
	step := func() map[string]any {
		_, out := e.call(alice, orgA, "GET", "/api/v1/email/standing", nil)
		return out
	}
	if s := step(); s["step"] != "ok" || s["bounces"] != float64(4) || s["sent"] != float64(100) {
		t.Fatalf("4 bounces in 100: %v", s)
	}
	bounce("bulk-3", "p3@example.com")
	if s := step(); s["step"] != "warned" {
		t.Fatalf("5 bounces in 100 should warn: %v", s)
	}
	if status, _ := send(other); status != 200 {
		t.Fatalf("a warned agency may still email: %d", status)
	}
	post(map[string]any{"notificationType": "Complaint", "mail": map[string]any{"messageId": "bulk-10"},
		"complaint": map[string]any{"complainedRecipients": []any{map[string]any{"emailAddress": "p10@example.com"}}}})
	if s := step(); s["step"] != "suspended" || s["complaints"] != float64(1) {
		t.Fatalf("a complaint in 101 should suspend: %v", s)
	}
	if code, out := send(other); code != 403 || out["error"].(map[string]any)["code"] != "email_suspended" {
		t.Fatalf("a suspended agency emailed: %d %v", code, out)
	}
	var told int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.tasks WHERE org_id = $1 AND assignee_id = $2 AND (title LIKE 'Email warning%' OR title LIKE 'Email to leads is suspended%')`,
		orgA, alice).Scan(&told); err != nil || told != 2 {
		t.Fatalf("the owner was told of each step: %d %v", told, err)
	}

	// The owner appeals; staff with their second step see the rates and clear the step, and counting starts again.
	if code, _ := e.call(bob, orgA, "POST", "/api/v1/email/standing/appeal", map[string]any{"text": "We removed the old list."}); code != 403 {
		t.Fatalf("a caller appeals: %d", code)
	}
	if code, _ := e.call(alice, orgA, "POST", "/api/v1/email/standing/appeal", map[string]any{"text": "We removed the old list."}); code != 200 {
		t.Fatalf("appeal: %d", code)
	}
	const boss = "66666666-6666-4666-8666-666666666666"
	e.rules.people_[boss] = peopleReply{UserID: boss, PlatformRole: "owner"}
	staff := func(mfa bool, method, path string, body any) (int, map[string]any) {
		b, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, e.ts.URL+path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+e.fx.Sign("k1", "EdDSA", func(m map[string]any) { m["sub"], m["name"], m["mfa"] = boss, "Boss", mfa }))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	if code, _ := staff(false, "GET", "/api/v1/platform/email", nil); code != 403 {
		t.Fatalf("staff without the second step: %d", code)
	}
	_, list := staff(true, "GET", "/api/v1/platform/email", nil)
	agencies := list["agencies"].([]any)
	if len(agencies) == 0 || agencies[0].(map[string]any)["step"] != "suspended" || agencies[0].(map[string]any)["appeal"] != "We removed the old list." {
		t.Fatalf("staff's list: %v", list)
	}
	if code, _ := staff(true, "POST", "/api/v1/platform/email/"+orgA+"/clear", map[string]any{"note": "Old list removed; rates fine since."}); code != 200 {
		t.Fatalf("clear: %d", code)
	}
	if s := step(); s["step"] != "ok" {
		t.Fatalf("after staff cleared it: %v", s)
	}
	if status, _ := send(other); status != 200 {
		t.Fatalf("email after the step was cleared: %d", status)
	}
	// Opt-outs: the unsubscribe link counts beside complaints, for the owner and staff (D269).
	provider.mu.Lock()
	last := provider.sent[len(provider.sent)-1]
	provider.mu.Unlock()
	unsub := regexp.MustCompile(`/api/v1/public/email/u/[0-9a-f.]+`).FindString(htmlOf(t, last))
	rec := httptest.NewRecorder()
	e.s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, unsub, strings.NewReader("List-Unsubscribe=One-Click")))
	if rec.Code != 200 {
		t.Fatalf("unsubscribe: %d", rec.Code)
	}
	if s := step(); s["opt_outs"] != float64(1) || s["step"] != "ok" {
		t.Fatalf("one opt-out is counted, and with too few emails raises no step: %v", s)
	}
	_, list = staff(true, "GET", "/api/v1/platform/email", nil)
	if a := list["agencies"].([]any)[0].(map[string]any); a["opt_outs"] != float64(1) || a["opt_out_rate"] == nil {
		t.Fatalf("staff see the opt-out rate: %v", a)
	}
	// A 2% opt-out rate warns, like bounces and complaints: 100 emails since staff cleared it, 2 unsubscribed. The owner is told.
	var lastToken string
	for i := 0; i < 99; i++ {
		lastToken = orgToken(orgA)
		if _, err := e.admin.Exec(ctx, `INSERT INTO crm.lead_emails (id, org_id, lead_id, direction, from_addr, to_addr, body, status, reply_token)
			VALUES ($1, $2, $3, 'outgoing', 'team@mail.green-door.test', $4, 'x', 'sent', $5)`, newID(t), orgA, other, fmt.Sprintf("q%d@example.com", i), lastToken); err != nil {
			t.Fatal(err)
		}
	}
	rec = httptest.NewRecorder()
	e.s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/public/email/u/"+lastToken, strings.NewReader("List-Unsubscribe=One-Click")))
	if s := step(); rec.Code != 200 || s["step"] != "warned" || s["opt_outs"] != float64(2) || s["sent"] != float64(100) {
		t.Fatalf("2 opt-outs in 100 should warn: %d %v", rec.Code, s)
	}
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.tasks WHERE org_id = $1 AND assignee_id = $2 AND title LIKE 'Email warning%unsubscribed (2.0%%)%'`,
		orgA, alice).Scan(&told); err != nil || told != 1 {
		t.Fatalf("the owner was told of the opt-out warning: %d %v", told, err)
	}

	// A bounce report that cannot be applied is answered 500, so SNS delivers it again.
	b, _ := json.Marshal(map[string]any{"eventType": "Bounce", "bounce": "unreadable"})
	raw, _ := json.Marshal(signer.notification(e.s.cfg.emailTopic, string(b)))
	rec = httptest.NewRecorder()
	e.s.handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/public/email/inbound", bytes.NewReader(raw)))
	if rec.Code != 500 {
		t.Fatalf("a bounce that failed was not asked again: %d", rec.Code)
	}
	var steps int
	if err := e.admin.QueryRow(ctx, `SELECT count(*) FROM crm.email_standing_steps WHERE org_id = $1`, orgA).Scan(&steps); err != nil || steps != 5 {
		t.Fatalf("each step recorded (warned, suspended, appealed, cleared, warned for opt-outs): %d %v", steps, err)
	}
}
