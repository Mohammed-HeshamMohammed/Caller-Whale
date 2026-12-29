# messaging

Conversations between the people of a workspace: direct chats and groups, with replies, mentions, reactions, polls, edits, deletes
and unread counts. Later it also holds text threads with leads; the `sms` service will only carry them.

**Status (2026-11-14):** the service, its tables and its tests are written and pass against a local PostgreSQL. It has not been run in
a container, against the real authorization service, or against a real Centrifugo. The CRM's Inbox reads and writes its direct
chats, groups and client conversations (`apps/crm/src/remote/messaging.ts`).

## How it works

- **Who:** sign-in tokens from the auth service are checked locally (`token.go`, copied by `packages/go/authverify`). The
  authorization service says whether the person is in the workspace and may use conversations (the `message` capability; clients
  who only see shared records may not).
- **Storage:** PostgreSQL, schema `messaging`, row security on every table. A request sees only its workspace, and only the
  conversations the person is in, whatever a query forgets to say.
- **Which login:** row security does not apply to a superuser, and a database made by Coolify hands out one. So when the login is a
  superuser, the service makes a restricted role of its own (`messaging_app`: no login, no superuser, no bypass) at every start and
  runs each request as it. An ordinary login is used as it is. A login that bypasses row security without being a superuser makes the
  service refuse to start.
- **Order:** every message takes the next number in its conversation. Apps ask for "everything after number N" to catch up, so
  order never depends on clocks and a gap is visible.
- **Sending twice:** the app makes a message's id before sending. The same id again answers with the message as first saved.
- **Unread:** one number per person per conversation (the last message number they have read).
- **Live updates:** each change writes a row to `outbox` in the same transaction. The live server (Centrifugo) reads that table
  itself with its PostgreSQL consumer (`services/live/config.json`) and hands each row to the apps' sockets. Each person listens on
  one channel of their own, `chat:user#<their id>`. A live update is only a prompt; the database is the truth.

## Live updates: how the outbox is read

