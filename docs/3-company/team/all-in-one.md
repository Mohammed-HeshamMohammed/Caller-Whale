# Caller Whale: the team, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [team.pdf](../../pdf-library/team/team.pdf).

## Contents

- [Team](#team)
- [Mohammed](#mohammed)
- [Ahmed](#ahmed)
- [Magdy](#magdy)
- [Reem](#reem)
- [Rana](#rana)
- [JooJoo](#joojoo)
- [Geeha](#geeha)
- [Joe](#joe)
- [How we work](#how-we-work)

---

## Team

Who is on the team, what each person owns and decides, and how work moves between people.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Who leads what

```mermaid
flowchart TB
    MO["Mohammed<br/>Founder, CEO<br/>Go code, architecture, production approval"]
    AH["Ahmed<br/>Co-lead<br/>directs the engineers, AI"]
    MA["Magdy<br/>Co-founder, COO<br/>engineering day to day, servers"]
    RA["Rana<br/>CPO<br/>specs, compliance, carriers"]
    JJ["JooJoo<br/>CRO<br/>sales, demos, support"]
    subgraph ENG["The engineers"]
        RE["Reem<br/>Lead developer<br/>CRM and website screens"]
        GE["Geeha<br/>Mobile app"]
        JO["Joe<br/>Security"]
    end
    MO --> AH
    MO --> MA
    MO <-->|buddies| RA
    MO --> JJ
    AH --> ENG
    MA --> ENG
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef lead fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    class MO lead
```

### Tasks each person owns

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 64
    bar [59, 13, 19, 44, 37, 6, 3, 12]
```

### The people

| Person | Role | Owns | Buddy | Not built | Built, to review |
| --- | --- | --- | --- | --- | --- |
| [Mohammed](mohammed.md) | Founder · CEO | All Go code, architecture, production approval; the company, EIN and bank | [Rana](rana.md) | 59 | 53 |
| [Ahmed](ahmed.md) | Co-lead with Mohammed · strongest in AI, agentic, CNN | Directs the engineers and builds with them; the customer demo; the dialer security review; checks Reem's pull requests; AI and agentic work, AI prompts |  | 13 | 5 |
| [Magdy](magdy.md) | Co-founder · COO | Leads engineering day to day; merges pull requests; the servers |  | 19 | 7 |
| [Reem](reem.md) | Lead developer · eager to learn | The CRM and website front ends; learning Go; data quality, pre-merge checks, second reviewer on Go pull requests, browser tests |  | 44 | 13 |
| [Rana](rana.md) | CPO · knows mobile networks | Specs, the API contract, compliance; US company research, carriers, the Telnyx account, 10DLC, numbers and SIP setup | [Mohammed](mohammed.md) | 37 | 1 |
| [JooJoo](joojoo.md) | CRO | Sales, demos, first-line support |  | 6 | 0 |
| [Geeha](geeha.md) | Mobile | The mobile app |  | 3 | 0 |
| [Joe](joe.md) | Security | Security: reviews, hardening and the security task list |  | 12 | 3 |

**Buddies:** when a piece of work is teamed up, each person has a set partner. Mohammed always teams up with Rana.

Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.

### More

- [How we work](how-we-work.md): how a task is taken, built, reviewed and released.
- [Roles and the RACI chart](../../2-work/plans/project-management/roles.md): who does, answers for, is asked and is told, for each kind of work.
- [Every task](../../2-work/tasks/README.md), with its owner, and [by phase](../../2-work/tasks/by-phase.md).

The people pages and the numbers here are made by `tools/docs-tasks.py` from the roles page and the task lists.

---

## Mohammed

**Founder · CEO.** 112 tasks: 59 not built, 53 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

**Buddy: [Rana](rana.md).** Mohammed and Rana are buddies: whenever Mohammed teams up on a piece of work, it is with Rana. The buddies are on the [roles page](../../2-work/plans/project-management/roles.md#buddies).

### What Mohammed owns

```mermaid
mindmap
  root((Mohammed))
    Owns
      All Go code, architecture, production approval
      the company, EIN and bank
    Buddy
      Rana
    Answers for
      Open decisions
      Server features Go and architecture
      Company, EIN and bank
      Pilot
      Go / no-go
      Release and publish
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Mohammed's tasks
    "Not built" : 59
    "Built, to review" : 53
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Open decisions; Server features (Go) and architecture; Company, EIN and bank; Pilot; Go / no-go; Release and publish |
| **Does** | Open decisions; Server features (Go) and architecture; Company, EIN and bank; Go / no-go |
| **Is asked first** | AI, agentic work and prompts; Specs and the API contract; Carriers, Telnyx, 10DLC, numbers, SIP; Data quality; Servers |
| **Is told** | CRM screens and the website; Mobile app; Terms, privacy, compliance; Security review; Dialer security review; Customer demo; Sales and first-line support |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| AI-06 | The AI's price, and the shared-learning discount's final size | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| BIZ-02 | Register the US company and get its EIN | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| BIZ-03 | Open the company's bank account | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| BIZ-04 | Find an accountant for US taxes and bookkeeping | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| BIZ-05 | Monthly budget: what each supplier costs today (VPS, Telnyx, Firebase, AI providers, GitHub, domains, tools) and the runway | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| BIZ-06 | Set the spending limit Magdy may approve without Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| BIZ-07 | Paddle seller account (live) and Stripe account, in the company's name | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| CRM-01 | Personal chats: the second database, personal routes in messaging, tests that try to cross between the two databases in every direction; roster sync for agency conversations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-02 | Message requests, block, report (90-day copies) and limits | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-03 | Notification categories, Read and Unread, per-category settings (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-04 | The daily email during a plan's grace period | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-05 | Deleting a closed agency's data after 30 days | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-06 | Clients: the main contact inviting colleagues, the client conversation, partners, two agencies of one client | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-07 | Skip tracing use counted in budgets (the lead's client and AI use already are, in services/billing) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-10 | Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-11 | Unusual-access alerts sent to the owner and admins as a notification | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-12 | Overview cards from billing, auth and the dialer put together on the dashboard | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-13 | Notice to the team's leads when a website-form lead arrives | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-14 | Notice to the receiving owner when a lead is sent from another agency | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-15 | The apps send idle_seconds and on_call with each refresh; in-app notice beside the new-device email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-16 | Turn on the teams_v2 switch for a first agency and watch it | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| CRM-17 | Using the shared learning figures in the AI's suggestions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| CRM-36 | Call lists, mail lists and report files as PDF (scaffolds/exports) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| CRM-37 | A whole workspace download | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| CRM-38 | A recycle bin for deleted lists (30 days) and point-in-time restore (scaffolds/backup-restore) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| CRM-39 | Texts, push and in-app notifications from the notification service | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| CRM-48 | What the staff dashboard still leaves to build, each part once what it waits for is there | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| CRM-49 | Decide whether call reviews (1 to 5 per item) and QA scorecards (points) stay two ways or become one | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| DAT-04 | Skip tracing and its use counted in budgets | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| DAT-11 | Skip tracing on the server (scaffolds/skip-tracing) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| DAT-12 | Exact locations and 'leads near here' on the server (scaffolds/leads-map) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |
| DOC-09 | Tasks of an early phase that need a later one: move the phase or drop the need (TEL-06, AI-08, AI-10, CRM-17, WEB-34) | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| DOC-10 | Bring services/telnyx/README.md up to date: its 'Not built yet', its state and its folder name are older than the code | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| INF-22 | Decide whether to retire the three production branches that are left (desktop app, Grafana, skip engine; the app branches were retired), and with them the publish step in AGENTS.md | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| INF-27 | Finish the owner settings for calling from the CRM and the invitation card | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| LAW-22 | Everyone on the team signs an agreement that the code and work belong to the company, with confidentiality | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| TEL-06 | Split traffic from dialer-sms onto the six telnyx- containers | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| TEL-08 | Number checks and number health | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| TEL-11 | Budgets for bulk texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| TEL-25 | Several lines (2 or 3) and predictive dialing, as switches behind the platform switch, abandoned calls under 3% (D404, D405, D411) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-30 | The phone service keeps its own copy of recordings, so older calls can still be played | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-31 | A guard against the same call placed twice (a lost answer, two tabs) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-32 | One way to call from the CRM: the Calls screen and the phone panel use different settings and code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-33 | An incoming call rings the lead's own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task (D397, D400; today it rings one person, then ends) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-37 | Limit where a call may be transferred: allowed countries, blocked numbers, and only SIP addresses of the agency's own people | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-38 | Ring only people whose browser phone is connected, and have the browser phone connect again by itself | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-39 | A SIP login ends when its person is disabled, removed or loses the calling role (today it is kept) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-41 | Our own SIP server (Asterisk or similar), our own machine detection, and wholesale SIP carriers with cheapest-first routing | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| TEL-42 | Fix: an incoming call that ends in voicemail, or that nobody picks up, is logged as missed or voicemail, not Reached | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-43 | Fix: when machine detection is not sure, treat the call as decided (today a person may answer and hear nobody) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-44 | Fix: a person answered but the caller's browser phone does not pick up: end the call properly and count it as abandoned | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-45 | Fix: a scheduled text checks the lead's hours again when it is sent (today only when it is scheduled, so one sent late after an outage can go at night) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-08 | Booking through the calendar counts once for commission | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-09 | A removed person's calendar events move when their work is handed on | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-18 | Leads, stages, tasks, notes, tags and files on the server, with virus checks on files | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-19 | Handoffs that move only on accept, booking in a closer's free time, deals and commissions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-20 | Clients, what each one sees, and client approval of a list before calling | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-21 | Reports and overviews, and the weekly or monthly report by email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-22 | Website forms, keys for outside tools, events out | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-23 | Referring a lead to another agency, with the person's agreement | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-24 | Merging leads with a 7-day undo, archiving, and the owner's keeping time | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-25 | Team chat on the server: chats, groups, replies, mentions, reactions, polls, unread counts (messaging, live) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-26 | Email with leads from the agency's own domain (crm-core) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-27 | Sign-in, the second step, sessions and invitations (auth) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-28 | Roles and what each may see, enforced on every request (authz) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-29 | Masked numbers, a record of who opened what, unusual-access alerts | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-30 | Data requests: find, export or delete everything about one person | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-31 | Restoring one agency from a backup, by staff with the owner's confirmation | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-32 | Billing: plans, seats, budgets, usage counted (billing). Parked until the main steps are done | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-33 | Caller Whale's own emails: codes, invitations, reports (notifications) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-34 | Google Calendar for closers: busy times and the Caller Whale calendar (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-35 | Leads as CSV for the people allowed, every export recorded, formulas written as text | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-40 | Goals per agency, team and person, with each person's progress | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-41 | QA scorecards: calls scored against a checklist with points | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-42 | Shifts, attendance and timesheets, counted from each person's status (the shift indicator and Meeting, D406, are not built) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-43 | Staff stops and caps per agency, legal hold, traceback search, calling rules by area code, practice agencies | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-44 | Invitation links that give the access: management invitations, open links, link names, the preview card, withdrawing that wipes the link | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-45 | Access history, access that ends on a date, invite requests, the access check-up | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-46 | Staff roles Support and Viewer, and a second founder's approval for dangerous actions and powerful invitations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| CRM-47 | The staff dashboard's server: agencies, people, staff work, customer health, usage, surveys, help articles, heartbeats, emails to the founders | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (importing-lists, importing-worker, crm-core) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| DAT-10 | The learning store (learning): keyed hashes and shapes only, off by default | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| DOC-01 | The at-a-glance product pages, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-02 | The in-depth product pages, every rule and its state, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-03 | Flow charts, at a glance and in depth, each with a PDF and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-07 | Tasks, at a glance and in depth, with a PDF each and all in one; the at-a-glance pages made from the lists by tools/docs-tasks.py | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review |
| INF-18 | npm workspaces and @callerwhale/ packages; shared Go modules; services in services/<name>; apps in apps/ with one Rust workspace | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-19 | The engine in engines/skip-engine, scaffolds in scaffolds/, env/, contracts/, tools/, deploy/ and docs/ at the root | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-16 | Click to call and auto dialing of one lead with the queue in the browser, tried with the simulator (the standard, D407 to D410, is not built) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-18 | Listen, whisper, take over and transfer | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-19 | Incoming calls ring one person (the lead's agent if free, else a free agent, else a team lead), else voicemail; the standard order is TEL-33 | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-28 | The caller's browser phone joined to an outgoing call when a person answers; status changes told to the CRM | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-29 | Texts stopped before they go (link shorteners, refused topics, requests for secrets); numbers outside the US and Canada closed unless opened | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-34 | SIP logins and short-lived tokens for the browser phone; the agent's, closer's and team lead's SIP legs | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| TEL-35 | The carrier's webhook handler: signature and age checked, each event kept once, facts in any order; SIP codes read into results | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |

### Buddy on

Mohammed is the buddy on 38 tasks owned by Rana: 37 not built, 1 built and waiting for work and review.

| ID | Task | Area | Status |
| --- | --- | --- | --- |
| BIZ-01 | Research how to register the company in the US (state, LLC or C-corp, registered agent, EIN, costs), with options and a recommendation for Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| LAW-01 | Shortlist US lawyers who know TCPA, texting and privacy, with prices; Mohammed and Rana choose | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-02 | Send the lawyer the question list, grouped and with the research behind each | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-03 | Terms of service and privacy policy, covering personal chats, reports and shared learning (drafts in apps/website/src/legal/ need the lawyer; the governing state is still a placeholder) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-04 | The data processing agreement owners accept at setup (a draft is in apps/website/src/legal/dpa.md) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-05 | The separate agreement and notice for shared AI learning | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-06 | Recording and joining-a-call notices, by state | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-07 | Consent line on website forms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-08 | Consent before passing a lead to another agency | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-09 | The opt-out word list for texts, and what counts as an opt-out | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-10 | 10DLC campaign wording (what the texts are for, sample messages, opt-in) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-11 | What is sent to a person who asks for their data | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-12 | Retention periods: messages, recordings, records, stale leads, closed agencies | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-13 | A client leaving an agency: what happens to their leads | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-14 | Registry checks (do not call) through each agency's own access, and their cost | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-15 | The breach procedure: the lawyer's part | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-16 | Name the server's country in the terms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-17 | The learning store's switch-on checklist, checked item by item | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-18 | Campaigns (email and text): which states' rules apply and what they cost, kept current | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-19 | An end-user licence agreement (EULA) for the desktop app: licensed, not sold; no copying, decompiling, reverse engineering, removing protections or building a competing product; accepted at install | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-20 | Strengthen section 6 of the terms: no copying, scraping, reverse engineering or imitating the service, its screens or its data; a new terms version (every account accepts it again) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-21 | Register the Caller Whale name and logo as a US trademark, and copyright in the code if the lawyer advises it | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-23 | The privacy notice says how long contact form messages are kept (the code keeps them 180 days) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| LAW-24 | Timesheets: what may be used for pay, and what people must be told | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| SPEC-01 | Read contracts/api-v1.yaml and contracts/events.md against the running gateway; list what is missing or out of date | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | Not built |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem tests | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | Not built |
| SPEC-03 | Specs for the next web screens Reem builds, one per screen, from the web rebuild | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | Not built |
| SPEC-04 | Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | Not built |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | Not built |
| TEL-01 | Learn the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-12 | Opt-out and consent rules for texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-36 | Make the credential SIP connection at Telnyx and set it, then a first real call with voice both ways from the browser phone | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-46 | Check the area code and time zone table against the official list | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Ahmed

**Co-lead with Mohammed · strongest in AI, agentic, CNN.** 18 tasks: 13 not built, 5 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Ahmed owns

```mermaid
mindmap
  root((Ahmed))
    Owns
      Directs the engineers and builds with them
      the customer demo
      the dialer security review
      checks Reem's pull requests
      AI and agentic work, AI prompts
    Answers for
      CRM screens and the website
      AI, agentic work and prompts
      Dialer security review
      Customer demo
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Ahmed's tasks
    "Not built" : 13
    "Built, to review" : 5
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | CRM screens and the website; AI, agentic work and prompts; Dialer security review; Customer demo |
| **Does** | AI, agentic work and prompts; Dialer security review; Customer demo; Pilot |
| **Is asked first** | Open decisions; Server features (Go) and architecture; Mobile app; Specs and the API contract; Security review; Pre-merge checks and browser tests; Merging pull requests; Sales and first-line support; Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| AI-04 | Outside tools, ClickUp first | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (scaffolds/ai-campaigns) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SPEC-06 | Learn enough Go to read the assistant and mcp services and change their prompts and tool lists, with Mohammed | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| AI-12 | Lead summaries, drafted texts and emails, and 'How do I...' (assistant) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (mcp) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| AI-16 | Drafted replies in support conversations, never sent by themselves | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Magdy

**Co-founder · COO.** 26 tasks: 19 not built, 7 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Magdy owns

```mermaid
mindmap
  root((Magdy))
    Owns
      Leads engineering day to day
      merges pull requests
      the servers
    Answers for
      Mobile app
      Merging pull requests
      Servers
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Magdy's tasks
    "Not built" : 19
    "Built, to review" : 7
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Mobile app; Merging pull requests; Servers |
| **Does** | Merging pull requests; Servers; Pilot; Release and publish |
| **Is asked first** | Open decisions; CRM screens and the website; Pre-merge checks and browser tests; Go / no-go |
| **Is told** | Server features (Go) and architecture |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| BIZ-13 | Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| BIZ-15 | Weekly meeting and status format between Mohammed with Rana (buddies) and Magdy | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| BIZ-16 | Hiring: the profile of a Go developer to help with the backend | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| INF-01 | Learn the setup: production branches, the image swap, each Coolify app | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-03 | The first restore test, then once a month | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-05 | The ClamAV container for scanning files on leads | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| INF-09 | Tune alert lines with real traffic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| INF-10 | Set the agent, assistant and billing settings in Coolify (AGENT_TOKEN, ASSISTANT_, crm-core's BILLING_) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |
| INF-20 | The engine gets its own pyproject.toml and lock file (it still installs from requirements.txt) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-21 | Billing stops restarting: the short core-api= token leaves BILLING_TOKENS | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-23 | Delete the old build caches and leftovers (Caller Whale CRM/target/, Turf/), with the owner's approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-24 | The provisioning service: its plan is reserved, nothing is built | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| INF-26 | Set the tokens for heartbeats and monitoring, have backups and restore tests report in, and try the monitoring screens against the real Prometheus and Loki | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| INF-12 | Production branches (three are left) and the publish tool, refreshed after every merge to main | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-13 | CI with the required CI summary check on every pull request | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (grafana-proxy) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-15 | Safety and protection: main's ruleset, one CI workflow that always runs, desktop apps with their own workflows | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-16 | Images built in CI on main, pushed to the GitHub container registry, tagged with the commit | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-17 | Coolify runs every service from its image, pinned by digest, deployed after approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| INF-25 | The monitoring screens' numbers: fixed questions to Prometheus and Loki through alert-relay | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Reem

**Lead developer · eager to learn.** 57 tasks: 44 not built, 13 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Reem owns

```mermaid
mindmap
  root((Reem))
    Owns
      The CRM and website front ends
      learning Go
      data quality, pre-merge checks, second reviewer on Go pull requests, browser tests
    Answers for
      Data quality
      Pre-merge checks and browser tests
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Reem's tasks
    "Not built" : 44
    "Built, to review" : 13
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Data quality; Pre-merge checks and browser tests |
| **Does** | CRM screens and the website; Data quality; Pre-merge checks and browser tests; Merging pull requests; Pilot |
| **Is asked first** | Server features (Go) and architecture; Specs and the API contract; Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| DAT-02 | Turn on the CRM's import check (P-5) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| DAT-03 | US-only phone numbers at import | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| DAT-06 | Business numbers for Mohammed with Rana (buddies) and JooJoo: what a sign-up, an import and a call cost us, from the real data | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| DSK-02 | The older desktop app (apps/lists-desktop): keep or archive | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| DSK-04 | The desktop app on Mac | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| QA-01 | Learn the CRM as each role sees it (owner, team lead, agent, client) using a test agency | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| QA-02 | Run every check by hand on the current build and report what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| QA-03 | A bug report template (steps, expected, actual, screenshot, role, browser) and where bugs go | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| QA-04 | Write the checks for each new screen as it is built (WEB tasks) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| QA-05 | The release sign-off: the list that must pass before Mohammed approves a release | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |
| QA-06 | First automated browser tests for sign-in and the main CRM pages | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| QA-07 | Go through everything in to review by hand, as each role, and write down what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-40 | The browser phone answers by itself only the leg it expects, not anything that rings in those two minutes | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-05 | Handing on a callback to someone else | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-06 | Budgets and requests to raise them | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-07 | Clients' screens and the client's own view | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-08 | Do-not-call screens for agencies (the staff's review of shared numbers is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-09 | Scripts and the assistant's screens (scoring calls is built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-10 | Commission screen | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-12 | Email screens for agency and client sending domains | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-13 | The export and access screens (masked numbers and the call button are built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-15 | Overviews per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-16 | Keys for outside tools and outgoing events | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-17 | The CRM's outage banner, from the same status as the website | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-18 | Website forms per client | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-19 | Sending a lead to another agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-21 | Carrier registration per agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-22 | Feedback button and 'What's new' inside the CRM (the website's Dashboard has both); more help articles as screens are built | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-23 | Data requests from leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-24 | Shared learning agreement screens for agencies (the staff's view is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-33 | Chat search, attachments and announcements in the Inbox | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| WEB-34 | Drawing an area on the map and turning it into a call list | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (apps/crm-desktop) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-20 | Files on leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-25 | Staff screen for incidents and notices | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-35 | In the CRM: the phone panel, the Call button, the live board, goals, call quality, attendance and timesheets | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-36 | The invitation page, one for every link, and the access screens (history, end dates, requests, check-up) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |
| WEB-37 | The staff dashboard: agencies, people, reviews, search, switches, announcements, work, health, money, connections, calling rules, monitoring | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Rana

**CPO · knows mobile networks.** 38 tasks: 37 not built, 1 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

**Buddy: [Mohammed](mohammed.md).** Rana and Mohammed are buddies: whenever Mohammed teams up on a piece of work, it is with Rana. The buddies are on the [roles page](../../2-work/plans/project-management/roles.md#buddies).

### What Rana owns

```mermaid
mindmap
  root((Rana))
    Owns
      Specs, the API contract, compliance
      US company research, carriers, the Telnyx account, 10DLC, numbers and SIP setup
    Buddy
      Mohammed
    Answers for
      Specs and the API contract
      Carriers, Telnyx, 10DLC, numbers, SIP
      Terms, privacy, compliance
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Rana's tasks
    "Not built" : 37
    "Built, to review" : 1
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Specs and the API contract; Carriers, Telnyx, 10DLC, numbers, SIP; Terms, privacy, compliance |
| **Does** | Open decisions; Specs and the API contract; Carriers, Telnyx, 10DLC, numbers, SIP; Company, EIN and bank; Pilot; Go / no-go |
| **Is asked first** | CRM screens and the website |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| BIZ-01 | Research how to register the company in the US (state, LLC or C-corp, registered agent, EIN, costs), with options and a recommendation for Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-01 | Shortlist US lawyers who know TCPA, texting and privacy, with prices; Mohammed and Rana choose | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| LAW-02 | Send the lawyer the question list, grouped and with the research behind each | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| LAW-03 | Terms of service and privacy policy, covering personal chats, reports and shared learning (drafts in apps/website/src/legal/ need the lawyer; the governing state is still a placeholder) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-04 | The data processing agreement owners accept at setup (a draft is in apps/website/src/legal/dpa.md) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-05 | The separate agreement and notice for shared AI learning | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-06 | Recording and joining-a-call notices, by state | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-07 | Consent line on website forms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-08 | Consent before passing a lead to another agency | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-09 | The opt-out word list for texts, and what counts as an opt-out | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-10 | 10DLC campaign wording (what the texts are for, sample messages, opt-in) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-11 | What is sent to a person who asks for their data | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-12 | Retention periods: messages, recordings, records, stale leads, closed agencies | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-13 | A client leaving an agency: what happens to their leads | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-14 | Registry checks (do not call) through each agency's own access, and their cost | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-15 | The breach procedure: the lawyer's part | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-16 | Name the server's country in the terms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-17 | The learning store's switch-on checklist, checked item by item | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |
| LAW-18 | Campaigns (email and text): which states' rules apply and what they cost, kept current | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-19 | An end-user licence agreement (EULA) for the desktop app: licensed, not sold; no copying, decompiling, reverse engineering, removing protections or building a competing product; accepted at install | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-20 | Strengthen section 6 of the terms: no copying, scraping, reverse engineering or imitating the service, its screens or its data; a new terms version (every account accepts it again) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-21 | Register the Caller Whale name and logo as a US trademark, and copyright in the code if the lawyer advises it | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-23 | The privacy notice says how long contact form messages are kept (the code keeps them 180 days) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| LAW-24 | Timesheets: what may be used for pay, and what people must be told | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| SPEC-01 | Read contracts/api-v1.yaml and contracts/events.md against the running gateway; list what is missing or out of date | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem tests | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| SPEC-03 | Specs for the next web screens Reem builds, one per screen, from the web rebuild | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| SPEC-04 | Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |
| TEL-01 | Learn the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| TEL-12 | Opt-out and consent rules for texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| TEL-36 | Make the credential SIP connection at Telnyx and set it, then a first real call with voice both ways from the browser phone | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| TEL-46 | Check the area code and time zone table against the official list | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |

### Buddy on

Rana is the buddy on 112 tasks owned by Mohammed: 59 not built, 53 built and waiting for work and review.

| ID | Task | Area | Status |
| --- | --- | --- | --- |
| AI-06 | The AI's price, and the shared-learning discount's final size | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | Not built |
| BIZ-02 | Register the US company and get its EIN | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| BIZ-03 | Open the company's bank account | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| BIZ-04 | Find an accountant for US taxes and bookkeeping | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| BIZ-05 | Monthly budget: what each supplier costs today (VPS, Telnyx, Firebase, AI providers, GitHub, domains, tools) and the runway | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| BIZ-06 | Set the spending limit Magdy may approve without Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| BIZ-07 | Paddle seller account (live) and Stripe account, in the company's name | [Company and business](../../2-work/tasks/company/in-depth/business.md) | Not built |
| CRM-01 | Personal chats: the second database, personal routes in messaging, tests that try to cross between the two databases in every direction; roster sync for agency conversations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-02 | Message requests, block, report (90-day copies) and limits | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-03 | Notification categories, Read and Unread, per-category settings (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-04 | The daily email during a plan's grace period | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-05 | Deleting a closed agency's data after 30 days | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-06 | Clients: the main contact inviting colleagues, the client conversation, partners, two agencies of one client | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-07 | Skip tracing use counted in budgets (the lead's client and AI use already are, in services/billing) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-10 | Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-11 | Unusual-access alerts sent to the owner and admins as a notification | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-12 | Overview cards from billing, auth and the dialer put together on the dashboard | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-13 | Notice to the team's leads when a website-form lead arrives | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-14 | Notice to the receiving owner when a lead is sent from another agency | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-15 | The apps send idle_seconds and on_call with each refresh; in-app notice beside the new-device email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-16 | Turn on the teams_v2 switch for a first agency and watch it | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-17 | Using the shared learning figures in the AI's suggestions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-36 | Call lists, mail lists and report files as PDF (scaffolds/exports) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-37 | A whole workspace download | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-38 | A recycle bin for deleted lists (30 days) and point-in-time restore (scaffolds/backup-restore) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-39 | Texts, push and in-app notifications from the notification service | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-48 | What the staff dashboard still leaves to build, each part once what it waits for is there | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| CRM-49 | Decide whether call reviews (1 to 5 per item) and QA scorecards (points) stay two ways or become one | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Not built |
| DAT-04 | Skip tracing and its use counted in budgets | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Not built |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Not built |
| DAT-11 | Skip tracing on the server (scaffolds/skip-tracing) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Not built |
| DAT-12 | Exact locations and 'leads near here' on the server (scaffolds/leads-map) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Not built |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Not built |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Not built |
| DOC-09 | Tasks of an early phase that need a later one: move the phase or drop the need (TEL-06, AI-08, AI-10, CRM-17, WEB-34) | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Not built |
| DOC-10 | Bring services/telnyx/README.md up to date: its 'Not built yet', its state and its folder name are older than the code | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Not built |
| INF-22 | Decide whether to retire the three production branches that are left (desktop app, Grafana, skip engine; the app branches were retired), and with them the publish step in AGENTS.md | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | Not built |
| INF-27 | Finish the owner settings for calling from the CRM and the invitation card | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | Not built |
| LAW-22 | Everyone on the team signs an agreement that the code and work belong to the company, with confidentiality | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | Not built |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | Not built |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-06 | Split traffic from dialer-sms onto the six telnyx- containers | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-08 | Number checks and number health | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-11 | Budgets for bulk texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-25 | Several lines (2 or 3) and predictive dialing, as switches behind the platform switch, abandoned calls under 3% (D404, D405, D411) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-30 | The phone service keeps its own copy of recordings, so older calls can still be played | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-31 | A guard against the same call placed twice (a lost answer, two tabs) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-32 | One way to call from the CRM: the Calls screen and the phone panel use different settings and code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-33 | An incoming call rings the lead's own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task (D397, D400; today it rings one person, then ends) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-37 | Limit where a call may be transferred: allowed countries, blocked numbers, and only SIP addresses of the agency's own people | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-38 | Ring only people whose browser phone is connected, and have the browser phone connect again by itself | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-39 | A SIP login ends when its person is disabled, removed or loses the calling role (today it is kept) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-41 | Our own SIP server (Asterisk or similar), our own machine detection, and wholesale SIP carriers with cheapest-first routing | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-42 | Fix: an incoming call that ends in voicemail, or that nobody picks up, is logged as missed or voicemail, not Reached | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-43 | Fix: when machine detection is not sure, treat the call as decided (today a person may answer and hear nobody) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-44 | Fix: a person answered but the caller's browser phone does not pick up: end the call properly and count it as abandoned | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| TEL-45 | Fix: a scheduled text checks the lead's hours again when it is sent (today only when it is scheduled, so one sent late after an outage can go at night) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Not built |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | Built, to review |
| CRM-08 | Booking through the calendar counts once for commission | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-09 | A removed person's calendar events move when their work is handed on | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-18 | Leads, stages, tasks, notes, tags and files on the server, with virus checks on files | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-19 | Handoffs that move only on accept, booking in a closer's free time, deals and commissions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-20 | Clients, what each one sees, and client approval of a list before calling | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-21 | Reports and overviews, and the weekly or monthly report by email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-22 | Website forms, keys for outside tools, events out | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-23 | Referring a lead to another agency, with the person's agreement | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-24 | Merging leads with a 7-day undo, archiving, and the owner's keeping time | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-25 | Team chat on the server: chats, groups, replies, mentions, reactions, polls, unread counts (messaging, live) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-26 | Email with leads from the agency's own domain (crm-core) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-27 | Sign-in, the second step, sessions and invitations (auth) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-28 | Roles and what each may see, enforced on every request (authz) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-29 | Masked numbers, a record of who opened what, unusual-access alerts | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-30 | Data requests: find, export or delete everything about one person | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-31 | Restoring one agency from a backup, by staff with the owner's confirmation | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-32 | Billing: plans, seats, budgets, usage counted (billing). Parked until the main steps are done | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-33 | Caller Whale's own emails: codes, invitations, reports (notifications) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-34 | Google Calendar for closers: busy times and the Caller Whale calendar (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-35 | Leads as CSV for the people allowed, every export recorded, formulas written as text | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-40 | Goals per agency, team and person, with each person's progress | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-41 | QA scorecards: calls scored against a checklist with points | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-42 | Shifts, attendance and timesheets, counted from each person's status (the shift indicator and Meeting, D406, are not built) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-43 | Staff stops and caps per agency, legal hold, traceback search, calling rules by area code, practice agencies | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-44 | Invitation links that give the access: management invitations, open links, link names, the preview card, withdrawing that wipes the link | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-45 | Access history, access that ends on a date, invite requests, the access check-up | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-46 | Staff roles Support and Viewer, and a second founder's approval for dangerous actions and powerful invitations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| CRM-47 | The staff dashboard's server: agencies, people, staff work, customer health, usage, surveys, help articles, heartbeats, emails to the founders | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | Built, to review |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (importing-lists, importing-worker, crm-core) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Built, to review |
| DAT-10 | The learning store (learning): keyed hashes and shapes only, off by default | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | Built, to review |
| DOC-01 | The at-a-glance product pages, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-02 | The in-depth product pages, every rule and its state, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-03 | Flow charts, at a glance and in depth, each with a PDF and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-07 | Tasks, at a glance and in depth, with a PDF each and all in one; the at-a-glance pages made from the lists by tools/docs-tasks.py | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | [Docs](../../2-work/tasks/product/in-depth/docs.md) | Built, to review |
| INF-18 | npm workspaces and @callerwhale/ packages; shared Go modules; services in services/<name>; apps in apps/ with one Rust workspace | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | Built, to review |
| INF-19 | The engine in engines/skip-engine, scaffolds in scaffolds/, env/, contracts/, tools/, deploy/ and docs/ at the root | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | Built, to review |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-16 | Click to call and auto dialing of one lead with the queue in the browser, tried with the simulator (the standard, D407 to D410, is not built) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-18 | Listen, whisper, take over and transfer | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-19 | Incoming calls ring one person (the lead's agent if free, else a free agent, else a team lead), else voicemail; the standard order is TEL-33 | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-28 | The caller's browser phone joined to an outgoing call when a person answers; status changes told to the CRM | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-29 | Texts stopped before they go (link shorteners, refused topics, requests for secrets); numbers outside the US and Canada closed unless opened | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-34 | SIP logins and short-lived tokens for the browser phone; the agent's, closer's and team lead's SIP legs | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |
| TEL-35 | The carrier's webhook handler: signature and age checked, each event kept once, facts in any order; SIP codes read into results | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## JooJoo

**CRO.** 6 tasks: 6 not built, 0 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What JooJoo owns

```mermaid
mindmap
  root((JooJoo))
    Owns
      Sales, demos, first-line support
    Answers for
      Sales and first-line support
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title JooJoo's tasks
    "Not built" : 6
    "Built, to review" : 0
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Sales and first-line support |
| **Does** | Customer demo; Sales and first-line support; Pilot |
| **Is asked first** | Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| BIZ-08 | Final prices per tier: what each tier holds and the margin on each feature | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built |
| BIZ-09 | List of 30 real-estate agencies or wholesalers to approach first, with contact and why they fit | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| BIZ-10 | Beta programme: what beta agencies get (free months, price lock), what they give back (feedback calls) | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| BIZ-11 | Demo script and a demo agency with sample data | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| BIZ-12 | Support routine: where questions arrive, who answers, how fast | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |
| BIZ-14 | Social accounts and the brand's voice for posts | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Geeha

**Mobile.** 3 tasks: 3 not built, 0 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Geeha owns

```mermaid
mindmap
  root((Geeha))
    Owns
      The mobile app
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Geeha's tasks
    "Not built" : 3
    "Built, to review" : 0
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Does** | Mobile app |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| MOB-01 | Learn Flutter on a small prototype screen of the CRM | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| MOB-02 | Decide the mobile app's first scope (for example: leads, callbacks, calls on the go) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| MOB-04 | Build the mobile app: calls, texts and follow-ups away from the desk | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Joe

**Security.** 15 tasks: 12 not built, 3 built and waiting for work and review.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Joe owns

```mermaid
mindmap
  root((Joe))
    Owns
      Security: reviews, hardening and the security task list
    Answers for
      Security review
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Joe's tasks
    "Not built" : 12
    "Built, to review" : 3
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Security review |
| **Does** | Security review; Dialer security review |
| **Is asked first** | Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status |
| --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-04 | The monthly update review (Dependabot), written down each month | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-07 | The breach procedure walked through once as a drill | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-08 | The glib fix with the desktop upgrade | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| SEC-15 | Review what is new and powerful: invitation links, second approvals, disabling accounts, stops and legal holds, calling rules, the monitoring questions | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built |
| SEC-16 | Decide on the server addresses and security test notes in the public old docs: take them out, or leave them | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## How we work

How a task is taken, built, reviewed and released, and who does each step.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### A task, from open to done

```mermaid
flowchart LR
    O["Open<br/>nobody has it"] --> T["Taken<br/>a name in Taken by"]
    T --> B["Built<br/>in the code,<br/>needs work and review"]
    B --> R["In review"]
    R -->|"approved"| D(("Done"))
    R -->|"changes asked"| T
    O -.-> X["Dropped<br/>with the reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class B built
    class D good
    class X wait
```

- Every task has an **owner**: the person who answers for that kind of work. Who owns what is on each person's page.
- **Magdy** hands tasks out. Whoever takes one writes their name in **Taken by**.
- **Built is not done.** A built task is in the code and tested, but it still needs work and review before it is done.

The task lists are in [tasks in depth](../../2-work/tasks/README.md).

### A change, from a branch to the servers

```mermaid
flowchart LR
    BR["A branch<br/>named for the change"] --> PR["A pull request<br/>into main"]
    PR --> CI{{"CI summary<br/>passes?"}}
    CI -->|"No"| BR
    CI -->|"Yes"| RV["Review<br/>Reem's pre-merge checks;<br/>Ahmed checks Reem's work;<br/>Reem second on Go"]
    RV -->|"changes asked"| BR
    RV -->|"approved"| MG["Merged<br/>Magdy, with a merge commit"]
    MG --> PA{{"Production approval<br/>Mohammed"}}
    PA -->|"rejected"| BR
    PA -->|"approved"| LV(("Live<br/>images put in place;<br/>Magdy watches the servers"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class CI,PA ask
    class LV good
```

1. Start from an up-to-date `main` and work on a branch named for the change.
2. When the change is done and checked, push the branch and open a pull request into `main`.
3. The **CI summary** check must pass. If it fails, fix it on the branch.
4. Review, then merge with a merge commit.
5. After CI passes on `main`, GitHub builds the container images that changed. They wait for the **production** approval, then the
   server puts them in place. Step by step: [operations](../operations/README.md#how-a-change-reaches-the-servers).
6. The three production branches that are left (desktop app, Grafana, skip engine) are refreshed from the merged `main` with
   `node tools/publish-production.mjs --push`, never by hand.

`main` takes no direct pushes and no force pushes, for anyone. The full rules are in [AGENTS.md](../../../AGENTS.md).

### Buddies

When a piece of work is teamed up, each person has a set partner. **Mohammed always teams up with Rana**: on the open
decisions, the company and its accounts, the pilot, go / no-go, and anything else Mohammed does with someone. The buddies are
listed on the [roles page](../../2-work/plans/project-management/roles.md#buddies).

### Who decides

| Decision | Who |
| --- | --- |
| Open decisions, architecture, Go code | Mohammed, with Rana on the open decisions |
| Production approval, go / no-go | Mohammed, with Rana on go / no-go |
| What is merged | Magdy |
| CRM and website screens | Ahmed answers for them, Reem builds them |
| Specs, the API contract, carriers and compliance | Rana |
| Security reviews | Joe; the dialer's security review is Ahmed's, with Joe |
| Sales and first-line support | JooJoo |

Every kind of work, with who does it, answers for it, is asked and is told, is in the
[RACI chart](../../2-work/plans/project-management/roles.md#the-raci-chart).
