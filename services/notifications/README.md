# Notification service

Email, SMS, push and in-app notifications, sent when another service publishes notification.requested. Nothing else.

| | |
| --- | --- |
| Part | Platform service (server) |
| Language | Go 1.23 or newer (not compiled yet: Go was not installed when this was scaffolded) |
| Default port | 8102 |
| Owns data | Yes, its own database (`DATABASE_URL`, schema `notifications`): the mail queue only |
| Status | Email works: `POST /v1/mail` (templates `mfa_code`, `invitation` and `confirm_email`). SMS, push and in-app are not built |

## Run and test

```bash
cd services/notifications && go test ./...
cd services/notifications && PORT=8102 go run .
```

## Sending email

`POST /v1/mail` with `Authorization: Bearer <token>` and `{"template": "mfa_code" | "invitation" | "confirm_email", "to": "...", "data": {...}}`. Tokens are `NOTIFY_TOKEN_<CALLER>` (one per caller, 24+ characters each). The mail server login is `NOTIFY_SMTP_HOST/PORT/USER/PASSWORD` and the sender `NOTIFY_MAIL_FROM` (see `env/notifications.production.example`). This is the only service that holds a mail login or writes an email; each caller is limited to 60 requests a minute. 503: no mail server set; 502: the mail server did not take it.

## The mail queue

With `DATABASE_URL` set, `POST /v1/mail` and the contact form save the finished email and answer `202 {"ok": true, "queued": true}`
at once; a sender in this same container delivers it (`queue.go`). Without it, every email is sent during its request
(`queued: false`) and one the mail server does not take is lost, as before.

- **Retries.** A mail server that is down, slow or answers "try later" (4xx) is tried again after 10 s, 20 s, 40 s ... up to 10
  minutes between tries. A 5xx answer about the message itself (no such recipient, content refused) is final: the email is dropped
  and logged.
- **Too old to matter.** A sign-in code (`mfa_code`) is dropped after 10 minutes unsent, every other email after 24 hours, each
  with a log line. So the table holds only what is still on its way; an email is deleted the moment the mail server takes it.
  Sign-in codes are in the database only for that short time.
- **Two copies.** Each takes different rows (`FOR UPDATE SKIP LOCKED`) and leases them for 2 minutes, so a copy that stops
  mid-send only delays those emails. Order does not matter for email, so nothing waits on anything else. Up to 4 go out at once.
- **Woken at once.** A new email wakes the sender in the copy that took the request; retries are checked every 5 seconds.
- **The database down never stops mail.** An email that cannot be queued is sent during its request instead, and a database that
  cannot be reached at start means direct sending until the next start.
- **The database.** A database named `notifications` on any PostgreSQL the platform already runs (no container of its own); the
  service makes its schema and table (`database_setup/`). Tests: `NOTIFY_TEST_DATABASE_URL` (a login that may drop and make the
  `notifications` schema).

## The notification list (build step 14)

What a person is told inside the app, kept in the notifications database (`notices.go`, `database_setup/0003_notices.sql`).