- **Order without one sender.** Each row goes in one of 4 partitions, chosen from its conversation id (`outboxPartitions` in
  `live.go`, which must equal `num_partitions` in the live server's config; a test checks). Centrifugo takes one partition at a time
  under an advisory lock, oldest row first, and deletes what it delivered in the same transaction. So updates about one conversation
  never overtake each other, whatever number of live servers run, and different conversations go out side by side.
- **Woken at once.** A trigger signals `messaging_outbox` with the row's partition when it commits; Centrifugo also checks every 2 s.
- **Sent twice, delivered once.** Every row carries `idempotency_key: outbox-<id>`.
- **Errors.** Centrifugo retries what can pass later (internal error, too many requests) with a backoff of up to 5 s, and logs and
  drops what never can, so one bad row cannot stop the rest.
- **Nobody reading.** An update older than an hour is worth nothing (apps catch up from the database when they reconnect), so the
  service clears those every ten minutes and logs a warning when it does: the live server is not reading.
- **Its own login.** Centrifugo reads as `messaging_live`, which may read and delete outbox rows and nothing else. With a superuser
  `DATABASE_URL` and `LIVE_DB_PASSWORD` set, the service makes it (and sets its password) at every start. With an ordinary login,
  make it by hand:

  ```sql
  CREATE ROLE messaging_live LOGIN PASSWORD '<LIVE_DB_PASSWORD>' NOSUPERUSER NOBYPASSRLS;
  GRANT USAGE ON SCHEMA messaging TO messaging_live;
  GRANT SELECT, DELETE ON messaging.outbox TO messaging_live;
  ```

- **The switch-over.** Before this, the service sent the outbox to Centrifugo's API itself. While `LIVE_API_URL` is set it still
  does, so live updates keep flowing until the live server reads the outbox; both may send a row for a while and Centrifugo
  delivers it once (same key). Then remove `LIVE_API_URL` and `LIVE_API_KEY`, and that code (`legacySender` in `live.go`).

## API

All under `/api/v1/messaging`, with `Authorization: Bearer <sign-in token>` and, except `/live`, `x-callerwhale-org: <workspace id>`.

| Request | Does |
| --- | --- |
| `GET /live` | Where to open the socket, the person's channel and a ten-minute token for it |
| `GET /conversations` | The person's conversations, newest first, each with its members, unread count and last message. Includes their team chats (`kind: "team"`, `team_id`), the agency's announcements channel (`kind: "announcements"`) and client conversations (`kind: "client"`, `client_id`) |
| `POST /conversations` `{kind: "direct" \| "group", title, member_ids}` | Starts one. A direct chat that exists is answered, not duplicated |
| `GET /conversations/{id}` | One conversation |
| `PATCH /conversations/{id}` `{title, archived, muted}` | Renames a group (its owner), or changes the person's own settings. A team chat takes its team's name |
| `POST /conversations/{id}/members` `{add, remove}` | The owner adds or removes people (someone already in it is not added again: no "added" line about them); anyone may remove themselves. Not for team chats or announcements, which follow the teams and the agency. In a client conversation the owner and admins add or remove managers and agents |
| `POST /conversations/{id}/read` `{seq}` | Marks read up to a message number |
| `GET /conversations/{id}/messages?after=&before=&limit=` | Messages, oldest first: after a number, before one, or the newest |
| `POST /conversations/{id}/messages` `{id, body, reply_to, mentions, mention_groups, important, poll}` | Sends a message or a poll. `mention_groups`: `everyone`, `managers`, `team` (in a team chat) or `team:<id>`, turned into the people in the conversation they reach (`mentions`). `important` only in announcements |
| `GET /messages/search?q=` | Words in messages of the person's own conversations in this workspace, newest first, up to 50 |
| `PATCH /messages/{id}` `{body}`, `DELETE /messages/{id}` | Edits the person's own message for 15 minutes after sending (then `409 edit_window`), or deletes it at any time |
| `PUT` / `DELETE /messages/{id}/reactions/{emoji}` | Adds or takes back a reaction |
| `POST /messages/{id}/vote` `{option}` | Votes in a poll; again moves the vote, `null` takes it back |

**Team chats and announcements (build step 16).** Each team has one chat that follows the team in authz: its leads, deputy leads
and the people placed in it join and leave as authz changes them (a newcomer has only what comes after unread), and it takes the
team's name. Nobody leaves it while they are in the team; they can mute it. The agency has one announcements channel with every
member except clients. Only the owner, admins and team leads post there (everyone reacts) and they can mark a post `important`,
which is meant to reach people through mute and quiet hours once notifications carry it (step 14). `@everyone` in announcements
and in conversations of more than 30 people is for the owner, admins and team leads only. On each request the service reads
authz's roster (kept as long as a grant) and writes only when it changed since it last did, or a minute passed.

**Client conversations (CRM-06, D137).** Each client someone is signed in for has one conversation with the agency (`kind: "client"`,
`client_id`, titled "Client": the CRM shows the agency the client's name, and the client the agency's). It always holds the owner, admins and the client's own people
(client-role members linked to that client in authz); the owner and admins add the managers and agents they choose, who may leave or
be taken out. A client's people use only this conversation: they see no other, start none, and lose it when they are unlinked from
the client. It is opened and kept in step by the agency's own requests, so it appears once someone in the agency has used
conversations after the client's first person joined.

**Names in a client conversation (D448).** The CRM's directory shows a client's people nobody, so they could not tell who writes to
them. While an agency has a client signed in, this service keeps the name in each person's sign-in token (`names`, migration 0008,
looked at once a minute), and a client conversation carries `names`: user id to name, for everyone who is or was in it. Row
security gives a client's person no other name, and not who happened to open the conversation. Whoever leaves the agency loses
theirs. Someone who has not opened the CRM since has none yet: the apps then say "Someone at" the agency.

Live updates carry `type` (`conversation`, `message`, `message_changed`, `read`), `org_id`, `conversation_id` and, for messages, the message.

**Roster sync (build step 6).** Someone who leaves the agency, or becomes only a client, leaves every one of its conversations at
the next request in that workspace: team chats, announcements, direct chats and groups, all but a client's person's own client
conversation (a group they owned passes to its
longest-standing member). Their access already ends sooner, when authz stops granting it. If they come back and open the direct chat
with the same person, it is the same chat with its history; groups do not take them back by themselves.

