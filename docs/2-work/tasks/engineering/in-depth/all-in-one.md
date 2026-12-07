# Caller Whale: engineering tasks in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [engineering-tasks-in-depth.pdf](../../../../pdf-library/tasks/engineering/in-depth/engineering-tasks-in-depth.pdf).

## Contents

- [CRM backend (Go)](#crm-backend-go)
- [Calls and texts](#calls-and-texts)
- [Web screens](#web-screens)
- [Data and imports](#data-and-imports)
- [AI and connections](#ai-and-connections)
- [Security](#security)
- [Infrastructure](#infrastructure)
- [Mobile (started) and desktop (parked)](#mobile-started-and-desktop-parked)
- [Testing](#testing)
- [Tech research](#tech-research)

---

## CRM backend (Go)

`crm-core`, `crm-merge`, `crm-outbox`, `messaging`, `auth`, `authz`, `notifications`. Step numbers are from the
[people, teams, chats and clients plan](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CRM-01 | Personal chats: the second database, personal routes in `messaging`, tests that try to cross between the two databases in every direction; roster sync for agency conversations | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/messaging/personal.go`, `personal_migrations/`, `personal_test.go`, `teams.go` (roster sync); off until `PERSONAL_DATABASE_URL` is set. Left: requests, block, limits and the "who can message me" setting (CRM-02) | Mohammed |  | built |
| CRM-02 | Message requests, block, report (90-day copies) and limits | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-01 | `services/messaging/requests.go`, `blocks.go`, `reports.go`, `people.go`, `personal_migrations/0002_requests_blocks_reports.sql`, `personal_requests_test.go`; auth's `/v1/internal/people/{user}/reach`. Left: hiding blocked people from people search (D34), suspending the whole account and telling agency owners (D50), overdue-report emails (D196) | Mohammed |  | built |
| CRM-03 | Notification categories, Read and Unread, per-category settings (server side) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/notifications/notices.go`, `database_setup/0003_notices.sql`, `notices_test.go`: `POST /v1/notices` for services, `/api/v1/notifications` for people. Left: the services adding notices, live updates, browser notifications and the daily digest (D84) | Mohammed |  | built |
| CRM-04 | The daily email during a plan's grace period | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | `services/auth/plan_grace.go`, `database_setup/0051_plan_grace_emails.sql`, `plan_grace_test.go`; the `plan_grace` template in `services/notifications/mail.go` | Mohammed |  | built |
| CRM-05 | Deleting a closed agency's data after 30 days | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-12 | [Step 18](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D82](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D206](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision); built as a dry run: `services/auth/agency_deletion.go` counts daily what crm-core and messaging hold for each closed agency past its 30 days (`/internal/v1/agency-data/{org}`), staff see it at `/v1/admin/agency-deletions`. Left: deleting, once LAW-12 lists what must be kept; telnyx, billing and files not counted yet | Mohammed |  | dry run |
| CRM-16 | Turn on the `teams_v2` switch for a first agency and watch it | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | WEB-03 | [Step 11](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D104](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| CRM-48 | What the staff dashboard still leaves to build, each part once what it waits for is there | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Staff dashboard](../../../plans/in-depth/staff-dashboard.md) | Mohammed |  | open |
| CRM-49 | Decide whether call reviews (1 to 5 per item) and QA scorecards (points) stay two ways or become one | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md) | Mohammed |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CRM-18 | Leads, stages, tasks, notes, tags and files on the server, with virus checks on files | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/files.go`, `filescan.go`, `lead_extras.go` | Mohammed |  | built |
| CRM-19 | Handoffs that move only on accept, booking in a closer's free time, deals and commissions | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/booking.go`, `commissions.go`, `ops.go` | Mohammed |  | built |
| CRM-20 | Clients, what each one sees, and client approval of a list before calling | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/clients.go`, `client_work.go` | Mohammed |  | built |
| CRM-21 | Reports and overviews, and the weekly or monthly report by email | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/overview.go`, `stats.go` | Mohammed |  | built |
| CRM-22 | Website forms, keys for outside tools, events out | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/forms.go`, `keys.go`, `events.go` | Mohammed |  | built |
| CRM-23 | Referring a lead to another agency, with the person's agreement | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/referrals.go` | Mohammed |  | built |
| CRM-24 | Merging leads with a 7-day undo, archiving, and the owner's keeping time | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/lead_extras.go` (merge, undo within 7 days, keep_days) | Mohammed |  | built |
| CRM-25 | Team chat on the server: chats, groups, replies, mentions, reactions, polls, unread counts (`messaging`, `live`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/messaging`, `services/live` | Mohammed |  | built |
| CRM-26 | Email with leads from the agency's own domain (`crm-core`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/email.go` | Mohammed |  | built |
| CRM-27 | Sign-in, the second step, sessions and invitations (`auth`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth` (mfa.go, invitations.go, security.go) | Mohammed |  | built |
| CRM-28 | Roles and what each may see, enforced on every request (`authz`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/authz` (engine.go, rules.go) | Mohammed |  | built |
| CRM-29 | Masked numbers, a record of who opened what, unusual-access alerts | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/protect.go`, `leads.go` | Mohammed |  | built |
| CRM-30 | Data requests: find, export or delete everything about one person | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/datarequests.go` | Mohammed |  | built |
| CRM-31 | Restoring one agency from a backup, by staff with the owner's confirmation | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/restore.go` | Mohammed |  | built |
| CRM-32 | Billing: plans, seats, budgets, usage counted (`billing`). Parked until the main steps are done | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/billing/callerwhale_billing` | Mohammed |  | built |
| CRM-33 | Caller Whale's own emails: codes, invitations, reports (`notifications`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/notifications` (mail.go, queue.go) | Mohammed |  | built |
| CRM-34 | Google Calendar for closers: busy times and the Caller Whale calendar (server side) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-07 | `services/crm-core/google.go` | Mohammed |  | built |
| CRM-35 | Leads as CSV for the people allowed, every export recorded, formulas written as text | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/protect.go` (formulas kept as text) | Mohammed |  | built |
| CRM-06 | Clients: the main contact inviting colleagues, the client conversation, partners, two agencies of one client | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 23](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D134](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D137](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D245](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D246](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision). Part A built: the main contact invites and removes colleagues (authz `PUT /v1/orgs/{org}/members/{user}/client`, auth links colleagues on accepting, crm-core `adoptClient`); two agencies of one client tested. Part B built: the client conversation (messaging `kind: "client"`, D137). Part C built: partners and each lead's partner thread (crm-core notes `visibility: "partner"`, D245, D255) | Mohammed |  | built |
| CRM-07 | Skip tracing use counted in budgets (the lead's client and AI use already are, in `services/billing`). Built: usage kind `skiptrace`, charged to the lead's team, person and client within their budgets and the plan's `skiptrace_credits` | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-06 | [Step 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D218](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D221](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | built |
| CRM-08 | Booking through the calendar counts once for commission | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/commissions.go`: a Transfer call by someone who also booked the lead is not counted again (tested in `TestCommissions`, required in CI) | Mohammed |  | built |
| CRM-09 | A removed person's calendar events move when their work is handed on | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/handon.go`, `google.go` (moveAppointments). A closer's appointments on leads someone else holds now move too (tested in `TestGoogleCalendar`, required in CI) | Mohammed |  | built |
| CRM-10 | Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-06 | [Steps 29, 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D269](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision). Built: `services/crm-core/email_feedback.go`, `email.go`; tested in `TestEmailWaitHTMLBouncesComplaintsAndStanding`. Needs SES set up (INF-06) to run | Mohammed |  | built |
| CRM-11 | Unusual-access alerts sent to the owner and admins as a notification | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | [Step 30](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built: `services/crm-core/protect.go` (`tellAboutAccess`); tested in `TestProtectingLeads` | Mohammed |  | built |
| CRM-12 | Overview cards from billing, auth and the dialer put together on the dashboard | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 32](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built: the sign-in service's `GET /v1/orgs/{org}/overview-card` (seat requests, blocked invitations) and the dialer's `GET /api/v1/overview/card` (budgets running low from billing, number health); tested in `TestOverviewCardShowsLowBudgetsAndNumberHealth`, `TestStep3InvitationsCarryTeamsAndLeadsInvite`, `TestAnInvitationThatCannotBeAcceptedShowsAsBlocked`. The dashboard screen that shows them comes with the screens | Mohammed |  | built |
| CRM-13 | Notice to the team's leads when a website-form lead arrives | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | [Step 36](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built: `services/crm-core/forms.go` (`tellAboutFormLead`); tested in `TestWebForms` | Mohammed |  | built |
| CRM-14 | Notice to the receiving owner when a lead is sent from another agency | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | [Step 37](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built: `services/crm-core/referrals.go` (`tellAboutReferral`); tested in `TestLeadReferrals` | Mohammed |  | built |
| CRM-15 | The apps send `idle_seconds` and `on_call` with each refresh; in-app notice beside the new-device email | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | [Step 35](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built: `packages/auth-client/auth-client.js` (idle time and the call check), `apps/crm/src/remote/phone.ts`, `services/auth/security.go`; tested in `packages/auth-client/test/auth-client.test.mjs` and `TestSignInSecurity` | Mohammed |  | built |
| CRM-17 | Using the shared learning figures in the AI's suggestions | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | [Step 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order). Built behind `SHARED_LEARNING` (off until LAW-17's checklist is done): `services/crm-core/assistant.go` (`sharedFacts`), `services/assistant/agent.go`; tested in `TestTheInAppAssistant` | Mohammed |  | built |
| CRM-36 | Call lists, mail lists and report files as PDF (`services/exports`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Exports](../../../../1-product/what-it-is/in-depth/exports-backup-restore.md). Built: `services/exports` (moved from `scaffolds/`, PDF or CSV, keeps no data), with crm-core's export `kind` and `GET /api/v1/reports/totals`; tested in `services/exports/tests`, `TestProtectingLeads`, `TestOverviewsAndReports`. Not deployed yet: needs its Coolify application and the gateway route | Mohammed |  | built |
| CRM-37 | A whole workspace download | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Exports](../../../../1-product/what-it-is/in-depth/exports-backup-restore.md). Built: crm-core `workspace.go` (the owner asks with the second step; the outbox queue builds one zip of every table as CSV and JSON lines, the files on leads and the dialer's calls and texts; kept 7 days) and the dialer's `workspace.go` (sends its tables); tested in `TestWholeWorkspaceDownload` and `TestWorkspaceDownloadSendsTheAgencysCallsAndTexts` | Mohammed |  | built |
| CRM-38 | A recycle bin for deleted lists (30 days) and point-in-time restore (`scaffolds/backup-restore`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Getting things back](../../../../1-product/flow-charts/in-depth/getting-things-back.md). Built in crm-core: deleting a list puts it in the bin for 30 days (`listbin.go`; put back by an admin, deleted for good sooner with a confirmation, or by the queue after 30 days), and the owner asks to restore to one of the last 30 daily backups (`POST /api/v1/restores`); the daily backups allow no finer moment. Tested in `TestListBinAndARestoreTheOwnerAsksFor` | Mohammed |  | built |
| CRM-39 | Texts, push and in-app notifications from the notification service | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team chat and inbox](../../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md). Built in the notification service: each person chooses per channel (browser push, email at once, a daily digest, texts) and per category; new notices are queued per channel and sent with retries (`outside.go`, `webpush.go`), texts go to a number confirmed by code, email addresses come from auth, and every notice writes a live prompt the live server reads (consumer `notifications`). Tested in `TestNoticesReachPeopleByPushEmailDigestAndTextAsEachChose` and `TestBrowserPushIsEncryptedForThatBrowserAndSignedByCallerWhale` | Mohammed |  | built |
| CRM-40 | Goals per agency, team and person, with each person's progress | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/goals.go`, [#227](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/227). Reviewed: each person sees only the goals that concern them or the people they follow; someone in two teams gets the first team's goal whoever looks; no goals for clients or teams that do not exist; setting the same goal twice at once is safe. Tested in `TestGoalsPerAgencyTeamAndPerson` | Mohammed |  | built |
| CRM-41 | QA scorecards: calls scored against a checklist with points | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/qa.go`, [#229](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/229). Reviewed: a review keeps the items it was scored against, so changing a scorecard never rewrites old reviews; a call is scored only with the agency's scorecards or its caller's team's; no scorecards for teams that do not exist. Tested in `TestQAScorecardsAndReviews` | Mohammed |  | built |
| CRM-42 | Shifts, attendance and timesheets, counted from each person's status, with the shift indicator and Meeting (D406) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/workforce.go`, [#230](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/230). Reviewed (no shifts or timesheets for people who do not work here; an approved day changes only by approving it again), and D406 built on the server (`shift_sessions.go`): shift start and end, Meeting as work time with a limit, the shift that ends itself after 30 minutes idle, the live view and each shift's history; Meeting in the dialer too. Not yet: the app's screens, Meeting from the calendar, the phone refusing calls off shift. Tested in `TestAttendanceShiftsAndTimesheets` and `TestShiftIndicatorMeetingAndIdleEnd` | Mohammed |  | built |
| CRM-43 | Staff stops and caps per agency, legal hold, traceback search, calling rules by area code, practice agencies | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/platform_ops.go`, `platform_rules.go`, [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239), [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240). Reviewed: the legal hold checks each deleted row's own agency (a deletion with no agency set is refused too) and holds notes and files as well as leads; a held agency cannot ask for a restore, and its binned lists wait without holding up other agencies'; an index for the caps and the traceback. Tested in `TestStaffLimitAnAgency`, `TestCallingRules` and `TestPracticeAgency` | Mohammed |  | built |
| CRM-44 | Invitation links that give the access: management invitations, open links, link names, the preview card, withdrawing that wipes the link | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth` (management_invites.go, open_links.go, link_names.go, invitation_card.go), [#197](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/197), [#200](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/200), [#203](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/203), [#205](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/205), [#207](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/207), [#209](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/209), [#219](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/219), [#220](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/220). Reviewed: a named link's preview shows the invited address masked (r•••••@example.com), since a name like "sam" can be guessed, and the person types it in full to sign up or sign in; an open link's name ends in six random characters instead of four (31^6, out of reach of the gateway's 600 tries a minute in the day it lasts); a withdrawn claimed open link is logged as an open link. Tested in `TestOneLinkInvitesSomeoneIntoTheManagement`, `TestAnOpenLinkIsClaimedOnceByWhoeverOpensItFirst`, `TestANamedLinkCarriesItsName` and `TestAnInvitationLinkHasItsOwnCard` | Mohammed |  | built |
| CRM-45 | Access history, access that ends on a date, invite requests, the access check-up | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth` (access_log.go, access_ends.go, invite_requests.go, access_checkup.go), [#222](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/222), [#223](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/223), [#224](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/224), [#225](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/225) | Mohammed |  | built |
| CRM-46 | Staff roles Support and Viewer, and a second founder's approval for dangerous actions and powerful invitations | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/authz/catalog.go`, `services/auth/approvals.go`, `invite_approval.go`, [#235](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/235), [#236](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/236), [#241](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/241) | Mohammed |  | built |
| CRM-47 | The staff dashboard's server: agencies, people, staff work, customer health, usage, surveys, help articles, heartbeats, emails to the founders | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth` (agencies.go, people_admin.go, staff_records.go, staff_insight.go, staff_tools.go), [#232](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/232), [#233](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/233), [#237](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/237), [#238](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/238), [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239), [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240) | Mohammed |  | built |

---

## Calls and texts

`dialer-sms`, the six `telnyx-*` containers, `centrifugo`. Plan: [messaging, texting and calling](../../../plans/in-depth/messaging-sms-voice.md).
Nothing calls or texts a real lead until the dialer leaves simulate mode and 10DLC is approved.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | BIZ-02 | [Messaging plan](../../../plans/in-depth/messaging-sms-voice.md) step 0 | Mohammed |  | open |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | The [tech research](../../../research/tech-research-topics.md) on carriers | [Messaging plan](../../../plans/in-depth/messaging-sms-voice.md), decision 3 | Mohammed |  | open |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-02, LAW-10 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | open |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-02, SEC-03, TEL-36, TEL-37, TEL-38, TEL-39, TEL-40, TEL-42, TEL-43, TEL-44 | [Messaging plan](../../../plans/in-depth/messaging-sms-voice.md) step 4 | Mohammed |  | open |
| TEL-06 | Split traffic from `dialer-sms` onto the six `telnyx-*` containers | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-05 | [Service registry](../../../../../contracts/services.md) | Mohammed |  | open |
| TEL-08 | Number checks and number health | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 21](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D213-D216](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 26](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D285](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Ahmed |  | open |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-05 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | open |
| TEL-11 | Budgets for bulk texts | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Steps 10, 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | open |
| TEL-12 | Opt-out and consent rules for texts | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-09 | [Steps 10, 25](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D207-D209](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D351](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D353](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D354](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-12 | [Steps 25, 26](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D352](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Ahmed |  | open |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Messaging plan](../../../plans/in-depth/messaging-sms-voice.md) step 0 | Reem |  | open |
| TEL-25 | Several lines (2 or 3) and predictive dialing, as switches behind the platform switch, abandoned calls under 3% (D404, D405, D411) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-05 | [Dialer and SMS](../../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed |  | open |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-05 | [Dialer and SMS](../../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed |  | open |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | WEB-04 | [Team chat and inbox](../../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Mohammed |  | open |
| TEL-30 | The phone service keeps its own copy of recordings, so older calls can still be played | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Owner settings](../../../owner-settings.md) | Mohammed |  | open |
| TEL-31 | A guard against the same call placed twice (a lost answer, two tabs) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [#178](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/178) | Mohammed |  | open |
| TEL-32 | One way to call from the CRM: the Calls screen and the phone panel use different settings and code | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md) | Mohammed |  | open |
| TEL-33 | An incoming call rings the lead's own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task (D397, D400; today it rings one person, then ends) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/numbers.go` (inboundTarget) | Mohammed |  | open |
| TEL-36 | Make the credential SIP connection at Telnyx and set it, then a first real call with voice both ways from the browser phone | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-02 | [SIP and the browser phone](../../../../1-product/flow-charts/in-depth/sip-and-the-browser-phone.md) | Mohammed |  | open |
| TEL-37 | Limit where a call may be transferred: allowed countries, blocked numbers, and only SIP addresses of the agency's own people | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go` (transferCall) | Mohammed |  | open |
| TEL-38 | Ring only people whose browser phone is connected, and have the browser phone connect again by itself | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/numbers.go` (inboundTarget), `apps/crm/src/remote/phone.ts` | Mohammed |  | open |
| TEL-39 | A SIP login ends when its person is disabled, removed or loses the calling role (today it is kept) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/server.go` (callingToken) | Mohammed |  | open |
| TEL-40 | The browser phone answers by itself only the leg it expects, not anything that rings in those two minutes | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src/remote/phone.ts` | Reem |  | open |
| TEL-41 | Our own SIP server (Asterisk or similar), our own machine detection, and wholesale SIP carriers with cheapest-first routing | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-26 | [Messaging plan](../../../plans/in-depth/messaging-sms-voice.md#carriers-in-order-decided-2026-11-14), stages C to E | Mohammed |  | open |
| TEL-42 | Fix: an incoming call that ends in voicemail, or that nobody picks up, is logged as missed or voicemail, not Reached | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/outcome.go` (classify), `calls.go`; [To review](../../../reviews/to-review.md#questions-found-while-writing-this) | Mohammed |  | open |
| TEL-43 | Fix: when machine detection is not sure, treat the call as decided (today a person may answer and hear nobody) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go` (react); [To review](../../../reviews/to-review.md#questions-found-while-writing-this) | Mohammed |  | open |
| TEL-44 | Fix: a person answered but the caller's browser phone does not pick up: end the call properly and count it as abandoned | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go` (react) | Mohammed |  | open |
| TEL-45 | Fix: a scheduled text checks the lead's hours again when it is sent (today only when it is scheduled, so one sent late after an outage can go at night) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/schedule.go` (sendDue), `sms.go` (sendScheduled) | Mohammed |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| TEL-16 | Click to call and auto dialing of one lead with the queue in the browser, tried with the simulator (the standard, D407 to D410, is not built) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go` | Mohammed |  | built |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go`, `outcome.go` | Mohammed |  | built |
| TEL-18 | Listen, whisper, take over and transfer | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go`, `live.go` | Mohammed |  | built |
| TEL-19 | Incoming calls ring one person (the lead's agent if free, else a free agent, else a team lead), else voicemail; the standard order is TEL-33 | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go` (incoming calls) | Mohammed |  | built |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/threads.go`, `sms.go`, `schedule.go` | Mohammed |  | built |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/carrier.go`, `standing.go`, `schedule.go` | Mohammed |  | built |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/budget.go`, `services/billing/callerwhale_billing/budgets.py` | Mohammed |  | built |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/optout.go` | Mohammed |  | built |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/sim.go`, `scenarios.go` | Mohammed |  | built |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/lead_zones.go`, [#226](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/226) | Mohammed |  | built |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src/calling.ts`, `remote/dialer.ts`, [#178](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/178) | Reem | Ahmed | built |
| TEL-28 | The caller's browser phone joined to an outgoing call when a person answers; status changes told to the CRM | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/calls.go`, [#230](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/230), [#231](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/231) | Mohammed |  | built |
| TEL-29 | Texts stopped before they go (link shorteners, refused topics, requests for secrets); numbers outside the US and Canada closed unless opened | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/content.go`, `numbers.go`, [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239) | Mohammed |  | built |
| TEL-34 | SIP logins and short-lived tokens for the browser phone; the agent's, closer's and team lead's SIP legs | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/server.go` (callingToken), `calls.go`, `live.go` | Mohammed |  | built |
| TEL-35 | The carrier's webhook handler: signature and age checked, each event kept once, facts in any order; SIP codes read into results | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/server.go` (webhook), `calls.go` (callEvent), `outcome.go` | Mohammed |  | built |

---

## Web screens

`apps/crm` (the CRM web app at app.callerwhale.com) and `apps/website` (callerwhale.com and its Dashboard). Most steps of the
[people, teams, chats and clients plan](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) have their server side built
and are waiting for these screens. The website's own rebuild is the [web rebuild plan](../../../plans/in-depth/web-rebuild/README.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-01, CRM-02 | [Step 8](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-03 | [Step 14](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 11](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 10](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-05 | Handing on a callback to someone else | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 21](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-06 | Budgets and requests to raise them | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-07 | Clients' screens and the client's own view | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 23](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-08 | Do-not-call screens for agencies (the staff's review of shared numbers is built: WEB-37) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 25](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-09 | Scripts and the assistant's screens (scoring calls is built: WEB-35) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 26](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-10 | Commission screen | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 27](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 28](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-12 | Email screens for agency and client sending domains | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 29](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-13 | The export and access screens (masked numbers and the call button are built: WEB-35) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 30](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 31](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-15 | Overviews per role | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-12 | [Step 32](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-16 | Keys for outside tools and outgoing events | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 33](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-17 | The CRM's outage banner, from the same status as the website | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 34](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-18 | Website forms per client | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 36](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-19 | Sending a lead to another agency | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 37](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-21 | Carrier registration per agency | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-04 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-22 | Feedback button and "What's new" inside the CRM (the website's Dashboard has both); more help articles as screens are built | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 40](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-23 | Data requests from leads | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 44](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-24 | Shared learning agreement screens for agencies (the staff's view is built: WEB-37) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-05 | [Step 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Web rebuild](../../../plans/in-depth/web-rebuild/README.md) W01 | Reem |  | open |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | WEB-26 | [Web rebuild](../../../plans/in-depth/web-rebuild/README.md) W03 | Reem |  | open |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | WEB-27 | [Web rebuild](../../../plans/in-depth/web-rebuild/README.md) W08-W10 | Reem |  | open |
| WEB-33 | Chat search, attachments and announcements in the Inbox | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-01 | [Team chat and inbox](../../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Reem |  | open |
| WEB-34 | Drawing an area on the map and turning it into a call list | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-12 | [Leads map](../../../../1-product/what-it-is/in-depth/leads-map.md) | Reem |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src` (Sidebar.jsx, Work.jsx, Leads.jsx, Management.jsx), `apps/crm-web` | Reem |  | built |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/website/src` (Home.tsx, Dashboard.tsx, Profile.tsx, OwnerViews.tsx) | Reem |  | built |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx` | Reem |  | built |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src/workspace-store.ts`, `data.ts` | Reem |  | built |
| WEB-20 | Files on leads | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-05 | `apps/crm/src/remote/api.ts`: lead files list, upload, download, delete | Reem |  | built |
| WEB-25 | Staff screen for incidents and notices | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/website/src/ReviewsInbox.tsx`, [#232](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/232) | Reem |  | built |
| WEB-35 | In the CRM: the phone panel, the Call button, the live board, goals, call quality, attendance and timesheets | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/src` (PhonePanel.jsx, LiveBoard.jsx, Goals.jsx, Quality.jsx, Attendance.jsx), [#227](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/227), [#229](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/229), [#230](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/230), [#231](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/231) | Reem |  | built |
| WEB-36 | The invitation page, one for every link, and the access screens (history, end dates, requests, check-up) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/website/src` (Invitation.tsx, AccessManagement.tsx, AccessHistory.tsx), [#205](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/205), [#209](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/209), [#222](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/222), [#223](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/223), [#224](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/224), [#225](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/225) | Reem |  | built |
| WEB-37 | The staff dashboard: agencies, people, reviews, search, switches, announcements, work, health, money, connections, calling rules, monitoring | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/website/src` (Agencies.tsx, Person.tsx, ReviewsInbox.tsx, StaffWork.tsx, StaffInsight.tsx, StaffTools.tsx, Monitor.tsx), [#232](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/232), [#233](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/233), [#237](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/237), [#239](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/239), [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240), [#242](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/242) | Reem |  | built |

---

## Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-*` READMEs | Reem |  | open |
| DAT-02 | Turn on the CRM's import check (P-5) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| DAT-03 | US-only phone numbers at import | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 25](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D272](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D273](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Reem |  | open |
| DAT-04 | Skip tracing and its use counted in budgets | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-07 | [Step 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D218](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | [Learning store compliance](../../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Mohammed |  | open |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-02 | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Leads map](../../../../1-product/what-it-is/in-depth/leads-map.md) | Mohammed |  | open |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-lists`, `services/importing-worker`, `services/crm-core/imports.go` | Mohammed |  | built |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `engines/skip-engine`, `apps/crm/src/engine.ts` | Reem |  | built |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | `services/learning` | Mohammed |  | built |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | `apps/crm-desktop/src/sidecar.rs`; `tauri.package.conf.json` ships `engines/skip-engine` | Reem |  | built |

---

## AI and connections

`assistant`, `mcp`. Plan: [AI assistants and tool connections](../../../plans/in-depth/ai-connectors.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [AI connectors](../../../plans/in-depth/ai-connectors.md), phase 0 | Ahmed |  | open |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-02 | [AI connections Phase 2](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open |
| AI-04 | Outside tools, ClickUp first | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-03 | [AI connections Phase 3](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-04 | [AI connections Phase 4](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open |
| AI-06 | The AI's price, and the shared-learning discount's final size | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | BIZ-08 | [Steps 26, 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | open |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-07 | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-02 | [AI connectors](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-07 | [Steps 26, 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Ahmed |  | open |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (`scaffolds/ai-campaigns`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-18 | [AI](../../../../1-product/what-it-is/in-depth/ai.md) | Ahmed |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/captions.go`, `apps/crm/src/LiveCaptions.jsx` | Ahmed |  | built |
| AI-12 | Lead summaries, drafted texts and emails, and "How do I..." (`assistant`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/assistant/agent.go` (lead_summary, draft_text, draft_email, call_summary, howto) | Ahmed |  | built |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/assistant/script.go` | Ahmed |  | built |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (`mcp`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/mcp`, `services/auth/connectors.go` | Ahmed |  | built |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-01 | `services/auth/connectors.go`, `services/mcp` (whoami, plan_and_usage, list_people, request_change), the website's Connections tab | Mohammed |  | built |
| AI-16 | Drafted replies in support conversations, never sent by themselves | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth/staff_tools.go`, `services/assistant`, [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240) | Ahmed |  | built |

---

## Security

Review of `gateway`, `auth`, `authz`, `grafana-proxy`; Cloudflare and firewall; secrets. Routine: [security upkeep](../../../../4-history/old-docs/operations/security-upkeep.md),
[rotating service tokens](../../../../4-history/old-docs/operations/rotating-service-tokens.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Joe |  | open |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | [Steps 21, 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Ahmed |  | open |
| SEC-04 | The monthly update review (Dependabot), written down each month | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Rotating service tokens](../../../../4-history/old-docs/operations/rotating-service-tokens.md) | Joe |  | open |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open |
| SEC-07 | The breach procedure walked through once as a drill | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-15 | [Step 34](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open |
| SEC-08 | The glib fix with the desktop upgrade | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | Anti-cloning | Joe |  | open |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked, LAW-19 | Anti-cloning | Joe |  | open |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | Anti-cloning | Joe |  | open |
| SEC-15 | Review what is new and powerful: invitation links, second approvals, disabling accounts, stops and legal holds, calling rules, the monitoring questions | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md) | Joe |  | open |
| SEC-16 | Decide on the server addresses and security test notes in the public old docs: take them out, or leave them | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `docs/4-history/old-docs` | Joe |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/gateway/shield.go`, `human.go` | Joe |  | built |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/migrations` (row security by cw_org()) | Joe |  | built |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/vite.config.mjs`, `apps/website/vite.config.ts`: Vite's production defaults, no source maps, minified | Joe |  | built |

---

## Infrastructure

Coolify and the VPS, CI and images, production branches, monitoring, backups, databases. How-tos: [operations](../../../../4-history/old-docs/operations).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| INF-20 | The engine gets its own `pyproject.toml` and lock file (it still installs from `requirements.txt`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 53](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-21 | Billing stops restarting: the short `core-api=` token leaves `BILLING_TOKENS` | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 48](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-22 | Decide whether to retire the three production branches that are left (desktop app, Grafana, skip engine; the app branches were retired), and with them the publish step in `AGENTS.md` | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 54](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D380](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| INF-23 | Delete the old build caches and leftovers (`Caller Whale CRM/target/`, `Turf/`), with the owner's approval | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-22 | [Step 54](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D387](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Magdy |  | open |
| INF-24 | The provisioning service: its plan is reserved, nothing is built | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Provisioning service](../../../plans/in-depth/provisioning-service.md) | Magdy |  | open |
| INF-01 | Learn the setup: [production branches](../../../../4-history/old-docs/operations/production-branches.md), the [image swap](../../../../4-history/old-docs/history/plans/coolify-image-swap.md), each Coolify app | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Magdy |  | open |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 41](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [backups](../../../../4-history/old-docs/operations/backups-and-recovery.md) | Magdy |  | open |
| INF-03 | The first restore test, then once a month | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-02 | [Step 41](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 42](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-05 | The ClamAV container for scanning files on leads | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 38](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | BIZ-02 | [Step 29](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | BIZ-02 | [Step 28](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Image swap](../../../../4-history/old-docs/history/plans/coolify-image-swap.md) | Magdy |  | open |
| INF-09 | Tune alert lines with real traffic | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | TEL-05 | [Steps 39, 42](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-10 | Set the agent, assistant and billing settings in Coolify (`AGENT_TOKEN`, `ASSISTANT_*`, crm-core's `BILLING_*`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 26](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | [5](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-04 | [Step 42](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | open |
| INF-26 | Set the tokens for heartbeats and monitoring, have backups and restore tests report in, and try the monitoring screens against the real Prometheus and Loki | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Owner settings](../../../owner-settings.md) | Magdy |  | open |
| INF-27 | Finish the owner settings for calling from the CRM and the invitation card | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Owner settings](../../../owner-settings.md) | Mohammed |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| INF-15 | Safety and protection: `main`'s ruleset, one CI workflow that always runs, desktop apps with their own workflows | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 46](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Magdy |  | built |
| INF-16 | Images built in CI on `main`, pushed to the GitHub container registry, tagged with the commit | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 47](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), `.github/workflows/images.yml` | Magdy |  | built |
| INF-17 | Coolify runs every service from its image, pinned by digest, deployed after approval | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-16 | [Step 48](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), `tools/production.json` | Magdy |  | built |
| INF-18 | npm workspaces and `@callerwhale/*` packages; shared Go modules; services in `services/<name>`; apps in `apps/` with one Rust workspace | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Steps 49 to 52](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | built |
| INF-19 | The engine in `engines/skip-engine`, scaffolds in `scaffolds/`, `env/`, `contracts/`, `tools/`, `deploy/` and `docs/` at the root | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Steps 53, 54](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | built |
| INF-12 | Production branches (three are left) and the publish tool, refreshed after every merge to main | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `tools/publish-production.mjs` | Magdy |  | built |
| INF-13 | CI with the required CI summary check on every pull request | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `.github/workflows/ci.yml` | Magdy |  | built |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (`grafana-proxy`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/grafana-proxy`, `deploy/monitoring` | Magdy |  | built |
| INF-25 | The monitoring screens' numbers: fixed questions to Prometheus and Loki through `alert-relay` | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/alert-relay/monitor.go`, `services/auth/monitoring.go`, [#242](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/242) | Magdy |  | built |

---

## Mobile (started) and desktop (parked)

Geeha starts on the mobile app now, learning Flutter first. The desktop app waits until the web version is done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| MOB-01 | Learn Flutter on a small prototype screen of the CRM | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team](../../../../4-history/old-docs/team/README.md#not-covered-yet) | Geeha |  | open |
| MOB-02 | Decide the mobile app's first scope (for example: leads, callbacks, calls on the go) | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | MOB-01, the [tech research](../../../research/tech-research-topics.md) | [Team plan](../../../../3-company/team/README.md) | Geeha |  | open |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | MOB-02 | [Team plan](../../../../3-company/team/README.md) | Mohammed |  | open |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| DSK-02 | The older desktop app (`apps/lists-desktop`): keep or archive | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 53](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| DSK-04 | The desktop app on Mac | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [The apps](../../../../1-product/what-it-is/in-depth/the-apps.md) | Reem |  | open |
| MOB-04 | Build the mobile app: calls, texts and follow-ups away from the desk | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | MOB-02 | [The apps](../../../../1-product/what-it-is/in-depth/the-apps.md) | Geeha |  | open |

### Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (`apps/crm-desktop`) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm-desktop/src/main.rs`, `sidecar.rs`, `.github/workflows/release-crm.yml` | Reem |  | built |

---

## Testing

Every step is checked in the web app before the next one starts. The checks: [checks by hand](../../../plans/in-depth/people-teams-chats-clients/checks-by-hand.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| QA-01 | Learn the CRM as each role sees it (owner, team lead, agent, client) using a test agency | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| QA-02 | Run every check by hand on the current build and report what fails | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | QA-01 | [Checks by hand](../../../plans/in-depth/people-teams-chats-clients/checks-by-hand.md) | Reem |  | open |
| QA-03 | A bug report template (steps, expected, actual, screenshot, role, browser) and where bugs go | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| QA-04 | Write the checks for each new screen as it is built (WEB tasks) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | QA-03 | Web screens | Reem |  | open |
| QA-05 | The release sign-off: the list that must pass before Mohammed approves a release | [5](../../../plans/project-management/phases.md#what-each-phase-delivers) | QA-02 | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| QA-06 | First automated browser tests for sign-in and the main CRM pages | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | QA-02 | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| QA-07 | Go through everything in to review by hand, as each role, and write down what fails | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md) | Reem |  | open |

---

## Tech research

Research on the tech only: carriers, Telnyx, numbers and SIP, and the tools the product is built on. Rana does this work on
her own; nothing here is legal, business or other work. The topics and the questions each needs answered are on
[tech research topics](../../../research/tech-research-topics.md). RES-01 and RES-02 were TEL-01 and TEL-46 in calls and texts.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| RES-01 | Research the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Coolify setup: dialer](../../../../4-history/old-docs/operations/coolify-setup-dialer.md) | Rana |  | open |
| RES-02 | Research the official area code and time zone list and check our table against it | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/lead_zones.go`; [To review](../../../reviews/to-review.md#questions-found-while-writing-this) | Rana |  | open |