- **Adding.** Another service posts `POST /v1/notices` with its `NOTIFY_TOKEN_<CALLER>` token (private network only): the people, a
  category (`work` with the agency's `org_id`, `personal` or `account`), a kind like `lead.assigned`, the text and a place in the app
  to open. 600 requests a minute per service, up to 1000 people each.
- **Categories (D39, D40).** People read `GET /api/v1/notifications` through the gateway, signed in, naming the workspace they are in
  with `x-callerwhale-org`. An agency's work seen from anywhere else is **other agencies**: it says only "New activity in another
  agency", with the agency's id for the switcher's badge and no details, link or count. Filter by `category`; `tab` is `unread` (default),
  `read` or `all`; 50 a page, `before` for the next. Each answer carries the unread count of every category that is on.
- **Read and Unread.** `POST /api/v1/notifications/read` with `ids`, or `all: true` (optionally one category; categories switched off are left unread);
  `POST /api/v1/notifications/unread` with `ids`.
- **Settings.** `GET`/`PUT /api/v1/notifications/settings`: any category can be switched off except account and security. A
  category switched off is left out of the list and the counts; switched back on, what came meanwhile is there.
- **One line for many (D198).** A notice of the same kind, group and agency that is still unread and was added in the last 10
  minutes is counted up instead: "40 leads were assigned to you" (`text_many` with `{n}`, `link_many`).
- **90 days (D197).** Notices older than 90 days go, read or not, swept every hour. What they pointed to is never touched.

It needs `DATABASE_URL` and `AUTH_JWKS_URL`; without either it answers `404 notifications_off`. `CORS_ORIGINS` names the app's pages.
Not here yet: some services that should add notices (CRM, messaging, auth).

## Outside the list: push, email, digest, texts and live updates (CRM-39)

`outside.go`, `webpush.go`, `database_setup/0004_outside.sql`. Each person chooses, **per channel and per category** (work,
personal, account), how a notice reaches them outside the list (D84):

| Channel | Default | What is sent |
|---|---|---|
| Browser push | on | Only the kind of notification ("Something new is waiting for you at work") and the place to open: never lead details. Encrypted for that browser alone (RFC 8291) and signed with our VAPID key pair (RFC 8292). |
| Email at once | account only | The notice's text and the bare app address, to the person's confirmed address (auth's `GET /v1/internal/people/{user}/contact`, with auth's `NOTIFY_TOKEN_<CALLER>` token). |
| Daily digest | work and personal | One email at 13:00 UTC (8 or 9 in the morning across the United States) with up to 20 unread notices since the last one; none when nothing is unread, never two within 20 hours. |
| Texts | off | A short generic text and the bare app address, from Caller Whale's own Telnyx number, to a number the person confirmed with a 6-digit code (10 minutes, 5 tries, 5 codes a day; only its hash is kept). |

- **Settings.** `GET`/`PUT /api/v1/notifications/channels`. Every channel can be switched off, so a person can choose nothing outside
  the app. A category switched off in the list's settings reaches nobody anywhere. The answer says which channels are set up
  (`available`), the push public key, how many browsers and the number (last four digits only).
- **Browsers.** `POST`/`DELETE /api/v1/notifications/push` with the browser's subscription. Only a browser push service's address
  (Google, Mozilla, Apple, Microsoft) is taken, so a subscription can never make this service call an address of its own; at most
  10 browsers a person, and one the push service says is gone (404/410) is forgotten.
- **Phone.** `POST /api/v1/notifications/phone {phone}`, `POST /api/v1/notifications/phone/confirm {code}`, `DELETE …/phone`.
- **Sending.** A new notice (not one counted up into an earlier line) is queued once per channel that is on (`deliveries`). The
  sender in this container sends it at once, retries what failed (30 s doubling, up to 10 minutes) for up to 6 tries or a day, and
  skips a notice already read in the app. Two copies may run: rows are leased with SKIP LOCKED.
- **Live updates.** Every new or counted-up notice writes a prompt to `notifications.outbox` (`{"type":"notice","category"}` on the
  person's `chat:user#<id>` channel, 4 partitions by person). The live server reads it like the messaging outbox (consumer
  `notifications` in `services/live/config.json`) with the login `notifications_live`, which this service makes from
  `NOTIFY_LIVE_DB_PASSWORD` (read and delete outbox rows only). If the database login cannot make roles, make it by hand:
  `CREATE ROLE notifications_live LOGIN PASSWORD '…'; GRANT USAGE ON SCHEMA notifications TO notifications_live; GRANT SELECT, DELETE ON notifications.outbox TO notifications_live;`.
  Prompts nobody read within an hour are removed.
- **Settings in Coolify.** `VAPID_PUBLIC_KEY` and `VAPID_PRIVATE_KEY` (make them once with `node tools/vapid-keys.mjs`; a new pair
  drops every browser), `VAPID_SUBJECT`, `NOTIFY_TELNYX_API_KEY` and `NOTIFY_SMS_FROM`, `APP_URL` (bare), `NOTIFY_LIVE_DB_PASSWORD`.
  A channel without its settings is off, and the app is told so.

## What it must do

- Answer `GET /healthz` with `{"ok":true,"service":"notifications"}` and `GET /version`.
- Read its port from `PORT` and everything else from environment variables (no files with secrets).
- Keep its API in `openapi.yaml` and change that file in the same pull request as the code.
- Talk to other services only through the gateway or the event bus (`contracts/events.md`), never to their databases.
- Verify the signed-in person from the token's public keys (`/.well-known/jwks.json` of the auth service), never by calling auth on every request.

## Data

This service owns its own PostgreSQL schema and its own database login. Database setup and updates live in `database_setup/` and only this service applies them. No other service may read or write these tables.