## Personal chats (build step 6)

Chats that belong to the people in them, not to an agency (D6, D10). They live in **a database of their own**
(`PERSONAL_DATABASE_URL`, schema `personal`), which has no agency, lead, outside number or text transport at all, and share no table
with agency chats. Row security there shows a conversation, its members and what is said in it only to the people in it now (who is
in it is kept in `conversations.member_ids`, which the policies read).

The requests are the agency chats' own, under `/api/v1/messaging/personal`: `GET`/`POST /conversations`, `GET`/`PATCH
/conversations/{id}`, `POST /conversations/{id}/members`, `/read`, `GET`/`POST /conversations/{id}/messages`, `GET /messages/search`,
`PATCH`/`DELETE /messages/{id}`, reactions and votes. They take no workspace: an `x-callerwhale-org` header is ignored, and the route
alone decides the database. They need a confirmed email address. Differences from agency chats:

- A personal chat or group starts at once with people one shares an agency with. Anyone else gets a message request first (step 7
  below). Without `AUTH_URL`/`AUTH_TOKEN` only the first kind works and strangers answer `403 request_needed`.
- A personal group holds up to 50 people (D60). Its owner names admins (`PUT /personal/conversations/{id}/members/{user}/role`
  `{role: admin | member}`); the owner and admins add and remove people, an admin never the owner, and anyone leaves (D73). An owner
  who leaves hands the group to the admin who joined first, or else to whoever joined first. Only a message's sender can edit or
  delete it, which the database checks too (`personal_migrations/0004`).
- A message has words, a reply, mentions or a poll, and nothing else: a lead card, a lead's location or any other field is refused
  (D36). No group mentions, announcements or important posts.
- Leaving an agency does not touch one's personal chats (D42).
- Conversations say `space: "personal"`, and so do their live updates, which carry no `org_id`. They wait in the personal database's
  own outbox, read by the live server's `personal` consumer as `personal_live` (made like `messaging_live`, with
  `PERSONAL_LIVE_DB_PASSWORD`).

### Requests, blocks, reports and limits (build step 7)

- **Requests (D11, D73, D190-D192).** Starting a chat with someone one shares no agency with, or adding them to a group, sends them a
  request. Their "who can message me" setting (`message_me` in auth: requests, agencies or nobody, D30) is read from auth's
  `GET /v1/internal/people/{user}/reach`. While waiting, the asker can send one first text message, which the other person reads as
  plain text in `GET /personal/requests` before accepting (`POST /personal/requests/{id}/accept` or `/decline`). A declined request
  looks to the asker exactly like one still waiting, and every request goes after 30 days. A direct request turned down cannot be
  sent again for 60 days.
- **Blocks (D31-D35).** `GET /personal/blocks`, `PUT`/`DELETE /personal/blocks/{user}`. A block closes every route between two
  people: a direct message, a request, being added to a group together. In a group both are in, each one's messages come to the other
  as `hidden: true`. The person blocked is told only that they cannot message (`403 blocked`). The answer says whether the two share
  an agency, whose work chats continue (D33).
- **Reports (D12, D61, D193, D195, D196).** `POST /personal/reports` with a `message_id` (a copy of the message and three on each
  side is kept) or a `request_id` (the first message; the request is turned down). `GET /personal/reports` shows one's own reports
  once reviewed. Copies are emptied after 90 days.
- **Staff review.** `GET /api/v1/messaging/staff/personal/reports` (threats first, with due times), `GET .../reports/{id}`,
  `POST .../people/{user}/decision` (warn, limit 1-365 days, suspend, dismiss; D50) and `POST .../appeals/{id}`. Only the platform
  owner and cofounder (authz `platform_role`), signed in with their second step; every look is recorded. A person appeals once
  (`GET /personal/standing`, `POST /personal/standing/{id}/appeal`), and a different reviewer decides it (D89). The database lets
  the person change only the appeal on their own standing; the rest is staff's (`personal_migrations/0003`).
- **Limits (D60, D88).** 20 new people a day (5 once many turn one down), 5 requests waiting, 30 messages a minute, groups of 50.
  Many declines and reports bring an automatic limit, which goes to the staff queue as an `automatic` report.

- **For the sign-in service** (its `AUTH_TOKEN` secret, private network only). `GET /internal/v1/personal/blocks/{user}`: everyone
  the person blocked or was blocked by, which people search leaves out (D34). `POST /internal/v1/personal/overdue-reports`: the open
  reports past their day not yet reminded about, marked as reminded; the sign-in service emails the owner and cofounder once (D196).

A report's "suspend" covers personal chats only. When the whole account should go, staff disable it on the person's page in the
staff dashboard, and the sign-in service tells each agency owner (D50). Not here yet: the screens (step 8).

Without `PERSONAL_DATABASE_URL` every personal request answers `404 personal_off`. Personal chats go live only once the lawyer's text
for them is ready (step 9) and the server's memory has been checked for a second database (D105).

## Settings

| Variable | Meaning |
| --- | --- |
| `PORT` | Default 8108 |
| `DATABASE_URL` | PostgreSQL. A superuser login works (requests run as `messaging_app`); one that bypasses row security without being a superuser is refused |
| `AUTH_JWKS_URL` | The auth service's public keys |
| `AUTHZ_URL`, `AUTHZ_TOKEN` | The authorization service and this service's token there (`messaging=...` in its `AUTHZ_TOKEN_<CALLER>`) |
| `CORS_ORIGINS` | Pages that may call from a browser |
| `LIVE_TOKEN_SECRET` | Centrifugo's client token secret; connection tokens are signed with it. Without it apps are told live updates are off |
| `PERSONAL_DATABASE_URL` | The personal chats database: a database of its own, never `DATABASE_URL`. Empty: personal chats are off |
| `AUTH_URL`, `AUTH_TOKEN` | The auth service (`http://auth:8101`) and the shared secret it knows as `AUTH_MESSAGING_TOKEN`, 32+ characters, set together. Unset: personal chats only with people one shares an agency with |
| `PERSONAL_LIVE_DB_PASSWORD` | The password of `personal_live`, the login the live server reads the personal outbox with (like `LIVE_DB_PASSWORD`) |
| `LIVE_DB_PASSWORD` | The password of `messaging_live`, the login the live server reads the outbox with (also in its `CENTRIFUGO_CONSUMERS_MESSAGING_POSTGRESQL_DSN`). 32+ characters, no quotes |
| `LIVE_API_URL`, `LIVE_API_KEY` | The switch-over only: Centrifugo's server API and its key. Set, the service also sends the outbox itself. Remove once the live server reads it |
| `LIVE_PUBLIC_URL` | Where apps open the socket |

