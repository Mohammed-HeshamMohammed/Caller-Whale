# Telnyx calls and texts (was dialer-sms)

**Being split (2026-11-22, D389):** this folder (package `telnyx`) becomes six containers, named for what they do and the carrier they use: `telnyx-phone-api` (8113), `telnyx-phone-webhooks` (8122), `telnyx-phone-jobs` (8123) for calls and `telnyx-sms-api` (8124), `telnyx-sms-webhooks` (8125), `telnyx-sms-jobs` (8126) for texts. Until the new Coolify apps run, `cmd/dialer-sms` runs every part in one program, as deployed (image `cw-dialer-sms`, network name `dialer-sms`, which is also its caller name in authz's and billing's token lists).

Feature 3: calling and texting leads through **Telnyx** (Voice API / Call Control, SIP for browser calling, Messaging API), the carrier's webhooks, and logging every finished call in the CRM. Without a real Telnyx key it talks to a **built-in Telnyx simulator** instead, so the CRM's calling and texting rules can be tried end to end before any minute is bought.

| | |
| --- | --- |
| Part | Feature service (server) |
| Language | Go |
| Default port | 8113 |
| Owns data | Yes, its own PostgreSQL schema (`dialer_sms`) |
| Status | Built and tested against the simulator (2026-11-15). Deployed on the simulator. Never run against real Telnyx yet |

## The six containers

`roles.go` decides what each runs; `cmd/<name>` starts it; each has its own image (`cw-<name>`), Dockerfile (`Dockerfile.<part>`),
port, settings (`env/<name>.production.example`, the same on all six except `PORT`) and health (`/healthz`, `/version`, `/status`).

| Container | Port | Answers | Timed work |
| --- | --- | --- | --- |
| `telnyx-phone-api` | 8113 | `/api/v1/calls`, `numbers`, `budgets`, `recording`, `voicemail-drops`, `status`, `leads/{id}/signals`; `/telnyx-sim` in simulate mode | none |
| `telnyx-phone-webhooks` | 8122 | `/webhooks/telnyx` (Telnyx sends `call.*` here) | none |
| `telnyx-phone-jobs` | 8123 | health only | settling calls (2 s), callbacks, people whose CRM has gone (Off, D451) and old captions (1 min), erasures (10 min), calls and texts for workspace downloads (1 min, CRM-37) |
| `telnyx-sms-api` | 8124 | `/api/v1/sms...`, `/api/v1/carrier...`; `/telnyx-sim` in simulate mode | none |
| `telnyx-sms-webhooks` | 8125 | `/webhooks/telnyx` (the messaging profile sends `message.*` and `10dlc.*` here) | none |
| `telnyx-sms-jobs` | 8126 | health only | scheduled texts (30 s), unanswered texts (1 min), 10DLC and standing (10 min) |

- **Why calls and texts apart:** Telnyx sends a call's webhooks to the call's webhook URL and texts' to the messaging profile's, and
  wants each answered within about two seconds. A texting burst, a bulk send or a slow CRM never delays a call's reaction (answer,
  machine hang-up, the voicemail at the beep).
- **Many people at once:** each person has one call at a time (a second tab is refused, `oneCallAtATime`); an agency has as many as staff allow. At most four finished calls are saved to the CRM at a time (`settling`), so a slow CRM never uses up the 16 database connections and stops calling. `TestThirtyPeopleCallAtOnce` plays thirty.
- **Two copies of anything are safe:** settling and scheduled texts lock their rows (`SKIP LOCKED`); every other timed pass takes an
  advisory lock for its length (`onlyOne`), so one copy does it and the other skips the round. Webhooks are stored once by event id.
- **A webhook at the wrong address is not lost:** either webhooks container takes any Telnyx event with the same checks and code.
- **Live mode addresses:** `TELNYX_WEBHOOK_URL` (sent with each call) is `telnyx-phone-webhooks`' public address; the messaging
  profile's webhook in the Telnyx portal is `telnyx-sms-webhooks`' public address. Both reach them through the gateway (one host each).
- **Simulate mode:** `telnyx-phone-api` and `telnyx-sms-api` each host their side's simulator and send its webhooks to their
  webhooks container (`SIM_WEBHOOK_URL` overrides). The others call that simulator (`TELNYX_API_URL` overrides) and check its
  signatures. So all six need the same `TELNYX_SIM_PRIVATE_KEY` and `TELNYX_API_KEY`.
