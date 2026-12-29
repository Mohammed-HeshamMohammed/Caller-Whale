# CRM

Where the leads live: who owns each one, what happened, and what comes next. Every other part of Caller Whale feeds the CRM or
works from it.

**State:** in progress, not finished, in the desktop and web apps, on Caller Whale's own server. Code: `apps/crm` (the screens),
`services/crm-core` (the server, which also runs as `crm-merge` and `crm-outbox` for its background work). Changes appear for the
rest of the team as they happen.

## In pictures

### The screens

```mermaid
mindmap
  root((The CRM))
    Every day
      Overview: needs you today
      Tasks
      Calendar
    Leads
      Leads
      Source lists
      Skip Tracing
    Talking
      Calls
      Inbox
      Mail
    Closing
      Handoffs
      Deals
    Running the team
      Team
      Reports
```

### A lead's life

```mermaid
flowchart TB
    P["The team's pool"] -->|"shared out or claimed"| O["One owner"]
    O --> C["A call or a text"]
    C --> R{"The result"}
    R -->|"no answer"| C
    R -->|"call back"| T["A callback task"] --> C
    R -->|"not interested"| CL["Closed"]
    R -->|"do not call"| B["❌ Number blocked"]
    R -->|"interested"| H{"Hand off<br/>or book?"}
    H -->|"hand off"| W{"The closer"}
    W -->|"accepts"| D["A deal through its stages"]
    W -->|"declines"| O
    H -->|"book"| K["A meeting in<br/>the closer's free time"] --> D
    D --> G["✅ Closed won: closer and<br/>caller both credited"]
    D --> X["❌ Closed lost,<br/>with a reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class X,B stop
    class T wait
    class R,H,W ask
```

### Who may do what

```mermaid
flowchart TB
    OW["Owner<br/>everything, billing, deleting for good"] --> AD["Admin<br/>people, teams, clients, settings"]
    AD --> TL["Team lead and deputy<br/>their own teams"]
    TL --> CL["Closer<br/>handed-off and booked leads"]
    TL --> CA["Caller<br/>their own leads"]
    TL --> RE["Researcher<br/>lists in, checked"]
    OW -.->|"chooses what to share"| CI["Client<br/>only what is shared"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OW,TL,CL,CA,RE,CI person
```

### Leads in, and out

```mermaid
flowchart TB
    F["Website forms"] --> L["Leads"]
    K["Keys for outside tools"] -->|"add, read"| L
    K -->|"call, text, spend"| X["❌ Never"]
    R["Another agency,<br/>with the person's agreement"] --> Q{"Accepted?"}
    Q -->|"Yes"| L
    Q -->|"No"| N["Stays there"]
    L -->|"booked, won"| E["Events out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class Q ask
```

