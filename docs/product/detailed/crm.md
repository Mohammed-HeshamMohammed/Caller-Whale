# CRM

Where the leads live: who owns each one, what happened, and what comes next. Every other part of Caller Whale feeds the CRM or
works from it.

**State:** in progress, not finished, in the desktop and web apps, on Caller Whale's own server. Code: `apps/crm` (the screens),
`services/crm-core` (the server, which also runs as `crm-merge` and `crm-outbox` for its background work). Changes appear for the
rest of the team as they happen.

## The screens

| Screen | What it is for |
| --- | --- |
| **Overview** | "Needs you today": overdue callbacks, work to hand on, emails waiting, lists a client asked to change. Then today's results. |
| **Leads** | Every lead the person may see, with search, filters, tags and stages. Opening one shows its details, history and next step. |
| **Calls** | The dialer and the call log. (The dialer still shows its demo; see [dialer and SMS](dialer-and-sms.md).) |
| **Deals** | The pipeline: each deal in its stage, up to "Closed won" or "Closed lost". |
| **Handoffs** | Leads passed between people, waiting to be accepted or declined. |
| **Tasks** | Callbacks, follow-ups and appointments, with dates. |
| **Calendar** | Tasks and appointments by day. |
| **Inbox** | Team chats and groups. See [team chat and inbox](team-chat-and-inbox.md). |
| **Mail** | Email with leads. |
| **Source lists** | The lists that were imported, and their imports. See [lists and importing](lists-and-importing.md). |
| **Skip Tracing** | Checking a list's numbers. See [skip tracing](skip-tracing.md). |
| **Team** | People, teams and roles; who is calling now; each person's numbers. |
| **Reports** | Calls, people reached, appointments, deals won and their value, by person, team and client. |

## A lead's life

- **Owner.** Every lead belongs to one person. A team lead shares leads out, or lets callers claim them from the team's pool, up to
  a limit of open leads each.
- **Stage and next step.** Each call result moves the lead's stage, and the next step gets a date. A callback becomes a task.
- **Notes, files and tags.** Notes on every lead; files (PDF, Word, Excel, photos up to 25 MB), each scanned for viruses before
  anyone can open it; agency and team tags.
- **Merge.** Two copies of the same person can be merged. Their notes, calls, tasks, deals and tags move to one. It can be undone
  for 7 days.
- **Archive.** Callers archive; only the owner or an admin deletes a lead for good.
- **Keeping time.** The owner sets how long an unworked lead is kept. Nothing is deleted by itself: the owner removes what is due.

## Handoffs, booking and deals

- **Handoff.** A caller asks to pass a lead to someone else in the team. The lead only moves when that person accepts. Until then
  it stays with the caller.
- **Booking.** A caller books a meeting in a closer's free time. Closers set their hours; with Google Calendar connected, their busy
  times are left out and the booking appears in a "Caller Whale" calendar of their own. Caller Whale never reads their other events.
- **Deals.** A deal moves through the agency's stages (or a client's own). When it is "Closed won", the closer and the caller who
  booked it are both credited, and the lead closes.
- **Commissions** (optional, off until the owner turns them on): an amount per appointment and a share of each won deal, by role or
  person. Caller Whale counts it; it never pays anyone.

## Teams and roles

| Role | May |
| --- | --- |
| **Owner** | Everything, including billing, deleting leads for good and closing the agency. One per agency. |
| **Admin** | Run the agency: people, teams, clients, lists, settings. |
| **Team lead** (manager), **deputy** | Run their own teams: share out leads, set tasks, join calls, see the team's numbers. |
| **Closer** | Take handed-off and booked leads, work deals. |
| **Caller** (agent) | Call and text their leads, write down results, book and hand off. |
| **Researcher** | Bring lists in and check them. |
| **Client** | See only what the agency chooses to share. |
| **Solo** | One person doing it all, with a screen sized for one. |

Team settings decide whether callers may claim leads, how many open leads one caller may hold, whether callers see each other's
numbers, and whether they may see (but not change) all the team's leads.

## Clients

An agency often calls for someone else: an investor, a brokerage. Each one is a **client** in Caller Whale. A list and its leads
can belong to a client; scripts and pipeline stages can be the client's own. The agency chooses what to share with the client's
people: a lead, a call, a deal, a file. A client who wants to approve lists first gets them before anyone calls.

## For managers

- **Live team view:** who is available, on a call or on a break.
- **Call review:** team leads score a call against the agency's checklist (1 to 5 per item) and leave a comment.
- **Scripts:** one per client, with a team's own version if it wants one. Callers read them; they don't change them.
- **Weekly or monthly reports** by email: calls, reached, appointments, deals won. Never a lead's details.
- **Training material** assigned to people, with a due date and progress.
- **Setup checklist** for a new agency: name, hours, first team, first client, invitations, two-step sign-in, the data agreement.

## Getting leads in from elsewhere

- **Website forms.** The agency makes a form and puts it on its own website. Each answer becomes a lead, with the consent wording
  the person ticked.
- **Keys for outside tools.** Another tool can add leads and read leads and deals. A key can never call, text or spend.
- **Events out.** Caller Whale can tell another system when a lead is booked or a deal is won.
- **Sending a lead to another agency.** With the person's agreement, a lead can be referred to another Caller Whale agency, which
  accepts or declines it. Only the name, phone, email, address and a note go; any block on the number goes with them.

## A person's data request

When someone asks what an agency holds on them, or asks to be deleted, the owner or an admin finds every record with their phone
or email, exports it as one file, or deletes all of it. Their number stays blocked so they are not called again.

## Diagrams

[A handoff](../../flow-charts/a-handoff.md) and [the path of a lead](../../flow-charts/lead-journey.md).