- **The switch:** the deployed app (`cmd/dialer-sms`, alias `dialer-sms`) keeps working until the six apps are healthy; then it is
  stopped and `telnyx-phone-api` also takes the alias `dialer-sms`. Nothing else calls this service by name today (it has no domain
  yet). Its caller name in authz's and billing's token lists stays `dialer-sms`.

## How it works

```
CRM (browser) --POST /api/v1/calls--> dialer-sms --POST /v2/calls--> Telnyx (or the simulator)
                                          ^                              |
                                          +---- signed webhooks ---------+
                                          |
                                          +--> crm-core /internal/v1/dialer/calls  (call.record, as the person who called)
```

1. **Dial.** The dialer asks crm-core whether the person may call the lead (role, assignment, do-not-call) and dials **the CRM's number for the lead**, never one a browser sent. It asks Telnyx for answering machine detection (standard, premium or none, or none of Telnyx's when our own detection is used, own_detection.go, as Caller Whale's owner picked for every agency in the management dashboard, owner_choices.go; `TELNYX_AMD` while nothing is picked) and puts its own call id in `client_state`.
2. **Webhooks.** Each is checked (Ed25519 signature over `timestamp|body`, at most 5 minutes old) and stored once by its event id: a repeat changes nothing. Facts keep their first or strongest value, so the order they come in does not matter.
3. **Acting on them.** Answered: connect the caller's browser phone at once, and start recording, captions and detection if asked; they listen beside the call and never hold it up. Machine: hang up (the caller may hear its first seconds), or wait for the beep and play the voicemail drop, then hang up. Inbound call to a workspace number: answer, ring one person's browser phone and then one more's, and take a voicemail when neither picks up (`incoming.go`). Transfer: Telnyx moves the lead to the closer.
4. **Settling.** A few seconds after the hangup (`SETTLE_SECONDS`, for late webhooks) the outcome is decided from all the facts (`outcome.go`). A call a person answered waits for the caller's wrap-up (`POST /api/v1/calls/{id}/disposition`) for up to `WRAPUP_SECONDS`, then counts as Reached (or Dead call if it dropped). After a call is logged, `auto` or the outcome it has answers the call as it is, "Do not call" still blocks the number, and any other outcome is a 409.
5. **Logging.** The call goes to crm-core as the same `call.record` operation a device sends, with the call id as the operation id, so it is logged once however often it is sent. crm-core does the rest exactly as for a call logged by hand: stage, verdict, do-not-call, callback task, appointment task on a transfer, the audit trail, live updates, and the Team page's numbers. The carrier's facts (durations, billed minutes, hangup cause, SIP code, machine detection, recording) are kept in the call's `details`.

| What the carrier says | CRM outcome |
| --- | --- |
| A person answered | What the caller chose (Reached, Not interested, Callback, Do not call, ...); Reached after the wrap-up time |
| A person answered, then the call dropped | What the caller chose, or Dead call |
| Answering machine (with or without a voicemail drop) | Voicemail |
| Rang out / no answer / caller hung up first | No answer |
| Busy (486), rejected (603) | Not available |
| Not in service (404, 410, 484, 604) | Disconnected |
| Carrier failure (5xx) | Dead call |
| Transferred and the closer answered | Transfer |
| Inbound call, a person of ours answered | Reached, on the lead with that number |
| Inbound call, nobody answered | Missed call, on the lead with that number: a callback for its agent, and a notice |
| Any call with a number that is not a lead's | Not logged on a lead; the CRM's Calls page lists it (`GET /api/v1/calls/typed`) |

**Texting** needs consent for the agency, the lead's client and the number (build step 25): the lead texted first, consent was recorded (`POST /api/v1/sms/consent {lead_id, source: form|call, call_id}`), or the agency confirmed it for the lead's list in the CRM. After 6 months without contact it is confirmed again on a call. A reply that is only an opt-out blocks at once: "stop texting me" texts, "stop calling me" calls, "STOP" or "leave me alone" both; texts here, and the agency's block list in the CRM for calls (START lifts what a reply made). A reply that mentions "stop" in a sentence is marked `opt_out_question: waiting`, and nothing is sent until the thread's sender answers `POST /api/v1/sms/{id}/opt-out {opt_out}`. A number the CRM blocks for texts is never texted. The carrier sends the STOP confirmation on registered numbers. Delivery reports move a text forward (queued, sent, delivered or failed), never back. `POST /api/v1/sms` takes the page's own `id` for a text (a UUID): the same text sent again with it, as after an answer that never arrived, answers the first one and nothing goes out twice; the id with other words is `409 text_id_used`.