## Tests

```bash
go test ./...
```

`TestARealLiveServerDeliversTheOutbox` runs against a real Centrifugo (CI starts the pinned version with `services/live/config.json`)
and needs `LIVE_E2E_URL`, `LIVE_E2E_ADMIN_URL` and `LIVE_E2E_SECRET`. The database tests need `MESSAGING_TEST_ADMIN_URL` (a superuser, to reset the schema) and `MESSAGING_TEST_DATABASE_URL` (an
ordinary login) and are skipped without them. The personal chats tests also need `PERSONAL_TEST_ADMIN_URL` and
`PERSONAL_TEST_DATABASE_URL`, the same two logins on a second database. GitHub runs them in `.github/workflows/ci.yml`.

## Not done yet

- Attachments, and notifications when the app is closed (an important announcement breaking through quiet hours comes with them, step 14).
- The CRM's own screens for team chats, announcements (who may post, important ones), group mentions and search. Until then both show in the Inbox as groups with their own name.
- Text threads with leads (`kind = 'lead'`, team notes): the columns exist, the requests do not. Texts with leads stay in the phone service (`services/telnyx`), and the CRM's Inbox shows both (D446).
- The Centrifugo settings in `services/live/config.json` (the live server's own folder) and `deploy/compose.yml` are written from its documentation; the container has not been built or run locally (no Docker on the build machine).
