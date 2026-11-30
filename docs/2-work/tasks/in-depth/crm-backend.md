# CRM backend (Go)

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

## Built, needs work and review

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
