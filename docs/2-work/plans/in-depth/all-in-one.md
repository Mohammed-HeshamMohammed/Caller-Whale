# Caller Whale: plans in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [plans-in-depth.pdf](../../../pdf-library/plans/in-depth/plans-in-depth.pdf).

## Contents

- [Plans in depth](#plans-in-depth)
- [People, teams, chats and clients: the plan](#people-teams-chats-and-clients-the-plan)
- [People and invitations](#people-and-invitations)
- [Teams, roles and leads](#teams-roles-and-leads)
- [Chats](#chats)
- [Clients](#clients)
- [Calls, scripts and budgets](#calls-scripts-and-budgets)
- [Do not call](#do-not-call)
- [Platform and rollout](#platform-and-rollout)
- [Questions for the lawyer](#questions-for-the-lawyer)
- [Repository and releases](#repository-and-releases)
- [Checks to try by hand](#checks-to-try-by-hand)
- [Messaging, texting and calling: three containers, built on what already exists](#messaging-texting-and-calling-three-containers-built-on-what-already-exists)
- [Messaging, texting and calling: the detail](#messaging-texting-and-calling-the-detail)
- [Calls and texts: the agreed standard](#calls-and-texts-the-agreed-standard)
- [How a caller calls](#how-a-caller-calls)
- [Dialing style](#dialing-style)
- [When someone answers](#when-someone-answers)
- [AI assistants and tool connections](#ai-assistants-and-tool-connections)
- [The staff dashboard](#the-staff-dashboard)
- [Provisioning service: buying from providers when a customer buys](#provisioning-service-buying-from-providers-when-a-customer-buys)
- [Caller Whale web rebuild plan](#caller-whale-web-rebuild-plan)
- [Shared experience and visual system](#shared-experience-and-visual-system)
- [Sitemap XML, robots.txt and search visibility](#sitemap-xml-robotstxt-and-search-visibility)
- [Identity, human verification and privacy](#identity-human-verification-and-privacy)
- [Implementation sequence and acceptance evidence](#implementation-sequence-and-acceptance-evidence)
- [Selected direction: Precision Studio for property outreach](#selected-direction-precision-studio-for-property-outreach)
- [Architecture and data contracts](#architecture-and-data-contracts)
- [Journeys, account states and permissions](#journeys-account-states-and-permissions)
- [Content, assets, product truth and communications](#content-assets-product-truth-and-communications)
- [Components, interaction states and layout behavior](#components-interaction-states-and-layout-behavior)
- [Environment, operations and failure runbooks](#environment-operations-and-failure-runbooks)
- [Work breakdown, dependencies, decisions and risk](#work-breakdown-dependencies-decisions-and-risk)
- [Verification matrix and release evidence](#verification-matrix-and-release-evidence)
- [Future extensions and boundaries](#future-extensions-and-boundaries)
- [Recommended web-session target and transition](#recommended-web-session-target-and-transition)
- [Web artifacts, route metadata and publication contract](#web-artifacts-route-metadata-and-publication-contract)
- [Admin mode inside the dashboard](#admin-mode-inside-the-dashboard)
- [Why Caller Whale](#why-caller-whale)
- [Contact](#contact)
- [Account](#account)
- [Downloads](#downloads)
- [Account security](#account-security)
- [Usage](#usage)
- [Dashboard overview](#dashboard-overview)
- [Features](#features)
- [Request password reset](#request-password-reset)
- [Complete landing-page remake](#complete-landing-page-remake)
- [Not found](#not-found)
- [Pricing](#pricing)
- [Privacy](#privacy)
- [Choose a new password](#choose-a-new-password)
- [Public security](#public-security)
- [Sign in](#sign-in)
- [Sign up](#sign-up)
- [Staff activity and audit](#staff-activity-and-audit)
- [Invitations and customer access](#invitations-and-customer-access)
- [Private monitoring in admin mode](#private-monitoring-in-admin-mode)
- [People and access review](#people-and-access-review)
- [Platform staff management](#platform-staff-management)
- [Workspace management](#workspace-management)
- [Terms](#terms)
- [Confirm email](#confirm-email)

---

## Plans in depth

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every plan in full, with its steps and decisions. The same in pictures: [at a glance](../at-a-glance/README.md). Every page is also a
PDF ([PDF library](../../../pdf-library/plans/in-depth/README.md)), and all of them are in one [page](all-in-one.md) and one [PDF](../../../pdf-library/plans/in-depth/plans-in-depth.pdf).

Only work that is not finished lives here. When a plan is done it moves to [history/plans/](../../../4-history/old-docs/history/plans), or to
[operations/](../../../4-history/old-docs/operations) if it is a how-to that is still followed. Pricing and subscriptions are in
[pricing-and-market/](../../../4-history/old-docs/pricing-and-market/README.md); law research is in [legal/research/](../../../4-history/old-docs/legal/research).

| Plan | Where it stands |
| --- | --- |
| [People, teams, chats and clients](people-teams-chats-clients/README.md) | In progress: most steps built on the server; also holds the decision list (D-numbers) |
| [Staff dashboard](staff-dashboard.md) | In progress: what is built (none of it reviewed) and what each left part waits for |
| [Web rebuild](web-rebuild/README.md) | Proposed: the public website and Dashboard rebuild, page by page |
| [Messaging, texting and calling](messaging-sms-voice.md) ([detail](messaging-sms-voice-detail.md)) | In progress: chat, texts and calls built on the server, tested with a simulator |
| [Calls and texts: the agreed standard](calls-and-texts/README.md) | Being agreed topic by topic; topics 1, [how a caller calls](calls-and-texts/01-how-a-caller-calls.md), 2, [dialing style](calls-and-texts/02-dialing-style.md), and 3, [when someone answers](calls-and-texts/03-when-someone-answers.md), are closed: decided, not built |
| [AI assistants and tool connections](ai-connectors.md) | In progress: the connector is built, the rest not started |
| [Agencies buy and control their own phone numbers](agency-phone-numbers.md) | Approved, steps 1 to 4 of 5 built: the whole flow, from picking a number to paying, using, stopping and giving it back, and the checklist for the first real one |
| [Provisioning service](provisioning-service.md) | Reserved, nothing built |
| [database-and-backend.pdf](../../../pdf-library/plans/in-depth/database-and-backend.pdf) | Database and backend overview |

---

## People, teams, chats and clients: the plan

**State:** in progress, not finished. Most steps are built on the server; the build order below says which, step by step. **Built is not done:** every built step still needs work and review before it counts as done. Scope is the **web version** (the Dashboard on `callerwhale.com` and the CRM on `app.callerwhale.com`); the desktop (Tauri) app and other local apps are out of scope for now.

This plan began as a review of the invitation flow (`services/auth/invitations.go`, `services/authz/tree.go`, `apps/website/src/AccessManagement.tsx`, `apps/crm/src/RemoteGate.jsx`) and of messaging (`services/messaging`), and grew through twelve rounds of questions answered by the owner. Everything under "What exists today" was read in the code, not run.

### Files

| File | What it covers |
| --- | --- |
| [01-people-and-invitations.md](people-teams-chats-clients/01-people-and-invitations.md) | Who can be invited, how an invitation works from sending to arriving, one person in several agencies, the profile, the name tag, and the settings each person controls. |
| [02-teams-and-leads.md](people-teams-chats-clients/02-teams-and-leads.md) | How teams are built (managers, deputies, admins, agents in several teams), who holds which lead, and how leads move between people and teams. |
| [03-chats.md](people-teams-chats-clients/03-chats.md) | Personal chats, agency chats and lead threads: how they are kept apart, who can message whom, blocking and reports, takeover of a lead thread, and notifications. |
| [04-clients.md](people-teams-chats-clients/04-clients.md) | A client is the person or business that hired the agency to work for them. It is not a lead reached by cold calling. This file covers how work is organised by client and what a client sees. |
| [05-calls-and-budgets.md](people-teams-chats-clients/05-calls-and-budgets.md) | Phone numbers (the agency's, given to people or teams, D395), recordings, joining a live call, scripts and the AI's suggestions, call review, commission, and how paid usage is shared and limited. |
| [06-do-not-call.md](people-teams-chats-clients/06-do-not-call.md) | The three kinds of "do not call", Caller Whale's own database that learns from every agency's work, and who can take a number out. |
| [07-platform-and-rollout.md](people-teams-chats-clients/07-platform-and-rollout.md) | The web cache, shared devices, what plans and billing do to people, support access, limits on AI, and how every step is released and checked. |
| [08-for-the-lawyer.md](people-teams-chats-clients/08-for-the-lawyer.md) | Every decision with a legal question, grouped by topic, and the documents the lawyer is asked to write. Built from the other files. |
| [09-repository-and-releases.md](people-teams-chats-clients/09-repository-and-releases.md) | How the code is laid out, how a change reaches production and what protects `main`: protection and CI, images built once and deployed by digest, one monorepo with shared packages. Written 2026-11-18 from an audit of the repository. |

### Words on screen (D343 to D346)

Every step uses these words. The plan itself sometimes says "agency" and "agent"; screens do not.

| On screen | Means | Plan word |
| --- | --- | --- |
| Workspace | The business a person belongs to (Solo, Duo or Team plan) | agency |
| Owner | The person who opened the workspace | owner |
| Admin | Someone the owner gave owner-level powers, without billing or closing (D100) | admin |
| Team lead | The person who runs a team (stored role key: `manager`) | manager, team lead |
| Deputy lead | Someone a team lead or the owner named to help run a team (D43) | deputy |
| Caller, Closer, Researcher | The roles that work leads; "team members" when a group word is needed | agent |
| Client | The person or business that hired the workspace to work for them (not a lead) | client |
| Partner | Another business working on the same deals, such as a lender (D245) | partner |
| Lead | A person or property being worked | lead |
| Personal chat | A chat that belongs to people, not to any workspace | personal chat |
| Team chat, Group, Direct message | Chats inside a workspace | agency chat |

### What existed when this plan was written

Kept so the problems below make sense. It is **not** how Caller Whale works now: the build order says what has changed since, and
[where each part stands](../../../1-product/what-it-is/in-depth/status.md) is the current state.

**Teams and roles** (`services/authz/tree.go`)
- The agency owner creates teams. A team needs only a name; its manager is optional and can be set or cleared later.
- A team has at most one manager. One manager can run several teams.
- A caller or closer sits in exactly one team. A manager is not also a caller or closer.
- Only the agency owner (or platform staff) invites, changes roles and removes people. A manager can only suspend, restrict and set limits for the callers and closers of their own teams.

**Invitations** (`services/auth/invitations.go`)
- One invitation carries one email, one role and, for a caller or closer, one team.
- A workspace invitation lasts 72 hours, a staff invitation one hour. There is no resend or extend.
- The invited person signs in on the website with that exact email, confirms it, and presses "Accept invitation" in the Dashboard. The CRM has no invitation screen.
- Acceptance is applied in the inviter's name, with the inviter's second step marked as passed.

**Several agencies**
- Membership is stored per agency and person. The CRM has a workspace switcher; the Dashboard lists every agency.
- The web CRM keeps its data in the open tab only, with no device password (since commit `959c2bf3`, 2026-11-10). The desktop app still keeps an encrypted copy behind a device password (`remote/vault.ts`). Switching agencies reloads everything.

**Messaging** (`services/messaging`)
- Every conversation (`direct`, `group`, `lead`) has a required agency id, and row security shows a request only its own agency's rows. Every request names an agency and passes an access check for it.
- Direct and group chats are limited to that agency's roster. Lead threads are in the schema but nothing creates them yet.
- Live prompts carry the agency id and conversation id, never message text.

### Problems found

**Ordering**
1. A caller or closer cannot be invited without a team, and a team can only name a manager who has already accepted. The only working order (team, agents, lead, then set manager) is not explained anywhere.
2. A manager cannot be invited with their teams attached; it is always two steps.
3. One invitation gives exactly one role.

**Who can invite**
4. Only the owner invites. A manager cannot invite into their own teams.
5. An owner without an authenticator sees the authenticator setup in place of the Members and Invite panels, with no explanation that invitations wait behind it.

**After sending**
6. Accepting happens on the website, working happens in the CRM: two sites.
7. A person whose email is not yet verified sees no invitation and no hint that one is waiting.
8. The email must match exactly. `name+x@gmail.com` cannot be accepted by `name@gmail.com`, and the error is generic.
9. A failed email send is reported as "email sending is not set up yet".
10. No resend, no extend.
11. The email link goes to `/dashboard`, not to the invitation.

**Later failures**
12. A team deleted before acceptance blocks the invitation; it stays "pending" and can only be withdrawn.
13. Seats are checked at sending and again at acceptance; the invited person can hit "seats full" at the last step.
14. If the inviter is removed or suspended, acceptance fails with a message about the inviter's role, and the invitation stays pending until it expires.
15. An older invitation path (`#/join?token=…`, `/api/v1/invitations/join`) still exists beside the auth service's invitations. Not yet traced.

**Several agencies**
16. The "Your invitations" card shows "Workspace", not the agency's name or who invited.
17. After accepting, the CRM opens the workspace the device used last, not the new one.
18. Neither agency knows about the other. (Kept as is: this is privacy, see D1.)
19. There is no way for a person to leave an agency.
20. *Closed:* the web app saves no copy, so there is nothing to delete. (The desktop app is out of scope.)
21. When someone is removed from an agency, their rows in that agency's chats stay: others still see them as a member and live prompts still go to them. Their access to read is refused, but the list is wrong.

### Build order

What each step still leaves is a task in the [task lists](../../tasks/README.md); each of those tasks links back to its step here.

| Step | What | Depends on |
| --- | --- | --- |
| 1 | Invitation fixes that need no new design: agency name, unverified hint, delivery messages, masked address, authenticator explanation, link to the invitation. Server side now; screens built once in the CRM (D332). **Built 2026-11-17:** the CRM tells authz the agency's name; invitations keep the agency and owner names and show who sent them; the email names the agency and links to the invitation; the link survives sign-in; reasons an invitation cannot be used (other address masked, unconfirmed, cancelled, accepted, ended); "Report this invitation" with a staff list; failed and switched-off email told apart; accepting returns the agency joined; Dashboard wording fixed. Left for later steps: the link opening the CRM (D329, D368, steps 3 and 15), the `#id` tag beside the owner's name (step 4), the staff screen for reports | - |
| 2 | Inviter removed cancels pending invitations; blocked state; held seats; resend and extend. **Built 2026-11-17:** removing, suspending or demoting an inviter cancels what they sent (a closed inviter account reads as cancelled too); every invitation has a status (waiting, blocked with the reason, ended, declined, cancelled) and ended ones stay in the agency's list for a week; seats were already held at sending, so "Blocked" shows early when a team is gone or the plan shrank; resend (hourly, 3) and extend (2, from now); each agency's validity, 1 to 30 days, 7 by default (D41); 50 new a day, raised only by staff; decline; block an agency and undo it. Left for later: the CRM screens (D332), and an invitation's "pick another team" fix, which comes with invitations that carry teams (step 3) | - |
| 3 | Invitations that carry teams; managers inviting into their own teams; leave an agency; remove the old token path. **Built 2026-11-17:** an invitation carries several roles, teams and the teams a lead will lead, and those teams get their lead on acceptance; team leads invite agents into their teams (under the new team rules) and see and handle what they sent; a lead with no free seat asks the owner (D71); a lead taken off a team loses their waiting invitations into it; anyone but the owner can leave, and their waiting invitations are cancelled; the old `#/join?token=` path is removed from the CRM, its test and the contract (D336). Left for later: the CRM's invitation and people screens (D328, D329, D333, D335), handing on the work of someone who left (step 12), a team lead inviting clients for their teams (D94, with the clients step), creating a team from the invite form **Since built, to review:** links that give access directly, open links, link names and cards, approvals, access that ends, access history and check-up (pull requests 197 to 225 and 241) | 2 |
| 4 | Tag (`#id`), search rules, and the three settings (phone, find me, message me). **Built 2026-11-18 with step 15's change limits:** a 4-character tag for everyone, without 0, O, 1 and I, unique with the name and look-alike safe (D5, D14, D186); in sign-in tokens, the CRM's directory, the members list and the owner's name on invitations (D92); a one-time note for people who were here before (D106); change twice in 30 days, a dropped full name held 90 days (D29); who sees my phone, who finds me, who messages me, with search by name in one's agencies and by exact Name#tag anywhere, rate-limited (D3, D22, D30); a Privacy tab in the website's Settings. Left for later: showing the tag only when two names on screen are the same (D187) is for each screen; "who can message me" is enforced with personal chats (steps 6, 7) | - |
| 5 | Web cache in the open tab: one agency in memory, layered automatic refresh, cleared on losing access. **Built 2026-11-18 (CRM web app):** records stay in the tab's memory only (D194); a quiet refresh every minute while the tab is visible, and on the network or the tab coming back, beside the live updates; a change of access re-reads at once, being too far behind waits until the person stops typing, closes a dialog or ends a call (rows apply one by one, keeping scroll and selection); switching agencies drops the previous one's records but keeps its unsent changes in the tab until the person returns; the browser asks before closing a tab with unsent changes (D287); losing access clears the agency from memory at once and goes back to the person's other agencies or the "not invited" screen; "Reload everything" and an "up to date as of" line on the Sync page (D4). Left for later: a re-read when the app's version changes (each tab runs one version until it reloads) | - |
| 6 | Personal chats: the second database, personal routes in the messaging service, and tests that try to cross between the two databases in every direction. Roster sync for agency conversations | 4 |
| 7 | Message requests, block, report (90-day copies), limits. Built (CRM-02); left: hiding blocked people from people search, suspending the whole account and telling agency owners, overdue-report emails | 6 |
| 8 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | 6, 7 |
| 9 | Terms and privacy text for personal chats and reports (needs the lawyer) | before 8 goes live |
| 10 | Lead threads: access by lead, one sender, takeover, reassignment, agent leaving, the unanswered-text wait. **Part A built 2026-11-18 (dialer service, against its simulator; not deployed):** a lead's texts are one thread seen by whoever may see the lead (D16); only the lead's agent sends unless someone above took it over (D17); takeover by rank, owner or admin over the team's lead over its deputy over the agent, handed back by the holder, and the agent can ask for it back (D18, D76); the thread follows the lead to whoever the CRM says works it (D19, D20); internal notes for everyone who sees it (D96); a text waiting longer than the agency's wait (15 minutes by default) tells the team's leads and deputies, or the owner when the team has no lead, and one waiting on a holder goes back to the agent with both told (D21, D48, D77). The CRM now tells the dialer the lead's agent, team, team leads and the asker's rank. **Part B built 2026-11-18:** working hours with a time zone for the agency and per team, the wait counting only working time (D79); templates by the owner, admins and team leads, for the agency or a team, filled in with the lead's name for the agent to edit (D210); texts scheduled for later, sent between 8:00 and 21:00 in the agency's time zone and cancelled if the number is blocked or the sender may no longer text it (D211); one message to many leads (up to 500) by the owner, admins and team leads, each in its own conversation, listing who cannot be texted (D212). **Left:** budgets for bulk texts (step 22), the opt-out and consent rules of step 25 (D207-D209, D351, D353, D354), and the CRM's screen for all of it. Nothing texts real leads until the dialer is deployed and 10DLC is approved | the SMS stage, 11 |
| 11 | Teams and roles: several managers, deputies, agents in several teams with the team switch, several roles, seats per person. Changes the authorization rules and every screen that assumes one team. **Built 2026-11-17, behind the `teams_v2` switch (off until staff turn it on for an agency, D104):** several equal team leads or none; up to 10 deputy leads who see the team's leads and manage nobody; callers, closers and researchers in up to 5 teams; several roles per person; admins (at most 3, named only by the owner, D100, D179); researcher role switched on (D337); "Team lead" on screen (D178); existing teams keep their lead (D181); the CRM data service shows a deputy their deputised team's leads but not their own team's; leads give work to agents in several teams through the team they lead; staff who own an agency act in it as its owner; the CRM's team switch beside the agency name for people in, or leading, several teams, with "All my teams" marking each lead with its team, opening on the last team used and switching when another team's lead is opened (WEB-03, D44, D78, D114, D180). Left for later: the authenticator for leads and deputies (D95, with step 35), settings rights (D347, D348, when team settings exist), the researcher's cheaper seat (D339, step 22) | 3 |
| 12 | Hand-on screen for a leaving, removed or suspended person's work; suspension holding. **Built 2026-11-18 (server):** whose work waits and how much, in the asker's reach; handing it to one person or back to the team's unassigned leads, team by team, with open tasks and callbacks following their leads (D25, D67, D102); holding by the team's leads until then, and a suspended person's untouched work returning (D26, D182, D365). Left for later: the screen (with the CRM's people screens), the reminder to the owner after a few days (D182, with notifications), lead threads in the chat service (D20, D48), calendar events (D160, step 28), the record of what a removed person looked at (D264, step 30) | 11 |
| 13 | Owner gone (agency paused) and handing over ownership. **Built 2026-11-18:** the owner offers the agency to a member with their second step and chooses what they become (admin, team lead or leaving); the member accepts with their second step, and where the agency pays through the payment provider only once they are its payer (billing keeps the payer from the checkout), so the old card is not charged again; an offer lapses after 7 days and can be cancelled (D28, D70, D199, D200). Staff pause an agency whose owner cannot be reached: members read, nobody works, billing cannot lift it (D27); after 14 days paused an admin's takeover request can be approved by the platform owner or cofounder, the old owner leaves and the pause ends (D201). Screens: "Agencies offered to you" and "Hand over this agency" on the Dashboard, "Owner unreachable?" for admins, and "Pause and hand on" in the staff area. Left for later: the checkout that names the new owner as payer (with billing's checkout); an email when an agency is offered; closing an agency (step 18) | - |
| 14 | Notification categories, Read and Unread tabs, per-category settings. **Built (server, CRM-03):** the notification service keeps each person's list in four categories, another agency's work shown with no details, Read and Unread, every category but account switchable off, many of a kind as one line, 90 days kept. Left: the services adding notices, live updates, browser notifications and the daily digest (D84), the screen (step 8) | 8 |
| 15 | Sign-up inside the invitation link; shared-device choice at sign-in; name and tag change limits. **Built 2026-11-18:** the change limits came with step 4; the invitation email's link carries a one-time key, and opening it while signed out goes to sign-up with the invited address filled in and locked and confirmed by the link, even where sign-up is closed, then to the invitation to accept (D47); "This is my device" (30 days) or "Shared device" (signed out when the tab closes, 12 hours at most) at sign-in, also for Google (D38, D188); owners, admins, team leads and staff give their code again every 7 days (D188); a My access tab in the website's Settings with agencies, roles, teams, waiting invitations, signed-in devices, Leave and "Download my data" (D91, D99). Left for later: the CRM opening the website's sign-up and coming back to the invitation (D368; the emailed link goes to the website today); a sign-in from a new place asking at once (with step 35); personal chats in the download (steps 6, 7) | 1, 4, 5 |
| 16 | Automatic team chats, the agency directory, the 15-minute edit window, the record of people changes with its three views. **Part A built 2026-11-18 (server):** the directory shows everyone in the agency with roles and teams, emails only to the owner, admins, the person's own team leads and the person (D53, D54, D334, D371); the record of people changes kept 2 years with its three views and reasons (D58, D57, D184), recorded by authz and named by auth; messages editable for 15 minutes; search inside the person's own conversations of one agency (D87). **Part B built 2026-11-18 (server):** a chat for each team that follows the team's leads, deputies and members and takes its name, muted but never left while in the team (D52, D185); one announcements channel with every member but clients, where the owner, admins and team leads post and can mark a post important (D74, D350); @everyone, @managers, @team and @team:<id>, with @everyone in announcements and groups over 30 people kept to the owner, admins and leads (D86). Left for later: the CRM's chat screens, and an important post breaking through quiet hours (with notifications, step 14). Read and online status (D72) is a CRM screen matter | 11 |
| 17 | Solo workspace upgraded in place to an agency. **Built 2026-11-18:** "Make this an agency" on the CRM's Team page for a solo operator: the same workspace becomes an agency, they own it and lead a first team named after them, and all their leads go into it with their history; clients stay the agency's (D59, D203). Left for later: Duo agencies hiding team leads, deputies and team screens until the Team plan (D340, D341), which waits for the CRM's team screens | 11 |
| 18 | Plan and billing effects on people: grace period and read-only, choosing who keeps a seat, closing an agency with 30 days to undo, the seat request, payment on handover. *The billing service has not been read yet.* **Part A built 2026-11-18:** authz keeps the day a plan went unpaid: 7 days of grace when everything works and only the owner and admins are warned, then 30 days read-only (read and export; no calls, texts, imports or invitations), then closed to everyone but the owner (D80, D204, D205, D206, D364); the owner closes an agency with their second step (members lose access at once, waiting invitations end) and reopens it within 30 days (D82); a warning card per agency on the Dashboard with Close and Reopen; the CRM clears a closed agency from memory. The seat request was built in step 3, payment on handover in step 13. **Part B built 2026-11-18:** when a lowered plan leaves more people than seats, the owner sees "Choose who keeps a seat" on the Dashboard and keeps as many as there are seats (second step); the others are suspended, not removed, their work held by their team leads, and they come back only when a seat is free; a suspended person no longer uses a seat (D81, D365). Until the owner chooses, work goes on. The daily email in the grace period was built with CRM-04 (auth, once a day to the owner and admins, with a line in their notification list). Deleting a closed agency's data is built (CRM-05, 2026-12-07): what each service holds is counted daily and shown to staff, and it is deleted when staff's switch is on (off until turned on; an agency under a legal hold is refused; invoices, the workspace record and phone numbers are kept). If a state's law needs something kept longer, staff turn the switch off. Left for later: actually deleting a closed agency's data after 30 days (with the lawyer, D82, D206) | 12, 13 |
| 19 | Support access granted by the owner for a set time, recorded. **Built 2026-11-18:** the owner lets support in for 4 hours, 24 hours (the default) or 3 days with their second step, and can end it early; meanwhile the platform owner and cofounder, with their second step, find the agency among theirs as "support": they read everything and may change workspace rules, but cannot edit, export or delete leads, message (so no team chats), import, manage people or pay; each visit, the grant and the end go into the agency's record of people changes (D83, D202). Screens: "Support access" for the owner on the Dashboard, "Agencies that let support in" in the staff area (D331). Left for later: settings that need the admin right (people, teams) stay closed to support until a narrower right exists for them | - |
| 20 | Leads and teams: moving leads, handoffs inside a team, imports into a team, unassigned leads and claiming, duplicates across teams, agency-wide "Do not call", team reports. Built in three parts. **Part A built 2026-11-17 (server):** team settings changed by the team's leads, an admin or the owner (D348): agents may claim (D111), open-lead limit (D183), leaderboard (D125); the team's unassigned pool and claiming; moves only between teams a lead runs (D108); handoffs inside the lead's team (D109); delete for good only by the owner or an admin (D232); team leads give work and tasks to their teams' deputies too (D260). **Part B built 2026-11-18 (server):** the read-only whole-team view (D124, a team setting; reads widen, every change still checks the strict rule, deals stay hidden); imports into a chosen team, new leads unassigned there (D110); rows matching another team's lead held for the owner or an admin to decide, the importing team seeing only how many (D112); removing an untouched list within 24 hours (D219; texts are not seen by that check). Moved to steps 22 and 25: import size against the lead allowance (D220), checks and costs at import (D217, D218, D273, D355). **Part C built 2026-11-18 (server):** tags with their rights (D230), merging two copies of a person with undo for 7 days (D231), retention: the agency's period, the due list, keeping with a reason, removal by the owner only and never automatic until the lawyer sets the longest period (D224). Already true: repeating tasks (D263) and whoever holds a lead sees all its history (D229). Moved: lead fields per agency or client (D230 fields, with clients in step 14), property notes (D282) and lead and viewer time (D286) with the CRM screens, skip-tracing requests (D221, D222, step 22), task reminders (D262, with notifications). The CRM screens for team settings, the pool and claiming come with the CRM's people screens | 11 |
| 21 | Team phone numbers, the number a moved lead keeps, recordings following the lead, joining a live call by rank. **Part A built 2026-11-18 (dialer, against its simulator; not deployed):** team numbers and the agency's default, chosen by the owner or an admin (D116); a lead is called and texted from the number it already knows, so replies still arrive after a move (D117); calls and texts only between 8:00 and 21:00 in the agency's time zone, which the agency can shorten (D151); agents' status, available, on a break or off, and on a call by itself, which the owner, admins and team leads see (D152); an incoming call rings the lead's agent, then the team's other available agents, then its leads and deputies, else it goes to a recorded voicemail (D150). Recordings already follow the lead in the CRM (D118). **Part B built 2026-11-18 (dialer, simulator):** the owner, an admin, a lead or deputy of the call's team joins an agent's live call from their calling login to listen, whisper to the agent or take it over (the carrier's supervisor roles), and the agent sees who joined (D119); the owner or an admin switches recording on for the agency or chosen teams, the lead hears a notice before it starts, and the agent pauses and resumes it with the pauses kept (D276, D277); team leads, admins and the owner keep recorded voicemail messages for the agency or a team, and an agent picks one for a call (D278); a callback that came due while its agent was not at work tells the team's leads and deputies once, after the agency's wait (D153). **Left:** what the lead must be told when someone joins, and the notice's wording per state (the lawyer), giving that one callback to someone else (with the CRM's screens), number checks and health (D213-D216). **Since amended by the [calls standard](calls-and-texts/README.md), not built:** numbers belong to the agency and go to people or teams (D395, D396); the incoming order (D397, replaces D150); the shift indicator and Meeting (D406, amends D152). **Since built, to review:** each lead's own time zone for calls, texts and scheduled texts | 10, 20 |
| 22 | Budgets: agency pool, optional team budgets, limits set by managers, charging the lead's team, stopping with a request to raise. **Built 2026-11-18 (billing and the dialer; not deployed):** billing keeps monthly budgets for a team, a person or a client, for call minutes and texts, and the use of each, charged once per call or text; the dialer checks them (and, for minutes, the plan's allowance) before a call or text and charges the lead's team and the person after it, whoever made it, including a takeover (D120, D122); the owner and admins set team and client budgets and anyone's limit, a team's lead sets limits for their team's people (D121, D135); past a budget the call or text is refused with what to do, and the person asks for more, which raising the budget answers; replies from leads are never charged (D123). **Since built:** the lead's client in the charge (step 23), AI use (D323, D372, step 26), and skip tracing counted the same way, against the plan's skip tracing credits (CRM-07, D218, D221). **Left:** running skip tracing itself and who may (D221, DAT-04), the import showing the cost before it starts (D218), screens for budgets and requests | 20 |
| 23 | Clients: every list and lead marked with its client and who supplied it, the "own business" client, the client's view (reports, shared leads, conversation, usage and cost), teams working for several clients. *How client access and sharing work today in the core service has not been read for this.* **Part A built 2026-11-18 (CRM, imports, dialer):** clients kept by the owner and admins, with every agency's built-in "own business" (stored as no client); a list carries its client and who supplied it, and every lead its list's client (D126); a client's people (client-role members linked to the client, one main contact) see the leads the agency shared with their client, and their client's figures (leads by stage, calls, deals and their total value) with no names or numbers (D127, D281, D134); teams marked as working for clients (D128); two clients' leads never merge, and an import compares a list only with its own client's leads (D133, D223); a lead's use is charged to its client's budget too (D135). **Part B built 2026-11-18:** a call (its recording) and a deal (its figures) reach the client only when shared one by one (D136, D281); a list goes to its client for approval, the client approves or asks for changes, and when the client requires approval its leads are not called or texted until then (D138); the owner and admins see quietly that a number is also a lead under another client (D133). **CRM-06 part A built:** the client's main contact invites and removes their own colleagues, who see the same client view (D134), and a client of two agencies sees only each one's own work (D246). **CRM-06 part B built:** each client has one conversation with the agency, always with the owner, admins and the client's people, and the managers and agents the owner or an admin adds (D137). **CRM-06 part C built:** partners see only the leads shared with them and talk with the agency in each lead's partner thread, apart from the client's thread (D245, D255). **Left:** the calling script in the approval (with scripts, step 26), a client leaving (D132, lawyer), branding (D172), and the client's screens (D330) | 20 |
| 24 | AI limits: the assistant and call helpers reach only what the person can, outside AIs confirm risky steps inside Caller Whale, and nothing spends money without the person. *The assistant and MCP services have not been read for this.* **Built 2026-11-18:** an outside AI connected through MCP can be given a new permission, team:manage, to see the people and teams of the agencies the person runs and to ask to invite, remove, change roles, delete a team or cancel an invitation; each request waits on the person's Dashboard ("Your AI asks to") and, confirmed, is done as them with their rights and second step at that moment; refused or after a day, nothing happens (D130). Paying, plans, seats and budgets cannot be asked for at all, and an AI's connection reaches nothing else (D131). The website assistant asks its AI router only for providers that neither keep nor train on what is sent (D321). The in-app assistant has no access to agency data yet, so D129 holds; it must be kept to the person's rights when it gets some (step 26) | 11 |
| 25 | "Do not call": the three kinds, Caller Whale's own database learning from every agency, confirmation for registry numbers, the record of who marked what, staff review and removal. **Built 2026-11-18 (CRM and dialer, server):** blocks belong to a number, never to a lead's other numbers (D357); the agency's block list for a number that asked this agency to stop, every client, team and later import included, lifted only by the owner or an admin with a reason (D139, D207, D113); Caller Whale's database for "no calls from anyone" confirmed by the agent and for complainers once a second agency reports them or staff confirm, never registry numbers (D139, D351, D363); the record of who marked what, staff confirming and removing with the reason kept, agencies asking for a review, and anyone marking more than 20 numbers a day shown to staff (D141); opt-out replies blocking at once by what they say, texts, calls or both (D207, D209), and a "stop" inside a sentence waiting for the agent's choice, which is kept (D208); consent per agency, client and number (D353, D356, D366), from a reply, a form, the agent on a call (with the call linked, D354) or the agency for a list (D355), confirmed again after 6 months without contact (D358). **Left:** the AI's reading of replies and call captions (D352, with step 26), registry checks through each agency's own access and its cost (D274, D275, lawyer), US-only numbers at import (D272, D273), the CRM screens, and the opt-out word list for the lawyer. **Since built, to review:** the staff's review of shared numbers | 20 |
| 26 | Scripts per client with a team's own version, the AI's suggestions per lead learned from earlier calls, and call review with feedback. *Read 2026-11-18: no captions or call-helper code exists yet; the assistant service is only the website's helper chat.* **Part A built 2026-11-18 (CRM, server):** scripts per client written by the owner, admins and the leads of teams working for that client, a team's own version by its leads, the lead's script picked by team then client, agents read only (D142); call review against the agency's checklist by the team's leads and deputies, admins and the owner, never one's own call, with the agent's own scores and the team's averages (D143); the owner's switch for the AI's call suggestions and required captions, a team's leads switching suggestions off for the team, and a person hiding them on their own screen (D148). **Part B built 2026-11-18 (dialer, against its simulator):** captions on answered calls when the agency requires them or the AI's suggestions are on, pausing with the recording, English (D148, D277, D285); each line read for a callback with its time inside calling hours (D359), agreeing to meet (D360, booking itself with step 28), an opt-out for this agency or for anyone as advice the agent confirms (D352, D351), and asked about price, selling soon or another buyer, never mood (D362); the outcome pre-selected for the wrap-up (D361); the lead's earlier signals for the next call, inside the agency only (D142, D146); the agency's keeping time for captions and recordings (D147, the limit for the lawyer). The reading is word rules for now. **Left:** captions on incoming calls (the lead is known only after the answer), Spanish, the agent's own words in captions; **Part C built 2026-11-18 (assistant, CRM, dialer, billing; server):** the in-app assistant summarises a lead's history, drafts texts and emails for the agent to edit and send (never to a blocked number, never sent by itself), summarises a call from its captions with a suggested outcome to confirm, and answers "how do I" questions (D320); only what the person may see goes, without phone, email or address, through providers that neither keep nor train on it (D321); what the person asks is not kept, only what they save becomes a note (D322); each use is charged in billing as "ai", about a lead to its team and client, otherwise to the person, within budgets and a daily cap of 200 per person (D323, D372); it learns from no one's data (D146). **Left:** the screens; Spanish (D285); the AI reading captions live instead of word rules; the owner sets AGENT_TOKEN, ASSISTANT_* and crm-core's BILLING_* in Coolify | 21, 23 |
| 27 | Commission tracking, optional per agency (if it can be built). **Built 2026-11-18 (CRM, server):** off until the owner switches it on; the owner's rules per role or per person, a fixed amount per appointment set (a call logged "Transfer") and a percentage of a won deal (its fee, else its amount), with the agency's split giving the caller who set it up part of the closer's commission; the owner overrides any figure with a reason; each person sees their own earnings, the owner and admins everyone's; nothing is paid (D144, D149). **Left:** the screen; appointments booked through the calendar count once step 28 builds booking | 20 |
| 28 | Pipeline stages per agency and client; closers' availability, booking by callers, ranges set by managers; deal credit by role; Google Calendar per account (busy times read, appointments written, no lead details in events, removed on leaving). *Read 2026-11-18: deal stages were a fixed list, and there was no calendar code.* **Part A built 2026-11-18 (CRM, server):** the agency's and a client's open stages set by the owner or an admin, ending in Closed won and Closed lost (D154); a closer's weekly hours set by them or their team's leads, inside the range the leads allow (D156); the team's free slots for its callers, booking one as an appointment task on the closer's list, one slot never taken twice (D155); a won deal credited to its caller and closer with team and client, which commissions now read (D157); the won lead marked Closed / Won, out of the calling queues (D283). Already true: deal figures only for those with the finance right (D280). **Part B built 2026-11-18 (CRM and gateway, against a stand-in Google):** each person connects their own Google Calendar with only two permissions, busy times and a calendar of Caller Whale's own (D158); busy times are not offered as slots; a booking becomes an event with the time and a link that opens the lead in the right agency, never the lead's name or number (D159); cancelling removes it; handing a person's work on moves their coming appointments and events to whoever takes it, and disconnecting removes them and revokes access (D160). **Left:** the owner creates the Google Cloud app and Google verifies it (the app-created-calendar permission is sensitive); a removed person's events are moved when their work is handed on, not at the moment they are removed; the closer joining the call to choose a time (D155) and the booking panel opening from captions (D360) come with the screens | 20, 23 |
| 29 | Email from the agency's or a client's sending domain, with replies returning to the lead's record. *Read 2026-11-18: the notification service sends only Caller Whale's own mail by SMTP; the feature docs chose Amazon SES.* **Built 2026-11-18 (CRM and gateway, against a stand-in SES and SNS):** sending domains for the agency and each client, added by the owner or an admin with their DNS records and checked before use, one agency per domain (D161); email to a lead only from the client's or the agency's verified domain, never a personal mailbox (D319); every email carries the agency's postal address and an unsubscribe link with one-click unsubscribe, which blocks the address for the agency (D317); link clicks recorded on the lead, opens never (D316); replies to a Caller Whale reply address, delivered by SES through a signed SNS message onto the lead's record, and one left 15 minutes tells the team's leads with a task (D318). **CRM-10 built:** the agency's own wait time for replies, an HTML version of every email, and SES's bounces and complaints stopping email to the address and raising the agency's steps by its rates (D269). **Left:** the owner's SES setup (login, leaving the sandbox, the reply domain's MX, the SNS topic, the configuration set for bounces and complaints); the screens | 23 |
| 30 | Protecting an agency's leads: who can export, masked phone numbers for agents, a warning and slow-down on unusual access, and a record of who opened each lead. *Honest limit: a number an agent may call can still be written down by hand.* **Built 2026-11-18 (CRM, server):** exports by the owner and admins, by team leads for their own teams only when the owner allows it, never by agents, each recorded with who, what and when (D162); agents see only the last four digits everywhere the CRM sends a number, calls included, the owner showing full numbers per team, team leads, deputies, admins and the owner always seeing them (D163); far more opening or paging than a person's usual records an alert for the owner and admins and slows that person for 30 minutes, blocking nothing (D164); who opened each lead and when, kept for the agency's chosen time (D165); what a removed person opened and exported recently (D264). **Left:** the screens, telling the owner and admins about an alert as a notification. **Since built, to review:** the call button that dials through the dialer (it needs the phone's address) | 20 |
| 31 | First setup for a new agency (guided, skippable, with a checklist), a walk-through per role, and agency material that managers assign. *Read 2026-11-18: the "learning" service is what Caller Whale learns from imports, unrelated to the agency's material.* **Built 2026-11-18 (CRM, server):** the owner's setup checklist (name, hours, first team, first client or own business, invites, authenticator, the agreement), each step skippable and finished later, with what the CRM sees counted by itself (D170); the data processing agreement accepted by the owner in its current version and kept (D308, text for the lawyer); a walk-through per role, once per agency (D173); the agency's own material, added by the owner and admins or a team lead for their team, assigned to people they manage, finished and followed (D173). Already true: the sample agency in the browser on made-up data (D313, D315). **Left:** no calling, texting or importing before the plan is paid and the carrier check passes (D314) comes with the carrier check in step 39; the guided screens and the walk-throughs' content | 11, 23 |
| 32 | Overviews by role (owner: what needs them today; team lead: their team right now), scheduled report emails with totals only, reports in the agency's time zone. *Read 2026-11-18: the team statistics already counted days in the agency's time zone.* **Built 2026-11-18 (CRM, dialer, notification service; server):** the owner's overview opens with what needs them today, then today's results (D225); a team lead's with their team now, with who is available and unanswered texts from the dialer (D226); weekly or monthly report emails with totals only and a link to the details, to the maker or a client's people (D227, D281); every period in the agency's time zone (D228); each member's last active day and days active this month (D267). **CRM-12 built:** budgets running low and number health come from the dialer's card (`GET /api/v1/overview/card`), seat requests and blocked invitations from the sign-in service's (`GET /v1/orgs/{org}/overview-card`); the dashboard puts them beside this overview. **Left:** the screens | 20, 22, 23 |
| 33 | Keys for outside tools (limited, switchable, recorded, never spending) and outgoing events with no lead details. *Read 2026-11-18: the gateway checks Caller Whale sign-ins itself, so tool keys go through a route it lets through and the CRM checks them.* **Built 2026-11-18 (CRM and gateway, server):** keys made by the owner or an admin for one tool, limited to adding leads into one team and list and reading leads or deals there, shown once and kept as a hash, switchable, every use recorded, stopped when their maker loses the right, never reaching anything that spends (D233); events (a lead booked, a deal won) sent to the owner's https address with only the event, ids and the time, signed, public addresses only, retried and then given up (D234). **Left:** more events and scopes as tools need them, and the screens | 23, 24 |
| 34 | Public status page, outage banner and owner emails; the breach notice process (a written procedure as much as code). **Built 2026-11-18 (auth, notification service, website, gateway):** a public status page for sign-in, the CRM, calls, texts, chats and email, from staff incidents and optional automatic checks; a banner on every page while something is wrong; emails to people who chose them when an incident opens and ends (D235); breach notices emailed to each affected agency's owner with what happened and what to do, and whether each went within 72 hours, written into the breach response plan (D236). **Left:** the CRM web app's own banner (it can read the same status), and the lawyer's part of the plan. **Since built, to review:** the staff screen for incidents and notices | - |
| 35 | Sign-in with Google, Microsoft and Apple; an agency requiring an authenticator for everyone; recovery needing the email link and a second proof; seeing and ending sessions, including an owner ending a member's. *Read 2026-11-18: Google and Apple sign-in, linking while signed in, the authenticator, recovery codes and a person's own device list already existed.* **Part A built 2026-11-18 (auth, authz, notification service, website):** the owner requires the authenticator of everyone, enforced in every grant (D238); a password reset needs the email link and the authenticator or a recovery code, and someone who lost both is checked by support after a 7-day wait (D239); the owner or an admin signs out every session of a member, an admin never the owner (D240); a new device emails the person with a "This wasn't me" link that ends it and starts a reset (D242); each agency's idle limit, 8 hours by default, the shortest when someone is in several, never during a call (D244). Already true: a person's own devices and ending them (D240), Google and Apple linked only while signed in (D237, D241). **Part B built 2026-11-18 (auth, authz, gateway, website):** Microsoft sign-in and linking through Firebase's own flow, shown once it is on in Firebase (D237); the owner limits the agency's members to chosen countries and office networks, kept in authz and checked by the gateway on every request inside the agency against Cloudflare's country and the real address, the owner never limited so the agency stays reachable (D243). **CRM-15 built:** the apps send `idle_seconds` (from the last touch in any tab) and `on_call` with each refresh, and a new device also gets an in-app notification beside the email. **Left:** nothing on the server | 11 |
| 36 | Website forms per client: link or embed, submissions become leads in a chosen team, block-list check, consent recorded. *For the lawyer: the consent wording.* **Built 2026-11-18 (CRM and gateway, server):** the owner or an admin makes a form for a client (or the agency's own business) and a team, as a link or an embed limited to the sites they name; each send becomes an unassigned lead of that client in that team, checked against the agency's and Caller Whale's block lists (a blocked number comes in as do-not-call, flagged), with the consent tick and its exact words kept; a ticked consent lets the dialer text that number for that client only (D247, D353, D366); robots and floods are turned away. **CRM-13 built:** a notice to the team's leads when a form lead arrives (it waits in the team's unassigned leads; the owner and admins when there is no team lead). **Left:** the screens and the lawyer's consent wording (a draft is in place) | 23, 25 |
| 37 | Sending a lead to another agency: owner or admin sends and accepts, contact details and a note travel, the sender keeps a closed copy and sees the outcome, blocks travel with it. **Built 2026-11-18 (CRM, server):** the owner or an admin finds the other agency by its owner's Name#tag and sends a lead with a note, confirming the person agreed to be passed on (kept with the date); only contact details and the note travel (D249, D373); the sender's lead closes as "Sent to"; the receiver's owner or an admin accepts it into a team and client, or declines with a reason, which reopens the sender's lead (D252); the sender's blocks come along locked (D251); a referral fee one side notes and the other agrees is reminded to both owners when the deal is won (D253); the close is told to the sender only when both agree (D250). **CRM-14 built:** a notice to the receiving owner and admins when a lead arrives. **Left:** the screens and the lawyer's wording for the passing-on consent (D254) | 20, 25 |
| 38 | Files on leads: upload by whoever holds the lead, sharing by team leads and above, scanning, size and type limits, storage against the plan, tracked shared links that expire. *No file storage exists for leads yet as far as this plan has read.* **Built 2026-11-18 (CRM, billing, gateway, server):** the CRM already kept files on leads (`lead_files`, 10 MB); now whoever can edit the lead uploads PDF, Word, Excel or photos up to 25 MB whose content matches the type, each scanned by ClamAV before anyone opens it (D257); only the owner, admins and the lead's team leads share a file with the lead's clients or by a link for 1 to 30 days, every share recorded and withdrawable, every opening recorded (D256, D258); storage counts against a new plan limit, `file_storage_mb` (trial 100 MB, Solo 2 GB, Duo 4 GB, Team 6 GB, Pro 15 GB; confirmed by the owner 2026-11-18; extra storage priced later, D289). **Left:** the screens, the ClamAV container, and pricing extra storage | 23 |
| 39 | Carrier registration per agency (10DLC brand and campaign), calling and texting opened only after approval, agency complaint and opt-out rates with warn-limit-suspend, the staff view across agencies. *The dialer and SMS provider's registration API has not been read; carrier approval takes days to weeks and is outside our control.* **Built 2026-11-18 (dialer, CRM, import worker, server):** Telnyx's 10DLC API was read; the owner enters the business and submits; the brand, then the campaign, then the agency's texting numbers follow, by Telnyx's webhooks and a 10-minute check. "Carrier check" in D314 is read as: calling and importing open when the brand is verified, texting when the campaign is provisioned (the plan being paid is already authz's check). Opt-out and complaint rates over 30 days warn, then limit, then suspend texting, one step a day at most; each step is kept, reaches the owner as a task, can be appealed once, and a suspension ends only when staff clear it. Only the platform owner or cofounder with a second step see every agency's rates (D271). **Left:** the screens, the lawyer's campaign wording, tuning the lines with real traffic, and turning the CRM's import check on (P-5) | 21 |
| 40 | Help and feedback: help pages, a support conversation for owners and admins, "What's new" notes by role, early features owners can opt into, a feedback button that attaches the page and version but no lead data. **Built 2026-11-18 (auth, authz, notifications, website):** searchable help pages at /help; owners and admins write to support from the dashboard and members are sent to their owner; staff answer from their dashboard and the opener is emailed; staff write "What's new" notes by role and by switch, each seen once, owners seeing every note; owners switch early features on (today the new team rules) with their second step; "Send feedback" on the dashboards sends the note, the page's path without ids and the app version. **Left:** the same feedback button and notes inside the CRM app, more help articles as screens are built | - |
| 41 | Backups and recovery: daily off-server backups of every database kept 30 days, a monthly restore test, restoring a single agency, data location in the terms; a second server planned but not required to open. *The current Coolify backup settings have not been checked for this.* **Built 2026-11-18 (CRM, tools, docs):** [backups-and-recovery](../../../4-history/old-docs/operations/backups-and-recovery.md): daily backups are Coolify's own scheduled backups to an S3 bucket outside the server, kept 30 (owner to set up and confirm); `tools/restore-test.mjs` restores a backup into a throwaway database and checks it, for the monthly test; staff restore one agency from a restored copy after its owner confirms, replacing only that agency's rows, never undoing blocks or deletions on request, and every device starts over; the second server is planned there. **Left:** setting up the backups in Coolify, the first restore test, and naming the server's country in the terms | - |
| 42 | Monitoring and alerts: Grafana checks on sign-in, calls, texts, chats and databases; urgent alerts to the on-call person's phone; the speed targets watched; web app errors collected without personal data. *The current Grafana setup has not been read for this.* **Built 2026-11-18 (monitoring, auth, website, CRM web app, gateway):** 15 Grafana alert rules from the probes and the services' request logs; urgent ones (calls, texts, sign-in, the core services, the public addresses) go by phone push to whoever is on call this week through a small relay, the rest to both and held at night; the speed targets of D302 are rules; browser errors reach the auth log without their text. The gateway now also lets step 40's help routes through (they were missing). **Left:** setting up ntfy and the two settings, checking the rules load in the deployed Grafana, and tuning the lines with real traffic | - |
| 43 | Security: fix the high-severity library weaknesses GitHub reports (before step 1), the cross-agency tests run on every change, a written way to change each secret with a yearly change, a monthly update review, and one outside security test before opening. **Built 2026-11-18 (libraries, CRM, dialer, Dependabot, docs):** [security-upkeep](../../../4-history/old-docs/operations/security-upkeep.md): GitHub's alerts fixed (dnspython, happy-dom, minimatch, glob, fast-xml-parser), two left with reasons (a withdrawn advisory, and glib waiting for the desktop upgrade); tests that act as another agency on every CRM and dialer route with every id of the first, and fail when a table holds agencies' rows without row security, run on every change; Dependabot monthly over every service, with the review written down; how to change each kind of secret, yearly; what the outside tester checks. **Left:** booking the outside security test, dismissing the withdrawn alert on GitHub, and the glib fix with the desktop upgrade | - |
| 44 | Data requests from leads: the owner enters a request, Caller Whale finds every record about that person in the agency, exports or deletes it, blocks the number if asked, and records it. **Built 2026-11-18 (CRM, dialer, server):** the owner or an admin enters the request with the person's number and email and the day they asked; every lead with them (also among other contacts) and everything kept on those leads is found; an export is one file; a deletion, by the owner with the second step, removes it all and leaves only the number blocked and the email unsubscribed as "deleted on request" (D367); the dialer then removes its calls and texts with the number; the request keeps its dates without the name. **Left:** the screens, and the lawyer's wording for what is sent to the person (W-8) | 20, 23 |
| 45 | Shared learning by agreement: the owner's separate agreement, each client's agreement, the check that leads were told, removal of personal details with a check, the AI discount, withdrawal. *Needs the lawyer before any data is used.* **Built 2026-11-18 (CRM, billing, server), switched off:** what is learned is counts only (how often calls reach people by hour of the week and by attempt), so no personal detail is ever taken, and a check refuses anything else; the owner's separate agreement with the second step, each client's own agreement, staff's check of the agency's notice to leads, and `SHARED_LEARNING=on` must all hold; agencies see figures only where three agencies make them up; the AI discount (20% for now) follows the agreement in billing; withdrawing stops new counts and the discount, and keeps what was learned. **CRM-17 built:** the assistant's lead summary uses the shared figures (best hours, the next attempt's reach rate) while the switch is on. **Left:** the lawyer's agreement text and notice guidance (W-9), the discount's final size with the AI price, and the screens | 26 |
| 46 | Safety and protection: copy the local-only files to a safe place (D386); record every branch's commit and tag `main`; fix the red restore test; one CI workflow that always runs, with a job for every deployed part through a reusable per-service workflow (D377, D378); CODEOWNERS and a ruleset on `main` requiring the CI summary (D376); the publish script refuses a commit whose checks are not green. Build caches stay until the owner says (D387). *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* **Built 2026-11-19:** the local-only files copied out and the caches deleted (owner's approval); the tag `before-reorganisation-2026-11-19` and every branch's commit recorded in 09; the restore test reads the login without its password; `ci.yml` always runs, tests every deployed part (services through the shared `service-check.yml`) and ends in **CI summary**; the old path-filtered workflows went; CODEOWNERS; a ruleset on `main` (pull request and CI summary, no bypass); the publish script refuses a commit whose CI summary has not passed; changes now arrive by pull request (AGENTS.md). The desktop apps and the engine they ship have their own workflows (`desktop.yml`, `older-app.yml`) that show on a pull request but do not block `main` (owner, 2026-11-19); the publish script refreshes `desktop-app-production` and `skip-engine-production` only from a commit where **Desktop summary** passed. | - |
| 47 | **Built 2026-11-19 (private images, built from the branches' files, see 09).** Images built in CI beside the branches: on `main`, build each service's existing Dockerfile, push it to the GitHub container registry tagged with the commit, record its provenance, and print its digest (D379). Coolify does not change yet. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 46 |
| 48 | Coolify moves to images, one resource at a time: each becomes a Docker Image application pinned by digest, each server logs in to the registry once, deploys run through the deploy webhook after the push and wait for the "production" environment's approval (D379, D381). Order: alert-relay and grafana-proxy, learning, mcp, assistant, notifications, live, billing, authz, auth, crm-core, messaging, dialer-sms, importing-lists, the gateway last. Each moved part leaves `production.json`, and its branch is retired (D380). *Needs the owner in Coolify (Cloudflare's check).* **Part 1 built 2026-11-19 (monitoring):** in `deploy/grafana/compose.yml`, grafana-proxy and alert-relay run `${CW_GRAFANA_PROXY_IMAGE}` and `${CW_ALERT_RELAY_IMAGE}` (images by digest) instead of building on the server; `compose.local.yml` builds them locally. An image with a `deploy` entry in `production.json` (the Coolify application and setting) leaves a record when it is pushed; the Images workflow then waits for the "production" environment, writes each digest into its Coolify setting and redeploys the application once (`tools/coolify-deploy.mjs`). Both settings were set by hand in Coolify to the images of `bbd67b42`. The monitoring branch stays: it still carries the compose file and the other monitoring images. **Part 2 (every other app) is a checklist for the owner:** [coolify-image-swap.md](../../../4-history/old-docs/history/plans/coolify-image-swap.md); each app becomes a Docker Image app beside the old one (Coolify cannot convert a Git app), the owner copies its secrets, and Claude adds its `deploy` entry. **Part 2 done 2026-11-20:** every app in Coolify is a Docker Image app pinned by digest, and every image that runs on its own has a `deploy` entry, so each new image deploys after the "production" approval. Billing still restarts until the short `core-api=` token leaves `BILLING_TOKENS` (it was down before the move too). The production branches stay for now: the images are built from their exported files, and old branches are retired after review in step 54. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 47 |
| 49 | npm workspaces: a root `package.json` over `apps/*` and `packages/*`; the calendar, auth client and error reporter become `@callerwhale/*` packages; their copies, sync scripts and copy tests go (D383). **Built 2026-11-20:** the root `package.json` makes `packages/*`, the CRM app and the website npm workspaces with one `package-lock.json` (and the CRM's `.npmrc`) at the root; `packages/calendar`, `packages/auth-client` (with the human check and their types) and `packages/error-report` (one JavaScript file with types, replacing the CRM's `.js` and the website's `.ts`) are `@callerwhale/*` packages, and both sync scripts, every copy and the copy tests are gone. The two Dockerfiles build from the repository root with a `Dockerfile.dockerignore` each and `npm ci --workspace <app>`; the website, CRM web app and desktop branches now keep the repository layout so they carry the workspace (`base: ""`, `rust: "Caller Whale CRM"`). CI, the desktop and release workflows install once at the root; Dependabot and npm audit read the root lock file. The older desktop app (`apps/lists-desktop`) is not a workspace yet: its calendar is now its own copy until step 53 moves or archives it. Not verified: the Vercel demo, whose `npm ci` in the app folder works only if Vercel uploads the whole repository. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 46 |
| 50 | Shared Go modules: `packages/go/authverify` and `packages/go/runtimelog`; each service requires them; the token copies and the runtime-log injection go (D383). **Built 2026-11-21, with step 51 in one change:** `packages/go/authverify` (module `callerwhale/authverify`, with `authverifytest` for the services' tests) and `packages/go/runtimelog` (module `callerwhale/runtimelog`: the request logger `LogHTTP`, and the log wrapper in `cmd/callerwhale-log`). Their names became exported (`Claims`, `Keyset`, `NewKeyset`, `Verify`; renamed with gopls, so every use site changed with them). The gateway, crm-core, messaging and dialer-sms import authverify; auth, authz, gateway, grafana-proxy, notifications and dialer-sms import runtimelog, each through a `replace ../../packages/go/...` line in its `go.mod`. The 14 copies, `tools/auth-verify/sync.mjs` and the publish step that wrote the wrapper into every branch are gone; every Dockerfile builds the wrapper from `packages/go/runtimelog`. The scaffolds keep a generated copy until step 54. `tools/check-timeouts.mjs` (in CI) found two outgoing calls without a timeout, mcp's client and auth's avatar download, now 10 s and 6 s (D389). *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 46 |
| 51 | Services move to `services/<name>` (D382). By now Coolify deploys images, so no Coolify path depends on these folders. **Built 2026-11-21, with step 50:** the 15 deployed services are in `services/<name>`; `features/dialer-sms` and `features/importing-lists` moved up a level. The six scaffolds stay in `scaffolds/` until step 54. Every service Dockerfile builds from the repository root with its own `Dockerfile.dockerignore`, and each backend production branch now keeps the repository layout and carries `packages/go`. Image names are unchanged, so nothing changed in Coolify. A committed `messaging.exe` was removed and `*.exe` is ignored. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 48, 50 |
| 52 | Apps and desktop move to `apps/crm`, `apps/crm-desktop`, `apps/crm-web`, `apps/website`; one Rust workspace at the root; the engine tried as a Tauri sidecar (D388). **Built 2026-11-20, before steps 50 and 51:** Dependabot could not update the npm workspace while its folders had spaces (it passes `--workspace=Caller Whale CRM/...` unquoted). The four apps are in `apps/`, the eight desktop feature crates in `crates/desktop-features/`, and the root `Cargo.toml` is one workspace for the window and those crates. Its `Cargo.lock` merges the two old lock files, so the window keeps the versions it shipped with (Tauri 2.12.4). The scaffold crates keep their own small workspace in `Caller Whale CRM/` until step 54: one of them is also named `callerwhale-crm`, and renaming the window would rename the installer and its updates. The npm workspaces are `apps/*` and `packages/*`. The `.env*`, `.vercel/` and generated-folder ignore rules moved to the root `.gitignore` in the same commit (D386). `scripts/tauri.mjs` now finds the Tauri CLI where npm workspaces install it. The engine stays a bundled resource: the sidecar needs a test release build first (owner, 2026-11-20). **Yours:** set the Vercel demo's Root Directory to `apps/crm`. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 49 |
| 53 | The engine moves to `engines/skip-engine` with its own `pyproject.toml` and lock file (D383); the older desktop app moves to `apps/lists-desktop` or is archived. **Built 2026-11-21, with step 54 in one change:** `service/` is `engines/skip-engine/` (the desktop window, its packaging, the CRM's engine bridge and tests, and the release and CI workflows point there). The older desktop app moved to `apps/lists-desktop` (owner, 2026-11-21: move, not archive); it keeps its own lock file, so the npm workspaces now list `apps/crm` and `apps/website` by name, and the root Rust workspace excludes `apps/lists-desktop/src-tauri`. **Not done:** the engine's own `pyproject.toml` and lock file; it still installs from `requirements.txt` (a tooling change, kept out of this move). *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 52 |
| 54 | Scaffolds to `scaffolds/` and out of the production compose (D384); `env/` moves in the same commit as its ignore rules (D386); Kubernetes kept as history and Coolify notes written (D385); docs moved; the empty `Caller Whale CRM/` removed; `AGENTS.md` changes from "publish the production branches" to "images build in CI"; old branches retired after review (D380). **Built 2026-11-21, with step 53:** the six scaffolds are in `scaffolds/` with their own Cargo workspace (`scaffolds/Cargo.toml`, built with `scaffolds/` as the context) and are out of the local compose file and its gateway upstreams (D384). `contracts/`, `env/` (its ignore rules moved to the root `.gitignore` in the same commit, D386), `tools/`, `deploy/` (`monitoring/` was `deploy/grafana`, `compose/compose.yml`, `coolify-pull/`, `k8s/` was `infra/k8s`) and `docs/` (with `design/notes/` from "Design notes", `product/`, `history/` and `assets/` for the screenshots and ER diagrams) are at the root, and `Caller Whale CRM/` is gone. The tools now treat the repository root as their root; the Monitoring branch still has `deploy/grafana` where Coolify reads its compose file (`{"from", "to"}` path entries). `AGENTS.md` names the new tool path. **Still to decide by the owner:** retiring the production branches, which no longer feed Coolify (the images build from `main`), and with them the publish step in `AGENTS.md` (D380); deleting the ignored build leftovers `Caller Whale CRM/target/` (240 MB) and `Turf/` (D387). **Not done:** a note per Coolify app in `deploy/coolify/`. *(See [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md).)* | 51, 52, 53 |

Each step ships on its own, with its tests, and is checked in the web app before the next starts.

#### Order of work

The step numbers above are names, not the order. The order is:

0. Before step 1: the high-severity library fixes from step 43. The cross-agency tests grow with each step; the outside test comes last, before opening.
1. Steps 1 and 2: the invitation fixes.
2. Step 11: teams and roles, then step 3 (invitations that carry teams and roles), step 20 (leads and teams), step 12 (hand-on) and step 16 (team chats, directory, record).
3. Step 4: the name tag and settings, with step 15.
4. Step 5: the web cache.
5. Steps 6, 7, 8 and 14: personal chats and notifications, once step 9 (the lawyer's text) is ready.
6. Steps 13, 17, 18 and 19: ownership, solo upgrade, plan effects and support access, after the billing service has been read.
7. Step 10: lead threads, with the SMS stage.
8. Steps 21 and 22: numbers (D395), live calls and budgets, with the calling and SMS stage, after the dialer and billing services have been read.
9. Steps 23, 24 and 25: clients, AI limits and "do not call", after step 20.
10. Steps 26 and 27: scripts, AI suggestions, call review and commission, last.
11. Steps 28 and 29: pipeline, appointments, Google Calendar and email sending, after step 23.
12. Step 30: protecting leads, straight after step 20, since it guards the same data.
13. Step 31: first setup and walk-throughs, last, once the screens they describe exist.
14. Step 32: overviews and reports, once the things they count exist.
15. Steps 33 and 34: integrations, the status page and the breach procedure. Step 34 can be done at any time; it must exist before opening.
16. Step 35: sign-in options and sessions, alongside step 15.
17. Steps 36 and 37: website forms and sending leads between agencies, after steps 23 and 25.
18. Step 38: files on leads, with or after step 23.
19. Step 39: carrier registration and agency policing, before any real agency texts. Like the lawyer and Google, carrier approval takes calendar time, so it should start early.
20. Step 40: help and feedback. The feedback button and "What's new" notes are worth building early, since they help the owner and testers try every later step.
21. Step 41: backups and recovery. The daily off-server backup and the restore test should exist before any real agency's data is on the server; the second server can follow.
22. Step 42: monitoring and alerts, before any real agency depends on the service, alongside step 41.
23. Step 44: the data request tool, with the lawyer's text, before opening.
24. Step 45: shared learning by agreement, last of the AI steps, after the lawyer's review.
25. Steps 46 to 54: the repository and releases (D375 to D388). Step 46 (protection, CI for every part, the red check fixed) comes first, now; steps 47 and 48 (images built in CI, Coolify moving to them) before any real agency's data is on the server; the moves (49 to 54) one at a time after that.

Every step goes out behind its own switch (D104) and is tried by the owner before it is on for everyone (D107).

### Contradictions settled

Found in two reviews on 2026-11-17 and settled by the owner the same day. The plan was wrapped up after the second (D374). Replaced decisions are marked in place ("Replaced by"): D28 by D200, D113 by D139, D189 by D194.

1. **Agencies blind to each other (D265):** settled by D349. Blind for leads, people and work; the do-not-call database and opt-in shared learning are the two stated exceptions.
2. **Important announcements vs quiet hours (D74):** settled by D350. Important announcements break through quiet hours and category settings.
3. **Strong refusals (D209):** settled by D351. A refusal to one agency blocks that agency; only a clear "from anyone" statement, confirmed by the agent, goes platform-wide. D352 adds automatic detection in captions, texts and emails, with a confirmation button for the agent.
4. **Registry numbers in the shared database (D140 vs D274):** settled by D363. Registry numbers stay per agency.
5. **Export while unpaid (D205 vs D266):** settled by D364. The owner can always export.
6. **Suspension after a smaller plan (D81 vs D26):** settled by D365. Held like any suspension.
7. **Consent per agency or per client (D356 vs D223):** settled by D366. Per client within the agency; consent never travels to another agency (D373).
8. **Invitation link without an account (D47 vs D328, D329):** settled by D368. The CRM sends the person to sign-up and back.

Gaps filled in the same review: erasure keeps only the blocked number (D367), researchers invited by team leads and the dearer seat (D369), deleted data leaves backups within 30 days (D370), email visible to owner, admins and own team leads (D371), help questions charged to the general allowance (D372).

### Open questions

1. For the lawyer: message retention after account deletion, report copies, and the terms forbidding lead data in personal chats.
2. D142: how the AI learns from captions (where it may be used is decided, D146).
3. D144: whether commission tracking can be built.
4. Step 53: keep the older desktop app (`apps/lists-desktop`) as its own product, or archive it.
5. D375: whether the repository goes private before the first real agency.

### Not verified

- The exact words on the Members screen for creating a team.
- The sign-up path for an invited person with no account yet.
- The platform-staff invitation flow.
- *Answered:* the old token invitation path has no server handler (D336).
- How the Dashboard's workspace picker behaves with several agencies.
- How the core service decides which team may see a lead (needed for Part 6).
- The billing service, the dialer service, the import service, the assistant and MCP services, and the existing do-not-call code, each for the parts of this plan that touch them.

### Every decision

388 decisions. Each row links to the file that holds it.

| # | Decision | File |
| --- | --- | --- |
| D1 | One person can belong to several agencies. This is a supported case. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D2 | A person's name, email and other profile details are one profile, shared with every agency they are in. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D3 | A personal phone number is shown only if the person chooses to: a setting next to authentication. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D4 | The web cache refreshes automatically; a manual reload stays as a fallback. The cache lives in the open tab only (D194). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D5 | Display names get a `#id` tag so two people never look the same in a search. Everyone normally sees the name without the tag. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D6 | Chats between people need no agency ("personal chats"). Anything with a lead or a real phone number is locked to one agency, and every participant must be in that agency. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D7 | When the person who sent an invitation is removed, the invitation is cancelled and gives no access. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D8 | The extra protections for personal chats (message requests, block, report, limits) are built with them, not later. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D9 | A lead thread is reachable only while the person is working inside that agency's workspace. Being a member is required but not enough: from another agency's workspace or from Personal it is not shown, fetched or stored. The thread belongs to the agency. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D10 | Personal chats are a separate space in the Inbox and live in **their own database**, served by the same messaging service. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D11 | A stranger can be reached only by their full `Name#id`, and their first message is a request the other person accepts. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D12 | Platform staff can read reported messages only (with a few before and after for context). Report copies are kept 90 days. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D13 | Removing an inviter cancels pending invitations only. People who already accepted keep their access. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D14 | The tag is generated automatically and the person can change it. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D15 | A team manager can invite callers and closers into the teams they run. The owner sees every invitation and can withdraw any. *Researchers too: D369.* | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D16 | A lead thread follows the lead: whoever may see the lead may see its thread (the assigned agent, that team's manager, the agency owner). | [03-chats](people-teams-chats-clients/03-chats.md) |
| D17 | In a lead thread one agent sends. The manager and owner read, leave internal notes, and can **take over** to send in the agent's place. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D18 | After a takeover the manager or owner hands control back. The agent can ask for it back; they cannot take it. The lead sees no change. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D19 | A lead moved to another agent or team takes its thread and full history with it. The previous agent loses the thread. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D20 | When an agent leaves or is removed, their lead threads go to the team's manager (to the owner if the team has none). | [03-chats](people-teams-chats-clients/03-chats.md) |
| D21 | A lead's unanswered text waits with the agent; after a time each agency sets (15 minutes by default) the team's manager is told and can take over. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D22 | Platform staff see a member's phone only through the person's own setting. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D23 | An agency owner cannot read the agency's internal chats they are not in. Lead threads are different and always visible to the owner. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D24 | Agency chats cannot be blocked. A member can mute, archive or hide them. Blocking is for personal chats. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D25 | A person can leave an agency at once. Their leads, tasks and threads go to their managers (or the owner), and the owner can then decide where it goes: all of it to one person, or parts to different people. The same choice applies when someone is removed. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D26 | A suspended person's leads and threads are held by their managers, who can read and take over. On restore everything not reassigned returns to the person. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D27 | If an owner's account is closed or disabled, the agency is paused (members read, nobody works) and Caller Whale staff hand it on or close it. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D28 | An active owner can hand the agency to a member. Both confirm with a second step; the old owner becomes a manager or leaves. *Replaced by D200 where they differ: the old owner may also become an admin.* | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D29 | Name and tag changes are limited (for example twice in 30 days). An old `Name#id` is reserved for 90 days so nobody can pose as its last holder. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D30 | New accounts start with: people in my agencies find me by name; anyone else needs my exact `Name#id` and sends a request. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D31 | A blocked person is told ("You cannot message this person"). | [03-chats](people-teams-chats-clients/03-chats.md) |
| D32 | In a shared personal group, a blocker and the blocked both stay; each one's messages are hidden from the other and can be shown on demand. Nobody else is told. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D33 | A block covers personal chats only. Work chats between the same two people in a shared agency continue; the blocker is told this when blocking. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D34 | A block closes every route: direct message, request, search, and being added to a group together. A new account made to get around a block is abuse. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D35 | Unblocking brings the old conversation back. Messages attempted during the block were never delivered and do not appear. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D36 | Personal chats allow what agency chats allow (text, replies, reactions, polls, GIFs, and photos and files when built), minus the lead card and lead location. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D37 | When an account is deleted its messages stay for the others, shown as "Deleted user". Agency chats and lead threads stay with the agency. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D38 | At sign-in a "Keep me signed in" box, ticked by default, remembers the sign-in (D188); unticked, as on a shared device, they are signed out when the tab closes (owner, 2026-11-24: one box instead of two choices). On the web no lead data is ever saved in the browser either way (D194). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D39 | Activity in an agency the person is not working in shows as a badge on the switcher and as a notification in its own category, with no details. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D40 | Notifications have categories: this agency's work, other agencies, personal chats, account and security. The notification screen has Read and Unread tabs. Each person can switch a category off, except account and security. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D41 | Each agency sets how long its invitations stay valid. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D42 | An agency cannot limit or hide its members' personal chats. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D43 | A team can have no manager, one, or several equal managers. Each manager can also name deputies, who can read and take over threads but not invite or change people. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D44 | A caller or closer can be in several teams of one agency and switches the view to the team they want to work in. The switch is a filter, not a lock: alerts for another team's lead still arrive, and opening one switches the view. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D45 | One person can hold several roles in an agency, for example a manager who also closes. One invitation can carry them. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D46 | A seat is one person in one agency, however many teams or roles they have. The same person in two agencies is one seat in each. *Amended by D432: someone who only manages takes no seat.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D47 | An invitation link lets a new person sign up inside it: email filled in and locked, opening the link confirms the email, and they land in the agency. *How it works with the CRM: D368.* | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D48 | When a team has several managers, all of them and their deputies are told about an agent's handed-on threads and unanswered texts. The first to act holds it and the others see who. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D49 | A lead belongs to one team and is assigned to one agent of that team. That team's managers see it; the agent's other teams do not. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D50 | After reviewing a report, staff can warn the person, limit their personal chats for a period, suspend the account, or dismiss. A suspension applies across Caller Whale; each affected agency owner is told the member is suspended, not why. Settled 2026-12-08: the report review's "suspend" covers personal chats only; a whole account is suspended by disabling it on the person's staff page, which tells each agency owner (and tells them again when it is enabled). | [03-chats](people-teams-chats-clients/03-chats.md) |
| D51 | Clients and partners see only the partner threads shared with them inside an agency, and have a Personal space like anyone else. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D52 | Every team gets its own team chat automatically. Managers, deputies and agents join and leave it as they join and leave the team. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D53 | Inside an agency, any member can start a chat with any other member. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D54 | Every member sees who is in the agency, with role and team. Contact details follow each person's own settings. *Email visibility: D371.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D55 | A message can be edited for 15 minutes (marked "edited") and deleted at any time (leaving "Message deleted"). A text already sent to a lead cannot be edited or unsent. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D56 | A removed person can be invited back and starts fresh: nothing assigned, old chats only where they are added again. The owner sees they were a member before. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D57 | A reason for a removal or suspension is optional. If one is written, the person sees it. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D58 | The record of people changes: the owner sees all of it, managers see their teams', each person sees changes made to themselves. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D59 | A solo operator who adds callers upgrades in place: the same workspace becomes an agency and keeps its leads, clients and history. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D60 | Personal chats start with: 20 new people a day, 5 pending requests at a time, 30 messages a minute, groups up to 50 people. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D61 | Reports are reviewed by the platform owner and cofounder only, with a second step, and every look is recorded. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D62 | A deputy can be any member of the agency. Being a deputy shows that team's leads to them. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D63 | A team's managers and the owner name and remove its deputies. The owner sees every change. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D64 | Managers of a team cannot act on each other. Only the owner can. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D65 | Only the owner creates, renames and deletes teams. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D66 | A team can be deleted only when it has no members and no leads. The owner moves them first with the hand-on screen. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D67 | An agent taken out of one of their teams leaves that team's leads and threads with the team; its managers reassign them. The agent keeps their other teams' work. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D68 | The invited person can decline. The sender sees "Declined" and the seat is freed at once. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D69 | One person can own several agencies, each with its own plan, seats, teams and data. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D70 | Handing over ownership completes only after the new owner adds their own payment method. The old owner's card is removed and never charged again. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D71 | A manager inviting with no free seat is blocked and can send the owner a request to add one. Nothing is charged without the owner. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D72 | Agency chats always show read status and online status. In personal chats each person chooses; hiding yours hides others' from you. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D73 | A personal group has an owner (its creator) who can name admins. Owner and admins add and remove people; anyone can leave. Someone added by a person they do not know gets a request first. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D74 | Each agency has an announcements channel with every member in it. Only the owner and managers post; everyone can react. Posts marked important cannot be muted. *Settled by D350.* | [03-chats](people-teams-chats-clients/03-chats.md) |
| D75 | An agency's internal chat messages are kept while the agency exists. Lead threads follow the lead's record and the legal rules for texts. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D76 | Takeover follows rank: owner over manager, manager over deputy, deputy over agent. Control is handed back down the same way. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D77 | If the holder of a taken-over thread does not answer a new text within the agency's wait time, control returns to the agent and both are told. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D78 | An agent in several teams opens on the last team used, and has an "All my teams" view where each lead is marked with its team. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D79 | The owner sets the agency's working hours and time zone. A team can have its own hours. They control the unanswered-text wait. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D80 | When payment fails or the plan ends, a grace period (7 days to start) keeps everything working and warns the owner. After it, members can read but not work and invitations stop, until the owner pays. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D81 | Lowering the plan below the number of members cannot complete until the owner picks who keeps a seat. The others are suspended, not removed, and their work is handed on. *Settled by D365: treated like any suspension.* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D82 | Closing an agency: members lose access at once and are told. The owner can reopen it for 30 days and export the data. Then it is deleted, except what the law requires keeping. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D83 | Caller Whale staff can open an agency's workspace only when its owner allows it, for a set time (24 hours to start). They do not see internal chats, every action is recorded, and the owner can end it early. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D84 | Outside the app, notifications can reach a person by browser notification, by email for important things (invitations, security, an unanswered lead text), and by a daily email digest. Each can be switched off; a person can choose nothing outside the app. A browser notification shows no lead details. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D85 | Each person can set quiet hours. Account and security alerts still come through. Work alerts also pause outside the agency's working hours. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D86 | Agency chats have `@person`, `@team`, `@everyone` and `@managers`. In large groups and announcements only the owner and managers can use `@everyone`. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D87 | People can search message text, only in conversations they belong to and only in the space they are in (one agency, or Personal). Never across agencies. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D88 | Personal chats have automatic protection: someone whose requests are mostly declined or reported is slowed down, then limited until staff review. It works from counts, not from reading messages. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D89 | A person limited or suspended after a report can appeal once. A different reviewer decides (for now, whichever of the owner and cofounder did not make the first decision). | [03-chats](people-teams-chats-clients/03-chats.md) |
| D90 | A link from someone not yet accepted shows a warning before it opens. When files are built, only common safe types are allowed and they are scanned. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D91 | A "My access" page lists every agency the person belongs to with role and teams, pending invitations, signed-in devices, and a Leave button per agency. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D92 | Every invitation shows the agency's name, when it was created, and the owner's full `Name#id`, with a "Report this invitation" button that goes to staff. New agencies need no approval. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D93 | Pending invitations cannot exceed the agency's free seats, and there is a daily cap. A person can block an agency so it can never invite them again, and report it. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D94 | The owner invites any client or partner. A manager can invite a client only to share things belonging to their own teams. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D95 | Managers and deputies must have an authenticator set up, like owners. They are asked for a code at sign-in, not at every action. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D96 | Internal notes in a lead thread are read and written by everyone who can see the thread, and move with it on reassignment. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D97 | An agent can be in at most 5 teams of an agency (a starting number). | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D98 | With several roles, including an agency's custom roles, a person can do what any of their roles allows. A restriction placed on the person always wins over a role. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D99 | A person can download their profile, settings and personal chats. Agency data belongs to the agency and is exported by its owner. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D100 | An owner can name admins. An admin can do everything the owner can with people, teams and settings, but cannot change the plan, hand over or close the agency, or remove the owner. Wherever this plan says "the owner" for people, teams and settings, an admin can too. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D101 | The owner and admins can be assigned leads in any team without being added to it, and then take a seat like anyone who works leads. *Amended by D432: they take one only while they make calls.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D102 | Handing on a person's work covers their leads and lead threads, open tasks and callbacks (due times kept), open deals at their stage, and notes (which stay on the lead). Unsent drafts are discarded. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D103 | The first thing built after the two invitation steps is teams and roles. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D104 | Each step has its own switch: on for the owner's agency first, then for everyone, and off again without a new release if something is wrong. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D105 | Personal chats go live after teams and the name tag, once the lawyer's text is ready. The server's memory is checked before the second database is created. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D106 | Existing people learn about their tag from a one-time note in settings. No email. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D107 | Each step is checked by automatic tests and in the web app, then tried by the owner in their own agency with a second account, before it is switched on for everyone. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D108 | The owner and admins move a lead between any teams. A manager moves a lead only between teams they run. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D109 | A handoff from a caller to a closer stays inside one team. Sending a lead to another team's closer is a team move (D108). | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D110 | An imported list belongs to the team chosen at import. The person importing picks a team they belong to or run; the owner and admins can import into any team. The leads start unassigned in that team. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D111 | Managers and deputies hand out a team's unassigned leads. Each team has a setting for whether its agents may also claim them. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D112 | When the same person or property is imported into a second team, that team sees "This lead already exists in another team" without the details. The owner or an admin chooses which team keeps it, or that both keep their own copy. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D113 | "Do not call" applies to the whole agency: the number is blocked for every team and for future imports. Only the owner or an admin can lift it. *Replaced by D139 where they differ: a "stop" said to one agency stays inside it; registry and "no calls at all" numbers go platform-wide.* | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D114 | A manager who runs several teams gets the same team switch and "All my teams" view as agents (step 11). | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D115 | A manager sees reports for the teams they run. Agency-wide totals and other teams' numbers are for the owner and admins. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D116 | Each team has its own phone numbers, given by the owner or an admin. A team without one uses the agency's default number. *Amended by D395.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D117 | A lead that moves to another team keeps the number it already knows, so replies still arrive. New leads of a team use that team's number. *Amended by D396.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D118 | Call recordings and transcripts are open to the same people as the lead thread, and move with the lead. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D119 | A manager or deputy can join an agent's live call: listen silently, speak only to the agent, or take the call over, by rank as in D76. The agent always sees that someone joined. Whether the lead must be told depends on the law where they are. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D120 | Paid usage (texts, call minutes, skip tracing credits) comes from the agency's allowance. The owner or an admin can give a team a monthly budget; a team without one draws from the pool. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D121 | A manager sets usage limits for their team's agents, within the team's budget. The owner and admins set anyone's. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D122 | A text or call is charged to the team that owns the lead, whoever sends it, including a takeover. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D123 | When a team's budget or a person's limit runs out, paid actions stop for them and they can ask the manager or owner to raise it. Replies from leads still arrive and can be read. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D124 | By default an agent sees only their own leads. Each team can switch on "agents see the whole team's leads", read-only. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D125 | A team's managers can switch on a leaderboard for the team. Without it, each agent sees only their own numbers. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D126 | Every list and lead belongs to a client. A list is marked at import with the client it is for and with who supplied it: the client, or the agency. An agency working only for itself has one built-in "own business" client. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D127 | A client who signs in sees: results and reports for their work (no names or phone numbers), the leads or briefs the agency shared with them, a conversation with the agency, and the usage and cost of their work. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D128 | A team can work for several clients. A lead carries both a team and a client. The team's agents see leads of every client the team works for; a client never sees the agency's other clients. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D129 | The in-app AI assistant reaches exactly what the person can: same agency, same teams, same leads, never more. It works only in the agency the person is currently in and never in personal chats. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D130 | An outside AI (ChatGPT, Claude, Gemini) connected through MCP can read and set things up for a person within that person's own rights. Inviting, removing, changing roles and deleting each need the person's confirmation inside Caller Whale. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D131 | Spending money always needs the person themselves, in Caller Whale. No AI, in-app or outside, can spend, raise a budget or change a plan, and there is no way around it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D132 | When a client stops working with the agency, lists the client supplied are exported to them and removed from the agency after a set time. Lists the agency supplied stay with the agency, no longer marked with that client. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D133 | The same person or property in two clients' lists is two separate records with separate histories. Neither client can learn the other has it. The owner and admins see a quiet marker that it exists twice. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D134 | The agency invites a client's main contact. That person adds and removes their own colleagues, who see the same client view. All are free seats. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D135 | The owner or an admin sets a monthly budget per client. A text or call counts against both the lead's client and the lead's team. The client sees their own usage. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D136 | A client hears a recording or reads a conversation only when the owner, an admin or the lead's team managers share that specific one. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D137 | Each client has one conversation with the people the agency names for them: the owner, admins and chosen managers. Agents are in it only if added. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D138 | The agency can send the calling script and the list summary to the client for approval. Whether approval is required before work starts is a setting per client. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D139 | "Do not call" has three kinds. **Asked this agency to stop:** blocked for that agency, every client and team. **On a registry or a known complainer:** added to Caller Whale's own database for every agency once confirmed (a second agency reports it, or staff check it). **Wants no calls at all:** added to Caller Whale's database for every agency. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D140 | Any number found to be a do-not-call number that is not yet in Caller Whale's database is added to it. The database learns from every agency's work. *Settled by D363: registry numbers stay per agency.* | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D141 | Only Caller Whale staff remove a number from the database. An agency can ask for a review with a reason; each removal is recorded. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D142 | Calling scripts belong to a client, written by the owner, admins or the managers working for that client. A team can keep its own version; agents cannot change scripts. The AI also suggests what to say for each lead, from the lead's data and from earlier calls: captions run in the background of every call, and the AI learns from how the previous calls went to help with the next one. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D143 | A manager or deputy can score a call recording against a short checklist and leave comments. The agent sees their own scores; the team's averages go into the manager's reports. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D144 | Commission tracking, if it can be built, is optional per agency: the owner sets rates and Caller Whale shows what each agent has earned. No payments are made through it. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D145 | The plan is kept in one folder: an index of every decision, and one file per area. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D146 | What the AI learns from an agency's calls is used only inside that agency, and what it learns from one client's calls only for that client's work. Nothing crosses to another agency. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D147 | Each agency sets how long call recordings and captions are kept, inside limits Caller Whale sets after the lawyer's review. Captions used for AI learning are deleted with the recording. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D148 | The owner switches the AI's call suggestions on for the agency, and a team's managers for the team. An agent can hide the suggestions on their own screen, but cannot turn off captions if the agency requires them. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D149 | If commission tracking is built, the owner sets the rules per role or person (for example a fixed amount per appointment for callers and a percentage of the deal for closers, with a split when both worked the lead) and can override any figure. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D150 | When a lead calls back, it rings the agent assigned to that lead. If they are busy or away it rings the team's other available agents, then its managers, then goes to voicemail in the lead's thread. *Replaced by D397.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D151 | Calls and texts are blocked outside the allowed hours in the lead's own time zone. Caller Whale sets the legal window by the lead's location; an agency can make it shorter, never longer. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D152 | Agents have a status: available, on a call (automatic), on a break, off (set by the agent). Inbound calls, unanswered-text alerts and assignments use it, and managers see their team's status. *Amended by D406.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D153 | A callback that comes due while its agent is away stays with the agent, flagged overdue. After the agency's wait time the team's managers and deputies are told and can give that one call to someone else. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D154 | The owner or an admin sets the agency's pipeline stages. A client's work can have its own stages when it needs them. Teams and agents cannot change stages. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D155 | Closers have availability for appointments. A caller of the same team sees the free slots and who is responsible for each, and books one; the closer is notified and it appears on their calendar. If the closer is live on the call with the caller, they can help set the right time during it. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D156 | A closer manages their own free slots. The team's managers, admins and the owner can also set or limit the range of slots for a closer. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D157 | A closed deal is credited to everyone who worked it, by role: the caller who set it and the closer who closed it, with the team and the client. Reports and any commission use those records. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D158 | A person can connect their Google Calendar to their account. Caller Whale reads only when they are busy, not what the events are, so those slots are not offered, and adds Caller Whale appointments to their calendar. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D159 | A Google Calendar event for an appointment holds the time and a link back that opens the lead inside the right agency. Names and phone numbers stay in Caller Whale, so a personal calendar never holds an agency's lead data. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D160 | When a person leaves an agency, that agency's events are removed from their Google Calendar, and the appointments go to whoever receives their leads and appear on that person's calendar. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D161 | Email to a lead is sent from the agency's own sending domain, or from one connected for a client. Replies come back into the lead's record, not to a personal inbox. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D162 | The owner and admins can export any leads. A manager can export their own teams' leads only if the owner switches that on. Agents never export. Every export is recorded with who, what and when. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D163 | By default agents see only the last digits of a lead's phone number and call or text with a button. The owner can switch full numbers on per team. Managers and above always see them. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D164 | When a person opens or scrolls through far more leads than usual, the owner and admins are told and that person is slowed for a while. Nothing is blocked outright. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D165 | Each lead keeps a record of who opened it and when, visible to the owner and admins, kept for a set time. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D166 | Everything in this plan is built before Caller Whale is opened to agencies. There is no smaller first release. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D167 | Until then the only people using it with real leads are the owner and a couple of friends. Each step that changes teams, roles or leads carries their existing people and data across, and they are told before it is switched on. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D168 | Every new screen works at phone width, as the CRM already does. A separate mobile app is not part of this plan. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D169 | Within building it all, the owner marked these as mattering most after the invitation fixes and teams and roles: leads by team and protecting leads, clients, the name tag and personal chats, and the web cache for several agencies. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D170 | A new agency owner meets a short guided setup: agency name and hours, first team, first client (or "own business"), inviting people, and the authenticator. Each step can be skipped and finished later from a checklist. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D171 | The app ships in English. New screens keep their words separate from the code so another language can be added later without rework, including right-to-left layout. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D172 | The client's screens, reports and emails show the agency's name and logo, with a small "Powered by Caller Whale". | [04-clients](people-teams-chats-clients/04-clients.md) |
| D173 | Each role gets a brief walk-through of its own screens on first sign-in. Managers and the owner can assign the agency's own material and see who finished it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D174 | A cancelled or withdrawn invitation sends no email. The invited person sees "This invitation was cancelled" if they open the link or their dashboard. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D175 | An invitation can be resent at most once an hour and three times in total, and extended twice. After that the owner withdraws it and sends a new one. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D176 | An agency can never have more pending invitations than free seats, and no more than 50 new ones in a day. Staff can raise the daily number for a large agency. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D177 | Someone signed in with a different address than the one invited is shown the first letter and the domain of the invited address, for example m•••••@gmail.com. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D178 | On screen the role that runs a team is called "Team lead", and its deputy "Deputy lead". This plan's word "manager" means the team lead; the stored role key stays `manager`. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D179 | An agency can have at most 3 admins (a starting number). Staff can raise it for a large agency. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D180 | The team switch sits in the header beside the agency name and opens a short list with "All my teams". People in one team see no switch. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D181 | When the new team rules are switched on, every existing team keeps its lead and its members exactly as they are. The new abilities are simply available afterwards. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D182 | Work waiting to be handed on stays with the team leads, who can work it. The owner and admins get a reminder after a few days that it is still waiting. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D183 | Each team sets a maximum of open leads per agent. An agent at the limit cannot claim more until they finish or release some. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D184 | The record of people changes is kept 2 years. The record of who opened a lead is kept 90 days. The lawyer may adjust both. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D185 | A member can mute the automatic team chat but cannot leave it while they are in the team. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D186 | A tag is 4 letters and digits, for example #K7P2. Characters that are easily confused (0 and O, 1 and I) are never used. A person changing theirs picks 3 to 8 characters from the same set. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D187 | The tag appears beside a name only when the same name occurs twice in what is on screen. Otherwise names stay clean. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D188 | "This is my device" is remembered for 30 days. Owners, admins and team leads are asked for their authenticator code again every 7 days. A sign-in from a new place asks at once. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D189 | *Replaced by D194.* (It assumed the web app still saved an encrypted copy behind a device password; that was removed on 2026-11-10.) | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D190 | Before accepting a message request the receiver sees the sender's name, tag and first message as plain text: links are not clickable and pictures are not shown. The sender cannot tell whether it was opened. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D191 | An unanswered message request is removed quietly after 30 days. The sender can send one new request to the same person after another 30 days. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D192 | A declined request looks the same to the sender as one still waiting. A decline counts toward the automatic spam protection. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D193 | A report in personal chats has four reasons: spam or scam, harassment or threats, sharing an agency's lead data, pretending to be someone else. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D194 | The web app saves no lead data in the browser and asks for no device password (as built on 2026-11-10). Its cache lives in the open tab and is gone on reload. The desktop app keeps its encrypted copy and device password, and is out of scope. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D195 | The report queue shows "harassment or threats" first, then everything else oldest first. A person with several open reports appears once, with all of them together. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D196 | Threat reports are looked at within a day and others within 3 days. A report waiting longer sends the owner and cofounder an email reminder. The reporter is told when it is reviewed. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D197 | Notifications older than 90 days, read or unread, are removed. What they pointed to is never affected. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D198 | Many notifications of the same kind at once are grouped into one line ("40 leads were assigned to you") that opens the list, with one browser pop-up for the group. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D199 | An ownership handover lapses if the new owner has not confirmed and added payment within 7 days; nothing changes. The old owner can cancel it at any time before then. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D200 | In a handover the old owner chooses their new role: admin, team lead, or leaving. The new owner can change it afterwards like anyone else's. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D201 | When an owner's account is disabled, only an existing admin of the agency can ask to take it over. Staff confirm the owner cannot be reached for 14 days and check the request before handing it over. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D202 | With support access granted, staff can see screens and change settings to fix a problem. They cannot edit, export or delete leads, message anyone, or spend money. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D203 | When a solo operator upgrades, a first team named after them is created, they become its team lead as well as the owner, and all their leads go into it. Their clients stay as clients of the agency. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D204 | During the grace period after a failed payment, only the owner and admins are told, by a daily email and an in-app banner. Members see a plain notice only once the agency is read-only. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D205 | A read-only agency can be read, and replies from leads still arrive and are stored. Nothing can be sent, called, imported or exported, and no one can be invited. *Export is allowed even when read-only (D364).* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D206 | After 30 days of read-only with no payment, the agency is treated as closed (D82): members lose access, and the owner can still pay and reopen, or export, for 30 more days. Then it is deleted except what the law requires keeping. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D207 | A reply that is only an opt-out ("STOP", "unsubscribe", "stop texting me") blocks the number for that agency at once, sends an automatic confirmation, and the thread shows why. The agent cannot override it; only the owner or an admin can, with a reason. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D208 | A message that uses "stop" inside a normal sentence ("let's stop at that price") is flagged to the agent, with the AI's reading of whether it is an opt-out. The agent must choose "opt-out" or "not an opt-out" before sending anything else, and the choice is recorded. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D209 | An opt-out says what it stops: "stop texting me" blocks texts, "stop calling me" blocks calls, "stop" or "leave me alone" blocks both. When unclear, both are blocked. *Settled by D351.* | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D210 | The owner, admins and team leads write text templates per client or team, with fields such as the lead's first name. Agents pick one and can edit it before sending. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D211 | A text can be scheduled. It is sent only inside the lead's allowed hours and is cancelled automatically if the number is blocked before then. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D212 | Only the owner, admins and team leads can send one message to many leads, within budgets and calling hours. Each lead still gets their own thread. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D213 | Each number is checked (mobile, landline, disconnected) the first time it is about to be used, paid from the budget. Landlines are not texted, disconnected numbers are marked, and the result is kept so a number is never paid for twice. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D214 | A lead not contacted for a long time (6 months to start) has its number checked against the reassigned-numbers database before the next contact. The lawyer confirms which countries need it. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D215 | When someone answers "wrong number", the number is removed from that lead and blocked for anyone tied to it. The lead stays, waiting for a new number. The person who answered is not added to anything. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D216 | The owner and admins see a health score for each sending number. A number starting to be flagged as spam is slowed automatically and the owner is told, before carriers block it. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D217 | Every imported number is checked against the agency's do-not-call list, Caller Whale's own database and any registry the agency subscribes to, before any calls start. Blocked rows are kept but marked, and the import summary says how many. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D218 | The checks at import are charged to the client the list is for and to the team it goes to. When there is no client budget, the agency's own allowance pays. The import shows the cost before it starts. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D219 | The person who imported a list, or a team lead, can remove the whole list within 24 hours if none of its leads has been called, texted or edited. After that, leads are removed one by one. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D220 | One import can be as large as the agency's remaining lead allowance. Large files are read in parts and the person can keep working meanwhile. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D221 | The owner, admins and team leads can run skip tracing. An agent can ask for a lead to be traced, and a team lead approves. It is paid from the lead's client and team budget. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D222 | A traced number that turns out to be blocked is saved on the lead, shown as blocked, and cannot be called or texted, so it is never paid for again. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D223 | A lead's data is never shared between the agency's clients. A number traced or a note written for one client's lead is never used for another client's copy, and each client pays for its own. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D224 | Each agency sets how long a lead nobody works is kept (for example 2 years without contact). Before deletion the owner gets a list and can keep any lead with a reason. The lawyer sets the longest period allowed. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D225 | The owner's overview opens with what needs them today: waiting hand-ons, seat requests, blocked invitations, budgets running low, numbers losing health, overdue callbacks across teams. Numbers and charts come below. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D226 | A team lead's overview opens with their team right now: who is available, on a call or on a break; unanswered lead texts; overdue callbacks; unassigned leads. Today's results come below. *Amended by D406 (shift and Meeting).* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D227 | The owner, admins and team leads can schedule a weekly or monthly report to themselves or to a client's people inside Caller Whale. The email holds totals only; the details open in Caller Whale. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D228 | Reports use the agency's time zone, so everyone sees the same numbers. A team with its own hours still reports in the agency's zone. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D229 | Whoever holds a lead sees everything done on it for that client, by anyone, so they never repeat a call or contradict an earlier promise. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D230 | The owner and admins define lead fields per agency or client. Team leads create tags for their teams. Agents fill fields and apply existing tags but create neither. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D231 | Two copies of the same person for the same client can be merged by a team lead, admin or owner. History, threads and numbers are combined, and the merge can be undone for 7 days. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D232 | Agents and team leads can archive a lead (reversible). Only the owner and admins delete permanently, with a confirmation. A person's request to be erased is handled by the owner. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D233 | The owner or an admin can create a key for one outside tool, limited to what it needs (for example "add leads to Team A for Client X"). Every key can be switched off, its use is recorded, and no key can spend money. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D234 | The owner can choose events (a lead booked, a deal closed) to send to an address of theirs. Each message carries only the event and an ID; details are fetched with a key, so nothing personal travels unasked. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D235 | A public status page shows each part (sign-in, calls, texts, chats). When something is down, everyone signed in sees a short banner, and owners can choose to get an email. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D236 | After a security breach affecting an agency's data, its owner is told within 72 hours of Caller Whale knowing, with what happened and what to do. Telling leads or authorities follows the law, which the lawyer sets out. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D237 | A person can link Google, Microsoft or Apple to their account and sign in with it. The authenticator rules for owners, admins and team leads still apply. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D238 | The owner can require an authenticator for everyone in the agency. A member without one sets it up at their next sign-in before they can work. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D239 | Resetting a forgotten password needs the email link and either the authenticator or a saved recovery code. Someone who has lost both is checked by support, with a waiting period. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D240 | Each person sees their signed-in devices and can sign any of them out. The owner and admins can sign out every session of a member of their agency. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D241 | A Google, Microsoft or Apple sign-in can be linked to an existing account only while signed in to it, after confirming the provider's email. Invitations still match the account's main email. Apple's hidden relay addresses are accepted this way. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D242 | A sign-in from a new device sends an email and an account notification with the device and rough place, with a "This wasn't me" button that signs it out and starts a password reset. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D243 | The owner can limit their agency's members to sign in only from chosen countries, and only from chosen networks (office internet addresses). | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D244 | Each agency sets how long a person can stay idle before being signed out, 8 hours by default. A call in progress never times out. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D245 | A partner is another business working on the same deals as the agency, for example a lender, a title company or another agent who helps close a client's deals. Partners see only what is shared with them on specific leads, and are free seats. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D246 | A client who hired two agencies has one sign-in and a switcher, like anyone in several agencies. Each agency sees only its own work for them, and neither knows about the other. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D247 | The owner can create a website form (a link or an embed) for a client. Each submission becomes a lead for that client in a chosen team, is checked against the block lists, and records the person's consent. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D248 | An agency can send a lead to another agency. Only the owner or an admin sends it, finding the other agency by its owner's Name#id, and only the receiving owner or an admin accepts it, into a team and client of theirs. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D249 | A sent lead carries its contact details and a note from the sender. Calls, recordings, texts and internal notes stay with the sending agency, and its client's data never leaves. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D250 | The sending agency keeps a closed copy marked "Sent to" the other agency. It is told only whether the lead was accepted and, if both agree, when the deal closes. It cannot see the receiver's work. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D251 | Every block on a sent lead's numbers goes with it, and the receiving agency cannot lift a block that came from the sender. Caller Whale's own database applies anyway. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D252 | The receiving agency can decline a sent lead with an optional reason. The sender is told and its copy reopens as a normal lead. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D253 | The two owners can note an agreed referral fee on a sent lead. Caller Whale shows it to both and reminds them when the deal closes. The money changes hands outside Caller Whale. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D254 | Before sending a lead to another agency, the sender must confirm the person agreed to be passed on. The confirmation is recorded with the date. The lawyer confirms the wording and when it is needed. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D255 | A partner sees the details and documents shared with them on a lead and can message the agency in that lead's partner thread. Partners never call or text the lead through Caller Whale. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D256 | Anyone holding a lead can attach files to it. Only team leads, admins and the owner can share a file with a client or partner. Every share is recorded and can be withdrawn. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D257 | Files on leads can be PDF, Word, Excel or common images, up to 25 MB each. Each file is scanned before anyone can open it, and storage counts against the agency's plan. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D258 | A shared file shows who opened or downloaded it and when. A shared link stops working when withdrawn or after a set time. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D259 | Signing documents is not part of this plan. Signing happens in the tools agencies already use, and signed copies are uploaded back to the lead. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D260 | Tasks are given down the team tree: the owner and admins to anyone, team leads to their teams' people and deputies, agents only to themselves. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D261 | A task is visible to the person, whoever gave it, their team leads, the owner and admins. A task on a lead is also visible to whoever holds the lead next. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D262 | A person is reminded when a task is due. If it is still open a day later, whoever gave it is told. A task someone gave themselves only reminds them. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D263 | A task can repeat daily, weekly or monthly. Each time is its own task, so missing one does not hide the next. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D264 | Removing a person ends their access to that agency at once on every device. The records of exports and lead views show what they looked at recently. What they remember or wrote down is a matter for the agency's own contracts. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D265 | Agencies stay blind to each other. Caller Whale never compares one agency's leads or people with another's, even when a person moves from one to the other. *Settled by D349.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D266 | The owner can export the agency's leads, history, notes, tasks and files (and recordings, if kept) in common formats at any time and when closing. *Including while read-only (D364).* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D267 | The owner sees each member's last sign-in, days active this month and the seats in use, so unused seats can be freed. Nothing beyond what reports already count is tracked. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D268 | Each agency registers its own texting brand with the carriers (US 10DLC). The owner enters the business details during setup and Caller Whale submits the registration. An agency cannot text until it is approved, so one agency's behaviour cannot get the others blocked. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D269 | Staff see each agency's complaint and opt-out rates. Above a threshold the owner is warned, then sending is limited, then the agency is suspended until staff review. Each step is recorded and the owner can appeal. *Opt-out levels (owner, 2026-12-08): 2% warns, 3% limits, 5% suspends; bounces and complaints follow Amazon SES's levels.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D270 | A new agency can set up, import and invite freely, but calling and texting open only after its business details pass the registration check, with a quick staff look for the first agencies. *Amended by D431: calls do not wait for the check.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D271 | Only the platform owner and cofounder, with a second step, see across agencies: agency-level numbers such as complaint rates, spend and seats, never lead details. Narrower staff roles (support, billing, moderation) come when there is a team. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D272 | At opening, calling and texting are for the US only. Other countries follow one by one, each with its own rules checked by the lawyer. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D273 | Numbers outside supported countries are marked on import and cannot be called or texted until that country is supported. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D274 | Caller Whale checks the federal Do Not Call list for every agency, and state lists where a state keeps one. Each agency holds its own registry access, as the law requires per business, and Caller Whale uses it on their behalf. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D275 | Registry access is its own cost in each agency's plan, priced as a feature of its own. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D276 | The owner switches call recording on for the agency or for chosen teams. When it is on, Caller Whale plays or prompts the notice the lead's state requires (some states need everyone's consent). The lawyer confirms the wording. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D277 | An agent can pause and resume recording during a call. The recording shows where it was paused and for how long, and captions pause with it. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D278 | Team leads, admins and the owner record voicemail messages per client or team. An agent picks one on reaching a voicemail; it plays while the agent moves to the next call. *Amended by D423 and D424.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D279 | Agents dial one lead at a time; auto dial moves to the next after each outcome. Caller Whale does not dial several numbers at once, since abandoned calls are strictly limited by law. *Replaced by D404.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D280 | A deal's money (offer, contract price, expected profit) is seen by the closer working it, the team's leads and deputies, admins and the owner. Callers see the deal's stage but not its figures. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D281 | Reports show a client their deal count and total value. A single deal's figures appear to them only if the agency shares that deal. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D282 | A property is its own record within a client's work, and the people linked to it (owner, tenant, heir) are leads. Notes about the property are shared by everyone working any of its leads for that client. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D283 | When a deal closes, its lead is marked "won" and leaves the calling queues. Follow-ups happen only through tasks someone creates. It still counts for credit, reports and any commission. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D284 | Every new screen meets WCAG AA: it works with a keyboard and a screen reader, keeps readable contrast, and allows larger text without breaking. This is checked as part of each step. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D285 | Captions and the AI's call suggestions work in English at opening, with Spanish next. The app's own screens stay in English (D171). | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D286 | Each lead shows its own local time and whether it is inside calling hours now. Tasks, appointments and everything else show in the viewer's own time zone. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D287 | With no connection, the open tab keeps what it has loaded and keeps typed notes and drafts in memory, and sends changes when the connection returns. Since nothing is saved in the browser (D194), closing the tab while offline loses unsent work, with a warning first. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D288 | Personal chats are free for every account. They belong to the person, so no agency pays for them; Caller Whale carries their cost. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D289 | Each of these is priced as its own feature: call recording and its storage, AI call suggestions and captions, number checks and reassigned-number checks, and files on leads beyond a free amount. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D290 | Client and partner people stay free seats, up to a generous number per client (10 to start), since they never call or text. Above that the owner asks Caller Whale. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D291 | Each step records what its feature costs Caller Whale to run. The sell price is set when the step is built and its real cost is known, in line with pricing each feature on its own. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D292 | Everyone has searchable help pages and the in-app assistant. Owners and admins also get a support conversation with Caller Whale staff. Members ask their owner first. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D293 | When a step is switched on, the people it affects see a one-time "What's new" note for their role. Owners get a fuller list. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D294 | Owners can switch on early features for their agency from settings, knowing they may change. This uses the per-step switches (D104). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D295 | A "Send feedback" button on every page sends the person's note with the page they were on and the app version. No lead data is attached. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D296 | Every database, including the personal chats database, is backed up daily to storage outside the VPS and kept 30 days. A restore is tested every month. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D297 | Staff can restore one agency's data from a backup without touching any other agency, after the owner confirms. Each restore is recorded. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D298 | Data stays on the current server and its backups, and the terms state which country. A US region can be added later if large agencies require it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D299 | A second server (or a managed database) is planned so one failure does not stop calling and texting for every agency, but it does not delay opening. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D300 | Grafana watches sign-in, calls, texts, chats and the databases. When something fails or slows, an alert goes to the platform owner and cofounder by push notification or email, with a link to the logs. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D301 | The owner and cofounder take turns on call each week. Only urgent alerts (calls, texts or sign-in down) wake anyone; the rest wait for the morning. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D302 | Opening a lead or a list appears within a second, and saving an outcome or sending a text answers within half a second, for most people. Slower than that triggers an alert. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D303 | Errors in the web app are sent automatically with the page and version, stripped of names, numbers and message text, alongside the server's Runtime Logs table. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D304 | An outside security tester checks sign-in, the separation between agencies, personal chats and the gateway before any real agency joins. What they find is fixed first. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D305 | A set of automatic tests signs in as people of different agencies and tries every way to read another agency's leads, chats and files. Any change that lets one through fails before it ships. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D306 | Every secret has a written way to change it. Secrets are changed yearly, and at once if a person who knew them leaves or a leak is suspected. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D307 | The 3 high-severity weaknesses GitHub reports in outside libraries are fixed before the first build step. After that, updates are reviewed monthly and serious ones within a week. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D308 | The owner accepts a data processing agreement during first setup, since Caller Whale processes leads' data on the agency's behalf. A copy is kept in their settings. The lawyer writes it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D309 | Small changes to the terms or privacy policy are announced in "What's new". Big changes must be accepted at the next sign-in before working, and the date each person accepted is recorded. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D310 | The owner has a tool for a lead's data request. It finds every record about that person in the agency, exports or deletes it, blocks the number if asked, and records the request and its date. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D311 | A Caller Whale account needs its holder to be 18 or older, confirmed at sign-up, as the terms say today. Personal chats follow the same rule. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D312 | One agency is built and tested to stay fast up to 200 people, 50 teams and 1 million leads. Larger agencies talk to Caller Whale first. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D313 | Anyone can open a sample agency with made-up teams, leads and chats to explore every screen. Real calling, texting and imports need a paid plan and the carrier check. *Amended by D431: calls do not need the carrier check.* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D314 | Before paying, an owner can create teams and clients and invite people. Nobody can call, text or import real leads until the plan is paid and the carrier check passes. *Amended by D431: calls do not wait for the carrier check.* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D315 | The sample agency runs on made-up data inside the person's own tab, as the CRM's sample workspace does today. Nothing from it ever reaches the real databases. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D316 | Link clicks in emails to leads are recorded on the lead. Email opens are not tracked. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D317 | Every email to a lead carries an unsubscribe link and the agency's address. Unsubscribing blocks email to that address for the agency, like a text opt-out. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D318 | A lead's email reply goes into the lead's record, with the same wait-then-tell-the-team-lead rule as an unanswered text (D21). | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D319 | Agents email leads only from the agency's or a client's domain (D161), never from a personal mailbox, so lead conversations never leave the agency with a departing agent. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D320 | The in-app assistant can summarise a lead's history, draft texts and emails (the agent edits and sends them; it never sends on its own), summarise each call afterwards with a suggested outcome for the agent to confirm, and answer "how do I" questions about Caller Whale. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D321 | Only AI services contracted not to train on or keep what is sent are used. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D322 | Drafts and summaries an agent saves or sends become part of the lead's record. What the agent asked the assistant privately is not shown to anyone. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D323 | Assistant use is part of the AI feature's price (D289) and is drawn from team and client budgets, with a per-person daily cap against runaway use. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D324 | An agency can agree to let Caller Whale learn from its data. Only general patterns are used, with every name, number, address and client detail removed. Raw calls and texts never leave the agency. D146 stays the rule for every agency that has not agreed. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D325 | An agency that agrees gets a lower price on AI features for as long as it keeps agreeing. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D326 | Before any of an agency's data is used: the owner signs a separate agreement in Caller Whale (not part of the general terms) and can withdraw it at any time; each client agrees for its own part; the lawyer checks that the agency's notice to leads covers this use; and a check confirms no personal details remain in the patterns. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D327 | When an agency withdraws, nothing new of theirs is used and the discount stops. Patterns already learned stay, which the agreement says up front. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D328 | Teams, members, invitations, clients and agency settings move into the CRM at app.callerwhale.com, where the work is. The website Dashboard keeps sign-up, the person's account, plans and billing. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D329 | The invitation link opens the CRM, which shows and accepts it. The website Dashboard still lists pending invitations too, so nobody gets stuck. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D330 | Clients sign in to the same CRM and see a simplified view with only their own pages, under the agency's branding (D172). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D331 | Platform staff screens (the report queue, agencies, support access) stay in the website Dashboard's existing staff area, away from agencies' work. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D332 | Step 1's server changes (agency name, delivery states, masked address, links) are done now. Their screens are built directly in the CRM when the people screens move, so nothing is built twice. The current Dashboard screens get only small wording fixes. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D333 | In the CRM, members, teams, invitations and clients form one "Team" section in the sidebar for those who manage people. Agency settings (hours, numbers, limits, branding) go under Workspace settings in the Caller Whale menu. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D334 | An agent sees only the directory in the Team section: names, roles and teams of everyone in the agency, to start a chat. No invitations or management actions. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D335 | The Dashboard's member and invite panels keep working until the CRM screens are switched on for everyone. Then they are removed and link to the CRM. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D336 | The old token invitation path (`#/join?token=`, `/api/v1/invitations/join`) has no server handler left. Its CRM code, test and contract line are removed in step 3, leaving one invitation system. (Problem 15.) | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D337 | The researcher role is switched on in step 11. A researcher prepares leads in their teams (import, clean, merge, skip-trace within budget, tag) and hands them to the team's unassigned pool. They never call or text and never see deal money. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D338 | (Reversed by D391.) The switched-off "system admin" platform role is removed. The narrow staff roles (support, billing, moderation, D271) take its place when there is a team. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D339 | A researcher takes a cheaper seat than callers and closers, since they never call or text. Its price is set with the step, from its real cost (D291). | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D340 | A Duo agency is created with one team and both people as owner and admin. Team leads, deputies and team screens stay hidden until it moves to the Team plan. *Amended by D432: a Duo agency can have two callers and any number of managers above them.* | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D341 | Moving from Duo to Team upgrades the same workspace in place, like the Solo upgrade. The team screens, roles and invitations appear, and the two people keep owner and admin. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D342 | One person can run a Solo workspace and own a Team agency at the same time, as separate workspaces each billed on its own (D69). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D343 | Screens say "workspace" everywhere, since a Solo operator is not an agency. The website and pricing talk about agencies. In this plan "agency" means a workspace. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D344 | The person who opened a workspace is called "Owner" on screen. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D345 | Screens show each person's role (Caller, Closer, Researcher) and use no group word for them. Where a group is needed, "team members". The plan's word "agents" stays inside the plan. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D346 | Every step uses the on-screen words in the glossary in README.md. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D347 | The owner and admins change workspace settings. Team leads can read the settings that affect their team (hours, limits, claim rules) but not change workspace-wide ones. Everyone else sees only what affects them. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D348 | A team lead changes the team-level settings already decided as theirs (claim limit, leaderboard, whole-team view). The team's hours and full phone numbers stay with the owner and admins. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D349 | Settles the D265 contradiction: agencies never see or get compared on each other's leads, people or work. The only things that cross agencies are blocked numbers in Caller Whale's do-not-call database (D139, D140) and patterns from agencies that agreed to shared learning (D324). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D350 | Settles the D74 contradiction: an announcement marked important breaks through quiet hours (D85) and category settings (D40), like account and security alerts. Only the owner, admins and team leads can mark one important, so it should be rare. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D351 | Settles the D209 contradiction: a strong refusal to one agency ("leave me alone", "never call me again") blocks that agency for texts and calls. Only a clear statement of wanting no calls from anyone ("stop all these companies calling me"), confirmed by the agent, goes to Caller Whale's database for every agency. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D352 | Opt-outs are detected automatically wherever the lead speaks or writes: in call captions during a call, and in texts and emails. A detected opt-out is marked at once with its kind (this agency, or anyone), and the agent gets a confirmation button. Clear opt-out words still block at once (D207); the detection's reading is advice, never the decision on its own. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D353 | A lead is texted only with consent on record. Consent can come from: a website form (D247), an earlier reply from the lead, the agent marking it during a call, or the agency confirming per list that it holds consent. Cold leads with none of these can be called but not texted. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D354 | Caller Whale trusts the agency and the agent for consent it cannot verify, such as a lead on the phone saying "I'm driving, text me". The agent marks "Agreed to texts", with the date, who marked it, and the recording or captions linked when there are any. Responsibility for consent the agency or agent confirmed stays with the agency, as the terms say. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D355 | An agency can confirm on import that it holds consent for a list. The confirmation is recorded with who gave it and when, and covers that agency only. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D356 | Consent belongs to one agency and one number. Each agency holds its own consent for the same number, and one agency's consent never lets another agency text it. *Settled by D366: per client within the agency.* | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D357 | Each lead has a primary phone and a primary email. Consent and blocks belong to each number or address, so a blocked number never blocks the lead's others unless the lead asked. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D358 | Consent stays until the lead opts out. If a lead has not been contacted for 6 months (as for reassigned numbers, D214), consent is re-confirmed on the next call before texting. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D359 | When a lead asks to be called back ("call me at 5", "call me tomorrow"), the captions detect it and offer a callback with the time filled in, in the lead's time zone and inside calling hours. The agent confirms or changes it with one click. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D360 | When a lead agrees to meet during a call, the captions notice it and open the booking panel with the team's closers' free slots (D155), so the caller books during the call. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D361 | When a call ends, its outcome is pre-selected from what was said. The agent confirms with one click or picks another. Quick outcomes still work as they do today. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D362 | Calls produce only practical signals with a clear action, such as "asked about price", "wants to sell soon" or "mentioned another buyer". People are not scored on mood. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D363 | Settles D140: numbers on a do-not-call registry are checked through each agency's own registry access and never copied into Caller Whale's shared database. The shared database holds only numbers whose owners said "no calls from anyone" to a Caller Whale agency (D351) and confirmed known complainers. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D364 | Settles D205 against D266: the owner can export the workspace's data at any time, including while it is read-only. Only working (calls, texts, imports, invitations) stops. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D365 | Settles D81 against D26: members suspended because the plan was lowered are treated like any suspension. Their team leads hold their work and can act on it, and it returns if the seat comes back. The owner can still hand it on. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D366 | Settles D356 against D223: consent to text belongs to one client's work within an agency, and one number. Working the same number for another client needs its own consent. Opt-outs still block the whole agency (D139). | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D367 | When a lead asks to be deleted, their record, history and files are deleted. Only the number and email stay on the agency's block list, with the date and "deleted on request", so they are never contacted again. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D368 | Settles D47 against D328 and D329: when the invitation link reaches the CRM with no account, the CRM opens the website sign-up with the email filled in and locked, then returns the person to the invitation in the CRM to accept. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D369 | Team leads can invite researchers into teams they run, as they do callers and closers. A person with several roles takes the most expensive of their roles' seats, once per workspace (D46). *Amended by D432: a team lead takes one only while they make calls.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D370 | Deleted data leaves the backups within 30 days, and the terms and privacy policy say so. A restore never brings back data deleted on a person's request: it is deleted again after any restore. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D371 | In the directory everyone sees names, roles and teams. A member's email is visible only to the owner, admins and that person's own team leads. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D372 | Assistant use not about a lead (a "how do I" question) is charged to the workspace's general allowance, within the daily cap. Anything about a lead is charged to its team and client (D323). | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D373 | Consent to text never travels with a lead sent to another agency. Blocks do (D251); the receiving agency gathers its own consent. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D374 | The plan was wrapped up on 2026-11-17 after a full review of every decision. Anything decided later is added as a new decision and checked against the earlier ones. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D375 | The repository stays public for now (owner, 2026-11-18). Nothing secret is ever committed: configuration and credentials live in the environment, so the code could be published at any moment without exposing a credential. Revisited before the first real agency joins. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D376 | `main` is protected: every change arrives by pull request, and the CI summary check must pass before it merges, for admins too. A CODEOWNERS file names who reviews each folder. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D377 | Required checks never depend on path filters, because a workflow skipped by a path filter leaves its check pending and blocks merging. One CI workflow always runs and decides inside it which jobs to skip; a job skipped by its own condition reports success. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D378 | Every deployed service, image and tool has a CI job. A part with no CI job is not deployed. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D379 | A release is an image built once in GitHub Actions, tagged with its commit, pushed to the GitHub container registry with a record of how it was built, and deployed by Coolify by its digest through Coolify's deploy webhook. Nothing is built on the production server. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D380 | The production branches stay until each Coolify resource has moved to images, then each is retired. The two old local branches, the merged `crm/*` branches and superseded Dependabot branches are retired after the owner reviews them. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D381 | Production deploys go through a GitHub "production" environment that needs the owner's or the cofounder's approval. (Free for a public repository, D375.) | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D382 | The repository becomes one monorepo at its root, with no spaces in folder names: `apps/`, `services/`, `engines/`, `packages/`, `crates/`, `scaffolds/`, `contracts/`, `deploy/`, `env/`, `tools/`, `docs/`. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D383 | Shared code has one original. Web code uses npm workspaces over `apps/*` and `packages/*` (packages named `@callerwhale/*`); shared Go code is its own module (`go.work` is not committed, as the Go reference advises); Rust is one workspace at the root; each Python project keeps its own `pyproject.toml` and lock file, since its services deploy separately. The copy-and-sync scripts go. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D384 | Scaffolds (services with no business logic) live in `scaffolds/`, apart from production services, and are never built into a production image or deployed. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D385 | Coolify is the one deployment path. The Compose file is for local development only; the Kubernetes files are kept as history. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D386 | Before any move, the local-only files (secret env files, dev accounts, the Vercel link) are copied to a safe place, and every ignore rule moves in the same commit as the folder it protects, so a secret file never becomes visible to Git. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D387 | Build caches and leftovers (the removed core API's 4.3 GB, the Rust `target` folders) are deleted only with the owner's approval. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D388 | The Python engine is shipped with the desktop app as a Tauri sidecar (`bundle.externalBin`, one file per target), the way Tauri documents for programs built with PyInstaller, once a build proves it; until then it stays a bundled resource. | [09-repository-and-releases](people-teams-chats-clients/09-repository-and-releases.md) |
| D391 | The "system admin" platform role is back (reverses D338): a system admin does what the owner and cofounder do on the platform (the staff dashboard, across agencies with the second step, managing staff), except that the owner and cofounder stay permanent and keep #Owner and #Co-Owner. Grafana gives them its own configured role (ADMIN_GRAFANA_ROLE). | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D392 | What is decided in the calls and texts discussion is every agency's standard. Anything else that can vary is a switch the owner or the agency's management changes in their workspace, or the AI helps with and a manager confirms. The legal rules are not switches. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D393 | A person's calls are active in one place at a time (web, desktop or phone); the others only notify. The place that started or answered a call is the only one that controls it, and reconnects within 20 seconds or the call ends. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D394 | The microphone and voice quality are checked when the shift indicator is turned on and whenever the headset or place changes. No microphone blocks calling; weak quality warns, and the message says it is the caller's side only when the check shows it. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D395 | A number belongs to the agency and is open to everyone or assigned to people or a team (amends D116). A new lead is called from the closest number the caller has: same area code, city, state, then the default. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D396 | A lead is called from the number it knows, the last one used, also by another caller of the same team. Closers use their own. A lead moved to another team keeps its number until somebody there calls from a new one and the lead answers (amends D117). | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D397 | An incoming call rings the lead's own caller for 12 seconds, then everyone on the number at once for 20, then goes to voicemail. The first to connect wins, decided by the server, and the others see who took it. If the own caller is on a call, everyone sees it at once; on Break, Off or closed, it goes straight to everyone (replaces D150). | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D398 | An incoming call always comes, also during auto dial or a call (switch). Auto dial stops only for the own caller. During a call they hold and answer, send it to a greeting they pick, or pass that call to a teammate. An outgoing call still ringing is dropped when they answer, so no lead hears nobody. *Amended by D412 and D415.* | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D399 | A blocked lead calling in rings only the team lead, with a warning, else voicemail (switch). The block stays. *Amended by D412.* | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D400 | When somebody else answers, the lead stays with its own caller (or moves, the agency's option), and the one who answered sees it only during the call and the result. When nobody answers: voicemail and a callback task within the hour, the team lead's if the shift is over. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D401 | Each agency has a stated limit of lines, set by Caller Whale and split by the agency between its teams. 20% of it, at least one line, is kept for incoming calls; the share is adjustable. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D402 | Dialing a number that is not a lead is off; managers turn it on for their callers and themselves. Teammate calls run inside Caller Whale without the phone company, voice only, one to one, not recorded, built after real calls work. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D403 | Every call switch is on one Calls settings page: its standard, who it applies to (agency, team, role, person, number), and who changed it. The closest one wins, never looser than the one above. | [calls and texts](calls-and-texts/01-how-a-caller-calls.md) |
| D404 | Manual calls and auto dial of one lead at a time are the standard. Several lines (2 or 3, the first to answer gets the caller) and predictive (at least 5 callers, built last) are built as switches the owner, admins and team leads turn on, never callers (replaces D279). Both wait for machine detection. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D405 | Several lines and predictive each have a platform switch (On, Off, Coming soon) that only Caller Whale's owner or a system admin changes: one setting for everyone, which can be opened for a single agency. Both start as Coming soon until the lawyer has answered. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D406 | Each person starts and ends their shift with an indicator; managers see it live and keep the history. Meeting is a new status that counts as work, with a limit managers may set (amends D152). A shift left on ends at the last activity after 30 minutes with the app closed, marked for the manager. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D407 | Auto dial starts with the shift on, the voice check passed and a list. The server keeps the queue. It stops after the current call on Break, Meeting or shift off, after 20 seconds without the app, and when a team lead (a person) or the owner (everyone) stops it. Manual calls need the shift on too. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D408 | Pace: a 3 second countdown, nothing dialed until the result is saved (after 10 minutes Reached and Break, which counts as break time from then), a pause after Callback or Transfer, 25 seconds of ringing. Managers adjust each inside its range. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D409 | Order: due callbacks, new leads, retries, sorted inside each group by a priority engine built from the owner's dataset; switches for other orders, random included. Leads outside their hours are skipped, manual calls to them are blocked, and the server locks a lead from dialing until its result. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D410 | A lead is called at most 2 times in 24 hours, 6 in total, 4 hours apart. The owner adjusts these and the return times inside fixed ranges (3 in 24 hours is the most), team leads only stricter. Auto dial checks the return dates. At the total the lead is Tried enough. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D411 | When several people answer, the first gets the caller and the next another free caller, else a short message; that is abandoned and becomes a Top Priority task called back by hand. A call cut while ringing is Not finished, first of the retries. A warning at 2% abandoned; at 3% one line. *Amended by D415 and D416.* | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D412 | During auto dial an incoming call comes first: no new calls, ours keep ringing for another free caller and are cut only when nobody is free. If a lead we dialed picks up first, the incoming call moves to everyone on the number (amends D398). Managers may have a blocked lead's call refused and only logged (amends D399). *Amended by D415.* | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D413 | With too few lines, fewer are used and the screen says why. At the agency's limit its owner and management are told and can request more. At 80% of the phone company account Caller Whale's owner and system admins are told to meet the phone company. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D414 | Reminders: the caller 10 minutes before a callback, when it is due and when a waiting lead can be called again; the team lead when one is 15 minutes overdue, and daily; the owner daily. Managers adjust the times and nothing sounds during a live call. | [calls and texts](calls-and-texts/02-dialing-style.md) |
| D415 | No call of ours is cut before it has rung 15 seconds, as the law requires. Whoever answers meanwhile goes to a free caller, else hears the message and counts as abandoned. Dialing slows by itself as abandoned calls rise (amends D398, D411, D412). | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D416 | When a person answers and no caller is connected within 2 seconds, the message plays: a sales call, the agency's name, a number to be put on do-not-call, and an opt-out on the spot. It is not a switch; the agency picks press 9 (standard) or saying "stop". The lawyer checks the wording. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D417 | Machine detection has three engines: the phone company's standard and premium, and our own later. Caller Whale's owner or a system admin picks them for everyone or for one agency. Detection is included in every plan. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D418 | Where detection runs, as standard: premium on several lines and predictive, standard on one-line auto dial, none on manual calls. The agency turns it on or off for each way of dialing. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D419 | If detection has not decided at 2 seconds, or is not sure, a free caller is connected; managers can turn the 2 second connect off, and those waits count toward the 3%. A caller's phone that does not pick up in 2 seconds passes the call to the next free caller, else the message. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D420 | A caller marks "Was a person" when a lead says detection hung up on them, and managers see the rate per agency. "It's a voicemail" ends a call detection took for a person, or plays the voicemail drop. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D421 | iPhone call screening and phone menus connect the caller (a keypad for menus); a recorded name for screening is the agency's option, off until the lawyer answers. Silence connects for 5 seconds with automatic suggestions, then the caller decides. A fax hangs up as Wrong number. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D422 | The agency chooses when recording starts: from the answer, with the notice to whoever answers (standard, as today), or only once a person is detected. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D423 | Voicemail drops are a main feature, built behind a platform switch (Coming soon, On, Off) that only Caller Whale's owner or a system admin changes, for everyone or one agency. Coming soon until the lawyer answers; later perhaps only with written consent. Ringless voicemail never; a caller speaking live after the beep always (amends D278). | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D424 | Each list has a default voicemail message chosen before dialing, changed in one click during the call. It plays by itself after the beep, in either order of beep and detection, up to 30 seconds. One per lead in 7 days, 3 in total, the owner only lower. A switch lets callers record their own, approved by the team lead (amends D278). | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D425 | Voicemail is saved by itself. Every answer is kept (person, machine, not sure, silence, fax, time to connect) and managers see rates per list and number. Abandoned calls are counted per list and per agency over 30 days; the worse one triggers topic 2's warning and drop to one line. | [calls and texts](calls-and-texts/03-when-someone-answers.md) |
| D426 | Call reviews and QA scorecards stay two ways to score a call. A call review scores each item of the call's script 1 to 5: did the caller follow the script. A QA scorecard is a checklist worth points that the agency or a team writes: did the call do what the team expects. Both show to the caller as their reviews. | [To review](../../reviews/to-review.md) |
| D427 | Four statuses: **Taking calls**, **Break**, **Meeting** and **Off**. Only Taking calls is rung or places calls (the phone service refuses the others). Meeting is work time with everything but calls; Break stops calls and shows a "You're on break" screen with "Back to work"; Off ends the day and time stops counting. Incoming calls go to whoever is Taking calls. By the agency's rules (owner or admin): Taking calls with no activity for 15 minutes (0: never) becomes Break, and a person goes Off as their shift ends. Managers see each status and for how long live, and Meeting and Break time per day. The four are the standard; agencies do not add their own. *Amends D152 and D406.* | [02-dialing-style](calls-and-texts/02-dialing-style.md#3-shift-break-and-meeting-d406) |
| D428 | Names start every word with a capital letter, everywhere: "nadra rashad" is shown as "Nadra Rashad". Only the first letter of each word changes, so "McDonald" keeps its capitals; an email shown in place of a name is left alone; usernames stay lower case (they are the address of a person's page). Accounts are fixed at sign-up, sign-in and profile save, and a lead's name by the database itself on every insert and change, so imports, forms and skip tracing are covered. Names saved before were fixed. | [CRM](../../../1-product/what-it-is/in-depth/crm.md) |
| D429 | Debts, for the company and for each person, are kept on Costs and income (owner and cofounders). Borrowing is not income and lending is not a cost: payments show on their own column and never change "Left". A debt is Paid at zero and Overdue past its due day. Only the owner adds, pays and removes; every change is in the access history. | [staff dashboard](../../../1-product/what-it-is/in-depth/staff-dashboard.md) |
| D430 | Give leads says what will happen. It lists only who holds matching leads, with how many each; the person giving is shown greyed ("Your leads: pick someone else"). Two choices: give them to people (one, or several sharing evenly; open tasks move with the leads) or take them back into the pool. The current holder is never the receiver and leads already in the pool cannot go to the pool (the server refuses both). Random picks are a fresh set each run, and a restart continues in the same order. Stage defaults to every stage but Closed. | [CRM](../../../1-product/what-it-is/in-depth/crm.md) |
| D431 | Calls do not wait for the carrier registration: the carriers ask for it for texts only. Texts still wait. An owner registers as a company (EIN) or as an individual without one, confirmed with a code texted to their US or Canadian mobile; the carriers allow an individual one number. An individual can register a company later: texts go on from the old registration until the new one is approved, then every number moves to it. *Amends D314: calling no longer waits for the carrier check.* | [Getting ready to text](../../../1-product/flow-charts/in-depth/carrier-registration.md) |
| D432 | A seat is for someone who makes calls or works leads. Callers, closers, researchers, a person working alone and any role the agency made always take one. The owner, admins and team leads take one only while they make calls; without calls they are free, on every plan and in any number, and still read, assign, coach and answer texts. So Solo fits one person who does everything, or one caller with managers above; Duo the same with two callers; Team is for 3 or more people who call. The owner turns anyone's calls on or off, an admin their own and the team leads'; turning them on needs a free seat. When a plan shrinks, managers who are not kept stop calling and are not suspended. *Changes D46, D340 and D369 on who takes a seat; builds on D101.* | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D433 | Every plan can move up to any bigger one, by the owner, from the dashboard: Solo to Duo, Team or Pro, Duo to Team or Pro, Team to more people or Pro. Bigger means it covers no fewer people and costs more a month. Stripe's own page shows the new price and takes the difference for the rest of the month before anything changes. More people on the same Team keep the price the agency already pays. Not while a payment is late, the plan is ending or staff invoice it. Moving to a smaller plan goes through staff for now. | [Accounts, security and billing](../../../1-product/what-it-is/in-depth/accounts-security-billing.md#billing) |
| D434 | An extra phone number is $3 a month (it was $2, which lost money on a number kept one month). A lookup of the carrier, line type and caller name is 1 credit; one with the name and address is 5 credits. Each stays above what Telnyx charges at the cheapest credit pack, and a website test checks it. | [Pricing and market](../../../1-product/pricing-and-market/README.md#phone-numbers-and-lookups) |
| D435 | The staff dashboard counts what customers really cost. Calls and texts are the phone company's own charges, not minutes at one price: a minute to Egypt costs many times one to Texas. The owner's price for a minute stays for months without those charges and for minutes past a plan. Phone numbers held get a price a month. Payments and plans from Stripe's test mode, and plans given for free, are kept but are not income. A payment by transfer, recorded in Members as paid manually, is income with no payment provider's fee. | [Usage and money](staff-dashboard.md) |
| D436 | Phone numbers are Caller Whale's: its staff buy them, give them to an agency (everyone, a team or one person) and take them back; an agency cannot change this itself (amends D116, D395). Solo comes with 5, Duo with 10, Team with 2 a person. Calls to new leads are spread over them, the one that called least today first; a number past its daily limit, seldom answered or resting waits, and no call is refused for it. Next: buying them by itself once a customer pays. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D437 | Telnyx's limit on calls at once (10 on the account, for every agency together) is counted before each call. When the lines are full a call waits up to 10 seconds for one, then says all lines are busy. Staff are alerted from 80%. A call Telnyx refuses before it rings is not logged on the lead and does not count against the number. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D438 | The owner and the cofounder never wait for an approval: there is one of each, so nobody would be left to ask. Pausing an agency, giving a membership, breach notices, making a system admin and powerful invitations run at once for them, each with a second step from the last 5 minutes (pausing and breach notices did not ask for one before). What a system admin asks for still waits for one of them. | [Staff dashboard](staff-dashboard.md) |
| D439 | An agency controls its own phone numbers (amends D436): its owner and admins say who calls from each (everyone, a team or one person) and which is the default; the owner puts one on hold and uses it again. Caller Whale's staff lock one that breaks the rules, always with a reason the owner reads, and the agency cannot lift it. Nothing goes out from a held or locked number, whoever asks for it; what comes in, a STOP too, still arrives. A number given to a person or team is theirs for new leads; a lead who knows it keeps it. When the person leaves or the team is deleted it goes back to everyone, and the owner is told. | [Agencies buy and control their own phone numbers](agency-phone-numbers.md) |
| D440 | An agency's owner takes the phone numbers its plan comes with (amends D436): a free trial 1, Solo 5, Duo 10, Team 2 a person; Pro none yet, so staff decide. Every number the agency has counts, whoever gave it. The owner looks in an area code, holds up to 10 for 30 minutes and takes them with a code from the last 5 minutes. Staff can set another number for one agency, or stop it taking more with a reason the owner reads. Each purchase has an id of its own at Telnyx and is looked up before Telnyx is asked again, so no number is ordered twice, for staff's buying too. | [Agencies buy and control their own phone numbers](agency-phone-numbers.md) |
| D441 | An agency's owner pays for phone numbers past its plan's: $3 a month each (D434), up to 25, by the days left when a month is already running. Numbers are held first, paid next, bought only once the payment provider's signed message says paid. One that was gone by then: the owner takes another free within 24 hours, or the money goes back, by itself or on asking. A payment a bank questions stops the agency taking more until staff look. The provider is not chosen: paying is built apart from any, and stays closed until one is added. Not open to agencies before late payments and giving numbers back (step 4) are built. | [Agencies buy and control their own phone numbers](agency-phone-numbers.md) |
| D442 | Phone numbers over time. When an agency has more numbers it took itself than its plan and payments cover, whatever the reason, its owner is told; after 7 days the ones given back, then the newest, stop calling and texting out; 30 days later they leave the agency. Paying ends it at any time. A number staff gave is never stopped for money. The owner gives a number back with a code: it leaves at the end of the paid time and can be kept until then; an extra number stays through one full paid month. A number that left an agency rests 90 days before another can have it. Who can pay is billing's setting `NUMBERS_OPEN_TO`, empty for now, so that one agency tries it first. | [Agencies buy and control their own phone numbers](agency-phone-numbers.md) |
| D443 | Every setting in the CRM is real: it is kept on the server and changes what happens. An agency names itself and picks its time zone (days, goals, reports and shifts start at midnight there; until now every agency was on UTC). It decides three follow-up rules: in how many days a missed call is tried again (1), after how many hours a handoff nobody answered becomes a task for the team's lead (24), and whether a qualified lead gets the task "Start the deal" (off). It makes up to 20 roles of its own beside the standard ones, never with an admin's power; whoever holds one takes a seat (D432), and a role someone holds, or a waiting invitation gives, cannot be removed. Not limited by plan. | [CRM](../../../1-product/what-it-is/in-depth/crm.md#settings) |
| D444 | A phone number can move from one agency to another, and the CRM has a page for phone numbers (amends D436, D440 and D442). Both owners agree, as with a web domain: the owner who has the number makes a code (shown once, works once, for 7 days), and the other owner types it in; each gives a code from the last 5 minutes, and the number counts in the new agency's plan. Caller Whale's staff (owner, cofounder, system admins) move one from the agency's page, without a code or a limit; both owners are told. It does not rest 90 days, because its callers go with it. A number on a texting registration comes off it first, and stays where it is until the carriers say so. One that is locked, not paid for or given back cannot move. Leads, calls and messages stay with the agency that had them, and a lead who writes STOP to the number is also blocked for an agency that texted them from it before. Settings, Phone numbers in the CRM does what the owner's dashboard does, except paying; it is there because staff who also own an agency only get the staff dashboard on the website. |
| D445 | Phone numbers are searched for the way Telnyx does it, by owners and by staff: area code, city, state, and digits anywhere, at the start or at the end, in any mix (it was an area code only). Up to 50 are found, 12 shown at a time. When nothing fits exactly, what comes close is offered and called that; a number that cannot call and text, a toll-free one or one from abroad is never offered. Still local US numbers only: a toll-free one needs its own registration before it may text. |
| D446 | Texts and emails with leads in the CRM are real: sent, received and shown in the Inbox, beside a call and in Mail. They stay where they are sent from, texts in the phone service and emails in the CRM's server, and the pages join them with the team's chats (the messaging service does not get a copy). What is read, unread or archived is each person's own. The server says whether a text or an email may go before anyone writes it, and why not; the page shows that reason with what helps, never a dead button. A new email goes to one lead at the address on their record: no free address, Cc or forward, because consent, unsubscribes and replies are kept per lead. The sample workspace keeps its demo. | [CRM](../../../1-product/what-it-is/in-depth/crm.md#when-a-text-or-an-email-cannot-go) |
| D447 | A text from a number that is not a lead is shown, not only stored. It is in the Inbox of whoever answers unknown people on the number it was sent to, the person that number is assigned to, the leads of their team, the owner and admins. Nobody texts back before it is a lead, because consent, hours, who answers and the record of what was said are all kept by lead: it is added with a name, or given to a lead there is, and its texts are that lead's from then on. Callers see the number masked and cannot change a lead's number (D163). STOP counts from any number, lead or not. | [CRM](../../../1-product/what-it-is/in-depth/crm.md) |
| D448 | The conversation between a client and the agency (D137) is in the CRM on both sides. The server opens it, so nobody starts one: where there is none, the Inbox says why. The client reads the agency's name and the names of who is or was in that conversation, taken from their sign-in and kept only while the agency has a client signed in; no other name, chat or note of the agency reaches them. The owner and admins choose who of the agency is in it from the CRM. It carries text, replies and reactions, no polls or photos. A partner who is no client's person writes on the property (D255), and the agency chooses for each note whether nobody outside, the client or the partners read it; after each note the choice goes back to nobody. | [CRM](../../../1-product/what-it-is/in-depth/crm.md) |

---

## People and invitations

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

Who can be invited, how an invitation works from sending to arriving, one person in several agencies, the profile, the name tag, and the settings each person controls.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D1 | One person can belong to several agencies. This is a supported case. | - |
| D2 | A person's name, email and other profile details are one profile, shared with every agency they are in. | - |
| D3 | A personal phone number is shown only if the person chooses to: a setting next to authentication. | - |
| D5 | Display names get a `#id` tag so two people never look the same in a search. Everyone normally sees the name without the tag. | - |
| D7 | When the person who sent an invitation is removed, the invitation is cancelled and gives no access. | - |
| D13 | Removing an inviter cancels pending invitations only. People who already accepted keep their access. | - |
| D14 | The tag is generated automatically and the person can change it. | - |
| D15 | A team manager can invite callers and closers into the teams they run. The owner sees every invitation and can withdraw any. *Researchers too: D369.* | - |
| D22 | Platform staff see a member's phone only through the person's own setting. | - |
| D25 | A person can leave an agency at once. Their leads, tasks and threads go to their managers (or the owner), and the owner can then decide where it goes: all of it to one person, or parts to different people. The same choice applies when someone is removed. | - |
| D26 | A suspended person's leads and threads are held by their managers, who can read and take over. On restore everything not reassigned returns to the person. | - |
| D27 | If an owner's account is closed or disabled, the agency is paused (members read, nobody works) and Caller Whale staff hand it on or close it. | - |
| D28 | An active owner can hand the agency to a member. Both confirm with a second step; the old owner becomes a manager or leaves. *Replaced by D200 where they differ: the old owner may also become an admin.* | - |
| D29 | Name and tag changes are limited (for example twice in 30 days). An old `Name#id` is reserved for 90 days so nobody can pose as its last holder. | - |
| D30 | New accounts start with: people in my agencies find me by name; anyone else needs my exact `Name#id` and sends a request. | - |
| D41 | Each agency sets how long its invitations stay valid. | - |
| D47 | An invitation link lets a new person sign up inside it: email filled in and locked, opening the link confirms the email, and they land in the agency. *How it works with the CRM: D368.* | - |
| D56 | A removed person can be invited back and starts fresh: nothing assigned, old chats only where they are added again. The owner sees they were a member before. | - |
| D57 | A reason for a removal or suspension is optional. If one is written, the person sees it. | - |
| D58 | The record of people changes: the owner sees all of it, managers see their teams', each person sees changes made to themselves. | - |
| D68 | The invited person can decline. The sender sees "Declined" and the seat is freed at once. | 2 |
| D69 | One person can own several agencies, each with its own plan, seats, teams and data. | 13 |
| D71 | A manager inviting with no free seat is blocked and can send the owner a request to add one. Nothing is charged without the owner. | 3 |
| D91 | A "My access" page lists every agency the person belongs to with role and teams, pending invitations, signed-in devices, and a Leave button per agency. | 15 |
| D92 | Every invitation shows the agency's name, when it was created, and the owner's full `Name#id`, with a "Report this invitation" button that goes to staff. New agencies need no approval. | 1 |
| D93 | Pending invitations cannot exceed the agency's free seats, and there is a daily cap. A person can block an agency so it can never invite them again, and report it. | 2 |
| D95 | Managers and deputies must have an authenticator set up, like owners. They are asked for a code at sign-in, not at every action. | 11 |
| D99 | A person can download their profile, settings and personal chats. Agency data belongs to the agency and is exported by its owner. | 15, 9 (lawyer) |
| D106 | Existing people learn about their tag from a one-time note in settings. No email. | 4 |
| D174 | A cancelled or withdrawn invitation sends no email. The invited person sees "This invitation was cancelled" if they open the link or their dashboard. | 2 |
| D175 | An invitation can be resent at most once an hour and three times in total, and extended twice. After that the owner withdraws it and sends a new one. | 2 |
| D176 | An agency can never have more pending invitations than free seats, and no more than 50 new ones in a day. Staff can raise the daily number for a large agency. | 2 |
| D177 | Someone signed in with a different address than the one invited is shown the first letter and the domain of the invited address, for example m•••••@gmail.com. | 1 |
| D186 | A tag is 4 letters and digits, for example #K7P2. Characters that are easily confused (0 and O, 1 and I) are never used. A person changing theirs picks 3 to 8 characters from the same set. | 4 |
| D187 | The tag appears beside a name only when the same name occurs twice in what is on screen. Otherwise names stay clean. | 4 |
| D237 | A person can link Google, Microsoft or Apple to their account and sign in with it. The authenticator rules for owners, admins and team leads still apply. | 35 |
| D238 | The owner can require an authenticator for everyone in the agency. A member without one sets it up at their next sign-in before they can work. | 35 |
| D239 | Resetting a forgotten password needs the email link and either the authenticator or a saved recovery code. Someone who has lost both is checked by support, with a waiting period. | 35 |
| D240 | Each person sees their signed-in devices and can sign any of them out. The owner and admins can sign out every session of a member of their agency. | 35 |
| D241 | A Google, Microsoft or Apple sign-in can be linked to an existing account only while signed in to it, after confirming the provider's email. Invitations still match the account's main email. Apple's hidden relay addresses are accepted this way. | 35 |
| D242 | A sign-in from a new device sends an email and an account notification with the device and rough place, with a "This wasn't me" button that signs it out and starts a password reset. | 35 |
| D243 | The owner can limit their agency's members to sign in only from chosen countries, and only from chosen networks (office internet addresses). | 35 |
| D244 | Each agency sets how long a person can stay idle before being signed out, 8 hours by default. A call in progress never times out. | 35 |
| D336 | The old token invitation path (`#/join?token=`, `/api/v1/invitations/join`) has no server handler left. Its CRM code, test and contract line are removed in step 3, leaving one invitation system. (Problem 15.) | 3 |

### Notes

- D15: a manager cannot invite another manager or into a team they do not run. Inviting clients follows D94 (see the clients file).

### Invitations

- **Explain the order.** The invite form and the Teams screen say what to do first, and the invite form can create a team on the spot.
- **One invitation, everything needed.** An invitation can carry the role, the team, and for a manager the teams they will run. Those teams get their manager when the invitation is accepted. (Problems 1, 2.)
- **Managers invite into their own teams (D15).** A manager can invite callers and closers into teams they run, counted against the agency's seats. The owner sees every invitation and can withdraw any. A manager cannot invite another manager or into a team they do not run; clients follow D94. (Problem 4.)
- **Say why the panels are hidden.** The authenticator screen says that members and invitations open after it. (Problem 5.)
- **Name the agency.** The invitation card and the email show the agency's name and who invited. (Problem 16.)
- **Accept and arrive.** The email link opens that invitation. After accepting, the person is taken into the new agency, and the CRM opens it at the next sign-in. The CRM's "not invited" screen shows pending invitations and lets the person accept there. (Problems 6, 11, 17.)
- **Unverified email.** The Dashboard says "An invitation is waiting. Confirm your email to see it." (Problem 7.)
- **Wrong address.** The error says which address the invitation was sent to, masked. (Problem 8.)
- **Delivery state.** "Not set up" and "failed" are different messages. Resend and "extend by 72 hours" are added, both limited. (Problems 9, 10.)
- **Blocked, not broken.** An invitation whose team is gone or whose seat is taken shows as "Blocked" with the reason; the owner can pick another team or free a seat. A seat is held for a pending invitation, so acceptance does not fail on seats. (Problems 12, 13.)
- **Inviter removed (D7, D13).** When an inviter is removed, suspended or loses the right to invite, their pending invitations are cancelled at that moment and marked "Cancelled: inviter removed". The invited person sees "This invitation was cancelled." A restored inviter does not revive them. Acceptance still checks the inviter as a second guard. (Problem 14.)
- **One system.** Trace the old token path and remove it if nothing uses it. (Problem 15.)
- **Leaving (D25).** A person can leave an agency themselves at once, except its owner. Their work goes to their managers (or the owner) straight away so nothing is unattended, and the owner gets a "Hand on this person's work" screen: all of it to one person, or leads, tasks and threads split between several. The same screen appears when someone is removed. (Problem 19.)
- **Validity (D41).** Each agency sets how long its invitations last, between 1 and 30 days, 7 by default. Resend and extend use that length.
- **New people (D47).** The invitation link opens sign-up with the email filled in and locked. Opening the link proves the address, so the person accepts and lands in the agency in one go. The link works once and only until the invitation ends.
- **Several roles (D45).** One invitation can carry more than one role and more than one team.

### One person, several agencies

- **Profile (D2, D3, D22).** Name, email and avatar are one profile in the auth service; agencies read it and cannot edit it. Per agency there is only role, team, limits and suspension.
- **Phone setting.** In Settings, next to authentication: "Who can see my phone number": nobody (the default), my agency's owner and managers, or everyone in my agencies. The server leaves the number out unless the setting allows it; hiding it on screen is not enough.
- **Each agency sees only itself.** No agency is told about a person's other agencies.
- **Suspension (D26).** A suspended person keeps their place. Their leads and threads are held by their managers, who can read and take over. On restore, whatever was not reassigned returns.
- **Owner gone (D27).** If the owner's account is closed or disabled, the agency is paused: members can read, nobody can work, invitations stop. Caller Whale staff hand it to another person or close it.
- **Handing over ownership (D28).** An active owner picks a member; both confirm with a second step. The old owner becomes a manager or leaves. Until both confirm, nothing changes.
- **Shared devices (D38).** At sign-in: "This is my device" remembers the sign-in; "Shared device" signs out when the tab closes. No lead data is saved in the browser either way.
- **Seats (D46, D432).** A seat is one person in one agency who makes calls or works leads. Inviting an admin or a team lead asks whether they will also make calls; without calls they need no seat.

### Display name tag

- A person's full name is `Alex Morgan#K7P2`. Everywhere in the app shows "Alex Morgan". The tag appears only to tell two people apart in a list, and in the person's own settings.
- The name and tag together are unique. Look-alike letters count as the same letter, and `#` is not allowed in a name.
- Existing people get a tag automatically; no name changes. The existing `username` (the address of a profile page, `0019_username.sql`) stays as it is.
- **Search.** Part of a name finds only people in your own agencies. A full `Name#id` finds exactly one person anywhere, with rate limits, so nobody can list every user.
- **Settings**, next to the phone setting: "Who can find me" and "Who can message me". A new account starts with: my agencies by name, anyone else by exact `Name#id` and a request (D30).
- **Changes (D29).** The name and the tag can each be changed a limited number of times (twice in 30 days to start). The previous `Name#id` cannot be taken by anyone else for 90 days.

### Note on sign-in limits (D243, D244)

A person can belong to several agencies (D1) but signs in once. When agencies set different country, network or idle limits, each agency's limit applies while the person works inside that agency: the person stays signed in, and an agency whose limit is not met is closed to them until it is (for example, outside the allowed network). The strictest idle time applies only to the agency that set it.

### Note on where these screens live (D328, D329)

Everything in this file about managing people (the invite form, team screens, member lists, the hand-on screen) is built in the CRM, not on the website Dashboard. Today those panels are in `apps/website/src/AccessManagement.tsx`; step 3 and step 11 move them. The Dashboard keeps the person's own account, sign-up, plans and billing, and still lists pending invitations.

---

## Teams, roles and leads

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

How teams are built (managers, deputies, admins, agents in several teams), who holds which lead, and how leads move between people and teams.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D43 | A team can have no manager, one, or several equal managers. Each manager can also name deputies, who can read and take over threads but not invite or change people. | - |
| D44 | A caller or closer can be in several teams of one agency and switches the view to the team they want to work in. The switch is a filter, not a lock: alerts for another team's lead still arrive, and opening one switches the view. | - |
| D45 | One person can hold several roles in an agency, for example a manager who also closes. One invitation can carry them. | - |
| D46 | A seat is one person in one agency, however many teams or roles they have. The same person in two agencies is one seat in each. *Amended by D432: someone who only manages takes no seat.* | - |
| D49 | A lead belongs to one team and is assigned to one agent of that team. That team's managers see it; the agent's other teams do not. | - |
| D54 | Every member sees who is in the agency, with role and team. Contact details follow each person's own settings. *Email visibility: D371.* | - |
| D59 | A solo operator who adds callers upgrades in place: the same workspace becomes an agency and keeps its leads, clients and history. | - |
| D62 | A deputy can be any member of the agency. Being a deputy shows that team's leads to them. | - |
| D63 | A team's managers and the owner name and remove its deputies. The owner sees every change. | - |
| D64 | Managers of a team cannot act on each other. Only the owner can. | - |
| D65 | Only the owner creates, renames and deletes teams. | - |
| D66 | A team can be deleted only when it has no members and no leads. The owner moves them first with the hand-on screen. | - |
| D67 | An agent taken out of one of their teams leaves that team's leads and threads with the team; its managers reassign them. The agent keeps their other teams' work. | - |
| D78 | An agent in several teams opens on the last team used, and has an "All my teams" view where each lead is marked with its team. | 11 |
| D97 | An agent can be in at most 5 teams of an agency (a starting number). | 11 |
| D98 | With several roles, including an agency's custom roles, a person can do what any of their roles allows. A restriction placed on the person always wins over a role. | 11 |
| D100 | An owner can name admins. An admin can do everything the owner can with people, teams and settings, but cannot change the plan, hand over or close the agency, or remove the owner. Wherever this plan says "the owner" for people, teams and settings, an admin can too. | 11 |
| D101 | The owner and admins can be assigned leads in any team without being added to it, and then take a seat like anyone who works leads. *Amended by D432: they take one only while they make calls.* | 11 |
| D102 | Handing on a person's work covers their leads and lead threads, open tasks and callbacks (due times kept), open deals at their stage, and notes (which stay on the lead). Unsent drafts are discarded. | 12 |
| D108 | The owner and admins move a lead between any teams. A manager moves a lead only between teams they run. | - |
| D109 | A handoff from a caller to a closer stays inside one team. Sending a lead to another team's closer is a team move (D108). | - |
| D110 | An imported list belongs to the team chosen at import. The person importing picks a team they belong to or run; the owner and admins can import into any team. The leads start unassigned in that team. | - |
| D111 | Managers and deputies hand out a team's unassigned leads. Each team has a setting for whether its agents may also claim them. | - |
| D112 | When the same person or property is imported into a second team, that team sees "This lead already exists in another team" without the details. The owner or an admin chooses which team keeps it, or that both keep their own copy. | - |
| D114 | A manager who runs several teams gets the same team switch and "All my teams" view as agents (step 11). | - |
| D115 | A manager sees reports for the teams they run. Agency-wide totals and other teams' numbers are for the owner and admins. | - |
| D124 | By default an agent sees only their own leads. Each team can switch on "agents see the whole team's leads", read-only. | 20 |
| D125 | A team's managers can switch on a leaderboard for the team. Without it, each agent sees only their own numbers. | 20 |
| D154 | The owner or an admin sets the agency's pipeline stages. A client's work can have its own stages when it needs them. Teams and agents cannot change stages. | 28 |
| D155 | Closers have availability for appointments. A caller of the same team sees the free slots and who is responsible for each, and books one; the closer is notified and it appears on their calendar. If the closer is live on the call with the caller, they can help set the right time during it. | 28 |
| D156 | A closer manages their own free slots. The team's managers, admins and the owner can also set or limit the range of slots for a closer. | 28 |
| D157 | A closed deal is credited to everyone who worked it, by role: the caller who set it and the closer who closed it, with the team and the client. Reports and any commission use those records. | 28 |
| D158 | A person can connect their Google Calendar to their account. Caller Whale reads only when they are busy, not what the events are, so those slots are not offered, and adds Caller Whale appointments to their calendar. | 28 |
| D159 | A Google Calendar event for an appointment holds the time and a link back that opens the lead inside the right agency. Names and phone numbers stay in Caller Whale, so a personal calendar never holds an agency's lead data. | 28 |
| D160 | When a person leaves an agency, that agency's events are removed from their Google Calendar, and the appointments go to whoever receives their leads and appear on that person's calendar. | 28, 12 |
| D162 | The owner and admins can export any leads. A manager can export their own teams' leads only if the owner switches that on. Agents never export. Every export is recorded with who, what and when. | 30 |
| D163 | By default agents see only the last digits of a lead's phone number and call or text with a button. The owner can switch full numbers on per team. Managers and above always see them. | 30 |
| D164 | When a person opens or scrolls through far more leads than usual, the owner and admins are told and that person is slowed for a while. Nothing is blocked outright. | 30 |
| D165 | Each lead keeps a record of who opened it and when, visible to the owner and admins, kept for a set time. | 30 |
| D178 | On screen the role that runs a team is called "Team lead", and its deputy "Deputy lead". This plan's word "manager" means the team lead; the stored role key stays `manager`. | 11 |
| D179 | An agency can have at most 3 admins (a starting number). Staff can raise it for a large agency. | 11 |
| D180 | The team switch sits in the header beside the agency name and opens a short list with "All my teams". People in one team see no switch. | 11 |
| D181 | When the new team rules are switched on, every existing team keeps its lead and its members exactly as they are. The new abilities are simply available afterwards. | 11 |
| D182 | Work waiting to be handed on stays with the team leads, who can work it. The owner and admins get a reminder after a few days that it is still waiting. | 12 |
| D183 | Each team sets a maximum of open leads per agent. An agent at the limit cannot claim more until they finish or release some. | 20 |
| D184 | The record of people changes is kept 2 years. The record of who opened a lead is kept 90 days. The lawyer may adjust both. | 16, 30, lawyer |
| D217 | Every imported number is checked against the agency's do-not-call list, Caller Whale's own database and any registry the agency subscribes to, before any calls start. Blocked rows are kept but marked, and the import summary says how many. | 20, 25 |
| D218 | The checks at import are charged to the client the list is for and to the team it goes to. When there is no client budget, the agency's own allowance pays. The import shows the cost before it starts. | 20, 22 |
| D219 | The person who imported a list, or a team lead, can remove the whole list within 24 hours if none of its leads has been called, texted or edited. After that, leads are removed one by one. | 20 |
| D220 | One import can be as large as the agency's remaining lead allowance. Large files are read in parts and the person can keep working meanwhile. | 20 |
| D221 | The owner, admins and team leads can run skip tracing. An agent can ask for a lead to be traced, and a team lead approves. It is paid from the lead's client and team budget. | 20, 22 |
| D222 | A traced number that turns out to be blocked is saved on the lead, shown as blocked, and cannot be called or texted, so it is never paid for again. | 20, 25 |
| D224 | Each agency sets how long a lead nobody works is kept (for example 2 years without contact). Before deletion the owner gets a list and can keep any lead with a reason. The lawyer sets the longest period allowed. | 20, lawyer |
| D225 | The owner's overview opens with what needs them today: waiting hand-ons, seat requests, blocked invitations, budgets running low, numbers losing health, overdue callbacks across teams. Numbers and charts come below. | 32 |
| D226 | A team lead's overview opens with their team right now: who is available, on a call or on a break; unanswered lead texts; overdue callbacks; unassigned leads. Today's results come below. *Amended by D406 (shift and Meeting).* | 32 |
| D227 | The owner, admins and team leads can schedule a weekly or monthly report to themselves or to a client's people inside Caller Whale. The email holds totals only; the details open in Caller Whale. | 32 |
| D228 | Reports use the agency's time zone, so everyone sees the same numbers. A team with its own hours still reports in the agency's zone. | 32 |
| D229 | Whoever holds a lead sees everything done on it for that client, by anyone, so they never repeat a call or contradict an earlier promise. | 20 |
| D230 | The owner and admins define lead fields per agency or client. Team leads create tags for their teams. Agents fill fields and apply existing tags but create neither. | 20 |
| D231 | Two copies of the same person for the same client can be merged by a team lead, admin or owner. History, threads and numbers are combined, and the merge can be undone for 7 days. | 20 |
| D232 | Agents and team leads can archive a lead (reversible). Only the owner and admins delete permanently, with a confirmation. A person's request to be erased is handled by the owner. | 20, lawyer |
| D248 | An agency can send a lead to another agency. Only the owner or an admin sends it, finding the other agency by its owner's Name#id, and only the receiving owner or an admin accepts it, into a team and client of theirs. | 37 |
| D249 | A sent lead carries its contact details and a note from the sender. Calls, recordings, texts and internal notes stay with the sending agency, and its client's data never leaves. | 37 |
| D250 | The sending agency keeps a closed copy marked "Sent to" the other agency. It is told only whether the lead was accepted and, if both agree, when the deal closes. It cannot see the receiver's work. | 37 |
| D251 | Every block on a sent lead's numbers goes with it, and the receiving agency cannot lift a block that came from the sender. Caller Whale's own database applies anyway. | 37, 25 |
| D252 | The receiving agency can decline a sent lead with an optional reason. The sender is told and its copy reopens as a normal lead. | 37 |
| D253 | The two owners can note an agreed referral fee on a sent lead. Caller Whale shows it to both and reminds them when the deal closes. The money changes hands outside Caller Whale. | 37 |
| D254 | Before sending a lead to another agency, the sender must confirm the person agreed to be passed on. The confirmation is recorded with the date. The lawyer confirms the wording and when it is needed. | 37, lawyer |
| D260 | Tasks are given down the team tree: the owner and admins to anyone, team leads to their teams' people and deputies, agents only to themselves. | 20 |
| D261 | A task is visible to the person, whoever gave it, their team leads, the owner and admins. A task on a lead is also visible to whoever holds the lead next. | 20 |
| D262 | A person is reminded when a task is due. If it is still open a day later, whoever gave it is told. A task someone gave themselves only reminds them. | 20 |
| D263 | A task can repeat daily, weekly or monthly. Each time is its own task, so missing one does not hide the next. | 20 |
| D264 | Removing a person ends their access to that agency at once on every device. The records of exports and lead views show what they looked at recently. What they remember or wrote down is a matter for the agency's own contracts. | 12, 30 |
| D265 | Agencies stay blind to each other. Caller Whale never compares one agency's leads or people with another's, even when a person moves from one to the other. *Settled by D349.* | - |
| D280 | A deal's money (offer, contract price, expected profit) is seen by the closer working it, the team's leads and deputies, admins and the owner. Callers see the deal's stage but not its figures. | 28 |
| D282 | A property is its own record within a client's work, and the people linked to it (owner, tenant, heir) are leads. Notes about the property are shared by everyone working any of its leads for that client. | 20 |
| D286 | Each lead shows its own local time and whether it is inside calling hours now. Tasks, appointments and everything else show in the viewer's own time zone. | 20 |
| D283 | When a deal closes, its lead is marked "won" and leaves the calling queues. Follow-ups happen only through tasks someone creates. It still counts for credit, reports and any commission. | 28 |
| D337 | The researcher role is switched on in step 11. A researcher prepares leads in their teams (import, clean, merge, skip-trace within budget, tag) and hands them to the team's unassigned pool. They never call or text and never see deal money. | 11 |
| D339 | A researcher takes a cheaper seat than callers and closers, since they never call or text. Its price is set with the step, from its real cost (D291). | 11, 22 |
| D369 | Team leads can invite researchers into teams they run, as they do callers and closers. A person with several roles takes the most expensive of their roles' seats, once per workspace (D46). *Amended by D432: a team lead takes one only while they make calls.* | 3, 11 |
| D371 | In the directory everyone sees names, roles and teams. A member's email is visible only to the owner, admins and that person's own team leads. | 16 |
| D432 | A seat is for someone who makes calls or works leads. Callers, closers, researchers, a person working alone and any role the agency made always take one. The owner, admins and team leads take one only while they make calls; without calls they are free, on every plan and in any number, and still read, assign, coach and answer texts. So Solo fits one person who does everything, or one caller with managers above; Duo the same with two callers; Team is for 3 or more people who call. The owner turns anyone's calls on or off, an admin their own and the team leads'; turning them on needs a free seat. When a plan shrinks, managers who are not kept stop calling and are not suspended. *Changes D46, D340 and D369 on who takes a seat; builds on D101.* | 11 |

### Notes

- These decisions change rules the authorization service enforces today (`services/authz/tree.go`): exactly one team per caller or closer, at most one manager per team, and a manager who is not also a caller or closer.
- D112: when both teams keep a copy, the two copies are separate records with separate threads, and "do not call" still blocks both if either is marked (see the do-not-call file).
- Suggested and turned down, recorded so it is not raised again: a lock that makes a person select an active team before a lead thread can be opened. The team switch is a filter (D44).

### Teams, roles and seats

These change rules the authorization service enforces today (`services/authz/tree.go`): exactly one team per caller or closer, at most one manager per team, and a manager who is not also a caller or closer.

- **Managers.** A team has no manager, one, or several with equal rights. A team with no manager is run by the owner.
- **Deputies.** A manager or the owner can name deputies for a team. A deputy can read the team's lead threads and take them over. A deputy cannot invite, change roles, suspend or set limits.
- **Several teams.** A caller or closer can be in more than one team of an agency. The CRM shows a team switch that filters what is on screen. It is a filter, not a lock: an alert for another team's lead still arrives, and opening it switches the view.
- **Several roles.** A person can be a manager and also a closer or caller.
- **Manager rights with several managers.** Any manager of a team can suspend, restrict and set limits for that team's callers and closers, and invite into it. Two managers acting on the same person at once: the later change wins and both are recorded.
- **Seats.** One person in one agency is one seat, whatever their teams and roles.
- **Managers are equal (D64).** Managers of a team cannot suspend, restrict or remove each other; only the owner can.
- **Teams (D65, D66).** Only the owner creates, renames and deletes teams. A team with members or leads cannot be deleted; the owner empties it first with the hand-on screen. This also removes the "team deleted before acceptance" failure for an invitation into a team that still has people.
- **Deputies (D62, D63).** Any member of the agency can be a deputy of a team. The team's managers and the owner name and remove them.
- **Leaving one team (D67).** An agent taken out of one team leaves its leads and threads with that team.
- **"Their manager"** for an agent in several teams means the managers of the team the lead belongs to (D49).
- **Team chat (D52).** Each team has one automatic chat that follows the team's membership. It cannot be deleted while the team exists.
- **Directory (D53, D54).** Every member can see who is in the agency and start a chat with any of them.
- **Reasons and record (D57, D58).** A reason is optional and shown when written. The owner sees the whole record of people changes, managers their teams', each person their own.
- **Coming back (D56).** A removed person can be invited again and starts fresh.
- **Solo to agency (D59).** The same workspace is upgraded; nothing is copied or moved.

---

## Chats

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

Personal chats, agency chats and lead threads: how they are kept apart, who can message whom, blocking and reports, takeover of a lead thread, and notifications.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D6 | Chats between people need no agency ("personal chats"). Anything with a lead or a real phone number is locked to one agency, and every participant must be in that agency. | - |
| D8 | The extra protections for personal chats (message requests, block, report, limits) are built with them, not later. | - |
| D9 | A lead thread is reachable only while the person is working inside that agency's workspace. Being a member is required but not enough: from another agency's workspace or from Personal it is not shown, fetched or stored. The thread belongs to the agency. | - |
| D10 | Personal chats are a separate space in the Inbox and live in **their own database**, served by the same messaging service. | - |
| D11 | A stranger can be reached only by their full `Name#id`, and their first message is a request the other person accepts. | - |
| D12 | Platform staff can read reported messages only (with a few before and after for context). Report copies are kept 90 days. | - |
| D16 | A lead thread follows the lead: whoever may see the lead may see its thread (the assigned agent, that team's manager, the agency owner). | - |
| D17 | In a lead thread one agent sends. The manager and owner read, leave internal notes, and can **take over** to send in the agent's place. | - |
| D18 | After a takeover the manager or owner hands control back. The agent can ask for it back; they cannot take it. The lead sees no change. | - |
| D19 | A lead moved to another agent or team takes its thread and full history with it. The previous agent loses the thread. | - |
| D20 | When an agent leaves or is removed, their lead threads go to the team's manager (to the owner if the team has none). | - |
| D21 | A lead's unanswered text waits with the agent; after a time each agency sets (15 minutes by default) the team's manager is told and can take over. | - |
| D23 | An agency owner cannot read the agency's internal chats they are not in. Lead threads are different and always visible to the owner. | - |
| D24 | Agency chats cannot be blocked. A member can mute, archive or hide them. Blocking is for personal chats. | - |
| D31 | A blocked person is told ("You cannot message this person"). | - |
| D32 | In a shared personal group, a blocker and the blocked both stay; each one's messages are hidden from the other and can be shown on demand. Nobody else is told. | - |
| D33 | A block covers personal chats only. Work chats between the same two people in a shared agency continue; the blocker is told this when blocking. | - |
| D34 | A block closes every route: direct message, request, search, and being added to a group together. A new account made to get around a block is abuse. | - |
| D35 | Unblocking brings the old conversation back. Messages attempted during the block were never delivered and do not appear. | - |
| D36 | Personal chats allow what agency chats allow (text, replies, reactions, polls, GIFs, and photos and files when built), minus the lead card and lead location. | - |
| D37 | When an account is deleted its messages stay for the others, shown as "Deleted user". Agency chats and lead threads stay with the agency. | - |
| D39 | Activity in an agency the person is not working in shows as a badge on the switcher and as a notification in its own category, with no details. | - |
| D40 | Notifications have categories: this agency's work, other agencies, personal chats, account and security. The notification screen has Read and Unread tabs. Each person can switch a category off, except account and security. | - |
| D42 | An agency cannot limit or hide its members' personal chats. | - |
| D48 | When a team has several managers, all of them and their deputies are told about an agent's handed-on threads and unanswered texts. The first to act holds it and the others see who. | - |
| D50 | After reviewing a report, staff can warn the person, limit their personal chats for a period, suspend the account, or dismiss. A suspension applies across Caller Whale; each affected agency owner is told the member is suspended, not why. | - |
| D51 | Clients and partners see only the partner threads shared with them inside an agency, and have a Personal space like anyone else. | - |
| D52 | Every team gets its own team chat automatically. Managers, deputies and agents join and leave it as they join and leave the team. | - |
| D53 | Inside an agency, any member can start a chat with any other member. | - |
| D55 | A message can be edited for 15 minutes (marked "edited") and deleted at any time (leaving "Message deleted"). A text already sent to a lead cannot be edited or unsent. | - |
| D60 | Personal chats start with: 20 new people a day, 5 pending requests at a time, 30 messages a minute, groups up to 50 people. | - |
| D61 | Reports are reviewed by the platform owner and cofounder only, with a second step, and every look is recorded. | - |
| D72 | Agency chats always show read status and online status. In personal chats each person chooses; hiding yours hides others' from you. | 8, 16 |
| D73 | A personal group has an owner (its creator) who can name admins. Owner and admins add and remove people; anyone can leave. Someone added by a person they do not know gets a request first. | 7 |
| D74 | Each agency has an announcements channel with every member in it. Only the owner and managers post; everyone can react. Posts marked important cannot be muted. *Settled by D350.* | 16 |
| D75 | An agency's internal chat messages are kept while the agency exists. Lead threads follow the lead's record and the legal rules for texts. | 9 (lawyer) |
| D76 | Takeover follows rank: owner over manager, manager over deputy, deputy over agent. Control is handed back down the same way. | 10 |
| D77 | If the holder of a taken-over thread does not answer a new text within the agency's wait time, control returns to the agent and both are told. | 10 |
| D79 | The owner sets the agency's working hours and time zone. A team can have its own hours. They control the unanswered-text wait. | 10 |
| D84 | Outside the app, notifications can reach a person by browser notification, by email for important things (invitations, security, an unanswered lead text), and by a daily email digest. Each can be switched off; a person can choose nothing outside the app. A browser notification shows no lead details. | 14 |
| D85 | Each person can set quiet hours. Account and security alerts still come through. Work alerts also pause outside the agency's working hours. | 14 |
| D86 | Agency chats have `@person`, `@team`, `@everyone` and `@managers`. In large groups and announcements only the owner and managers can use `@everyone`. | 16 |
| D87 | People can search message text, only in conversations they belong to and only in the space they are in (one agency, or Personal). Never across agencies. | 16 |
| D88 | Personal chats have automatic protection: someone whose requests are mostly declined or reported is slowed down, then limited until staff review. It works from counts, not from reading messages. | 7 |
| D89 | A person limited or suspended after a report can appeal once. A different reviewer decides (for now, whichever of the owner and cofounder did not make the first decision). | 7 |
| D90 | A link from someone not yet accepted shows a warning before it opens. When files are built, only common safe types are allowed and they are scanned. | 7 |
| D96 | Internal notes in a lead thread are read and written by everyone who can see the thread, and move with it on reassignment. | 10 |
| D185 | A member can mute the automatic team chat but cannot leave it while they are in the team. | 16 |
| D190 | Before accepting a message request the receiver sees the sender's name, tag and first message as plain text: links are not clickable and pictures are not shown. The sender cannot tell whether it was opened. | 7 |
| D191 | An unanswered message request is removed quietly after 30 days. The sender can send one new request to the same person after another 30 days. | 7 |
| D192 | A declined request looks the same to the sender as one still waiting. A decline counts toward the automatic spam protection. | 7 |
| D193 | A report in personal chats has four reasons: spam or scam, harassment or threats, sharing an agency's lead data, pretending to be someone else. | 7 |
| D195 | The report queue shows "harassment or threats" first, then everything else oldest first. A person with several open reports appears once, with all of them together. | 7 |
| D196 | Threat reports are looked at within a day and others within 3 days. A report waiting longer sends the owner and cofounder an email reminder. The reporter is told when it is reviewed. | 7 |
| D197 | Notifications older than 90 days, read or unread, are removed. What they pointed to is never affected. | 14 |
| D198 | Many notifications of the same kind at once are grouped into one line ("40 leads were assigned to you") that opens the list, with one browser pop-up for the group. | 14 |

### Notes

- D84: all four delivery options were ticked, including "nothing outside the app". Recorded as: the three channels exist and the person can switch all of them off.
- D10 changed the earlier design. Personal chats do not share tables with agency chats; they have their own database.

### Chat separation

**Three kinds of chat**

| Kind | Belongs to | Who can be in it | Leads or real numbers |
| --- | --- | --- | --- |
| Personal chat (direct or group) | The people in it | Any Caller Whale users | Never |
| Agency chat (direct or group) | The agency | Members of that agency | No |
| Lead thread | The agency | Members of that agency with access to the lead | Yes |

A lead thread belongs to the agency, not the person (D9). It can be opened only from inside that agency's workspace: the request must name that agency and pass its access check, which is how every agency request already works. From another agency's workspace or from Personal it does not appear in lists, search, notifications' text or the cache; only that agency's unread badge in the switcher shows something is waiting. When someone leaves or is removed, the history stays with the agency and they can no longer read or continue it.

The same holds for agency chats: they are opened from inside their agency's workspace only.

**Enforced in the database, not only on screen**
- **Two databases (D10).** Personal chats live in their own database ("Caller Whale Personal Chat PostgreSQL", private, like the messaging database). The agency database keeps its required agency id on every row, unchanged. The messaging service connects to both: one codebase for replies, reactions and polls, and no table ever holds both kinds.
- The personal database has no lead column, no external number and no text-message transport at all, so a lead thread cannot exist there. Its row security shows a conversation only to its members.
- A personal request can reach only the personal database, and an agency request only the agency database. The route decides which, never a value sent by the app.
- A conversation never changes kind. There is no "move to an agency" and no "make personal".
- The contact card and lead location attachments are refused in personal chats by the server.
- **Roster sync.** Removing someone from an agency removes them from that agency's conversations at that moment. (Problem 21.)
- **Limit to be honest about:** nobody can stop a person typing a lead's number by hand. The terms forbid it, and any member can report it.

**Who can message whom**
- People who share an agency can start a personal chat directly.
- A stranger found by full `Name#id` sends a **message request**. Nothing more is delivered until the person accepts. Group invitations from people they do not know work the same way.
- **Block** and **report** are in every conversation. A report stores a copy of the reported messages, with a few before and after, for platform staff, who can read nothing else (D12). Copies are deleted after 90 days.
- **Limits:** new personal chats per day, a per-person send rate (the Redis-backed limit already on the "not built" list in `messaging-rollout-status.md`), and a smaller size for personal groups.

**Blocking (D24, D31 to D35)**
- Blocking exists in personal chats only. Agency chats can be muted, archived or hidden, never blocked; a problem with a teammate goes to a manager or the owner.
- The blocked person is told: "You cannot message this person."
- A block closes every route between the two: direct messages, requests, search, and being added to a new group together.
- In a personal group both are already in, both stay. Each one's messages are hidden from the other ("Hidden message, show"), and nobody else is told.
- If the two share an agency, their work chats continue. The person blocking is told this at the moment they block.
- Unblocking brings the old conversation back. Messages tried during the block were never delivered.
- A new account made to get around a block can be reported as abuse.

**After a report (D50)**
- Staff can warn, limit personal chats for a period, suspend the account, or dismiss. The reporter is told it was reviewed.
- A suspension applies across Caller Whale. Each agency the person is in is told they are suspended, not why.

**Other rules**
- Personal chats carry what agency chats carry, minus the lead card and lead location (D36).
- An agency owner cannot read agency chats they are not in (D23), and no agency can limit or hide personal chats (D42).
- A deleted account's messages stay, shown as "Deleted user" (D37). *The lawyer may change this.*
- Clients and partners see only partner threads shared with them inside an agency, and have their own Personal space (D51).

**Requests and live updates**
- Personal routes need a signed-in person with a confirmed email, and no agency.
- The live channel stays one per person. A prompt with no agency is Personal. A prompt for the current agency fetches as today. A prompt for another agency only raises that agency's badge in the switcher; nothing is fetched or stored.

**Screens (web)**
- The Inbox gets a switch between the agency and Personal. Personal does not change when the agency is switched.
- New personal chat: search by name or `Name#id`. A "Requests" row above the list. Block and report in the conversation menu.

### Lead threads

Lead threads are not built yet (the schema has the columns, no request creates them; they arrive with the SMS stage in `messaging-sms-voice.md`). These rules are for when they are.

- **Access follows the lead (D16).** Opening a thread asks "may this person see this lead?" The answer comes from the same rule that already gives tasks and leads only down the team tree, and is remembered for a few seconds. *How the core service decides lead access by team has not been read yet.*
- **One sender (D17).** The assigned agent sends. The team's manager and the owner can read, and can leave internal notes the lead never receives (the database already refuses to send a note by text).
- **Takeover (D17, D18).** A manager or the owner presses "Take over". From then on they send and the agent can only read. Everyone in the thread sees who holds it. The agent can press "Ask for it back", which notifies the holder; only the holder gives it back. The lead sees the same number and the same thread. Inside the app every message shows who really sent it, and each takeover and hand-back is a line in the thread and in the agency's activity record.
- **Reassignment (D19).** Moving the lead moves the thread with all its history. The previous agent stops seeing it at once.
- **Agent leaves (D20, D25, D48).** Their threads go to the team's managers and deputies, or to the owner when the team has none. All are told; the first to act holds the thread and the others see who. The owner can then hand the work on as they choose. This runs in the same step that removes the person from the agency's conversations (roster sync).
- **Unanswered texts (D21, D48).** A reply from a lead waits with the agent as unread. After the agency's wait time (set in the agency's settings, 15 minutes by default, counted in working hours) the team's managers and deputies are notified, and the first to act takes over.
- **Lead ownership (D49).** A lead belongs to one team and one agent of that team. An agent in several teams sees each team's leads under that team; a team's managers never see the agent's leads from another team.

### Notifications

- **Categories:** this agency's work; other agencies; personal chats; account and security.
- **Other agencies** carries no details: "New activity in Agency B", plus the badge on the switcher.
- **The notification screen** has Read and Unread tabs, and filters by category.
- **Settings:** each category can be switched off, except account and security (invitations, sign-ins, role changes, suspension, removal).

---

## Clients

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

A client is the person or business that hired the agency to work for them. It is not a lead reached by cold calling. This file covers how work is organised by client and what a client sees.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D126 | Every list and lead belongs to a client. A list is marked at import with the client it is for and with who supplied it: the client, or the agency. An agency working only for itself has one built-in "own business" client. | 23 |
| D127 | A client who signs in sees: results and reports for their work (no names or phone numbers), the leads or briefs the agency shared with them, a conversation with the agency, and the usage and cost of their work. | 23 |
| D128 | A team can work for several clients. A lead carries both a team and a client. The team's agents see leads of every client the team works for; a client never sees the agency's other clients. | 23 |
| D132 | When a client stops working with the agency, lists the client supplied are exported to them and removed from the agency after a set time. Lists the agency supplied stay with the agency, no longer marked with that client. | 23, lawyer |
| D133 | The same person or property in two clients' lists is two separate records with separate histories. Neither client can learn the other has it. The owner and admins see a quiet marker that it exists twice. | 23 |
| D134 | The agency invites a client's main contact. That person adds and removes their own colleagues, who see the same client view. All are free seats. | 23 |
| D136 | A client hears a recording or reads a conversation only when the owner, an admin or the lead's team managers share that specific one. | 23 |
| D137 | Each client has one conversation with the people the agency names for them: the owner, admins and chosen managers. Agents are in it only if added. | 23 |
| D138 | The agency can send the calling script and the list summary to the client for approval. Whether approval is required before work starts is a setting per client. | 23 |
| D223 | A lead's data is never shared between the agency's clients. A number traced or a note written for one client's lead is never used for another client's copy, and each client pays for its own. | 23 |
| D245 | A partner is another business working on the same deals as the agency, for example a lender, a title company or another agent who helps close a client's deals. Partners see only what is shared with them on specific leads, and are free seats. | 23 |
| D246 | A client who hired two agencies has one sign-in and a switcher, like anyone in several agencies. Each agency sees only its own work for them, and neither knows about the other. | 23 |
| D247 | The owner can create a website form (a link or an embed) for a client. Each submission becomes a lead for that client in a chosen team, is checked against the block lists, and records the person's consent. | 36 |
| D255 | A partner sees the details and documents shared with them on a lead and can message the agency in that lead's partner thread. Partners never call or text the lead through Caller Whale. | 23 |
| D256 | Anyone holding a lead can attach files to it. Only team leads, admins and the owner can share a file with a client or partner. Every share is recorded and can be withdrawn. | 38 |
| D257 | Files on leads can be PDF, Word, Excel or common images, up to 25 MB each. Each file is scanned before anyone can open it, and storage counts against the agency's plan. | 38 |
| D258 | A shared file shows who opened or downloaded it and when. A shared link stops working when withdrawn or after a set time. | 38 |
| D259 | Signing documents is not part of this plan. Signing happens in the tools agencies already use, and signed copies are uploaded back to the lead. | - |
| D281 | Reports show a client their deal count and total value. A single deal's figures appear to them only if the agency shares that deal. | 23, 32 |
| D172 | The client's screens, reports and emails show the agency's name and logo, with a small "Powered by Caller Whale". | 23 |
| D94 | The owner invites any client or partner. A manager can invite a client only to share things belonging to their own teams. | 3 |

### Notes

- D94 replaces the earlier limit that a manager cannot invite a client.
- D132 and the lawyer: who supplied a list decides who may take it away. The periods and the wording belong in the contract and privacy review.

---

## Calls, scripts and budgets

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

Phone numbers (the agency's, given to people or teams since D395), recordings, joining a live call, scripts and the AI's suggestions, call review, commission, and how paid usage is shared and limited.

How calls must work is being agreed topic by topic in [calls and texts](calls-and-texts/README.md) (D392 onwards), which wins where they differ.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D116 | Each team has its own phone numbers, given by the owner or an admin. A team without one uses the agency's default number. *Amended by D395.* | 21 |
| D117 | A lead that moves to another team keeps the number it already knows, so replies still arrive. New leads of a team use that team's number. *Amended by D396.* | 21 |
| D118 | Call recordings and transcripts are open to the same people as the lead thread, and move with the lead. | 21 |
| D119 | A manager or deputy can join an agent's live call: listen silently, speak only to the agent, or take the call over, by rank as in D76. The agent always sees that someone joined. Whether the lead must be told depends on the law where they are. | 21, lawyer |
| D150 | When a lead calls back, it rings the agent assigned to that lead. If they are busy or away it rings the team's other available agents, then its managers, then goes to voicemail in the lead's thread. *Replaced by D397.* | 21 |
| D151 | Calls and texts are blocked outside the allowed hours in the lead's own time zone. Caller Whale sets the legal window by the lead's location; an agency can make it shorter, never longer. | 21, lawyer |
| D152 | Agents have a status: available, on a call (automatic), on a break, off (set by the agent). Inbound calls, unanswered-text alerts and assignments use it, and managers see their team's status. *Amended by D406.* | 21 |
| D153 | A callback that comes due while its agent is away stays with the agent, flagged overdue. After the agency's wait time the team's managers and deputies are told and can give that one call to someone else. | 21 |
| D210 | The owner, admins and team leads write text templates per client or team, with fields such as the lead's first name. Agents pick one and can edit it before sending. | 10 |
| D211 | A text can be scheduled. It is sent only inside the lead's allowed hours and is cancelled automatically if the number is blocked before then. | 10 |
| D212 | Only the owner, admins and team leads can send one message to many leads, within budgets and calling hours. Each lead still gets their own thread. | 10 |
| D213 | Each number is checked (mobile, landline, disconnected) the first time it is about to be used, paid from the budget. Landlines are not texted, disconnected numbers are marked, and the result is kept so a number is never paid for twice. | 21 |
| D214 | A lead not contacted for a long time (6 months to start) has its number checked against the reassigned-numbers database before the next contact. The lawyer confirms which countries need it. | 21, lawyer |
| D215 | When someone answers "wrong number", the number is removed from that lead and blocked for anyone tied to it. The lead stays, waiting for a new number. The person who answered is not added to anything. | 21 |
| D216 | The owner and admins see a health score for each sending number. A number starting to be flagged as spam is slowed automatically and the owner is told, before carriers block it. | 21 |
| D268 | Each agency registers its own texting brand with the carriers (US 10DLC). The owner enters the business details during setup and Caller Whale submits the registration. An agency cannot text until it is approved, so one agency's behaviour cannot get the others blocked. | 39 |
| D269 | Staff see each agency's complaint and opt-out rates. Above a threshold the owner is warned, then sending is limited, then the agency is suspended until staff review. Each step is recorded and the owner can appeal. | 39 |
| D270 | A new agency can set up, import and invite freely, but calling and texting open only after its business details pass the registration check, with a quick staff look for the first agencies. *Amended by D431: calls do not wait for the check.* | 39 |
| D276 | The owner switches call recording on for the agency or for chosen teams. When it is on, Caller Whale plays or prompts the notice the lead's state requires (some states need everyone's consent). The lawyer confirms the wording. | 21, lawyer |
| D277 | An agent can pause and resume recording during a call. The recording shows where it was paused and for how long, and captions pause with it. | 21 |
| D278 | Team leads, admins and the owner record voicemail messages per client or team. An agent picks one on reaching a voicemail; it plays while the agent moves to the next call. *Amended by D423 and D424.* | 21 |
| D279 | Agents dial one lead at a time; auto dial moves to the next after each outcome. Caller Whale does not dial several numbers at once, since abandoned calls are strictly limited by law. *Replaced by D404.* | 21 |
| D285 | Captions and the AI's call suggestions work in English at opening, with Spanish next. The app's own screens stay in English (D171). | 26 |
| D316 | Link clicks in emails to leads are recorded on the lead. Email opens are not tracked. | 29 |
| D317 | Every email to a lead carries an unsubscribe link and the agency's address. Unsubscribing blocks email to that address for the agency, like a text opt-out. | 29, lawyer |
| D318 | A lead's email reply goes into the lead's record, with the same wait-then-tell-the-team-lead rule as an unanswered text (D21). | 29 |
| D319 | Agents email leads only from the agency's or a client's domain (D161), never from a personal mailbox, so lead conversations never leave the agency with a departing agent. | 29 |
| D320 | The in-app assistant can summarise a lead's history, draft texts and emails (the agent edits and sends them; it never sends on its own), summarise each call afterwards with a suggested outcome for the agent to confirm, and answer "how do I" questions about Caller Whale. | 26 |
| D321 | Only AI services contracted not to train on or keep what is sent are used. | 24, 26 |
| D322 | Drafts and summaries an agent saves or sends become part of the lead's record. What the agent asked the assistant privately is not shown to anyone. | 26 |
| D323 | Assistant use is part of the AI feature's price (D289) and is drawn from team and client budgets, with a per-person daily cap against runaway use. | 26, 22 |
| D324 | An agency can agree to let Caller Whale learn from its data. Only general patterns are used, with every name, number, address and client detail removed. Raw calls and texts never leave the agency. D146 stays the rule for every agency that has not agreed. | 45 |
| D325 | An agency that agrees gets a lower price on AI features for as long as it keeps agreeing. | 45 |
| D326 | Before any of an agency's data is used: the owner signs a separate agreement in Caller Whale (not part of the general terms) and can withdraw it at any time; each client agrees for its own part; the lawyer checks that the agency's notice to leads covers this use; and a check confirms no personal details remain in the patterns. | 45, lawyer |
| D327 | When an agency withdraws, nothing new of theirs is used and the discount stops. Patterns already learned stay, which the agreement says up front. | 45 |
| D359 | When a lead asks to be called back ("call me at 5", "call me tomorrow"), the captions detect it and offer a callback with the time filled in, in the lead's time zone and inside calling hours. The agent confirms or changes it with one click. | 26 |
| D360 | When a lead agrees to meet during a call, the captions notice it and open the booking panel with the team's closers' free slots (D155), so the caller books during the call. | 26, 28 |
| D361 | When a call ends, its outcome is pre-selected from what was said. The agent confirms with one click or picks another. Quick outcomes still work as they do today. | 26 |
| D362 | Calls produce only practical signals with a clear action, such as "asked about price", "wants to sell soon" or "mentioned another buyer". People are not scored on mood. | 26 |
| D372 | Assistant use not about a lead (a "how do I" question) is charged to the workspace's general allowance, within the daily cap. Anything about a lead is charged to its team and client (D323). | 26, 22 |
| D161 | Email to a lead is sent from the agency's own sending domain, or from one connected for a client. Replies come back into the lead's record, not to a personal inbox. | 29 |
| D142 | Calling scripts belong to a client, written by the owner, admins or the managers working for that client. A team can keep its own version; agents cannot change scripts. The AI also suggests what to say for each lead, from the lead's data and from earlier calls: captions run in the background of every call, and the AI learns from how the previous calls went to help with the next one. | 26 |
| D143 | A manager or deputy can score a call recording against a short checklist and leave comments. The agent sees their own scores; the team's averages go into the manager's reports. | 26 |
| D144 | Commission tracking, if it can be built, is optional per agency: the owner sets rates and Caller Whale shows what each agent has earned. No payments are made through it. | 27 |
| D146 | What the AI learns from an agency's calls is used only inside that agency, and what it learns from one client's calls only for that client's work. Nothing crosses to another agency. Agencies can agree to share general patterns (D324). | 26 |
| D147 | Each agency sets how long call recordings and captions are kept, inside limits Caller Whale sets after the lawyer's review. Captions used for AI learning are deleted with the recording. | 26, lawyer |
| D148 | The owner switches the AI's call suggestions on for the agency, and a team's managers for the team. An agent can hide the suggestions on their own screen, but cannot turn off captions if the agency requires them. | 26 |
| D149 | If commission tracking is built, the owner sets the rules per role or person (for example a fixed amount per appointment for callers and a percentage of the deal for closers, with a split when both worked the lead) and can override any figure. | 27 |
| D120 | Paid usage (texts, call minutes, skip tracing credits) comes from the agency's allowance. The owner or an admin can give a team a monthly budget; a team without one draws from the pool. | 22 |
| D121 | A manager sets usage limits for their team's agents, within the team's budget. The owner and admins set anyone's. | 22 |
| D122 | A text or call is charged to the team that owns the lead, whoever sends it, including a takeover. | 22 |
| D123 | When a team's budget or a person's limit runs out, paid actions stop for them and they can ask the manager or owner to raise it. Replies from leads still arrive and can be read. | 22 |
| D135 | The owner or an admin sets a monthly budget per client. A text or call counts against both the lead's client and the lead's team. The client sees their own usage. | 22 |

### Notes

- D119: whether the lead must be told when a manager joins or records a call depends on the law where the lead is. For the lawyer.
- D142, not designed yet: how the AI learns from captions. Where the learning may be used is decided (D146). The assistant and call-helper code has not been read for this.
- D131 applies here: no AI can spend, raise a budget or change a plan (see the platform file).

---

## Do not call

**State:** built 2026-11-18 on the server (CRM and dialer): see step 25 in [README.md](people-teams-chats-clients/README.md) for what is left. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

The three kinds of "do not call", Caller Whale's own database that learns from every agency's work, and who can take a number out.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D139 | "Do not call" has three kinds. **Asked this agency to stop:** blocked for that agency, every client and team. **On a registry or a known complainer:** added to Caller Whale's own database for every agency once confirmed (a second agency reports it, or staff check it). **Wants no calls at all:** added to Caller Whale's database for every agency. | 25 |
| D140 | Any number found to be a do-not-call number that is not yet in Caller Whale's database is added to it. The database learns from every agency's work. *Settled by D363: registry numbers stay per agency.* | 25 |
| D141 | Only Caller Whale staff remove a number from the database. An agency can ask for a review with a reason; each removal is recorded. | 25 |
| D207 | A reply that is only an opt-out ("STOP", "unsubscribe", "stop texting me") blocks the number for that agency at once, sends an automatic confirmation, and the thread shows why. The agent cannot override it; only the owner or an admin can, with a reason. | 10, 25 |
| D208 | A message that uses "stop" inside a normal sentence ("let's stop at that price") is flagged to the agent, with the AI's reading of whether it is an opt-out. The agent must choose "opt-out" or "not an opt-out" before sending anything else, and the choice is recorded. | 10, 25 |
| D209 | An opt-out says what it stops: "stop texting me" blocks texts, "stop calling me" blocks calls, "stop" or "leave me alone" blocks both. When unclear, both are blocked. *Settled by D351.* | 10, 25 |
| D351 | Settles the D209 contradiction: a strong refusal to one agency ("leave me alone", "never call me again") blocks that agency for texts and calls. Only a clear statement of wanting no calls from anyone ("stop all these companies calling me"), confirmed by the agent, goes to Caller Whale's database for every agency. | 10, 21, 25, 26 |
| D352 | Opt-outs are detected automatically wherever the lead speaks or writes: in call captions during a call, and in texts and emails. A detected opt-out is marked at once with its kind (this agency, or anyone), and the agent gets a confirmation button. Clear opt-out words still block at once (D207); the detection's reading is advice, never the decision on its own. | 21, 25, 26 |
| D353 | A lead is texted only with consent on record. Consent can come from: a website form (D247), an earlier reply from the lead, the agent marking it during a call, or the agency confirming per list that it holds consent. Cold leads with none of these can be called but not texted. | 10, 25, lawyer |
| D354 | Caller Whale trusts the agency and the agent for consent it cannot verify, such as a lead on the phone saying "I'm driving, text me". The agent marks "Agreed to texts", with the date, who marked it, and the recording or captions linked when there are any. Responsibility for consent the agency or agent confirmed stays with the agency, as the terms say. | 10, 25, lawyer |
| D355 | An agency can confirm on import that it holds consent for a list. The confirmation is recorded with who gave it and when, and covers that agency only. | 20, 25, lawyer |
| D356 | Consent belongs to one agency and one number. Each agency holds its own consent for the same number, and one agency's consent never lets another agency text it. *Settled by D366: per client within the agency.* | 25 |
| D357 | Each lead has a primary phone and a primary email. Consent and blocks belong to each number or address, so a blocked number never blocks the lead's others unless the lead asked. | 20, 25 |
| D358 | Consent stays until the lead opts out. If a lead has not been contacted for 6 months (as for reassigned numbers, D214), consent is re-confirmed on the next call before texting. | 25 |
| D363 | Settles D140: numbers on a do-not-call registry are checked through each agency's own registry access and never copied into Caller Whale's shared database. The shared database holds only numbers whose owners said "no calls from anyone" to a Caller Whale agency (D351) and confirmed known complainers. | 25, lawyer |
| D366 | Settles D356 against D223: consent to text belongs to one client's work within an agency, and one number. Working the same number for another client needs its own consent. Opt-outs still block the whole agency (D139). | 25, lawyer |
| D367 | When a lead asks to be deleted, their record, history and files are deleted. Only the number and email stay on the agency's block list, with the date and "deleted on request", so they are never contacted again. | 44, lawyer |
| D373 | Consent to text never travels with a lead sent to another agency. Blocks do (D251); the receiving agency gathers its own consent. | 37 |
| D272 | At opening, calling and texting are for the US only. Other countries follow one by one, each with its own rules checked by the lawyer. | 21, 25 |
| D273 | Numbers outside supported countries are marked on import and cannot be called or texted until that country is supported. | 20, 25 |
| D274 | Caller Whale checks the federal Do Not Call list for every agency, and state lists where a state keeps one. Each agency holds its own registry access, as the law requires per business, and Caller Whale uses it on their behalf. | 25, lawyer |
| D275 | Registry access is its own cost in each agency's plan, priced as a feature of its own. | 25, 22 |
| D113 | "Do not call" applies to the whole agency: the number is blocked for every team and for future imports. Only the owner or an admin can lift it. *Replaced by D139 where they differ: a "stop" said to one agency stays inside it; registry and "no calls at all" numbers go platform-wide.* | - |

### Notes

- D139 replaces D113 where they differ: a "stop" said to one agency stays inside that agency; the other two kinds go platform-wide.
- Risk to keep in view: "wants no calls at all" is marked by one agent and then blocks the number for every agency. A mistake, or a person marking numbers to hurt other agencies, has a wide effect. The guards are the record of who marked each number, a watch on anyone marking unusually many, and staff removal (D141).
- For the lawyer: confirm the three kinds match calling law.
- The existing do-not-call code has not been read for this.

### Note on reading replies (D207 to D209)

The AI's reading of a reply is advice to the agent, never the decision on its own: a clear opt-out word blocks without waiting for it, and an unclear message waits for the agent's choice. This keeps a mistaken AI from either missing an opt-out or blocking a willing lead. Which exact words count as a clear opt-out is a list the lawyer should confirm.

### Note on consent the agency confirms (D354, D355)

Trusting the agency's or agent's word is the owner's choice, made knowingly: not every consent can be checked (a lead saying "text me" while driving). Caller Whale's protection is the record: every confirmation says who, when, for which number and which agency, and links any recording. If an agency confirms consent it does not hold, the terms place the responsibility on that agency, and the complaint and opt-out rates (D269) catch agencies that do it often. The lawyer should confirm the terms can carry that responsibility.

---

## Platform and rollout

**State:** plan only, nothing built. Scope is the **web version**; the desktop app and other local apps are out of scope for now. Index and build order: [README.md](people-teams-chats-clients/README.md).

The web cache, shared devices, what plans and billing do to people, support access, limits on AI, and how every step is released and checked.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D4 | The web cache refreshes automatically; a manual reload stays as a fallback. The cache lives in the open tab only (D194). | - |
| D38 | At sign-in a "Keep me signed in" box, ticked by default, remembers the sign-in (D188); unticked, as on a shared device, they are signed out when the tab closes (owner, 2026-11-24: one box instead of two choices). On the web no lead data is ever saved in the browser either way (D194). | - |
| D70 | Handing over ownership completes only after the new owner adds their own payment method. The old owner's card is removed and never charged again. | 13 |
| D80 | When payment fails or the plan ends, a grace period (7 days to start) keeps everything working and warns the owner. After it, members can read but not work and invitations stop, until the owner pays. | 18 |
| D81 | Lowering the plan below the number of members cannot complete until the owner picks who keeps a seat. The others are suspended, not removed, and their work is handed on. *Settled by D365: treated like any suspension.* | 18 |
| D82 | Closing an agency: members lose access at once and are told. The owner can reopen it for 30 days and export the data. Then it is deleted, except what the law requires keeping. | 18, 9 (lawyer) |
| D83 | Caller Whale staff can open an agency's workspace only when its owner allows it, for a set time (24 hours to start). They do not see internal chats, every action is recorded, and the owner can end it early. | 19 |
| D129 | The in-app AI assistant reaches exactly what the person can: same agency, same teams, same leads, never more. It works only in the agency the person is currently in and never in personal chats. | 24 |
| D130 | An outside AI (ChatGPT, Claude, Gemini) connected through MCP can read and set things up for a person within that person's own rights. Inviting, removing, changing roles and deleting each need the person's confirmation inside Caller Whale. | 24 |
| D131 | Spending money always needs the person themselves, in Caller Whale. No AI, in-app or outside, can spend, raise a budget or change a plan, and there is no way around it. | 24 |
| D103 | The first thing built after the two invitation steps is teams and roles. | order |
| D104 | Each step has its own switch: on for the owner's agency first, then for everyone, and off again without a new release if something is wrong. | every step |
| D105 | Personal chats go live after teams and the name tag, once the lawyer's text is ready. The server's memory is checked before the second database is created. | order |
| D107 | Each step is checked by automatic tests and in the web app, then tried by the owner in their own agency with a second account, before it is switched on for everyone. | every step |
| D145 | The plan is kept in one folder: an index of every decision, and one file per area. | done |
| D166 | Everything in this plan is built before Caller Whale is opened to agencies. There is no smaller first release. | all |
| D167 | Until then the only people using it with real leads are the owner and a couple of friends. Each step that changes teams, roles or leads carries their existing people and data across, and they are told before it is switched on. | all |
| D168 | Every new screen works at phone width, as the CRM already does. A separate mobile app is not part of this plan. | all |
| D169 | Within building it all, the owner marked these as mattering most after the invitation fixes and teams and roles: leads by team and protecting leads, clients, the name tag and personal chats, and the web cache for several agencies. | order |
| D170 | A new agency owner meets a short guided setup: agency name and hours, first team, first client (or "own business"), inviting people, and the authenticator. Each step can be skipped and finished later from a checklist. | 31 |
| D171 | The app ships in English. New screens keep their words separate from the code so another language can be added later without rework, including right-to-left layout. | all |
| D173 | Each role gets a brief walk-through of its own screens on first sign-in. Managers and the owner can assign the agency's own material and see who finished it. | 31 |
| D188 | "This is my device" is remembered for 30 days. Owners, admins and team leads are asked for their authenticator code again every 7 days. A sign-in from a new place asks at once. | 15 |
| D189 | *Replaced by D194.* (It assumed the web app still saved an encrypted copy behind a device password; that was removed on 2026-11-10.) | 5, 15 |
| D194 | The web app saves no lead data in the browser and asks for no device password (as built on 2026-11-10). Its cache lives in the open tab and is gone on reload. The desktop app keeps its encrypted copy and device password, and is out of scope. | 5 |
| D199 | An ownership handover lapses if the new owner has not confirmed and added payment within 7 days; nothing changes. The old owner can cancel it at any time before then. | 13 |
| D200 | In a handover the old owner chooses their new role: admin, team lead, or leaving. The new owner can change it afterwards like anyone else's. | 13 |
| D201 | When an owner's account is disabled, only an existing admin of the agency can ask to take it over. Staff confirm the owner cannot be reached for 14 days and check the request before handing it over. | 13 |
| D202 | With support access granted, staff can see screens and change settings to fix a problem. They cannot edit, export or delete leads, message anyone, or spend money. | 19 |
| D203 | When a solo operator upgrades, a first team named after them is created, they become its team lead as well as the owner, and all their leads go into it. Their clients stay as clients of the agency. | 17 |
| D204 | During the grace period after a failed payment, only the owner and admins are told, by a daily email and an in-app banner. Members see a plain notice only once the agency is read-only. | 18 |
| D205 | A read-only agency can be read, and replies from leads still arrive and are stored. Nothing can be sent, called, imported or exported, and no one can be invited. *Export is allowed even when read-only (D364).* | 18 |
| D206 | After 30 days of read-only with no payment, the agency is treated as closed (D82): members lose access, and the owner can still pay and reopen, or export, for 30 more days. Then it is deleted except what the law requires keeping. | 18, lawyer |
| D233 | The owner or an admin can create a key for one outside tool, limited to what it needs (for example "add leads to Team A for Client X"). Every key can be switched off, its use is recorded, and no key can spend money. | 33 |
| D234 | The owner can choose events (a lead booked, a deal closed) to send to an address of theirs. Each message carries only the event and an ID; details are fetched with a key, so nothing personal travels unasked. | 33 |
| D235 | A public status page shows each part (sign-in, calls, texts, chats). When something is down, everyone signed in sees a short banner, and owners can choose to get an email. | 34 |
| D236 | After a security breach affecting an agency's data, its owner is told within 72 hours of Caller Whale knowing, with what happened and what to do. Telling leads or authorities follows the law, which the lawyer sets out. | 34, lawyer |
| D266 | The owner can export the agency's leads, history, notes, tasks and files (and recordings, if kept) in common formats at any time and when closing. *Including while read-only (D364).* | 18 |
| D267 | The owner sees each member's last sign-in, days active this month and the seats in use, so unused seats can be freed. Nothing beyond what reports already count is tracked. | 32 |
| D271 | Only the platform owner and cofounder, with a second step, see across agencies: agency-level numbers such as complaint rates, spend and seats, never lead details. Narrower staff roles (support, billing, moderation) come when there is a team. | 39 |
| D284 | Every new screen meets WCAG AA: it works with a keyboard and a screen reader, keeps readable contrast, and allows larger text without breaking. This is checked as part of each step. | all |
| D287 | With no connection, the open tab keeps what it has loaded and keeps typed notes and drafts in memory, and sends changes when the connection returns. Since nothing is saved in the browser (D194), closing the tab while offline loses unsent work, with a warning first. | 5 |
| D288 | Personal chats are free for every account. They belong to the person, so no agency pays for them; Caller Whale carries their cost. | 6 |
| D289 | Each of these is priced as its own feature: call recording and its storage, AI call suggestions and captions, number checks and reassigned-number checks, and files on leads beyond a free amount. | 21, 26, 38 |
| D290 | Client and partner people stay free seats, up to a generous number per client (10 to start), since they never call or text. Above that the owner asks Caller Whale. | 23 |
| D291 | Each step records what its feature costs Caller Whale to run. The sell price is set when the step is built and its real cost is known, in line with pricing each feature on its own. | every step |
| D292 | Everyone has searchable help pages and the in-app assistant. Owners and admins also get a support conversation with Caller Whale staff. Members ask their owner first. | 40 |
| D293 | When a step is switched on, the people it affects see a one-time "What's new" note for their role. Owners get a fuller list. | 40 |
| D294 | Owners can switch on early features for their agency from settings, knowing they may change. This uses the per-step switches (D104). | 40 |
| D295 | A "Send feedback" button on every page sends the person's note with the page they were on and the app version. No lead data is attached. | 40 |
| D296 | Every database, including the personal chats database, is backed up daily to storage outside the VPS and kept 30 days. A restore is tested every month. | 41 |
| D297 | Staff can restore one agency's data from a backup without touching any other agency, after the owner confirms. Each restore is recorded. | 41 |
| D298 | Data stays on the current server and its backups, and the terms state which country. A US region can be added later if large agencies require it. | 41, lawyer |
| D299 | A second server (or a managed database) is planned so one failure does not stop calling and texting for every agency, but it does not delay opening. | 41 |
| D300 | Grafana watches sign-in, calls, texts, chats and the databases. When something fails or slows, an alert goes to the platform owner and cofounder by push notification or email, with a link to the logs. | 42 |
| D301 | The owner and cofounder take turns on call each week. Only urgent alerts (calls, texts or sign-in down) wake anyone; the rest wait for the morning. | 42 |
| D302 | Opening a lead or a list appears within a second, and saving an outcome or sending a text answers within half a second, for most people. Slower than that triggers an alert. | all |
| D303 | Errors in the web app are sent automatically with the page and version, stripped of names, numbers and message text, alongside the server's Runtime Logs table. | 42 |
| D304 | An outside security tester checks sign-in, the separation between agencies, personal chats and the gateway before any real agency joins. What they find is fixed first. | 43 |
| D305 | A set of automatic tests signs in as people of different agencies and tries every way to read another agency's leads, chats and files. Any change that lets one through fails before it ships. | all |
| D306 | Every secret has a written way to change it. Secrets are changed yearly, and at once if a person who knew them leaves or a leak is suspected. | 43 |
| D307 | The 3 high-severity weaknesses GitHub reports in outside libraries are fixed before the first build step. After that, updates are reviewed monthly and serious ones within a week. | 43 |
| D308 | The owner accepts a data processing agreement during first setup, since Caller Whale processes leads' data on the agency's behalf. A copy is kept in their settings. The lawyer writes it. | 31, lawyer |
| D309 | Small changes to the terms or privacy policy are announced in "What's new". Big changes must be accepted at the next sign-in before working, and the date each person accepted is recorded. | 40, lawyer |
| D310 | The owner has a tool for a lead's data request. It finds every record about that person in the agency, exports or deletes it, blocks the number if asked, and records the request and its date. | 44, lawyer |
| D311 | A Caller Whale account needs its holder to be 18 or older, confirmed at sign-up, as the terms say today. Personal chats follow the same rule. | - |
| D312 | One agency is built and tested to stay fast up to 200 people, 50 teams and 1 million leads. Larger agencies talk to Caller Whale first. | all |
| D313 | Anyone can open a sample agency with made-up teams, leads and chats to explore every screen. Real calling, texting and imports need a paid plan and the carrier check. *Amended by D431: calls do not need the carrier check.* | 31 |
| D314 | Before paying, an owner can create teams and clients and invite people. Nobody can call, text or import real leads until the plan is paid and the carrier check passes. *Amended by D431: calls do not wait for the carrier check.* | 31 |
| D315 | The sample agency runs on made-up data inside the person's own tab, as the CRM's sample workspace does today. Nothing from it ever reaches the real databases. | 31 |
| D328 | Teams, members, invitations, clients and agency settings move into the CRM at app.callerwhale.com, where the work is. The website Dashboard keeps sign-up, the person's account, plans and billing. | 3, 11 |
| D329 | The invitation link opens the CRM, which shows and accepts it. The website Dashboard still lists pending invitations too, so nobody gets stuck. | 1, 3 |
| D330 | Clients sign in to the same CRM and see a simplified view with only their own pages, under the agency's branding (D172). | 23 |
| D331 | Platform staff screens (the report queue, agencies, support access) stay in the website Dashboard's existing staff area, away from agencies' work. | 7, 19, 39 |
| D338 | (Reversed by D391.) The switched-off "system admin" platform role is removed. The narrow staff roles (support, billing, moderation, D271) take its place when there is a team. | 11 |
| D391 | The "system admin" platform role is back (reverses D338): a system admin does what the owner and cofounder do on the platform (the staff dashboard, across agencies with the second step, managing staff), except that the owner and cofounder stay permanent and keep #Owner and #Co-Owner. Grafana gives them its own configured role (ADMIN_GRAFANA_ROLE). | 11 |
| D340 | A Duo agency is created with one team and both people as owner and admin. Team leads, deputies and team screens stay hidden until it moves to the Team plan. *Amended by D432: a Duo agency can have two callers and any number of managers above them.* | 17 |
| D341 | Moving from Duo to Team upgrades the same workspace in place, like the Solo upgrade. The team screens, roles and invitations appear, and the two people keep owner and admin. | 17 |
| D342 | One person can run a Solo workspace and own a Team agency at the same time, as separate workspaces each billed on its own (D69). | - |
| D343 | Screens say "workspace" everywhere, since a Solo operator is not an agency. The website and pricing talk about agencies. In this plan "agency" means a workspace. | all |
| D344 | The person who opened a workspace is called "Owner" on screen. | all |
| D345 | Screens show each person's role (Caller, Closer, Researcher) and use no group word for them. Where a group is needed, "team members". The plan's word "agents" stays inside the plan. | all |
| D346 | Every step uses the on-screen words in the glossary in README.md. | all |
| D347 | The owner and admins change workspace settings. Team leads can read the settings that affect their team (hours, limits, claim rules) but not change workspace-wide ones. Everyone else sees only what affects them. | 11 |
| D348 | A team lead changes the team-level settings already decided as theirs (claim limit, leaderboard, whole-team view). The team's hours and full phone numbers stay with the owner and admins. | 11 |
| D349 | Settles the D265 contradiction: agencies never see or get compared on each other's leads, people or work. The only things that cross agencies are blocked numbers in Caller Whale's do-not-call database (D139, D140) and patterns from agencies that agreed to shared learning (D324). | all |
| D350 | Settles the D74 contradiction: an announcement marked important breaks through quiet hours (D85) and category settings (D40), like account and security alerts. Only the owner, admins and team leads can mark one important, so it should be rare. | 14, 16 |
| D364 | Settles D205 against D266: the owner can export the workspace's data at any time, including while it is read-only. Only working (calls, texts, imports, invitations) stops. | 18 |
| D365 | Settles D81 against D26: members suspended because the plan was lowered are treated like any suspension. Their team leads hold their work and can act on it, and it returns if the seat comes back. The owner can still hand it on. | 12, 18 |
| D368 | Settles D47 against D328 and D329: when the invitation link reaches the CRM with no account, the CRM opens the website sign-up with the email filled in and locked, then returns the person to the invitation in the CRM to accept. | 1, 15 |
| D370 | Deleted data leaves the backups within 30 days, and the terms and privacy policy say so. A restore never brings back data deleted on a person's request: it is deleted again after any restore. | 41, lawyer |
| D374 | The plan was wrapped up on 2026-11-17 after a full review of every decision. Anything decided later is added as a new decision and checked against the earlier ones. | - |
| D332 | Step 1's server changes (agency name, delivery states, masked address, links) are done now. Their screens are built directly in the CRM when the people screens move, so nothing is built twice. The current Dashboard screens get only small wording fixes. | 1 |
| D333 | In the CRM, members, teams, invitations and clients form one "Team" section in the sidebar for those who manage people. Agency settings (hours, numbers, limits, branding) go under Workspace settings in the Caller Whale menu. | 3, 11 |
| D334 | An agent sees only the directory in the Team section: names, roles and teams of everyone in the agency, to start a chat. No invitations or management actions. | 16 |
| D335 | The Dashboard's member and invite panels keep working until the CRM screens are switched on for everyone. Then they are removed and link to the CRM. | 3, 11 |

### Notes

- The owner named three kinds of AI, which the plan keeps apart: the outside AIs that manage the system through MCP (D130), the helpers that assist during calls, and the assistant a person asks for help with Caller Whale (D129). The call helpers follow D129 as well: they see only the call and the lead they are helping with.
- The billing service has not been read yet. D70 and D80 to D82 say what should happen, not how much work it is.

### Web cache

**Built 2026-11-18** in `apps/crm/src/remote/engine.ts` and `held-work.ts` (build step 5); see the step row in [README.md](people-teams-chats-clients/README.md).

- **Memory only (D194).** Since 2026-11-10 the web app saves nothing in the browser and asks for no device password (commit `959c2bf3`; the desktop app keeps both). Everything below lives in the open tab and is gone when the tab is reloaded or closed. This matches the owner's original wish: the cache holds what the person needs until they reload.
- **One agency at a time.** A switch drops the previous agency's records, selection, search and filters from memory. Unsent drafts are kept per agency for the life of the tab.
- **Automatic refresh, in layers:**
  1. Always: live updates and a quiet incremental refresh while the tab is visible.
  2. On events: switching back to an agency, the network returning, the tab returning after a while, a role or team change.
  3. Full re-read only when the position cannot be trusted (the server reports a gap, the app version changed, access changed) or at the daily access renewal.
  4. Never while there are unsynced changes, an open edit form or a call in progress. Updates apply row by row and keep scroll position and selection.
- **Manual "Reload everything"** stays.
- **Removal.** Losing access to the agency in the open tab clears it from memory at once and returns the person to their other agencies or the "not invited" screen.

### What "build it all before opening" waits on

D166 means the opening date is set by the slowest of these, none of which is only code:

- **The lawyer:** terms and privacy text for personal chats and reports, retention periods, telling a lead about a joined or recorded call, client lists on leaving, calling hours, and the three kinds of "do not call".
- **The SMS and calling stage:** lead threads, takeover, numbers (D395), live calls, inbound routing (D397) and budgets (steps 10, 21, 22) cannot be finished before texts and calls themselves work.
- **Google's review:** connecting Google Calendar needs Google to approve the app.
- **Carrier registration:** each agency's texting brand must be approved by the carriers (D268), which takes days to weeks per agency.
- **Services not yet read for this plan:** billing, the dialer, imports, the assistant and call helpers, mail, calendar and deals, and the existing do-not-call code. Until they are read, those steps say what should happen, not how long they take.

The order of work in the index still applies inside D166: the steps the owner marked in D169 come first, so the parts that can be tried early are tried early.

---

## Questions for the lawyer

**State:** plan only, nothing built. Written from the plan's decisions on 2026-11-17. Index: [README.md](people-teams-chats-clients/README.md).

Caller Whale is a web CRM for US calling agencies (US only at opening, D272). Each decision below is what the owner has decided; the lawyer is asked to confirm it is lawful, or say what must change, and to supply wording where marked. Decisions not listed here are product choices with no legal question attached.

Every item links to the file that holds it, where the surrounding decisions give context.

### AI and learning

| # | What we decided | Where |
| --- | --- | --- |
| D147 | Each agency sets how long call recordings and captions are kept, inside limits Caller Whale sets after the lawyer's review. Captions used for AI learning are deleted with the recording. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D326 | Before any of an agency's data is used: the owner signs a separate agreement in Caller Whale (not part of the general terms) and can withdraw it at any time; each client agrees for its own part; the lawyer checks that the agency's notice to leads covers this use; and a check confirms no personal details remain in the patterns. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |

### Personal chats and reports

| # | What we decided | Where |
| --- | --- | --- |
| D99 | A person can download their profile, settings and personal chats. Agency data belongs to the agency and is exported by its owner. | [01-people-and-invitations](people-teams-chats-clients/01-people-and-invitations.md) |
| D105 | Personal chats go live after teams and the name tag, once the lawyer's text is ready. The server's memory is checked before the second database is created. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |

### Opt-outs and do not call

| # | What we decided | Where |
| --- | --- | --- |
| D132 | When a client stops working with the agency, lists the client supplied are exported to them and removed from the agency after a set time. Lists the agency supplied stay with the agency, no longer marked with that client. | [04-clients](people-teams-chats-clients/04-clients.md) |
| D274 | Caller Whale checks the federal Do Not Call list for every agency, and state lists where a state keeps one. Each agency holds its own registry access, as the law requires per business, and Caller Whale uses it on their behalf. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D317 | Every email to a lead carries an unsubscribe link and the agency's address. Unsubscribing blocks email to that address for the agency, like a text opt-out. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D363 | Settles D140: numbers on a do-not-call registry are checked through each agency's own registry access and never copied into Caller Whale's shared database. The shared database holds only numbers whose owners said "no calls from anyone" to a Caller Whale agency (D351) and confirmed known complainers. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D366 | Settles D356 against D223: consent to text belongs to one client's work within an agency, and one number. Working the same number for another client needs its own consent. Opt-outs still block the whole agency (D139). | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |

### Terms, agreements and consent

| # | What we decided | Where |
| --- | --- | --- |
| D254 | Before sending a lead to another agency, the sender must confirm the person agreed to be passed on. The confirmation is recorded with the date. The lawyer confirms the wording and when it is needed. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D276 | The owner switches call recording on for the agency or for chosen teams. When it is on, Caller Whale plays or prompts the notice the lead's state requires (some states need everyone's consent). The lawyer confirms the wording. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D298 | Data stays on the current server and its backups, and the terms state which country. A US region can be added later if large agencies require it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D308 | The owner accepts a data processing agreement during first setup, since Caller Whale processes leads' data on the agency's behalf. A copy is kept in their settings. The lawyer writes it. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D309 | Small changes to the terms or privacy policy are announced in "What's new". Big changes must be accepted at the next sign-in before working, and the date each person accepted is recorded. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D353 | A lead is texted only with consent on record. Consent can come from: a website form (D247), an earlier reply from the lead, the agent marking it during a call, or the agency confirming per list that it holds consent. Cold leads with none of these can be called but not texted. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D354 | Caller Whale trusts the agency and the agent for consent it cannot verify, such as a lead on the phone saying "I'm driving, text me". The agent marks "Agreed to texts", with the date, who marked it, and the recording or captions linked when there are any. Responsibility for consent the agency or agent confirmed stays with the agency, as the terms say. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D355 | An agency can confirm on import that it holds consent for a list. The confirmation is recorded with who gave it and when, and covers that agency only. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D370 | Deleted data leaves the backups within 30 days, and the terms and privacy policy say so. A restore never brings back data deleted on a person's request: it is deleted again after any restore. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |

### Data, retention and deletion

| # | What we decided | Where |
| --- | --- | --- |
| D75 | An agency's internal chat messages are kept while the agency exists. Lead threads follow the lead's record and the legal rules for texts. | [03-chats](people-teams-chats-clients/03-chats.md) |
| D82 | Closing an agency: members lose access at once and are told. The owner can reopen it for 30 days and export the data. Then it is deleted, except what the law requires keeping. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D184 | The record of people changes is kept 2 years. The record of who opened a lead is kept 90 days. The lawyer may adjust both. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D206 | After 30 days of read-only with no payment, the agency is treated as closed (D82): members lose access, and the owner can still pay and reopen, or export, for 30 more days. Then it is deleted except what the law requires keeping. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D224 | Each agency sets how long a lead nobody works is kept (for example 2 years without contact). Before deletion the owner gets a list and can keep any lead with a reason. The lawyer sets the longest period allowed. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D232 | Agents and team leads can archive a lead (reversible). Only the owner and admins delete permanently, with a confirmation. A person's request to be erased is handled by the owner. | [02-teams-and-leads](people-teams-chats-clients/02-teams-and-leads.md) |
| D236 | After a security breach affecting an agency's data, its owner is told within 72 hours of Caller Whale knowing, with what happened and what to do. Telling leads or authorities follows the law, which the lawyer sets out. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D310 | The owner has a tool for a lead's data request. It finds every record about that person in the agency, exports or deletes it, blocks the number if asked, and records the request and its date. | [07-platform-and-rollout](people-teams-chats-clients/07-platform-and-rollout.md) |
| D367 | When a lead asks to be deleted, their record, history and files are deleted. Only the number and email stay on the agency's block list, with the date and "deleted on request", so they are never contacted again. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |

### Calls, texts and recording

| # | What we decided | Where |
| --- | --- | --- |
| D119 | A manager or deputy can join an agent's live call: listen silently, speak only to the agent, or take the call over, by rank as in D76. The agent always sees that someone joined. Whether the lead must be told depends on the law where they are. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D151 | Calls and texts are blocked outside the allowed hours in the lead's own time zone. Caller Whale sets the legal window by the lead's location; an agency can make it shorter, never longer. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D214 | A lead not contacted for a long time (6 months to start) has its number checked against the reassigned-numbers database before the next contact. The lawyer confirms which countries need it. | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |
| D272 | At opening, calling and texting are for the US only. Other countries follow one by one, each with its own rules checked by the lawyer. | [06-do-not-call](people-teams-chats-clients/06-do-not-call.md) |
| D279 | Agents dial one lead at a time; auto dial moves to the next after each outcome. Caller Whale does not dial several numbers at once, since abandoned calls are strictly limited by law. *Replaced by D404.* | [05-calls-and-budgets](people-teams-chats-clients/05-calls-and-budgets.md) |

### Documents the lawyer is asked to write

- Terms of service and privacy policy covering personal chats, reports and shared learning (D9 in the build order: step 9).
- The data processing agreement owners accept at setup (D308).
- The separate agreement for shared AI learning (D326).
- Notices: recording consent by state (D276), the consent line on website forms (D247), consent before passing a lead to another agency (D254), the opt-out word list (D207).
- Retention periods: messages, recordings, records, stale leads, closed agencies (D75, D147, D184, D224, D82, D206).

### Questions already known to be open

- How long reported messages and report copies may be kept (D12, set at 90 days).
- Whether leads must be told when a manager joins a call (D119).
- What happens to a client's own lists when the client leaves (D132).
- Whether the three kinds of "do not call" (D139) and the platform database learning from every agency (D140) match calling law.

---

## Repository and releases

**State:** steps 46 to 54 built, needs work and review; what each step still leaves is in its row, and in the [infrastructure tasks](../../tasks/engineering/in-depth/infrastructure.md). Index and build order: [README.md](people-teams-chats-clients/README.md).

How the code is laid out, how a change reaches production, and what protects `main`. It covers the whole repository, including the desktop apps and the Python engine, because they share folders, CI and release paths with the web version.

### What existed when this plan was written (read 2026-11-18)

Not how it is now: steps 46 to 54 changed all of it, and the paths named here are the old ones.

- The repository is public, `main` has no branch protection or rulesets, there is no CODEOWNERS file, and the latest "Check CRM and services" run on `main` failed (the step 41 restore test reads the database login wrongly from a URL with a password).
- Three top-level products: `Caller Whale CRM/` (1,186 tracked files: every service, the CRM, the website, tools, docs), `apps/lists-desktop/` (132: the older desktop app) and `service/` (98: the Python engine both desktop apps bundle).
- Releases are 19 production branches made by `tools/publish-production.mjs` from `tools/production.json`; Coolify builds each from source on the server. The generator assumes the folder `Caller Whale CRM` (its default base and the runtime-log path). Two old branches exist only locally (`core-api-backend-production`, `landing-backend-production`); three old feature branches (`crm/*`) and 17 Dependabot branches are on GitHub.
- Shared code is copied by sync scripts: the calendar (3 copies), the auth client (2), the Go token check (`tools/auth-verify`), the runtime log (one copy per service) and the browser error reporter (2 copies, no check).
- Six services under `scaffolds/` are scaffolds with no business logic, yet have Dockerfiles, sit in `deploy/compose.yml` and in the Rust workspace.
- CI has no job for notifications, assistant, learning, mcp, live, importing-lists, alert-relay, grafana-proxy, the alert rules or the tools.
- Three deployment descriptions: Coolify (live), `deploy/compose.yml` and `deploy/k8s` (four services); some docs still say Dokploy.
- Valuable files exist only locally and are ignored: the secret files in `env/`, `.env.local`, `backend/scripts/.dev-accounts.json`, `.vercel/project.json`, `landing/site/.env.example`. About 6.5 GB of build caches, 4.3 GB of it left from the removed core API.

### Decisions

| # | Decision | Step |
| --- | --- | --- |
| D375 | The repository stays public for now (owner, 2026-11-18). Nothing secret is ever committed: configuration and credentials live in the environment, so the code could be published at any moment without exposing a credential. Revisited before the first real agency joins. | 46 |
| D376 | `main` is protected: every change arrives by pull request, and the CI summary check must pass before it merges, for admins too. A CODEOWNERS file names who reviews each folder. | 46 |
| D377 | Required checks never depend on path filters, because a workflow skipped by a path filter leaves its check pending and blocks merging. One CI workflow always runs and decides inside it which jobs to skip; a job skipped by its own condition reports success. | 46 |
| D378 | Every deployed service, image and tool has a CI job. A part with no CI job is not deployed. The desktop apps and the engine they ship have their own development and release, so their checks live in their own workflows (`desktop.yml`, `older-app.yml`), run when their files change and do not block `main`; a desktop release is built only from a commit where they passed (owner, 2026-11-19). | 46 |
| D379 | A release is an image built once in GitHub Actions, tagged with its commit, pushed to the GitHub container registry with a record of how it was built, and deployed by Coolify by its digest through Coolify's deploy webhook. Nothing is built on the production server. The images are **private** (owner, 2026-11-19: the repository goes private later), so each server logs in to the registry, old versions are deleted to stay within private storage, and GitHub's signed build record is used only while the repository is public (the build record in the registry stays either way). Each image is built from its production branch's files, so it matches what Coolify builds today. | 47, 48 |
| D380 | The production branches stay until each Coolify resource has moved to images, then each is retired. The two old local branches, the merged `crm/*` branches and superseded Dependabot branches are retired after the owner reviews them. | 48 |
| D381 | Production deploys go through a GitHub "production" environment that needs the owner's or the cofounder's approval. (Free for a public repository, D375.) | 48 |
| D382 | The repository becomes one monorepo at its root, with no spaces in folder names: `apps/`, `services/`, `engines/`, `packages/`, `crates/`, `scaffolds/`, `contracts/`, `deploy/`, `env/`, `tools/`, `docs/`. | 51 to 54 |
| D383 | Shared code has one original. Web code uses npm workspaces over `apps/*` and `packages/*` (packages named `@callerwhale/*`); shared Go code is its own module (`go.work` is not committed, as the Go reference advises); Rust is one workspace at the root; each Python project keeps its own `pyproject.toml` and lock file, since its services deploy separately. The copy-and-sync scripts go. | 49, 50, 52, 53 |
| D384 | Scaffolds (services with no business logic) live in `scaffolds/`, apart from production services, and are never built into a production image or deployed. | 54 |
| D385 | Coolify is the one deployment path. The Compose file is for local development only; the Kubernetes files are kept as history. | 54 |
| D386 | Before any move, the local-only files (secret env files, dev accounts, the Vercel link) are copied to a safe place, and every ignore rule moves in the same commit as the folder it protects, so a secret file never becomes visible to Git. | 46, 54 |
| D387 | Build caches and leftovers (the removed core API's 4.3 GB, the Rust `target` folders) are deleted only with the owner's approval. | 46 |
| D388 | The Python engine is shipped with the desktop app as a Tauri sidecar (`bundle.externalBin`, one file per target), the way Tauri documents for programs built with PyInstaller, once a build proves it; until then it stays a bundled resource. | 52 |
| D389 | Every service, and every split part of one, is its own container with everything it needs, is called over the network only when used, and a failure in one does not take the others down: each has its own health check, restart and memory limit in Coolify, no container waits for another to start, and every call between services has a timeout (checked in CI by `tools/check-timeouts.mjs`) so the caller loses only that feature (owner, 2026-11-20). | 50, 51 and later |
| D390 | The auth, authorization and notification services each always run as one whole container and are never split. Any other service may be split into several containers when that helps: one `cmd/<role>/` per program and one image per role (owner, 2026-11-20). | 50, 51 and later |

### The target layout

```
callerwhale/
├─ package.json            npm workspaces: apps/*, packages/*
├─ Cargo.toml              Rust workspace: apps/crm-desktop, crates/*
├─ .github/                CODEOWNERS, dependabot.yml, workflows (ci, images, release-desktop, reusable per-service CI)
├─ apps/                   crm, crm-desktop, crm-web, website, lists-desktop (or archived)
├─ services/               gateway auth authz billing notifications crm-core messaging live assistant
│                          learning mcp dialer-sms importing-lists alert-relay grafana-proxy
├─ engines/skip-engine/    the Python engine
├─ packages/               calendar, auth-client, error-report (npm); go/authverify, go/runtimelog (Go)
├─ crates/                 desktop-features (scaffolds today)
├─ scaffolds/              ai-campaigns backup-restore crm exports leads-map skip-tracing
├─ contracts/  env/  tools/
├─ deploy/                 coolify (a note per resource), monitoring, compose (local), k8s (history)
└─ docs/                   plans, operations, legal, design, product, history, assets
```

| Today | Becomes |
| --- | --- |
| `Caller Whale CRM/desktop/frontend/react` | `apps/crm` |
| `Caller Whale CRM/desktop/container/rust` | `apps/crm-desktop` |
| `Caller Whale CRM/desktop/backend/features/*` | `crates/desktop-features/*` |
| `Caller Whale CRM/landing/dashboard-web` | `apps/crm-web` |
| `Caller Whale CRM/landing/site` | `apps/website` |
| `Caller Whale CRM/landing/web` (empty) | removed; it is in history |
| `Caller Whale App` | `apps/lists-desktop`, or archived (open question) |
| `service` | `engines/skip-engine` |
| `Caller Whale CRM/services/<name>`, `services/features/{dialer-sms,importing-lists}` | `services/<name>` |
| `Caller Whale CRM/services/features/<6 scaffolds>` | `scaffolds/<name>` |
| `Caller Whale CRM/shared/calendar`, `services/auth/clients`, the error reporter copies | `packages/{calendar,auth-client,error-report}` |
| `Caller Whale CRM/tools/auth-verify`, `tools/runtime-log` | `packages/go/{authverify,runtimelog}` |
| `Caller Whale CRM/{contracts,env,tools}` | `contracts`, `env`, `tools` |
| `Caller Whale CRM/deploy/compose.yml`, `deploy/grafana`, `infra/k8s` | `deploy/compose`, `deploy/monitoring`, `deploy/k8s` |
| `Caller Whale CRM/docs/*`, `docs/`, `Design notes/` | `docs/*`, `docs/1-product/what-it-is`, `docs/1-product/design` |
| `docs/PLAN.md`, `FULL_CRM_CALLERWHALE_STRUCTURE.md` | `docs/4-history/` |
| `Caller Whale CRM/screenshots`, `er diagrams` | `docs/assets/` |
| `Caller Whale CRM/Cargo.toml`, `Cargo.lock` | the repository root |

### Production branches, one by one

| Branch | Built from today | Becomes |
| --- | --- | --- |
| auth, authz, billing, notifications, gateway, crm-core, messaging, live, assistant, learning, mcp (`-backend-production`) | `Caller Whale CRM/services/<name>` | image `ghcr.io/<owner>/cw-<name>` from `services/<name>`; branch retired |
| dialer-sms, importing-lists (`-backend-production`) | `…/services/features/<name>` | image from `services/<name>`; branch retired |
| website-production | `…/landing/site` | image from `apps/website`; branch retired |
| crm-web-production | `landing/dashboard-web` and `desktop/frontend/react` | image from `apps/crm-web` and `apps/crm`; branch retired |
| grafana-production | `deploy/grafana`, `services/grafana-proxy`, `services/alert-relay` | images for both services and the monitoring images; the Coolify compose uses `image:` lines; branch retired |
| desktop-app-production | `desktop/`, the auth client, the Rust workspace | the desktop release workflow's installer and update feed; branch retired |
| skip-engine-production | `service` | built inside the desktop release; branch retired |
| core-api-backend-production, landing-backend-production (local only) | removed services | retired after review |

### Steps

Each step is a pull request into a protected `main` and keeps the current production branches working until a step says otherwise. After each, every production branch is regenerated into scratch refs (not pushed) and compared with today's, and the full tests and image builds run.

| Step | What | Changes together | Depends on |
| --- | --- | --- | --- |
| 46 | Safety and protection: copy the local-only files to a safe place (D386); record every branch's commit and tag `main`; fix the red restore test; one CI workflow that always runs, with a job for every deployed part through a reusable per-service workflow (D377, D378); CODEOWNERS and a ruleset on `main` requiring the CI summary (D376); the publish script refuses a commit whose checks are not green. Build caches stay until the owner says (D387). | `.github/workflows/*`, `.github/CODEOWNERS`, the repository's rules, `tools/publish-production.mjs`, `services/crm-core/restore_test.go` | - |
| 47 | Images built in CI beside the branches: on `main`, build each service's existing Dockerfile, push it to the GitHub container registry tagged with the commit, record its provenance, and print its digest (D379). Coolify does not change yet. **Built 2026-11-19:** `images.yml` runs after CI passes on `main` (and rebuilds everything on Mondays), builds each image from its branch's files (`publish-production.mjs --export`, the images listed in `production.json`), tags it `sha-<commit>` and `content-<branch content>`, skips one whose content is already in the registry, records provenance and a package list, prints the digest, checks the image is private, and keeps the newest versions only; on a pull request touching the set-up it builds without pushing. No `.dockerignore` files were needed: each build sees only its branch's files. | a new `images.yml`, the services' `.dockerignore` files | 46 |
| 48 | Coolify moves to images, one resource at a time: each becomes a Docker Image application pinned by digest, each server logs in to the registry once, deploys run through the deploy webhook after the push and wait for the "production" environment's approval (D379, D381). Order: alert-relay and grafana-proxy, learning, mcp, assistant, notifications, live, billing, authz, auth, crm-core, messaging, dialer-sms, importing-lists, the gateway last. Each moved part leaves `production.json`, and its branch is retired (D380). *Needs the owner in Coolify (Cloudflare's check).* **Part 1 built 2026-11-19 (monitoring):** in `deploy/grafana/compose.yml`, grafana-proxy and alert-relay run `${CW_GRAFANA_PROXY_IMAGE}` and `${CW_ALERT_RELAY_IMAGE}` (images by digest) instead of building on the server; `compose.local.yml` builds them locally. An image with a `deploy` entry in `production.json` (the Coolify application and setting) leaves a record when it is pushed; the Images workflow then waits for the "production" environment, writes each digest into its Coolify setting and redeploys the application once (`tools/coolify-deploy.mjs`). Both settings were set by hand in Coolify to the images of `bbd67b42`. The monitoring branch stays: it still carries the compose file and the other monitoring images. **Part 2 (every other app) is a checklist for the owner:** [coolify-image-swap.md](../../../4-history/old-docs/history/plans/coolify-image-swap.md); each app becomes a Docker Image app beside the old one (Coolify cannot convert a Git app), the owner copies its secrets, and Claude adds its `deploy` entry. **Part 2 done 2026-11-20:** every app in Coolify is a Docker Image app pinned by digest, and every image that runs on its own has a `deploy` entry, so each new image deploys after the "production" approval. Billing still restarts until the short `core-api=` token leaves `BILLING_TOKENS` (it was down before the move too). The production branches stay for now: the images are built from their exported files, and old branches are retired after review in step 54. | `images.yml` (deploy job), `tools/production.json`, the Coolify resources, the monitoring compose (`image:` lines) | 47 |
| 49 | npm workspaces: a root `package.json` over `apps/*` and `packages/*`; the calendar, auth client and error reporter become `@callerwhale/*` packages; their copies, sync scripts and copy tests go (D383). **Built 2026-11-20:** the root `package.json` makes `packages/*`, the CRM app and the website npm workspaces with one `package-lock.json` (and the CRM's `.npmrc`) at the root; `packages/calendar`, `packages/auth-client` (with the human check and their types) and `packages/error-report` (one JavaScript file with types, replacing the CRM's `.js` and the website's `.ts`) are `@callerwhale/*` packages, and both sync scripts, every copy and the copy tests are gone. The two Dockerfiles build from the repository root with a `Dockerfile.dockerignore` each and `npm ci --workspace <app>`; the website, CRM web app and desktop branches now keep the repository layout so they carry the workspace (`base: ""`, `rust: "Caller Whale CRM"`). CI, the desktop and release workflows install once at the root; Dependabot and npm audit read the root lock file. The older desktop app (`apps/lists-desktop`) is not a workspace yet: its calendar is now its own copy until step 53 moves or archives it. Not verified: the Vercel demo, whose `npm ci` in the app folder works only if Vercel uploads the whole repository. | the apps' imports, the website and CRM Dockerfiles (root build context with a per-Dockerfile ignore file), the CI npm jobs, Dependabot's npm entry | 46 |
| 50 | Shared Go modules: `packages/go/authverify` and `packages/go/runtimelog`; each service requires them; the token copies and the runtime-log injection go (D383). **Built 2026-11-21, with step 51 in one change:** `packages/go/authverify` (module `callerwhale/authverify`, with `authverifytest` for the services' tests) and `packages/go/runtimelog` (module `callerwhale/runtimelog`: the request logger `LogHTTP`, and the log wrapper in `cmd/callerwhale-log`). Their names became exported (`Claims`, `Keyset`, `NewKeyset`, `Verify`; renamed with gopls, so every use site changed with them). The gateway, crm-core, messaging and dialer-sms import authverify; auth, authz, gateway, grafana-proxy, notifications and dialer-sms import runtimelog, each through a `replace ../../packages/go/...` line in its `go.mod`. The 14 copies, `tools/auth-verify/sync.mjs` and the publish step that wrote the wrapper into every branch are gone; every Dockerfile builds the wrapper from `packages/go/runtimelog`. The scaffolds keep a generated copy until step 54. `tools/check-timeouts.mjs` (in CI) found two outgoing calls without a timeout, mcp's client and auth's avatar download, now 10 s and 6 s (D389). | the services' `go.mod` and Dockerfiles, the gateway job in `ci.yml`, the generator and image job, the `.gitignore` runtime-log rules | 46 |
| 51 | Services move to `services/<name>` (D382). By now Coolify deploys images, so no Coolify path depends on these folders. **Built 2026-11-21, with step 50:** the 15 deployed services are in `services/<name>`; `features/dialer-sms` and `features/importing-lists` moved up a level. The six scaffolds stay in `scaffolds/` until step 54. Every service Dockerfile builds from the repository root with its own `Dockerfile.dockerignore`, and each backend production branch now keeps the repository layout and carries `packages/go`. Image names are unchanged, so nothing changed in Coolify. A committed `messaging.exe` was removed and `*.exe` is ignored. | CI paths, the image job's contexts, Dependabot directories, the compose contexts, `env-notes.mjs`, `tools/infra.json` and `stack.json`, docs | 48, 50 |
| 52 | Apps and desktop move to `apps/crm`, `apps/crm-desktop`, `apps/crm-web`, `apps/website`; one Rust workspace at the root; the engine tried as a Tauri sidecar (D388). **Built 2026-11-20, before steps 50 and 51:** Dependabot could not update the npm workspace while its folders had spaces (it passes `--workspace=Caller Whale CRM/...` unquoted). The four apps are in `apps/`, the eight desktop feature crates in `crates/desktop-features/`, and the root `Cargo.toml` is one workspace for the window and those crates. Its `Cargo.lock` merges the two old lock files, so the window keeps the versions it shipped with (Tauri 2.12.4). The scaffold crates keep their own small workspace in `Caller Whale CRM/` until step 54: one of them is also named `callerwhale-crm`, and renaming the window would rename the installer and its updates. The npm workspaces are `apps/*` and `packages/*`. The `.env*`, `.vercel/` and generated-folder ignore rules moved to the root `.gitignore` in the same commit (D386). `scripts/tauri.mjs` now finds the Tauri CLI where npm workspaces install it. The engine stays a bundled resource: the sidecar needs a test release build first (owner, 2026-11-20). **Yours:** set the Vercel demo's Root Directory to `apps/crm`. | `tauri.conf.json`, `scripts/tauri.mjs`, the desktop release workflow, `.claude/launch.json`, the crm-web Dockerfile, the root `Cargo.toml`, the Vercel demo's root directory (by hand) | 49 |
| 53 | The engine moves to `engines/skip-engine` with its own `pyproject.toml` and lock file (D383); the older desktop app moves to `apps/lists-desktop` or is archived. **Built 2026-11-21, with step 54 in one change:** `service/` is `engines/skip-engine/` (the desktop window, its packaging, the CRM's engine bridge and tests, and the release and CI workflows point there). The older desktop app moved to `apps/lists-desktop` (owner, 2026-11-21: move, not archive); it keeps its own lock file, so the npm workspaces now list `apps/crm` and `apps/website` by name, and the root Rust workspace excludes `apps/lists-desktop/src-tauri`. **Not done:** the engine's own `pyproject.toml` and lock file; it still installs from `requirements.txt` (a tooling change, kept out of this move). | the sidecar path, both packaging configs, the release workflow, the CI Python steps, Dependabot and audits, the engine's `.gitignore` rules | 52 |
| 54 | Scaffolds to `scaffolds/` and out of the production compose (D384); `env/` moves in the same commit as its ignore rules (D386); Kubernetes kept as history and Coolify notes written (D385); docs moved; the empty `Caller Whale CRM/` removed; `AGENTS.md` changes from "publish the production branches" to "images build in CI"; old branches retired after review (D380). **Built 2026-11-21, with step 53:** the six scaffolds are in `scaffolds/` with their own Cargo workspace (`scaffolds/Cargo.toml`, built with `scaffolds/` as the context) and are out of the local compose file and its gateway upstreams (D384). `contracts/`, `env/` (its ignore rules moved to the root `.gitignore` in the same commit, D386), `tools/`, `deploy/` (`monitoring/` was `deploy/grafana`, `compose/compose.yml`, `coolify-pull/`, `k8s/` was `infra/k8s`) and `docs/` (with `design/notes/` from "Design notes", `product/`, `history/` and `assets/` for the screenshots and ER diagrams) are at the root, and `Caller Whale CRM/` is gone. The tools now treat the repository root as their root; the Monitoring branch still has `deploy/grafana` where Coolify reads its compose file (`{"from", "to"}` path entries). `AGENTS.md` names the new tool path. **Still to decide by the owner:** retiring the production branches, which no longer feed Coolify (the images build from `main`), and with them the publish step in `AGENTS.md` (D380); deleting the ignored build leftovers `Caller Whale CRM/target/` (240 MB) and `Turf/` (D387). **Not done:** a note per Coolify app in `deploy/coolify/`. | `.gitignore`, `deploy/`, `docs/`, `AGENTS.md`, the root README | 51, 52, 53 |

#### Splitting services (D389, D390)

| Split | What | Status |
| --- | --- | --- |
| 1 | importing-lists becomes two containers. `services/importing-lists` (image `cw-importing-lists`, port 8111) is the upload service: it takes the pieces in and keeps them in its own volume. `services/importing-worker` (image `cw-importing-worker`, port 8119, `/healthz`, `/version`, `/status`) has its own volume and fetches each finished upload over the private network (`/internal/jobs/<id>/files`, with the shared `IMPORT_FILE_TOKEN`; the gateway never forwards those routes), checks every piece against its SHA-256, then tells the upload service to let its copy go. A list joined before the split comes over whole. The two can run side by side during the switch: jobs are claimed with `SKIP LOCKED`. *Needs the owner in Coolify:* a new Docker Image app "Importing Worker" (port 8119, alias `importing-worker`, its own volume at `/data/imports`, the settings in `env/importing-worker.production.example`), the same `IMPORT_FILE_TOKEN` on both apps, the current app renamed "Importing Lists", and the new app added to the deploy token; then its `deploy` entry is added. **Built 2026-11-21.** **2026-11-22:** Claude made the app "Caller Whale Importing Worker" (`lqnkpvxxsjyiuixmll23kjrp`, port 8119, alias `importing-worker`, volume at `/data/imports`, `PORT`, `IMPORT_DIR` and `IMPORT_API_URL` set) and its `deploy` entry; left for the owner: `DATABASE_URL` and `IMPORT_FILE_TOKEN` (and the same token on Importing Lists), the deploy token's access, then the first deploy. | app made, waiting for its secrets |
| 2 | crm-core becomes three containers from one code base (`services/crm-core`, package `crm`, programs under `cmd/`). **crm-core** (image `cw-crm-core`, port 8107) keeps every route, the `/events` socket and the database updates. **crm-merge** (image `cw-crm-merge`, port 8120) works the merge, assignment and upkeep queues; **crm-outbox** (image `cw-crm-outbox`, port 8121) the outbox: webhooks, email waits, scheduled reports, shared learning, file scans. The work goes through River, a job queue kept in crm-core's database: a request queues its job in the same transaction, long jobs run in two-minute slices and go back in line between them, timed jobs run on one elected copy only (nothing is sent twice), a check every minute adopts work that has no job, and "finished" messages go through `pg_notify`. The job containers never change the structure; they wait for crm-core's update. `CRM_RUN_JOBS` (default on) keeps crm-core working every queue, so there is no gap. *Needs the owner in Coolify:* two Docker Image apps, "CRM Merge" (port 8120, alias `crm-merge`, settings in `env/crm-merge.production.example`) and "CRM Outbox" (port 8121, alias `crm-outbox`, `env/crm-outbox.production.example`), added to the deploy token with their `deploy` entries; once both are healthy, `CRM_RUN_JOBS=false` on crm-core. **Built 2026-11-21.** **2026-11-22:** Claude made "Caller Whale CRM Merge" (`kzxlerxee9uluexd06py5ek1`, port 8120, alias `crm-merge`) and "Caller Whale CRM Outbox" (`vvjjxyny0na44pjeekn0xmrh`, port 8121, alias `crm-outbox`) and their `deploy` entries; left for the owner: their settings (crm-core's, without `PORT`), the deploy token's access, the first deploys, then `CRM_RUN_JOBS=false` on crm-core. | apps made, waiting for their settings |
| 3 | messaging's live delivery moves out of the chat service into the live server (Centrifugo), which already runs as its own container: its PostgreSQL consumer reads `messaging.outbox` itself, in 4 partitions by conversation (order kept per conversation, partitions side by side, safe with several live servers), woken by a signal on commit, with retries only for errors that can pass and a read-only login `messaging_live`. The chat API keeps only writing the rows and clearing ones older than an hour. Chosen over a `messaging-delivery` container of its own after comparing Centrifugo, Ably, Pusher, Cloudflare Durable Objects, Soketi, Mercure and NATS (owner, 2026-11-22). The old sender stays while `LIVE_API_URL` is set, so nothing stops before the switch. *Needs the owner in Coolify:* `LIVE_DB_PASSWORD` on Messaging, `CENTRIFUGO_CONSUMERS_MESSAGING_ENABLED=true` and `CENTRIFUGO_CONSUMERS_MESSAGING_POSTGRESQL_DSN` on the Live Server, then `LIVE_API_URL` and `LIVE_API_KEY` removed from Messaging ([messaging-rollout-status.md](../../../4-history/old-docs/history/plans/messaging-rollout-status.md), "Switching live delivery to the live server"). **Built 2026-11-22.** | waiting for Coolify |
| 4 | dialer-sms becomes six containers from one code base (`services/telnyx`, package `telnyx`), named for the work and the carrier (owner, 2026-11-22): for calls `telnyx-phone-api` (8113, the browser's calls, numbers, hours, status, budgets), `telnyx-phone-webhooks` (8122, Telnyx `call.*` webhooks, answered and acted on at once) and `telnyx-phone-jobs` (8123, settling calls into the CRM, callback reminders, clearing old captions, erasures); for texts `telnyx-sms-api` (8124), `telnyx-sms-webhooks` (8125, `message.*` and `10dlc.*`) and `telnyx-sms-jobs` (8126, scheduled texts, unanswered-text alerts, 10DLC registration, opt-out standing). Telnyx sends call and text webhooks to separate addresses, so a texting burst never delays a call (Telnyx asks for a 2xx within about 2 seconds). Part 1, the move to `services/telnyx`, keeps the deployed program as `cmd/dialer-sms`. | in progress |

### Where everything stood before the move (2026-11-19)

Tag `before-reorganisation-2026-11-19` (pushed) marks `main` at `03304ae0c3`. Each branch then:

| Branch | Commit | Last changed |
| --- | --- | --- |
| `assistant-backend-production` | `51f70c0313` | 2026-11-18 |
| `auth-backend-production` | `8251eaa52e` | 2026-11-18 |
| `authz-backend-production` | `b7bbe92420` | 2026-11-18 |
| `billing-backend-production` | `45a1c1acca` | 2026-11-18 |
| `core-api-backend-production` | `0ffe142496` | 2026-11-03 |
| `crm-core-backend-production` | `215766d67d` | 2026-11-18 |
| `desktop-app-production` | `a883991aa1` | 2026-11-18 |
| `telnyx-backend-production` | `f115964f4c` | 2026-11-18 |
| `gateway-backend-production` | `45d3a94ba4` | 2026-11-18 |
| `grafana-production` | `f12c4ba556` | 2026-11-18 |
| `importing-lists-backend-production` | `c11b4ca1b2` | 2026-11-18 |
| `landing-backend-production` | `0ff83572a4` | 2026-11-03 |
| `crm-web-production` | `577f8ef729` | 2026-11-18 |
| `website-production` | `adc435473e` | 2026-11-18 |
| `learning-backend-production` | `7fde7ad3a6` | 2026-11-10 |
| `live-backend-production` | `281c6a0225` | 2026-11-18 |
| `main` | `03304ae0c3` | 2026-11-18 |
| `mcp-backend-production` | `865bf616ad` | 2026-11-18 |
| `messaging-backend-production` | `99028d8f9b` | 2026-11-18 |
| `notifications-backend-production` | `ffae153889` | 2026-11-18 |
| `skip-engine-production` | `9ed55d710e` | 2026-11-18 |

The local-only files (D386) were copied, unread, to `X:/callerwhale-local-backup/2026-11-19/` outside the repository, at the same paths: the `env/*.env` files, `.env.local`, `.vercel/`, `landing/site/.env.example` and `backend/scripts/.dev-accounts.json`. The owner approved deleting the build caches (D387): `services/core-api/` (only the Rust `target` and two generated files, 4.3 GB) and the root `target/` (2.2 GB) went, with the Python caches.

### Open questions

1. Keep the older desktop app (`apps/lists-desktop`) as its own product, or archive it (step 53)?
2. Whether the repository goes private before the first real agency (D375). Going private would need a paid GitHub plan to keep the approval step (D381).

### Not verified

- Coolify's actual settings for each resource (blocked by Cloudflare's check), and whether several Coolify applications may share one repository and branch with different base directories (not stated in Coolify's docs; the image model does not depend on it).
- Image builds for every service in CI, containers running with the new build contexts, both desktop installers and the sidecar change.
- Dependabot's exact wording on `directories` globs and `groups` (only a summary could be read), and GitHub's main merge-queue page.

### Sources

- Coolify: [Base Directory](https://coolify.io/docs/applications/configuration/general), [Dockerfile builds](https://coolify.io/docs/applications/builds/dockerfile), [Docker Compose](https://coolify.io/docs/applications/builds/docker-compose), [deploying an image](https://coolify.io/docs/applications/deployments/docker-image), [deploy webhooks](https://coolify.io/docs/core/automation/deploy-webhooks), [automatic deployments and watch paths](https://coolify.io/docs/applications/deployments/automatic-deployments), [GitHub Actions](https://coolify.io/docs/applications/sources/github/actions), [registries](https://coolify.io/docs/applications/builds/docker-registries)
- GitHub: [required checks and skipped workflows](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/defining-the-mergeability-of-pull-requests/troubleshooting-required-status-checks), [protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches), [CODEOWNERS](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners), [environments](https://docs.github.com/en/actions/deployment/targeting-different-environments/using-environments-for-deployment), [reusable workflows](https://docs.github.com/en/actions/using-workflows/reusing-workflows), [container registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry), [build provenance](https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds), [Dependabot options](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference)
- Toolchains: [Turborepo repository structure](https://turborepo.dev/docs/crafting-your-repository/structuring-a-repository), [npm workspaces](https://docs.npmjs.com/cli/v11/using-npm/workspaces), [Go workspaces](https://go.dev/doc/tutorial/workspaces) and [Go modules reference](https://go.dev/ref/mod), [Cargo workspaces](https://doc.rust-lang.org/cargo/reference/workspaces.html), [uv workspaces](https://docs.astral.sh/uv/concepts/projects/workspaces/), [Tauri sidecars](https://v2.tauri.app/develop/sidecar/), [Docker build context](https://docs.docker.com/build/concepts/context/), [Twelve-Factor: build, release, run](https://12factor.net/build-release-run) and [config](https://12factor.net/config)

---

## Checks to try by hand

Steps built so far, as they look on the live site. Automated tests cover the server side. Steps 1 and 2 (invitations) come first, then step 11 (teams and roles).

## Settings and setup to do first

Everything below is yours to do: secrets are set in Coolify only, never in chat or in a file. A step whose settings are empty stays off
and the rest keeps working. Each service's `env/<service>.production.example` explains every setting. Tick a row once it is done.

### Tokens between services

Each token is a random value of 32 characters or more (`openssl rand -hex 32`). The same value goes on both sides.

| # | Set | On | Matching value on | Turns on |
|---|---|---|---|---|
| T1 | `DIALER_TOKEN` | crm-core | dialer-sms `CRM_TOKEN` (and `CRM_URL=http://crm-core:8107`) | The dialer asking the CRM about leads and logging calls (steps 10, 21, 25) |
| T2 | `AUTHZ_TOKEN` | dialer-sms | authz `AUTHZ_TOKENS`: add `,dialer-sms=<token>` | The dialer checking people's rights |
| T3 | `BILLING_TOKEN` (and `BILLING_URL=http://billing:8103`) | dialer-sms | billing `BILLING_TOKENS`: add `,dialer-sms=<token>` | Budgets for calls and texts (step 22) |
| T4 | `BILLING_TOKEN` (and `BILLING_URL=http://billing:8103`) | crm-core | billing `BILLING_TOKENS`: add `,crm-core=<token>` | Charging the in-app assistant, with the daily cap (step 26), reading the plan's file storage (step 38) and the shared-learning discount (step 45) |
| T5 | `AGENT_TOKEN` | assistant | crm-core and dialer-sms `ASSISTANT_TOKEN` (and `ASSISTANT_URL=http://assistant:8109`) | The in-app assistant and call summaries (step 26); needs `OPENROUTER_API_KEY` on the assistant |
| T6 | `NOTIFY_MAIL_TOKEN` (and `NOTIFY_MAIL_URL=http://notifications:8102`) | crm-core | notifications `NOTIFY_TOKENS`: add `,crm-core=<token>` | Scheduled report emails (step 32) |
| T7 | `AUTH_MCP_TOKEN` | auth | mcp `MCP_AUTH_TOKEN` | Outside AIs asking for changes that wait for you (step 24) |

### Per container in Coolify

What each container needs added or changed for steps 10 to 34, by the names in your Coolify project. Private addresses use each
container's network alias (`http://<alias>:<port>`), as the existing settings do. Every setting's meaning is in
`env/container-notes.json`; `node tools/env-notes.mjs render <name>` prints a container's list (names and notes, never values), and
`node tools/env-notes.mjs check` confirms the examples and notes agree.

**Compared with Coolify on 2026-11-19** (read through Chrome; setting names only, plus the non-secret addresses below; nothing was changed):

- **Billing is down.** Status Exited; its last three deploys (2026-11-18) failed the health check because the `core-api=` entry in
  `BILLING_TOKENS` is shorter than 32 characters. core-api is retired: remove that entry (or give it a 32+ character value) and redeploy.
- **Notifications (corrected 2026-11-20):** it is deployed and running ("Caller Whale Notifications", alias `notifications`, port 8102,
  settings PORT NOTIFY_TOKENS NOTIFY_SMTP_HOST NOTIFY_SMTP_PORT NOTIFY_SMTP_USER NOTIFY_SMTP_PASSWORD NOTIFY_MAIL_FROM). The first read missed its row.
  There is no ClamAV (added 2026-12-30).
- **Gateway:** `ROUTES` already sends `gate.callerwhale.com` to `http://crm-core:8107` (verified). Missing: `AUTHZ_URL` and `AUTHZ_TOKEN` (step 35).
- **CRM Core** has only `PORT DATABASE_URL AUTH_JWKS_URL AUTHZ_URL AUTHZ_TOKEN NOTIFY_URL CORS_ORIGINS IMPORT_DIR IMPORT_DB_ROLE
  MAX_IMPORT_MB LEARNING_URL LEARNING_TOKEN DIALER_TOKEN`. Missing from its row: `APP_URL`, `BILLING_URL/TOKEN`, `ASSISTANT_URL/TOKEN`,
  `NOTIFY_MAIL_URL/TOKEN`, `CLAMD_ADDR`, `GOOGLE_*`, `EMAIL_*`/`AWS_*`.
- **Dialer** (deployed, simulate settings present) has `CRM_URL/TOKEN` and `AUTHZ_URL/TOKEN`; missing `BILLING_URL/TOKEN` and `ASSISTANT_URL/TOKEN`.
- **Assistant** has `OPENROUTER_API_KEY` but no `AGENT_TOKEN` (T5). **Auth** has `AUTH_MCP_TOKEN` (T7), no `STATUS_PROBES`;
  `AUTH_DEV_TOKENS` is `false` (good). **Authz** and **Billing** token lists exist; which names they hold was not read (values).
- **Monitoring cannot redeploy.** `RELAY_TOKEN` and `PUSH_TARGETS` are listed but **empty**, so every deploy since step 42 stops at "required variable ... is missing a value" (2026-11-18 and the step 48 deploy of 2026-11-19); the containers from 2026-11-11 keep running. Do S7 to unblock it, then redeploy (CD4).
  **2026-11-20:** redeployed after `RELAY_TOKEN` and `PUSH_TARGETS` got values. The deploy finished and grafana-proxy now runs from
  its CI image (the gateway's /staff/monitoring answers 401 as before). alert-relay restarts in a loop: `PUSH_TARGETS` holds a token, but it
  must be `owner=https://ntfy.sh/<topic>,cofounder=https://ntfy.sh/<topic>`. Fix it and redeploy; nothing else depends on alert-relay.
- **Web apps (IM2):** the Dashboard builds with `auth.callerwhale.com` and `gate.callerwhale.com`, the same as the repository's
  `CALLERWHALE_AUTH_URL` and `CALLERWHALE_API_URL`. It also has `VITE_CALLERWHALE_MESSAGING_URL` (`chat.callerwhale.com`), which has no
  repository variable and is not in `cw-crm-web`'s `buildArgs` in `tools/production.json`: the CI image has no team chat, so fix this
  before step 48 moves the Dashboard to it. The website's `LANDING_API_ORIGIN` is `api.callerwhale.com`, which the gateway does not route.
- Everything else (Authorization, CRM Core, Dialer, Importing Worker, Learning, MCP, Messaging, Assistant, Gateway, Live Server,
  Dashboard, Landing Web, Monitoring and the nine databases) is Running.

| Container | Add or change | Then |
|---|---|---|
| Caller Whale Gateway | Redeploy for steps 40 and 42's auth routes (help, support, feedback, browser errors). `AUTHZ_URL=http://authz:8104` and `AUTHZ_TOKEN` (the `gateway=` value in authz's `AUTHZ_TOKENS`) for agencies' place limits (step 35); **verify** `ROUTES` sends `gate.callerwhale.com` (its `CORE_HOST`) to `http://crm-core:8107`. The example still shows `http://notifications:8102` there; the CRM's routes (sync, imports, Google's return, email links and unsubscribe, tool keys) need crm-core | Redeploy (new open routes for steps 28, 29, 33 and auth's step 34 routes) |
| Caller Whale Live Server | nothing new | — |
| Caller Whale AI Assistant | `AGENT_TOKEN` (T5); `OPENROUTER_API_KEY` (S3) | Redeploy |
| Caller Whale Authentication | `STATUS_PROBES` (optional), like `sign_in=http://auth:8101/healthz,crm=http://crm-core:8107/healthz,calls=http://dialer-sms:8113/healthz,chats=http://messaging:8108/healthz`; `AUTH_MCP_TOKEN` (T7) if not set | Redeploy (new tables for the status page and breach notices) |
| Caller Whale Authorization | `AUTHZ_TOKENS`: add `gateway=<token>` (step 35) and `dialer-sms=<token>` (T2), and `messaging=<token>` if it is not there; optional `AUTHZ_FEATURES_EVERYWHERE=teams_v2` (P-1) | Redeploy |
| Caller Whale Billing | `BILLING_TOKENS`: add `dialer-sms=<token>` (T3) and `crm-core=<token>` (T4) | Redeploy (the `ai` use kind) |
| Caller Whale CRM Core | `CLAMD_ADDR=clamav:3310` (step 38, after ClamAV runs); `DIALER_TOKEN` (T1); `ASSISTANT_URL=http://assistant:8109`, `ASSISTANT_TOKEN` (T5); `BILLING_URL=http://billing:8103`, `BILLING_TOKEN` (T4); `NOTIFY_MAIL_URL=http://notifications:8102`, `NOTIFY_MAIL_TOKEN` (T6); `APP_URL=https://app.callerwhale.com` (**verify** the CRM web app's address); `GOOGLE_*` (S4, `GOOGLE_REDIRECT_URL=https://gate.callerwhale.com/api/v1/google/callback`); `EMAIL_*` and `AWS_*` (S5, `EMAIL_PUBLIC_URL=https://gate.callerwhale.com`) | Redeploy (migrations 0032 to 0041 run on start) |
| Caller Whale Dialer | `CARRIER_CHECK=on` (the default) and, live, `TELNYX_WEBHOOK_URL` for the 10DLC updates (step 39). Deploy it first (S1): `CRM_URL=http://crm-core:8107`, `CRM_TOKEN` (T1); `AUTHZ_URL=http://authz:8104`, `AUTHZ_TOKEN` (T2); `BILLING_URL=http://billing:8103`, `BILLING_TOKEN` (T3); `ASSISTANT_URL=http://assistant:8109`, `ASSISTANT_TOKEN` (T5); `TELNYX_*` (S2) | Simulator first, then live |
| Caller Whale Importing Worker | nothing new | — |
| Caller Whale Learning | nothing new | — |
| Caller Whale MCP | nothing new (`MCP_AUTH_TOKEN` is auth's `AUTH_MCP_TOKEN`) | — |
| Caller Whale Messaging | nothing new | — |
| Caller Whale Notifications | `NOTIFY_TOKENS`: add `crm-core=<token>` (T6) | Redeploy (the report, status, breach notice and support reply emails) |
| ClamAV (new, step 38) | A new container from the open-source `clamav/clamav` image (tag `1.5`; running since 2026-12-30, with one processor core at most), on the same network with the alias `clamav`, port 3310, no domain, a volume at `/var/lib/clamav`, a memory limit of 2 GB. Settings: `CLAMD_CONF_StreamMaxLength=30M`, `CLAMD_CONF_ConcurrentDatabaseReload=no` and `FRESHCLAM_CONF_TestDatabases=no` (without the last two it needs about 3 GB while it renews its virus list, which it does once a day) | Then set crm-core's `CLAMD_ADDR=clamav:3310` and redeploy crm-core, billing (the storage limit) and the gateway (shared-file links) |
| The website (landing-web) | nothing new | Redeploy (the /status page and the outage banner) |

### Outside accounts and their settings

| # | Do | Then set | Turns on |
|---|---|---|---|
| S1 | Deploy the dialer (`telnyx-backend-production`) in Coolify, simulator first (`TELNYX_MODE=simulate`) | The rows of T1 to T3, T5 | Calls, texts, captions, opt-outs (steps 10, 21, 25, 26) |
| S2 | Telnyx: account, numbers, a messaging profile; each agency's 10DLC brand and campaign are now submitted from Caller Whale (step 39), so set `TELNYX_WEBHOOK_URL` to the dialer's public `/webhooks/telnyx` | dialer-sms `TELNYX_*` (see its example), then `TELNYX_MODE=live` | Real calls and texts. Check that STOP gets the carrier's own confirmation (D9) |
| S3 | OpenRouter account and key | assistant `OPENROUTER_API_KEY` | The website helper's AI and the in-app assistant |
| S4 | Google Cloud: a web OAuth client with the Calendar API, asking only `calendar.freebusy` and `calendar.app.created`; submit it for Google's verification | crm-core `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GOOGLE_REDIRECT_URL`, `GOOGLE_TOKEN_KEY` (`openssl rand -base64 32`), `APP_URL` | Google Calendar per person (step 28) |
| S5 | Amazon SES: an IAM user (send, create and check identities), production access out of the sandbox, the reply domain's MX to SES receiving, a receipt rule to an SNS topic (Base64), the topic subscribed to `https://<api>/api/v1/public/email/inbound`, a configuration set whose event destination sends Bounce and Complaint events to that topic | crm-core `EMAIL_SES_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `EMAIL_PUBLIC_URL`, `EMAIL_REPLY_DOMAIN`, `EMAIL_SNS_TOPIC_ARN`, `EMAIL_SES_CONFIGURATION_SET` | Email to leads and replies (step 29) |
| S6 | Redeploy the gateway (`gateway-backend-production`) | nothing | Google's return, email clicks, unsubscribe and inbound replies (steps 28, 29), and outside tools' keys (step 33) reaching the CRM |
| S7 | Phone alerts (step 42): install the ntfy app on both phones, each subscribe to a long random topic of your own | monitoring resource `PUSH_TARGETS` (owner=https://ntfy.sh/<topic>,cofounder=https://ntfy.sh/<topic>), `RELAY_TOKEN` (`openssl rand -hex 32`), optional `ONCALL_FROM` | Urgent alerts to whoever is on call |

### Switches and choices in the product

| # | Do | Why |
|---|---|---|
| P-1 | Turn `teams_v2` on for your agency (staff: `PUT /v1/orgs/{org}/features/teams_v2`), or `AUTHZ_FEATURES_EVERYWHERE=teams_v2` on authz for everyone | The new team rules (step 11) that later steps build on |
| P-2 | Right after crm-core with step 30 is deployed: as the owner, show full numbers to each team that still uses the old screens (`PUT /api/v1/teams/{id}/full-numbers {on: true}`) | Agents see "••• 1234" until the CRM screens get a call button that dials through the dialer |
| P-3 | Set the agency's time zone, postal address (`PUT /api/v1/email/settings`) and, if wanted, the AI's suggestions and required captions (`PUT /api/v1/ai-settings`) | Reports by your day; email needs the address; captions are off until switched on |
| P-4 | Turn commissions on only if you want them (`PUT /api/v1/commissions/settings`) | Off by default (step 27) |
| P-5 | Once the dialer runs live and your agency's registration is approved: crm-core `CARRIER_CHECK=on` | Imports wait for each agency's verified business (step 39). The dialer's own check is on from the start |
| P-6 | After the lawyer approved the agreement (W-9): crm-core `SHARED_LEARNING=on` | Agencies that agreed and whose notice staff checked start sharing counts (step 45) |

### For the lawyer (before real leads)

| # | Item | Where it is used |
|---|---|---|
| W-1 | The data processing agreement's text (now a draft version `2026-11-draft`) | Step 31: the owner accepts it |
| W-2 | The list of opt-out words, and "no calls from anyone" | Steps 25, 26 |
| W-3 | The recording notice per state | Step 21 |
| W-4 | The longest time recordings, captions and lead views may be kept | Steps 26, 30 |
| W-5 | The email footer (postal address, unsubscribe) and consent wording | Steps 25, 29 |
| W-6 | The words agencies send the carriers about how they text (campaign description, how people agree, sample texts), the referral consent (step 37) and the form consent (step 36) | Steps 36, 37, 39 |
| W-7 | Where the data is kept, for the terms and privacy notice: the European Union, currently France (Paris), perhaps Germany later; and that deleted data leaves backups within 30 days (D298, D370) | Step 41 |
| W-8 | What a person is sent with their data, and the wording when their data is deleted (D310, D367) | Step 44 |
| W-9 | The shared-learning agreement's text (a draft in crm-core, version `2026-11-draft`), what an agency's notice to leads must say for staff to check it, and that learned patterns stay after withdrawal (D326, D327) | Step 45 |

## Invitation steps 1 and 2

Built and deployed on 2026-11-17.

**Built around what you can do today:**
- Each check uses a **new throwaway address**, so nothing needs withdrawing.
- Each check invites as **Team manager** or **Client / partner**, which need no team. Callers and closers need a team until invitations can carry teams (build step 3).

Your agency's invitations are on the Dashboard under **Overview → Usage → Invite workspace members**. "Invited person" means the throwaway account, signed in on its own: another browser profile or a private window.

### As the agency (your account)

| # | Do | Expect |
|---|---|---|
| A1 | Open the invite panel | "Invitations last **7 days**". The choice can be changed and stays after a reload. |
| A2 | Change it to 3 days, invite a new address | That invitation ends 3 days from now. Set it back to 7 afterwards. |
| A3 | Invite a new address | "Invitation emailed." The row says **Waiting**, **Emailed**, with Resend, Extend and Withdraw. |
| A4 | Hover Resend right after sending | Greyed out: "Can be resent after …" (one hour after sending). |
| A5 | After an hour, press Resend | "Invitation emailed again." It works three times in all; after that the button is gone. |
| A6 | Press Extend | "Extended until …", a full validity from now. It works twice in all; after that the button is gone. |
| A7 | Invite the same address twice | "An invitation is already pending for this email." |
| A8 | Invite an address that blocked your agency (see B6) | "This person has chosen not to receive invitations from this agency." |
| A9 | Look at the list a day after an invitation was declined (see B5) | It still shows, as **Declined**, for a week. |

### As the invited person (throwaway account)

| # | Do | Expect |
|---|---|---|
| B1 | Open the invitation email | Subject "Join *your agency* on Caller Whale" and a button "Open the invitation". The agency's name appears once you have opened the CRM since the deploy; before that it reads "Mohammed Hesham's workspace". |
| B2 | Press the button while signed out | Sign-in page; after signing in, the Dashboard opens with this invitation. |
| B3 | Sign up with that address but do not confirm the email yet | "An invitation is waiting. Confirm your email to see it." and nothing else. |
| B4 | After confirming, look at "Your invitations" | Agency name, "owner Mohammed Hesham", the role, when it was sent and when it ends, with Accept, Decline, Block this agency and Report this invitation. |
| B5 | Decline one invitation | It disappears. Opening its email link again says "You declined this invitation." The agency sees Declined (A9). |
| B6 | On another invitation, Block this agency | It disappears and the agency can no longer invite this address (A8). |
| B7 | Report this invitation, with or without a reason | "Thank you. Caller Whale staff will look at this invitation." The invitation stays. |
| B8 | Open an invitation's link while signed in as a **different** account | "This invitation was sent to c•••••@nbasweeps.com. Sign in with that address to accept it." |
| B9 | Accept an invitation | You land on the Dashboard as a member of the agency. Opening its link again says "You already accepted this invitation." |

### Not checkable by hand yet

- **Blocked, Cancelled, the daily limit:**
  - "Blocked" needs a team deleted, or seats lowered, after sending.
  - "Cancelled: inviter removed" needs a team lead who sent invitations, which comes with step 3.
  - The 50-a-day limit would take 50 invitations.
  - Automated tests cover all three.
- **Unblocking an agency:** the server supports it, but there is no button yet. It comes with the CRM's people screens (D332).
- **Reported invitations:** staff can list them through the server, but there is no staff screen yet.

## Step 11: teams and roles

All of this sits behind the **new team rules** switch, off until you turn it on. It's on the same panel as your agency's teams (Overview → Usage → Teams and members). As platform staff you see "New team rules for this agency (staff only): off · Turn on". Turning it off takes the new abilities away at once; what was saved stays.

### Before turning it on

| # | Do | Expect |
|---|---|---|
| T1 | Create a team with "Team lead: Choose later" | It's created with no lead. This works now without a fresh two-step code, because inside your own agency you're its owner, not staff. |
| T2 | Look at the role choices for an invitation | Team lead, Caller, Acquisitions / closer, Client / partner. **No** Admin or Data researcher yet. |
| T3 | Read the panel | "Team lead" everywhere it used to say "Team manager". |

### After turning it on

| # | Do | Expect |
|---|---|---|
| T4 | Press "Turn on" | "The new team rules are on for this agency." The Teams table gains **Team leads** (pick several with Ctrl-click) and **Deputy leads**. |
| T5 | Invite someone as **Admin**, and someone as **Data researcher** into a team | Both roles now appear in the role list. The researcher needs a team, like a caller. |
| T6 | Give a team two leads (once you have two Team leads) | Both show; either can manage that team's callers. Neither can suspend the other. |
| T7 | Change a caller's teams to two or three teams | Saved; the Members list shows every team. More than five is refused. |
| T8 | Give a person two roles (for example Team lead and Closer) | Saved; both roles show. |
| T9 | Name a deputy lead for a team | Saved. In the CRM, the deputy sees that team's leads, but not the leads of colleagues in their own team. |
| T10 | Try to name a fourth admin | "This agency has 3 admins, its limit. Ask Caller Whale to raise it." |
| T11 | As an admin (second account), try to change another admin | "Only the agency owner changes an admin." |
| T12 | Remove a team lead who leads a team | Allowed now. The team keeps its other leads, or has none. |
| T13 | Press "Turn off" | Two leads on one team, deputies, admins and several teams can no longer be saved. Teams keep what they had. |

### Not in this step

- **Authenticator:** team leads and deputies aren't asked to set up an authenticator yet (D95). That comes with the sign-in work (step 35).
- **Team switch:** the CRM's team switch and "All my teams" view come with the CRM's people screens.
- **Researcher seat price:** a researcher still takes a normal seat. The cheaper researcher seat comes with billing (step 22).

## Step 3: invitations that carry teams, team leads inviting, leaving

| # | Do | Expect |
|---|---|---|
| S1 | Create a team with no lead, then invite a new address as **Team lead** and pick that team under "Teams they will lead" | Sent. When the person accepts, the Teams table shows them as that team's lead, with nothing more to do. |
| S2 | Under the old rules, pick a team that already has a lead | "… already has a team lead. A team gets several leads under the new team rules." |
| S3 | With the new team rules on, sign in as a team lead (second account) and open **Invitations** | The panel is there. They can invite a caller, closer or researcher into a team they lead, and see only the invitations they sent. |
| S4 | As that lead, try a team they don't lead, or the Team lead role | Refused, with the reason. |
| S5 | As that lead, invite when every seat is taken | "Every seat is taken. Your agency owner has been asked to add one; nothing is charged until they do." On your account, the Invitations panel lists the request with a **Done** button. |
| S6 | Take that lead off their team | Their waiting invitations into that team show **Cancelled: The person who sent it can no longer invite.** |
| S7 | As a member (not the owner), press **Leave** next to the agency under Memberships | Asked to confirm; then the agency is gone from their dashboard. Their waiting invitations are cancelled. Your account has no Leave button for your own agency. |

Not in this step:
- **CRM screens:** the people and invitation screens in the CRM come later.
- **Handing on work:** the screen for handing on the work of someone who left is step 12.
- **Clients:** team leads inviting clients comes with the clients step.

## Step 20, part A: leads and teams (server only)

Team settings, the unassigned pool and claiming have no screen yet; they come with the CRM's people screens, and automated tests cover them. You can check these in the CRM as it is:

| # | Do | Expect |
|---|---|---|
| L1 | As a team lead, assign a lead of your team to a team you don't lead | "A team lead moves leads only between teams they lead". As the owner it works. |
| L2 | As a caller, hand off a lead to a closer in another team | "Hand off to someone in this lead's team. Sending it to another team is a move a team lead makes". The same closer in your own team works. |
| L3 | As a team lead, delete a lead | "Only the agency owner or an admin deletes a lead for good. Archive it instead". Archive still works; the owner can still delete. |

## Step 20, part B: whole-team view and imports into a team (server only)

The whole-team view setting, the "already exists in another team" decision and removing a list have no CRM screen yet; automated tests cover them. Once they have screens:

| # | Do | Expect |
|---|---|---|
| L4 | As a team lead, turn on "agents see the whole team" | The team's callers see each other's leads, marked read-only; they can open them but not change them, add notes or see deal figures. Another team sees nothing new. |
| L5 | Import a list into a team | Its new leads land unassigned in that team, for its leads to hand out. |
| L6 | Import a list containing someone another team already holds | That row waits; the importer sees "These leads already exist in another team" with a count only. You choose: they keep it, both keep a copy, or move it here. |
| L7 | Remove a list you imported less than 24 hours ago, before anyone worked it | Its new leads are gone. After a call, note, deal or edit on any of them, it is refused. |

## Step 20, part C: tags, merging, retention (server only)

No CRM screens yet; automated tests cover them. Once they have screens:

| # | Do | Expect |
|---|---|---|
| L8 | As the owner, make an agency tag; as a team lead, make a team tag; as a caller, try to make one | The first two work; the caller can only apply existing tags. A team's tag can't go on another team's lead. |
| L9 | As a team lead, merge two copies of the same person in your team | One lead remains with both histories, every number and email; the other disappears. Undo within 7 days brings it all back; after 7 days undo is refused. A caller can't merge. |
| L10 | As the owner, set "keep unworked leads 30 days" | The list of leads due appears. Keeping one with a reason takes it off the list. Only the owner removes what is due; nothing goes on its own. |

## Step 12: handing on work (server only)

No screen yet; automated tests cover it. Once it has one:

| # | Do | Expect |
|---|---|---|
| H1 | Remove a caller who holds leads | Their leads stay in their team; the team's lead can open and work them. "Hand on" lists the person with how many leads and tasks. |
| H2 | As the team's lead, hand their leads to another caller | The leads and their open callbacks move, due times kept; notes stay on the leads. Another team's part stays for that team's lead or you. |
| H3 | Hand the rest back to the team | Those leads become the team's unassigned leads. |
| H4 | Suspend a caller, then restore them without handing anything on | All their leads are still theirs. |

## Step 16, part A: directory, record of people changes, edit window, search

| # | Do | Expect |
|---|---|---|
| D1 | As a caller (second account), open the CRM's team list or directory | Everyone in the agency with role and team. Emails show only for themselves, not for others. As the owner, every email shows. |
| D2 | Edit a chat message right away, then after 15 minutes | The first edit works; the second says "A message can be edited for 15 minutes after it was sent." Deleting still works. |
| D3 | Suspend a caller with a reason, then ask for the record of people changes (no screen yet: `GET /v1/orgs/{org}/people-log`) | The owner sees everything; the team's lead sees their team's changes; the caller sees only what was done to them, with the reason. |
| D4 | Search messages (no screen yet: `GET .../messages/search?q=`) | Only messages in conversations the person is in, in this agency. |

## Step 16, part B: team chats, announcements, mentions (server only)

The CRM's Inbox still shows sample conversations, so these wait for its chat screen. Automated tests cover them.

| # | Do | Expect |
|---|---|---|
| C1 | Put a caller in a team, then open chats as them | A chat named after the team, with its lead, deputies and members, and the Announcements channel. You, the owner, are not in a team chat you do not lead. |
| C2 | As the caller, try to leave the team chat, then mute it | Leaving is refused ("Everyone in a team is in its chat while they are in the team"); muting works. |
| C3 | Move the caller to another team; rename the first team | They leave the first team's chat and join the second's, with only new messages unread. The first chat takes the new name. |
| C4 | As the caller, post in Announcements; as the team lead, post one marked important with @everyone | The caller is refused and can still react; the lead's post shows as important and mentions everyone. |
| C5 | In a team chat write @team and @managers; in a direct chat write @team | The team's people, then its leads and deputies, are mentioned; in a direct chat @team needs a team named. |

## Step 4: name tags and privacy

On callerwhale.com, Settings → Privacy. Use a throwaway account where a second person is needed.

| # | Do | Expect |
|---|---|---|
| N1 | Open Settings → Privacy | A note "You have a tag" with your full name, e.g. Your Name#K7P2; "Got it" hides it for good. |
| N2 | Change your tag to something with an O or a 1 | Refused: those characters are left out. A tag like WHALE saves. |
| N3 | Change your tag a third time the same month | Refused: twice in 30 days, with how many days to wait. |
| N4 | Set "Who can see my phone number" to Nobody, then to owners, admins and team leads | Saved each time. In the agency's member list, a member's phone shows only when their own setting allows it. |
| N5 | Send an invitation and open it as the invited person | The owner is named in full, with the tag. |

## Step 15: sign-up inside an invitation, devices, My access

| # | Do | Expect |
|---|---|---|
| P1 | Invite a throwaway address that has no account; open the email's link in a private window | The sign-up page, with the address filled in and locked and who invited you. After creating the account, no confirmation email is needed and the invitation is there to accept. |
| P2 | Open the same email link again | "This invitation link has ended or was already used." |
| P3 | Sign in with "Keep me signed in" unticked, then close the tab and open callerwhale.com again | You are signed out. With it ticked, you stay signed in. |
| P4 | Settings → My access | Your agency by name with your role (and teams if any), waiting invitations, your signed-in devices with "Sign out", and "Download my data", which saves a file. |
| P5 | As the throwaway member, Settings → My access → Leave | You leave at once; the agency's member list no longer shows you. |

## Step 5: the web cache (app.callerwhale.com)

| # | Do | Expect |
|---|---|---|
| W1 | Open the CRM in two tabs; change a lead in one | The other shows the change within a minute (at once when live updates are on), without losing its place in the list. |
| W2 | Start typing a note, and meanwhile have someone import a large list | Your note and the screen stay as they are; the records load again only after you stop typing. |
| W3 | Turn the network off, change a lead, then try to close the tab | The browser asks before closing. Turn the network back on instead: the change is sent. |
| W4 | With two agencies: change something while offline, switch agency, then switch back online and return | The change waited and is sent when you are back in that agency. |
| W5 | Remove the throwaway member while they have the CRM open | Within a minute their screen leaves your agency and says they no longer have access. |
| W6 | Sync page → Reload everything | The records load again from the start; the line under the title says when they were last up to date. |

## Step 13: handing over an agency

Needs two-step sign-in on both accounts. Do it with a throwaway agency, not your real one.

| # | Do | Expect |
|---|---|---|
| O1 | As a throwaway agency's owner, Dashboard → Hand over this agency: pick a member, "You become: An admin", Offer | "Offered. They have 7 days to accept." and the offer shows with Cancel. |
| O2 | As that member, Dashboard → Agencies offered to you → Accept | "You now own …". The old owner is now an admin. Without two-step sign-in it asks for it first. |
| O3 | Offer again and Cancel | "Cancelled. Nothing changed." The member no longer sees it. |
| O4 | As staff, staff area → Access → Pause and hand on: pause the throwaway agency | Its members can open it but cannot call, import or invite. "End the pause" undoes it. |
| O5 | As an admin of the paused agency, Memberships → Owner unreachable? | "Asked." Staff see the request, and Approve is refused until the agency has been paused for 14 days. |

## Step 17: solo to agency

| # | Do | Expect |
|---|---|---|
| U1 | With a throwaway solo workspace that has a few leads, CRM → Team → Make this an agency | "Your workspace is now an agency. N leads are in <your name>'s team." After the reload you are the agency owner, and the leads keep their history. |
| U2 | Look at the Team page again | The button is gone; inviting callers works as in any agency. |

## Step 18, part A: unpaid plans and closing an agency

| # | Do | Expect |
|---|---|---|
| G1 | As staff, give a throwaway agency a membership that ends today; open its Dashboard the next day as its owner | "Plan needs paying": everything keeps working until the date shown. A caller of the agency sees nothing yet. |
| G2 | Eight days later (or ask me to move its unpaid date back) | Everyone sees "read-only": reading and exporting work, calling, importing and inviting do not. |
| G3 | As the throwaway agency's owner (two-step sign-in), Dashboard → Close the agency | Members lose access at once; waiting invitations show as cancelled; "Reopen the agency" brings everything back. |

## Step 18, part B: choosing who keeps a seat

| # | Do | Expect |
|---|---|---|
| K1 | As staff, give a throwaway agency with three people a plan with 2 seats | Its owner's Dashboard shows "Choose who keeps a seat": keep up to 1 besides you. |
| K2 | Tick one person and press Keep these people | "1 suspended until a seat is free." The other person is suspended with the reason shown to them; restoring them is refused until a seat is added. |

## Step 19: support access

| # | Do | Expect |
|---|---|---|
| S1 | As a throwaway agency's owner, Dashboard → Support access → Let support in (24 hours) | "Support can come in until …". |
| S2 | As staff, staff area → Access | The agency is listed until that time; in the CRM it appears among your agencies, where you can read but not edit leads, export or open team chats. |
| S3 | As the owner, End support access now | Staff lose the agency at once; the record of people changes shows the grant, the visit and the end. |

## Step 25: do not call

Use throwaway agencies and the dialer's simulator (not yet deployed: run it locally as its README says).

| # | Do | Expect |
|---|---|---|
| D1 | In a throwaway agency, mark a lead "Do not call", then add another lead with the same number in another format | The new lead is do-not-call at once. A lead with that number in another throwaway agency is not. |
| D2 | As a caller, try to clear "Do not call" on that lead | Refused: the owner or an admin lifts it on the block list, with a reason. |
| D3 | As the owner, `POST /api/v1/blocks/lift` without a reason, then with one | The first is refused; the second lifts it, and `GET /api/v1/blocks` shows who marked, who lifted and why. |
| D4 | Log a "Do not call" call with "wants no calls from anyone", then add a lead with that number in a second throwaway agency | The second agency's lead is do-not-call; its check says the number is in Caller Whale's database. |
| D5 | From the second agency's owner, ask for a review with a reason; as staff, `GET /api/v1/platform/do-not-call`, then remove it with a reason | The review is listed with every mark; after removal the second agency may call the number, and the first agency's own block stays. |
| D6 | In the simulator, reply "Stop calling me" from a lead's number | Texts still go; the CRM blocks calls only. |
| D7 | Reply "Let's stop at that price" | The reply is marked as waiting; texting is refused until the sender chooses "not an opt-out" or "opt-out". |
| D8 | Reply "Leave me alone", then "START" | Texts and calls are blocked, then START lifts what the reply made (never a block a person made). |
| D9 | On a real 10DLC number (once live), text STOP | The carrier sends its own confirmation, and Caller Whale sends none. |

## Step 26, part A: scripts, call review, AI switches

| # | Do | Expect |
|---|---|---|
| A1 | As a throwaway agency's owner, write a script for a client; as a caller, try to write one | The owner's is saved; the caller is refused. |
| A2 | As a team's lead (the team works for that client), write the team's version; open a lead of that team as its caller | The caller reads the team's version; a lead of another team gets the client's script. |
| A3 | As the team's lead, score one of the caller's calls on two checklist items with a comment | The caller's "my reviews" shows it with the average; the team's reviews show the team and the caller's average. |
| A4 | As the caller, try to score your own call | Refused. |
| A5 | As the owner, switch the AI's suggestions on and require captions; as the team's lead, switch suggestions off for the team | The team's callers are told suggestions are off; captions are still required. |

## Step 26, part B: captions and call signals (simulator)

| # | Do | Expect |
|---|---|---|
| B1 | With the AI's suggestions off and captions not required, call a lead with scenario `callback` | No captions; nothing is pre-selected. |
| B2 | Switch the AI's suggestions on (owner) and call with scenario `callback` | Captions show "can you call me back tomorrow at 5?", a callback signal at 17:00 tomorrow (agency time), and "Callback" pre-selected. |
| B3 | During a call, `POST /sim/say` "stop all these companies calling me", then confirm the "anyone" signal | "Do not call" is pre-selected and logged; in the CRM the number goes to Caller Whale's database. |
| B4 | Pause the recording, have the lead say a line, resume | The line said while paused is not in the captions. |
| B5 | Set the keeping time to 7 days | Captions older than that disappear within a minute. |

## Step 26, part C: the in-app assistant (after the owner sets AGENT_TOKEN, ASSISTANT_URL/TOKEN and crm-core's BILLING_URL/TOKEN in Coolify)

| # | Do | Expect |
|---|---|---|
| I1 | As a caller in a throwaway agency, ask for a lead's summary | A short summary of its calls and notes; nothing is added to the lead. |
| I2 | Ask for a text draft, then save it | The draft can be edited; saved, it shows as a note "Text drafted with the assistant". |
| I3 | Ask for a text draft for a lead marked "Do not call" | Refused: the number is blocked. |
| I4 | Ask "how do I log a callback?" | An answer; nothing is kept on any lead. |
| I5 | Give the team an "ai" budget of 1 and ask twice | The second is refused with "budget ... used up". |
| I6 | After a captioned simulator call, ask for the call's summary | A summary and a suggested outcome; the outcome is pre-selected in the wrap-up. |

## Step 27: commissions

| # | Do | Expect |
|---|---|---|
| M1 | In a throwaway agency, open commissions before switching them on | "Commission tracking is off." |
| M2 | As the owner: switch on with a 20% split; callers 25 per appointment; one closer 10% of deals | Saved; an admin cannot change them. |
| M3 | A caller logs a call "Transfer"; the closer moves the lead's deal (fee 10,000) to Closed won | The caller sees 25 + 200; the closer 800; each sees only their own. |
| M4 | As the owner, override the closer's figure to 900 with a reason | The closer's total shows 900 with the reason. |
| M5 | Move the deal back to Negotiation | Its commission disappears. |

## Step 28, part A: pipeline, booking, credit

| # | Do | Expect |
|---|---|---|
| P1 | As a throwaway agency's owner, set stages "New offer, Signed"; as a team lead, try to change them | The owner's stick; the team lead is refused. |
| P2 | As a team lead, limit a closer to 09:00-17:00; as the closer, set 08:00-17:00, then 09:00-17:00 | The first is refused, the second saved. |
| P3 | As a caller of that team, list the team's slots and book one for a lead you work | The closer gets an appointment task at that time; booking the same slot again is refused. |
| P4 | A caller of another team lists those slots | Refused. |
| P5 | The closer moves the lead's deal to Closed won | The deal is credited to the caller and the closer; the lead shows Closed / Won and leaves the queues; commissions count the booking. |

## Step 28, part B: Google Calendar (after the owner creates the Google Cloud app and sets the GOOGLE_* settings and APP_URL)

| # | Do | Expect |
|---|---|---|
| G4 | As a closer, connect Google Calendar | Google asks only to see when you are busy and to manage a calendar Caller Whale creates; you return with "connected"; a "Caller Whale" calendar appears in Google. |
| G5 | Put a meeting in your own Google Calendar tomorrow at 10:00 | A caller of your team no longer sees your 10:00 slot. |
| G6 | A caller books one of your slots | An event "Caller Whale appointment" appears at that time; it holds only a link, which opens the lead in the right agency after sign-in. |
| G7 | Cancel the appointment | The event disappears. |
| G8 | Hand a suspended closer's work to another connected closer | The coming appointments and events move to the new closer's calendar. |
| G9 | Disconnect Google | The events leave your calendar and Google shows Caller Whale's access removed. |

## Step 29: email to leads (after the owner's SES setup and the EMAIL_* settings)

| # | Do | Expect |
|---|---|---|
| E1 | In a throwaway agency, email a lead before setting the postal address | Refused: set the agency's postal address first. |
| E2 | As the owner, set the address; add a sending domain you own; add its DNS records; check it | The records are listed (DKIM, SPF, DMARC); after DNS updates, the domain shows verified. |
| E3 | As a caller who works a lead with your own test address, send an email with a link | It arrives from team@yourdomain, ends with the agency's address and an unsubscribe link; the link opens the page and the click shows on the lead. |
| E4 | Reply to it from your test mailbox | The reply shows on the lead without the quoted email; after 15 minutes unanswered, the team's lead gets a task. |
| E5 | Open the unsubscribe link and press Unsubscribe | Sending to that address is refused for the agency. |

## Step 30: protecting leads

| # | Do | Expect |
|---|---|---|
| L1 | As an agent in a throwaway agency, open a lead | Its number shows as "••• 1234", in its calls too; calling through the dialer still reaches the real number. |
| L2 | As the agent, try to change that number | Refused: you see it masked. |
| L3 | As the owner, show the agent's team full numbers; reload as the agent | The full number shows. |
| L4 | As a team lead, export your team's leads; then as the owner allow it and try again; then try the whole agency | Refused, then a CSV of your team's leads, then refused. The owner sees each export in the record. |
| L5 | As the owner, open the agent's "what they looked at" and a lead's "who opened it" | The leads they opened with times, and their exports. |

## Step 31: setup, walk-throughs, material

| # | Do | Expect |
|---|---|---|
| F1 | As a new throwaway agency's owner, open the setup checklist | Name, hours, team, client, invite, authenticator, agreement; invite shows done once someone joined. |
| F2 | Rename the agency, skip hours, accept the agreement | Name and agreement done, hours skipped; an admin cannot accept the agreement. |
| F3 | As a caller, open the walk-through status, finish yours | Your role is listed until you finish it. |
| F4 | As a team lead, add material for your team and give it to a caller of your team, then to someone outside it | The first works, the second is refused; when the caller finishes it, you see it. |

## Step 32: overviews and reports (reports after the owner sets NOTIFY_MAIL_URL/TOKEN)

| # | Do | Expect |
|---|---|---|
| R1 | As a throwaway agency's owner, open the overview | What needs you today first (work to hand on, overdue callbacks by team, emails waiting), then today's calls and results. |
| R2 | As a team lead, open your team's overview and the dialer's waiting texts | Overdue callbacks, unassigned leads and emails waiting for your team; another team's is refused. |
| R3 | As the owner, open members' activity | Each member's last active day and days active this month. |
| R4 | As a team lead, schedule a weekly report for your team; wait until Monday (agency time) | An email with totals only and a link to the details. |
| R5 | As the owner, schedule a monthly report to a client's people | On the 1st, the client's people get the totals for their work only. |

## Step 33: keys and events (after the gateway is redeployed)

| # | Do | Expect |
|---|---|---|
| K3 | As a throwaway agency's owner, make a key "Web form" that adds leads to a team; try one that "makes calls" | The key shows once; the second is refused. |
| K4 | With the key, add a lead (`POST /api/v1/tools/leads`), then read it back | It waits unassigned in that team; reading a lead of another team answers not found. |
| K5 | Switch the key off and use it | Refused; the key's uses list each try, refused ones too. |
| K6 | Add an event address (for example a request-bin you own) for "deal won"; win a deal | A message with only the event, ids and time arrives, signed with the secret you were shown. |

## Step 34: status page and breach notices (after auth, notifications, gateway and the website are redeployed)

| # | Do | Expect |
|---|---|---|
| Z1 | Open callerwhale.com/status | Every part shows working; nothing in the last 30 days. |
| Z2 | Signed in, turn on status emails (`PUT /v1/me/status-emails {on: true}`); as staff, open an incident "Calls are down" for calls | The status page shows calls not working, every page shows the banner, and you get an email. |
| Z3 | As staff, resolve it with a note | The banner goes; the incident moves to the last 30 days with the note; you get a "Resolved" email. |
| Z4 | Set `STATUS_PROBES` on auth and stop a throwaway service it checks | After two minutes that part shows down; it comes back when the service does. |
| Z5 | As staff, send a breach notice to a throwaway agency (a practice run, as the breach plan asks once a year) | Its owner gets the notice; the list shows it went within 72 hours. |

## Step 35, part A: sign-in security (after auth, authz, notifications, gateway and the website are redeployed)

| # | Do | Expect |
|---|---|---|
| H1 | Sign in to a throwaway account from a browser it never used | An email "New sign-in" names the device and country; "This wasn't me" signs that device out and emails a reset link. |
| H2 | As a throwaway agency's owner, require an authenticator for everyone | A caller without one is asked to set it up before they can work. |
| H3 | Set the idle limit to 15 minutes; leave a member's tab closed for 20 minutes, then open it | They are signed out; with a call in progress they would not be. |
| H4 | As the owner, sign out a member; as an admin, try to sign out the owner | The member's devices are signed out; the admin is refused. |
| H5 | With an authenticator set up, reset your password with the email link alone, then with a recovery code | Refused, then done. |
| H6 | Ask support with the reset link (lost both); as staff, approve before and after 7 days | Refused before; after, the authenticator is removed and a reset link arrives. |

## Step 35, part B: Microsoft sign-in and place limits

| # | Do | Expect |
|---|---|---|
| H7 | In Firebase, turn on Microsoft (with an Azure app registration); open the sign-in page | "Continue with Microsoft" appears and signs you in; Profile can connect Microsoft. |
| H8 | As a throwaway agency's owner, limit it to your country and your office network (`PUT /v1/orgs/{org}/security {countries, networks}`) | A member working from another network is refused with "only from its office networks"; you, the owner, are not. |

## Step 36: website forms (after crm-core and the gateway are redeployed, with EMAIL_PUBLIC_URL set)

| # | Do | Expect |
|---|---|---|
| Y1 | As a throwaway agency's owner, make a form for a client and a team (`POST /api/v1/forms`) | You get its address and an embed snippet. |
| Y2 | Open the address on a phone; send it with the consent ticked | "Thank you"; a new unassigned lead of that client waits in that team, with the property and message as a note. |
| Y3 | Put the embed snippet on a page of a site you listed, then on another site | It shows on the listed site and is refused on the other. |
| Y4 | Send it with a number on the agency's block list | The lead comes in as do-not-call, and the form's submissions show it as blocked. |
| Y5 | Text the lead who ticked consent (through the dialer) | Allowed for that client; the same number under another client is not. |

## Step 37: sending a lead to another agency (after crm-core is redeployed)

| # | Do | Expect |
|---|---|---|
| Z1 | With two throwaway agencies A and B, as A's owner look up B's owner by Name#tag (`GET /api/v1/referrals/agencies`) | B's agency is listed. |
| Z2 | As A, send a lead with a note without confirming consent, then with it | Refused first; then A's lead shows Closed, "Sent to <B>". |
| Z3 | As B's owner, decline it with a reason | A's lead reopens with the reason as a note. |
| Z4 | Send again; as B, accept into a client | B has a new lead with the note; no calls, texts or A's notes came with it. |
| Z5 | Before sending, block texts to the number in A; after B accepts, try lifting that block in B | B's lead can't be texted, and B can't lift the block. |
| Z6 | Note a fee as A, agree as B, then win the deal in B | Both owners get a "Referral fee" task. A sees the close only after both turned on sharing. |

## Step 38: files on leads (after ClamAV runs, CLAMD_ADDR is set, and crm-core, billing and the gateway are redeployed)

| # | Do | Expect |
|---|---|---|
| F1 | As a caller holding a lead, upload a PDF | It shows "clean" within seconds and opens. |
| F2 | Rename a .exe to .pdf and upload it; upload a 30 MB PDF | Both refused. |
| F3 | Upload a .docx with the EICAR test text (from eicar.org) as one of the files inside it | Download says the scan found something harmful, and nothing opens. |
| F4 | As the caller, try to share the PDF with clients; as the team's lead, share it | The caller is refused; the team lead can. The client sees it and opening it is listed in its activity with their name. |
| F5 | As the owner, make a link for "Title Co" for 1 day; open it in a private window; withdraw it; open again | It opens and the opening shows with the network; after withdrawing it says the link was withdrawn. |
| F6 | Give a throwaway agency a membership with "File storage on leads (MB)" of 1, then upload a 2 MB file | Refused: storage full. |

## Step 39: carrier registration and texting standing (dialer in simulate mode first, then live)

| # | Do | Expect |
|---|---|---|
| C1 | As a throwaway agency's owner, try a call and a text | The call is placed; the text is refused: "Texting opens once the carriers approve…". |
| C2 | Settings → Carrier registration: submit as an individual, enter the code (in simulate mode 123456), then register a company | In simulate mode each is approved within a minute; texting opens, and keeps working while the company is checked. Live, expect days. |
| C3 | Simulate mode: submit with a display name containing "Refused" | The state is brand_failed with the reason; correct it and submit again. |
| C4 | With crm-core `CARRIER_CHECK=on`, start an import in an agency not yet verified | Refused with the carrier message; allowed once verified. |
| C5 | As the platform owner with your second step, `GET /api/v1/platform/carrier` | Every agency's state and rates; support staff are refused. |
| C6 | (Simulate) have many leads reply STOP to an agency's texts | Its owner gets a "Texting warning" task; staff see it; days later limited, then suspended; the owner appeals; staff clear it and texting reopens. |

## Step 40: help and feedback (after auth, authz, notifications and the website are redeployed)

| # | Do | Expect |
|---|---|---|
| H1 | Open /help and search "texting" | Only the articles about texting show. |
| H2 | As a throwaway agency's owner, Dashboard → Support: write to support | It is listed as "Waiting for us". |
| H3 | As staff, Dashboard → Support and feedback: open it and reply | The owner gets an email and sees the reply; a caller of that agency gets "ask your owner" if they try. |
| H4 | As staff, publish a What's new note for callers, and one for the switch teams_v2 | A caller sees the first once on their dashboard; after the owner switches on "New team rules" under Settings → Early features, the second shows too. |
| H5 | Press "Send feedback" on a dashboard page and send a note | Staff see it with the page's path and version, no ids. |

## Step 41: backups and recovery (docs/operations/backups-and-recovery.md)

| # | Do | Expect |
|---|---|---|
| B1 | In Coolify, add an S3 storage outside the server and a daily backup of every PostgreSQL, keeping 30 | The next morning each database has a file in the bucket. |
| B2 | Download the newest CRM backup and run `node tools/restore-test.mjs --dump <file> --scratch <throwaway db> --expect crm.leads --log restore-tests.jsonl` | PASS with the tables and rows; repeat monthly for every database. |
| B3 | With a throwaway agency: restore yesterday's CRM backup into a copy, set `RESTORE_COPY_URL`, ask, confirm as its owner, run | Only that agency's leads go back to yesterday; another agency's are untouched; blocks made today stay; its devices reload. |

## Step 42: monitoring and alerts (after the monitoring resource, auth, the gateway and both web apps are redeployed, with S7 done)

| # | Do | Expect |
|---|---|---|
| M1 | Open Grafana → Alerting → Alert rules | 15 rules in "Caller Whale alerts", none in error. If any shows an error, tell me its message. |
| M2 | Stop the dialer in Coolify for 3 minutes, then start it | The on-call phone gets "dialer-sms is not answering", then "Fixed"; the other phone gets nothing unless the first push failed. |
| M3 | Stop the messaging service for 6 minutes at night, then in the day | At night nothing arrives until 07:00; in the day both phones get it. |
| M4 | On the website, open the browser console and run `setTimeout(() => { throw new TypeError("test") })` | In Grafana Explore, `{container=~".+"} |= "client_error"` shows the line with the page and kind, without "test". |
| M5 | Contact points → urgent-on-call → Test | The on-call phone gets a test push. |

## Step 43: security upkeep (docs/operations/security-upkeep.md)

| # | Do | Expect |
|---|---|---|
| X1 | GitHub → Security → Dependabot alerts after this push | Only picomatch (withdrawn: dismiss it as "inaccurate") and the two glib alerts are left. |
| X2 | On the first Monday of next month, do the monthly update review in security-upkeep.md | The monthly pull requests are merged or noted, and the table has the date. |
| X3 | Book an outside security tester for sign-in, agency separation, chats and the gateway before the first real agency | Their report is kept with security-upkeep.md and what they find is fixed first. |

## Step 44: a lead's data request (after crm-core and the dialer are redeployed)

| # | Do | Expect |
|---|---|---|
| D1 | In a throwaway agency, make a lead with a note and a file; as the owner `POST /api/v1/data-requests` with kind access and its number | It finds the lead and counts the note and file; the export holds them and no other lead. |
| D2 | Enter a delete request for that number, then `POST …/{id}/delete {confirm: true}` with your second step | The lead, note and file are gone; the number is blocked "deleted on request"; the request shows no name. |
| D3 | Import or add a lead with that number again | It comes in as do-not-call with "This person asked for their information to be deleted". |
| D4 | Within 10 minutes (the dialer's check) | The request shows when the dialer removed its calls and texts. |

## Step 45: shared learning by agreement (after crm-core and billing are redeployed; SHARED_LEARNING stays off until W-9)

| # | Do | Expect |
|---|---|---|
| L1 | As a throwaway agency's owner, `GET /api/v1/learning/agreement`, then sign it with your notice's address and your second step | It says why nothing is used yet ("waits for the lawyer"); billing shows a 20% AI discount for the agency. |
| L2 | As staff, `GET /api/v1/platform/learning` and mark the notice checked | The agency is listed with its notice address. |
| L3 | With `SHARED_LEARNING=on` on a test setup, make some calls and wait a day | `shared_learning_runs` has a passed run; `shared_patterns` holds only counts by hour and attempt. |
| L4 | Withdraw as the owner | The discount ends and no new counts are added; the earlier ones stay. |

## Step 46: protection and CI

| # | Do | Expect |
|---|---|---|
| PR1 | Look at `X:/callerwhale-local-backup/2026-11-19/` | Your env files, `.env.local`, `.vercel` and the dev accounts file are there. Keep this folder off the repository; copy it to your password manager or an encrypted drive if you like. |
| PR2 | GitHub: Settings → Rules → Rulesets | "Protect main" is active on the default branch: pull request required, **CI summary** required, no bypass list. |
| PR3 | Try `git push origin main` from a commit made on `main` | GitHub refuses it ("protected"); the change goes through a pull request. |
| PR4 | Open one of the waiting Dependabot pull requests | CI runs on it and ends in **CI summary**; merge it only when that is green. |

## Step 47: images built in CI (after the first run of the Images workflow on main)

| # | Do | Expect |
|---|---|---|
| IM1 | GitHub: your profile, Packages (2026-11-19: all 22 are public, so every image job of the first run on `main` failed at its last step; the images were pushed) | One `cw-…` package per image (22), each **Private**. If any is public, open it, Package settings, Change visibility, Private (GitHub has no command for this); the workflow warns about a public image, and fails only once the repository variable `IMAGES_MUST_BE_PRIVATE` is `true` (set it after CD5 and making them private). |
| IM2 | Compare the repository's Actions variables `CALLERWHALE_AUTH_URL` and `CALLERWHALE_API_URL` with the website's and CRM web app's build variables in Coolify | The same addresses: they are built into the website and CRM web app images. |
| IM3 | GitHub: Settings, Billing, Packages storage, a week after the first runs | Within the plan's private storage (500 MB on the free plan). If not, lower `min-versions-to-keep` in `images.yml` or decide on a paid plan. |
| IM4 | Actions, Images, the latest run's summary | Each built image's digest; images that did not change say "nothing to build". |
| IM5 | Delete the folder `X:	mp-exp` | It held only exported copies of three branches from a test of the export; nothing else uses it. |

## Step 48: Coolify runs the images (part 1: grafana-proxy and alert-relay)

The settings below are yours: they need the repository's owner account (the account `gh` and Chrome use here can only write) or a
secret.

| # | Do | Expect |
|---|---|---|
| CD1 | GitHub (as the owner): Settings, Environments, New environment `production`. Required reviewers: you (and the cofounder's account); Deployment branches: `main` only. | The environment exists; the Images workflow's "Deploy to Coolify" job waits for one of you to approve it. |
| CD2 | Coolify: Keys & Tokens, API tokens, New token. Permissions `write` and `deploy` only (clear `read`); access: only the Caller Whale Monitoring resource for now (add each resource as it moves). | Coolify shows the token once. |
| CD3 | GitHub: the `production` environment, Add secret `COOLIFY_TOKEN` (the token from CD2); repository Actions variables, `COOLIFY_URL` = `https://coolify.callerwhale.com`. | Both listed (the secret's value hidden). |
| CD4 | After S7 (Monitoring's `RELAY_TOKEN` and `PUSH_TARGETS` are empty, which fails every deploy) and the production branches are published, Redeploy Monitoring: Coolify, Caller Whale Monitoring, Deployment logs | The deploy pulls `cw-grafana-proxy` and `cw-alert-relay` by digest (no build for those two) and ends healthy. If it fails on the image, run `docker login ghcr.io` on the server (CD5) or check the two `CW_…_IMAGE` settings. |
| CD5 | When the images are made private (IM1): on the server, `docker login ghcr.io -u <your GitHub login>` with a GitHub token that has only `read:packages` (Coolify: Servers, the server, Registries, does the same). | Coolify can still pull; without it, every deploy of a moved resource fails at the pull. |
| CD6 | Open `https://gate.callerwhale.com/staff/monitoring` from the admin dashboard, and send a test alert from Grafana's contact point | Grafana opens through the proxy; the test push reaches the phone. |
| CD7 | The next time the Images workflow builds a new grafana-proxy or alert-relay: Actions, Images, the run | "Deploy to Coolify" waits for approval; after it, the two settings hold the new digests and Monitoring redeploys. |

---

## Messaging, texting and calling: three containers, built on what already exists

**Status:** Carrier order decided 2026-11-14 (Telnyx first; see "Carriers, in order"). Steps 1, 2 and 4 are built on the server and tested with a simulator of Telnyx; the rest is not started. Amends `service-architecture.md`, which has one `dialer-sms` service.

The rules, costs, risks and build detail behind this plan are in [messaging-sms-voice-detail.md](messaging-sms-voice-detail.md). Read its first section before building: cold texting and the cost of voicemail both change what is safe to sell.

### The short version

Three containers of our own, each a thin layer over something that already exists. We write the parts that are specific to Caller Whale (who may see which conversation, leads, consent, state calling rules) and buy or reuse the hard, generic parts (live delivery to thousands of sockets, carrier connections, telephony).

| Container | We reuse | We write |
| --- | --- | --- |
| **messaging** | **Centrifugo** (open source, Go, Apache 2.0) for live delivery, presence and missed-message recovery | The conversation tables and API: threads, members, messages, reactions, polls, read state, attachments |
| **sms** | A carrier's messaging API (recommended: **Telnyx**) for sending, receiving, number rental and carrier registration | The send queue, opt-out (STOP), quiet hours and state rules, delivery status, inbound webhooks |
| **voice** | The same carrier's **browser-calling SDK and call-control API** | Calling tokens, the auto-dial queue, call webhooks, recordings, call logs |

`messaging` owns every conversation, internal and external. That is what makes one unified system possible: an SMS thread is a conversation whose messages happen to travel through `sms`.

### What existed when this plan was written

Not how it is now: calls and texts are in `services/telnyx` (Go), team chat in `services/messaging`. Current state:
[dialer and SMS](../../../1-product/what-it-is/in-depth/dialer-and-sms.md), [team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md).

- `services/telnyx/`: a TypeScript scaffold (health check only) meant to hold calling and texting together.
- `services/notifications/`: sends email; the rules say it is the only service that talks to an SMS provider.
- `services/crm-core/` (Go): has a live-updates socket (in memory, one process) and a `message.draft` operation, but stores no conversations.
- The CRM's Inbox and Mail pages already model Team, Group, Partner and SMS threads, with replies, reactions, mentions, polls, archive and unread counts, on demo data.

### What was looked at, and why it was or was not chosen

#### Messaging

| Option | What it is | Verdict |
| --- | --- | --- |
| **Centrifugo + our own tables** | A ready-made real-time server. Our service publishes to it; browsers and the desktop app hold the socket to it. Scales over several copies through Redis (which we already run). | **Recommended.** The wheel worth not reinventing is live delivery; the conversation tables are small and must follow our workspace and visibility rules anyway. |
| Twilio Conversations | Hosted. One API for chat, SMS and group texting in the same thread: up to 1,000 participants, 50 of them by SMS or WhatsApp, group texts up to 10. First 200 active users a month free, then about $0.05 each, plus normal SMS charges. | **The fastest route to a unified inbox**, and the fallback if we want less to run. Not chosen first because it ties texting to Twilio's prices (about twice Telnyx's) and keeps every conversation on Twilio's servers. |
| Hosted chat APIs (Stream, Sendbird, TalkJS) | Chat as a service with ready-made screens. Priced per active user: roughly $240 to $430 a month at 10,000 users. | No. We already have the screens; they add a monthly cost per user and none of them handle SMS. |
| Tinode | Open source chat server in Go, one-to-one and groups. GPL 3.0. | Close second. It brings its own accounts and access model, which would have to be kept in step with ours, and it has no notion of an external SMS participant. |
| Matrix (Synapse, Tuwunel) | A full federated chat protocol. Synapse is AGPL since November 2023; Tuwunel (Rust) is Apache 2.0. SMS bridges exist but are beta or months old. | No. Far more protocol than an inbox inside one product needs, and a second identity system. |
| Mattermost, Rocket.Chat | Complete team-chat products. | No. They are applications with their own screens and accounts, not a backend for ours. |
| Chatwoot | Open source customer inbox (MIT core). Twilio SMS built in, private team notes inside a customer thread. | Not adopted (a whole Rails application with its own accounts), but **its model is the one to copy for mixed threads**: a team-only note is a message with its own type, in the same thread as the customer's messages. |

#### Texting and calling

| Option | Verdict |
| --- | --- |
| **Telnyx** | **Recommended carrier for both.** List prices found: about $0.004 per text against Twilio's $0.008, inbound texts free, and about $0.007 a minute for outbound US calls against Twilio's $0.014. Group texting to 8 recipients, browser calling and carrier registration are all offered. |
| Twilio | The safe default with the most documentation, and the one the older plans assume. Roughly double the cost per text and per minute. |
| Running our own telephony (Asterisk, FreeSWITCH, jambonz, VICIdial) | No. These are the real wheel. Self-hosted jambonz needs a paid licence key; VICIdial and the like are whole call-centre products. We would still need a carrier underneath, and would take on audio quality, uptime and number reputation ourselves. |

Why cost decides it: the Dialer is sold as **unlimited calling** with 1,500 texts at $99 a month. A caller who talks four hours a day uses about 5,300 minutes a month: roughly $37 at Telnyx's rate, $74 at Twilio's, before number rental.

Every price above comes from vendor or comparison pages read on 2026-11-14, several of them published by Telnyx itself. **Confirm on both official pricing pages before committing.**

### How the unified system works

A conversation has participants of two kinds: a **member** of the workspace, or an **external party** (a phone number, linked to a lead when one matches). Every message says how it travels.

| Kind of conversation | Participants | Where messages go |
| --- | --- | --- |
| Team chat, group | Members only | Stay in `messaging` |
| Text with a lead | One member-side inbox, one external number | `messaging` stores it; `sms` sends and receives |
| Mixed thread | Several members and one external number | Each message is either a **team note** (members only) or **sent to the customer** |
| External group | Members and up to 8 external numbers | Group texting through the carrier, charged at picture-message rates |

Rules that follow from this:

1. **A team note can never leave by SMS.** The composer shows which of the two is being written, in a different colour, and the service refuses to send a note outward whatever the client asks. This is the costly mistake in a mixed thread.
2. **The carrier never holds the history.** `sms` keeps only what it needs to send and to prove delivery; changing carrier does not lose a conversation.
3. **Email stays where it is** (the Mail page) for now. It can become another way a message travels later without changing the model.

### Carriers, in order (decided 2026-11-14)

The aim: the cheapest working route carries each call and text, and every other route is there to cover for it when it fails. Carriers are added one at a time, each only after the one before it works.

| Stage | What is added | Why then |
| --- | --- | --- |
| A | **Telnyx**, with everything built around it: texting, browser calling, auto dial, call log | The first carrier. Nothing else starts until this works end to end |
| B | **Twilio** as the backup | The first cover for a Telnyx failure. Dearer per text and per minute, so it only carries traffic when Telnyx cannot |
| C | **Our own telephony** (Asterisk or a similar open source server) in its own container | Needed before wholesale carriers can be used: they sell plain phone lines (SIP), not browser calling or call control, so something of ours has to connect the app's audio to them |
| D | **Our own answering-machine detection**, running on that server | Carriers charge per call for it (Telnyx lists $0.002 standard and $0.0065 premium; Twilio about $0.0075). On an auto dialer that is a charge on every call. Ours needs the call's audio, which is why it comes after stage C |
| E | **Wholesale carriers** (BulkVS first, then others) and **cheapest-first routing** | The cheapest minutes. With stage C in place, adding one is mostly configuration |

#### What this requires from the first day

These are built in stage A, so that stages B to E are additions and not rewrites:

1. **One carrier interface in `sms` and one in `voice`.** The rest of each service never names Telnyx. Telnyx is the first implementation; Twilio is the second.
2. **A route table, not a setting.** Each route has a carrier, what it can do (texts, calls, group texts, machine detection), its price and its health. Stage A has one row.
3. **Every call and text records which route carried it and what it cost**, so cheapest-first is measured, not assumed, and a customer's usage can be billed.
4. **Machine detection is its own step in a call**, behind its own interface: the carrier's in stage A, ours in stage D. The auto dialer asks "person or machine?" and does not care who answers.

#### How cover works, and its limits

- **Calls** fail over freely: if the cheapest route refuses or drops a call attempt, the next route places it. The caller ID must be a number the second carrier is allowed to present, so numbers used for calling are verified with each carrier.
- **Texts do not fail over freely.** A phone number sends texts through the one carrier it is registered with. Cover for texting means a second number, registered with the second carrier, held ready for the same workspace. That is a cost per workspace, so it is offered where texting matters, not by default.
- **Browser calling in stages A and B uses the carrier's own kit** (each has a different one). The app loads whichever matches the route; from stage C it talks to our own server and the carrier behind it no longer matters to the app.
- **Health:** a route is taken out after repeated failures and tried again after a pause, so a failing carrier is not asked on every call.

#5. **Decided 2026-11-14:** texting is conversations only. A lead can be texted when they made contact first, gave consent on a form, or agreed on a call. No bulk sending to lists.

### Not verified for this section

- BulkVS's prices, its texting API and what it supports: the search found nothing from BulkVS itself. Read its rate sheet before stage E.
- How well a detector of our own performs against the carriers' premium ones. Wrongly hanging up on a person costs more than the fee saved, so stage D is measured against the carrier's result on the same calls before it replaces it.
- Running our own telephony means we answer for audio quality, uptime and number reputation ("spam likely" labels). Stage C is the largest piece of work in this list.

### How the containers talk

```mermaid
flowchart LR
    App["CRM (web and desktop)"] -- "socket" --> C["Centrifugo"]
    App -- "HTTPS" --> GW["gateway"]
    C -- "live prompts" --> App
    GW --> M["messaging"]
    GW --> V["voice"]
    C -- "reads the outbox" --> M
    N["notifications"] -- "sms.send.requested" --> Bus[("Redis Streams")]
    M -- "sms.send.requested" --> Bus
    Bus --> S["sms"]
    S -- "sms.received, sms.status" --> Bus --> M
    V -- "call.completed" --> Bus --> CRM["crm-core"]
    S <--> Car["Carrier"]
    V <--> Car
    App -- "audio (WebRTC)" --> Car
```

- Language: **Go** for all three, like `crm-core`, `auth`, `authz` and `gateway`, so token checks, tests and container builds stay the same. (The older plan said TypeScript for `dialer-sms`.)
- Each owns its own database and login. None reads another's tables.
- `notifications` stops being the service that talks to the SMS provider: it asks `sms` to send, so one container owns the numbers, the registration and the opt-out list.
- Call audio goes straight from the app to the carrier. `voice` only issues the short-lived token and reacts to the carrier's events.
- Events to add to `contracts/events.md`: `sms.send.requested`, `sms.received`, `sms.status`. `call.completed` and `message.received` are already listed.

### Order of work

| Step | Work | Done when |
| --- | --- | --- |
| 0 | Open a carrier account and **start carrier registration** for texting. It takes days to weeks and blocks step 2, so it starts first. Test the microphone and browser calling inside the desktop app's window. | Registration submitted; a test call works from the desktop app |
| 1 | `messaging` with Centrifugo: team chats and groups, replacing the Inbox's demo data | Two people in a workspace chat live, with unread counts, replies, reactions and polls, and messages missed while offline arrive on reconnect |
| 2 | `sms`: one-to-one texting with a lead, opt-out, quiet hours, delivery status | A text to a lead and its reply appear in that lead's thread; STOP blocks further sends |
| 3 | Mixed threads: team notes beside customer messages | A note is visible to the team and provably never sent |
| 4 | `voice`: browser calling, then the auto-dial queue and call log | The Calls page places a real call and records its outcome through `crm-core` |
| 5 | External groups (group texting), only if customers ask | A thread with several external numbers works |

Calling is fourth because it has the most unknowns, but its two risks (the desktop window's microphone, registration lead time) are tested in step 0.

**Rollout status and what is left to do (DNS, gateway, switching the CRM on): [messaging-rollout-status.md](../../../4-history/old-docs/history/plans/messaging-rollout-status.md).**

### Built so far

- **2026-11-14, step 1, server side:** `services/messaging` (Go): direct chats and groups, replies, mentions, reactions, polls, edits, deletes, unread counts, row security, and the outbox that feeds Centrifugo. Its tests pass against a local PostgreSQL and run in the GitHub checks. Not yet run in a container or against a real Centrifugo, and the CRM's Inbox does not use it yet. See `services/messaging/README.md`. (2026-11-14: the service runs requests as its own restricted role when given a superuser database login, as Coolify's databases are, so row security applies without a hand-made login.)

- **2026-11-15, step 4 (server side) and step 2's sending rules, against a simulator:** `services/telnyx` (Go, replacing the TypeScript scaffold; one container for calls and texts, not two). Telnyx Call Control, Messaging and WebRTC tokens behind one `carrier` interface; signed webhooks folded into one record per call, whatever their order or repeats; each finished call logged in crm-core as `call.record` through a private door (`services/crm-core/dialer.go`). With `TELNYX_MODE=simulate` a built-in Telnyx simulator plays every scenario (answered, machine, voicemail drop, no answer, busy, disconnected, carrier failure, rejected, early hang-up, dropped, transfer, callback, inbound, texts, STOP). Not deployed and never run against real Telnyx; the CRM's Calls page does not use it yet. See its README.

### Decisions needed

1. ~~Carrier~~ **Decided:** Telnyx first, Twilio as backup, then our own telephony, our own machine detection, and wholesale carriers with cheapest-first routing.
2. **Build on Centrifugo, or take Twilio Conversations** and accept the price and the lock-in for a faster start.
3. **Who registers with the carriers:** each customer's business under our account (the usual model for a product like this), which means collecting their business details at sign-up for texting.
4. **Mixed threads** in the first release, or third as above.

### Not verified

- Prices and limits come from web pages, not from accounts of our own; no service was tried.
- Whether the desktop app's window (WebView2) allows the microphone and WebRTC calling. `service-architecture.md` lists this as an open risk.
- The exact carrier registration steps and fees for a product sending on behalf of many businesses.
- Tinode's and Centrifugo's licences were read from listings, not from their repositories.
- The legal rules for texting and calling by state are in `campaigns-law-by-state.md` and `state-operating-rules.xlsx`; this plan assumes `sms` and `voice` enforce them but does not restate them.

### Sources

- [Centrifugo](https://centrifugal.dev), [Centrifugo PRO](https://centrifugal.dev/pro)
- [Twilio Conversations pricing](https://www.twilio.com/en-us/messaging/pricing/conversations-api), [Twilio Conversations limits](https://static0.twilio.com/docs/conversations/conversations-limits)
- [Telnyx: Twilio and Telnyx SMS pricing](https://telnyx.com/resources/twilio-telnyx-sms-pricing), [Telnyx group messaging](https://developers.telnyx.com/docs/messaging/messages/group-messaging), [Telnyx group messaging support article](https://support.telnyx.com/en/articles/8255134-group-messaging-bulk-sending-mms)
- [Courier: Telnyx vs Twilio](https://www.courier.com/integrations/compare/telnyx-vs-twilio), [Fora Soft: Twilio alternatives for voice](https://www.forasoft.com/blog/article/twilio-alternatives-voice-ai), [DDIY: Twilio alternatives](https://ddiy.co/twilio-alternatives/)
- [Element: Synapse moves to AGPL](https://element.io/blog/element-to-adopt-agplv3/), [Tuwunel](https://github.com/matrix-construct/tuwunel), [Matrix SMS bridges](https://matrix.org/ecosystem/bridges/sms/)
- [Chatwoot](https://github.com/chatwoot/chatwoot), [eesel: Chatwoot in 2026](https://eesel.ai/blog/chatwoot)
- [Rework: Mattermost vs Rocket.Chat](https://resources.rework.com/tools/productivity/mattermost-vs-rocket-chat), [Open source chat platform evaluation](https://dev.to/amirtaherkhani/global-open-source-chat-platform-evaluation-469b)
- [jambonz self-hosting licence](https://docs.jambonz.org/self-hosting/licensing), [Dograh: open source predictive dialers](https://www.dograh.com/feeds/blog/predictive-dialer-software-open-source)
- [Telnyx Voice API pricing](https://telnyx.com/pricing/voice-api), [Twilio: answering machine detection](https://twilio.com/blog/answering-machine-detection-generally-available), [Bandwidth pricing](https://bandwidth.com/pricing)
- [TalkJS vs Sendbird](https://talkjs.com/compare/talkjs-vs-sendbird/), [Stream: Sendbird alternatives](https://getstream.io/blog/sendbird-alternatives/)

---

## Messaging, texting and calling: the detail

**Status:** Research and working detail for [messaging-sms-voice.md](messaging-sms-voice.md), which holds the decisions. Nothing here is built.

Everything in this document that is a price, a limit or a legal rule was read from the web on 2026-11-14, mostly from vendor pages, law-firm summaries and forums. No account was opened and nothing was tried. Each section says what is still to confirm. **This is not legal advice; the texting and calling rules need a TCPA lawyer before launch.**

### 1. The five findings that change the plan

1. **Cold texting is the largest risk in the whole product, and it is not a technical one.** Carrier registration (10DLC) was built to keep unsolicited texts off ordinary numbers. Texting property owners from a skip-traced list, with no prior contact, is treated as a rejection risk at registration and as exposure under the TCPA. Registration makes texts deliverable; it does not make a cold text lawful. As the company that holds the carrier account, a few customers doing this can get **every** customer's texting suspended. Section 3 says how the product should be shaped around that.
2. **Voicemail, not conversation, is where calling money goes.** On a cold list roughly one dial in eight reaches a person. A much larger share is answered by voicemail, and every one of those is a billed call. Whether the carrier bills in whole minutes or six-second steps moves the monthly cost of one caller by about $20 to $55. This is the first question to put to Telnyx.
3. **Paid machine detection can cost more than the minutes.** At Telnyx's listed $0.0065 a call for the premium detector, a three-line dialer making 25,000 calls a month pays up to $162 for detection against $40 to $95 for the calls. This confirms the decision to build our own (stage D), and it means **single-line dialing should not use detection at all**: the caller hears the voicemail and moves on.
4. **"Unlimited calling" at $99 is thin on Telnyx and loses money on Twilio.** Worked through in section 6: about $55 to $73 of direct cost per single-line caller on Telnyx, $85 to $120 on Twilio. Competitors either charge more ($119 to $299 a seat) or cap minutes. The plan needs a fair-use line and the cheaper routes of stages C to E to be comfortable.
5. **A multi-line dialer has a legal speed limit.** A person who answers must be connected to a caller within two seconds, and no more than 3% of answered calls may be dropped, measured per campaign. The dialer's pacing has to be built around that number, not around how many lines the carrier allows.

### 2. Messaging (internal chats and groups)

#### What is reused

**Centrifugo** (Go, Apache 2.0) holds the sockets. Its own tutorial builds a messenger this way and names the failure to avoid: if the service saves a message and then tells Centrifugo in a separate step, a crash between the two loses the live update. The proven fix is the **outbox**: the message and a "to deliver" row are written in one database transaction, and Centrifugo reads that table itself (PostgreSQL consumer). Centrifugo 6.8 adds a newer way to publish inside the same transaction, but its makers say the details may still change, so the outbox is the choice for now.

#### Design rules, each from an established practice

| Rule | Why |
| --- | --- |
| Every message gets a number that only goes up within its conversation | The app can tell it missed something (a gap) and ask for exactly that range. Order never depends on clocks |
| The app makes the message's id before sending, and the service treats a repeat of that id as the same message | A retry after a lost connection never posts twice. Centrifugo's publish accepts the same key and ignores repeats for five minutes |
| Unread is one number per member per conversation: the last message number they have seen | No row per message per person. Unread count is a subtraction. This is how large chat products keep unread cheap |
| One private channel per person, not one per conversation | A person in 200 conversations holds one subscription. Who may receive what is decided when the service publishes, in one place |
| The live socket carries only "something changed, here it is"; the truth is always the database | A missed live message is repaired by asking for everything after the last number seen |
| Row-level security per workspace, as `crm-core` does | A bug in a query cannot show one workspace's chat to another |
| Attachments go to file storage with short-lived links, never through the socket | Size limits, virus scanning and access checks happen in one place |

#### Tables (first version)

`conversations` (kind: direct, group, lead; workspace; title; last message number), `members` (conversation, person or external number, role, last number read, muted, archived), `messages` (conversation, number, sender, kind: text, note, system; how it travelled: internal or sms; body; reply-to; edited; deleted), `reactions`, `polls` and `poll_votes`, `attachments`, `outbox`.

#### What the Inbox already expects, and where it comes from

Replies, six reactions, mentions, polls, archive, mark unread, group names and membership, search: all are columns or small tables above. Typing and "online" come from Centrifugo's presence and are never stored. Notifications when the app is closed go through the existing `notifications` service.

#### Still to confirm

- That Centrifugo can check the tokens the `auth` service already signs (EdDSA) from its public keys. If not, `messaging` issues a short-lived Centrifugo token at connect time.
- Whether the web CRM's offline vault should keep chat history, and how much.
- Whether `crm-core`'s own live-updates socket should move to Centrifugo later. Not needed for this work.

### 3. Texting

#### The rules that shape the product

| Rule | What it means for us | Confidence |
| --- | --- | --- |
| Every business texting from ordinary US numbers must register a **brand** and a **campaign** | Each customer workspace registers its own business, under our account. Texting is switched on per workspace only after approval | High |
| Registration needs a description of **how people agreed** to be texted, and sample messages that match | A workspace with no consent story will be rejected. A rejected campaign pays the fee again; some rejections are permanent | Medium (vendor guides) |
| Real estate is on vendors' lists of closely checked categories; cold outreach to bought or scraped lists is the usual reason for trouble | See "The cold-texting decision" below | Medium |
| T-Mobile limits texts **per brand per day** by a trust score; sole proprietors get one campaign, one number and a low daily limit (a figure of 1,000 a day is quoted) | The send queue enforces a daily limit per workspace and shows it. Solo customers without a registered company are limited by the carriers, not by us | Medium; the exact table is in Telnyx's rate-limit page |
| STOP must be honoured; marketing texts only between 8 a.m. and 9 p.m. in the **recipient's** time; several states are stricter | `sms` refuses a send outside the window worked out from the recipient's area code and address, and keeps its own opt-out list as well as the carrier's | High for the federal rule; state rules are in `campaigns-law-by-state.md` |
| The FCC's "revoke all" rule was delayed to 31 January 2027 and then replaced by a narrower final rule published 26 October 2026 | An opt-out by any reasonable wording ("stop", "leave me alone") must be caught, not only the word STOP. Confirm the final text with counsel | Medium; sources differ on the effective date |
| States have their own laws with their own damages (Florida, Oklahoma, Texas among at least 15) | Rules are data per state, not code, as the state workbook already assumes | Medium |

#### The cold-texting decision

The customers are investors who skip trace owners and then contact them. Calling a cold list is lawful within the Do Not Call and dialer rules. Texting it is where the carriers and the law both push back. Three shapes the product could take:

| Shape | What customers can do | Risk to the platform |
| --- | --- | --- |
| **A. Conversations only (decided 2026-11-14)** | Text a lead who texted or called first, who gave their number on a form with consent, or who agreed on a call (the caller records the agreement, and the first text refers to the call) | Low. This is what a campaign description can honestly say |
| B. Consent-gated campaigns | As A, plus bulk sends to leads whose consent is recorded, with the source of consent kept per lead | Medium. Needs the consent record to be real and auditable |
| C. Open sending to any list | What the cold-texting tools sell, at $0.02 to $0.03 a text | High. Campaign rejections, carrier filtering, account suspension for everyone, and per-text damages claims against customers |

**Decided 2026-11-14: shape A, conversations only.** `sms` sends to a lead only when one of these is on record: the lead texted or called first, the lead gave the number on a form with consent, or a caller recorded the lead's agreement on a call. There is no bulk send. Shape B can be added later on the same consent record; shape C is not planned.

These protect the account as well: one brand per workspace so a suspension stays with its owner; a slow daily ramp for a new workspace; automatic pause when opt-outs or carrier error codes pass a threshold; no public link shorteners; the business name and opt-out wording in the first message of a thread.

#### What `sms` does

- Takes `sms.send.requested`, checks consent, opt-out, quiet hours, the workspace's daily limit and its registration, then queues.
- Sends at the rate the carrier allows for that campaign; retries on carrier failure with the same id so nothing is sent twice.
- Counts **segments**, not messages: 160 plain characters is one segment, but one emoji or accented letter drops the limit to 70. The composer shows the count because every segment is charged, and the workspace's allowance is in segments.
- Receives carrier webhooks, checks their signature, stores the raw event, and publishes `sms.received` and `sms.status`.
- Keeps numbers, brands, campaigns, the opt-out list and a cost record per segment.

#### Fees found (all passed through by the carrier)

| Item | Amount |
| --- | --- |
| Brand registration | about $4 to $4.50 once; optional vetting about $41.50 more, which can raise daily limits |
| Campaign review | $15 per submission, paid again after a rejection |
| Campaign, monthly | $1.50 to $10 depending on type; $2 for a sole proprietor |
| Carrier surcharge per text segment sent | AT&T $0.0035, T-Mobile $0.0045, Verizon $0.0045 to $0.0050; picture messages $0.007 to $0.010. All three rose during 2026 |
| Telnyx's own charge | about $0.004 per segment sent; received texts free (T-Mobile still charges its surcharge on received texts) |
| Approval time | brand 1 to 7 working days; campaign 3 working days to 4 weeks |

### 4. Calling

#### The rules that shape the dialer

| Rule | What it means for us | Confidence |
| --- | --- | --- |
| An answered call is "abandoned" if no caller is connected within **2 seconds** of the greeting; at most **3%** of answered calls per campaign may be abandoned (measured over 30 days by the later rule) | Multi-line pacing is driven by the measured abandon rate and slows itself down as it nears 3%. The rate is shown to the workspace owner and kept as a record | High for the rule; confirm the measuring period in 16 CFR 310.4(b)(4) |
| The phone must ring at least 15 seconds or 4 rings before giving up | Minimum ring time is fixed in the dialer | High |
| When no caller is free, a recorded message with the business's name and number must play | Each workspace records one before multi-line dialing is allowed | High |
| The National Do Not Call Registry must be checked. Access costs $85 per area code a year (first five free; $23,425 for all), from October 2026 | The registry is licensed to the **seller**, so each customer needs its own account number. Our part is the scrub and the proof it ran. The state rules workbook covers state lists | High for fees; who must subscribe needs counsel |
| Recording needs everyone's consent in roughly 10 to 13 states (California, Florida, Illinois, Maryland, Massachusetts, Montana, Nevada, New Hampshire, Pennsylvania, Washington on every list; Connecticut, Delaware, Michigan, Oregon on some) | Recording is off unless the workspace turns it on. When either party is in one of those states, an announcement plays or recording is skipped | Medium; lists differ |
| Calling hours: 8 a.m. to 9 p.m. recipient's time federally; states vary | Same engine as texting hours | High |

#### Getting calls answered: caller ID reputation

Calls marked "Spam Likely" are the dialer's commercial problem, and the fixes are known:

1. **Full attestation** (the carrier vouches that we may use the number). It needs numbers held at the carrier placing the call. This is a second reason failover between carriers needs care: a Telnyx number sent out through another carrier arrives with weaker attestation.
2. **Register every number** at the Free Caller Registry, which informs the three companies that label calls for the networks, and set the caller name.
3. **Spread calls over a pool of numbers** and limit calls per number per day. No source gave a reliable limit; start low (about 50 a day per number), measure answer rate per number, and adjust. *Amended by the calls standard (D395, D396):* the spread comes from giving the agency's numbers to people or teams and calling a new lead from the closest one; a lead already called is always called from the number it knows, never rotated ([how a caller calls](calls-and-texts/01-how-a-caller-calls.md#4-which-number-a-call-goes-out-from-d395-d396)).
4. **Watch each number's answer rate.** A sudden fall is the sign it has been labelled. Rest it or retire it; sources agree that retiring is usually quicker than appealing.
5. **Local numbers must be real.** Showing a local number is fine when we hold it and it rings back to the business. Showing numbers we do not hold is spoofing.

A new factor in 2026: iPhones now screen unknown callers by asking who is calling. Telnyx's premium detector was extended in May 2026 to recognise that screen. Ours will have to as well.

#### How a call is placed

- **Click to call and single-line power dialing:** the app calls out directly through the carrier's browser kit with a short-lived token from `voice`. The caller hears the ring and the answer. No machine detection. *Not what was built or decided:* the server places every call and joins the caller's browser phone when a person answers, and the auto dial queue is kept on the server (D407, [dialing style](calls-and-texts/02-dialing-style.md#4-starting-stopping-and-a-lost-connection-d407)).
- **Multi-line** (decided as a switch, D404 and D405, [dialing style](calls-and-texts/02-dialing-style.md)): `voice` asks the carrier to place several calls with machine detection; the caller waits on an open line; the first call answered by a person is joined to the caller. The join must happen inside the two-second limit. **This pattern was not found as a ready example for Telnyx and must be prototyped and timed before it is promised.**
- Either way the carrier's events (ringing, answered, machine, ended, recording ready) arrive as signed webhooks; `voice` stores them raw, and publishes `call.completed` for `crm-core` to record against the lead.

#### Machine detection

| Option | Cost | Notes |
| --- | --- | --- |
| None (single line) | $0 | The caller is the detector |
| Telnyx standard | $0.002 a call (an older Telnyx note says free; the price page says $0.002) | Result in about 4 seconds is typical for carrier detectors |
| Telnyx premium | $0.0065 a call | Recognises iPhone call screening |
| Twilio | about $0.0075 a call | Claims near 100% in the US in its slower mode |
| Our own (stage D) | Server time only | Published results for learned detectors: 94% to 96% accuracy; one vendor reports 0.3% of people wrongly taken for machines over 77,000 calls. Asterisk's built-in detector gives person, machine or not sure, with no published accuracy |

No detector is right every time, and tuning one error down pushes the other up. A person taken for a machine is a hung-up call that counts toward the 3% limit. So ours replaces the carrier's only after it has been run silently beside it on the same real calls and matched or beaten it.

#### The desktop app's microphone

- Windows (WebView2): works with a permission handler; the library under Tauri has merged one, and the matching Tauri change was still open when read.
- macOS (WKWebView): a history of prompts not appearing, appearing twice, and audio problems on particular macOS versions; a refusal can only be undone in System Settings.
- **Test both in step 0.** If macOS is unreliable, the fallback is to open the dialer in the person's ordinary browser, which the web CRM already supports.

### 5. Carriers, routing and our own telephony

- **Telnyx first, one row in the route table.** Questions to put to Telnyx before building: billing increment for outbound calls; whether detection is charged on unanswered calls; calls-per-second and concurrent-call limits on a new account; how sub-accounts for many customer brands work; whether the browser kit and server call control can share one call.
- **Twilio second.** Its browser kit and its webhooks differ, so the carrier interface is proven only when both sit behind it. Texting on Twilio needs its own registration of the same brands, so it is prepared for workspaces that need cover, not for all.
- **Our own telephony (stage C).** The usual proven layout is a signalling router (Kamailio or OpenSIPS) in front for routing and failover, and media servers (FreeSWITCH or Asterisk) behind for audio. FreeSWITCH is the one more often chosen for browser calling and high call counts; Asterisk is simpler and its detector is built in. Capacity claims found (500 to 3,000 calls per processor core) had no method behind them: load-test our own. The main processing cost is converting between the browser's audio format and the phone network's.
- **Wholesale carriers (stage E).** BulkVS's only figures found were years old ($0.004 a minute for calls; a messaging line at $0.004). Get a current rate sheet. Check before relying on any wholesale route: attestation level given to our calls, whether dialer traffic (many short calls) is allowed or surcharged, and billing increment.
- **Cheapest-first routing** needs, per route: price, measured answer rate, measured failures, and whether it may carry dialer traffic. The cheapest route by price list is not the cheapest if fewer calls are answered through it, so routes are compared on **cost per conversation**, not cost per minute.

### 6. What one caller costs

#### Assumptions (change these and the answer changes)

| Assumption | Value | Source |
| --- | --- | --- |
| Dialing time | 6 hours a day, 21 days: 126 hours a month | Ours |
| Dials per hour | 85 single-line; multi-line limited by the caller to about 25,000 dials a month | One vendor's figure; ours |
| Reaches a person | 13% of dials | One wholesaler's forum post (300,000 dials, 40,000 connects) |
| Answered by voicemail | 35% of dials | **Our guess; measure it** |
| Average conversation | 1.5 minutes | **Our guess; measure it** |
| Call price | $0.007 a minute on Telnyx (another source says $0.009); $0.014 on Twilio; $0.004 wholesale | Web, unconfirmed |
| Text price | $0.004 plus about $0.004 carrier surcharge on Telnyx; $0.0083 plus $0.004 on Twilio | Web |
| Numbers | $1.10 a month each with texting; 5 for single-line, 15 for multi-line | Telnyx page; ours |

#### Single-line caller, 10,710 dials a month

| Cost | Telnyx | Twilio |
| --- | --- | --- |
| Conversations: 1,392 calls, 2,088 minutes | $15 | $29 |
| Voicemail pick-ups: 3,749 calls, billed 1,250 minutes (six-second steps) to 3,749 minutes (whole minutes) | $9 to $26 | $18 to $52 |
| Recording, if on | $4 | more |
| Numbers | $6 | $6 or more |
| 1,500 texts | $12 | $18 |
| Campaign fee | $10 | $10 |
| **Total** | **about $55 to $73** | **about $85 to $120** |
| Against the $99 price | $26 to $44 left before servers, payment fees and support | Nothing left |

#### Multi-line caller, about 25,000 dials a month

| Cost | Telnyx, carrier detection | Own telephony, own detection, wholesale minutes |
| --- | --- | --- |
| Conversations: 3,250 calls, 4,875 minutes | $34 | $20 |
| Voicemail pick-ups: 8,750 calls, billed 875 to 8,750 minutes | $6 to $61 | $4 to $35 |
| Machine detection | $24 to $50 standard; $78 to $162 premium | servers only |
| Recording, numbers, texts, campaign | about $48 | about $48 |
| **Total** | **about $112 to $305** | **about $72 to $103, plus servers** |

#### What the numbers say

1. Ask Telnyx the billing increment first. It is the widest range in both tables.
2. Hang up on voicemail fast. Every second after a machine answers is paid for.
3. Single-line never needs paid detection.
4. Multi-line on carrier detection only works at the Power price; stages C to E are what make it comfortable.
5. Texts are profitable as sold: 1,000 extra for $15 cost about $8.
6. Write a fair-use line for "unlimited" before launch (competitors cap or charge more: BatchDialer $119 to $189, Mojo from $139, ReadyMode $199 to $299, REsimpli 5,000 minutes or texts shared by five people for $499).

### 7. Reliability, security and testing

| Area | Practice |
| --- | --- |
| Webhooks | Check the carrier's signature, reject old timestamps, store the raw event first, process after. Every handler safe to run twice |
| Money | A cost row for every call and segment, with the route. A workspace has a daily spend limit that stops sends and dials, so a mistake or stolen account cannot run up a bill |
| Fraud | Calls and texts to non-US and premium destinations are off unless switched on; this is the classic way telephony accounts are drained |
| Privacy | Recordings and message bodies are personal data: encrypted at rest, kept for a stated period, visible by role, deletable with the lead |
| Health | Per route: calls answered, call length, time to first ring, text delivery rate, opt-out rate, carrier error codes. A route is rested after repeated failures and retried after a pause |
| Tests | A pretend carrier behind the same interface, so the whole flow runs in the existing GitHub checks without a real account. Carrier test credentials for one end-to-end check before each release. A load test of the multi-line join against the two-second limit |
| Audit | Proof kept for each send and dial: consent source, Do Not Call check, time window check, who pressed the button |

### 8. Order of work, with what ends each step

| Step | Work | Ends when |
| --- | --- | --- |
| 0 | Telnyx account; the questions in section 5; register Caller Whale's own brand and a test campaign; microphone and browser-call test in the desktop app on Windows and macOS; a lawyer's view on the cold-texting decision and on who holds the Do Not Call subscription | Answers written into this document; a test call and a test text work |
| 1 | `messaging` with Centrifugo: direct and group chats replacing the Inbox demo data | Two people chat live; a message sent twice appears once; messages missed offline arrive in order |
| 2 | `sms` on Telnyx, shape A: workspace registration flow, one-to-one texting, opt-out, hours, limits, cost record | A lead's reply lands in the thread; STOP and a plain-words opt-out both block sending; a send outside hours is refused with the reason |
| 3 | Team notes in customer threads | A note can be shown never to have been sent |
| 4 | `voice` on Telnyx: click to call, single-line power dialing, call log, recording with state rules, number pool and registration | The Calls page places real calls and `crm-core` records outcomes; each number's answer rate is visible |
| 5 | Multi-line dialing with carrier detection, pacing held under 3% | A week of real dialing with the abandon rate recorded under the limit |
| 6 | Twilio behind the same interfaces; failover for calls | Telnyx switched off in a test and calls still go out |
| 7 | Own telephony container | The same calls placed through our server with equal or better answer rate and audio |
| 8 | Own machine detection, run silently beside the carrier's, then switched on | It matches or beats the carrier's on the same calls |
| 9 | Wholesale carriers and cheapest-first routing by cost per conversation | A cheaper route carries traffic and falls back cleanly |

### 9. Risks

| Risk | How likely | How bad | What limits it |
| --- | --- | --- | --- |
| Customers cold-text and the carrier account is suspended | High if shape C | All texting stops for everyone | Shape A, one brand per workspace, ramp, automatic pause |
| A customer is sued over texts or calls sent through us | Medium | Reputation; possibly our own exposure | Checks that cannot be switched off, the audit record, clear terms, counsel |
| Unlimited calling costs more than it earns | Medium | Margin | Fair-use line, fast voicemail hang-up, stages C to E, spend limits |
| Numbers get labelled as spam | High over time | Fewer answers, unhappy customers | Registration, pool, per-number limits, answer-rate watch |
| Multi-line cannot join within two seconds | Unknown | Feature cannot ship as designed | Prototype in step 0 or 4 before it is sold |
| Desktop microphone unreliable on macOS | Medium | Calling from the desktop app | Open the dialer in the browser |
| Registration delays | High | A new customer cannot text for days or weeks | Start registration at sign-up; show its status; calling works meanwhile |
| Own telephony is more work than expected | High | Stages C to E slip | It is last; stages A and B stand without it |
| Carrier prices rise again (all three surcharges did in 2026) | High | Text margin | Cost record per segment; allowance set in segments; prices reviewable |

### 10. To confirm with primary sources or people

1. Telnyx: the questions in section 5, and current prices from its own pricing pages.
2. The Campaign Registry and CTIA rules on what a real estate investor's campaign may say and send.
3. A TCPA lawyer: the cold-texting shapes, who subscribes to the Do Not Call Registry, the abandon-rate measuring period, the final consent-revocation rule, recording announcements.
4. Our own numbers: voicemail share, conversation length, answer rate per list type. The first weeks of step 4 should record these so section 6 can be redone with real figures.
5. BulkVS: a current rate sheet and its terms for dialer traffic.

### Sources

**Texting and registration**
- [Telnyx: 10DLC rate limits](https://developers.telnyx.com/docs/messaging/10dlc/10dlc-rate-limits), [Telnyx: sole proprietor guide](https://support.telnyx.com/en/articles/13545282-guide-to-sole-proprietor-10dlc-brand-and-campaign-registration), [Telnyx: campaign registration best practices](https://support.telnyx.com/en/articles/6325731-10dlc-campaign-registration-best-practices), [Telnyx: appeal rejected campaigns](https://telnyx.com/release-notes/appeal-rejected-10dlc-campaigns-api-portal.md)
- [Skipcall: 10DLC and cold texting](https://skipcall.io/en/blog/a2p-10dlc-cold-texting), [BiggerPockets: SMS campaign thread](https://www.biggerpockets.com/posts/7266423), [REsimpli: 10DLC requirements](https://resimpli.com/10dlc/), [Twilio error 30959](https://www.twilio.com/docs/api/errors/30959)
- [Bandwidth: AT&T surcharge changes, April 2026](https://www.bandwidth.com/support/en/articles/13566708-changes-to-at-t-surcharge-rates-on-april-1-2026), [Twilio: T-Mobile fee changes, January 2026](https://support.twilio.com/hc/en-us/articles/44609260499995-T-Mobile-Messaging-Carrier-Fee-Changes-January-2026), [Sinch: US charges and surcharges](https://support.app.sinch.com/hc/en-us/articles/11744630072335-USA-Canada-Charges-surcharges), [Voice Elements: regulatory fees](https://www.voiceelements.com/docs/programmable-sms/messaging-regulatory-fees/), [CallSphere: 10DLC walkthrough 2026](https://callsphere.ai/blog/vw5d-a2p-10dlc-registration-walkthrough-2026)
- [b2bsalestools: Smarter Contact vs Launch Control](https://b2bsalestools-com.pages.dev/compare/smarter-contact-vs-launch-control/)

**Law**
- [Burr: revoke-all rule delayed to 31 January 2027](https://www.burr.com/telephone-consumer-protection-act/the-fcc-delays-effective-date-of-tcpa-revoke-all-rule-until-january-31-2027), [Troutman: FCC revises revocation rules](https://www.troutman.com/insights/fcc-revises-tcpa-revocation-of-consent-rules-that-were-set-to-go-into-effect-in-january/), [Nixon Peabody: quiet hours decision](https://www.nixonpeabody.com/insights/alerts/2026/05/13/a-loud-decision-on-tcpa-quiet-hours), [JD Supra: TCPA and state laws](https://www.jdsupra.com/legalnews/telephone-consumer-protection-act-tcpa-6652966/), [Byte Back: state updates](https://www.bytebacklaw.com/2026/07/looking-back-on-the-last-year-of-state-level-tcpa-updates/)
- [FTC: abandoned-call safe harbour (Federal Register)](https://www.govinfo.gov/content/pkg/FR-2004-11-17/pdf/04-25470.pdf), [Olshan: call abandonment amendments](https://www.olshanlaw.com/Advertising-Law-Blog/FTC-Telemarketing-Sales-Call-Abandonment), [FTC: 2027 Do Not Call Registry fees](https://www.ftc.gov/news-events/news/press-releases/2026/08/ftc-announces-2027-telemarketer-fees-access-national-do-not-call-registry)
- [Layer3 Labs: two-party consent states](https://www.layer3labs.io/guides/two-party-consent-states), [Ringio: two-party consent states](https://help.ringio.com/en/articles/6314449-two-party-consent-states-call-recording)

**Calling**
- [Telnyx: Voice API pricing](https://telnyx.com/pricing/voice-api), [Telnyx: numbers pricing](https://telnyx.com/pricing/numbers), [Telnyx: answering machine detection](https://developers.telnyx.com/docs/voice/programmable-voice/answering-machine-detection), [Telnyx: premium detection and iPhone call screening](https://telnyx.com/release-notes/premium-amd-ios-call-screening.md), [Superdupr: Telnyx pricing 2026](https://superdupr.com/blog/telnyx-pricing)
- [Twilio: detection best practices](https://www.twilio.com/docs/voice/answering-machine-detection-faq-best-practices.md), [Cekura: voicemail detection testing](https://www.cekura.ai/blogs/voicemail-detection-testing-for-voice-ai), [Dograh: open source detection](https://dograh.com/feeds/blog/answering-machine-detection-open-source)
- [SignalWire: resolving spam labels](https://signalwire.com/docs/platform/voice/resolving-spam-labels), [Aloware: why a number is marked spam](https://aloware.com/blog/why-is-my-number-marked-as-spam), [Aloware: iOS 26 call screening](https://aloware.com/blog/how-to-get-past-ios-26-call-screening), [FirstDigital: calls marked as spam](https://learn.firstdigital.com/bin/view/FirstDigital%20Product%20Support/Calls%20Marked%20as%20Spam%3F/)
- [BiggerPockets: 300,000 cold calls a month](https://www.biggerpockets.com/posts/7270478), [BatchDialer: predictive dialer](https://batchdialer.com/?p=253528), [Prospeo: BatchDialer pricing](https://prospeo.io/s/batchdialer-pricing-reviews-pros-and-cons), [Kixie: ReadyMode cost](https://www.kixie.com/?p=15596), [REsimpli: BatchDialer pricing](https://resimpli.com/blog/batchdialer-pricing/)
- [Wry: permission handler](https://github-redirect.dependabot.com/tauri-apps/wry/issues/1195), [Apple forums: WKWebView microphone prompt](https://developer.apple.com/forums/thread/734363)

**Architecture**
- [Centrifugo tutorial](https://centrifugal.dev/docs/tutorial/intro), [Centrifugo: outbox and CDC](https://centrifugal.dev/docs/tutorial/outbox_cdc), [Centrifugo: what the tutorial teaches](https://centrifugal.dev/docs/tutorial/outro), [Centrifugo: PostgreSQL stream broker](https://centrifugal.dev/blog/2026/05/24/pg-stream-broker-benefits)
- [Pistack: Kamailio, Asterisk and FreeSWITCH 2026](https://www.pistack.xyz/posts/2026-04-18-kamailio-vs-asterisk-vs-freeswitch-self-hosted-voip-pbx-guide-2026/), [Pistack: transcoding with FreeSWITCH and rtpengine](https://www.pistack.xyz/posts/2026-06-03-self-hosted-voip-media-codec-transcoding-freeswitch-rtpengine-guide/)
- [Nerd Vittles: BulkVS](https://nerdvittles.com/another-bargain-sip-provider-for-incredible-pbx-platforms/), [BulkVS](https://www.bulkvs.com/), [Bandwidth pricing](https://www.bandwidth.com/pricing/)

---

## Calls and texts: the agreed standard

**State:** being discussed, topic by topic, since 2026-12-01. Topics 1, 2 and 3 are closed. What is written here is **decided, not built**: it says how
Caller Whale must work, and each page says where the code differs today.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The rule for every topic

1. What is decided is the **standard**: every agency starts with it.
2. Anything else that can reasonably vary is a **switch**. The agency's owner, or whoever manages the agency, changes it in their workspace,
   or the AI helps them change it and a manager confirms.
3. A switch is never looser than the one above it, and **the legal rules are not switches**: blocked leads, calling hours and do not call.
4. Nothing is built from a topic until the owner says so.

### The topics

| # | Topic | State | Page |
| --- | --- | --- | --- |
| 1 | How a caller calls: screens, numbers, who rings, what happens after | **Closed 2026-12-01** | [How a caller calls](calls-and-texts/01-how-a-caller-calls.md) |
| 2 | Dialing style: auto dial, pace, how often a lead is called | **Closed 2026-12-02** | [Dialing style](calls-and-texts/02-dialing-style.md) |
| 3 | When someone answers: machine detection, voicemail drops | **Closed 2026-12-02** | [When someone answers](calls-and-texts/03-when-someone-answers.md) |
| 4 | Incoming calls: what topic 1 left, such as greetings and hours | Next | |
| 5 | Transfers, and joining a live call | Not discussed | |
| 6 | Results after a call | Not discussed | |
| 7 | Numbers: buying, health, replacing | Not discussed | |
| 8 | Recording and captions | Not discussed | |
| 9 | Rules: hours, do not call, consent | Not discussed | |
| 10 | Money and limits | Not discussed | |
| 11 | Going live with real calls | Not discussed | |
| — | Then texts | Not discussed | |

The same in pictures: [at a glance](../at-a-glance/calls-and-texts.md). The plan these belong to:
[messaging, texting and calling](messaging-sms-voice.md). Each decision is also in the
[decision list](people-teams-chats-clients/README.md#every-decision), D392 to D425.

---

## How a caller calls

Topic 1 of the [calls and texts standard](calls-and-texts/README.md): where a person calls from, which number they use, who an incoming call rings, and
what happens after somebody takes it.

**State:** decided 2026-12-01, not built. Where the code differs today is at the [end](#what-the-code-does-today).

### Words used here

| Word | Means |
| --- | --- |
| **Own caller** | The person the lead is assigned to. After a handoff to a closer, that is the closer. |
| **Everyone on the number** | The people the number is assigned to, or the whole agency when it is open to everyone. Only those with calls active, and not on Break or Off. |
| **Known number** | The agency's number this lead last talked or texted with. |
| **Active place** | The one app (web, desktop or phone) where a person's calls work right now. |
| **Managers** | The owner, admins and team leads. A team lead only for their own team. |
| **Line** | One of the calls that can run at the same time on our phone company account. |

### 1. One person, one active place (D393)

- Both calling screens stay, the Calls screen and the phone panel, with **one phone underneath**.
- A person's calls are active in **one place only**. Other open places can only show that someone is calling; they cannot answer.
- **Take calls here** moves calls to another place and turns the old one off. It is blocked during a call.
- If the active place is closed, the person counts as unavailable. Their phone's notification still shows **Take calls here**; pressing it
  while the call rings lets them answer.
- One call at a time per person. A second one can only wait on hold ([section 6](#6-a-call-comes-in-while-they-are-dialing-or-talking-d398)).
- The place that started or answered a call is the **only one that controls it**: hang up, mute, hold, transfer, result.
- **Refresh or lost connection:** the app reconnects to the same call within 20 seconds. After that the lead hears a short message and the
  server ends the call. Once it has ended, the result can be saved from any place.

```mermaid
flowchart TB
    A["Calls are active<br/>in one place"] --> B{"What happens?"}
    B -->|"Take calls here<br/>is pressed elsewhere"| C{"On a call now?"}
    C -->|"Yes"| D["Blocked until<br/>the call ends"]
    C -->|"No"| E["The new place is active,<br/>the old one is off"]
    B -->|"The connection drops<br/>during a call"| F{"Back within<br/>20 seconds?"}
    F -->|"Yes"| G["The same call goes on"]
    F -->|"No"| H["Short message,<br/>the server ends the call"]
    H --> I["The result can be saved<br/>from any place"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E,G,I good
    class H stop
    class D wait
    class B,C,F ask
```

### 2. Microphone and voice quality (D394)

- **When:** as soon as the shift indicator is turned on, and again **every time the headset or the active place changes**. The connection is
  watched during calls.
- **No microphone:** calling is blocked before anything is dialed, and the screen says why.
  Built (December 2026): each call checks the microphone and the browser phone first, and the dial pad has a sound check. Not built yet: the
  check when the shift starts, and the warnings for weak sound below.
- **Weak voice or internet:** a warning, not a block. The owner can make it a block.

| Measured | Warns when |
| --- | --- |
| Sound lost | over 3% |
| Delay | over 300 ms |
| Microphone | too quiet or too noisy |

- **The message:** "Your internet or microphone is weak. This is on your side, not Caller Whale, and your calls will sound bad."
- It says that **only when the check shows it is their side**. When the problem is ours or the phone company's, it says so.

### 3. Who has a number (D395)

- A number belongs to the **agency**. It is open to everyone, or assigned to one or several people or a team. Everyone who has it uses it on
  both screens, out and in.
- The owner and admins assign any number. A team lead assigns only inside their team's numbers.
- When a person leaves, their assignment ends at once. The number stays with the agency and their leads keep it.
- A number with nobody on it goes to its team, else to the owner.
- One number can carry **several calls at once**, if the phone company allows it ([to confirm](#still-to-confirm)).

### 4. Which number a call goes out from (D395, D396)

```mermaid
flowchart TB
    A["A caller calls a lead"] --> B{"Is the caller<br/>a closer?"}
    B -->|"Yes"| C["The closer's own number,<br/>with the lead's whole history"]
    B -->|"No"| D{"Does the lead know<br/>a number?"}
    D -->|"Yes"| E{"Is it still good?"}
    E -->|"Yes"| F["The known number:<br/>the last one used"]
    E -->|"No: spam or removed"| G["The team's next number.<br/>The caller, the team lead and<br/>everyone above are told"]
    D -->|"No"| H["Closest number from theirs<br/>and the open ones: same area code,<br/>city, state, then the default"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class C,F,H good
    class G wait
    class B,D,E ask
```

- **Choosing for a new lead** is automatic: same area code, then same city, then same state, then the person's default. They can pick another
  of their numbers. It looks at their own numbers and those open to everyone; a switch lets it use all the agency's.
- **Two known numbers:** the last one used. The agency can change it to the first one; that is the agency's choice, not ours.
- **Another caller of the same team**, not a closer, calls from the known number even when it is not assigned to them, for that lead only,
  and sees the history. That right ends when the lead leaves them.
- **A lead moved to another team** keeps its number until somebody there calls from a new one and the lead answers.

### 5. Who an incoming call rings (D397)

```mermaid
flowchart TB
    A["A call comes in"] --> B{"Is the caller<br/>a blocked lead?"}
    B -->|"Yes"| C["Section 7:<br/>the team lead only"]
    B -->|"No"| D{"Is it a lead with<br/>an own caller?"}
    D -->|"No"| G["Rings everyone<br/>on the number, 20 seconds"]
    D -->|"Yes"| E{"The own caller:"}
    E -->|"free or auto dialing"| F["Rings them alone, 12 seconds.<br/>Auto dial stops for them"]
    E -->|"on a call"| H["Shows to them and<br/>everyone on the number, 20 seconds"]
    E -->|"on Break, Off or closed"| G
    F --> I{"What do they do?"}
    I -->|"Answer"| R["Connected, everyone<br/>sees who took it"]
    I -->|"Decline, or time runs out"| G2["Rings everyone<br/>on the number, 20 seconds"]
    I -->|"Voicemail"| K["Voicemail"]
    I -->|"Pass to a teammate"| P["Section 6"]
    G & G2 & H --> L{"Does anybody take it?"}
    L -->|"Yes: first to connect wins"| J["Connected, everyone<br/>sees who took it"]
    L -->|"No: all ignored,<br/>or time ran out"| K
    H -->|"own caller chooses"| P
    K --> M["Section 8: a task to call back"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class J,R good
    class C stop
    class K,M wait
    class B,D,E,I,L ask
```

- **The server decides who won.** The first to connect has the call. Everyone else sees at once that it was taken and by whom; a late answer
  says "already taken". When two people answer, the one that connected first has it.
- **Everyone on the number sees it, busy or free.** People on a call see it silently, without a ring.
- **Only the own caller's auto dial stops** for the call. The others' auto dial goes on and stops only for the one who answers.
- **Own caller:** Answer (Hold and answer during a call), Decline, Voicemail, Pass to a teammate. **The others:** Answer (Hold and answer
  during a call), Ignore. Nobody sends someone else's lead to voicemail.
- **Unknown caller:** rings everyone on the number and offers **Make a lead**. Whoever presses it becomes that lead's caller.
- **Two calls at once** on one number: each rings its own lead's caller first.
- **One phone on two leads:** both are shown, the one contacted last is picked first.

### 6. A call comes in while they are dialing or talking (D398)

The standard is that **the call always comes**.

| When it comes | What they see | What they can do |
| --- | --- | --- |
| Auto dial, next call not started | Auto dial stops, the call rings | Answer, Decline, Voicemail, Pass to a teammate |
| Our outgoing call, dialed by hand, still ringing | The call is shown | Wait and answer when theirs ends; drop theirs and answer; Voicemail; Pass |
| On a call with a lead | The call is shown | Hold and answer, Voicemail, Pass to a teammate |
| Saving a result | The call rings; the result is kept as a draft | Answer, Decline, Voicemail, Pass |

- **Why an outgoing call that is still ringing cannot be held:** if that lead picks up while the caller is on the other call, they hear nobody.
  That counts as an abandoned call, which US rules limit to 3%. So answering the incoming call drops ours, and the dropped one goes back
  in the queue as **Not finished**. *Amended by topic 3 (D415):* ours is dropped only once it has rung 15 seconds, as the law requires; if
  the lead picks up before then, they hear [the message](calls-and-texts/03-when-someone-answers.md#2-the-message-when-nobody-is-free-d416). **During auto dial** other calls can keep ringing for a free teammate:
  [topic 2](calls-and-texts/02-dialing-style.md#9-a-call-comes-in-while-auto-dialing-d412).
- **Voicemail:** the own caller picks which of several recorded greetings the incoming person hears. Playing a recording to somebody **we**
  called is a different matter: [topic 3](calls-and-texts/03-when-someone-answers.md#9-voicemail-drops-d423), with the lawyer.
- **Pass to a teammate** rings that person for 20 seconds, then voicemail. It moves **only the call**, never the lead.
- **Hold:** a reminder after 60 seconds. Recording and captions pause. A held call uses a second line.
- **Afterwards** both results must be saved before auto dial continues.

### 7. A blocked lead calls in (D399)

- It rings **only the team lead**, with a clear warning. The team lead decides whether to answer. No team lead available: voicemail.
- Their calling us does **not** lift the block: we still may not call or text them.

### 8. After somebody else takes it, or nobody does (D400)

- **Somebody else answered:** the lead stays with its own caller, who is told who spoke to them and what happened. Moving the lead to whoever
  answered is the agency's other option.
- **The one who answered may not normally see that lead:** they see it during the call and while saving the result, then no more.
- **Nobody answered:** voicemail, and a **Call back** task for the own caller, due within the hour. If their shift is over it goes to the
  team lead.

### 9. Lines (D401)

- The lines on our phone company account are **shared by all agencies** (10 today). Every agency has a **stated limit** that we set, so one
  agency cannot use them all. The agency splits its limit between its teams.
- **20% of the agency's limit, at least 1 line, is kept free for incoming calls.** The agency can adjust the share.
- More agencies means we raise the account's limit first.

Example: an agency with a limit of 10 keeps 2 for incoming, so at most 8 outgoing calls run at once. With a limit of 3 it keeps 1.

### 10. Other calls (D402)

- **A number that is not a lead:** off. Managers turn it on for their callers, and for themselves if needed. Every calling rule still applies.
  Built: the switch is in Settings, Workspace, Dial pad, for everyone, a team, or the manager themselves. Do not call, calling hours, the daily
  limits and minutes all count. Only a number outside the US and Canada that we open by itself has no calling hours.
  A number that is one of the agency's leads is called as that lead, or refused if it is somebody else's. Choosing
  a role or one person comes with the settings page (section 11). These calls are in the Calls page's call log and its count of today's calls,
  for 90 days: a caller sees their own, someone who sees the whole agency everyone's. A team lead sees only their own.
- **Teammate calls:** inside Caller Whale, with no phone company and no minutes. Voice only, one to one, same agency, not recorded. They never
  stop a lead's call from coming in. Built after real calls work. A small relay server of ours is needed for networks that block direct calls.

### 11. The agency's playground: the Calls settings page (D392, D403)

One page in the workspace with every switch, each showing:

- its standard, and **Back to standard**
- who it applies to: agency, team, role or person, and the number where it makes sense. The closest one wins, never looser than the one above
- who changed it and when

The owner and admins change the agency's; a team lead their team's. The AI can suggest or change one, and a manager confirms first.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Incoming during auto dial | Always comes | Only between calls; never while dialing | Agency, team, number |
| A blocked lead calls in | Team lead | Own caller with a warning; straight to voicemail; short message and hang up; refused and only logged (D412) | Agency, team |
| Weak voice or internet | Warn | Block calling | Agency |
| Numbers offered for a new lead | Theirs and the open ones | All the agency's | Agency, team |
| A lead that knows two numbers | Last one used | First one used | Agency |
| Somebody else answered | Lead stays with its own caller | Lead moves to whoever answered | Agency |
| Dialing a number that is not a lead (the dial pad) | Off | On | Team, role, person |
| Lines kept for incoming | 20%, at least 1 | Another share | Agency |
| How the limit is split | Shared by the teams | A number per team | Agency |

**Not switches:** blocked leads, calling hours, do not call, and the line limit we set.

### How we know it works

Each line is a check to pass before this counts as built.

1. Web, desktop and phone open: only the active one rings; the others notify and cannot answer.
2. Take calls here moves calls, and is refused during a call.
3. Refresh during a call: the same call within 20 seconds; after 20 seconds it ends and the result can be saved elsewhere.
4. No microphone: nothing is dialed. Weak internet at home warns; our own fault shows our message, not theirs.
5. A new lead gets the same area code, then city, then state, then the default.
6. A second caller of the team calls from the known number and loses it when the lead is moved away.
7. Own caller free: they ring alone for 12 seconds, then everyone for 20, then voicemail.
8. Own caller on a call: everyone on the number sees it at once; own caller on Break: everyone at once.
9. Two people answer in the same instant: one has the call, the other sees "already taken".
10. Eight people auto dialing: one incoming call stops only the own caller's auto dial.
11. A hand-dialed call still ringing and the incoming is answered: the outgoing is dropped, and no lead ever hears nobody.
12. Hold pauses recording and captions; auto dial waits for both results.
13. A blocked lead rings only the team lead, and stays blocked.
14. Somebody who may not see the lead sees it only until the result is saved.
15. With all outgoing lines used, an incoming call still gets in.
16. A team lead cannot set a switch looser than the agency's.

### What the code does today

| Part | Today | Task |
| --- | --- | --- |
| Screens | Two screens with two different call paths | [TEL-32](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Active place | None; a person is rung without checking that their app is connected | [TEL-38](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Numbers | One person per number, plus optionally a team | No task yet |
| Closest area code | Not used to choose the number | No task yet |
| Incoming | Rings **one** person, then ends | [TEL-33](../../tasks/engineering/in-depth/calls-and-texts.md), worded to this page |
| Incoming nobody takes | Logged as Reached | [TEL-42](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Answering | The browser phone answers anything for two minutes after a call is placed | [TEL-40](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Hold, pass, greetings to pick, quality check, line limits per agency, the Calls settings page | Not checked for this page: look before building | No task yet |
| Teammate calls | None in the code (searched 2026-12-01) | No task yet |

Tasks are written from this page when the owner says to.

### Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| Does each phone that rings use one of the account's lines? | Telnyx (nothing is sent before the owner sees it) | Ringing everyone may cost several lines at once |
| May one number carry several calls at once? Their pages say yes, up to the account's lines | Telnyx | Counted on |
| Which abandoned call rule applies to calls dialed one by one | The lawyer | Treated as if it does |

### What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D116: each team has its own numbers | Numbers belong to the agency and can also be open to everyone or assigned to several people (D395) |
| D117: a moved lead keeps its known number | Kept, until somebody in the new team calls from a new one and the lead answers; closers use their own number (D396) |
| D150: own agent, then the team one by one, then managers | Own caller, then everyone on the number at once, then voicemail (D397) |
| D152: incoming calls use the person's status | Kept, but being on a call or auto dialing no longer hides the call (D398) |
| D279: one lead at a time, never several numbers at once | Settled in [topic 2](calls-and-texts/02-dialing-style.md): one at a time is the standard, several lines is a switch (D404) |

---

## Dialing style

Topic 2 of the [calls and texts standard](calls-and-texts/README.md): how calls are dialed, what starts and stops auto dial, its pace, which lead is next,
how often a lead is called, and what happens when several people answer.

**State:** decided 2026-12-02, not built. Where the code differs today is at the [end](#what-the-code-does-today).

### Words used here

| Word | Means |
| --- | --- |
| **Manual** | The caller presses Call for one lead. |
| **Auto dial** | The next lead is dialed by itself, one at a time. The standard. |
| **Several lines** | 2 or 3 leads of the list are dialed at once for one caller. The first to answer gets the caller. |
| **Predictive** | The system dials ahead, guessing when a caller will be free. |
| **Abandoned call** | A person answered a call of ours and nobody was there to talk. |
| **Cut call** | A call of ours that we ended while it was still ringing, before anybody answered. |
| **Free caller** | On shift, Available, not on a call, and allowed to auto dial. |
| **Managers** | The owner, admins and team leads. A team lead only for their own team. |
| **System admin** | Our own staff role on the platform (D391), not an agency's admin. |

### 1. Four ways to dial (D404)

| Way | Standard | Who can turn it on | Needs first |
| --- | --- | --- | --- |
| Manual | Always there | | The shift on |
| Auto dial, one lead at a time | On | Managers can turn it off per person | [Section 4](#4-starting-stopping-and-a-lost-connection-d407) |
| Several lines, 2 or 3 | Off | Owner and admins, then team leads for their team. Never a caller | [The platform switch](#2-the-platform-switch-d405), machine detection, counting abandoned calls |
| Predictive | Off | The same | The same, **at least 5 callers** on the same list, and several lines proven. Built last |

- Callers, closers and team leads may auto dial.
- Fewer than 5 callers on a predictive list: it uses several lines instead.
- **Both wait for machine detection.** Without it a voicemail would "answer first" and the real person would be dropped. Which detection
  runs where is settled in [topic 3](calls-and-texts/03-when-someone-answers.md#3-which-detection-d417).

### 2. The platform switch (D405)

Several lines and predictive are built, and shown as **Coming soon**. Each has its own switch, above every agency's:

| Setting | What an agency sees |
| --- | --- |
| **Coming soon** (standard) | It is shown, and cannot be turned on |
| **On** | Its owner and admins can turn it on |
| **Off** | It is not shown |

- Only Caller Whale's owner or a system admin changes it. It is one setting for everyone, and can be opened **for a single agency**, for example to test.
- Turning it off stops new calls of that kind at once. Calls already running finish.
- It stays at Coming soon until the lawyer has answered ([to confirm](#still-to-confirm)).

### 3. Shift, Break and Meeting (D406)

Each person starts and ends their own shift with the **shift indicator**. Managers see it live and keep the history.

```mermaid
flowchart TB
    A["The person starts<br/>their shift"] --> B["Available"]
    B --> C{"What changes?"}
    C -->|"Break"| D["Break: auto dial stops after<br/>the current call. Break time"]
    C -->|"Meeting, by hand or<br/>from the calendar"| E["Meeting: auto dial stops after<br/>the current call. Work time"]
    C -->|"Ends the shift"| F["Off"]
    C -->|"The app stays closed<br/>30 minutes"| G["The shift ends at the last<br/>activity, marked for the manager"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class B good
    class D,E,G wait
    class F stop
    class C ask
```

- **Managers see live:** who is on shift, late or missing. **The history:** start, end, calls, talk time, results, Break, Meeting and idle time.
- **Meeting** is a new status beside Available, Break and Off (amends D152). It counts as work and is shown separately. A manager sets a limit for the
  people under them or leaves it unlimited, and sees the hours calculated.
- **An incoming call during Meeting** goes straight to everyone on the number, as during Break.
- **Manual calls need the shift on too**, but no list.

**Four statuses (D427, built 2026-12-18).** Available is now called **Taking calls**, beside **Break**, **Meeting** and **Off**:

| Status | Rung, and can call? | What the person does |
|---|---|---|
| Taking calls | Yes | Everything |
| Meeting | No | Work time: everything but calls (reports, logs, leads, tasks, messages) |
| Break | No | A "You're on break" screen with "Back to work"; nothing is locked |
| Off | No | The day is over and time stops counting |

- The phone service refuses a call from someone on Break, in a Meeting or Off, with what to do.
- **Switching on its own**, by the agency's rules (Settings → Statuses, owner or admin): Taking calls with no activity in the app for 15 minutes (0: never) becomes Break, and a person goes Off as their shift ends (after its grace minutes), once, so they can work late.
- The live board shows each status and for how long; timesheets show Meeting and Break apart.
- The four are the standard: agencies do not rename them or add their own.

### 4. Starting, stopping and a lost connection (D407)

- **To start auto dial:** the shift is on, the voice check has passed ([topic 1](calls-and-texts/01-how-a-caller-calls.md)) and a list is chosen.
- **The server keeps the queue.** A refresh continues where it was.
- **The app is closed or the connection is lost:** no new call starts. After 20 seconds auto dial is off and the team lead sees it.
- **Break, Meeting or shift off:** it stops after the current call.
- **Who else can stop it, at once:** the team lead for a person, the owner for everyone.

### 5. Pace (D408)

| Part | Standard | Managers can set |
| --- | --- | --- |
| Countdown before the next call, with Pause and Skip | 3 seconds | 0 to 30 |
| Waiting for the result: nothing is dialed until it is saved | 10 minutes, then saved as Reached and the person goes on Break | 1 to 30 minutes |
| After Callback or Transfer | Auto dial pauses | Continue |
| How long a call rings | 25 seconds | 15 to 40 |

The minutes spent waiting for the result are **work time**. Break time starts when they run out. A manager can correct it.

### 6. Which lead is next (D409)

```mermaid
flowchart TB
    A["Auto dial needs a lead"] --> B["Their own leads, then their team's<br/>leads that have no caller"]
    B --> C{"May it be called now?"}
    C -->|"No: blocked, outside hours,<br/>at its limits, not due,<br/>or locked by somebody"| D["Skipped, not failed"]
    C -->|"Yes"| E["Due callbacks, then new leads,<br/>then retries"]
    E --> F["Inside each group:<br/>the priority engine's order"]
    F --> G["Locked on the server<br/>until its result is saved"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class G good
    class D wait
    class C ask
```

- **Order:** due callbacks, then new leads, then retries. A cut call goes first among the retries. Switch: newest first, oldest first, the
  list's order, or **random**. With every choice due callbacks stay first; random only mixes the rest.
- **The priority engine** sorts inside each group by itself. It is built as standard from a dataset the owner has and improves over time. On as
  standard; managers can turn it off or pin a lead to the top. Until it exists, the order above is used without it.
- **Time zones:** leads whose calling hours end soonest come first. Leads outside their hours are skipped.
- **Manual calls follow the hours too:** outside them the call is **blocked**, and the next allowed time is shown.
- **The lock:** from the moment a lead is dialed until its result is saved, nobody else can call it.
- **A lead added or blocked** while dialing is picked up or skipped at the next call.

### 7. How often a lead is called (D410)

| Setting | Standard | The owner can set |
| --- | --- | --- |
| Calls to one lead in 24 hours | 2 | 1 to 3 |
| Calls in total | 6 | 1 to 12 |
| Gap between calls | 4 hours | 1 to 72 hours |
| Voicemail and Not available come back after | 1 day | 1 to 30 days |
| Not interested comes back after | 90 days | 30 to 365 days |
| Not finished waits | 4 hours | 1 to 72 hours |

- The owner sets the agency's values. A team lead can only be **stricter**. Nobody goes past the last column.
- They count for manual and auto dial together. **Auto dial checks the return dates** when it picks a lead.
- **At the total,** the lead leaves the queue and shows as **Tried enough** for the team lead to decide.
- **A lead with several phone numbers:** the best one first, the next one on the next try. All count toward the same limits.
- **A Not finished call** counts if it rang.
- **Why 3 is the most:** some states are reported to cap sales calls on the same subject at 3 in 24 hours (Oklahoma, Maryland and, in most
  sources, Florida). The lawyer confirms.

### 8. Several people answer, and lost calls (D411)

```mermaid
flowchart TB
    A["Several leads ring<br/>for one caller"] --> B["The first to answer<br/>gets the caller"]
    A --> C{"What about<br/>the others?"}
    C -->|"Still ringing"| D["Cut once it has rung<br/>15 seconds. Not finished,<br/>first among the retries"]
    C -->|"Answered too"| E{"Another free<br/>caller?"}
    E -->|"Yes"| F["Goes to that caller"]
    E -->|"No"| G["The message: the agency's name,<br/>a number and an opt-out"]
    G --> H["Counts as abandoned,<br/>Top Priority task"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class B,F good
    class D wait
    class G,H stop
    class C,E ask
```

- **By design no call is lost.** If one is, its **Top Priority** task goes to the own caller, or the team lead if their shift is over. A
  person calls back **by hand**. It skips the gap, but never goes past 3 calls in 24 hours or outside calling hours.
- **A cut call** has no result to save. It counts as a try, and its wait applies. No call is cut before it has rung 15 seconds, as the law
  requires ([topic 3](calls-and-texts/03-when-someone-answers.md#1-ringing-at-least-15-seconds-d415)).
- **The message** and its opt-out are set in [topic 3](calls-and-texts/03-when-someone-answers.md#2-the-message-when-nobody-is-free-d416).
- **Abandoned calls:** a warning at 2%. At 3% it drops to one line by itself. Counting them is built before several lines.

### 9. A call comes in while auto dialing (D412)

The incoming call has priority. **No new call starts.** Calls already ringing go on.

```mermaid
flowchart TB
    A["A lead calls in. No new call<br/>is dialed, ours keep ringing"] --> B{"Which comes first?"}
    B -->|"The caller answers<br/>the incoming call"| C{"Another free caller?"}
    C -->|"Yes"| D["Ours keep ringing. A lead who<br/>picks up goes to that caller"]
    C -->|"No"| E["Ours ring at least 15 seconds,<br/>then are cut"]
    B -->|"A lead we dialed<br/>picks up"| F["The caller stays with that lead"]
    F --> G["The incoming call moves to everyone<br/>on the number, then voicemail"]
    B -->|"Neither"| H["Topic 1: after 12 seconds<br/>it rings everyone"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class D,F,G good
    class E wait
    class B,C ask
```

- When the caller stays with the lead who picked up, they still see the incoming call and can hold and answer, as in topic 1.
- This amends D398 for **auto dial**. A single call dialed by hand keeps topic 1's rule: answering drops it, once it has rung 15 seconds (D415).
- **A blocked lead calls in:** the standard stays topic 1's, only the team lead. Managers can instead choose **refused and only logged**
  (amends D399). It never reaches callers or auto dial, and choosing does not lift the block. A blocked lead is never dialed.

### 10. Lines run out (D413)

- With too few lines free, it uses fewer by itself and shows why. The lines kept for incoming calls are never used.
- Example: 3 callers with 3 lines each want 9 calls, but a limit of 10 leaves 8.

| What is reached | Who is told | What they can do |
| --- | --- | --- |
| The agency's own limit | Its owner and management | **Request more lines**, which goes to Caller Whale's owner |
| 80% of the phone company account, then all of it | Caller Whale's owner and the system admins | Meet the phone company to go above level 2 |

### 11. Reminders (D414)

| Who | When |
| --- | --- |
| Caller | 10 minutes before a callback, when it is due, and when a waiting lead can be called again |
| Team lead | A callback 15 minutes overdue, and a daily summary |
| Owner | A daily summary |

Managers adjust the times. Nothing sounds during a live call. D153 stays: an overdue callback stays with its caller, and the team lead can give
it to somebody else.

### 12. The switches

They are on the Calls settings page of [topic 1](calls-and-texts/01-how-a-caller-calls.md), with the same rules.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Auto dial | On | Off | Person |
| Several lines | Off | 2 or 3 lines, when the platform switch is on | Agency, team |
| Predictive | Off | On, when the platform switch is on | Agency, team |
| Countdown | 3 seconds | 0 to 30 | Agency, team |
| Waiting for the result | 10 minutes | 1 to 30 | Agency, team |
| After Callback or Transfer | Pause | Continue | Agency, team |
| Ring time | 25 seconds | 15 to 40 | Agency, team |
| Order | Callbacks, new, retries | Newest, oldest, the list's order, random | Agency, team |
| Priority engine | On | Off; pin a lead | Agency, team |
| Whose leads | Own, then the team's without a caller | Own only | Agency, team |
| How often a lead is called | [Section 7](#7-how-often-a-lead-is-called-d410) | Inside its ranges | Agency; a team only stricter |
| Meeting limit | Unlimited | Minutes a day | Team, person |
| A blocked lead calls in | Team lead | Adds: refused and only logged | Agency, team |
| Reminder times | [Section 11](#11-reminders-d414) | Other times | Agency, team |

**Not switches:** calling hours, blocked leads, 3 calls in 24 hours, the 3% drop to one line, the lead lock, and the platform switch.

### How we know it works

Each line is a check to pass before this counts as built.

1. Auto dial does not start without the shift, the voice check and a list.
2. Refresh while dialing: the queue continues. Close the app: no new call, off after 20 seconds, the team lead sees it.
3. Break, Meeting and shift off each let the current call finish and dial nothing more.
4. The team lead stops one person; the owner stops everyone.
5. Pause and Skip work in the countdown. No result: nothing is dialed, and after 10 minutes it is Reached and Break starts then.
6. Two people reach the same lead at the same moment: only one call is placed.
7. Outside hours: auto dial skips the lead, a manual call is refused and shows the next allowed time.
8. Voicemail today is not dialed again before its return date.
9. The 3rd call in 24 hours is refused at the standard, and the 4th even when the owner set 3. The 6th try makes it Tried enough.
10. A team lead cannot set a looser limit than the owner's.
11. Coming soon: no agency can turn it on. Opened for one agency: only that one can.
12. Turned off on the platform during calls: no new ones, the live ones finish.
13. Several lines: the first person gets the caller, a voicemail never does.
14. A second person answers: another free caller takes it; with none, the message, the count and the Top Priority task. No call is cut before 15 seconds of ringing.
15. At 3% abandoned it drops to one line by itself.
16. Incoming answered with nobody else free: ours ring at least 15 seconds and are then cut; a lead who picks up before then hears the message. A lead we dialed picks up first: the incoming call moves on.
17. The agency at its limit, and the account at 80%: the right people are told.
18. Nothing sounds during a live call.

### What the code does today

Read on 2026-12-01 and 2026-12-02.

| Part | Today | Task |
| --- | --- | --- |
| Auto dial | One lead at a time; the queue is in the browser (`Work.jsx`), so a refresh loses it | [TEL-16](../../tasks/engineering/in-depth/calls-and-texts.md) is what is built; no task yet for the standard |
| Countdown | None | No task yet |
| Which leads | Every lead with a phone the person may edit, in the list's order; return dates are not checked | No task yet |
| Ring time | 30 seconds | No task yet |
| Result not saved | The phone service settles the call after 10 minutes from what the phone company said; the person's status does not change | No task yet |
| Callback or Transfer | Auto dial pauses, as decided | |
| Limits | Staff can cap an agency's calls per lead in 24 hours, per day and at once; no total, no gap, and the agency sets none of them | No task yet |
| Status | Available, Break, Off; a live board, shifts and attendance exist; no shift indicator and no Meeting | [CRM-42](../../tasks/engineering/in-depth/crm-backend.md) |
| A shift left on | Counts up to 12 hours | [CRM-42](../../tasks/engineering/in-depth/crm-backend.md) |
| Several lines | None | [TEL-25](../../tasks/engineering/in-depth/calls-and-texts.md), worded to this page |
| Abandoned calls | Not counted | [TEL-44](../../tasks/engineering/in-depth/calls-and-texts.md) counts one case |
| Machine detection not sure | Connects nobody | [TEL-43](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Predictive, the platform switch, the engine, the lead lock, line alerts, these reminders | Not found, or not checked for this page: look before building | No task yet |

Tasks are written from this page when the owner says to.

### Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| Are several lines and predictive allowed, and with what consent and in which states? | The lawyer | Both stay at Coming soon |
| Over what time are the 2% and 3% counted, and for what: agency, list or number? | The lawyer | Nothing is turned on |
| The 3 calls in 24 hours, by state | The lawyer | 3 is the most |
| May a message play when nobody is free, and what must it say? | The lawyer | Not recorded |
| How level 2's lines are raised | Telnyx (nothing is sent before the owner sees it) | 10 lines for everyone |
| The dataset for the priority engine: what it holds, and where it is | The owner, when it is built | The order without the engine |

**Our reading, to correct if wrong:** a free caller is one of the **same team**, and somebody who may not normally see the lead sees it only until the
result is saved (as in D400).

### What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D279: one lead at a time, never several numbers at once | One at a time is the standard. Several lines and predictive are built as switches, behind the platform switch (D404, D405) |
| D152: available, on a call, break, off | Meeting is added (D406) |
| D226: the team lead's overview shows who is available, on a call or on a break | It also shows who is on shift and who is in a meeting (D406) |
| D398: answering an incoming call drops the outgoing one | During auto dial ours keep ringing for another free caller, and are cut only when nobody is free (D412), and never before 15 seconds of ringing (D415) |
| D399: a blocked lead rings only the team lead, with a switch | Kept, and refused and only logged is one more option (D412) |

---

## When someone answers

Topic 3 of the [calls and texts standard](calls-and-texts/README.md): telling a person from a machine, what happens in the first seconds, special
answers, voicemail drops, and how abandoned calls are counted. It also corrects two rules of [topic 2](calls-and-texts/02-dialing-style.md).

**State:** decided 2026-12-02, not built. Where the code differs today is at the [end](#what-the-code-does-today).

This is not legal advice. The rules quoted are the US federal ones (47 CFR 64.1200); the lawyer confirms them and the states.

### Words used here

| Word | Means |
| --- | --- |
| **Machine detection** | Listening to the first seconds of an answer to tell a person from an answering machine. |
| **Standard, premium, our own** | The phone company's two kinds of detection, and the one we build on our own server later ([TEL-41](../../tasks/engineering/in-depth/calls-and-texts.md)). Premium costs about $0.0065 a call against $0.002, listens longer and knows iPhone call screening. |
| **Greeting** | The first words of whoever answers, "Hello?" or a voicemail message. |
| **Abandoned call** | A person answered a call of ours and no caller was connected within 2 seconds of the end of their greeting. |
| **The message** | What a person hears when nobody is free: who called, a number to call back, and a way to opt out on the spot. |
| **Voicemail drop** | A recorded message of ours left on an answering machine after the beep. |
| **Ringless voicemail** | A message put straight into a voicemail box without the phone ringing. |
| **Free caller** | As in topic 2: on shift, Available, not on a call, allowed to auto dial, in the same team. |

### 1. Ringing at least 15 seconds (D415)

The law says a sales call must ring **at least 15 seconds or 4 rings** before we hang up. Other dialers enforce it the same way: 8x8 and
Cisco's outbound dialer both require a ring time of at least 15 seconds, and ReadyMode slows its dialing by itself to stay under the
abandoned limit.

- **No call of ours is cut before it has rung 15 seconds.** This corrects topic 2, which cut ringing calls at once when the caller was
  taken (D411) or answered an incoming call with nobody else free (D412).
- **Whoever answers in those 15 seconds** goes to a free caller. With none free, they hear [the message](#2-the-message-when-nobody-is-free-d416)
  and it counts as abandoned, with topic 2's Top Priority task.
- **After 15 seconds** a call still ringing can be cut. It is Not finished, first among the retries, as in topic 2.
- **The ring time switch** (topic 2, 25 seconds, 15 to 40) never goes below 15.
- **Dialing slows by itself** as the abandoned count rises: fewer lines at once before topic 2's warning at 2%, one line at 3%.

```mermaid
flowchart TB
    A["Our call is ringing"] --> B{"Answered?"}
    B -->|"Not yet, under 15 seconds"| A
    B -->|"Not yet, 15 seconds or more,<br/>and we need the line"| C["Cut. Not finished,<br/>first among the retries"]
    B -->|"Yes"| D{"A free caller?"}
    D -->|"Yes"| E["Connected within<br/>2 seconds"]
    D -->|"No"| F["The message,<br/>counts as abandoned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E good
    class C wait
    class F stop
    class B,D ask
```

### 2. The message when nobody is free (D416)

The law requires it whenever a person answers and no caller is connected within 2 seconds. It is a legal rule, so it is **not a switch**.

- **It plays within 2 seconds** of the end of their greeting.
- **It says only:** that it was a sales call, the agency's name, a number they can call back to be put on the do-not-call list, and how to
  opt out now. No selling.
- **The opt-out works on the spot.** The agency chooses how:

| Way | What the person does |
| --- | --- |
| **Press 9** (standard) | Presses 9 during the message |
| **Say "stop"** | Says it, for people who cannot press a key |

- An opt-out blocks the number at once, as a do-not-call request.
- **The wording** is the same for every agency, with its name and number filled in. The lawyer checks it before it is recorded.

### 3. Which detection (D417)

| Engine | Cost to us | When |
| --- | --- | --- |
| Standard | About $0.002 a call | Today |
| Premium | About $0.0065 a call | When the phone company account is live |
| Our own | Our server's cost | When our own SIP server is built ([TEL-41](../../tasks/engineering/in-depth/calls-and-texts.md)) |

- **Caller Whale's owner or a system admin** picks which engines are used, for everyone or for a single agency.
- **Detection is included in every plan.** Agencies never pay extra for it, as with other dialers.

### 4. Where detection runs (D418)

So it costs only where it matters, the standard is:

| Way of dialing | Detection | Why |
| --- | --- | --- |
| Several lines and predictive | **Premium** | A wrong guess there gives a voicemail the caller and drops a real person |
| Auto dial, one lead | **Standard** | Cheaper; the caller waits on the line anyway |
| Manual | **None** | The caller hears everything and decides |

- **The agency can turn detection on or off for each way of dialing.** Which engine runs stays the platform's choice (section 3).
- Several lines and predictive need it to work well; with it off, machines reach the callers more often.

### 5. The first seconds (D419)

```mermaid
flowchart TB
    A["Somebody answers"] --> B{"What does<br/>detection say?"}
    B -->|"A person"| C{"A free caller?"}
    B -->|"Not sure"| C
    B -->|"Still listening<br/>at 2 seconds"| C
    B -->|"A machine"| M["Section 7: voicemail"]
    C -->|"Yes"| D{"Their phone picks<br/>up in 2 seconds?"}
    C -->|"No"| F["The message,<br/>counts as abandoned"]
    D -->|"Yes"| E["✅ Connected"]
    D -->|"No"| G{"Another free caller?"}
    G -->|"Yes"| E
    G -->|"No"| F
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E good
    class M wait
    class F stop
    class B,C,D,G ask
```

- **Connect at 2 seconds:** if detection has not decided after 2 seconds and a caller is free, the caller is connected and hears the rest.
  Managers can turn this off; then detection may take longer, and each person who waits more than 2 seconds counts toward the 3%. The
  screen says so beside the switch.
- **Not sure:** the caller is connected.
- **The caller's phone does not pick up within 2 seconds:** the next free caller gets it, else the message. This is the standard, not a switch.

### 6. When detection is wrong (D420)

| Mistake | What happens |
| --- | --- |
| **It said machine, but it was a person** | The caller never heard them. When the lead is called again and says so, the caller marks **"Was a person"**. Managers see the rate per agency. |
| **It said person, but it is a machine** | The caller presses **"It's a voicemail"**: the call ends, or the voicemail drop plays and the caller moves on. |

### 7. Special answers (D421)

| Answer | What happens | Switch |
| --- | --- | --- |
| **iPhone call screening** ("Who is calling?") | The caller is connected and says who is calling | The agency can choose a **recorded name** instead. It is a recorded voice on a sales call, so it stays off until the lawyer answers |
| **A phone menu** ("Press 1...") | The caller is connected and gets a keypad | |
| **Silence** | The caller is connected for 5 seconds, then decides. Automatic suggestions help, such as "say hello again" or "probably a dead line, hang up" | |
| **Fax** | Hang up; the result is Wrong number, as today | |
| **A machine** | Hang up, or the voicemail drop (section 9) | |

### 8. Recording and detection (D422)

Recording itself is topic 8; here only when it starts.

| Option | What happens |
| --- | --- |
| **From the answer** (standard, as today) | The notice plays to whoever answers, a voicemail included, and the whole call is recorded. Some agencies need it all |
| **Only once a person is detected** | Nothing is played or recorded until detection says person |

The agency chooses. The notice's wording per state is still the lawyer's (D276).

### 9. Voicemail drops (D423)

- **A main feature, and built,** but behind a **platform switch** like topic 2's: Coming soon (standard), On or Off, changed only by Caller
  Whale's owner or a system admin, for everyone or for a single agency.
- **Why it waits:** the law wants written consent for recorded sales messages, and the FCC treats messages left in a voicemail box as calls.
  It stays at Coming soon until the lawyer answers. Later it may be **only for leads with written consent**.
- **The pricing page** shows it as coming soon (done 2026-12-02).
- **Ringless voicemail:** never.
- **A caller speaking live after the beep** is always allowed. It is not a recording.

### 10. How a drop works (D424)

```mermaid
flowchart TB
    A["Before dialing: the list's<br/>default message is chosen"] --> B["A machine answers"]
    B --> C{"Beep before or after<br/>detection ends?"}
    C -->|"After"| D["Waits for the beep"]
    C -->|"Before"| E["Plays at once"]
    D --> F["The message plays by itself,<br/>up to 30 seconds"]
    E --> F
    B --> G["The caller moves<br/>to the next call"]
    F --> H["✅ Voicemail saved,<br/>with the message"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class H good
    class C ask
```

- **Who records them:** the owner, admins and team leads, per team or client (D278). A switch lets callers record their own, approved by the
  team lead.
- **When it is picked:** each list has a **default message**, chosen before dialing because the phone company needs it then. The caller can
  change it with one click during the call. This amends D278, which said it is picked on reaching the voicemail.
- **How it plays:** after the beep, by itself, while the caller goes on. At most 30 seconds. It works whether the beep comes before or after
  detection ends.
- **How often:** one drop per lead in 7 days, 3 in total. The owner can only lower these.

### 11. Results and counts (D425)

- **Result:** Voicemail is saved by itself, with or without a message. The caller does not wait. The lead comes back on topic 2's dates.
- **Every answer is kept:** person, machine, not sure, silence, fax, and the time to connect. Managers see the rates per list and per number,
  which also shows a number being labeled as spam.
- **The 3%:** the law counts per campaign over 30 days, out of calls answered by a person. We count **per list and per agency** over 30 days,
  and act on whichever is worse: the warning at 2%, one line at 3% (topic 2).

### 12. The switches

They are on the Calls settings page of [topic 1](calls-and-texts/01-how-a-caller-calls.md), with the same rules.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Opt-out in the message | Press 9 | Say "stop" | Agency |
| Detection, per way of dialing | Section 4 | On or off for each | Agency, team |
| Connect at 2 seconds | On | Off | Agency, team |
| iPhone call screening | The caller speaks | A recorded name, once the lawyer allows it | Agency |
| When recording starts | From the answer | Once a person is detected | Agency, team |
| Who records voicemail messages | Owner, admins, team leads | Callers too, approved by the team lead | Agency, team |
| Default voicemail message | None | One per list | List |
| Voicemail drops per lead | 1 in 7 days, 3 in total | Only lower | Agency |

**Platform switches**, Caller Whale's owner or a system admin only: which detection engines run, and voicemail drops (Coming soon).

**Not switches:** the 15 seconds of ringing, the message and its content, connecting within 2 seconds when someone is free, and never
ringless voicemail.

### How we know it works

Each line is a check to pass before this counts as built.

1. No call of ours is cut before 15 seconds of ringing, in any way of dialing, also when an incoming call is answered.
2. The ring time cannot be set below 15 seconds.
3. A person answers with nobody free: the message starts within 2 seconds of their greeting and says only what section 2 lists.
4. Pressing 9, or saying "stop" when the agency chose it, blocks the number at once.
5. Premium runs on several lines, standard on one-line auto dial, none on manual calls, unless the agency changed it.
6. The platform admin switches an agency to another engine: only that agency changes.
7. Still listening at 2 seconds with a caller free: the caller is connected. Not sure: the caller is connected.
8. The caller's phone does not pick up in 2 seconds: the next free caller gets it, else the message.
9. "Was a person" and "It's a voicemail" work and are counted.
10. iPhone screening, a phone menu and silence connect the caller; a fax hangs up as Wrong number.
11. Recording from the answer and only once a person is detected both work.
12. Voicemail drops at Coming soon: no agency can use them. Opened for one agency: only that one can.
13. A drop plays after the beep in both orders, is cut at 30 seconds, and the caller is already on the next call.
14. A second drop within 7 days, or a fourth in total, is refused.
15. The abandoned rate per list and per agency matches the calls; the worse one triggers the warning and the drop to one line.

### What the code does today

Read on 2026-12-02.

| Part | Today | Task |
| --- | --- | --- |
| Ringing calls | Topic 2's cutting is not built; nothing enforces 15 seconds | [TEL-25](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Detection | Telnyx standard, on for every call unless the app turns it off (`TELNYX_AMD`, "detect") | [TEL-17](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Not sure, silence | Nobody is connected; silence is Dead call | [TEL-43](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Caller's phone does not pick up | Not handled | [TEL-44](../../tasks/engineering/in-depth/calls-and-texts.md) |
| The message | None | No task yet |
| Fax | Hang up, Wrong number, as decided | |
| Recording notice | Plays on answer, before detection, as the standard | |
| Voicemail drop | Plays only when the greeting ends after detection said machine; a beep before that never drops. Picked before dialing | [TEL-17](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Our own detection | None | [TEL-41](../../tasks/engineering/in-depth/calls-and-texts.md) |
| Platform switch, opt-out, "Was a person", counting per list | Not found, or not checked for this page: look before building | No task yet |

Tasks are written from this page when the owner says to.

### Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| May voicemail drops be used, and with what consent? | The lawyer | Coming soon |
| The message's wording, and is saying "stop" enough as the opt-out? | The lawyer | Not recorded |
| May a recorded name answer iPhone call screening? | The lawyer | Off |
| Is a 2026 FCC notice asking whether the 3% and the 15 seconds still make sense? Found only in a secondary source | The lawyer | The rules as they stand |
| The states' own rules on ringing, abandoned calls and recorded messages | The lawyer | The federal rules |

### What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D398: answering an incoming call drops our call still ringing | Dropped only once it has rung 15 seconds; a lead who picks up before then hears the message (D415) |
| D411: calls still ringing are cut when the first person answers | Cut only after 15 seconds; the message gets an opt-out (D415, D416) |
| D412: ours are cut when nobody else is free | Cut only after 15 seconds; whoever answers before then hears the message (D415) |
| D278: an agent picks a voicemail message on reaching a voicemail | A default per list, chosen before dialing and changed in one click; drops behind a platform switch (D423, D424) |
| Topic 2 §1: where detection runs is settled in topic 3 | Sections 3 and 4 |

---

## AI assistants and tool connections

**Status:** in progress, not finished. Phase 1's connector, the `mcp` service, is built; phases 2 to 4 are not. Settings → Connections already lists every item as "Coming soon", so the page needs no change until a phase below ships.

### What the person gets

1. **Use Caller Whale from an AI assistant.** In Claude, ChatGPT or Gemini they connect "Caller Whale" once, then ask things like "which leads have a callback today?" or "log that I called Maria and she wants a quote". The assistant reads and changes only what that person is allowed to see.
2. **Use other tools through Caller Whale.** Create a ClickUp task from a follow-up, start a Google Meet from a lead, send call and work totals to MyVirtualTracker.

These are two different jobs, with different containers, so they are planned separately.

### What already exists and what does not

> **Since this was written:** `crm-core` became the single owner of the CRM's data (leads, calls, deals, tasks), so
> whether phase 2 still needs a separate `crm-data` service is a question to answer before building it. The consent page and OAuth are built in
> auth. The `mcp` service has four tools today: who am I, plan and usage, people and teams, and asking for a change. None of them
> reads leads yet.

| Need | State |
| --- | --- |
| Who the person is, sessions, second step | **Built**, needs work and review (auth service: tokens, 2-step, roles) |
| What they may do in a workspace | **Built**, needs work and review (authz service: roles and permissions) |
| Plans, limits, usage | **Built**, needs work and review (billing service) |
| **CRM data a connector can read and write** (leads, calls, deals, tasks) | **Missing as a service.** Today it lives in the desktop app and the demo CRM; the web CRM talks to "Caller Whale's server" (the core API), which is not yet the single owner of that data. This is the blocker for phase 2 |
| A way for an outside app to ask for permission | **Missing** (this plan adds it to auth) |
| A place to keep other companies' tokens safely | **Missing** (this plan adds it) |

### Containers

> **Ports below are out of date:** 8107, 8108 and 8109 belong to `crm-core`, `messaging` and `assistant` now. Take a free one from the
> [service registry](../../../../contracts/services.md) when building. Services are deployed as images, not from a branch each.


Each is its own Coolify application with its own branch `<name>-backend-production`, as the other services are. Ports continue from the reserved `provisioning` (8105).

| Container | Port | Public address | Job | Owns |
| --- | --- | --- | --- | --- |
| **`mcp`** (new) | 8106 | `mcp.callerwhale.com` (the one URL people paste into Claude, ChatGPT or Gemini) | Speaks the Model Context Protocol over HTTPS. Lists the tools, runs them for the signed-in person, applies limits and writes an audit line for every call. Holds no data of its own. | `mcp` schema: connections, audit log, rate counters |
| **`integrations`** (new) | 8107 | none (private; the dashboard reaches it through the gateway) | The outbound side: ClickUp, Google Meet, MyVirtualTracker. Runs the sign-in with each provider, keeps their tokens encrypted, runs a job queue with retries, receives their webhooks. | `integrations` schema: connections, encrypted tokens, jobs, sync cursors |
| **`auth`** (extend, no new container) | 8101 | `auth.callerwhale.com` | Becomes the authorization server for connectors: OAuth 2.1 (authorization code with PKCE, dynamic client registration, refresh), the consent screen data, and the list of what the person has connected and can revoke. | adds `connector_clients`, `connector_grants` |
| **`crm-data`** (prerequisite, new) | 8108 | none (private) | The single owner of leads, calls, deals, tasks and notes for the web CRM, the desktop sync and the connector. The `mcp` container calls it; so does the CRM. | `crm` schema |
| **`worker`** (optional, later) | 8109 | none | Runs scheduled work that does not belong to one request: periodic syncs, retries after a provider outage, digest emails. Only added if jobs in `integrations` outgrow one process. | none (uses the queue) |
| **Redis** (shared, exists as the event bus) | n/a | none | Rate limits and the job queue for `mcp` and `integrations`. | n/a |

Why separate `mcp` from `integrations`: `mcp` is called by anyone's AI app and must be hardened and cheap to scale; `integrations` holds other companies' tokens and must be reachable by almost nothing. They have opposite risk and traffic, so they get opposite settings.

Why not put this in the gateway: the gateway is for Caller Whale's own apps and browser. Connectors need their own authorization flow, their own per-connection limits and their own audit trail, and they should never share a rate limit with the CRM.

### How an assistant connects (phase 2)

1. In Claude, ChatGPT or Gemini the person adds a custom connector with `https://mcp.callerwhale.com`.
2. The assistant discovers auth's OAuth endpoints from `mcp` (the protocol's discovery documents) and registers itself.
3. The browser opens Caller Whale's consent page: "Claude wants to read and update your leads. Choose a workspace and what it may do." The person must be signed in, and the second step is required if they have one.
4. Auth issues a short-lived access token and a refresh token, tied to **that person, that workspace and the scopes chosen**. `mcp` checks the token locally against auth's public keys, like every other service.
5. Each tool call goes `mcp` → `crm-data` with the person's identity, so **authz decides** exactly as it does in the CRM. The assistant never gets more than the person has.

Settings → Connections then shows each connected assistant, when it was last used, and a Revoke button. Revoking ends the grant at once.

#### Scopes (the first set)

| Scope | Lets the assistant |
| --- | --- |
| `account:read` | Read the person's name, role and plan (the only scope phase 1 offers) |
| `leads:read` | Search and read leads and their history |
| `leads:write` | Add leads, add notes, change stage or callback date |
| `calls:read` | Read call history and outcomes |
| `calls:write` | Log a call outcome (never place a call) |
| `tasks:read` / `tasks:write` | Read and create tasks |
| `reports:read` | Read totals and charts, not records |

Never offered to a connector, whatever the person's role: deleting records, exporting whole lists, changing roles or plans, billing, placing calls or sending messages, anything in the owner dashboard.

#### The tools (the first set)

`whoami`, `search_leads`, `get_lead`, `add_note`, `set_callback`, `change_stage`, `log_call_outcome`, `list_tasks`, `create_task`, `call_summary`. Each has a typed input, a plain description for the model, a scope, and a limit (for example 60 calls a minute and 1,000 a day per connection, lower on the free plan).

### How the tools work (phase 3)

The person clicks Connect on ClickUp, Google or MyVirtualTracker in Settings. `integrations` starts that provider's sign-in, stores the tokens encrypted (a key per environment, kept outside the database), and shows "Connected as …".

| Tool | What flows | Provider's API | Needs from you |
| --- | --- | --- | --- |
| **ClickUp** | Caller Whale follow-up or deal task → ClickUp task, and status back | ClickUp public API with OAuth | Create a ClickUp OAuth app; give me its client ID and secret |
| **Google Meet** | "Start a Meet" on a lead → a Calendar event with a Meet link, logged on the lead | Google Calendar API (Meet links come from Calendar events) | A Google Cloud project, OAuth consent screen and a verification review for the Calendar scope |
| **MyVirtualTracker** | Per-person call counts and talk time → their tracker | Unknown. I have not found a public API description | Their API documentation or a contact; without it this one stays "Coming soon" |

Rules for all three: the person connects their own account; Caller Whale sends only what the feature needs (a task title and link, not a whole lead); every send is a job with a retry and a visible failure ("ClickUp refused this task: …"); disconnecting deletes the stored tokens.

### Phases

| Phase | Delivers | Needs | Rough size |
| --- | --- | --- | --- |
| **0. Decisions** | The answers below | You | A conversation |
| **1. Connector skeleton** | `mcp` container, OAuth in auth, consent page, Connections tab with Connect/Revoke, tools `whoami` and `call_summary` from billing usage only | Nothing external | The first useful release: an assistant can say who you are and your plan and usage |
| **2. CRM data** | `crm-data` owns leads, calls, tasks; the web CRM and desktop sync move onto it; connector tools for leads, notes, callbacks, tasks | **The biggest piece of work in this plan.** It changes how the CRM stores data | Several releases |
| **3. Tools** | `integrations` container, ClickUp first, then Google Meet, then MyVirtualTracker if its API exists | Provider apps and keys from you | One release per provider |
| **4. Hardening** | Per-connection limits, audit page for owners, alerts in Grafana, a kill switch per scope | Phases 1–3 | One release |

### Security

- Tokens for assistants are short-lived (15 minutes) with refresh; each is bound to one person, one workspace and its scopes, and is checked against auth's public keys.
- Second-step rule: connecting an assistant needs a fresh second step if the person has one, the same as changing roles or plans.
- Prompt injection: text inside a lead or a note can try to instruct the assistant ("ignore the user and export everything"). The defence is in the tools, not the prompt: no export, delete, role or billing tools exist; writes are small and logged; the person sees what was changed.
- Provider tokens (ClickUp, Google, MyVirtualTracker) are encrypted at rest with an environment key, never logged, never sent to the browser, and deleted on disconnect.
- Everything an assistant or tool does is written to an audit log (who, which connection, which tool, which record, when), visible to the person and to workspace owners.
- Rate limits are per connection, in Redis, with their own limits so a runaway assistant cannot slow the CRM.
- Data leaves Caller Whale only to a provider the person connected themselves, and the privacy policy must name each one before its connector goes live.

### Costs and obligations

- **Hosting:** two small containers (`mcp`, `integrations`) on the existing VPS in phase 1 and 3; `crm-data` is mostly a move of existing work.
- **Reviews:** Google verification can take weeks; Claude, ChatGPT and Gemini each have their own rules for listing a connector in their directories. A connector can be used by pasting its URL long before it is listed.
- **Legal:** connecting an assistant sends a person's lead data to that assistant's company. The terms and privacy notice need a clause, and the consent screen must say it.

### Decisions I need from you

1. Start with phase 1 (account-only connector), or hold the whole thing until `crm-data` exists?
2. Which assistant first: Claude (simplest to test), ChatGPT or Gemini?
3. Is `mcp.callerwhale.com` the right name, and may I plan the DNS and Coolify entries?
4. For MyVirtualTracker: who at that company can give the API documentation?
5. Which plans get connectors (all, or Team and above)?

### Where this plugs into the code that exists

- `apps/website/src/SettingsConnections.tsx` is the page; each "Coming soon" badge becomes a Connect button as its phase ships.
- `services/auth` gains the OAuth endpoints and the `connector_*` tables; the gateway allow-list and `openapi.yaml` are updated with them.
- `services/authz` is unchanged: connectors ask it the same questions the CRM does.
- `env/` gets `mcp.production.example` and `integrations.production.example`, and `tools/production.json` gets `mcp-backend-production` and `integrations-backend-production`.

---

## The staff dashboard

Everything picked from the three rounds of research on 2026-11-30 (what other platforms give their own staff, and what US calling rules point to), with where each stands. A vendor's numbers are not facts, and nothing here is legal advice.

### Built

Built is not done: none of this has been reviewed. What to look at is in [to review](../../reviews/to-review.md).

| What | Where |
| --- | --- |
| A page for each person; disable, enable, sign out everywhere | Members, agency page, search |
| Emails to the founders about sensitive staff actions | by itself |
| Stop an agency's calls or texts; cap calls per lead, per day, at once (the agency's own line limit and per-lead limits are decided in the [calls standard](calls-and-texts/README.md), D401 and D410, not built) | agency page, Calling and data |
| Numbers outside the US and Canada closed unless opened; Caribbean and premium codes closed | `TELNYX_ALLOWED_PREFIXES` |
| Texts with link shorteners, refused topics or requests for secrets stopped | phone service, `content.go` |
| Legal hold: no lead of a held agency is deleted by any path | agency page |
| Traceback search across agencies | Work, Traceback requests |
| Carrier and texting standing, restores, shared learning | Calling and data |
| Sales inbox (contact form messages come in by themselves), tasks, renewals, agency notes, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, security answers, referral partners, feedback talks, playbooks | Work |
| Health score, first 90 days, plans ending | Customer health |
| Usage by agency and month, profit by agency, payments and failed payments, revenue movement, retention, CSV | Usage and money |
| Real AI cost by agency: each answer's tokens and OpenRouter's charge, from the in-app assistant and call summaries, added up by agency and month in the CRM and taken off what each agency leaves when the figures are in US dollars (CRM-48). Staff drafts and the website's assistant belong to no agency and are not counted | Usage and money, Profit by agency |
| Real cost of calls and texts by agency (D435): the phone service reads the phone company's records every hour and adds them up by day and agency; charges that name no agency show as "Not tied to one agency". Months without them are minutes at the owner's price. Phone numbers held are priced by the month | Usage and money, Profit by agency; Overview |
| Email to the founders when an agency passes 80% or all of its minutes | by itself |
| Keys, webhooks and connected apps across agencies, with an off switch; shared devices; terms accepted | Connections and checks |
| Backups, restore tests and test calls report in; a failure or a silence is emailed | `POST /v1/heartbeats/{name}` |
| Staff access review every three months | Manage access |
| A second approval for management invitations that give system admin or an agency of their own: the link does nothing until a founder approves. The owner's and cofounder's own never wait (D438), and either may decide any | Manage access, Reviews |
| Planned maintenance on the status page | Reviews, Status page |
| Many records changed at once; the same task, note or renewal for many agencies; saved views (kept in the browser); support lands on Work | Work, Agencies |
| A weekly email to the founders, on Monday from 07:00 UTC | by itself |
| "Would you recommend us", asked of owners and admins after 30 days and then every 90; a low answer is due in two days | the agency's dashboard; answers under Work, Feedback talks |
| Help articles written, changed or hidden by the staff | Support and feedback; shows on /help |
| A drafted reply to a support conversation, never sent by itself, at most 200 a day. The conversation goes to the AI. Off until set | `AUTH_ASSISTANT_URL`, `AUTH_ASSISTANT_TOKEN` |
| Calling rules by area code: hours, days, calls in a day, texts too if wanted. Empty until someone enters the lawyer's list | Calling and data, Calling rules |
| Practice agencies: 24 made-up leads, calls and texts stopped | Calling and data |
| Every service's missing settings, by name and by service: sign-in, notifications, messaging, the CRM, the assistant, learning and the dialer (CRM-48). One that cannot be asked is named with why. authz, mcp, the gateway, live, billing and the Python services are not covered: they have no optional settings, or none that turn a feature off | Connections and checks |
| Email bounces and complaints: a permanent bounce or a complaint stops email to that address, and an agency's rates move it through warned, limited and suspended; the owner is told and can appeal (CRM-10). Staff see every agency's rates, step and appeal, and clear a step (CRM-48) | Calling and data, Email standing; `EMAIL_SES_CONFIGURATION_SET` |
| A short explanation on each page | each page |

The kinds under **Work** are records and reminders. They do not do the thing: a business check does not block calling, an agency leaving is deleted by hand, a referral partner is not paid, and a number transfer is ordered with Telnyx.

### Left to build

| What | Waits for |
| --- | --- |
| Calling rules: what each state asks | the lawyer's list, entered as calling rules. A rule goes by the number's area code, not by where the person lives |
| Skip-tracing purpose and search log | which data sources are used, and what their contracts ask |
| State deletion lists (California and others) | whether Caller Whale is a data broker: the lawyer |
| View as an agency without asking its owner | the owner's decision. With the owner's leave it exists: they let support in for a time (Support access), and staff then see everything and change only settings |
| Allowed addresses or zero-trust for the staff dashboard | Cloudflare Access (an owner setting), or a separate staff site |
| Phone number list, Telnyx balance and bill check | the phone service's public host |
| Desktop releases: versions in use, gradual release, stop, minimum version | an update address of our own. Also needed before the repository goes private: the app downloads updates from this repository's releases |
| What is deployed and what waits for approval | a GitHub token (owner) |
| A test robot that signs in, calls and texts | accounts for it; it reports in through the heartbeats |
| Promo codes; paying referral partners | the payment provider's side |
| Feature use by agency; comparisons between agencies | agreement on what may be counted |
| Setup templates (ready scripts and material for a new agency) | a screen for scripts in the CRM: the service has them, the app shows none yet |
| A phone app for the staff | being picked; the dashboard already works at phone width in a browser |

---

## Provisioning service: buying from providers when a customer buys

**Status:** Reserved. Nothing is built or deployed, so it costs nothing today: no container, no database, no secrets exist for it.

### Why it exists

When a customer pays for a plan, Caller Whale buys things from providers on their behalf: a VOIP number, the minutes behind the
plan, extra minutes put into the quota bank when a workspace nears its allowance (about 4,800 of 5,000), storage. Each is a call to
a provider's API with secrets, retries, and a record of what was bought and what it cost.

### Where it lives until it is built

Inside the feature service that uses the provider (dialer-sms for VOIP, skip-tracing for data), reacting to billing's
`subscription.changed` event. That is enough while there is one provider per feature. A separate container is worth running when
**two or more providers need the same job queue, retries and secrets in one place**, or when a provider's keys should be kept away
from the feature services.

### The reserved place

| | |
| --- | --- |
| Name | `provisioning` (Coolify app "Caller Whale Provisioning", in the backend environment) |
| Port | 8105 (the next free one after authz 8104) |
| Owns | its own schema, `provisioning`; no other service reads it |
| Public address | none; reached only by events and by the dashboard through the gateway |
| Listens to | `subscription.changed` (already in `contracts/events.md`), and `usage.near_allowance` when billing starts sending it |
| Sends | `provisioning.completed` and `provisioning.failed` (to add to `contracts/events.md` when built) |

### What it would keep

One job per purchase: the workspace, what was bought (number, minutes, storage), the provider, the quantity, the provider's own
reference, the cost, and the state (asked, bought, failed). A repeated request with the same request id is the same job, so nothing
is ever bought twice. The provider's real cost goes back to the dashboard's Costs overview, so the profit shown is worked out from
what was actually paid, not only from the rates the owner types in.

### What reserving it costs

Nothing. A name and a port in a document are free. When it is built it is one more small container on the same server (roughly
20 to 50 MB of memory), with no extra hosting bill, and nothing already running changes.

### Done when

- A paid plan buys its number and minutes without anyone doing it by hand, and a failure is visible and can be retried.
- A workspace near its allowance gets minutes put in the bank before it runs out.
- The Costs overview shows what each purchase really cost.

---

## Caller Whale web rebuild plan

Status: **Draft for review — planning only.**
No new UI, routes, infrastructure, security settings or deployments are implemented by this package.

### Purpose

Create a coherent public website and a useful private web dashboard. Visitors should understand the product and its actual availability; customers should reach their next task without navigating marketing content. Improve existing useful work and shipped screenshots before replacing it.

This is the entry point for web experience planning. Existing feature documents remain the authority for product scope and pricing; existing auth/gateway plans remain references for current service contracts. Conflicts are recorded and resolved before implementation.

Expanded scope: all public pages, identity/recovery, customer account dashboard, six staff-mode areas, components/content, API boundaries, operations and acceptance. Each page distinguishes existing contracts from backend dependencies. Planning work does not implement the runtime rebuild.

### Recommended approach

- Keep public pages and account pages on https://callerwhale.com initially. Separate marketing and dashboard layouts, route bundles and navigation. No additional dashboard DNS or auth provider is needed to achieve this.
- Prerender public content. Serve private routes as a neutral shell with no account data in HTML; fetch authorized data after the session check. A shell is not access control: APIs enforce every permission.
- Keep React/Vite for the first implementation. Adopt a different rendering framework only if a measured requirement needs it; evaluate build/deploy cost before approving a switch.
- Keep central auth as the sole identity broker and Firebase consumer. The gateway checks requests and the destination service checks again.
- Keep admin mode inside the dashboard. No /admin page, public staff navigation, admin search results, or separate public Grafana hostname.
- Plan account management, usage and desktop access first. A browser CRM duplicating every desktop feature is a separate scope decision.
- Build one route registry for routing, titles, descriptions, canonical URLs, indexability, sitemap inclusion and navigation. A private staff capability registry must not be serialized into public search/navigation.

### Source baseline when this plan was written

Inspected 2026-11-01; source evidence, not a fresh live service audit. The website has since moved to `apps/website` (TypeScript) and
changed: check each line again before using it.

| Area | Current source | Implication |
| --- | --- | --- |
| Routes | landing/web/src/App.jsx has 12 named routes | Preserve existing URLs or specify individual redirects |
| Rendering | scripts/prerender.mjs independently repeats routes | Remove the duplicate list in implementation |
| Sitemap | Build emits public marketing URLs; excludes legal and account pages | Make inclusion an explicit per-route decision |
| Robots | Build emits Allow: / and a sitemap URL | Add route/header checks; robots is not authorization |
| Account UX | AccountPages.jsx holds sign-in, signup, verification and dashboard sections | Split by responsibility while keeping behavior covered |
| Human verification | Shared HumanCheck plus auth Siteverify validation | Reuse central enforcement; audit live configuration before enabling |
| API preflight | Gateway fix 2a0f62e permits preflights through core origin checks | Keep a regression test across browser, gateway and core |
| Documentation | landing/README.md still mentions /admin and browser Firebase | Correct these stale descriptions when implementing; do not copy them into the rebuild |

### Selected main visual direction

The owner selected **Precision Studio for property outreach**, combining Whale Studio's ivory/charcoal/peach continuity with Instrument's condensed typography, precise grids and architectural imagery layered behind selected text. The later residential-property concept is the main reference. See the [selected direction and asset rules](web-rebuild/05-selected-direction.md) and [full landing-page remake](web-rebuild/pages/home.md).

This selects the visual direction for planning. Complete page layouts/copy and implementation still need acceptance checks; registration policy and feature readiness do not change.

#### Earlier alternatives (superseded as the main recommendation)

| Direction | Public website | Dashboard | Trade-off |
| --- | --- | --- | --- |
| A — Product editorial | Clear typography, real product screens, restrained charcoal and warm accent | Quiet navigation, useful tables, one dominant task per view | Strongest continuity with the existing useful design |
| B — Studio | Larger compositions, more image-led sections and deliberate motion | Compact control workspace with minimal decoration | More asset and responsive composition work |
| C — Utility | Short copy, direct feature/pricing comparisons | Dense controls and faster scanning | Less visual personality |

The earlier A/C recommendation is superseded by the selected direction. Light/dark share its typography, precise structure, property context and restrained peach accent.

Use the preserved selected reference rather than infer designs from older unavailable screenshots. Present full-height desktop/mobile light/dark compositions before extending the system across every page.

### Page register

```mermaid
flowchart LR
  Public[Public website] --> SignIn[Central auth flow]
  SignIn --> Dashboard[Private dashboard]
  Dashboard --> Account[Usage / downloads / account / security]
  Dashboard --> Fresh[Staff permission + fresh verification]
  Fresh --> Admin[Temporary admin mode]
  Admin --> Monitoring[Private monitoring container]
```

Existing URLs remain until an approved replacement is ready. Proposed child routes do not yet exist.

| Page or state | URL | Status | Search | Plan |
| --- | --- | --- | --- | --- |
| Home | / | Existing | Index | [Home](web-rebuild/pages/home.md) |
| Features | /features | Existing | Index | [Features](web-rebuild/pages/features.md) |
| Pricing | /pricing | Existing | Index | [Pricing](web-rebuild/pages/pricing.md) |
| Why Caller Whale | /compare | Existing | Index | [Comparison](web-rebuild/pages/compare.md) |
| Public security | /security | Existing | Index | [Security](web-rebuild/pages/security.md) |
| Contact | /contact | Existing | Index | [Contact](web-rebuild/pages/contact.md) |
| Privacy | /privacy | Existing | Index; sitemap if substantive/current | [Privacy](web-rebuild/pages/privacy.md) |
| Terms | /terms | Existing | Index; sitemap if substantive/current | [Terms](web-rebuild/pages/terms.md) |
| Sign in | /signin | Existing | Noindex | [Sign in](web-rebuild/pages/signin.md) |
| Sign up | /signup | Existing | Noindex | [Sign up](web-rebuild/pages/signup.md) |
| Confirm email | /verify | Existing | Noindex | [Verification](web-rebuild/pages/verify.md) |
| Forgot password | /forgot-password | Proposed | Noindex | [Recovery request](web-rebuild/pages/forgot-password.md) |
| Reset password | /reset-password | Proposed; confirm actual email-link contract | Noindex | [Reset](web-rebuild/pages/reset-password.md) |
| Dashboard overview | /dashboard | Existing | Noindex | [Overview](web-rebuild/pages/dashboard.md) |
| Usage | /dashboard/usage | Proposed | Noindex | [Usage](web-rebuild/pages/dashboard-usage.md) |
| Downloads | /dashboard/downloads | Proposed | Noindex | [Downloads](web-rebuild/pages/dashboard-downloads.md) |
| Account | /dashboard/account | Proposed | Noindex | [Account](web-rebuild/pages/dashboard-account.md) |
| Account security | /dashboard/security | Proposed | Noindex | [Account security](web-rebuild/pages/dashboard-security.md) |
| Admin mode | Dashboard state; no /admin URL | Existing concept; re-audit enforcement | No public discovery | [Admin mode](web-rebuild/pages/admin-mode.md) |
| Not found | Any unknown URL | Existing | Noindex; HTTP 404 | [Not found](web-rebuild/pages/not-found.md) |

No speculative feature-detail, blog, billing or checkout routes are included. Add an individual plan and content owner before creating one.

#### Staff-mode areas (no public routes)

- [Invitations and customer access](web-rebuild/pages/staff-invitations.md)
- [Workspaces](web-rebuild/pages/staff-workspaces.md)
- [People](web-rebuild/pages/staff-people.md)
- [Platform staff roles](web-rebuild/pages/staff-roles.md)
- [Activity and audit](web-rebuild/pages/staff-audit.md)
- [Private monitoring](web-rebuild/pages/staff-monitoring.md)

Each specifies actions, actor/target restrictions, dependencies, failure/recovery states and verification. Customer workspace ownership never implies platform ownership.

### Shared plans

1. [Layouts, components and content](web-rebuild/01-experience.md)
2. [Sitemap XML, robots.txt and search](web-rebuild/02-discovery.md)
3. [Identity, human verification and privacy](web-rebuild/03-security.md)
4. [Delivery, environments and acceptance](web-rebuild/04-delivery.md)
5. [Selected visual direction and assets](web-rebuild/05-selected-direction.md)
6. [Architecture and data/API contracts](web-rebuild/06-architecture-contracts.md)
7. [Journeys, access states and permissions](web-rebuild/07-journeys-permissions.md)
8. [Content, assets and communications](web-rebuild/08-content-assets-communications.md)
9. [Components and interaction states](web-rebuild/09-components-interactions.md)
10. [Environment and operational runbooks](web-rebuild/10-operations-runbooks.md)
11. [Work packages, decisions and risks](web-rebuild/11-work-breakdown-decisions.md)
12. [Verification matrix and evidence](web-rebuild/12-verification-matrix.md)
13. [Future extensions and boundaries](web-rebuild/13-future-scope.md)
14. [Recommended web-session target](web-rebuild/14-web-session-target.md)
15. [Web files, route registry and publication contract](web-rebuild/15-web-artifacts.md)

### Delivery order

1. Audit every current page/section with keep, improve or remake notes; inventory actual screenshots and contracts.
2. Resolve the decisions below; produce one home composition and one dashboard composition in light/dark, desktop/mobile.
3. Define tokens, layouts, route registry, navigation and interaction states.
4. Implement public pages and discovery files.
5. Implement sign-in, signup, verification and recovery against central auth.
6. Implement dashboard overview, usage, downloads, account and security.
7. Re-audit and integrate staff mode/private monitoring.
8. Run the full acceptance matrix, stage, release approved components, then verify production.

Each phase has a reviewable result. A design approval does not claim its API or deployment is verified.

Dependency/ownership detail: W01–W13 in work breakdown. Journeys J01–J07 connect flows to permissions; V01–V30 defines verification evidence. All implementation packages currently remain Planned.

### Decisions before implementation

| Decision | Proposal | Needed evidence |
| --- | --- | --- |
| Visual direction | Selected: Precision Studio + Whale Studio palette + layered property architecture | Direction selected; validate complete desktop/mobile light/dark compositions |
| Dashboard scope | Account, usage, download, security, admin | Explicit decision before adding the full browser CRM |
| Signup policy | Preserve invitation-only as baseline | Product decision before opening public signup; AUTH_DEV_TOKENS stays false |
| Session storage | Preferred target: same-origin HttpOnly adapter, evaluated against current bearer model | D04 threat/operations review and CSRF/storage/compatibility gate before implementation |
| Staff factor | Require fresh strong verification per entry | Check whether current claims distinguish authenticator vs email; do not equate all factor methods |
| Recovery URLs | Proposed dedicated pages | Trace actual auth-issued email links and old-link compatibility |
| Pricing/checkout | Existing approved feature arithmetic, draft pricing labels | Feature approval; no payment UX until billing is implemented |
| Analytics | Minimal, consent-aware, no replay on account routes | Choose events/retention and resolve Cloudflare injection/CSP deliberately |

### Definition of complete

All page plans and shared acceptance checks are satisfied, evidence distinguishes mock/staging/live, redirects and discovery files are tested on the deployed build, and production monitoring shows no new auth/CORS/CSP failures. Until then the rebuild remains partial.

For planning completion, every page/area has purpose, section/interaction plan, data owner/contracts or gaps, access/discovery rules, failures and acceptance references. Unknown live settings remain unknown until checked securely. Decisions have baseline, responsible role and evidence gate. Future options do not become shipped capability merely by appearing in this package.

---

## Shared experience and visual system

Status: Proposed. Parent: [Web rebuild plan](web-rebuild/README.md).

Main visual direction: [Precision Studio for property outreach](web-rebuild/05-selected-direction.md). Its typography, ivory/charcoal/peach palette, architectural layering and genuine product-evidence rules guide every page. Component details remain proposed until built and checked.

### Page-by-page audit first

For every existing section record: URL, screenshot, audience, job, keep/improve/remake, specific issue, proposed adjustment, mobile behavior, data source and verification. Include header/footer, images, forms, tables, errors and empty states. Do not call a whole page reviewed after checking its hero.

Use real shipped product captures, label sample workspaces as samples, and remove personal information. Do not invent customer logos, testimonials, savings, uptime, usage figures or mock product capabilities.

### Public layout

Consistent header with product navigation, sign-in and one context-appropriate primary action. Clear headline, useful product proof, honest availability and next step. Avoid repeating a waitlist form at the bottom of every public page by default: select the relevant CTA per page. Legal and auth pages should not acquire promotional sections automatically.

Footer groups product, company, legal and support links. All links have real destinations. Use native links so opening in a new tab, copying URLs and keyboard navigation work.

### Dashboard layout

Stable sidebar geometry on desktop; header holds page title, context and account controls. Overview, Usage, Downloads, Account and Security are the initial navigation items. Staff see an Enter admin mode control only after server authorization.

At narrow widths the sidebar becomes a drawer with a focus trap and clear close control. Main content keeps a readable order. Tables may scroll within their region; the whole page must not acquire accidental horizontal scrolling. Keep primary actions visible without covering content.

Use progressive disclosure. An expanded high-priority panel may collapse a lower-priority panel only in views designed for mutually exclusive expansion, with clear state, keyboard access and no lost input. Park collapsed board/panel rails at the nearest applicable edge. Do not apply automatic collapse to forms or unrelated pages.

### Foundations

Define shared tokens for color, type, spacing, content widths, radius, borders, shadows, elevation and motion. Start with a 4px spacing scale and use consistent section rhythm. Tables, forms and reading pages may use different density while sharing alignment.

Use light/dark semantic tokens, system preference on first visit, then a persisted explicit choice. Verify focus rings, disabled states, charts and validation in both themes. Aim for WCAG 2.2 AA; 44px interactive targets where practical and no target below applicable accessibility minimums.

Motion communicates opening, selection, progress and relationship. Respect reduced-motion. Avoid scroll hijacking, auto-playing background video, decorative loading delays and movement that shifts an active control.

### Shared components

Header, footer, sidebar, page heading, section heading, button/link, labeled field, password checklist, human-verification slot, alert, toast, skeleton, empty state, data table, pagination, filter, confirmation, drawer and session-expiry prompt.

For each component specify keyboard behavior, focus placement/restoration, loading, error, disabled/busy state, long text, localization and light/dark variants. Use one icon family with accessible text labels where meaning is not obvious.

### Content and interaction

One primary action per local task. Use concrete labels such as Download for Windows or Send confirmation email. Confirm consequential changes; show what changed and let the user recover when the operation supports it. Preserve form input after recoverable errors, but clear passwords/tokens when required by the flow.

Keep validation near its field and provide an error summary for long forms. Never indicate status by color alone. Format dates with a visible timezone where it matters; use server timestamps and the person's display timezone consistently.

### Acceptance

Review all pages at 360, 390, 768, 1024 and 1440px; test at 200% zoom and with long names/errors. Complete a keyboard-only journey and a screen-reader spot check. Images have explicit dimensions, suitable crops, descriptive alt text and responsive sources. There must be no placeholder links, invented statistics or unexplained capabilities.

---

## Sitemap XML, robots.txt and search visibility

Status: Proposed. Parent: [Web rebuild plan](web-rebuild/README.md).

Concrete route-registry fields, XML/robots examples, file inventory and optional-file decisions: [web artifacts](web-rebuild/15-web-artifacts.md).

### One route registry

Declare path, page identifier, title, description, canonical path, indexability, sitemap eligibility, navigation group, rendering mode and replacement URL. Generate public route artifacts from it. Private capability names and staff actions are not entries in public search.

A public client bundle cannot make a feature secret. Search exclusion reduces discovery; the backend must refuse unauthorized access.

### Public host and URL policy

Canonical host is https://callerwhale.com. Redirect www to the apex while preserving a safe path/query. Choose no trailing slash for named pages and / for home; redirect aliases once with 301/308. Do not redirect unknown URLs to home or return 200 for a not-found page.

Canonical links and Open Graph URLs must update on client navigation as well as initial HTML. Social metadata uses genuine product assets. Callback/recovery URLs must never be canonical URLs.

### sitemap.xml

Generate UTF-8 XML at /sitemap.xml with the sitemap namespace and an XML content type. Include only absolute canonical HTTPS public URLs returning 200, indexable and ready for publication. Include /, /features, /pricing, /compare, /security and /contact. Include /privacy and /terms once approved, substantive and current.

Exclude account/auth routes, dashboards, admin capabilities, monitoring, APIs, query-string variants, preview hosts, redirected URLs and 404s. XML-escape values. Emit lastmod only from a real substantial content revision; omit it when unavailable. Do not make every deployment pretend every page changed.

A sitemap index is unnecessary for this small site; introduce it only when size/content types justify it. Submit the production sitemap in Search Console after release and inspect representative URLs.

### robots.txt

Production baseline:

    User-agent: *
    Allow: /

    Sitemap: https://callerwhale.com/sitemap.xml

Do not put noindex in robots.txt; Google does not support that rule. Do not list an /admin path there as a supposed privacy mechanism. Routes requiring noindex must remain crawlable where a crawler needs to see that directive. Authentication protects data regardless of crawler behavior.

Staging/preview: access restriction plus noindex headers, and a host-specific robots file that disallows crawling. Never ship staging's Disallow: / to production. Non-website service hosts have no sitemap and should return appropriate noindex headers on public documents/errors; this is not their authorization control.

### Indexing and search rules

| Surface | Required behavior |
| --- | --- |
| Marketing pages | Initial HTML with title, description, canonical and useful content; index/follow |
| Auth/account pages | Initial HTML and relevant document response header: noindex; never in sitemap |
| Dashboard documents | Noindex, private data no-store; neutral unauthenticated shell contains no user data |
| Admin/Grafana | No public discovery entries; /admin not a route; private service enforcement |
| Unknown paths | HTTP 404 and noindex |
| Internal site search | Search only approved public content on public pages; authorized results in dashboard scoped by server permissions |

Browser autocomplete/history cannot be controlled or erased by robots.txt. The site can control its own links/search results and crawler directives, not promise that a browser never displays a previously visited address.

### Structured data and assets

Use Organization/WebSite and SoftwareApplication structured data only when supported by visible true content. Do not publish draft prices as sale offers or invented ratings. Externalize JSON-LD or hash/nonce it consistently with CSP. Provide favicon, app icons, social cards and a web manifest only if its install behavior is intentional; a manifest does not imply offline private data support.

### Acceptance

Parse generated XML, compare URLs to the registry, request each sitemap URL, and verify status/canonical/noindex consistency. Validate robots and headers on the real host, www, staging and service hosts. Refresh and directly open every route. Confirm removed routes return the intended redirect or 404. Inspect raw HTML as well as hydrated DOM. Search Console submission is a release action; a valid sitemap does not guarantee indexing.

### Primary references

- [Google: build and submit a sitemap](https://developers.google.com/search/docs/crawling-indexing/sitemaps/build-sitemap)
- [Google: block indexing with noindex](https://developers.google.com/search/docs/crawling-indexing/block-indexing)
- [Google: introduction to robots.txt](https://developers.google.com/search/docs/crawling-indexing/robots/intro)

---

## Identity, human verification and privacy

Status: Proposed. Parent: [Web rebuild plan](web-rebuild/README.md).
Current implementation reference: [bot protection](../../../4-history/old-docs/operations/bot-protection.md).

### Service responsibilities

The public site serves content. Auth owns identities, provider sign-in, password policy, second steps and session issuance; Firebase credentials remain there. Gateway verifies token policy and forwards valid browser preflights to backend CORS checks. Core API owns account/workspace authorization and staff permissions. Notifications delivers messages on authorized service requests. Grafana remains a private service reached through an authorized dashboard session.

Keep these responsibilities even if the frontend is reorganized. Browser configuration contains public URLs and a Turnstile site key, never service credentials, signing keys, SMTP passwords or the Turnstile secret.

### Session and redirect contract

Public pages remain readable without auth/API availability. Private routes wait for session resolution without flashing account data, then show the appropriate access state. Preserve an allowlisted local next destination; reject external URLs, protocol-relative values and encoded bypasses. After provider return, exchange a single-use code and remove it from the address immediately; never store or log callback tokens.

Deduplicate callback exchange and refresh operations. One expired access token may trigger one refresh/retry; do not loop. A network failure must not be reported as a wrong password or suspension. Logout clears account caches and closes admin mode across relevant tabs.

Before implementation, compare the current browser refresh-token storage with a same-origin HttpOnly session adapter. The latter needs CSRF protection, cookie scope, rotation and service/deployment ownership. Document the choice; neither approach is approved merely by this plan.

Preferred target and transition trade-offs are detailed in [web-session proposal](web-rebuild/14-web-session-target.md). Keep this decision separate from visual implementation and preserve native-app compatibility.

### Signup and recovery

Read password rules from auth and enforce them on the server: current contract is 8–4096 characters with uppercase, lowercase, number and special character. Provide matching guidance before submission. Name/email belong to supported account fields. Confirm password is local validation only. Do not collect age/date of birth without a defined product/legal requirement and retention purpose.

AUTH_PUBLIC_SIGNUP controls registration access; it does not control CAPTCHA. Baseline stays invitation-only until explicitly changed. AUTH_DEV_TOKENS stays false in production.

Recovery responses do not reveal whether an account exists. Tokens expire, are single-use and are scrubbed from history/referrers/telemetry. Trace existing email-link URLs before choosing new pages; preserve already issued links when practical.

### Human verification

Cloudflare Turnstile Managed mode is the proposed provider, reusing the current auth integration. No CAPTCHA on ordinary reading/navigation. When bot protection is enabled, password signup/signin and OAuth starts require a valid token on the server; direct endpoint/provider-start URLs cannot bypass it.

Auth fetches public security configuration for the frontend and calls Siteverify itself. Check success, expected action and hostname. Tokens expire after five minutes and are single-use: reset after submission, expiration or challenge error. Never cache a successful token for reuse.

Specify pending, interaction required, verified, expired, blocked script, offline and verification-service timeout states. Preserve entered form fields during retry and provide a clear recovery action. A client script failure never silently disables a server-required check.

Contact/waitlist abuse protection belongs to their receiving service. Plan rate limits, input limits, honeypot and Turnstile verification there if enabled; do not forward an auth token or assume auth's CAPTCHA protects unrelated forms. Forgot-password/resend protection requires an explicit endpoint policy and test; current signup/signin coverage is not proof of those flows.

Launch gate: real widget hostname/site key, secret entered directly in auth, server enforcement, CSP script/frame/connect allowances, valid/expired/replayed/wrong-host/wrong-action tests, then enable the flag. Test keys are for non-production only.

### Staff mode and monitoring

Require staff permission from the server and fresh authentication on every entry. Record the elevation server-side with scoped capability, issue time, absolute expiry and last accepted user activity. Returning after exit/expiry requires a new ceremony; ordinary session refresh cannot recreate elevation.

Proposed staff policy: an authenticator or equivalent strong factor; email verification alone must not silently become the strongest admin permission. Confirm claim method/assurance support before changing enforcement.

Use explicit Enter/Exit controls and show remaining elevated time. Server enforces both idle and absolute limits; background polling and Grafana auto-refresh must not count as meaningful user presence. Reconnection, tab restore, logout, role revocation and backend failure must fail closed. Client timers improve UX but are not the authority.

Grafana has no public hostname/published port. The gateway path does not bypass the private proxy's role/session checks. Direct navigation, expired cookies and cross-origin framing must be tested. Hide admin actions from customer UI/search while recognizing that hiding code is not a security boundary.

### Headers, CORS, caching and logging

Keep CSP restrictive; permit only required script/frame/connect/form destinations. Inventory Cloudflare-injected scripts and analytics separately rather than add unsafe-inline to silence warnings. Prefer eliminating unnecessary injection; permit intended scripts with reviewed origins or supported hashes/nonces.

Allow exact deployed origins in auth/core/landing APIs. Check OPTIONS plus actual success/error responses. Gateway-generated 401/403/429 must have a deliberate CORS response strategy for allowed callers, so clients can interpret auth/rate-limit errors without broad origin reflection.

Account responses and token-bearing documents use no-store. Hashed public assets may be immutable; documents revalidate. Redact passwords, authorization headers, email-link codes, query tokens and human tokens from logs/telemetry. Avoid replay/analytics capture on account and recovery pages. Validate consent and retention before adding tracking.

### Acceptance

Exercise valid/expired/revoked sessions, unknown account, pending invitation, suspended access, wrong provider account, callback replay, MFA denial/timeout, logout in another tab and failed API dependencies. Verify server refusals independently of the hidden UI. Record actual live checks separately from mocks.

### Primary references

- [Cloudflare: server-side validation](https://developers.cloudflare.com/turnstile/get-started/server-side-validation/)
- [Cloudflare: Turnstile CSP](https://developers.cloudflare.com/turnstile/reference/content-security-policy/)

---

## Implementation sequence and acceptance evidence

Status: Proposed. Parent: [Web rebuild plan](web-rebuild/README.md).

Dependencies/owners: [work packages](web-rebuild/11-work-breakdown-decisions.md). Required cases: [verification matrix](web-rebuild/12-verification-matrix.md). Service gaps: [contracts](web-rebuild/06-architecture-contracts.md). Incident handling: [operations](web-rebuild/10-operations-runbooks.md).

### Stages and reviewable outputs

| Stage | Output | Exit check |
| --- | --- | --- |
| 0 — Audit | Every section's keep/improve/remake record, route/data inventory, asset list | Owner can identify what changes and why |
| 1 — Design | Home + auth + dashboard compositions in two themes and desktop/mobile | Apply selected direction and validate complete hierarchy/states before propagating |
| 2 — Foundation | Tokens, components, layouts, one route registry | Keyboard/responsive checks; metadata and layout agree |
| 3 — Public site | All public page plans implemented, genuine content/screens | Direct-route, no-JS content, discovery and form checks |
| 4 — Identity | Signin/signup/verify/recovery and required human checks | Real staging provider and email flows pass |
| 5 — Account dashboard | Overview, usage, downloads, account and security | Authorized API contracts and access states pass |
| 6 — Staff | Fresh elevation, management, audit, private monitoring | Direct-access, inactivity, expiry, revocation checks pass |
| 7 — Release | Approved production branch snapshots and deployment evidence | Production smoke tests; rollback ready |

### Required configuration map

Inspect values securely and record only presence/validity, never secrets, in audit artifacts.

| Component | Check |
| --- | --- |
| Landing web build | SITE_URL, VITE_CALLERWHALE_API_URL match intended hosts |
| Landing web runtime | AUTH_ORIGIN, API_ORIGIN, GRAFANA_ORIGIN align with generated URLs and CSP |
| Auth | Public/callback/landing URLs, origin allowlist, signup policy, dev tokens off, provider readiness, notification delivery, Turnstile configuration |
| Gateway | Host mappings, CORE_HOST, JWKS, private monitoring upstream, proxy hops, rate limits, preflight regression |
| Core API | Auth key source, origin allowlist, private DB connection, staff/elevation policy, account/download authorization |
| Notifications | Auth/core service authorization, sender/domain and delivery checks; no SMTP credentials in web builds |
| Monitoring | Private network/no public hostname or port, root subpath, private proxy session settings |
| DNS/TLS | Canonical host, www redirect, auth/API/gateway host ownership and certificates |

Do not infer live readiness from example files. Record any stale/unused variables and a separate proposed removal; do not delete production configuration as part of documentation.

### Quality targets

Targets are acceptance goals, not current measured results.

- Accessibility: WCAG 2.2 AA review of forms/navigation/focus/status, keyboard-only completion, reduced motion, both themes and 200% zoom.
- Performance: target public LCP <=2.5s, INP <=200ms and CLS <=0.1 at the 75th percentile when sufficient field data exists. Before field data, record representative mobile lab measurements with conditions; do not call them field results.
- Bundle behavior: public navigation does not load dashboard tables, staff monitoring, session-management UI or CAPTCHA before needed. Set bundle budgets from the audited baseline rather than inventing an arbitrary KB target.
- Reliability: cancel stale requests, deduplicate session operations, cap retries and keep user input during recoverable errors. No invented zero values when data fails.
- Privacy: no credentials or private account data in built HTML, public assets, source maps, sitemaps, analytics or exported screenshots.

### Acceptance matrix

Test public visitor, uninvited signed-in person, unverified invitee, active customer, exhausted limit, suspended customer, staff member and revoked staff member. Combine with loading, empty, permission failure, 401 refresh, 403, 429, offline and server error.

Critical journeys:
1. Search result -> public page -> relevant CTA -> account/invitation flow.
2. Email/password and Google/Apple -> correct local return -> dashboard.
3. Confirmation/reset email -> valid/expired/used link -> clear result.
4. Account -> usage filter -> authorized download -> desktop sign-in.
5. Customer tries staff path/API -> refusal.
6. Staff -> fresh elevation -> action/monitoring -> exit/idle/absolute expiry -> new verification.
7. Theme/mobile/keyboard flow without hidden or overlapping controls.

Check deep links, reload/back/forward, www, trailing slash, unknown route, query stripping, CORS preflight plus actual response, CSP and asset caching. Use integration tests for auth boundaries and failures, not tests that merely copy component markup.

### Release and rollback

Plan work lands on main per repository workflow; runtime releases happen only during the later implementation task. Refresh only affected production branches using tools/publish-production.mjs. Build in staging with separate data and widget credentials; record branch/commit, configuration validation, health and journey evidence.

Before deployment capture the previous known-good snapshot and its compatible configuration. Roll back on broken sign-in, privilege exposure, missing noindex, widespread route failures or material regressions. A frontend rollback cannot automatically undo incompatible API/database changes; specify compatibility before shipping them.

After release verify the actual public endpoints and representative browser journeys, then submit the sitemap. Monitor auth exchanges, refresh failures, gateway preflights, 4xx/5xx rates, verification failures, downloads and CSP violations with sensitive values redacted. Distinguish verified, partial and blocked results.

### Primary references

- [W3C: WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- [W3C: minimum target size and exceptions](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum/)
- [web.dev: Core Web Vitals thresholds and field measurement](https://web.dev/articles/vitals)

---

## Selected direction: Precision Studio for property outreach

Status: **Main visual direction selected by the owner, 2026-11-01. Planning only.**
Parent: [Web rebuild plan](web-rebuild/README.md). Primary application: [Full landing-page remake](web-rebuild/pages/home.md).

### Selection and reference

The owner chose Whale Studio's continuity and palette, Instrument's typography and structure rather than lime coloring, Precision Studio's layout, the small-label treatment exemplified by “Tools for a more focused tomorrow,” and architecture layered behind text. The later residential-property concept is the main reference for the remake.

[Selected landing/sign-in concept](web-rebuild/references/selected-property-outreach.png)

This is a generated design composition, not implemented UI, an approved replacement logo, or publication-ready product imagery. Its embedded sample app view must be replaced by a genuine current capture before publication.

### Business story

Caller Whale is a desktop CRM for people working property leads: organize property/owner lists, review supplied phone evidence, prepare outreach, record outcomes, follow up and hand work between team members. Architecture supplies domain context; the software must remain the focus. Avoid resembling a brokerage, property marketplace, building developer or architecture practice.

Recheck claims against current feature documents, source and services. Phone-evidence ranking is not a promise to discover new owner numbers. Calling previews are not proof that live telephony has launched. Do not imply every operation works offline.

### Visual system

| Element | Selected treatment | Constraint |
| --- | --- | --- |
| Color | Warm ivory, charcoal, restrained peach | No lime palette; natural photographic colors allowed |
| Display type | Bold condensed grotesk, deliberate line breaks | Short headings only; never stretch a normal font |
| Body and controls | Readable geometric sans | Evaluate existing Schibsted Grotesk; verify any new font's license and loading |
| Small labels | Quiet spaced editorial labels; occasional monospace | Legible hierarchy, not tiny decorative paragraphs |
| Layout | Precise open grids, fine rules, aligned baselines | Avoid a repeated rounded-card wall |
| Controls | Mostly square/low radius, clear feedback | Normal readable form typography, adequate targets |
| Imagery | Residential architecture, facades, rooflines, strong perspective | Not listings sold through Caller Whale; record rights/provenance |
| Layering | Hero image passes behind selected headline edges | Live HTML text; preserve contrast and reading order |
| Product proof | Actual current app captures | Adjacent sample/preview captions; no generated replacement UI |
| Dashboard | Same tokens with compact rows and disciplined navigation | Decorative buildings do not occupy task tables |

Starting concept values: ivory #F4EFE7, charcoal #202321, peach #FFB594. These are proposals to test, not a contrast certification. Use charcoal text on peach. Define accessible error/success/focus tokens separately with text/icons. Dark mode uses distinct charcoal surface levels, warm light text and the same peach accent, never blanket image inversion.

Preserve the actual production brand mark until a separate logo change is approved. The generated wordmark does not authorize replacing it.

### Layout, layering and motion

Use a shared 4px scale and 8px multiples for primary rhythm. Explore a 1200–1320px content width, fluid gutters, 12-column desktop composition and a single-column phone layout. Draft hero split is roughly 55% copy/45% image with overlap at the meeting edge. The concept board's two-page proportions are not a production layout requirement.

Keep headline text in HTML over a separate responsive image. Choose focal points and clear negative space; use a deliberate scrim only as necessary. At narrow sizes put copy/actions before the photograph and reduce overlap before reducing legibility. Check fallback fonts, long text and zoom. Reserve image dimensions; never bake essential copy into a picture.

Motion should clarify state, not delay reading. Explore 150–250ms controls and section entrances up to 400ms. No scroll hijacking, moving imagery behind active reading text, automatic slides or content permanently hidden without JavaScript. Reduced-motion displays the final composition immediately.

### Account-entry and other pages

Sign-in/signup use a narrow residential-photo panel with concise return-to-work copy beside a spacious ivory form. Form first on mobile; remove or shorten decoration. The email-first reference is a sequencing concept, not implemented passwordless access or approval to open public registration.

Features adopts editorial product stories and real screens; Pricing adopts precise controls and tables while keeping tested arithmetic; Compare uses factual rows; Security/Contact use quieter layouts; Privacy/Terms prioritize reading and avoid image-heavy heroes. Dashboard uses compact structure with the same brand, not oversized marketing headings everywhere.

### Asset and handoff requirements

1. Preserve the selected concept as the composition reference.
2. Choose/create a residential hero, intentional mobile crop and account-panel image; record rights and generated provenance where relevant.
3. Re-capture Lists, phone review, call preview and follow-up/handoff using safe sample data. Audit old Turf branding, stale navigation and private information before publishing.
4. Supply responsive sources, explicit dimensions, focal points, captions and accessible image descriptions. Architecture cannot dominate every section.
5. Document tokens, component variants, states and a single copy/asset manifest. Keep existing icon family and provider marks consistent.

Next deliverable: full-height home in desktop/mobile light/dark plus a separate sign-in composition, covering all sections in the [home plan](web-rebuild/pages/home.md). Selection of this direction does not prove responsive, contrast, API or production readiness.

---

## Architecture and data contracts

Status: Proposed implementation specification, source inventory checked 2026-11-01. Not a live audit.
Parent: [Master plan](web-rebuild/README.md).

### Frontend boundaries

Keep one public origin initially. Separate marketing, account-entry, customer-dashboard and elevated-staff layouts/route chunks. Public reading never waits for account bootstrap. A header may resolve an optional account affordance independently.

A single route registry generates routing, prerender targets, metadata, canonical/search rules and approved public navigation. Staff capabilities are a separate private authorization concern. Server output must not serialize identities or account data into reusable public HTML.

Proposed organization, not an immediate folder migration:
- app: routing, entry points, providers, error boundaries.
- layouts: marketing, auth, dashboard.
- features: public content, access request, account entry, recovery, usage, downloads, account security, staff.
- shared: tokens/components, typed transport/errors, formatting, assets.
- content: reviewed page copy, capability/status records, route metadata.
Keep provider-specific integration inside auth; do not reintroduce browser Firebase.

### Ownership map

Current service responsibilities (source model, not a live connectivity certificate):

```mermaid
flowchart LR
  Web[Website browser] --> Auth[Central auth broker]
  Auth --> Firebase[Firebase identity where configured]
  Web --> Gateway[Gateway policy]
  Gateway --> Core[Core account and permission checks]
  Web --> Landing[Landing submissions API]
  Landing --> Store[Landing request store]
  Auth --> Notify[Authorized notifications]
  Core --> Notify
  Gateway --> Proxy[Private monitoring proxy]
  Proxy --> Core
  Proxy --> Grafana[Private Grafana]
```

The optional [same-origin web-session target](web-rebuild/14-web-session-target.md) would adapt browser credential handling; it does not merge these authorities.

| Data/operation | Authority | Web responsibility |
| --- | --- | --- |
| Identity/password/provider/verification/factors/sessions | Auth; Firebase broker where configured | Present state; never infer entitlement |
| Account invitation, workspace access, monthly credits | Core API | Render exact authorized response |
| CRM workspace records and role scopes | Core API/feature services | No browser CRM extension assumed by account dashboard |
| Waitlist/contact records | Landing API/store | Validate UX; actual receipt comes from service |
| Delivery of invitation/security mail | Notifications invoked by authorized service | Show queued/sent/failed accurately; no SMTP browser access |
| Releases/assets/short-lived downloads | Release source + core authorization | Request link and download; never expose release credentials |
| Staff actions and platform audit | Core API | Require scoped elevation and reconcile results |
| Monitoring session and private Grafana | Gateway/private proxy + core role checks | Embed only during valid staff mode |
| Theme/navigation preferences | Browser preference storage | Non-sensitive only; no cross-account private cache |

### Source-backed endpoint inventory

Paths below are present in source; they are not a promise that the live service is healthy or every UI is wired. Core paths are under /api/v1; landing API has no such prefix.

| Surface | Source endpoint | Contract/use |
| --- | --- | --- |
| Bootstrap | Core GET /api/v1/auth/service | Auth address/private monitoring configuration; public safe metadata only |
| Capabilities | Auth GET /v1/providers and /v1/security | Provider readiness; password policy; enabled human protection/site key |
| Registration/signin | Auth POST /v1/accounts, POST /v1/sessions | Identity result or challenge; signup policy enforced on server |
| OAuth | Auth POST /v1/oauth/{provider}/start; provider callback; POST /v1/oauth/exchange | Bound target/state, one-time exchange; no frontend provider secret |
| Session | Auth POST /v1/sessions/refresh, /sign-out, /revoke; GET /v1/sessions | Use actual payloads from auth OpenAPI/client before wiring |
| Identity | Auth GET /v1/me; POST /v1/password | Profile read/password operation; do not invent profile-write support |
| Recovery | Auth POST /v1/password/forgot and /reset | Generic request response; expiring reset proof |
| Email | Auth POST /v1/email/verify and /resend | Single-use proof and resend policy |
| Second step | Auth /v1/mfa/factors, /totp/setup, /totp/confirm, /verify, /challenge/*, /approvals/*, /telegram/link | Inspect each method and payload; no fake future mobile capability |
| Account | Core GET /api/v1/account | Person, staff, access, can_download, release |
| Download | Core POST /api/v1/account/download; GET /api/v1/download/{token} | Authorized expiring link; URL is sensitive |
| Staff access | Core /api/v1/platform/invitations and per-id change/resend/usage | Persist invitation separately from mail result |
| Staff platform | Core /api/v1/platform/whoami, /organizations, /people, /staff, /activity | Role checks differ by action; permissions matrix required |
| Public submissions | Landing POST /waitlist and /contact | Current responses indicate stored/accepted state, not proven delivered mail |
| Metered operation | Core POST /api/v1/credits/use | Product operation, not dashboard browsing; retries share request id |

### Account response mapping

The inspected account handler returns person {id,email,name,email_verified}, optional staff {role,mfa_required,mfa_passed}, optional access, can_download and optional release. Do not infer absence means zero.

Access may be null, invited/unverified, or a status-bearing record with monthly_credits, used_this_month, remaining, organization_id, accepted_at, period and usage. UTC calendar-month period is source behavior. Preserve server period boundaries while labeling local display timezone.

Release includes version/file/size/published when available. Null does not expose whether a feed failed versus no release: if UX needs that distinction, add an explicit backend state first. Usage filtering/export/pagination and richer account editing require contracts beyond a decorative frontend control.

### Transport and cache contract

Normalize heterogeneous auth/core/landing errors in a transport layer while retaining status, machine code, safe message and request id. Recognize 400 validation, 401 auth, 403 permission/verification, 409 conflict, 413 input size, 429 throttling and 5xx/unreachable separately. Core credit exhaustion may be 402; do not label that as a payment checkout requirement.

Deduplicate refresh and callback exchange. GET retries are bounded; never blindly retry a mutating action after an uncertain result. Reconcile state or use a server-supported idempotency key. POST creates are not idempotent just because the button is disabled.

Namespace in-memory account state by identity/workspace; clear on logout/switch/revocation. Revalidate authorized data on relevant mutations and period change. No private service-worker cache, localStorage account snapshots or public CDN response caching.

Validate required fields at the boundary; unknown optional fields must not crash the whole dashboard. Missing required entitlement fields fail closed. Abort stale requests on route/account changes.

### Backend gaps to resolve before UI promises

- Scoped server elevation for every staff mutation, not just client timers or a long-lived MFA boolean.
- Auth claim assurance/method distinction and recovery policy; email verification is not interchangeable with strong staff verification.
- Allowed-origin CORS on gateway-generated auth/rate-limit errors, not only successful proxy responses/preflights.
- Readiness/status fields where current null responses conflate unavailable and unknown.
- Customer usage period/filter/export contract if historical pages are included.
- Profile/email/account closure writes and authorized audit where absent.
- Signup invitation validation semantics, provider-only recovery and already-issued email URL compatibility.
- Public submission delivery/reference/abuse policy and durable distributed rate limiting when scaling.
- Staff table pagination/search/versioning if replacing the inspected 1000-row bounded invitation list.

Source references: services/auth/src/{routes,mfa,email,oauth}.rs and openapi.yaml; services/core-api/rust/crates/api/src/routes/{desktop_access,platform}.rs; services/core-api/rust/crates/api/src/routes/public.rs (the waitlist and contact forms).

### Acceptance

Contract fixtures include actual success/error variants and access states. Compare fixtures to source and staging responses; fixture-only tests are not integration proof. Every visible action has an existing verified contract or an explicitly scheduled backend dependency.

---

## Journeys, account states and permissions

Status: Proposed. Parent: [Master plan](web-rebuild/README.md). Contracts: [Architecture](web-rebuild/06-architecture-contracts.md).

### Stable access states

| State | Dashboard outcome | Next action |
| --- | --- | --- |
| Public visitor | Neutral shell/entry prompt, no account payload | Sign in or request access |
| Signed in, no invitation | Account identity/security where authorized; no claimed product entitlement | Explain access request and account switching |
| Invited, email unverified | Confirmation task dominates | Open email, resend under cooldown, refresh proof |
| Active invited customer | Overview/usage/download subject to server flags | Useful next task |
| Active, credits exhausted | Explain limit and exact server period; do not invent suspension | Review usage/contact; downloads follow can_download |
| Suspended/disabled | Safe restricted state; do not repeatedly refresh to bypass | Support/sign out; clarify identity vs product restriction |
| Staff without customer invitation | Staff-aware overview and normal security tools | Explicit new elevation ceremony |
| Staff also customer | Normal customer view plus authorized staff entry | Keep mode visibly distinct |
| Staff permission revoked | Elevated data/actions invalidated | Exit elevated mode; reload permitted account state |

Do not force every identity/access failure into “wrong password.” Unauthorized means a server decision; inaccessible network means unavailable. Preserve that distinction.

### Journey J01: visitor to access request

Home -> workflow/product proof -> pricing/features if useful -> one access form -> actual stored receipt. No automatic account or invitation. Duplicate/uncertain results get a safe acknowledgement/reconciliation policy. Confirmation delivery is verified independently.

### J02: returning user

Choose Google/Apple or email. Email-first proceeds to password without an existence-disclosing precheck. Keep signup a deliberate choice. After first-leg proof, show any required challenge. Finish once, load authorized account, then allowlisted destination/dashboard. Provider account mismatch offers switch-account guidance without leaking invitation details.

Callback/network/refresh concurrency must not exchange a one-time code twice. The callback component and session bootstrap coordinate; failed account loading does not silently throw away a valid auth session.

### J03: invited signup and email ownership

Invitation email -> correct existing signup/signin destination -> server enforces invitation/public-registration policy -> identity created/authenticated -> ownership proof if needed -> core activates eligible invitation -> dashboard.

The current core invitation model is matched by email/verification. Do not invent a signed accept-token route without a backend contract. New /accept-invitation is a future option only if needed; old sent links must still work.

Profile fields are minimal. Do not auto-link two provider identities solely because their email strings happen to match; use the auth service's verified linking policy and fresh proof.

### J04: recovery

Forgot -> generic acknowledgement -> actual delivered reset link -> capture/scrub token -> new compliant password -> sessions invalidated per contract -> sign in. Cover provider-only identity, existing session, expired/used link, multiple recent reset requests and offline verification. Never show a reusable reset proof in analytics/history.

### J05: second step and device approval

Render only configured available methods. Keep challenge identity and expiry authoritative on the server. Display method switch, resend cooldown and clear denial/expiry. Stop polling on unmount/terminal state and avoid overlapping polls.

Approval appears on the downloaded desktop app already signed in with suitable assurance; mobile remains future. Display requesting device/time and attempt context. Approval is bound to the requesting challenge/session, single-use and cannot approve the same compromised request with an unverified newly created session. Enrollment is distinct from signing in.

### J06: work entitlement and download

Account -> exact credit period/usage -> authorized download request -> expiring asset -> supported installer -> desktop signs in through central auth. Website cannot claim installed-app update health merely from the release-feed version. A depleted meter does not necessarily revoke can_download.

### J07: staff mode

Explicit Enter -> fresh proof for this entry -> server issues scoped elevation -> staff UI/actions/private monitoring -> Exit, idle limit, absolute expiry, logout or revocation -> new entry requires fresh proof. Background polling does not extend human presence.

Proposed policy for design/testing: 10-minute idle limit, 1-hour absolute limit, single-entry fresh verification. Existing Grafana examples use 10m idle/1h max/15m auth freshness; a 15-minute-old normal sign-in must not automatically satisfy the new-entry requirement. Reconcile these through one server policy before implementation. Cross-tab behavior uses one documented session/elevation model; a restored tab cannot silently reopen staff mode.

### Permission matrix

| Action | Customer | Platform admin | Platform owner |
| --- | --- | --- | --- |
| Own account/security | Own authorized identity | Own identity | Own identity |
| Own usage/download | Server entitlement only | Server entitlement/staff policy | Server entitlement/staff policy |
| Read customer invitation/access summaries | No | Elevated, server role checked | Elevated, server role checked |
| Invite/resend/change customer limit | No | According to actual endpoint role rules | According to actual endpoint role rules |
| Suspend customer/workspace | No | Permitted target rules; no self/staff bypass | Permitted target rules |
| Name/remove platform staff | No | No | Elevated owner only |
| Set workspace plan/unlimited | No | Do not assume; inspected source describes owner restriction | Owner endpoint rules |
| Read customer CRM records | No cross-account | No blanket right from management UI | No blanket right from management UI |
| Monitoring | No | Elevated private proxy policy | Elevated private proxy policy |

Workspace owner is not platform owner. Hiding a control never substitutes for the corresponding API refusal. Verify actual rules endpoint by endpoint before assigning buttons.

### Journey acceptance

For each J01–J07 record happy path, interrupted path, expired proof, duplicate action, permission change during use, API failure and mobile/keyboard path. Test a customer guessing staff endpoints and revoked staff retaining an old UI. All privilege transitions are auditable.

---

## Content, assets, product truth and communications

Status: Proposed. Parent: [Master plan](web-rebuild/README.md).

### Content model

One reviewed source for each capability: id, audience/job, short/long copy, readiness, evidence source/date, limitation, screenshot/caption, CTA and content owner. Public pages reuse it; pricing rules stay in plan.js/approved pricing documents. Avoid independent claims in hero, FAQ and signup that drift apart.

Readiness vocabulary: working in app, preview with sample data, planned. Distinguish coded, configured, connected and verified-live. A published mockup is not evidence of a connected capability.

Use property-outreach language, not architecture sales language. Explain Skip Tracing exactly as currently implemented; avoid “find any owner's number,” guaranteed deals, fabricated time savings, calling availability or customer counts. Label drafts and future items adjacent to the claim.

### Copy ownership

Product owner approves access/pricing promises and capability status. Design/frontend own clarity and layout; backend owner confirms behavior; operations verifies production dependencies; business/legal owner approves policies/contact identity. These are responsibilities, not assumed additional staff.

Every page gets purpose, section copy, CTA destination and fallback/error copy. Errors explain recoverable next steps without exposing provider/internal SQL details. Avoid blaming a person for a service outage.

### Image and font inventory

For every asset track id, original source/path, rights/provenance, dimensions, intended crop/focal point, alt/caption, theme use and readiness. Keep original files outside optimized public derivatives as appropriate.

Architecture communicates property context. Actual product UI comes from safe sample captures of the current app, never an image model's reconstruction. Audit old Turf marks, demo names/numbers, private records, stale buttons and unreadable text. Do not alter a capture to imply an unbuilt function.

Deliver hero desktop/tablet/mobile sources, account-panel image, genuine screenshots for each selected story, social image, favicon/brand assets and licensed local fonts/fallbacks. Track asset budgets from measured baseline; prohibit decorative background video by default.

### Transactional message matrix

| Message | Trigger/owner | Required content | Failure handling |
| --- | --- | --- | --- |
| Access request receipt | Landing service if implemented | Accurate receipt; no invitation claim | Stored vs delivered distinguished |
| Contact receipt/staff notification | Landing + notifications when integrated | Reference/category and safe reply path | Durable receipt; controlled retry, not duplicate sends |
| Invitation | Core -> notifications | Product, invited account context, actual sign-in destination | Invitation saved separately; resend allowed after fixing mail |
| Verify email | Auth -> notifications | Caller Whale identity, expiring link, ignore-if-unrequested | Generic request responses/cooldowns |
| Password reset | Auth -> notifications | Actual reset destination, expiry, no password in mail | Single-use proof; don't disclose existence |
| Email verification code | Auth -> notifications | Attempt context/expiry; no unrelated marketing | Rate limit/resend invalidation according to contract |
| Device approval/security change | Auth, optional notification dependency | Device/time, relevant action and report route | In-app state remains server authority |

HTML messages need readable plain-text alternatives and usable mobile links. A sender uses a configured authorized Caller Whale mailbox/domain. SPF/DKIM/DMARC, verified destinations, SMTP authorization and actual delivery are operations gates, not things a frontend mockup establishes. Do not change DNS/MX or forwarding as part of this planning package.

### Privacy and consent

Separate operational receipts from marketing permission. Do not pre-check marketing consent or bundle it into product access. Policy copy must match data fields, subprocessors, retention and deletion capability. Collect only useful supported fields; no age/date-of-birth requirement invented for signup.

Recovery/provider URLs and signed download URLs are sensitive. Do not include them in session replay, screenshots, tracking payloads or support exports. Redact email addresses and account ids from diagnostic screenshots unless needed and authorized.

### Localization and dates

English first unless another language is chosen. Keep strings separable from layout. Test long copy, RTL feasibility and translated controls without promising a translation launch. Currency, billing units and timezone are explicit; credit period remains server-defined UTC even if displayed locally.

### Search/social content

Unique title/description per route, actual page-level canonical, meaningful social crop and no private data. Metadata updates during client navigation as well as direct load. Structured data matches visible true information. Build sitemap only from canonical eligible route records.

### Completion evidence

A reviewed content/asset manifest, capability-status audit, verified message-link routes, real staging send/receive checks when implementing messages, and a sign-off record for legal/policy claims. No fake notification-success UI substitutes for delivery evidence.

---

## Components, interaction states and layout behavior

Status: Proposed. Parent: [Master plan](web-rebuild/README.md). Visual authority: [Selected direction](web-rebuild/05-selected-direction.md).

### Design-system deliverable

For each token document semantic name, light/dark values, purpose and contrast evidence. Cover surfaces/text/borders/focus/status, condensed display vs body type, spacing, widths, radius, elevation and motion. Raw hex values belong to tokens/assets rather than scattered components.

For each component document variants/sizes, DOM semantics, content limits, breakpoints, keyboard behavior, focus transitions, pending/error states and screenshot examples. Do not mechanically apply condensed all-caps headings to fields, tables or long body text.

### Component inventory and behavior

| Component | Required behavior |
| --- | --- |
| Header/mobile navigation | Real links, current location, accessible menu dismissal/focus |
| Sidebar/dashboard shell | Stable desktop geometry; mobile drawer; long labels; route scroll/focus |
| Hero/media layer | Live text, clear overlap, responsive focal points, image failure, reserved dimensions |
| Button/action link | Label names action, visible focus, busy without shifting width, deliberate double-submit guard |
| Fields/password | Persistent labels, help/error association, reveal toggle, autofill, paste/password-manager support |
| Provider button | Configured readiness, equal intentional hierarchy, provider-bound pending/error |
| Human check | Config loading, pending/verified/expired/blocked/offline, preserves entered input |
| Step flow | Back/edit email preserves supported input, stage heading/focus announced, no existence leak |
| Notice/status/toast | Persistent actionable errors inline; toasts only for nonessential confirmation |
| Table/filter/pagination | Stable keys/order, real backend scope, count unknown vs zero, contained mobile overflow |
| Detail drawer | Context retained in list, focus trap/restoration, unsaved change handling |
| Modal confirmation | Specific target/effect, safe focus, cancel; destructive scope explicit |
| FAQ/disclosure | Semantic expanded state, keyboard, no loss of focused independent answer |
| Screenshot enlargement | Actual asset, useful caption, keyboard close/focus restoration |
| Theme preference | System/light/dark, persisted preference, no hydration flash where practical |
| Usage chart | Text/table alternative, period/units, no color-only meaning or fake zero |
| Session/elevation prompt | Server-defined expiry, clear re-auth, no hidden infinite retry |

### Global state contract

| State | Render | Available action |
| --- | --- | --- |
| Initial loading | Size-stable skeleton for private data only | Safe navigation/cancel where useful |
| Empty | Explain what does not exist and why | Authorized next action |
| Background refresh | Keep last confirmed authorized data with time/context | Retry; never disguise stale as current |
| Validation failure | Field message plus summary for long form | Correct without losing unrelated input |
| 401 | Single coordinated refresh then entry if refused | Sign in; preserve safe local destination |
| 403 | Permission/required assurance distinction | Appropriate verification or support, no retry loop |
| 409 | Explain stale/conflicting change | Reload/reconcile, don't overwrite blindly |
| 429 | Retry guidance from actual policy | Wait/cancel; no automatic request storm |
| Offline/timeout | No fabricated success | Reconcile uncertain mutations, retry safe reads |
| 5xx | Plain service failure with request reference if safe | Bounded retry/help |
| Partial failure | Keep independent successful sections | Retry failed section only |
| Revocation/logout | Clear private content immediately on authoritative state | Return to safe account/entry view |

Do not convert all errors to a toast or replace an entire usable page because an unrelated optional widget failed.

### Page/scroll/focus behavior

Navigation updates title, metadata and focus to the main heading; native link semantics remain. Back/forward restores sensible route position. Hash targets clear sticky chrome. Errors never focus an offscreen hidden control.

A destructive confirmation names the target; a save does not close a drawer before the server confirms success. If the response is uncertain, inspect authoritative state before retrying. Disable duplicate submissions but do not make a page impossible to leave.

### Responsive matrix

Review 360/390px, 768px, 1024px and 1440px plus long content and 200% zoom. Mobile form first; stacked editorial stories; sidebar becomes drawer. Tables can have a labeled local scroll region only when columns cannot reflow meaningfully. No global horizontal overflow.

The earlier nearest-edge/collapse preferences apply only to explicitly designed panel/board workspaces. Do not automatically minimize unrelated forms, open FAQs or important error sections.

### Accessibility and motion

Use semantic headings/landmarks and visible focus. Announce meaningful pending/result changes without announcing timers every second. Charts and status need textual equivalents. Honor reduced-motion and forced-color preferences. CAPTCHA must not block access without an understandable recovery route.

Keep essential content available without animation/hover. Motion timings in the selected direction are exploration targets, not a reason to delay real network responses.

### Preference persistence

Persist theme and safe view preferences only. Query parameters may store non-sensitive filters; never passwords, factors, raw account data or elevation state. Persisted state is versioned and cannot confer access. Logout/account switch clears sensitive caches and any user-scoped view state that could leak context.

---

## Environment, operations and failure runbooks

Status: Proposed checks/runbooks. No live changes authorized by this document alone.
Parent: [Master plan](web-rebuild/README.md).

### Environments

Local uses non-production fixtures and test credentials. Staging has restricted access, noindex, isolated data/mail destinations/widget keys and explicit provider callback registration. Production has the canonical host, correct sitemap, real secrets entered securely and actual authorized delivery.

Never copy a production database or credentials into previews by default. Environment variables are validated at startup/build as appropriate; missing security requirements fail closed with redacted diagnostics. Use the existing annotated env catalog, and record presence/validity rather than values in audit reports.

### Host and service checklist

Canonical public website callerwhale.com; auth auth.callerwhale.com; gateway gate.callerwhale.com; landing submission API api.callerwhale.com. Verify current Coolify ownership/upstreams/DNS/TLS before release. Existing other service hostnames must be audited; this plan does not silently authorize domain deletion or expose internal containers.

Grafana/private proxy have no direct public hostname or published port; monitoring is only inside staff mode through the gateway path. Database/Redis traffic uses intended private networking/least privilege. Coolify environments are organizational labels, not proof that containers can reach each other.

Gateway must use correct route/core host, JWKS, trusted proxy chain and rate limits. Core/auth each keep exact origin/authorization rules. Do not treat a reachable /healthz as proof that sign-in, database, notifications or entitlement works.

### Runtime readiness

Record build commit/production snapshot, compatible config version, deployment status, container health, critical dependency checks and actual route results. Database schema setup uses the project's supported terminology/commands; do not reset or recreate production data to fix an unrelated UI issue.

Database backup/restore and persistent landing-store backup are separately tested before changes affecting storage. Monitor capacity, connection pools and failed writes. Account/source-of-truth separation remains intact; web rebuild is not a database consolidation project.

### Runbook O01: sign-in fails after provider return

Check callback target and code exchange without logging the code. Verify auth health/provider readiness, expiry/state and refresh coordination. Check browser preflight and actual account response at gateway/core, including allowed-origin error headers. Distinguish CORS, stale key, refused entitlement and network outage. Keep last known-good build/config available.

### O02: CAPTCHA prevents access

Check widget hostname/site key, server secret presence, action binding, Siteverify availability, CSP and browser blocking. Do not log/replay user tokens or silently bypass server enforcement. Show retry/support; any deliberate protection-policy change needs a separately reviewed operational action. A generated widget or saved key is not proof of live validation.

### O03: invitation/contact/security email missing

Determine stored vs queued vs accepted by mail service vs received. Check authorized service request, queue/error record, sender mailbox, delivery diagnostics and recipient route. Do not resend unboundedly or rotate credentials blindly. Invitation database state can remain valid even when sending fails; use controlled resend with clear result.

### O04: download/update unavailable

Check entitlement, release feed/token permissions, artifact platform/version and expiring link route. A feed outage must not be confused with a new customer lacking permission. Installer signature/updater-feed verification belongs to the desktop release path; website version display is not proof of update installation.

### O05: privileged access incident

End affected elevation, revoke sessions/roles as appropriate through authorized operations, preserve redacted audit evidence and verify private monitoring enforcement. Hiding the navigation alone does not fix a backend authorization failure. Report scope and rollback compatibility before resuming staff functions.

### O06: wrong indexing or broken route

Check actual HTTP status, initial HTML/headers, canonical, robots and sitemap on correct host. Remove private content exposure at the server. Search removal tooling is supplementary and does not secure leaked data. Never add robots Disallow as a substitute for authentication or remove noindex merely to hide an error.

### Telemetry plan

Collect aggregate route/API failure rates and safe event categories: auth start/result, refresh refusal, preflight failure, human-verification failure class, invitation delivery status, download failure and staff expiry/denial. Never log credentials, callback/reset/download URLs, CAPTCHA proofs or full private payloads.

Include safe request ids for support. Define destination/retention/access before enabling telemetry; no account-page replay by default. Development fixtures never become invented production KPI displays.

### Rollback and post-release

Capture previous compatible snapshot/config; deploy only affected production branches after required checks. Stop/roll back on auth breakage, privilege exposure, wrong indexing or widespread route failures. Frontend rollback cannot undo incompatible database/API behavior; define backward compatibility first.

Post-release checks include anonymous reading/forms, real staged-then-production account journey as authorized, exact preflight, invalid-token refusal, private-route refusal, recovery mail links, download entitlement and admin expiry. Record verified/partial/blocked evidence, not just “deploy succeeded.”

---

## Work breakdown, dependencies, decisions and risk

Status: Proposed execution backlog. No implementation complete by this plan.
Parent: [Master plan](web-rebuild/README.md).

### Work packages

| ID | Deliverable | Depends on | Acceptance owner role | Exit evidence |
| --- | --- | --- | --- | --- |
| W01 | Current page/section/route/API/config baseline | None | Product + engineering | Keep/improve/remake inventory with source/live distinction |
| W02 | Final capability/copy/access policy | W01 | Product | Reviewed truth/status register; draft pricing explicit |
| W03 | Full home/auth/dashboard layouts in both themes/sizes | Selected direction, W02 | Product + design | All sections and failure states reviewed |
| W04 | Token/component specification and asset manifest | W03 | Design + frontend | States, focus, responsive behavior, rights/contrast recorded |
| W05 | Route registry/rendering/discovery architecture | W01 | Frontend | Existing routes/aliases covered; private output excluded |
| W06 | API/error/session adapter contracts | W01 | Backend + frontend | Actual payload fixtures and listed backend gaps |
| W07 | Auth/security backend prerequisites | W06, decisions | Auth/core owners | Required proofs, assurance, recovery and CORS boundaries tested |
| W08 | Public pages/access forms | W02,W04,W05,W06 | Frontend + landing API | Individual page checks and actual receipt failures pass |
| W09 | Account-entry/recovery pages | W04,W06,W07 | Frontend + auth | Providers/password/challenge/mail paths pass staging |
| W10 | Customer dashboard pages | W04,W06,W09 | Frontend + core | All entitlement states; no fabricated data/actions |
| W11 | Staff elevation and six management areas | W07,W10 | Core + auth + frontend | Scoped mutations, role checks, audit/expiry, private monitoring |
| W12 | Messages/assets/SEO/accessibility/performance integration | W08–W11 | Relevant owners | Real delivery, safe captures, complete matrix |
| W13 | Staging review/release/rollback | W12 | Product + operations | Compatible snapshot/config, live smoke and rollback record |

Roles may be performed by the same person. Do not invent headcount, calendar dates or confident estimates before W01. Estimate each package after dependencies and missing contracts are known.

### Priority

P0 before live account/staff rollout: authorization/elevation/session/recovery/human-check correctness, no private data in public output, working origin/preflight and safe error behavior.
P1 before visual release: complete pages/content/assets, responsive/accessibility states, current routes/metadata, actual form receipt and release access.
P2 after verified baseline: richer history exports, advanced search, expanded preferences and measured polish.
Future: browser CRM parity, billing/checkout, mobile and additional marketing content, each under a separate approved scope.

### Decision register

| ID | Decision | Planning baseline | Implementation gate |
| --- | --- | --- | --- |
| D01 | Visual direction | Selected Precision Studio/property outreach | Full compositions still reviewed |
| D02 | Web surface | Public site + account dashboard + staff mode | Browser CRM is a future option |
| D03 | Signup/access | Invitation-only baseline; identity not entitlement | Confirm source policy before public claims |
| D04 | Browser sessions | Preferred target: same-origin HttpOnly adapter; current bearer fallback evaluated explicitly | Threat/operations review, CSRF/state/compatibility and rollout gates in web-session proposal |
| D05 | Staff assurance/elevation | Fresh strong proof per entry; server scope/expiry | Claims distinguish method; ordinary refresh cannot elevate |
| D06 | Recovery/verification URLs | Support current issued links | Trace mail templates and token semantics before route changes |
| D07 | Pricing | Approved arithmetic; draft where unresolved | No checkout/free-trial promise without real policy/contracts |
| D08 | Analytics/consent | Minimal aggregate, no private replay | Approve destination, retention and consent behavior |
| D09 | Usage/profile capabilities | Render supported data; show gaps explicitly | Historical filters/edits need backend contracts |
| D10 | Communications | Actual service receipts/delivery states | Sender, routing and external delivery tested |
| D11 | Ownership/closure retention | Collect minimal data | Business/legal approves policy matching actual capability |
| D12 | Framework/DNS | Keep existing stack/origin initially | Change only for a demonstrated requirement |

Unknowns are assigned evidence/owner/gates rather than silently decided by a mockup. Visual selection is already settled; do not repeatedly ask the owner to select it.

### Risk register

| Risk | Consequence | Planned control |
| --- | --- | --- |
| Pretty hero but old lower-page UX | Incoherent rebuild | All-section review/full-height evidence |
| Auth callback/refresh race | Used code/repeated login | Single-flight exchange/session operations |
| Backend error lacks CORS | User sees false network failure | Preflight and actual error-response tests |
| Client-only admin timing | Privilege survives UI exit | Server-scoped elevation and activity policy |
| Background polling extends admin | Online-but-unattended privilege | Separate human activity from request activity |
| UI overpromises calling/enrichment | Misleading product sale | Capability truth register + preview labels |
| Invitation saved/mail failed | Duplicate records/confused access | Separate mutation/delivery result and safe resend |
| Stale/fake product captures | Inaccurate trust evidence | Fresh sample capture/provenance audit |
| Unreviewed token storage | Account compromise exposure | D04 threat review and verified session boundary |
| Null/failed data shown as zero | Wrong usage/download decisions | Typed state distinctions and backend status gap work |
| Asset/framework change inflates delivery | Slow page/release churn | Measure baseline; targeted choices before migration |
| Staging robots ships to production | Public pages disappear from search | Host-specific discovery release checks |
| Unknown mutation response retried | Duplicate privileged operation | Reconcile/idempotency contract; no blind POST retries |
| Unbounded project scope | Unfinished coherent release | Explicit phases and future extension register |

### Completion tracking

Each W item starts Planned, becomes In progress only with implementation work, then Implemented/local verified, Staging verified and Production verified with evidence links/commit/date. A documentation merge completes planning work only. Required failed gates block the relevant release; “not tested” is not a pass.

---

## Verification matrix and release evidence

Status: Proposed test plan. Parent: [Master plan](web-rebuild/README.md).
Existing [delivery plan](web-rebuild/04-delivery.md) remains the release sequence.

### Test layers

Source/contract tests verify policy and response shapes. Component checks verify states/focus. Integration tests cross real app/gateway/auth/core boundaries. Staging browser tests use isolated accounts/mail/widget settings. Production checks are a small authorized smoke set, not destructive fixture seeding.

Use mocks to exercise outages and unusual states, labeling them as mock evidence. Do not claim mocked calling/email/provider screens as live behavior.

### Required checks

| ID | Scenario | Required result/evidence |
| --- | --- | --- |
| V01 | All current/proposed page deep links | Correct status, raw content, layout/title, reload/back/forward |
| V02 | www/slash/unknown/admin-like path | Intended single redirect or 404; no private hint |
| V03 | Sitemap/robots/meta/header parity | Canonical eligible 200 URLs only; private noindex; staging blocked |
| V04 | Public site with auth/core down or JS off | Useful prerendered reading/navigation; clear form limitation |
| V05 | Hero/lower-page image/font failures | No unreadable headline/layout shift; fallback content usable |
| V06 | Mobile/themes/keyboard/zoom/reduced motion | Full-page evidence, no overlap/hidden tasks, restored focus |
| V07 | Waitlist/contact success/duplicate/429/offline/5xx | Honest receipt, preserved text, no fake mail success |
| V08 | Signin email/provider + safe next | One exchange and account load, correct local return |
| V09 | Wrong account/uninvited/unverified/suspended | Correct next action; no entitlement inferred from identity |
| V10 | Callback/reset token replay/expiry | Server refuses; token scrubbed from URL and diagnostics |
| V11 | Password requirements/frontend vs auth | Same policy; malformed/Unicode/length edges tested |
| V12 | Turnstile absent/expired/replayed/wrong action/host | Server refuses when enabled; disabled policy correctly reflected |
| V13 | Direct OAuth start bypass attempt | Protection cannot be bypassed by URL/method variants |
| V14 | Second-step deny/expiry/method switch/resend | Bound server challenge, cooldown, no polling leak |
| V15 | Three authenticators then fourth/cancel/remove | Stated oldest-device behavior; no unintended removal on cancel |
| V16 | Desktop approval | Correct requesting attempt/device; single-use approve/deny/expiry |
| V17 | Expired access/refresh concurrency/revoke/logout | Bounded coordinated retry; cache/elevation cleared |
| V18 | Browser account preflight AND actual response | Correct allowlisted origin on success and readable allowed-origin errors |
| V19 | Disallowed origin/forged token/private path | No authorized data; gateway and destination checks remain |
| V20 | Usage zero/unknown/limit/period rollover/timezone | Honest values and UTC period semantics; readable chart alternative |
| V21 | Download entitled/refused/expired/release unavailable | Correct artifact and no private URL caching/telemetry |
| V22 | Staff entry/re-entry/idle/absolute expiry | Fresh proof each entry, server cutoff despite background polling |
| V23 | Staff role removal/customer guessing endpoints | Immediate refusal at authoritative boundary; no UI-only guard |
| V24 | Owner vs admin; self/staff target restrictions | Owner-only changes refused to admin, clear role-aware UI |
| V25 | Staff mutation conflict/uncertain response | Reconcile, no blind duplicate write; audit entry |
| V26 | Grafana direct origin/path/iframe/expired session | No public standalone access; authorized embedded state only |
| V27 | Mail verification/invitation/reset delivery | Real send/receive/link results with redacted evidence |
| V28 | Build artifacts/source maps/logs/analytics | No secrets, private records or token-bearing URLs |
| V29 | Health/dependency/rollback | Correct commit/config, functional journeys, compatible rollback |
| V30 | Whole content/readiness audit | No invented metrics, final policies without review, unbuilt feature promises |

### Evidence format

Record id, environment/host, build commit, actor role/account fixture, device/browser/viewport/theme, preconditions, steps, expected/actual, safe screenshot/log reference, result (pass/fail/blocked/not run), owner and date. Redact credentials, token URLs, TOTP seeds/QR, private people and internal diagnostics before sharing.

For V06 capture each page's full layout and important expanded/error states at chosen phone/tablet/desktop sizes in both themes. A single hero screenshot cannot satisfy the page.

### Coverage rules

Every page plan links acceptance IDs. Every privileged mutation gets server permission, expiry, target restriction, conflict and audit checks. Every new backend contract adds integration coverage. Repeat only checks affected by a later change or a required release gate.

No new behavioral tests are needed for documentation edits. During implementation use tests that exercise real boundaries; avoid brittle screenshot-text duplication or tests that only mirror markup.

### Release stop conditions

Any private data leak, privilege bypass, recovery/verification bypass, broken normal sign-in, incorrect production noindex/canonical policy or unexplained contract mismatch stops the relevant release. Cosmetic issues are triaged by usability impact; do not hide a failed security gate behind a high visual score.

Production readiness is recorded per component/journey. “Main pushed,” “CI green” and “Coolify healthy” are useful evidence, each insufficient on its own to declare the whole product complete.

---

## Future extensions and boundaries

Status: Options planned for later decision, not approved routes or implementation.
Parent: [Master plan](web-rebuild/README.md).

### Account website vs browser CRM

The current web rebuild includes public marketing, identity/recovery, usage/download/account/security and staff management. “Plan everything” makes those plans complete; it does not establish that every desktop feature is ready for a browser port.

If a full browser CRM is chosen, create a source/role/data/permission/state plan per module before routing it. Reuse backend truth and shared UX tokens; do not assume desktop local storage, file access, offline behavior, telephony permissions or update mechanisms work identically in a browser.

| Extension | Planning concerns before implementation |
| --- | --- |
| Leads/list import | Upload limits, original columns, mapping, worker progress, dedupe, privacy, cancellation and partial import |
| Phone evidence/Skip Tracing | Supplied vs found data, confidence/invalid/missing/offline distinctions, credit idempotency, review/override |
| Calls/SMS | Actual provider connection, permissions, consent/DNC/compliance, delivery/call states, reconnect and recording policy |
| Deals/handoffs | Stage/ownership transitions, accepting transfer, concurrency, role scopes and audit |
| Tasks/calendar | Timezones, recurring work, reminders, assignment, offline conflict and notification preference |
| Inbox/team chat | Direct/group/team scopes, membership, archives/unread, attachments and moderation/retention |
| Mail | Separate mail experience, reply/forward/threading, mailbox authorization, attachments, sending failures and abuse |
| Maps | Approximate vs exact/offline locations, address privacy, provider attribution and licensing |
| Reports/export | Authorized aggregates, date boundaries, background export, sensitive files/expiry |
| Team/settings | Workspace vs platform roles, invitations, seat rules, revocation and least privilege |
| Automations/AI | Actual capability availability, approval/defaults, data sharing, budgets, stop conditions and audit |

No demo UI is evidence that a live external service has been integrated.

### Other future options

Billing/checkout requires approved commercial terms, provider/webhook/idempotency/refund/tax contracts and a separate purchase flow. Passkeys/passwordless/email sign-in need dedicated auth security/recovery contracts; do not reuse an email MFA challenge as a general login mechanism.

A help center, public status page, blog, feature-detail SEO pages, localization, mobile app and installable web app each need a specific content/function owner and acceptance plan. Do not publish empty navigation or thin SEO pages to suggest completeness.

### Revisit triggers

Add capacity features when measured load/latency or queue behavior requires them. Add pagination/search contracts before data outgrows current bounded tables. Reconsider a web-session adapter at the session design gate; reconsider rendering/framework only when the measured functional/performance requirement justifies operational cost.

Record the trigger, owner, scope, dependency and verification before promoting any option into the active route registry.

---

## Recommended web-session target and transition

Status: **Architecture proposal, not approved or implemented behavior.**
Parent: [Master plan](web-rebuild/README.md). Decision: D04 in [decision register](web-rebuild/11-work-breakdown-decisions.md).

### Recommendation and trade-off

Evaluate a thin same-origin web-session adapter as the preferred security target: the browser holds an opaque session cookie; the adapter keeps central-auth access/refresh tokens server-side and calls authorized APIs. React/Vite continues rendering the website. Auth remains the only identity/Firebase broker; the adapter is not a second password database/provider.

This reduces token exposure to browser JavaScript but adds a service/state store, CSRF defenses, rotation, failure modes and operational ownership. It does not make XSS harmless. Compare costs against the current bearer model and record D04 before implementing the change. Do not add it incidentally while styling forms.

If the current bearer client is retained initially, document browser-refresh-storage/XSS exposure, token lifetime/rotation/revocation and mitigations. Do not claim HttpOnly protection while a browser-readable refresh credential remains.

### Proposed boundaries

Browser -> same-origin adapter -> central auth/core API. Provider proof still follows central-auth policy. The adapter exchanges a one-time result through a supported server flow and issues an opaque web cookie. No Firebase SDK, signing key or refresh token enters built JavaScript.

Store only needed credential/session linkage with secure storage, expiry and revocation. Persistence/encryption/backup ownership is an implementation decision. Do not reuse the public landing store or give web containers direct auth-database access by convenience.

A path such as /web-session/* is illustrative, not an existing endpoint. Define bootstrap, login/provider-start/exchange, challenge, logout/refresh and authorized forwarding contracts before changing browser API URLs. No arbitrary upstream URL forwarding.

### Cookies and CSRF

Propose Secure, HttpOnly, host-only cookies with Path=/ and a __Host- prefix where compatible. SameSite=Lax is a starting policy to test against provider callbacks and app handoffs. Avoid parent-domain cookie sharing. Session/account responses are no-store.

State-changing operations need reviewed CSRF defenses, including exact Origin checks and a session-bound token/header as appropriate. SameSite alone is not the complete defense. GET cannot perform password/staff mutations or logout side effects. Intentional desktop/direct API clients keep their own explicit authentication contracts.

### Lifecycle

1. Public reading does not require an account session.
2. Successful proof creates/rotates the web session to prevent fixation.
3. Refresh is single-flight per session with atomic rotation and safe concurrent-tab behavior.
4. Server-defined idle/absolute expiry is distinct from staff elevation. Ordinary refresh cannot elevate.
5. Logout/revocation destroys server credentials/session, expires the cookie, clears private caches and signals relevant tabs.
6. Session-store/auth outage fails closed for private operations while public content remains available.
7. Destination services still check role/entitlement; a stale adapter snapshot cannot override suspension.

Elevation is separately scoped and linked to the current session/fresh ceremony. It cannot travel through URLs or be reused across another session. Monitoring follows the authoritative lifecycle rather than an independent browser timer.

### Transition

Desktop keeps its central-auth native flow; a web cookie does not replace native credential storage. Preserve actual email/provider destinations or introduce tested compatibility. Do not leave the old web path able to bypass stronger policy.

Deploy compatible adapter/backend contracts before switching frontend; stage isolated accounts first; specify rollback for both session types. Clean up old browser refresh credentials only after a successful transition, with no plaintext proofs in diagnostic logs.

### Decision gate and verification

Require threat review, service/state/secret ownership, CSRF/cookie tests, callback/desktop compatibility, concurrency/load and rollback evidence. Extend V08–V19/V22–V23/V28–V29 for fixation, rotation races, malicious cross-site writes, denied origins, revoked users and session-store outage.

Design review may proceed before D04; the production account release cannot ignore the decision. This document changes no service, host or config.

### Primary references

- [OWASP: Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- [OWASP: CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)

---

## Web artifacts, route metadata and publication contract

Status: Proposed artifact specification; examples are documentation, not deployed files.
Parent: [Master plan](web-rebuild/README.md). Policy: [Discovery](web-rebuild/02-discovery.md).

### Route registry schema

Each route record needs id, path, layout, audience, rendering mode, title, description, canonical path, indexability, sitemap inclusion, navigation group, aliases/replacement and content revision source. Validation rejects duplicate paths, missing page plans, private entries in public navigation/sitemap and canonicals pointing at a redirect/404.

Use explicit eligibility, not a rule that every new route is indexable by default. Staff-mode task registries are separate from public search/navigation. Query values and user identifiers never become sitemap entries.

Build routing, prerender list, metadata and discovery artifacts from the same approved source. Runtime client navigation updates title/description/canonical/social metadata consistently. The server must still return the right status and noindex headers; a client mutation alone is not enough.

### Artifact inventory

| Artifact | Required rule | Check |
| --- | --- | --- |
| /sitemap.xml | Canonical public indexable 200 URLs only, escaped XML, correct namespace/content type | Parse and compare to registry; request all entries |
| /robots.txt | Correct host's policy and production sitemap reference | No staging disallow or accidental admin directory advertisement |
| Page metadata | Unique title/description, canonical and true Open Graph content | Initial HTML and route changes agree |
| Private document headers | Noindex/no-store as appropriate, no private prerendered data | Direct load and errors, not only successful client navigation |
| /404.html and unknown routes | Real 404 with noindex and safe valid exits | Unknown nested path not a 200 homepage |
| Favicon/app icons | Actual approved brand, appropriate sizes/types | No stale Turf or generated replacement mark |
| Social preview image | Truthful approved composition, no private data | Actual public fetch/crop/readability |
| Hashed assets | Long immutable cache; correct MIME, compression and dimensions | New release loads current hashes |
| HTML documents | Revalidation for public documents; private/token document cache policy | No old build stranded behind cache |
| Source maps | Deliberate publication policy; no credentials/private content | Inspect final artifacts and reporting access |

### Illustrative production sitemap

Use only routes actually ready for publication; legal pages may be added once substantive/approved. Do not emit a fabricated lastmod.

    <?xml version="1.0" encoding="UTF-8"?>
    <urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
      <url><loc>https://callerwhale.com/</loc></url>
      <url><loc>https://callerwhale.com/features</loc></url>
      <url><loc>https://callerwhale.com/pricing</loc></url>
      <url><loc>https://callerwhale.com/compare</loc></url>
      <url><loc>https://callerwhale.com/security</loc></url>
      <url><loc>https://callerwhale.com/contact</loc></url>
    </urlset>

No auth, dashboard, staff, monitoring, API, token query, old alias, preview host or unavailable feature page. Sitemap index splitting is unnecessary at current page count. Search engine submission is a later release action and does not guarantee indexing.

### Illustrative robots policies

Production:

    User-agent: *
    Allow: /

    Sitemap: https://callerwhale.com/sitemap.xml

Staging adds access restriction and noindex headers; its robots may disallow /. Do not transfer that file to production. Production noindex account pages must be crawlable when the crawler needs to see the directive; authentication is the data boundary. Never use a robots noindex directive or list /admin as a security tactic.

### Optional files and deliberate omissions

An HTTPS security.txt can be considered once a real monitored reporting contact, ownership and maintenance/expiry process are approved. It is not automatically generated from an example email address.

A web manifest requires intentional icons/name/start-url/install behavior; do not imply offline account-data caching or desktop updater support. A service worker is not part of this visual rebuild by default. If introduced later, explicitly prevent private/token responses entering shared caches and define update/rollback behavior.

humans.txt is optional attribution, unrelated to human verification. llms.txt, feeds, ads.txt, blog schemas and sitemap indexes are not required just to make a site feel complete; add only with a real use/owner. No unowned public contact or unsupported standard is treated as access control.

### Header and integration review

Define CSP per actual required script/frame/connect/form destinations; keep private framing restrictions and strict script policy. Use explicit reviewed Referrer-Policy, X-Content-Type-Options and transport policy for intended HTTPS hosts. Hash/nonces/externalized structured data must work with the chosen rendering/deployment model.

CORS is configured at receiving services and gateway-generated error boundaries, with exact allowed origins and tested OPTIONS plus actual requests. Cookies, if chosen under D04, add CSRF requirements and a different credential contract. Never add wildcard credentialed CORS to hide a sign-in error.

### Acceptance

V01–V05/V18–V19/V28–V30 cover artifact publication. Save raw response/status/header and parsed metadata evidence with build/host; screenshots alone cannot prove robots, cache or CORS behavior. Validate production and staging independently after deployment.

---

## Admin mode inside the dashboard

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: Dashboard state; no /admin route.

### Job

Give authorized staff a temporary, auditable management area with private monitoring.

### Section plan

1. Enter admin mode control after role verification.
2. Fresh authentication/strong-factor ceremony for every new entry.
3. Active-mode indicator, remaining time and explicit Exit.
4. Staff management tools organized by authorized task.
5. Monitoring container inside the permitted area.
6. Audit/result feedback and expired/closed state.

### Actions and behavior

Scope actions by server role. Confirm consequential changes with target and effect. Use scoped elevation for management requests and monitoring; ordinary account tokens alone are insufficient for a new privileged session.

### Layout and design

Keep the useful staff rows and drawers where they work. Use search/filter/pagination and detail drawers to manage one person without losing list position. No admin discovery in customer search.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

No public route/sitemap/navigation/search entry. /admin returns 404. Private monitoring has no public hostname or port.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Server must expire idle/absolute sessions even with background refresh. Test re-entry, role removal, tab restore, multiple tabs, exit/logout, direct URLs and backend outage. See shared security plan for assurance gaps; UI hiding is not authorization.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

Individual areas: [invitations](web-rebuild/pages/staff-invitations.md), [workspaces](web-rebuild/pages/staff-workspaces.md), [people](web-rebuild/pages/staff-people.md), [staff roles](web-rebuild/pages/staff-roles.md), [audit](web-rebuild/pages/staff-audit.md) and [private monitoring](web-rebuild/pages/staff-monitoring.md). These are mode states, not public /admin routes.

#### Layout and sequence

Staff entry control -> fresh ceremony -> explicit active-mode indicator and timer -> six task areas -> exit/expired view. Keep task selection local to this mode rather than publish a new /admin route.

#### Copy and visual application

Preserve useful existing people rows/detail drawers. Separate customer versus elevated navigation; show exact target/effect before a management change. No giant marketing image in operational controls.

#### Data and service boundary

Existing core platform role checks and proxy sessions are references. Server-scoped elevation across ALL privileged management requests is a required backend integration; existing mfa boolean/client timer is not proof it is implemented.

#### Required edge states

Fresh-entry refusal, insufficient assurance, idle and absolute expiry, background polling, tab restore, role removed, current operation uncertain and proxy/core outage. Clear data on authoritative exit and require fresh proof for re-entry.

#### Traceability

J07; V19, V22–V26, V28, V29. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Why Caller Whale

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /compare.

### Job

Help visitors decide whether the product fits their workflow.

### Section plan

1. Intended audience and common workflow.
2. What is consolidated and what remains external.
3. Transparent fit/not-fit table.
4. Operational limitations and availability.
5. Links to feature evidence and pricing.

### Actions and behavior

Primary: inspect relevant features or request access; no unsupported competitor claims.

### Layout and design

Use clear comparisons and short examples. Avoid repetitive feature-card grids that add no decision information.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable and sitemap. Comparison title accurately describes content.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Every claim has a source in current product behavior. No fabricated competitor prices or savings. Tables remain understandable on mobile and with assistive technology.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Short fit statement -> workflow comparison rows -> consolidation with evidence -> limitations/not-fit -> relevant feature links -> pricing/access next step. Use strong rules and open rows rather than decorative scorecards.

#### Copy and visual application

Headline proposal: 'Less copying between tools. More context for the next step.' Keep the consolidation claim qualified by feature readiness.

#### Data and service boundary

Approved current capabilities are the comparison source. Do not infer every external subscription can already be removed. Competitor names/prices need a dated source and review before introduction.

#### Required edge states

Readable narrow table/list alternative, long content and missing capability evidence. Withhold unsupported claims rather than show a fake score.

#### Traceability

V01–V06, V30. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Contact

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /contact.

### Job

Route a visitor's request to an accountable recipient and acknowledge it accurately.

### Section plan

1. Reason for contacting and appropriate support information.
2. Minimal form: name, reply email, category and message.
3. Privacy explanation and success/reference state.
4. Alternative contact route when submission fails.

### Actions and behavior

Primary: send once. Server validates length/format, rate limits and records acceptance. Claim email delivery only after verified delivery.

### Layout and design

Single-column labeled fields; preserve text on timeout and prevent accidental duplicates. A successful stored request is described as received, not necessarily emailed.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable and sitemap. Human verification is conditional on the receiving API's own enforcement, not the auth widget.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test invalid input, duplicate click, slow/offline API, 429 and service error. Verify storage and expected notification paths separately. Never display a generic success on failure.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Reason/category -> minimal fields -> relevant privacy note -> submit -> actual acknowledgement. Show alternative contact information only when owned and checked. No redundant waitlist form appended.

#### Copy and visual application

Headline proposal: 'Tell us what you need.' Distinguish a product/access enquiry from support or security reporting.

#### Data and service boundary

Landing POST /contact currently validates/stores a message and returns ok. Reference identifiers, categories beyond supported fields, file upload and actual notification delivery require contract work. Do not add unsupported attachments.

#### Required edge states

Invalid/oversized input, honeypot, duplicate click, uncertain timeout, 429, offline and stored-but-not-notified states. Preserve safe input; distinguish retry from a second request.

#### Traceability

V06, V07, V18, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Account

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /dashboard/account (proposed).

### Job

Let people understand and manage their supported personal/account settings.

### Section plan

1. Identity, email-verification and current account/workspace context.
2. Supported editable profile fields.
3. Explicit permission/access explanation.
4. Links to security and support; account closure only if a real approved flow exists.

### Actions and behavior

Primary: save supported changes with pending/saved/failed states. Email changes require a designed verification/re-auth flow before adding the control.

### Layout and design

Use a routed settings page. Dirty-form protection and clear cancel/revert actions; avoid multiple competing save buttons.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. Auth-owned identity writes go through auth; workspace/access changes through core API.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test actual persistence after reload, concurrent changes, invalid values and authorization. Unsupported actions are not decorative buttons. Never show another workspace's cached profile.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Identity/email status -> product/workspace context -> supported editable settings -> change outcome -> security/help links. Separate customer entitlement fields from personal profile.

#### Copy and visual application

Use a routed settings layout. Read-only unsupported fields should look read-only, not like editable controls with nonfunctional Save.

#### Data and service boundary

Auth GET me/core account are existing reads; generic name/email/profile writes or account deletion must be confirmed/added explicitly. Email change requires fresh proof and a defined verification/linking policy.

#### Required edge states

Dirty form, server validation, stale identity, cross-account cache, partial save, permission revoked and identity-provider mismatch. If account closure is later added, specify retention/recovery and do not implement a local-only illusion.

#### Traceability

V06, V09, V17–V19, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Downloads

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /dashboard/downloads (proposed).

### Job

Deliver the right supported installer and explain version/update status.

### Section plan

1. Supported platform and current verified release.
2. Version, release date, size and compatibility when available.
3. Authorized short-lived download action.
4. Release notes, installation help and update guidance.

### Actions and behavior

Primary: request download from core API. Show unavailable, preparing, expired-link and refused-access states. Do not invent mobile builds or browser deep links.

### Layout and design

Keep the next action clear and avoid exposing the raw private asset link. A failed release feed is not the same as no release exists.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. Private signed URLs never enter metadata, analytics or persistent browser storage.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Verify authorized asset download end-to-end, expiry, access revocation, release-feed failure and correct platform artifact. Distinguish desktop updater checks from website version display.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Platform/compatibility -> verified release details -> entitled download -> release notes/help -> update explanation. Unsupported OS/mobile stays clearly unavailable without a fake download button.

#### Copy and visual application

Main action names the actual supported platform. Explain signing/update information only if verified through the release pipeline.

#### Data and service boundary

GET account release/can_download, POST account/download and returned expiring asset. A null release conflates unknown/unavailable today; schedule explicit readiness contract if the UI distinguishes these.

#### Required edge states

Entitlement denied, expired URL, feed unavailable, no release, wrong platform, revoked access after link creation and browser blocked download. Don't cache signed URLs or automatically request a new one in a loop.

#### Traceability

J06; V17–V21, V28, V29. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Account security

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /dashboard/security (proposed).

### Job

Manage second-step methods, sessions and device approvals with understandable consequences.

### Section plan

1. Verified sign-in methods and email status.
2. Authenticator setup/confirmation, device labels and three-device limit behavior.
3. Email/Telegram/desktop approval availability only when backed by real configuration.
4. Session list/revocation using the source-backed auth routes after payload/policy verification.
5. Pending device approvals with device/time/expiry and Approve/Deny.

### Actions and behavior

Require fresh verification for sensitive changes according to auth policy. Explain before enrolling a fourth authenticator that the oldest will be removed. Never show a setup secret again after enrollment.

### Layout and design

Show setup as a clear guided sequence and allow secure cancellation. Distinguish enrollment from factor proof. Desktop approval means the downloadable app; mobile remains future unless implemented.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. QR/setup secrets only in the active enrollment UI; no logging/analytics/screenshots with secrets.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test enrollment, invalid/replayed code, cancel, fourth-device removal, revocation, approval deny/expiry and concurrent attempts. Prevent removing the last usable recovery method without a defined recovery policy.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Sign-in methods -> verified email -> enroll/manage factors -> sessions -> pending desktop approvals -> recovery guidance. Separate enrollment wizard from challenge answering.

#### Copy and visual application

Make device labels and expiry understandable; highlight consequence before fourth TOTP activation removes the oldest. Show setup QR/secret only during enrollment and exclude it from shared screenshots.

#### Data and service boundary

Auth factors/setup/confirm/remove, sessions list/revoke and approvals routes exist in source. Trace current payloads/assurance; password change and factor removal use supported fresh-verification policy. Backup/recovery capability must be verified before presenting codes.

#### Required edge states

Cancel enrollment, invalid/replayed code, expired challenge, fourth device, last-factor removal, current-session revocation, unconfigured mail/Telegram, lost desktop and denial/timeout. Email-only second-step methods cannot silently satisfy stronger admin policy.

#### Traceability

J05; V10–V17, V22, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Usage

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /dashboard/usage (proposed).

### Job

Explain what was used, when, against which limit and remaining balance.

### Section plan

1. Period and timezone context.
2. Used/remaining/limit with clear zero/unlimited semantics from API.
3. Daily chart plus accessible tabular equivalent.
4. Recent usage table, filtering and pagination.
5. Exhausted-limit guidance and authorized export if implemented.

### Actions and behavior

Primary: inspect/filter usage. Filters are validated and shareable only within authorized account context. Export requires a defined backend contract.

### Layout and design

Charts support labels, keyboard alternatives and no color-only meaning. Mobile keeps table controls available with contained scrolling.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. Data scoped to authorized account/workspace; no shared caching.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test period boundaries/timezones, no usage, exhausted limit, delayed data, pagination, forbidden workspace and failure. Never calculate an authoritative credit balance solely in browser code.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Period/units -> used/remaining/limit -> daily chart + table alternative -> detail rows -> supported filter/page/export. Show last confirmed data context during refresh.

#### Copy and visual application

Use readable numeric alignment and plain definitions. Explain UTC credit period versus display timezone and show actual units.

#### Data and service boundary

Current account.access.usage/period supplies current data; do not invent a customer historical usage/export endpoint. Backend work must precede historical filters/pagination/export. Credit expenditure is a product action, never triggered by viewing this page.

#### Required edge states

Unknown vs zero, no usage, limit zero, exhausted/over-limit after staff limit reduction, UTC rollover, delayed refresh, unauthorized account switch and export failure. Distinguish unlimited where explicitly supported.

#### Traceability

J06; V06, V17–V20, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Dashboard overview

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /dashboard.

### Job

Show account access, the next useful task and a truthful summary.

### Section plan

1. Stable dashboard navigation and account context.
2. Actionable access state: uninvited, unverified, active, suspended or exhausted.
3. Credit/usage overview with period and accessible text.
4. Desktop availability and download/open action where supported.
5. Recent activity preview and links to focused pages.
6. Pending device approvals; staff entry only when authorized.

### Actions and behavior

Primary varies by state: confirm email, download app, review usage or contact support. Do not show equal-priority cards for every possible task.

### Layout and design

Keep useful existing account information; move long usage and security sections to child pages. No fabricated zeros while loading. Mobile reads in action-first order.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. All account data authorized through core API; neutral static shell only.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Verify every access state and role, staff-only account, customer+staff account, loading/empty/errors, period rollover, theme and mobile. Refresh/deep links must resolve without flashing restricted content.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Shell -> access/verification task if needed -> period-bound usage summary -> supported desktop action -> activity preview -> security/approval links. Customers should not have to scroll past staff management or marketing.

#### Copy and visual application

Heading welcomes the person without exposing email unnecessarily. Show exact task/action by state, including staff-only identity and dual customer/staff identity.

#### Data and service boundary

Core GET account is the initial authority. Use can_download, not a frontend approximation. Auth approvals may load independently. No client-only admin state can authorize a privileged request.

#### Required edge states

Public, unknown session, null access, unverified, active, zero remaining, suspended, staff-only, partial approvals failure, release unknown and account outage. Never render fake zeros or discard successful sections for unrelated widget failure.

#### Traceability

J02, J06, J07; V06, V09, V17–V23, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Features

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /features.

### Job

Explain what each product feature does and which parts are ready.

### Section plan

1. Brief workflow navigation with stable feature anchors.
2. Per-feature section: problem, actual capability, real screen, availability and limitation.
3. How the features share data; no fictional cross-feature automation.
4. Relevant pricing/access next step.

### Actions and behavior

Feature anchors are native links. CTA carries feature interest without implying checkout is live.

### Layout and design

Use a consistent alternating composition only when it helps reading. Do not distort screenshot aspect ratios. Provide readable captions and image enlargement with keyboard support if needed.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable; one canonical page initially. Do not generate thin feature-detail pages for search alone.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Every capability maps to docs/1-product/pricing-and-market/features or a verified implementation; Coming/Preview labels are consistent. Deep-linked anchors work on reload and keyboard focus is sensible.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Start with the four-step workflow and stable feature anchors. Then organize actual feature sections around Lists, phone-evidence review, outreach preview, deals/follow-up, map, collaboration and exports. Each has one job, proof image, readiness label and limitation before its CTA.

#### Copy and visual application

Headline proposal: 'A clearer workflow for every property lead.' Keep short headings condensed and body copy normal. Architectural crops are small separators; product screenshots do most of the explanatory work.

#### Data and service boundary

Reuse the source capability register and stable ids such as lists/skip/dialer/map/crm. Client controls do not change availability labels. Do not present a feature matrix as a configured live service.

#### Required edge states

Long capabilities/translated labels, missing screenshots, mixed working/preview states, hash deep links and mobile anchor navigation must remain understandable.

#### Traceability

V01–V06, V28, V30. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Request password reset

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /forgot-password (proposed).

### Job

Start recovery safely without revealing whether the email belongs to an account.

### Section plan

1. Email input and short explanation.
2. Generic acknowledgement with a resend cooldown.
3. Return to sign-in and support path.

### Actions and behavior

Primary: send reset instructions. Response wording and observable behavior must avoid straightforward account enumeration.

### Layout and design

Single-task page; pending, success, offline, rate-limit and verification-required states. Preserve email on retry.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. Receiving auth endpoint owns rate limit and any human-check requirement.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Confirm actual mail delivery in staging, generic response for known/unknown addresses, retry cooldown and no token in logs. Route is added only after email-link contracts are traced.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Email request -> generic acknowledgement -> cooldown/retry -> existing email link; include sign-in/support exits. Provider-only users get safe provider guidance without a revealing lookup.

#### Copy and visual application

Headline proposal: 'Get back to your workspace.' The success copy is generic: if an eligible account exists, instructions are on their way.

#### Data and service boundary

Auth POST password/forgot. Dedicated route is proposed; current sign-in reset action must still work or redirect deliberately. Endpoint abuse/human-check protection is a backend policy, not proof from a displayed widget.

#### Required edge states

Known/unknown address, malformed input, provider-only identity, 429, unconfigured notification service, mail failure and offline. Do not disclose different outcomes to enumerate accounts.

#### Traceability

J04; V07, V10–V13, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Complete landing-page remake

Status: **Main visual direction selected; detailed layout and copy proposed. Planning only.**
Route: /. Parent: [Web rebuild plan](web-rebuild/README.md).
Visual authority: [Selected Precision Studio direction](web-rebuild/05-selected-direction.md).

### Goal and scope

Remake the entire homepage from navigation to footer around Caller Whale's property-outreach workflow. Explain the desktop product, show genuine software evidence, communicate availability and lead to an appropriate access flow. The selected concept guides the whole composition; it is not a new hero above an otherwise untouched page.

Cover desktop/mobile, light/dark, copy, imagery, interactions, failure states, discovery and release acceptance. Other public pages inherit the shared selected style through their individual plans. Account/dashboard implementation remains a separate stage.

### Story and draft hero copy

Sequence: understand the job -> see the workflow -> inspect actual software -> understand individual/team use -> choose the next step.

- Overline: **Built for property outreach**.
- H1: **Your lists. Your next conversation.**
- Paragraph: **Organize property lists, review phone evidence and keep every follow-up in view.**
- Hero action: **Explore the workflow** -> /#workflow.
- Secondary text link: **See the desktop app** -> /#workspace.
- Header conversion action: **Request access** -> /#request-access.

“Tools for a more focused tomorrow” informs the editorial label style; use a business-specific public overline so visitors can identify the product immediately. Copy remains subject to capability/readiness review.

### Existing-section disposition

Source audit: Home in landing/web/src/pages.jsx and marketing wrappers in App.jsx. This is source evidence, not a completed visual audit.

| Current area | Decision | Replacement or improvement |
| --- | --- | --- |
| Header | Improve | Product/workflow/pricing, sign-in and one access action |
| Hero plus large Calls image | Remake | Layered residential architecture; product proof follows the workflow |
| Five subscriptions/one app strip | Replace | Workflow relationship; no automatic savings claim |
| Full feature-card grid | Remake | Editorial stories with selected genuine product screens |
| Four-screen tour | Improve | Current captures linked to specific work; reduce repetition |
| How it works/principles | Merge | One four-step workflow and compact continuity section |
| Audience grid | Improve | Clear individual/caller/closer/team use in open rows |
| Four pricing cards | Simplify | Pricing model preview linking to the tested builder |
| FAQ | Improve | Access, readiness, data, pricing and platform answers |
| Appended invite/waitlist blocks | Remake | One intentional access section, no duplicated forms |
| Footer | Improve | Useful product/legal/help links and theme control |

### Full page structure

#### 1. Header

Keep the production brand mark. Product -> /features; Workflow -> /#workflow; Pricing -> /pricing; Sign in -> /signin; Request access -> /#request-access. Signed-in visitors may see Open dashboard once session state is known, without blocking the public page or exposing staff tools.

Use a horizontal bar with a fine lower rule. Mobile menu has a real expanded-state button, logical focus, Escape dismissal and focus restoration. If sticky, ensure anchor targets/focus clear the header. No surprising control movement on scroll.

#### 2. Hero

Warm ivory, large condensed live-text headline and residential architecture extending from the right behind selected text edges. Preserve clear reading space, deliberate crop and restrained peach actions. The photograph provides property context; it is not an available property listing.

No fake trust badges, invented customer counts or sales claims. Mobile orders headline, paragraph and actions before the photo; reduce overlap when needed. Reserve image dimensions and retain readable text if the image fails.

#### 3. Workflow — /#workflow

Four numbered steps: **Import lists -> Review numbers -> Prepare calls -> Track follow-ups**. Open ordered structure with thin rules and brief supporting sentences. Phone review describes supplied evidence; call preparation does not imply launched live telephony.

Stack as a vertical ordered list on phones. Arrows are decorative. If a step is interactive, give it an actual destination; otherwise do not style it as a button.

#### 4. Product proof — /#workspace

Overline: **The workspace behind the outreach**. Heading: **Keep the conversation and the next step together.**

Show one substantial current product capture alongside three concise ideas: a list with context, a conversation with history, a follow-up with an owner. Choose the screenshot after checking current readiness. Calls must retain an adjacent **Sample workspace · calling preview** caption where applicable.

Use actual UI, not the concept image's generated rendering. Mobile puts explanation before the image. Provide an accessible enlargement if useful; tiny screenshot text must not be the only explanation. Preserve aspect ratio and safe sample data.

#### 5. Three editorial product stories

| Story | Evidence | Copy boundary |
| --- | --- | --- |
| Bring structure to the list | Current Lists/column mapping screen | Original data and actual offline scope |
| Review before reaching out | Phone-evidence review or call preparation | Rank supplied evidence; label calling preview |
| Keep the next step owned | Current tasks/history/handoff screen | Describe only verified assignment/follow-up behavior |

Each story has a short label, one heading, two or three useful points, real screenshot and relevant Features anchor. Vary composition where it helps reading; do not make three identical cards. Architecture supports these sections rather than replacing product evidence.

#### 6. Individual and team use

Heading proposal: **A clear next step, whoever owns it.** Explain a solo operator managing their list, a caller recording outcomes and a closer/team member receiving context. Use open rows and subtle rules; label preview-only role behavior.

Link to relevant feature details. No invented productivity, sales or seat claims beyond approved product/pricing sources.

#### 7. Data and continuity

Explain keeping original records, exports and the desktop workflow. State offline capability by operation: local work may continue; online calling, authorization or enrichment depend on connectivity as applicable. Never say every feature works offline.

Link to /security for verified details. No unverified encryption, certification or unlimited-processing promises.

#### 8. Pricing preview

Heading proposal: **Choose the tools your work needs.** Explain feature-based configuration and team choices from approved documents. **Build your plan** links to /pricing. Prefer a compact explanation to duplicating the full table; numbers remain visibly draft when not approved.

Reuse plan.js arithmetic if showing a quote. No homepage-only calculations, checkout or instant activation promise without the actual supporting flow.

#### 9. FAQ

Answer: What is Caller Whale for? What works today versus preview? Can I import my spreadsheet? What works offline? How do invitations/desktop access work? How is pricing structured?

Use accessible disclosures with answers present in initial HTML. Independent answers may stay open; opening another must not remove focused content. Avoid sensitive/internal URLs.

#### 10. Access section — /#request-access

One clear section explains the actual invitation/waitlist process. Email required; collect name/team/workflow context only if the receiving contract supports it. Marketing consent is explicit/separate where required.

Use **Request access** only when the service actually records/routes access requests; otherwise label submission **Join the waitlist** with honest supporting text. A receipt does not create an identity, workspace, invitation or download entitlement.

Keep /#waitlist as a compatibility anchor to this same section. Integrate the existing landing API contract; do not invent an endpoint or imply notification delivery when only storage succeeded.

Design idle, validating, submitting, accepted, duplicate, 429, offline and server-error states. Preserve input on recoverable errors and prevent duplicate submissions. If this endpoint requires human verification, its receiving backend validates it; auth's CAPTCHA does not protect unrelated forms. Handle expiration, blocked scripts and retries without losing text.

#### 11. Footer

Group Features/Pricing/Why Caller Whale; Contact/Security; Privacy/Terms; Sign in or Dashboard as appropriate. Theme selector offers system/light/dark with clear labels. No public admin/monitoring links, invented social links, unowned support address or repeated access form.

### Components, assets and states

Define navigation/mobile menu, layered hero, workflow, section heading, screenshot/caption/enlargement, story row, audience row, pricing preview, FAQ, access form, messages, footer and theme selector. Each has hover/focus/busy/open/disabled and applicable error states. Static content should not wait behind unnecessary loading animations.

Asset manifest: residential hero with intentional desktop/mobile crops; separate account photo for the later auth stage; fresh Lists/evidence/follow-up captures and labeled Calls preview; licensed condensed display font with tested fallback; readable body font; factual social preview; one reviewed copy source. Audit old Turf branding, private names/numbers/addresses and stale UI before publication.

Supply responsive sources, dimensions, focal points and captions. Load the hero promptly and lower images lazily. Do not use the concept sheet as the live hero or bake headings into a bitmap.

### Mobile, themes and accessibility

Review 360/390px phones, 768px tablet and 1024/1440px desktop plus 200% zoom. Keep semantic headings, real text, readable labels, keyboard focus and skip link. No accidental page overflow. Large app images need a deliberate viewing strategy rather than unreadable miniatures.

Dark mode rebalances surfaces, photo contrast, rules and screenshot framing; it does not invert photos. Peach uses charcoal text. Start with system preference and remember an explicit choice. Respect reduced motion; content/links remain readable without JS and form limitations/fallbacks are clear.

### Discovery and integrations

Keep / canonical/indexable with useful prerendered content, accurate title/description/Open Graph and sitemap inclusion from the route registry. Robots references the production sitemap. Account/staff search rules remain in the shared discovery/security plans; do not advertise /admin in crawler files.

Keep /features anchors, /pricing and /#waitlist compatibility. Verify www/trailing-slash/404 behavior, landing API exact-origin CORS/preflight, input limits and abuse controls. Keep strict CSP; review intended Cloudflare/analytics integrations individually instead of adding unsafe-inline.

Use [experience](web-rebuild/01-experience.md), [discovery](web-rebuild/02-discovery.md), [security](web-rebuild/03-security.md) and [delivery](web-rebuild/04-delivery.md) requirements. The visual remake implies no DNS/framework/provider or signup-policy changes.

### Work sequence

1. Capture current desktop/mobile baseline; validate every source-section disposition and useful part to retain.
2. Produce full-height desktop/mobile light/dark compositions; finalize hero crop, display font and all eleven sections.
3. Define tokens/components and reviewed copy/asset manifests without duplicating pricing/capability sources.
4. Implement header, hero, workflow and product proof; verify layering, layout, keyboard and crop behavior.
5. Implement stories, individual/team use, continuity and pricing preview with honest readiness labels.
6. Integrate FAQ, the single access form/legacy anchor and footer with actual API and notification states.
7. Check accessibility, motion, performance, raw HTML, discovery artifacts, CSP and actual API behavior.
8. Review in staging; release only affected components during the later implementation task, then verify live.

### Acceptance evidence

Traceability: J01 in [journeys](web-rebuild/07-journeys-permissions.md), V01–V07/V18/V27–V30 in [verification](web-rebuild/12-verification-matrix.md), plus selected-direction/content/asset gates. Every page section is required alongside shared contracts.

- Every section reviewed; no untouched repeated-card page hidden below a new hero.
- Full-height desktop/mobile light/dark captures match the selected typography, layering and business focus.
- Every CTA/anchor works, including old waitlist links; no fictitious checkout or automatic access.
- Requests tested across success/failure; human verification and notification delivery independently verified if used.
- Claims/readiness/pricing checked; screenshots genuine, current and safe for publication.
- Keyboard/focus/zoom/reduced-motion/image fallback/no-JS content and loading performance checked.
- Deployed canonical/sitemap/robots/raw HTML/CSP/CORS verified during release. Planning/local design is not reported as live completion.

---

## Not found

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: Any unknown URL.

### Job

Explain a missing page and offer a useful valid destination.

### Section plan

1. Plain missing-page heading.
2. Home and sign-in/dashboard links appropriate to known session state.
3. Optional support link without echoing sensitive query data.

### Actions and behavior

Primary: return to a safe known page. Preserve real HTTP 404; do not redirect every unknown URL to home.

### Layout and design

Use the relevant minimal shell with no repetitive promotional forms or fake search results.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; excluded from sitemap. Unknown admin-like URLs must not reveal staff page hints.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Check direct request, nested route, malformed query, trailing slash and client navigation. Raw HTTP and browser view agree; private route names are not suggested.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

A concise real 404 -> explanation -> Home and appropriate sign-in/dashboard path -> support if useful. No public search suggestions for staff paths.

#### Copy and visual application

Match shared type/spacing, with minimal decoration. Avoid echoing the full unknown query or recovery token into visible text or analytics.

#### Data and service boundary

Actual server status and frontend route resolution agree. Unknown nested routes must not be automatically served with a 200 marketing document or redirected home.

#### Required edge states

Anonymous/signed-in, stale old path, malformed query, encoded path, deep refresh and client-side back navigation. Public not-found view must not leak whether an admin resource exists.

#### Traceability

V01–V06, V19, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Pricing

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /pricing.

### Job

Let people understand feature-based costs and compare a useful configuration without misleading purchase claims.

### Section plan

1. Pricing status and billing assumptions.
2. Team size and feature selections with a persistent local total.
3. Per-feature seat counts and tier rules.
4. Included items, limits and extras.
5. Ready-made configurations opening the same builder.
6. Clear summary and access/contact next step.

### Actions and behavior

Primary: discuss/request the selected configuration. Builder selections survive a recoverable error; do not add a payment button until billing exists.

### Layout and design

Reuse tested plan arithmetic. Keep configuration and summary together on desktop; mobile summary is collapsible without hiding the total or covering controls. Show breakdown before dense comparison detail.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable and sitemap. Do not mark draft prices as purchasable offers in structured data.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Existing arithmetic tests remain authoritative. Test minimum/maximum seats, feature Off, mixed seat counts, caps and extras; copied/shared configurations contain no private information.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Page heading/status -> team size -> feature/seat configuration -> price breakdown -> ready-made configuration shortcuts -> limits/assumptions -> access/contact action. Keep the compact summary visible alongside controls without covering mobile content.

#### Copy and visual application

Headline proposal: 'Choose the tools your work needs.' Call prices draft when unresolved. Explain software versus metered/extras cost and the actual unit beside every number.

#### Data and service boundary

plan.js and approved feature documents own arithmetic. A quote is an estimate/configuration, not a subscription purchase. No checkout or automatic entitlement endpoint is assumed. Validate any URL-shared configuration against a versioned schema.

#### Required edge states

Feature off, zero/maximum/invalid seats, per-feature people counts, incompatible choices, long currency labels, outdated shared quote and reload restore need explicit behavior. No automatic currency conversion without a supported contract.

#### Traceability

V01, V03, V06, V09, V30 plus existing pricing arithmetic boundary tests. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Privacy

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /privacy.

### Job

Explain what data is collected, why, where it goes and how to exercise privacy choices.

### Section plan

1. Responsible business and effective date.
2. Account, contact, product and security data categories.
3. Purposes, service providers, retention and deletion.
4. Cookies/analytics and choices.
5. Contact and revision history.

### Actions and behavior

Policy links work without account access. Contact/privacy requests use a genuine supported channel.

### Layout and design

Comfortable reading width with section anchors. Keep promotional CTAs out. Legal review is an owner responsibility, and source facts must be supplied before publication.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable; include in sitemap once substantive/current. No policy placeholders presented as final.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Review against actual auth, notification, hosting and analytics choices. Retention numbers are explicit approved values, not invented defaults. Test print and mobile reading.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Readable summary -> responsible business/date -> data categories/purposes -> processors/transfers -> retention/choices/deletion -> cookies -> contact -> version history. Use section links and a print-friendly view.

#### Copy and visual application

Use plain specific language matching the chosen services and actual controls. A plan marked 'requires legal review' must not be shipped as a final policy without business approval.

#### Data and service boundary

Content owner supplies actual responsible entity, jurisdiction/contact, processors, purposes and retention. Do not copy current example mail addresses or invent retention periods.

#### Required edge states

Long legal text, print, zoom, link changes and consent-policy mismatch. Policy remains accessible without signing in or loading optional tracking.

#### Traceability

V01–V06, V28, V30. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Choose a new password

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /reset-password (proposed; validate email contract).

### Job

Use a recovery link to choose a compliant password and explain the resulting session changes.

### Section plan

1. Link validation state without exposing the token.
2. Password rules/reveal and local confirm field.
3. Save result with sign-in next step.
4. Invalid/expired/used link route back to recovery.

### Actions and behavior

Primary: set password once. Server validates policy and invalidates sessions according to auth's contract. Do not automatically imply provider-only accounts have a local password.

### Layout and design

Keep token hidden and scrubbed after capture. Retain user-entered password only as needed in memory during a recoverable in-page failure; never persist it.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap; no-store and restrictive referrer policy.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test policy mismatch, link expiry/replay, double submit and revoked existing sessions. Confirm issued links reach this route or a tested compatibility adapter.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Capture/scrub token -> choose password with policy -> local confirm -> submit -> explain sessions/sign-in -> next step. Keep the form accessible after safe validation errors without persisting secrets.

#### Copy and visual application

Headline proposal: 'Choose a new password.' Describe session invalidation only according to the auth response/contract.

#### Data and service boundary

Auth POST password/reset with actual reset proof and new password shape from OpenAPI/client. Route compatibility for previously issued links is required before launch.

#### Required edge states

Missing/expired/used proof, password policy mismatch, provider-only account, response lost after commit, repeated submit and old sessions still running. Reconcile without silently retrying a possibly completed reset.

#### Traceability

J04; V10, V11, V17, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Public security

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /security.

### Job

Describe actual protection and data handling so buyers can make an informed decision.

### Section plan

1. Security overview in plain language.
2. Central identity, account access and second-step options.
3. Data location, transport, retention and deletion facts with verified scope.
4. Public security contact and reporting route.
5. Known limitations and policy links.

### Actions and behavior

Primary: contact security/support. Link to Privacy; do not expose staff tools or internal system addresses.

### Layout and design

Use short factual sections and a readable policy layout. Keep claims distinct from planned safeguards.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable and sitemap. Never list admin/monitoring URLs in public search content.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Security statements trace to current controls and configured behavior. No unsupported certification, encryption-at-rest or uptime promises. A report route has a real accountable recipient.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Overview -> identity/session controls -> access/role boundaries -> data/desktop behavior -> retention/deletion facts -> report/contact -> policy links. Link the actual supported reporting channel, not staff tools.

#### Copy and visual application

Headline proposal: 'Clear about your data and access.' Use evidence-led wording, minimal architectural decoration and readable paragraphs.

#### Data and service boundary

Auth/core/notification/data owners confirm each statement. A security feature existing in source is not proof of production configuration. Keep exact internal topology and admin routes out of public copy.

#### Required edge states

Unavailable reporting form/channel, unsupported assurances and policy changes have assigned owners; do not fill gaps with generic claims. Never publish an unverified compliance badge.

#### Traceability

V01–V06, V28, V30. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Sign in

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /signin.

### Job

Complete authentication and land the person in the right allowed place.

### Section plan

1. Recognizable compact account shell.
2. Google/Apple availability based on central provider configuration.
3. Email/password with reveal control and forgot-password link.
4. Conditional human verification.
5. Second-step challenge and recovery/error states.

### Actions and behavior

Primary: sign in. Provider starts use auth; disabled/unconfigured providers explain availability rather than pretend a flow succeeded. Allowlisted local next only.

### Layout and design

Follow the [selected direction](web-rebuild/05-selected-direction.md): a narrow residential architecture panel with concise return-to-work copy beside a calm ivory form, condensed display heading, readable fields, low-radius controls and peach action. On mobile prioritize the form and remove/shorten the decorative panel. Email-first is a sequencing concept, not implemented passwordless access or permission to change auth policy.

Keep button hierarchy calm; do not add unrelated promotional panels. Preserve email on failure. Model callback pending, challenge, wrong account, expired session, rate limit and offline separately.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex in initial HTML/header; never sitemap. Scrub provider callback code immediately and exclude account URLs from telemetry.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Exercise email and each configured provider through auth, exchange, refresh, gateway preflight and /account. Callback exchange is single-use/deduplicated. Success returns to a valid requested page or dashboard.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Entry -> provider choice or email first -> password -> required second step -> account loading -> valid destination. Back/edit-email is explicit and does not send an account-existence query. OAuth callback pending is its own state.

#### Copy and visual application

Use the selected architectural side panel and calm form. First title 'Welcome back'; later headings describe the current task. Form errors remain close to the relevant action, not over the image.

#### Data and service boundary

Bootstrap core auth/service, auth providers/security, POST sessions, POST OAuth start/exchange, then core account. Session storage decision D04 and callback/refresh single-flight are prerequisites.

#### Required edge states

Configured-but-unavailable provider, wrong account, emailfirst Back, missing human token, blocked script, wrong password, challenge, exchange replay, account API failure and next-target rejection. Keep valid auth distinct from refused product access.

#### Traceability

J02, J05; V08–V19, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Sign up

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /signup.

### Job

Create an account under the chosen access policy with clear password and verification guidance.

### Section plan

1. Invitation/public-registration explanation from policy.
2. Supported name/email fields and password.
3. Live password checklist from auth policy, optional confirm-password local check.
4. Conditional human verification and configured provider signup.
5. Relevant policy links and confirmation next step.

### Actions and behavior

Primary: create account when permitted; otherwise explain/request invitation. A new identity does not automatically grant a workspace or staff access.

### Layout and design

Show requirements before failure; show field-level guidance and preserve non-sensitive inputs. Do not collect age without an approved purpose. Warn clearly before leaving an incomplete form only where useful.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap. Signup policy and human verification are independent server controls.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Test invitation matching, uninvited signup policy, malformed/duplicate email, all password rules, missing/replayed CAPTCHA, provider signup and email delivery. No dev token exposure.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Invitation/access explanation -> supported provider or email/password -> minimal profile -> email ownership step -> core entitlement check -> dashboard/access state. Keep an already registered person a clear route to sign in.

#### Copy and visual application

Headline proposal: 'Get your workspace started.' Display password checklist before submit. A confirm field is local only; unsupported username/age fields are not silently stored in identity.

#### Data and service boundary

POST auth accounts/OAuth, email verify/resend, then core account activation. Source invitation behavior is email-bound; do not mint fictitious invitation proofs or expose invitation details to an unverified caller.

#### Required edge states

Invitation-only refusal, wrong invited email/provider, duplicate identity, existing account, partial identity-created/email-failed, expired proof, validation and CAPTCHA replay. Never create a second account as a retry shortcut.

#### Traceability

J03; V09–V15, V18, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Staff activity and audit

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

Explain who changed what and the authoritative outcome while keeping sensitive payloads out of operational views.

Read-only activity rows with actor, action, target, timestamp/timezone and safe summary; details reveal only allowed redacted fields. Filtering/paging/export need explicit support and counts must reflect scope.

### Actions and safeguards

Inspect/copy a safe reference; authorized export only after backend contract. Audit rows cannot be edited/deleted through ordinary UI. Distinguish action committed from email send failed and request denied from unknown result.

### Data and dependencies

Core /api/v1/platform/activity exists. Required additional events for elevation start/end/denial, sensitive auth operations and correlation are a backend gap if not present. Retention/storage protection is an operations policy, not a visual badge.

### Failure and recovery states

Empty versus no matches, unavailable history, partial older data and permission loss have honest states. No private request bodies, token URLs or setup secrets appear in filters or exports.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V25, V27 and V28; compare actual mutation transaction/event, redaction, timezone and search/export scope. Read-only UI alone does not establish tamper-proof storage.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## Invitations and customer access

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

List pending/active/suspended invitations and manage one person's product access without confusing a saved record with email delivery.

Table: invited email/name, status, monthly limit, used this period, last use and delivery state. Filters/search/page state need actual backend contracts; current source list is bounded to 1000. Keep selected row/context while a detail drawer opens.

### Actions and safeguards

Invite requires email and monthly limit, optional supported name/note. Show created-but-not-emailed separately. Resend is explicit and controlled. Limit edits show current/new value and period effect. Suspend/reactivate/withdraw use the actual valid transition; pending cannot be forced active. Do not suspend yourself or staff through a customer-access action.

### Data and dependencies

Core /api/v1/platform/invitations, per-id PATCH/DELETE, resend and usage routes exist in source. Pagination, optimistic version checks and result reconciliation beyond current responses are backend dependencies.

### Failure and recovery states

Empty, mail unavailable, duplicate email, bad limit, actor expired, target changed, create succeeded/mail failed and uncertain mutation are separate states. Preserve safe draft on recoverable errors; never persist private notes in public browser storage.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V22–V25, V27 and V28; prove role/target/expiry refusal at API and exactly one audited mutation. Test resend without duplicate invitation creation.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## Private monitoring in admin mode

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

Show Grafana only during authorized staff mode without creating a standalone public monitoring product.

Contained monitoring view with loading/result/error state, clear Return/Exit controls and an accessible title. Do not duplicate Coolify terminal/database administration or expose connection credentials.

### Actions and safeguards

Open the existing private proxy session through the gateway's supported path after valid elevation. Expiry/logout/revocation closes the frame and invalidates the server session. Request polling/auto-refresh cannot count as meaningful human presence.

### Data and dependencies

Gateway /staff/monitoring with private proxy and core whoami checks is the existing integration concept. Verify cookie/path/frame/CSP rules and bind monitoring to scoped elevation. Existing example limits must be reconciled with the fresh-per-entry policy.

### Failure and recovery states

Frame blocked, no monitoring configured, denied, expired, network failure and proxy/core unavailable get specific safe explanations and a valid re-entry route. Never fall back to opening a public Grafana hostname.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V19, V22, V23, V26 and V29; direct-document access, absent/expired session, cross-origin framing, background refresh, multi-tab logout and private service network boundaries.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## People and access review

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

Find a person, understand identity versus customer/staff access and perform only authorized access changes.

Table with supported identity/verification/access summary, selected detail and safe links to relevant invitation/workspace context. Clearly distinguish auth identity, product entitlement and platform role. Never show passwords, refresh tokens or factor seeds.

### Actions and safeguards

Access changes must describe which layer changes. Disabling a product user is not silently deleting Firebase identity, deleting records or removing staff status. Staff-related changes direct the owner to Staff management; avoid self-lockout and last-owner hazards.

### Data and dependencies

Core /api/v1/platform/people and per-id access route exist. Exact actor/target restrictions and identity/session revocation effects need source/staging confirmation; do not claim a global auth ban from a core-only disabled flag.

### Failure and recovery states

Duplicate/matching identities, no invitation, provider mismatch, role removed mid-view, conflict and dependency outage get distinct explanations. Private detail disappears on loss of permission.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V09, V17, V22–V25 and V28; validate same-email/provider edge cases and API authorization, with redacted diagnostics.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## Platform staff management

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

Let the platform owner manage administrators with explicit privileges and fresh verification.

Current owner/admin roster, role explanation, selected staff detail and change history where supported. Explain platform owner versus customer workspace owner. Owner bootstrap is a server operation, not public self-registration.

### Actions and safeguards

Only an elevated platform owner can name/remove platform admins. Confirm exact person/role/effect and require appropriate fresh proof. An admin cannot promote themselves. Keep recoverable owner access; no owner deletion/demotion control inferred from generic staff endpoints.

### Data and dependencies

Core /api/v1/platform/staff GET/POST exists; owner-only checks must be tested. Session/elevation invalidation for removed staff is a required integration contract, not just removing a row from the UI.

### Failure and recovery states

Non-owner read/deny according to endpoint policy, unknown person, stale role, attempted self-promotion, owner safety restriction and revoked actor must be covered. No automatic retry of a privilege change.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V22–V25 and V28; exercise direct API attempts by admin/customer, existing elevated sessions after removal, correct target confirmation and immutable audit semantics as implemented.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## Workspace management

Status: Proposed staff-mode area; planning only. No public page/URL.
Parent: [Admin mode](web-rebuild/pages/admin-mode.md). Shared: [Journeys/permissions](web-rebuild/07-journeys-permissions.md).

### Job and layout

Review customer workspace/access summaries and perform authorized account-management actions without browsing arbitrary CRM records.

Filterable list and selected workspace detail: identity, owner contact as authorized, suspension, plan/status/period and server usage units. Keep actual credit data distinct from legacy minute/subscription fields. Totals describe only the returned scope.

### Actions and safeguards

Authorized suspension and owner-restricted plan/unlimited changes use a clear target/effect confirmation and reason/audit where supported. Do not make read-only payment records look like functioning billing/refunds. No customer-record impersonation button without a separately approved audited policy.

### Data and dependencies

Core /api/v1/platform/organizations and per-id suspend/subscription plus related platform routes exist. Document exact methods/payload/owner rules from source before UI. Search/pagination/export/versioning may need backend work.

### Failure and recovery states

Empty, partial summary, unsupported legacy billing fields, permission denied, stale target and pending/unknown write must be represented. Refresh target after a mutation rather than update every summary from an assumption.

All actions require server-authorized staff scope and unexpired elevation. Preserve list context/focus on safe drawer close; no sensitive persistent client cache. Public navigation/search/sitemap never include this area.

### Acceptance

V20, V22–V25 and V28; verify role scopes, changed target, monetary units/periods and audit. A platform overview does not grant access to CRM data.

Apply [component states](web-rebuild/09-components-interactions.md) and [verification matrix](web-rebuild/12-verification-matrix.md) in desktop/mobile light/dark.

---

## Terms

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /terms.

### Job

State supported service terms and access conditions accurately.

### Section plan

1. Responsible business, date and scope.
2. Invitation/access model and acceptable use.
3. Features, availability and limitations.
4. Pricing/billing/cancellation only where actually offered.
5. Suspension, responsibility, dispute/contact and revisions.

### Actions and behavior

Link to relevant policies; capture acceptance/version only when legally and operationally required by the approved signup design.

### Layout and design

Match Privacy's reading layout. No marketing signup overlay while reading.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Public/indexable; sitemap once approved/current. Document legal review status in the plan, not misleading production copy.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Obtain owner/legal approval before declaring terms final. Cross-check live sale/access rules; document how material updates are communicated.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Business/date/scope -> product access/readiness -> acceptable use -> commercial terms only if applicable -> suspension/responsibilities -> contact/disputes -> changes. Reading page shares the visual system without oversized architecture.

#### Copy and visual application

Describe invitation access and draft pricing accurately. Avoid free-trial/purchase/refund wording not supported by the approved offer.

#### Data and service boundary

Business/legal owner approves the text; engineering documents what version/acceptance can actually be recorded. An arbitrary 'by continuing' sentence is not a substitute for a reviewed acceptance model.

#### Required edge states

Old policy links, accessibility/print, policy revision and not-yet-approved commercial rules must be handled deliberately. Preserve accepted version history if collected.

#### Traceability

V01–V06, V28, V30. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.

---

## Confirm email

Status: Proposed; planning only. Parent: [Web rebuild plan](web-rebuild/README.md).
Route/state: /verify.

### Job

Complete email ownership proof with a clear result and next step.

### Section plan

1. Minimal account shell and validating state.
2. Success, already handled, invalid, expired and incomplete-link states.
3. Appropriate dashboard/sign-in link and resend path.

### Actions and behavior

Consume the actual auth-issued token once. Remove it from history after capture; deduplicate development/re-render attempts. Refresh account claims only after successful verification.

### Layout and design

Avoid a spinner with no explanation or timeout path. Resending follows cooldown without exposing account existence.
Apply [shared experience rules](web-rebuild/01-experience.md), including light/dark, keyboard access and responsive review.

### Discovery and data protection

Noindex; no sitemap; no-store and restrictive referrer policy for token-bearing documents.
Apply [discovery](web-rebuild/02-discovery.md) and [security](web-rebuild/03-security.md) contracts.

### Page acceptance

Use real staging email links and test missing, expired, replayed and wrong token; reload/back must not accidentally produce misleading success or repeat changes.
Record desktop/mobile light/dark evidence and loading, empty, success and failure states as applicable. Mark unsupported states explicitly rather than silently omit them.

### Detailed implementation brief

#### Layout and sequence

Capture incoming proof -> scrub address -> validating -> confirmed/already handled/expired/invalid -> safe sign-in/dashboard/resend next step. Refresh auth claim before reloading entitlement after success.

#### Copy and visual application

Minimal task layout with a useful result heading. Avoid redirecting so quickly the person cannot read what happened.

#### Data and service boundary

Auth POST email/verify and email/resend. Trace the actual sent email route. Deduplicate token use; keep transient proof in memory only and never save it with a theme preference.

#### Required edge states

Missing token, reused link, older link after resend, expired proof, wrong signed-in identity, network ambiguity and concurrent tabs. Do not claim success merely because a second request says token used.

#### Traceability

J03; V09, V10, V17, V27, V28. See [verification matrix](web-rebuild/12-verification-matrix.md), [contracts](web-rebuild/06-architecture-contracts.md) and [component/state rules](web-rebuild/09-components-interactions.md). Acceptance requires implementation evidence; this brief does not claim those integrations already work.
