# Caller Whale: tasks in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [tasks-in-depth.pdf](../../../pdf-library/tasks/in-depth/tasks-in-depth.pdf).

## Contents

- [Tasks in depth](#tasks-in-depth)
- [CRM backend (Go)](#crm-backend-go)
- [Calls and texts](#calls-and-texts)
- [Web screens](#web-screens)
- [Data and imports](#data-and-imports)
- [AI and connections](#ai-and-connections)
- [Security](#security)
- [Infrastructure](#infrastructure)
- [Mobile (started) and desktop (parked)](#mobile-started-and-desktop-parked)
- [Testing](#testing)
- [Product specs and the API contract](#product-specs-and-the-api-contract)
- [Legal and compliance](#legal-and-compliance)
- [Company and business](#company-and-business)
- [Docs](#docs)

---

## Tasks in depth

A task for every part of Caller Whale, built or not, grouped by area. Each list is also a PDF ([PDF library](../../../pdf-library/tasks/in-depth/README.md)), and all of
them are in one [page](all-in-one.md) and one [PDF](../../../pdf-library/tasks/in-depth/tasks-in-depth.pdf). The same in pictures: [at a glance](../at-a-glance/README.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. **No task is done yet.** A **built**
task is in the code and tested, but it still needs work and review before it counts as done. Each part's state is in
[where each part stands](../../../1-product/what-it-is/in-depth/status.md).

Every task was checked against the code. A built task's **Source** names the code that shows it is built; an open task is
one the code does not have yet, and a task that is partly built says only what is left. Tasks that need people, accounts or
the server (business, legal, setup) cannot be seen in the code and stay open until someone marks them.

**Every task has an owner**, from the team's roles (the [roles page](../../plans/project-management/roles.md) of the project plan):
the person who answers for that kind of work. Magdy, who leads engineering day to day, hands tasks out; the person who takes one
writes their name in **Taken by**, and the task moves through the statuses below.

In all: **222 left**. **165** are not built yet (open, taken or in review), and **57** are built but need work and review. None is done.

| Area | List | Not built | Built, to review | Owners |
| --- | --- | --- | --- | --- |
| Company and business | [business.md](business.md) | 16 | 0 | Mohammed (company, EIN, bank), JooJoo (sales, demos, support), Rana (US company research), Magdy (team) |
| Legal and compliance | [legal.md](legal.md) | 22 | 0 | Rana, with the lawyer |
| CRM backend (Go) | [crm-backend.md](crm-backend.md) | 19 | 20 | Mohammed; Reem second reviewer as she learns Go |
| Calls and texts | [calls-and-texts.md](calls-and-texts.md) | 18 | 9 | Mohammed (code); Rana (carriers, Telnyx, 10DLC, numbers, SIP); Ahmed (dialer security review, AI on calls) |
| Web screens | [web-frontend.md](web-frontend.md) | 29 | 5 | Reem |
| Data and imports | [data.md](data.md) | 9 | 4 | Reem (data quality), Mohammed (Go) |
| Infrastructure | [infrastructure.md](infrastructure.md) | 11 | 3 | Magdy (servers) |
| Security | [security.md](security.md) | 11 | 3 | Joe; Ahmed for the dialer review |
| Testing | [testing.md](testing.md) | 6 | 0 | Reem (pre-merge checks, browser tests) |
| AI and connections | [ai-and-connections.md](ai-and-connections.md) | 10 | 5 | Ahmed (AI, agentic work, prompts); Mohammed (Go) |
| Product specs and the API contract | [product-specs.md](product-specs.md) | 6 | 0 | Rana; Ahmed for the AI prompts |
| Mobile (started) and desktop (parked) | [mobile-and-desktop.md](mobile-and-desktop.md) | 7 | 1 | Geeha (mobile), Reem (desktop screens) |
| Docs | [docs.md](docs.md) | 1 | 7 | Mohammed |

### How a task is written

| Column | Meaning |
| --- | --- |
| **ID** | Area letters and a number (`CRM-03`). Never reused, even when a task is dropped |
| **Task** | What is done when it is finished, in one or two sentences |
| **Needs** | Other task IDs, or a decision, that must come first |
| **Source** | The plan, step or decision it comes from |
| **Owner** | Who answers for it, from the team's roles |
| **Taken by** | Empty until someone takes it |
| **Status** | `open` → `taken` → `built` (in the code, needs work and review) → `in review` → `done` (or `dropped`, with the reason) |

A built task stays in its list with status `built`, in the list's **Built, needs work and review** table, until it has been
reviewed and finished; then it becomes `done`. When a list gets long, done tasks can move to a `done.md` beside it.

### Where tasks come from

Most of the engineering tasks are what the [people, teams, chats and clients plan](../../plans/in-depth/people-teams-chats-clients/README.md)
lists as **Left** for each step: the server side of most steps is built, and their screens and outside setup are not. The rest
come from the other [open plans](../../plans/in-depth/README.md) and from what the company needs before the first customer.

---

## CRM backend (Go)

`crm-core`, `crm-merge`, `crm-outbox`, `messaging`, `auth`, `authz`, `notifications`. Step numbers are from the
[people, teams, chats and clients plan](../../plans/in-depth/people-teams-chats-clients/README.md#build-order).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| CRM-01 | Personal chats: the second database, personal routes in `messaging`, tests that try to cross between the two databases in every direction; roster sync for agency conversations | — | Step 6 | Mohammed | | open |
| CRM-02 | Message requests, block, report (90-day copies) and limits | CRM-01 | Step 7 | Mohammed | | open |
| CRM-03 | Notification categories, Read and Unread, per-category settings (server side) | — | Step 14 | Mohammed | | open |
| CRM-04 | The daily email during a plan's grace period | CRM-03 | Step 18 | Mohammed | | open |
| CRM-05 | Deleting a closed agency's data after 30 days | LAW-12 | Step 18, D82, D206 | Mohammed | | open |
| CRM-06 | Clients: the main contact inviting colleagues, the client conversation, partners, two agencies of one client | — | Step 23, D134, D137, D245, D246 | Mohammed | | open |
| CRM-07 | Skip tracing use counted in budgets (the lead's client and AI use already are, in `services/billing`) | CRM-06 | Step 22, D218, D221 | Mohammed | | open |
| CRM-10 | Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates | INF-06 | Steps 29, 39, D269 | Mohammed | | open |
| CRM-11 | Unusual-access alerts sent to the owner and admins as a notification | CRM-03 | Step 30 | Mohammed | | open |
| CRM-12 | Overview cards from billing, auth and the dialer put together on the dashboard | — | Step 32 | Mohammed | | open |
| CRM-13 | Notice to the team's leads when a website-form lead arrives | CRM-03 | Step 36 | Mohammed | | open |
| CRM-14 | Notice to the receiving owner when a lead is sent from another agency | CRM-03 | Step 37 | Mohammed | | open |
| CRM-15 | The apps send `idle_seconds` and `on_call` with each refresh; in-app notice beside the new-device email | CRM-03 | Step 35 | Mohammed | | open |
| CRM-16 | Turn on the `teams_v2` switch for a first agency and watch it | WEB-03 | Step 11, D104 | Mohammed | | open |
| CRM-17 | Using the shared learning figures in the AI's suggestions | LAW-17 | Step 45 | Mohammed | | open |
| CRM-36 | Call lists, mail lists and report files as PDF (`scaffolds/exports`) | — | [Exports](../../../1-product/what-it-is/in-depth/exports-backup-restore.md) | Mohammed | | open |
| CRM-37 | A whole workspace download | — | [Exports](../../../1-product/what-it-is/in-depth/exports-backup-restore.md) | Mohammed | | open |
| CRM-38 | A recycle bin for deleted lists (30 days) and point-in-time restore (`scaffolds/backup-restore`) | — | [Getting things back](../../../1-product/flow-charts/in-depth/getting-things-back.md) | Mohammed | | open |
| CRM-39 | Texts, push and in-app notifications from the notification service | — | [Team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Mohammed | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| CRM-18 | Leads, stages, tasks, notes, tags and files on the server, with virus checks on files | — | `services/crm-core/files.go`, `filescan.go`, `lead_extras.go` | Mohammed | | built |
| CRM-19 | Handoffs that move only on accept, booking in a closer's free time, deals and commissions | — | `services/crm-core/booking.go`, `commissions.go`, `ops.go` | Mohammed | | built |
| CRM-20 | Clients, what each one sees, and client approval of a list before calling | — | `services/crm-core/clients.go`, `client_work.go` | Mohammed | | built |
| CRM-21 | Reports and overviews, and the weekly or monthly report by email | — | `services/crm-core/overview.go`, `stats.go` | Mohammed | | built |
| CRM-22 | Website forms, keys for outside tools, events out | — | `services/crm-core/forms.go`, `keys.go`, `events.go` | Mohammed | | built |
| CRM-23 | Referring a lead to another agency, with the person's agreement | — | `services/crm-core/referrals.go` | Mohammed | | built |
| CRM-24 | Merging leads with a 7-day undo, archiving, and the owner's keeping time | — | `services/crm-core/lead_extras.go` (merge, undo within 7 days, keep_days) | Mohammed | | built |
| CRM-25 | Team chat on the server: chats, groups, replies, mentions, reactions, polls, unread counts (`messaging`, `live`) | — | `services/messaging`, `services/live` | Mohammed | | built |
| CRM-26 | Email with leads from the agency's own domain (`crm-core`) | — | `services/crm-core/email.go` | Mohammed | | built |
| CRM-27 | Sign-in, the second step, sessions and invitations (`auth`) | — | `services/auth` (mfa.go, invitations.go, security.go) | Mohammed | | built |
| CRM-28 | Roles and what each may see, enforced on every request (`authz`) | — | `services/authz` (engine.go, rules.go) | Mohammed | | built |
| CRM-29 | Masked numbers, a record of who opened what, unusual-access alerts | — | `services/crm-core/protect.go`, `leads.go` | Mohammed | | built |
| CRM-30 | Data requests: find, export or delete everything about one person | — | `services/crm-core/datarequests.go` | Mohammed | | built |
| CRM-31 | Restoring one agency from a backup, by staff with the owner's confirmation | — | `services/crm-core/restore.go` | Mohammed | | built |
| CRM-32 | Billing: plans, seats, budgets, usage counted (`billing`). Parked until the main steps are done | — | `services/billing/callerwhale_billing` | Mohammed | | built |
| CRM-33 | Caller Whale's own emails: codes, invitations, reports (`notifications`) | — | `services/notifications` (mail.go, queue.go) | Mohammed | | built |
| CRM-34 | Google Calendar for closers: busy times and the Caller Whale calendar (server side) | INF-07 | `services/crm-core/google.go` | Mohammed | | built |
| CRM-35 | Leads as CSV for the people allowed, every export recorded, formulas written as text | — | `services/crm-core/protect.go` (formulas kept as text) | Mohammed | | built |
| CRM-08 | Booking through the calendar counts once for commission | — | `services/crm-core/commissions.go`: a Transfer call by someone who also booked the lead is not counted again | Mohammed | | built |
| CRM-09 | A removed person's calendar events move when their work is handed on | — | `services/crm-core/handon.go`, `google.go` (moveAppointments) | Mohammed | | built |

---

## Calls and texts

`dialer-sms`, the six `telnyx-*` containers, `centrifugo`. Plan: [messaging, texting and calling](../../plans/in-depth/messaging-sms-voice.md).
Nothing calls or texts a real lead until the dialer leaves simulate mode and 10DLC is approved.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| TEL-01 | Learn the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | — | [Coolify setup: dialer](../../../4-history/old-docs/operations/coolify-setup-dialer.md) | Rana | | open |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | BIZ-02 | Messaging plan step 0 | Rana | | open |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | Rana's research | Messaging plan, decision 3 | Rana | | open |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | TEL-02, LAW-10 | Step 39 | Rana | | open |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | TEL-02, SEC-03 | Messaging plan step 4 | Mohammed | | open |
| TEL-06 | Split traffic from `dialer-sms` onto the six `telnyx-*` containers | TEL-05 | [Service registry](../../../../contracts/services.md) | Mohammed | | open |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts | — | Steps 10, 21 | Mohammed | | open |
| TEL-08 | Number checks and number health | — | Step 21, D213-D216 | Mohammed | | open |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | — | Step 26, D285 | Ahmed | | open |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | TEL-05 | Step 39 | Rana | | open |
| TEL-11 | Budgets for bulk texts | — | Steps 10, 22 | Mohammed | | open |
| TEL-12 | Opt-out and consent rules for texts | LAW-09 | Steps 10, 25, D207-D209, D351, D353, D354 | Rana | | open |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | TEL-12 | Steps 25, 26, D352 | Ahmed | | open |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | — | Messaging plan step 0 | Reem | | open |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it | — | [Turf#178](https://github.com/Mohammed-HeshamMohammed/Turf/pull/178) | Reem | Ahmed | in review |
| TEL-25 | Several lines at once, keeping dropped calls under 3% | TEL-05 | [Dialer and SMS](../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed | | open |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | TEL-05 | [Dialer and SMS](../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed | | open |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | WEB-04 | [Team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Mohammed | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| TEL-16 | Click to call and auto dialing, tried with the simulator | — | `services/telnyx/calls.go` | Mohammed | | built |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice | — | `services/telnyx/calls.go`, `outcome.go` | Mohammed | | built |
| TEL-18 | Listen, whisper, take over and transfer | — | `services/telnyx/calls.go`, `live.go` | Mohammed | | built |
| TEL-19 | Incoming calls: the lead's agent, then free agents, then team leads, then voicemail | — | `services/telnyx/calls.go` (incoming calls) | Mohammed | | built |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert | — | `services/telnyx/threads.go`, `sms.go`, `schedule.go` | Mohammed | | built |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing | — | `services/telnyx/carrier.go`, `standing.go`, `schedule.go` | Rana | | built |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after | — | `services/telnyx/budget.go`, `services/billing/callerwhale_billing/budgets.py` | Mohammed | | built |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts | — | `services/telnyx/optout.go` | Mohammed | | built |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays | — | `services/telnyx/sim.go`, `scenarios.go` | Mohammed | | built |

---

## Web screens

`apps/crm` (the CRM web app at app.callerwhale.com) and `apps/website` (callerwhale.com and its Dashboard). Most steps of the
[people, teams, chats and clients plan](../../plans/in-depth/people-teams-chats-clients/README.md#build-order) have their server side built
and are waiting for these screens. The website's own rebuild is the [web rebuild plan](../../plans/in-depth/web-rebuild/README.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | CRM-01, CRM-02 | Step 8 | Reem | | open |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | CRM-03 | Step 14 | Reem | | open |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | — | Step 11 | Reem | | open |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | — | Step 10 | Reem | | open |
| WEB-05 | Handing on a callback to someone else | — | Step 21 | Reem | | open |
| WEB-06 | Budgets and requests to raise them | — | Step 22 | Reem | | open |
| WEB-07 | Clients' screens and the client's own view | — | Step 23 | Reem | | open |
| WEB-08 | Do-not-call screens for agencies and staff | — | Step 25 | Reem | | open |
| WEB-09 | Scripts, call review and the assistant's screens | — | Step 26 | Reem | | open |
| WEB-10 | Commission screen | — | Step 27 | Reem | | open |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | — | Step 28 | Reem | | open |
| WEB-12 | Email screens for agency and client sending domains | — | Step 29 | Reem | | open |
| WEB-13 | The call button that dials through the dialer, and the export and access screens (masked numbers are already on screen) | — | Step 30 | Reem | | open |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | — | Step 31 | Reem | | open |
| WEB-15 | Overviews per role | CRM-12 | Step 32 | Reem | | open |
| WEB-16 | Keys for outside tools and outgoing events | — | Step 33 | Reem | | open |
| WEB-17 | The CRM's outage banner, from the same status as the website | — | Step 34 | Reem | | open |
| WEB-18 | Website forms per client | — | Step 36 | Reem | | open |
| WEB-19 | Sending a lead to another agency | — | Step 37 | Reem | | open |
| WEB-21 | Carrier registration per agency | TEL-04 | Step 39 | Reem | | open |
| WEB-22 | Feedback button and "What's new" inside the CRM (the website's Dashboard has both); more help articles as screens are built | — | Step 40 | Reem | | open |
| WEB-23 | Data requests from leads | — | Step 44 | Reem | | open |
| WEB-24 | Shared learning agreement screens | LAW-05 | Step 45 | Reem | | open |
| WEB-25 | Staff screen for incidents and notices | — | Step 34 | Reem | | open |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | — | Web rebuild W01 | Reem | | open |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | WEB-26 | Web rebuild W03 | Reem | | open |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | WEB-27 | Web rebuild W08-W10 | Reem | | open |
| WEB-33 | Chat search, attachments and announcements in the Inbox | CRM-01 | [Team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Reem | | open |
| WEB-34 | Drawing an area on the map and turning it into a call list | DAT-12 | [Leads map](../../../1-product/what-it-is/in-depth/leads-map.md) | Reem | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | — | `apps/crm/src` (Sidebar.jsx, Work.jsx, Leads.jsx, Management.jsx), `apps/crm-web` | Reem | | built |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | — | `apps/website/src` (Home.tsx, Dashboard.tsx, Profile.tsx, OwnerViews.tsx) | Reem | | built |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | — | `apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx` | Reem | | built |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | — | `apps/crm/src/workspace-store.ts`, `data.ts` | Reem | | built |
| WEB-20 | Files on leads | INF-05 | `apps/crm/src/remote/api.ts`: lead files list, upload, download, delete | Reem | | built |

---

## Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | — | `services/importing-*` READMEs | Reem | | open |
| DAT-02 | Turn on the CRM's import check (P-5) | DAT-01 | Step 39 | Reem | | open |
| DAT-03 | US-only phone numbers at import | DAT-01 | Step 25, D272, D273 | Reem | | open |
| DAT-04 | Skip tracing and its use counted in budgets | CRM-07 | Step 22, D218 | Mohammed | | open |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | LAW-17 | [Learning store compliance](../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Mohammed | | open |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | INF-02 | Team plan | Reem | | open |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | — | [Skip tracing](../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed | | open |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | — | [Leads map](../../../1-product/what-it-is/in-depth/leads-map.md) | Mohammed | | open |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | — | [Skip tracing](../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`) | — | `services/importing-lists`, `services/importing-worker`, `services/crm-core/imports.go` | Mohammed | | built |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | — | `engines/skip-engine`, `apps/crm/src/engine.ts` | Reem | | built |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | LAW-17 | `services/learning` | Mohammed | | built |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | Desktop un-parked | `apps/crm-desktop/src/sidecar.rs`; `tauri.package.conf.json` ships `engines/skip-engine` | Reem | | built |

---

## AI and connections

`assistant`, `mcp`. Plan: [AI assistants and tool connections](../../plans/in-depth/ai-connectors.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | — | [AI connectors](../../plans/in-depth/ai-connectors.md), phase 0 | Ahmed | | open |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | AI-02 | Phase 2 | Ahmed | | open |
| AI-04 | Outside tools, ClickUp first | AI-03 | Phase 3 | Ahmed | | open |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | AI-04 | Phase 4 | Ahmed | | open |
| AI-06 | The AI's price, and the shared-learning discount's final size | BIZ-08 | Steps 26, 45 | Mohammed | | open |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | — | Team plan | Ahmed | | open |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | AI-07 | Team plan | Ahmed | | open |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | AI-02 | [AI connectors](../../plans/in-depth/ai-connectors.md) | Ahmed | | open |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | AI-07 | Steps 26, 45 | Ahmed | | open |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (`scaffolds/ai-campaigns`) | LAW-18 | [AI](../../../1-product/what-it-is/in-depth/ai.md) | Ahmed | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up | — | `services/telnyx/captions.go`, `apps/crm/src/LiveCaptions.jsx` | Ahmed | | built |
| AI-12 | Lead summaries, drafted texts and emails, and "How do I..." (`assistant`) | — | `services/assistant/agent.go` (lead_summary, draft_text, draft_email, call_summary, howto) | Ahmed | | built |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | — | `services/assistant/script.go` | Ahmed | | built |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (`mcp`) | — | `services/mcp`, `services/auth/connectors.go` | Ahmed | | built |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | AI-01 | `services/auth/connectors.go`, `services/mcp` (whoami, plan_and_usage, list_people, request_change), the website's Connections tab | Mohammed | | built |

---

## Security

Review of `gateway`, `auth`, `authz`, `grafana-proxy`; Cloudflare and firewall; secrets. Routine: [security upkeep](../../../4-history/old-docs/operations/security-upkeep.md),
[rotating service tokens](../../../4-history/old-docs/operations/rotating-service-tokens.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | — | Team plan | Joe | | open |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | — | Step 43 | Joe | | open |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | SEC-01 | Steps 21, 22 | Ahmed | | open |
| SEC-04 | The monthly update review (Dependabot), written down each month | — | Step 43 | Joe | | open |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | — | [Rotating service tokens](../../../4-history/old-docs/operations/rotating-service-tokens.md) | Joe | | open |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | SEC-01 | Step 43 | Joe | | open |
| SEC-07 | The breach procedure walked through once as a drill | LAW-15 | Step 34 | Joe | | open |
| SEC-08 | The glib fix with the desktop upgrade | Desktop un-parked | Step 43 | Joe | | open |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | SEC-01 | Anti-cloning | Joe | | open |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | Desktop un-parked, LAW-19 | Anti-cloning | Joe | | open |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | — | Anti-cloning | Joe | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | — | `services/gateway/shield.go`, `human.go` | Joe | | built |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | — | `services/crm-core/migrations` (row security by cw_org()) | Joe | | built |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | — | `apps/crm/vite.config.mjs`, `apps/website/vite.config.ts`: Vite's production defaults, no source maps, minified | Joe | | built |

---

## Infrastructure

Coolify and the VPS, CI and images, production branches, monitoring, backups, databases. How-tos: [operations](../../../4-history/old-docs/operations).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| INF-01 | Learn the setup: [production branches](../../../4-history/old-docs/operations/production-branches.md), the [image swap](../../../4-history/old-docs/history/plans/coolify-image-swap.md), each Coolify app | — | Team plan | Magdy | | open |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | — | Step 41, [backups](../../../4-history/old-docs/operations/backups-and-recovery.md) | Magdy | | open |
| INF-03 | The first restore test, then once a month | INF-02 | Step 41 | Magdy | | open |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | — | Step 42 | Magdy | | open |
| INF-05 | The ClamAV container for scanning files on leads | — | Step 38 | Magdy | | open |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | BIZ-02 | Step 29 | Magdy | | open |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | BIZ-02 | Step 28 | Magdy | | open |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | — | [Image swap](../../../4-history/old-docs/history/plans/coolify-image-swap.md) | Magdy | | open |
| INF-09 | Tune alert lines with real traffic | TEL-05 | Steps 39, 42 | Magdy | | open |
| INF-10 | Set the agent, assistant and billing settings in Coolify (`AGENT_TOKEN`, `ASSISTANT_*`, crm-core's `BILLING_*`) | — | Step 26 | Magdy | | open |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | INF-04 | Step 42 | Magdy | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| INF-12 | Production branches and the publish tool, refreshed after every merge to main | — | `tools/publish-production.mjs` | Magdy | | built |
| INF-13 | CI with the required CI summary check on every pull request | — | `.github/workflows/ci.yml` | Magdy | | built |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (`grafana-proxy`) | — | `services/grafana-proxy`, `deploy/monitoring` | Magdy | | built |

---

## Mobile (started) and desktop (parked)

Geeha starts on the mobile app now, learning Flutter first. The desktop app waits until the web version is done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| MOB-01 | Learn Flutter on a small prototype screen of the CRM | — | [Team](../../../4-history/old-docs/team/README.md#not-covered-yet) | Geeha | | open |
| MOB-02 | Decide the mobile app's first scope (for example: leads, callbacks, calls on the go) | MOB-01, Rana's research | Team plan | Geeha | | open |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | MOB-02 | Team plan | Mohammed | | open |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | Desktop un-parked | Step 43 | Reem | | open |
| DSK-02 | The older desktop app (`apps/lists-desktop`): keep or archive | — | Step 53 | Reem | | open |
| DSK-04 | The desktop app on Mac | — | [The apps](../../../1-product/what-it-is/in-depth/the-apps.md) | Reem | | open |
| MOB-04 | Build the mobile app: calls, texts and follow-ups away from the desk | MOB-02 | [The apps](../../../1-product/what-it-is/in-depth/the-apps.md) | Geeha | | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (`apps/crm-desktop`) | — | `apps/crm-desktop/src/main.rs`, `sidecar.rs`, `.github/workflows/release-crm.yml` | Reem | | built |

---

## Testing

Every step is checked in the web app before the next one starts. The checks: [checks by hand](../../plans/in-depth/people-teams-chats-clients/checks-by-hand.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| QA-01 | Learn the CRM as each role sees it (owner, team lead, agent, client) using a test agency | — | Team plan | Reem | | open |
| QA-02 | Run every check by hand on the current build and report what fails | QA-01 | [Checks by hand](../../plans/in-depth/people-teams-chats-clients/checks-by-hand.md) | Reem | | open |
| QA-03 | A bug report template (steps, expected, actual, screenshot, role, browser) and where bugs go | — | Team plan | Reem | | open |
| QA-04 | Write the checks for each new screen as it is built (WEB tasks) | QA-03 | Web screens | Reem | | open |
| QA-05 | The release sign-off: the list that must pass before Mohammed approves a release | QA-02 | Team plan | Reem | | open |
| QA-06 | First automated browser tests for sign-in and the main CRM pages | QA-02 | Team plan | Reem | | open |

---

## Product specs and the API contract

Turning research into what engineers build: a spec per feature with its acceptance checks, and the API contract the apps and
services share (`contracts/api-v1.yaml`, `contracts/events.md`). The code stays with its owners; the spec says what done means.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| SPEC-01 | Read `contracts/api-v1.yaml` and `contracts/events.md` against the running gateway; list what is missing or out of date | — | Team plan | Rana | | open |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem tests | — | Team plan | Rana | | open |
| SPEC-03 | Specs for the next web screens Reem builds, one per screen, from the [web rebuild](../../plans/in-depth/web-rebuild/README.md) | SPEC-02 | Web rebuild | Rana | | open |
| SPEC-04 | Every new endpoint added to `api-v1.yaml` before its code, and reviewed in the pull request | SPEC-01 | Team plan | Rana | | open |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | — | Team plan | Rana | | open |
| SPEC-06 | Learn enough Go to read the `assistant` and `mcp` services and change their prompts and tool lists, with Mohammed | — | Team plan | Ahmed | | open |

---

## Legal and compliance

Research is done by the team; the wording itself is the lawyer's. What the lawyer is asked:
[08-for-the-lawyer](../../plans/in-depth/people-teams-chats-clients/08-for-the-lawyer.md). Research so far: [legal/research](../../../4-history/old-docs/legal/research).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| LAW-01 | Shortlist US lawyers who know TCPA, texting and privacy, with prices; Mohammed and Rana choose | — | Team plan | Rana | | open |
| LAW-02 | Send the lawyer the question list, grouped and with the research behind each | LAW-01 | [08-for-the-lawyer](../../plans/in-depth/people-teams-chats-clients/08-for-the-lawyer.md) | Rana | | open |
| LAW-03 | Terms of service and privacy policy, covering personal chats, reports and shared learning (drafts in `apps/website/src/legal/` need the lawyer; the governing state is still a placeholder) | LAW-02 | Step 9 | Rana | | open |
| LAW-04 | The data processing agreement owners accept at setup (a draft is in `apps/website/src/legal/dpa.md`) | LAW-02 | D308 | Rana | | open |
| LAW-05 | The separate agreement and notice for shared AI learning | LAW-02 | Step 45, W-9, D326 | Rana | | open |
| LAW-06 | Recording and joining-a-call notices, by state | LAW-02 | Step 21, D276 | Rana | | open |
| LAW-07 | Consent line on website forms | LAW-02 | Step 36, D247 | Rana | | open |
| LAW-08 | Consent before passing a lead to another agency | LAW-02 | Step 37, D254 | Rana | | open |
| LAW-09 | The opt-out word list for texts, and what counts as an opt-out | LAW-02 | Step 25 | Rana | | open |
| LAW-10 | 10DLC campaign wording (what the texts are for, sample messages, opt-in) | LAW-02 | Step 39 | Rana | | open |
| LAW-11 | What is sent to a person who asks for their data | LAW-02 | Step 44, W-8 | Rana | | open |
| LAW-12 | Retention periods: messages, recordings, records, stale leads, closed agencies | LAW-02 | D75, D147, D184, D224, D82, D206 | Rana | | open |
| LAW-13 | A client leaving an agency: what happens to their leads | LAW-02 | Step 23, D132 | Rana | | open |
| LAW-14 | Registry checks (do not call) through each agency's own access, and their cost | LAW-02 | Step 25, D274, D275 | Rana | | open |
| LAW-15 | The breach procedure: the lawyer's part | LAW-02 | Step 34, [breach plan](../../../4-history/old-docs/legal/breach-response-plan.md) | Rana | | open |
| LAW-16 | Name the server's country in the terms | LAW-03 | Step 41 | Rana | | open |
| LAW-17 | The learning store's switch-on checklist, checked item by item | LAW-05 | [Learning store compliance](../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Rana | | open |
| LAW-18 | Campaigns (email and text): which states' rules apply and what they cost, kept current | — | [Campaigns law](../../../4-history/old-docs/legal/research/campaigns-law-all-states.md) | Rana | | open |
| LAW-19 | An end-user licence agreement (EULA) for the desktop app: licensed, not sold; no copying, decompiling, reverse engineering, removing protections or building a competing product; accepted at install | LAW-02 | Anti-cloning | Rana | | open |
| LAW-20 | Strengthen section 6 of the terms: no copying, scraping, reverse engineering or imitating the service, its screens or its data; a new terms version (every account accepts it again) | LAW-02 | Anti-cloning, [terms](../../../../apps/website/src/legal/terms.md) | Rana | | open |
| LAW-21 | Register the Caller Whale name and logo as a US trademark, and copyright in the code if the lawyer advises it | LAW-01 | Anti-cloning | Rana | | open |
| LAW-22 | Everyone on the team signs an agreement that the code and work belong to the company, with confidentiality | LAW-01 | Anti-cloning, [LICENSE](../../../../LICENSE) | Mohammed | | open |

---

## Company and business

Before the first paying customer. Prices and tiers: [pricing-and-market](../../../4-history/old-docs/pricing-and-market/README.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| BIZ-01 | Research how to register the company in the US (state, LLC or C-corp, registered agent, EIN, costs), with options and a recommendation for Mohammed | — | Team plan | Rana | | open |
| BIZ-02 | Register the US company and get its EIN | BIZ-01, Mohammed's choice | Team plan | Mohammed | | open |
| BIZ-03 | Open the company's bank account | BIZ-02 | Team plan | Mohammed | | open |
| BIZ-04 | Find an accountant for US taxes and bookkeeping | BIZ-02 | Team plan | Mohammed | | open |
| BIZ-05 | Monthly budget: what each supplier costs today (VPS, Telnyx, Firebase, AI providers, GitHub, domains, tools) and the runway | — | Team plan | Mohammed | | open |
| BIZ-06 | Set the spending limit Magdy may approve without Mohammed | BIZ-05 | Team plan | Mohammed | | open |
| BIZ-07 | Paddle seller account (live) and Stripe account, in the company's name | BIZ-02, BIZ-03 | [Paddle prices](../../../4-history/old-docs/pricing-and-market/paddle-localized-prices.md) | Mohammed | | open |
| BIZ-08 | Final prices per tier: what each tier holds and the margin on each feature | BIZ-05 | [Pricing](../../../4-history/old-docs/pricing-and-market/README.md), [positioning](../../../4-history/old-docs/pricing-and-market/positioning.md) | JooJoo | | open |
| BIZ-09 | List of 30 real-estate agencies or wholesalers to approach first, with contact and why they fit | — | Team plan | JooJoo | | open |
| BIZ-10 | Beta programme: what beta agencies get (free months, price lock), what they give back (feedback calls) | BIZ-08 | Team plan | JooJoo | | open |
| BIZ-11 | Demo script and a demo agency with sample data | — | Team plan | JooJoo | | open |
| BIZ-12 | Support routine: where questions arrive, who answers, how fast | — | Step 40 | JooJoo | | open |
| BIZ-13 | Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask | — | Team plan | Magdy | | open |
| BIZ-14 | Social accounts and the brand's voice for posts | — | Team plan | JooJoo | | open |
| BIZ-15 | Weekly meeting and status format between Mohammed and Magdy | — | Team plan | Magdy | | open |
| BIZ-16 | Hiring: the profile of a Go developer to help with the backend | — | [Team](../../../4-history/old-docs/team/README.md#not-covered-yet) | Magdy | | open |

---

## Docs

The product docs, flow charts and PDFs. How they are built: [product PDFs](../../../pdf-library/product/README.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | — | [Product](../../../1-product/what-it-is/README.md) | Mohammed | | open |

### Built, needs work and review

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DOC-01 | The at-a-glance product pages, pictures first, with a PDF each and all in one | — | [at a glance](../../../1-product/what-it-is/at-a-glance/README.md) | Mohammed | | built |
| DOC-02 | The in-depth product pages, every rule and its state, pictures first, with a PDF each and all in one | — | [in depth](../../../1-product/what-it-is/in-depth/README.md) | Mohammed | | built |
| DOC-03 | Flow charts, at a glance and in depth, each with a PDF and all in one | — | [Flow charts](../../../1-product/flow-charts/README.md) | Mohammed | | built |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | — | `tools/docs-pdf.mjs` | Mohammed | | built |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | — | [Where each part stands](../../../1-product/what-it-is/in-depth/status.md) | Mohammed | | built |
| DOC-07 | Tasks, at a glance and in depth, with a PDF each and all in one; the at-a-glance pages made from the lists by `tools/docs-tasks.py` | — | [Tasks](../README.md) | Mohammed | | built |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | — | `docs/2-work/tasks/in-depth/` | Mohammed | | built |