**The CRM's Inbox (D446, `inbox.go`).** `GET /api/v1/sms/threads` lists the text conversations of the leads the asker sees, newest first (up to 100; `more` says there are others): lead, masked phone for a caller (the CRM answers who sees what, `POST /internal/v1/dialer/leads-seen`), latest text, who answers, `unread` and `archived`. With `?since=<at of the last answer>` only what changed. `POST /api/v1/sms/threads/{lead}/read`, `/archive`, `/unarchive` are the asker's own; a new text from the lead brings an archived one back. `GET /api/v1/sms/threads/{lead}` also answers `texting {allowed, code, message, opens_at}`: the checks of `POST /api/v1/sms`, asked before anyone writes, and the send refuses with the same codes: `forbidden`, `carrier_check`, `texting_suspended`, `texting_limited`, `not_holder`, `blocked`, `texts_wait`, `waiting_approval`, `no_phone`, `country_off`, `opted_out`, `opt_out_waiting`, `no_consent`, `consent_stale`, `no_number`, `outside_hours` (with when the hours open, for `send_at`), `text_content`.

**Numbers that are no lead (D447, `strangers.go`).** A text from a number no lead of the agency has is listed with the others: `lead_id` empty, `stranger_id` instead. Whoever answers unknown people on the number it was sent to sees it (`numbers.user_id`), and so do the person that number is assigned to, the leads of their team, the owner and admins; it counts as unread only for the first two. `GET /api/v1/sms/threads/{stranger_id}` reads it, with `may_add` and `may_link`, and `read`, `archive` and `unarchive` work as for a lead. There is no reply yet (`not_a_lead`): consent, hours and who answers are all kept by lead. `POST /api/v1/sms/threads/{stranger_id}/add-lead {name}` makes a lead of it (source "Texted us"), `/link-lead {lead_id}` gives a lead there is this number, both through the CRM as the person and by its rules; whoever sees numbers masked cannot change one. Both answer `{lead_id}`, and from then on the texts are that lead's. A number that became a lead another way (added by hand, imported) is linked when the list or that lead's conversation is next read, and `linked` in the list says which became which. STOP and START work as for a lead, and an unclear one is answered by whoever sees it. Not listed: texts from short codes. Not told to a team lead when nobody answers (D21), until it is a lead.