### A person's data request

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner or an admin finds<br/>every record by phone or email"]
    F --> W{"What did they ask?"}
    W -->|"To see it"| X["Exported as one file"]
    W -->|"To be deleted"| D["The owner deletes all of it,<br/>with the second step"]
    D --> B["❌ Their number<br/>stays blocked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B stop
    class W ask
```

## The screens

| Screen | What it is for |
| --- | --- |
| **Overview** | "Needs you today": overdue callbacks, work to hand on, emails waiting, lists a client asked to change. Then today's results. |
| **Leads** | Every lead the person may see, with counts at the top (callbacks due, never called), search, filters (stage, person, phone quality, callback due) shown as chips that can be cleared, and bulk changes. Opening one shows its heading (stage and callback), summary, notes (the note box is above them), the source record, and a Next step panel: the open task, the stage as a row of buttons, the callback with a Clear button, and the person responsible. Names start every word with a capital letter ([D428](../../../2-work/plans/in-depth/all-in-one.md)). |
| **Calls** | The dialer and the call log. Calls go through the dialer where it is set up (built, to review); see [calling from the CRM](dialer-and-sms.md#calling-from-the-crm). The header counts the queue, callbacks due and today's calls reached. The queue can be searched and filtered (all, due now, callbacks, never called) and marks a callback whose time has come. The outcomes are grouped: reached them, did not reach them, bad data. During a call there is **Mute** and a **Handoff form** to fill in as the lead talks. The call log is a sortable table with period, outcome and caller filters and a CSV download. Calls to numbers that are not leads are in it for 90 days: a caller sees theirs, someone who sees the whole agency everyone's. |
| **Deals** | The pipeline: each deal in its stage, up to "Closed won" or "Closed lost". |
| **Handoffs** | Leads passed between people, waiting to be accepted or declined, with the handoff form's questions and answers. |
| **Tasks** | Callbacks, follow-ups and appointments, with dates. |
| **Calendar** | Tasks and appointments by day. |
| **Inbox** | Texts with leads, and the team's chats and groups, newest first. A lead's texts are one conversation, answered by one person; a team lead, an admin or the owner can take it over and hand it back. When a text may not go, the conversation says why where the message box would be, with what helps: see [when a text or an email cannot go](#when-a-text-or-an-email-cannot-go). The **SMS** button beside a call opens the same conversation without leaving the call. See [team chat and inbox](team-chat-and-inbox.md). |
| **A number that is not a lead** | A text from one shows in the Inbox as "Not a lead yet", to whoever answers unknown people on the number it was sent to, their team lead, the owner and admins. **Add as a lead** asks for a name; **It is one of my leads** gives a lead there is this number. The texts move to that lead, and only then can anyone text back. Callers see the last four digits and cannot change a lead's number ([D447](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Conversation with a client** | Each client has one, under Partner in the Inbox. It opens by itself once the client's first person has signed in and someone at the agency uses Caller Whale. The owner and admins are always in it and choose which managers and callers join. The client sees that conversation and the names of the people in it, and no other chat, note or person of the agency. It carries text, replies and reactions ([D448](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Mail** | Email with leads: one conversation per lead and subject, with Inbox, Sent, Drafts and Archived. New email goes to a lead with an email address, from the agency's own domain. |
| **Source lists** | The lists that were imported, and their imports. See [lists and importing](lists-and-importing.md). |
| **Skip Tracing** | Checking a list's numbers. See [skip tracing](skip-tracing.md). |
| **Team** | Five tabs: People; Activity (Live now, Results); Goals; Call quality; Time & shifts. See [the Team page](#the-team-page). |
| **Reports** | Calls, people reached, appointments, deals won and their value, by person, team and client. |

### When a text or an email cannot go

The server decides, and the page asks it before anyone writes ([D446](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)).
There is never a dead button: the reason is on the page in plain words, with a button for what helps.

| Why | What the person can do |
| --- | --- |
| The phone carriers have not approved the agency yet | The owner opens **Carrier registration**; everyone else reads that the owner does it |
| The lead never agreed to texts | "They agreed on a call" or "They agreed on a form" |
| The number is not a lead | "Add as a lead" or "It is one of my leads" |
| Nobody was in contact for 6 months | Call, and ask again |
| The lead asked for no more texts | Nothing, until they text START |
| Their last text may mean "stop" | Answer whether it does |
| It is outside the hours the lead may be texted | Write now: it goes out when they open |
| Someone else answers this lead | Take over, or ask for the lead back |
| Email to leads is not set up at Caller Whale | Nothing yet: it waits for Amazon SES |
| The agency has no postal address or sending domain | The owner opens the email settings |
| The lead unsubscribed, or has no email address or phone number | Open the lead |

Texts come in within about 5 seconds, emails within a minute. What was sent shows Sending, Sent, Delivered or Not delivered. A caller
sees the end of a phone number only. The sample workspace keeps its made-up conversations and sends nothing.

The menu under your picture has your status, goals, account and sign-out. The Caller Whale menu has the workspace: overview, lists,
sidebar, connection, sync and settings.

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
  it stays with the caller. The owner or an admin can build the agency's own **handoff form** (yes or no, multiple choice and text
  questions, required or shown after an earlier answer); until then it is a note. A later change to the form never changes what a
  closer was told.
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
people: a lead, a call, a deal, a file. They talk with the agency in one conversation in the Inbox, and in notes on a shared
property. A **partner**, such as a lender or a title company, has only the notes. When the agency writes a note it chooses who
reads it: nobody outside, the client, or the partners. A client who wants to approve lists first gets them before anyone calls.

## The Team page

Managers (and a solo caller, for their own part) get these tabs. Each is split into sections so a page is never one long list.

| Tab | Sections | What is in it |
| --- | --- | --- |
| **People** | | Each person's leads, open tasks and how they are doing; invitations and members are managed on the website. |
| **Activity** | Live now, Results | *Live now* is the live board, filtered by status (on a call, taking calls, meeting, break, off), with Listen, Whisper and Take over. It shows only where the phone is connected. *Results* counts calls, people reached (with a percent), qualified, tasks done and overdue tasks per person for today, 7 or 30 days, with each person's recent activity and a CSV download. |
| **Goals** | | How far each person has come toward their goals today, this week or this month, who has no goal yet (with a button to set one), and every goal set, each changed or removed in place. |
| **Call quality** | To review, Reviews and scores, Scorecards | *To review*: the calls of the people someone manages (30 days), with caller and talk time, filters by caller, outcome and "not reviewed yet", and a Review button. *Reviews and scores*: reviews given, opening to their checklist and comment, and 30-day averages. *Scorecards*: make, edit, duplicate and remove (only for those who may make them). |
| **Time & shifts** | Timesheets, Shifts | Worked time, late and absent per day, and each person's shift hours. |

A pace marker ("should be here by now") is not shown on Goals: there are no working hours to measure a day against.

## Settings

Under the whale menu, Workspace settings. The owner and admins see everything; a team lead sees the first two and cannot change them.
Every one is kept on the server and works at once ([D443](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)).

| Tab | What it decides |
| --- | --- |
| **Workspace** | The agency's name and time zone, calls a day for each caller, who works here, the dial pad and live captions. |
| **Follow-up rules** | In how many days a missed call is tried again, after how many hours a handoff nobody answered becomes a task for the team's lead, and whether a qualified lead gets the task "Start the deal". Each can be off. |
| **Handoff form**, **Statuses**, **Carrier registration** | What a handoff asks, when a status changes by itself, and the registration texts need. |
| **Phone numbers** | Who calls and texts from each number. The owner also takes new ones the plan comes with (searched by area code, city, state or digits, [D445](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)), puts one on hold, gives one back, and moves one to or from another agency with a code ([D444](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). Paying for more is in the dashboard. |
| **People & permissions** | Who sees full phone numbers; what each role may do; the agency's own roles. |
| **Communication** | Calling and texting hours (by the lead's clock, inside 8:00 to 21:00), the nearest number, recording for everyone or by team, how long recordings are kept, how long a text or email may wait, the postal address and the sending domain. |
| **Services & storage** | Whether each part of Caller Whale works now, and how much file storage is used. |

**Reports, Scheduled reports:** totals by email every Monday or on the 1st, about the agency, a team or a client, to whoever set it or to
the client's people. The owner and admins set any; a team lead sets their teams'.

## For managers

- **Statuses:** Taking calls, Break, Meeting and Off. Only Taking calls is rung or places calls. Break shows a "You're on break"
  screen. By the agency's rules (Settings, Statuses), no activity for 15 minutes means Break and the end of a shift means Off
  ([D427](../../../2-work/plans/in-depth/all-in-one.md)). Built, to review.
- **Live board:** each person's status and for how long, today's numbers, and live calls to join. Built, to review; it needs the
  phone's address.
- **Goals:** a number to reach per day, week or month, for the agency, a team or one person: calls, people reached, qualified,
  callbacks, tasks done, leads worked. A person's goal beats the team's, which beats the agency's. The owner and admins set any;
  team leads set their teams' and their people's. Someone in two teams gets the goal of the first one. Each person sees only the
  goals for them, their teams, the agency and the people they follow. Goals open from the menu under your picture; whoever may set
  the agency's goal is asked once, with a reminder until one is saved. Built, to review.
- **Give leads:** hand leads to people or take them back (whoever may assign leads). The window first asks which leads (list, stage, only
  those with a phone number; every stage but Closed by default), then who holds them now (the pool, one person or anyone, with how many
  each), then what to do: *give them to people* (one person, or several sharing them evenly, open tasks move with the leads) or *take them
  back* into the pool. They can be picked at random: a fresh random set each run, shared evenly, and a restart continues where it stopped.
  The holder is never offered as the receiver and the pool is not offered for leads already in it; the server refuses both too
  ([D430](../../../2-work/plans/in-depth/all-in-one.md)). Runs go in batches in the background, so the window can be closed.
- **Call reviews:** team leads score a call against the agency's checklist (1 to 5 per item) and leave a comment.
- **QA scorecards:** a second, newer way to score: a scorecard with points, the recent calls of the people someone manages (30 days,
  with the recording), 30-day averages, and the caller marks each review as seen. Nobody reviews themselves. A call is scored with
  the agency's scorecards or its caller's team's, and a review keeps the items it was scored against. Built, to review.
  Older recordings may not play: the carrier's links can expire.
- **Shifts, attendance and timesheets:** worked and break minutes per day from each person's status, start time against their shift,
  late minutes, absences; a manager corrects a day with a reason and approves it; CSV download. Built, to review; time only counts once
  people set a status. Timesheets show Meeting apart, and over its limit. Today a status left on counts 12 hours at most. Not yet:
  Meeting from the calendar.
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

[A handoff](../../flow-charts/in-depth/a-handoff.md) and [the path of a lead](../../flow-charts/in-depth/lead-journey.md).