**Lead threads (build step 10).** A lead's texts are one thread with one sender: the lead's agent, unless someone above took it over (the owner or an admin, a lead of the lead's team, its deputy, by rank). `GET /api/v1/sms/threads/{lead}` is the texts, internal notes and control (who sends, who may take over, hand back or ask back); `POST /api/v1/sms/threads/{lead}/takeover`, `/handback`, `/ask-back`, `/notes {body}`. A text from the lead not answered within the agency's wait (`PUT /api/v1/sms/settings {wait_minutes}`, 15 by default) tells the team's leads and deputies (the owner when the team has none); one waiting on whoever took it over goes back to the agent and both are told. What people were told: `GET /api/v1/sms/alerts`, `POST /api/v1/sms/alerts/{id}/seen`. The CRM says who works the lead and the asker's rank in its `/internal/v1/dialer/lead` answer. Working hours (`PUT /api/v1/sms/hours {team_id, time_zone, days}`, the agency's or a team's) stop the wait outside them. Templates: `POST /api/v1/sms/templates {name, body, team_id}` (owner, admins, team leads), `GET /api/v1/sms/templates?lead_id=` filled in with `{first_name}`, `{last_name}`, `{name}`. `POST /api/v1/sms` with `send_at` schedules a text (sent 8:00-21:00 in the agency's time zone, cancelled if the number is blocked meanwhile). `POST /api/v1/sms/bulk {lead_ids, text}` (owner, admins, team leads) schedules one text per lead now, and lists those that cannot be texted.

**Team numbers, hours and status (build step 21).** Caller Whale's staff buy numbers, give them to everyone in an agency, a team or one person, and take them back (D436, `staff_numbers.go`: `/internal/v1/numbers`, through crm-core). The agency's owner and admins say who uses each of theirs and the owner holds one; staff lock one, which the agency cannot lift (D439, `agency_numbers.go`), and see what a number did in 30 days and its calls, the other side as its last four digits (`GET /internal/v1/numbers/{phone}/calls`, `number_calls.go`). Both search by area code, city, state and digits in any mix (D445, `number_search.go`); when Telnyx has no exact match it is asked again for what comes close, and the answer says so. The owner also takes the numbers its plan comes with (D440, `number_purchases.go`): held for 30 minutes, bought under our own id, and finished by telnyx-phone-jobs when Telnyx does not answer at once. A number given back leaves at its time, one crm-core says nobody covers any more is on payment hold (never one staff gave), and a number that left an agency rests 90 days before another gets it (D442, `numbers_over_time.go`). A number moves to another agency without that rest, by a code its owner makes and the other owner types in, or by staff (D444, `number_moves.go`); one on a texting campaign waits until the carriers have taken it off, and a STOP to it later also blocks the lead for an agency that texted them from it before. Nothing goes out from a number on hold, locked or on payment hold, and what comes in still arrives. A lead is called and texted from the number it last spoke with, else its team's, else (local presence, on unless `PUT /api/v1/sms/settings {local_presence: false}`) the agency's number with the lead's area code, else one in the lead's time zone, else the default. Calls to new leads are spread: among equals the number that called least in 24 hours goes first, and one past its daily limit (100 unless staff change it), answered by fewer than 15% over 7 days, or resting, waits behind the others. No call is refused for it. Calls and texts go out only between 8:00 and 21:00 where the lead lives (`lead_zones.go`; in the agency's zone when the number does not say), or the shorter hours set with `PUT /api/v1/sms/settings {contact_from, contact_until}`; `GET /api/v1/calls/settings` (owner, admins) reads those hours, recording, how long recordings are kept, the text wait and local presence in one answer; `SIM_ANY_HOURS=true` lifts this in simulate mode only. `PUT /api/v1/status {status}` (available, break, meeting, off; Meeting, D406, rings nobody, like Break) and `GET /api/v1/status`; on a call is worked out from the calls. Only time somebody works is counted (D451, `status_work.go`): `{status: break, idle_seconds}` is the CRM's own Break, from when the person stopped, and `POST /api/v1/status/seen {idle_seconds}`, every minute, says that it is open; after 30 silent minutes telnyx-phone-jobs sends the person Off, from their last activity. An incoming call rings the lead's agent for 12 seconds, then for 20 the next one who can take it (the team's other agents, its leads and deputies, the number's owner), each only when available with a calling login; when only one person can take it, as in a Solo workspace, it rings them for 30. Else the caller leaves a voicemail. `GET /api/v1/calls/ringing` tells the person it rings who calls. Its minutes count from when we answer, voicemail included.

**Live calls, recording and voicemail messages (build step 21, part B).** `POST /api/v1/calls/{id}/join {mode: listen|whisper|takeover}` (a lead or deputy of the call's team, an admin or the owner, from their calling login) dials them in with the carrier's supervisor role (monitor, whisper, barge); `GET /api/v1/calls/{id}/joins` shows the agent who joined and the recording's pauses. `PUT /api/v1/recording {team_id, on}` (owner, admins) records every call of the agency or a team, after a spoken notice; `POST /api/v1/calls/{id}/recording {pause}` pauses and resumes it, and `GET` answers with a link that plays it (`recordings.go`): Telnyx's links last minutes, so a fresh one is asked for each time, for whoever made or took the call, the lead's agent, its team's leads and deputies, admins and the owner (D118). `POST /api/v1/voicemail-drops {name, audio_url, team_id}` and `GET ?lead_id=`; a call takes `voicemail_drop_id`. A callback due while its agent is not available tells the team's leads and deputies once, after the agency's wait (`/api/v1/sms/alerts`, kind `callback`).

**Budgets (build step 22).** With `BILLING_URL` and `BILLING_TOKEN`, a call or a text is checked against the budgets of the lead's team and the person (and the plan's minutes) before it goes, and charged after it (a call's talk time, rounded up to the minute, once). `PUT /api/v1/budgets {scope: team|person|client, subject_id, kind: minutes|texts, monthly}`: the owner and admins, or a team's lead for their people. `GET /api/v1/budgets` (owner, admins, leads); `POST /api/v1/budgets/raise {scope, subject_id, kind, note}` when one is used up.

**Overview card (CRM-12).** `GET /api/v1/overview/card` (owner, admins) is the dialer's card on the owner's overview: budgets past 80% of the month, and the plan's own call minutes or skip tracing credits past 80% of the period with `scope` `agency` (`budgets_low`; `budgets_unavailable` when billing does not answer), and each number's outgoing calls and answer rate over 7 days (`health`: `watch` when 50 or more calls and under 15% answered, `quiet` under 50 calls, else `good`). Starting lines, to tune with real traffic.

## Trying it with the simulator

The simulator plays these scenarios. Pick one per call with `"scenario"` in `POST /api/v1/calls` (simulate mode only), or call a number ending in its digits:

| Scenario | Digits | Expected outcome |
| --- | --- | --- |
| human_answered | 0001 | Reached (45 s talk, recorded) |
| voicemail | 0002 | Voicemail (the dialer hangs up on the machine) |
| voicemail_drop | 0012 | Voicemail (message played after the beep) |
| no_answer | 0003 | No answer |
| busy | 0004 | Not available |
| disconnected | 0005 | Disconnected |
| carrier_failure | 0006 | Dead call |
| rejected | 0007 | Not available |
| caller_hangup | 0008 | No answer (the caller hangs up first) |
| dropped | 0009 | Dead call |
| transfer | 0010 | Transfer |
| callback | 0011 | Callback (with its task) |
| do_not_call | 0013 | Do not call (the lead can no longer be called) |
| inbound_call, sms_inbound_reply, sms_delivered, sms_failed, sms_stop | | Missed call (nobody takes it); received; delivered; failed; refused |

**Run them all** against a running dialer, as a person of the workspace (the token is the CRM's sign-in token from the browser):

```bash
go run . scenarios -dialer http://localhost:8113 -token "$TOKEN" -org <workspace id> -lead <lead id> -phone "<the lead's number>" -sim-key "$TELNYX_API_KEY"
go run . scenarios -list
```

It prints PASS or FAIL per scenario; then open the lead in the CRM to see the calls, its stage and flags, and the Team page for the numbers. `do_not_call` runs last because it blocks the lead. Set `SIM_SPEED=10` on the dialer to make the run ten times faster. Before the inbound and text scenarios, give the workspace a number: `PUT /api/v1/numbers/+15125550100 {"user_id": "<who takes it>"}`.

The simulator's own controls (Bearer `TELNYX_API_KEY`), under `/telnyx-sim`: `POST /sim/inbound-call {"from","to"}`, `POST /sim/inbound-sms {"from","to","text"}`, `POST /sim/settings {"dupes": true, "reorder": true}` (send every webhook twice; reverse webhooks that happen together and hold `call.initiated` back), `GET /sim/log` (the last 500 webhooks it sent), `GET /sim/scenarios`.

It can also run on its own: `go run . sim` (`SIM_PORT`, `SIM_WEBHOOK_URL`, `TELNYX_API_KEY`); it prints the public key to give the dialer as `TELNYX_PUBLIC_KEY`, with `TELNYX_API_URL=http://<host>:8119/v2`.

## Switching from simulate to live Telnyx

1. Put the Telnyx **API key** in `TELNYX_API_KEY` (`env/dialer-sms.production`, then the application in Coolify), leave `TELNYX_MODE` empty, and redeploy. That is the only setting. With a real key (they start with `KEY`) the service goes live; `TELNYX_MODE=simulate` keeps the simulator.
2. In the Telnyx portal, add money. Then buy each agency its numbers on its page in the staff dashboard, under Phone numbers (D436). A number bought in the portal is listed there too, to give to an agency.
3. Calls work from here on. For texts, the owner registers the agency under Settings → Carrier registration; they open once its campaign is approved (`CARRIER_CHECK`). A registration made while simulating does not count.
4. Make one real call to a phone of your own before anyone else uses it.

**What the service does at start (`setup.go`).** It finds these in the Telnyx account by name, or makes them, and puts right only what calls and texts need:

| In the account | Name | Set so that |
| --- | --- | --- |
| Outbound voice profile | Caller Whale outgoing calls | Calls can go out, to the United States and Canada (change the countries in the portal; that stays) |
| Call Control application | Caller Whale calls | It uses that profile, and sends version 2 webhooks here |
| Credential SIP connection | Caller Whale browser phone | Only calls from this account reach it, and it has no outbound voice profile: with one, a browser could dial any number itself, past the hours, do-not-call list, allowed countries and budgets, so the dialer refuses calling tokens until it is removed |
| Messaging profile | Caller Whale texts | Lead texts and delivery reports come here |

It also reads the webhooks' public key, sends the workspaces' numbers here, and forgets the simulator's browser logins and "verified" registrations. Webhooks go to `https://dialer.callerwhale.com/webhooks/telnyx`. An id given in `TELNYX_CONNECTION_ID`, `TELNYX_SIP_CONNECTION_ID` or `TELNYX_MESSAGING_PROFILE_ID`, or a `TELNYX_PUBLIC_KEY` or `TELNYX_WEBHOOK_URL`, is used instead. Two installations on one Telnyx account must give their own ids, or they share these.

If Telnyx refuses (a wrong key, an account not verified yet), the service does not start and its log says why.

## Coolify

One application, Dockerfile build pack, base directory = this folder, port 8113, health `/healthz`, no domain (the gateway routes the webhook host). Its own PostgreSQL database. Variables: `env/dialer-sms.production.example`. Also needed:

- crm-core: `DIALER_TOKEN` (the same value as the dialer's `CRM_TOKEN`), then redeploy crm-core.
- authz: `,dialer-sms=<token>` appended to `AUTHZ_TOKENS` (the dialer's `AUTHZ_TOKEN`).

Simulate mode costs nothing but the container (it runs inside it, no extra service).

## Run and test

```bash
cd services/dialer-sms && go test ./...                 # without a database the scenario tests are skipped
DIALER_TEST_DATABASE_URL=postgres://postgres@localhost:5432/dialer_test?sslmode=disable go test ./...
```

The scenario tests play every call scenario four ways (as sent, every webhook twice, reordered, both) and check the CRM gets one call with the right outcome; and inbound calls, texts, STOP/START, consent, the webhook signature and the calling token. crm-core's `TestTheDialerLogsCarrierCallsAsThePersonWhoMadeThem` checks what each outcome does to the lead.

**The account's calls at once (D437, `account_limit.go`).** Telnyx allows the account a number of calls out at once, every agency's together: `TELNYX_CALLS_AT_ONCE`, 10 when empty in live mode (not counted in simulate mode unless set). More phone numbers do not raise it; support@telnyx.com does. The dialer counts the calls going, and each one passed on to a phone number, before it places another; the way to the agent's browser is not counted. With no line free the call waits up to 10 seconds, and so does one Telnyx itself refuses for the limit (asked again after 1, 2, 4 seconds); then the answer is `503 lines_busy`. From 80% the log says `account_calls_high`, which alerts staff (`deploy/monitoring/alerts.mjs`, `calls-near-limit`). A call that ends unanswered with SIP 403 was refused by Telnyx before it rang: it is `skipped`, not logged on the lead, and does not count against the number. The lines are shared: an agency takes any free one while it has less than its share (the lines divided between the agencies calling now and one more), and past that leaves the last tenth free (1 of 10), so another agency's first call never waits for one with many callers; lines that come free go first to those with fewer.

**Numbers in the answers (D163, `callRow.shown`).** A call or a text answered to a person keeps only the last four digits of its lead's number, whoever asks: the whole number is the CRM's to show, on the lead's page. So does an incoming call until it is settled, when it may still turn out to be a lead's. A number typed on the dial pad that is no lead's is whole.

**The dial pad: numbers that are not leads (D402, `dial_pad.go`).** `POST /api/v1/calls {phone}` instead of `lead_id`. Off to begin with (`403 dial_pad_off`): `PUT /api/v1/calls/dial-pad {for: everyone|team|me, team_id, on}` turns it on, everyone by the owner and admins, a team by those who lead it, themselves by any manager; `GET` says who has it. crm-core answers for the number first: a block refuses it, and a number that is a lead is called as that lead. The agency's own zone and hours count for numbers outside the US and Canada, daily limits and minutes count as for a lead, and there is no machine detection (D418). The number must still start with one of `TELNYX_ALLOWED_PREFIXES`, or be one of the whole numbers listed there (8 digits or more). A whole number listed outside +1 has no calling hours (`anyHour`), and any call or transfer outside +1 ends after 30 minutes (`timeLimit`; 4 hours otherwise). The CRM keeps calls on leads only, so such a call is not reported to it (`report_state` skipped); its call log reads them from `GET /api/v1/calls/typed` (the last 90 days, at most 1,000; the person's own, or everyone's for someone who sees the whole agency). "Do not call" still blocks the number.

**Captions and call signals (build step 26, part B).** An answered outgoing call is captioned when the CRM says the agency requires captions or the AI's suggestions are on for the caller by our own captions server, not the carrier's transcription: the dialer asks Telnyx to stream the call's audio, both sides (`streaming_start`, `both_tracks`), to `CAPTIONS_STREAM_URL` at an address naming the call and the agency's language and signed with `CAPTIONS_TOKEN` (captions_stream.go); the speech engine (engines/speech-engine) hears it and sends each line to `POST /internal/v1/captions` with the same token, as it is said and when it is finished. The lead is the call's inbound track and the agent its outbound one; captions pause with the recording. The words still being said are kept per side until the line is finished; each finished line is kept with who said it and the carrier's confidence. The lead's English lines are read for practical signals: a callback asked for (with its time filled in, inside calling hours), agreeing to meet, an opt-out for this agency or for anyone, asked about price, wants to sell soon, mentioned another buyer. The wrap-up's outcome is pre-selected from them (opt-out, then callback, then meeting as Transfer). `GET /api/v1/calls/{id}/captions[?after=<line id>]` (the call's agent, the team's leads and deputies, admins, the owner) is the finished lines after that one (`id`, `speaker` lead or agent, `text`, `confidence`), `speaking` (what each side is still saying, while the call is live), `language`, the signals and `suggested_outcome`; the CRM app's caption bar asks it about once a second during a real call. `PUT /api/v1/calls/captions-language {language}` (owner, admins) is `en` or `es`, from the next answered call; the speech engine's level (`light`, `fast`, `best`, or automatic) is Caller Whale's owner's choice for every agency, asked from the CRM and signed in the stream address (owner_choices.go); `POST /api/v1/calls/captions-try {language}` (anyone in the agency; `""` for the agency's language) answers a practice address on the speech engine (`url`, `language`, `translate_to`, `seconds`), so someone can try captions from Settings without a call: the call is named `try-…`, the page streams its own audio there and gets the lines back on that socket, nothing is stored, the address must be opened within 2 minutes, and each person may start 20 an hour (503 when no captions server is set); `POST /api/v1/calls/{id}/signals/{signal} {confirm}` (the call's agent) confirms or dismisses one: a confirmed opt-out marks the call "Do not call" (for anyone when the lead said so, sent to the CRM as `dnc_kind`), a confirmed callback fills in its time. The wrap-up takes `dnc_kind` too. `GET /api/v1/leads/{id}/signals` is what earlier calls with the lead brought up. `PUT /api/v1/calls/keep {days}` (owner, admins) removes captions and recording addresses older than that. The reading is word rules, the same for every agency, learning from nobody's calls. In the simulator, scenarios `human_answered`, `callback` and `do_not_call` say a line, and `POST /sim/say {call_control_id, text, agent}` makes the lead, or the agent with `agent: true`, say anything; the simulator stands in for the captions server (with `CAPTIONS_TOKEN` set): it checks the stream address's signature and the tracks asked for, and sends half the words first and the finished line a second later.

**Our own voicemail detection (own_detection.go).** When the owner picks it, the answered call's audio goes to our speech engine (the lead's side alone, or with the captions' stream, as Telnyx allows one a call), which answers `POST /internal/v1/detection`: `human`, `machine` or `not_sure`, then `beep_detected` or `ended`. Each is handled as the event Telnyx would have sent. With no answer in 7.5 seconds, or no stream, the call goes on as "not sure" and calls use `TELNYX_AMD` for two minutes. It needs `CAPTIONS_STREAM_URL`.

**Call summary (build step 26, part C).** With `ASSISTANT_URL` and `ASSISTANT_TOKEN`, `POST /api/v1/calls/{id}/summary` (the call's agent, on a call with the AI's suggestions on) asks the assistant to summarise the call from its captions and signals, charged as one `ai` use to the lead's team and client. It answers `summary`, `ai_outcome` and `suggested_outcome` (an opt-out heard on the call stays first). The summary stays on the call (`ai_summary`) until the agent puts it in the wrap-up's notes.

## Not built yet

- A manager cannot yet join (listen to) a live call that has no lead.
- Bridging the caller's browser audio into an auto-dialled call when a person answers, and the multi-line auto-dial queue and pacing (3% abandonment).
- Calling hours in the lead's time zone and state rules before each dial; the plan's monthly minutes (billing) before each dial; number health and rotation.
- Twilio as the second carrier (the `carrier` interface is where it goes) and the route table.

## Carrier registration and texting standing (build step 39)

Each agency registers its own texting brand and campaign with the US carriers (10DLC) through Telnyx (D268). With `CARRIER_CHECK` on (the default), nobody in the agency texts until the campaign is provisioned (D314). Calls do not wait for it (D431): the carriers ask for it for texts only.
- `PUT /api/v1/carrier {business, campaign}` (owner or admin) saves the details: entity type, legal name, display name, EIN (or a sole proprietor's name), email, phone, address, website; the campaign's description, message flow, samples (two, a company three) and links (real-estate defaults are filled in; *the wording is for the lawyer*). `POST /api/v1/carrier/submit {business, campaign}` (owner; without a body, what was saved) registers the brand; the campaign (use case MIXED, or SOLE_PROPRIETOR) is created when the brand is verified, and the agency's texting numbers are put on it when it is provisioned. `GET /api/v1/carrier` shows the state: not_submitted, code_needed, brand_pending, brand_failed, campaign_pending, campaign_failed, approved. A refusal can be corrected and sent again.
- **Nothing is paid for twice.** Each brand and campaign costs a fee, so only a clear "no" from Telnyx is a refusal. When no answer comes, the brand (same EIN or mobile, made since we asked) or the campaign is looked for before another is made; nothing more is asked for in the first 2 minutes (a campaign: 10), as it can take a while to show. The work goes on when the browser or Telnyx's webhook hangs up, and one request or timer at a time works on an agency's registration.
- **After a refusal:** a company the carriers could not match to its EIN keeps its brand, since they allow one per EIN: the corrected details are sent and it is checked again (Telnyx allows that once after registering, then every 3 months). A campaign that was turned down cannot be edited: it is ended and a new one is made. An individual with the same mobile keeps their brand too, and a company that registered as an individual meanwhile gets its own brand back.
- **Numbers** (`carrier_numbers.go`): Telnyx's word on where a number is counts. One it refuses is tried again after 6 hours, or at once when somebody changes the number. Turning a number's texts off takes it off the campaign, which frees an individual's one place; the next number waits until it has really left. A text written for later leaves from a number that still texts. A campaign the carriers suspend or end later closes texting again; it is also read once a day. Telnyx suspends one that no number uses for 15 days: a texting number wakes it, so no other is made meanwhile.
- **An individual** (no EIN, `SOLE_PROPRIETOR`; `carrier_individual.go`): the carriers text a code to their US or Canadian mobile and the owner enters it (`POST /api/v1/carrier/code {code}`, `POST /api/v1/carrier/code/resend`): a minute between codes, five a day, five tries each. The code is never kept or logged. The carriers allow one campaign with one number, and three such brands per mobile. The simulator's code is always 123456.
- **Becoming a company:** an approved individual submits the company's details. The company is a new brand; the individual's campaign keeps carrying the texts until the new one is approved, then every number moves to it and the old campaign is ended, once Telnyx says the numbers have moved.
- Telnyx's `10dlc.*` webhooks (to `TELNYX_WEBHOOK_URL`) make the dialer read the registration again; every 10 minutes it also checks what is still on its way.
- Texting standing (D269): opt-outs (replies taken as opt-outs) and complaints (replies with words like spam, scam, harass, lawyer, FCC, and texts the carriers blocked as spam) over 30 days, judged from 100 texts. Warned at 3% opt-outs or 0.1% complaints, limited at 5% or 0.3% (no bulk texts, 100 texts a day), suspended at 8% or 0.5%, one step a day at most. A warning or limit ends after 7 days under the warning line; a suspension only when staff clear it in the CRM. Every change is kept (`texting_steps`); the owner appeals once per step (`POST /api/v1/carrier/appeal {note}`). Starting lines, to tune with real traffic.
- The dialer reports each agency's state to the CRM (`/internal/v1/dialer/carrier`); the CRM's answer carries staff's review.

**What calls and texts cost** (`phone_costs.go`, D435). A minute after the start and then every hour, one container reads Telnyx's own records (`GET /v2/detail_records`: the call legs, the browser's side, voicemail detection, recording, streaming, speech and texts) and keeps the sum by day (UTC), agency and kind in `carrier_costs`; the last days are read again each time, a month on the first run. An agency is found by the call's session, then by our number; the rest is kept under the nil id. When the calls or texts cannot be read nothing is written, and the log says so. `GET /internal/v1/phone-costs` (`DIALER_TOKEN`) gives the last twelve months and the numbers each agency holds; crm-core passes it on to the sign-in service for the staff dashboard. The simulator charges nothing, so nothing is read there.
- Telnyx's fees (read 2026-11-18, individuals 2026-12-23; check before going live): an individual $4.50 once, $15 for each campaign submitted and $2 a month; a company: brand $4 once, vetting $40 once if asked for, campaign $10 a month (three months upfront), $0.03 per number put on a campaign. Brand checks take 1 to 7 business days; campaigns can take longer.
