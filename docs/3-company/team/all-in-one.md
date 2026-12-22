# Caller Whale: the team, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [team.pdf](../../pdf-library/team/team.pdf).

## Contents

- [Team](#team)
- [Mohammed](#mohammed)
- [Ahmed](#ahmed)
- [Magdy](#magdy)
- [Reem](#reem)
- [Nadra](#nadra)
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
    MO["Mohammed<br/>Founder, CEO<br/>Go code, architecture, production approval,<br/>carriers, legal"]
    AH["Ahmed<br/>Co-lead<br/>directs the engineers, AI, specs"]
    MA["Magdy<br/>Co-founder, COO<br/>engineering day to day, servers"]
    JJ["JooJoo<br/>CRO<br/>sales, demos, support"]
    subgraph ENG["The engineers"]
        RE["Reem<br/>Lead developer<br/>CRM and website screens"]
        NA["Nadra<br/>Developer<br/>CRM and website screens"]
        GE["Geeha<br/>Mobile app"]
        JO["Joe<br/>Security"]
    end
    MO --> AH
    MO --> MA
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
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Nadra", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 74
    bar [69, 20, 19, 42, 3, 6, 3, 12]
```

### The people

| Person | Role | Owns | Not built | Built, to review | Done | AI reviewed | Human reviewed |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [Mohammed](mohammed.md) | Founder · CEO | All Go code, architecture, production approval; the company, EIN and bank; legal and compliance, with the lawyer; carriers, the Telnyx account, 10DLC, numbers and SIP setup | 69 | 76 | 1 | 64 | 0 |
| [Ahmed](ahmed.md) | Co-lead with Mohammed · strongest in AI, agentic, CNN | Directs the engineers and builds with them; the customer demo; the dialer security review; checks Reem's and Nadra's pull requests; AI and agentic work, AI prompts; specs and the API contract | 20 | 6 | 0 | 5 | 0 |
| [Magdy](magdy.md) | Co-founder · COO | Leads engineering day to day; merges pull requests; the servers | 19 | 7 | 0 | 0 | 0 |
| [Reem](reem.md) | Lead developer · eager to learn | The CRM and website front ends, with Nadra; learning Go; data quality, pre-merge checks, second reviewer on Go pull requests, browser tests | 42 | 14 | 0 | 3 | 0 |
| [Nadra](nadra.md) | Developer | The CRM and website front ends, with Reem; data quality, pre-merge checks and browser tests, with Reem | 3 | 0 | 0 | 0 | 0 |
| [JooJoo](joojoo.md) | CRO | Sales, demos, first-line support | 6 | 0 | 0 | 0 | 0 |
| [Geeha](geeha.md) | Mobile | The mobile app | 3 | 0 | 0 | 0 | 0 |
| [Joe](joe.md) | Security | Security: reviews, hardening and the security task list | 12 | 3 | 0 | 0 | 0 |
| **In all** | | | **174** | **106** | **1** | **72** | **0** |

Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.

### More

- [How we work](how-we-work.md): how a task is taken, built, reviewed and released.
- [Roles and the RACI chart](../../2-work/plans/project-management/roles.md): who does, answers for, is asked and is told, for each kind of work.
- [Every task](../../2-work/tasks/README.md), with its owner, and [by phase](../../2-work/tasks/by-phase.md).

The people pages and the numbers here are made by `tools/docs-tasks.py` from the roles page and the task lists.

---

## Mohammed

**Founder · CEO.** 146 tasks: 69 not built, 76 built and waiting for work and review, 1 done; 64 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Mohammed owns

```mermaid
mindmap
  root((Mohammed))
    Owns
      All Go code, architecture, production approval
      the company, EIN and bank
      legal and compliance, with the lawyer
      carriers, the Telnyx account, 10DLC, numbers and SIP setup
    Answers for
      Open decisions
      Server features Go and architecture
      Carriers, Telnyx, 10DLC, numbers, SIP
      Terms, privacy, compliance
      Tech research
      Company, EIN and bank
      Pilot
      Go / no-go
      Release and publish
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB', 'pie3': '#16A34A'}}}%%
pie showData
    title Mohammed's tasks
    "Built, to review" : 76
    "Not built" : 69
    "Done" : 1
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Open decisions; Server features (Go) and architecture; Carriers, Telnyx, 10DLC, numbers, SIP; Terms, privacy, compliance; Tech research; Company, EIN and bank; Pilot; Go / no-go; Release and publish |
| **Does** | Open decisions; Server features (Go) and architecture; Carriers, Telnyx, 10DLC, numbers, SIP; Tech research; Company, EIN and bank; Go / no-go |
| **Is asked first** | AI, agentic work and prompts; Specs and the API contract; Data quality; Servers |
| **Is told** | CRM screens and the website; Mobile app; Security review; Dialer security review; Customer demo; Sales and first-line support |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| AI-06 | The AI's price, and the shared-learning discount's final size | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-01 | Research how to register the company in the US (state, LLC or C-corp, registered agent, EIN, costs), with options and a recommendation for Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-02 | Register the US company and get its EIN | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-03 | Open the company's bank account | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-04 | Find an accountant for US taxes and bookkeeping | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-05 | Monthly budget: what each supplier costs today (VPS, Telnyx, Firebase, AI providers, GitHub, domains, tools) and the runway | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-06 | Set the spending limit Magdy may approve without Mohammed | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-07 | Paddle seller account (live) and Stripe account, in the company's name | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| CRM-16 | Turn on the teams_v2 switch for a first agency and watch it. On for Mohammed Hesham's workspace since 2026-12-07 (one person, no teams yet): the CRM's leads, team and attendance screens and the access page work under the new rules. Still to watch once it has teams and people; the CRM's team switch (WEB-03) is built | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| CRM-48 | What the staff dashboard still leaves to build, each part once what it waits for is there. Built so far: the settings check for every service, the real AI cost by agency, and every agency's email standing Reviewed (2026-12-10), what is built so far: crm-core asked the assistant, learning and the dialer for their settings one after another, 5 seconds each, while the sign-in service waits 8 seconds for crm-core's whole answer, so two slow services lost crm-core's own list with theirs; they are now asked at once. Tested in TestTheSettingsCheckGathersThePrivateServices. Noted, not changed: an answer's AI cost is not counted if the person's request is cancelled in the instant after the assistant answers; one answer over $100 is not counted at all. | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | AI |
| DAT-04 | Skip tracing and its use counted in budgets | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| DAT-12 | Exact locations and 'leads near here' on the server (scaffolds/leads-map). Exact places are built (crm-places); 'leads near here' is not | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| DOC-09 | Tasks of an early phase that need a later one: move the phase or drop the need (TEL-06, AI-08, AI-10, CRM-17, WEB-34) | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| DOC-10 | Bring services/telnyx/README.md up to date: its 'Not built yet', its state and its folder name are older than the code | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| INF-22 | Decide whether to retire the three production branches that are left (desktop app, Grafana, skip engine; the app branches were retired), and with them the publish step in AGENTS.md | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| INF-27 | Finish the owner settings for calling from the CRM and the invitation card | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| LAW-01 | Shortlist US lawyers who know TCPA, texting and privacy, with prices; Mohammed chooses | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| LAW-02 | Send the lawyer the question list, grouped and with the research behind each | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| LAW-03 | Terms of service and privacy policy, covering personal chats, reports and shared learning (drafts in apps/website/src/legal/ need the lawyer; the governing state is still a placeholder) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-04 | The data processing agreement owners accept at setup (a draft is in apps/website/src/legal/dpa.md) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-05 | The separate agreement and notice for shared AI learning | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-06 | Recording and joining-a-call notices, by state | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-07 | Consent line on website forms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-08 | Consent before passing a lead to another agency | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-09 | The opt-out word list for texts, and what counts as an opt-out | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-10 | 10DLC campaign wording (what the texts are for, sample messages, opt-in) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-11 | What is sent to a person who asks for their data | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-12 | Retention periods: messages, recordings, records, stale leads, closed agencies | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-13 | A client leaving an agency: what happens to their leads | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-14 | Registry checks (do not call) through each agency's own access, and their cost | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-15 | The breach procedure: the lawyer's part | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-16 | Name the server's country in the terms | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-17 | The learning store's switch-on checklist, checked item by item | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| LAW-18 | Campaigns (email and text): which states' rules apply and what they cost, kept current | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-19 | An end-user licence agreement (EULA) for the desktop app: licensed, not sold; no copying, decompiling, reverse engineering, removing protections or building a competing product; accepted at install | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-20 | Strengthen section 6 of the terms: no copying, scraping, reverse engineering or imitating the service, its screens or its data; a new terms version (every account accepts it again) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-21 | Register the Caller Whale name and logo as a US trademark, and copyright in the code if the lawyer advises it | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-22 | Everyone on the team signs an agreement that the code and work belong to the company, with confidentiality | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| LAW-23 | The privacy notice says how long contact form messages are kept (the code keeps them 180 days) | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| LAW-24 | Timesheets: what may be used for pay, and what people must be told | [Legal and compliance](../../2-work/tasks/company/in-depth/legal.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| MOB-03 | Decide whether the desktop app stays or the mobile app takes its place | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| RES-01 | Research the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | [Tech research](../../2-work/tasks/engineering/in-depth/tech-research.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| RES-02 | Research the official area code and time zone list and check our table against it | [Tech research](../../2-work/tasks/engineering/in-depth/tech-research.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| TEL-06 | Split traffic from dialer-sms onto the six telnyx- containers | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-08 | Number checks and number health | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| TEL-11 | Budgets for bulk texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-12 | Opt-out and consent rules for texts | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-25 | Several lines (2 or 3) and predictive dialing, as switches behind the platform switch, abandoned calls under 3% (D404, D405, D411) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-30 | The phone service keeps its own copy of recordings, so older calls can still be played | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-31 | A guard against the same call placed twice (a lost answer, two tabs) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-32 | One way to call from the CRM: the Calls screen and the phone panel use different settings and code | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-33 | An incoming call rings the lead's own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task (D397, D400; today it rings one person, then ends) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-36 | Make the credential SIP connection at Telnyx and set it, then a first real call with voice both ways from the browser phone | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| TEL-37 | Limit where a call may be transferred: allowed countries, blocked numbers, and only SIP addresses of the agency's own people. The allowed countries and the workspace's own SIP addresses are checked (TEL-16); blocked numbers are not yet | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-38 | Ring only people whose browser phone is connected, and have the browser phone connect again by itself | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-39 | A SIP login ends when its person is disabled, removed or loses the calling role (today it is kept) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-41 | Our own SIP server (Asterisk or similar), our own machine detection, and wholesale SIP carriers with cheapest-first routing | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| TEL-42 | Fix: an incoming call that ends in voicemail, or that nobody picks up, is logged as missed or voicemail, not Reached | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-44 | Fix: a person answered but the caller's browser phone does not pick up: end the call properly and count it as abandoned | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools Reviewed (2026-12-11): a change an assistant asked for was shown to the person as 'Delete a team' or 'Cancel an invitation', with no workspace, team or invitation named, and role changes left out the teams; the person confirmed without seeing what. The summary now names the workspace, the team, the invitation's address and the teams, and a team or invitation of another workspace is refused. Tested in TestAnAIAsksAndThePersonConfirms. Noted, not changed: the code exchange does not require client_id (PKCE and the return address still tie the code to the assistant). | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-01 | Personal chats: the second database, personal routes in messaging, tests that try to cross between the two databases in every direction; roster sync for agency conversations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-02 | Message requests, block, report (90-day copies) and limits | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-03 | Notification categories, Read and Unread, per-category settings (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-04 | The daily email during a plan's grace period | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-05 | Deleting a closed agency's data after 30 days | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-06 | Clients: the main contact inviting colleagues, the client conversation, partners, two agencies of one client | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-07 | Skip tracing use counted in budgets (the lead's client and AI use already are, in services/billing). Built: usage kind skiptrace, charged to the lead's team, person and client within their budgets and the plan's skiptrace_credits. Reviewed: the budgets, the plan's credits and the charge are one transaction, so two traces at once cannot both take the last of a budget, and a check (check_only, the cost shown before an import) sees the plan's credits too. Running skip tracing and who may (D221) is DAT-04 | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-08 | Booking through the calendar counts once for commission | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-09 | A removed person's calendar events move when their work is handed on | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-10 | Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-11 | Unusual-access alerts sent to the owner and admins as a notification | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-12 | Overview cards from billing, auth and the dialer put together on the dashboard | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-13 | Notice to the team's leads when a website-form lead arrives | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-14 | Notice to the receiving owner when a lead is sent from another agency | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-15 | The apps send idle_seconds and on_call with each refresh; in-app notice beside the new-device email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-17 | Using the shared learning figures in the AI's suggestions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-18 | Leads, stages, tasks, notes, tags and files on the server, with virus checks on files | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-19 | Handoffs that move only on accept, booking in a closer's free time, deals and commissions | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-20 | Clients, what each one sees, and client approval of a list before calling | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-21 | Reports and overviews, and the weekly or monthly report by email | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-22 | Website forms, keys for outside tools, events out | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-23 | Referring a lead to another agency, with the person's agreement | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-24 | Merging leads with a 7-day undo, archiving, and the owner's keeping time | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-25 | Team chat on the server: chats, groups, replies, mentions, reactions, polls, unread counts (messaging, live) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-26 | Email with leads from the agency's own domain (crm-core) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-27 | Sign-in, the second step, sessions and invitations (auth) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-28 | Roles and what each may see, enforced on every request (authz) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-29 | Masked numbers, a record of who opened what, unusual-access alerts | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-30 | Data requests: find, export or delete everything about one person | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-31 | Restoring one agency from a backup, by staff with the owner's confirmation | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-32 | Billing: plans, seats, budgets, usage counted (billing). Parked until the main steps are done | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-33 | Caller Whale's own emails: codes, invitations, reports (notifications) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-34 | Google Calendar for closers: busy times and the Caller Whale calendar (server side) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-35 | Leads as CSV for the people allowed, every export recorded, formulas written as text | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-36 | Call lists, mail lists and report files as PDF (services/exports) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Built, to review | AI |
| CRM-37 | A whole workspace download | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Built, to review | AI |
| CRM-38 | A recycle bin for deleted lists (30 days) and point-in-time restore (scaffolds/backup-restore) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Built, to review | AI |
| CRM-39 | Texts, push and in-app notifications from the notification service | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Built, to review | AI |
| CRM-40 | Goals per agency, team and person, with each person's progress | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-41 | QA scorecards: calls scored against a checklist with points | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-42 | Shifts, attendance and timesheets, counted from each person's status, with the shift indicator and Meeting (D406) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-43 | Staff stops and caps per agency, legal hold, traceback search, calling rules by area code, practice agencies | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-44 | Invitation links that give the access: management invitations, open links, link names, the preview card, withdrawing that wipes the link | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-45 | Access history, access that ends on a date, invite requests, the access check-up | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-46 | Staff roles Support and Viewer, and a second founder's approval for dangerous actions and powerful invitations | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| CRM-47 | The staff dashboard's server: agencies, people, staff work, customer health, usage, surveys, help articles, heartbeats, emails to the founders | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (importing-lists, importing-worker, crm-core). Reviewed (2026-12-10): starting an upload made the new list in the CRM before checking the chosen team, so an import refused for its team left an empty list behind each time; the list is now made last, after the checks and after the job and its folder are ready, and the job is only saved once the list is made, so a refused or failed import leaves no list. Tested in TeamChoiceTest (importing-lists). Noted, not changed: if the CRM makes the list but its answer is lost, or saving the job fails in the instant after, an empty list is still left (the person uploading cannot always delete a list: that is the owner's and admins'); two uploads started at the same instant can pass the three-at-a-time limit together; a piece sent again after the upload is complete can still replace one the worker is about to read (only the uploader's own file, and its fingerprint is checked again) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| DAT-10 | The learning store (learning): keyed hashes and shapes only, off by default. Reviewed (2026-12-10): an opt-out, a list deletion or a person's removal that arrived while an import was being written missed that import's rows (the import checked first and wrote afterwards, so a workspace that had just opted out, or a person who had just asked to be removed everywhere, was kept until the rows expired). An import now checks and writes in one transaction under shared locks, and each erasure takes the matching lock alone, so it waits for an import already writing and then removes its rows too. Also: the column titles of a list are kept for good and are not erased with anyone's rows, and a list whose first row was read as its titles kept that person's name, phone or email there; a title with an @, a run of seven digits or more, or over 60 characters is no longer kept (tested in TestAnErasureDuringAnImportMissesNothing). A person erased in one workspace, or a deleted list, is now remembered (a keyed hash of the person with the workspace's own key; the list's id), so a copy of their rows that arrives later (a retry, or a batch already on its way) is not taken in again; a title with seven digits in all ('512 555 0100'), not only in a row, or over 60 characters as written is refused, and titles kept before the check that it would refuse are dropped when the store starts. Noted, not changed: a title that is only a name ('Pat Owner') cannot be told from a real title and is still kept. | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| DAT-11 | Skip tracing on the server (services/skip-tracing). Built: the web app's checks run on the server | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Built, to review | — |
| DOC-01 | The at-a-glance product pages, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-02 | The in-depth product pages, every rule and its state, pictures first, with a PDF each and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-03 | Flow charts, at a glance and in depth, each with a PDF and all in one | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-07 | Tasks, at a glance and in depth, with a PDF each and all in one; the at-a-glance pages made from the lists by tools/docs-tasks.py | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | [Docs](../../2-work/tasks/product/in-depth/docs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Built, to review | — |
| INF-18 | npm workspaces and @callerwhale/ packages; shared Go modules; services in services/<name>; apps in apps/ with one Rust workspace | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-19 | The engine in engines/skip-engine, scaffolds in scaffolds/, env/, contracts/, tools/, deploy/ and docs/ at the root | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts Reviewed (2026-12-10): Canadian numbers are called and texted by default (TELNYX_ALLOWED_PREFIXES is +1), but no Canadian area code was listed, so a Canadian lead's hours were the agency's: at 8:00 in New York it is 5:00 in Vancouver. Canada's area codes are now listed, those that span zones under each (eastern Quebec, Labrador, north-western Ontario, British Columbia, the territories). Arizona's 928 also covers the Navajo Nation, which keeps daylight time, so it now counts both zones (tested in TestACanadianLeadsHoursAreTheirOwn). Owner's decision (2026-12-11): each region keeps its own law. A Canadian lead is now called and texted 9:00 to 21:30 on weekdays and 10:00 to 18:00 at weekends, their time (the CRTC's telemarketing hours); the US keeps 8:00 to 21:00 every day. The agency's own shorter hours still count inside these. Tested in TestEachRegionKeepsItsOwnCallingHours. US states whose law is stricter than the federal hours now keep their own, from the number's area code (stateHours in lead_zones.go): Alabama, Louisiana, Mississippi and Utah (no Sundays), Connecticut, Florida, Kansas, Kentucky, Maryland, Massachusetts, Minnesota, Oklahoma, Pennsylvania (Sundays from 13:30), Rhode Island, Texas (9:00, Sundays from noon) and Washington. Tested in TestAStatesOwnCallingHoursCount. Noted, not changed: the state list is to be checked by someone who knows the law before launch; state public holidays (Alabama, Louisiana, Rhode Island, Utah) are not modelled; a number that moved to another state keeps its area code's rules. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-16 | Click to call and auto dialing of one lead with the queue in the browser, tried with the simulator (the standard, D407 to D410, is not built) Reviewed (2026-12-10): a call in progress could be transferred to any number or sip: address, without the country and premium-rate check a call it places has, and the agency pays for that leg: a +1-900 or foreign number, or a SIP address outside Caller Whale. A transferred number now passes the same check (numberAllowed), and a sip: address must be the browser phone of someone in the workspace. Tested in TestEveryCallScenarioLogsTheRightOutcomeOnceWhateverTheWebhookOrder. Noted, not changed: the agency's limit on calls at once is counted before the call is saved, so two calls started at the same instant can both pass it. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice Reviewed (2026-12-10): with machine detection on, a call was put through to the caller only when detection said 'human'. When it was not sure (not_sure), nothing happened: a person who answered heard nothing until they hung up, a dropped call for them and a lost one for the agent. An unsure answer is now put through, as a person's is. Tested in TestAnUnsureAnswerIsPutThroughToTheCaller, with a new simulator scenario (unsure_answer, numbers ending 0014). Noted, not changed: recording starts with the spoken notice, not after it, so the notice itself is on the recording. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-18 | Listen, whisper, take over and transfer Reviewed (2026-12-10): joining a live call checked only that the joiner was at least a deputy of the lead's team, not that they ranked above the person on the call (D119 says by rank, as D76). A deputy could listen in on, whisper into or take over their team lead's call, and a team lead the owner's. The joiner must now rank above the person on the call. Tested in TestOnlySomeoneAboveTheCallerJoinsTheCall. Transfers are TEL-16's fix (#652). | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-19 | Incoming calls ring one person (the lead's agent if free, else a free agent, else a team lead), else voicemail; the standard order is TEL-33 Reviewed (2026-12-10): a person's 'available' status outlives their place in the workspace, so someone removed from it (or no longer allowed to call) who was available was still rung by a lead's call, and the number's owner was rung for a number with no lead behind it; who a call rings is now checked against the rules first, and passed over if not allowed (tested in TestTeamNumbersHoursStatusAndInboundRinging). Noted, not changed: if the person rung does not answer, the call is not passed to the next one or to voicemail; and a removed person's status and calling login are kept, only not used. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert Reviewed (2026-12-10): the unanswered-text check read the same 500 waiting threads, across every agency, each minute; waits still inside a team's closed hours were passed over but stayed first, so once 500 of them were waiting (overnight, say) no other text was ever checked; it now goes through them all in pages, in a fixed order (tested in TestEveryWaitingTextIsChecked). Someone who took a conversation over kept it after leaving the lead's team or the workspace, so the agent could not send and only the owner could take it back; it now returns to the agent once the CRM no longer ranks the holder above them (tested in TestLeadThreads). Two people taking over at once: the second no longer overwrites the first. Noted, not changed: a wait with no team lead or deputy to tell is marked told, so nobody hears of it. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing Reviewed (2026-12-10): a scheduled text's time was moved inside the lead's texting hours when it was scheduled, but not checked again when it came due. If the dialer was down overnight, or the agency shortened its hours since, it was sent as soon as the dialer ran, at 3:00 where the lead lives. A due text outside the lead's hours now waits for the next hour inside them (cancelled if no hour is inside them in every zone of the number). Tested in TestHoursTemplatesScheduledAndBulk. Noted, not changed: a suspension staff clear starts again from good standing, but the 30-day rates that caused it are unchanged, so the next check warns the agency again at once and it can climb back within days; and details changed after the campaign was refused are sent with the campaign only, not the brand. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after Reviewed (2026-12-10): the charge after a call or text was checked against the budgets and the plan's allowance again, so a call that itself took the last of them was refused and nothing was recorded: a 2-hour call with 10 minutes left was charged 0, to the budgets and the plan. A charge billing did not take (billing down) was only logged. Billing now records a use that already happened (already_used) whatever is left, and the dialer keeps a charge billing did not take and sends it again (waiting_charges) until it does; the request id keeps it counted once. Tested in TestAChargeIsNeverLost and billing's test_a_call_that_ran_past_a_budget_is_still_charged_in_full. Noted, not changed: a request to raise a team's or a client's budget is not checked to come from one of its people (it only asks; the owner decides). | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts Reviewed (2026-12-10): an opt-out reply reached the CRM's block list once, after the reply was saved. If the CRM was down, the failure was only logged and the carrier's resend was a repeat, so the block was lost. For 'stop calling me' nothing in the dialer blocks calls, so the lead could still be called. The block (or START's lift) is now saved in the reply's own transaction and sent until the CRM takes it: at once, then by the scheduled-texts loop, oldest first for each number, so a START never overtakes the STOP before it. The agent's 'opt-out' choice uses the same queue. Tested in TestAnOptOutReachesTheCRMAfterAnOutage. Review findings fixed: one number's blocks are queued and sent under one lock, so two senders can't send them out of order; a number the CRM keeps refusing is tried after the others, so it never holds them back; the lead is set only on the block its reply made; an erasure removes that number's waiting blocks, which hold what the person wrote; and the CRM takes a reply's block for the whole workspace from any number in it, even one whose owner was removed (TestTheDialerBlocksAndAsksByNumber, TestErasureRemovesANumbersCallsAndTexts). | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays Reviewed (2026-12-10): the simulator only answers someone with its key, and every scenario is played. Two text scenarios passed without checking: the lead's reply passed as 'received' whether or not it reached the lead's thread, and the STOP scenario passed on any refused text, so a text refused for the hours or for want of consent looked like the STOP working. Both now check: the reply and the STOP must be new in the lead's thread, and a text must go through before the STOP and be refused after it (tested in TestTheTextScenariosCheckWhatTheyClaim). Noted, not changed: TELNYX_MODE left empty means simulate, so a live deployment that forgets it places no real calls (safe, but silent). | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-28 | The caller's browser phone joined to an outgoing call when a person answers; status changes told to the CRM Reviewed (2026-12-10): the bridge on an answer was reviewed under TEL-17. A status change was told to the CRM once; if the CRM was down it was only logged and lost, though the CRM's attendance and timesheets are made of these changes. Each change now waits in the dialer and is sent again until the CRM takes it, each person's in order, with the time it was made; the CRM records it at that time, refusing one in the future or over a week old (tested in TestAStatusChangeReachesTheCRMAfterAnOutage and crm-core's TestShiftIndicatorMeetingAndIdleEnd). Noted, not changed: a late change still counts as activity on the shift at the moment it arrives, not when it was made. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-29 | Texts stopped before they go (link shorteners, refused topics, requests for secrets); numbers outside the US and Canada closed unless opened Reviewed (2026-12-10): no bug found. The content checks run on every kind of send (single, scheduled, bulk, from a template), and the country checks on calls, transfers and texts. Noted, not changed: the content filters are a first net and can be got round, for example with spaces or invisible characters inside a link or a word, or 'send me the code' without 'your'. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-34 | SIP logins and short-lived tokens for the browser phone; the agent's, closer's and team lead's SIP legs Reviewed (2026-12-10): a browser calling token was issued even when the credential SIP connection had an outbound voice profile, so a browser could dial any number itself, past the dialer's hours, do-not-call list, allowed countries and budgets. The dialer now asks Telnyx about the connection (the answer is kept 5 minutes) and refuses tokens while it can dial out; the README's go-live steps say to leave the profile off. Tested in TestNoCallingTokenWhileTheBrowserCouldDialOut. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-35 | The carrier's webhook handler: signature and age checked, each event kept once, facts in any order; SIP codes read into results Reviewed (2026-12-10): a delivery report that came while the carrier's answer to the send was being saved could be lost for good. The report found no text with that carrier id yet, so it was saved unlinked. The send had already looked for waiting reports, so it never applied it, and the text stayed queued. A report and the send's answer now take the carrier id's lock in turn, and a report is saved and applied in one transaction, so a saved report is never left unapplied. The carrier id is saved on its own first, so it is kept even if applying waiting reports fails; the scheduled-texts loop then applies any it could not. Tested in TestADeliveryReportDuringTheSendIsNotLost and TestAWaitingDeliveryReportIsAppliedLater. Noted, not changed: what an event asks the dialer to do (answer an incoming call, transfer, hang up) runs after the event is saved; if that command fails or the service stops in between, the carrier's resend is a repeat and is not acted on again. The call still settles from what the carrier reports. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| TEL-43 | Fix: when machine detection is not sure, treat the call as decided (today a person may answer and hear nobody). Fixed under TEL-17: an unsure answer is put through to the caller | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| TEL-45 | Fix: a scheduled text checks the lead's hours again when it is sent (today only when it is scheduled, so one sent late after an outage can go at night). Fixed under TEL-21: a due text outside the lead's hours waits for the next hour inside them | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| TEL-46 | Local presence: call and text each lead from the agency's number nearest them, so more people answer (an idea common to dialers such as ReadyMode; our own build). Built (2026-12-11): after the number asked for, the one the lead already knows (D117) and the lead's team's (D116), the agency's number with the lead's area code comes first, then one in the lead's time zone (area codes wholly in that zone, US and Canada), then the default as before. On by default; the owner or an admin switches it off with PUT /api/v1/sms/settings {local_presence} (migration 0017). Tested in TestALeadIsCalledFromTheAgencysNumberNearestThem, which fails on the old choice (a San Francisco lead called from the Austin default, not the Los Angeles number). Not built yet: a switch for it in the app's settings, and buying numbers in new area codes (agencies add numbers as before). | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| CRM-49 | Decide whether call reviews (1 to 5 per item) and QA scorecards (points) stay two ways or become one. Decided: they stay two ways (D426) | [CRM backend](../../2-work/tasks/engineering/in-depth/crm-backend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Done | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Ahmed

**Co-lead with Mohammed · strongest in AI, agentic, CNN.** 26 tasks: 20 not built, 6 built and waiting for work and review; 5 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Ahmed owns

```mermaid
mindmap
  root((Ahmed))
    Owns
      Directs the engineers and builds with them
      the customer demo
      the dialer security review
      checks Reem's and Nadra's pull requests
      AI and agentic work, AI prompts
      specs and the API contract
    Answers for
      CRM screens and the website
      AI, agentic work and prompts
      Specs and the API contract
      Dialer security review
      Customer demo
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Ahmed's tasks
    "Not built" : 20
    "Built, to review" : 6
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | CRM screens and the website; AI, agentic work and prompts; Specs and the API contract; Dialer security review; Customer demo |
| **Does** | AI, agentic work and prompts; Specs and the API contract; Dialer security review; Customer demo; Pilot |
| **Is asked first** | Open decisions; Server features (Go) and architecture; Mobile app; Security review; Pre-merge checks and browser tests; Merging pull requests; Sales and first-line support; Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-04 | Outside tools, ClickUp first | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (scaffolds/ai-campaigns) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-17 | Our captions server runs in production: the speech-engine app on Coolify (engines/speech-engine) at captions.callerwhale.com, reached only through the gateway (CAPTIONS_HOST: only the audio socket Telnyx opens, GET /media), the shared CAPTIONS_TOKEN in it and in the dialer, the dialer's CAPTIONS_STREAM_URL, its health watched with the other services, then one real call checked end to end (Telnyx's audio-streaming messages were written without its documentation, which this environment cannot reach) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-18 | More accurate captions, all on our own server: (1) each call's own hotwords (the lead's name, street and city, the agency's name and words like 'callback') given to the recogniser with beam search (sherpa-onnx create_stream(hotwords=…), modified_beam_search); (2) a second, more accurate pass over each finished line (sherpa-onnx's two-pass recipe: NVIDIA Parakeet TDT 0.6B int8 for English, CC-BY-4.0; Moonshine or Whisper tiny, MIT, if a core cannot keep up), with the streaming model kept for the words as they are said; (3) punctuation and capitals (sherpa-onnx's online English punctuation model); (4) noise removal for bad lines (sherpa-onnx's GTCRN speech enhancement), kept only if it measures better; (5) a word-error test set of recorded phone audio, run before any model change, with each change kept only if it lowers the error at the same speed. Begun (2026-12-11, #674): (2) is built: each finished English line is heard again by Parakeet TDT 0.6B v2, in the image at /models/en-final; on 25 call-like lines in synthetic voices as noisy 8 kHz phone audio, words wrong fell from 25.2% to 6.7% and names missed from 12 of 18 to 3, at about a quarter of a core per call. Beam search alone did not help (24.8%); the NeMo streaming model helped less (15.2%) at six times the work. The test was in services/captions/eval, now engines/speech-engine/tools/eval; it still needs recorded calls in place of the synthetic voices. Hotwords on the first pass helped little (24.4%, names missed 10 of 18 at best), so (1) is left until it can reach the second pass. Left: (1), (3) punctuation for the words as they are said, (4) noise removal. Engine (2026-12-11, the owner's decision: one engine, a Go core with the C++ model libraries, Python only where it helps): engines/speech-engine replaces services/captions and services/translate. One container hears each side of the call, finishes each line and translates it in one process, then sends the finished line with its translation together. The words shown while someone is still talking are heard again by the accurate model about once a second, so they are as good as the finished line: words wrong while speaking fell from 26.3% to 7.4% on the test set, and every finished line is punctuated (25 of 25). A line arrives about a second after it is said; translation takes 55 to 78 ms a line, against about 200 ms before. Python stays for building the translation models into the image and for the accuracy test (engines/speech-engine/tools), and the Go tool cmd/speech-eval scores the engine's own way of hearing. The owner or an admin picks both languages in Settings, Workspace, Live captions. That settles (3): the live words are punctuated by the second pass. (4) measured (2026-12-11): sherpa-onnx's GTCRN denoiser before the accurate pass made phone audio worse (14.8% words wrong against 7.4%, at more work), so it is left out; another denoiser is worth trying only with recorded calls. Each side of a call is now heard by its own worker and a slow dialer gets only the newest live words, so on a two-sided real-time test the longest wait between the agent's live updates fell from 1.9 s to 1.2 s. Left now: (1), and (5) recorded calls for the test set Spanish (2026-12-11): heard without a streaming model, so no model of unchecked licence is needed: Silero VAD (MIT) finds where each line starts and ends, and NVIDIA Parakeet TDT 0.6B v3 (CC-BY-4.0) hears the line so far about once a second, then the whole line. On 25 Spanish call lines in four synthetic voices: 8.3% of live words and 7.8% of finished words wrong, every line punctuated, against 13.7% and 10.3% for the Kroko streaming model alone (numbers left out of the count). Spanish captions are in the image by default. Bigger and better (2026-12-11): Spanish's accurate model is now Moondream's Parakeet Ultra (CC-BY-4.0, a post-training of Parakeet v3, same size and work): 5.9% of live words and 6.9% of finished words wrong on the same set, against v3's 8.3% and 7.8%. Tried for English too and kept off: as the finished pass it got 9.6% wrong against v2's 7.4%. Full size (2026-12-11): the full-size (fp32) Ultra, fetched from Hugging Face, gets 3.4% of live and 3.9% of finished Spanish words wrong, against int8's 5.9% and 6.9%, at 0.64 s of work per second of call against 0.50 s; it adds about 2.4 GB to the image and memory. Full-size v2 for English did worse than its int8 version (8.5% against 7.4%), so English stays int8. Real-estate words (2026-12-15): the English accurate pass listens for a list of the trade's words (hear/hotwords-en.txt: ARV, escrow, lien, HOA, DocuSign…); on 20 lines full of them, finished words wrong fell from 14.9% to 13.6%, the general set unchanged at 7.4%. Bigger models tried and left out: Whisper large-v3, turbo and distil-large-v3.5 for English (8.1–13.3% wrong, 3–17 s of work per second of call); MADLAD-400 3B, M2M-100 1.2B and Opus-MT big for translation (none better both ways than Mozilla's, chrF 75.3 en→es and 80.1 es→en on 30 call lines). Refreshes of the live words are put off by as long as the last one took (2026-12-15): on a 4-core machine a long Spanish line held its side 8 s behind (the agent's opening line at 15.9 s instead of 8.8 s); accuracy unchanged (Spanish live 3.4%, finished 3.9%; English 7.4%). Twice as long caught up too but made Spanish live words worse (5.9%). | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SPEC-01 | Read contracts/api-v1.yaml and contracts/events.md against the running gateway; list what is missing or out of date | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem and Nadra test | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SPEC-03 | Specs for the next web screens Reem and Nadra build, one per screen, from the web rebuild | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SPEC-04 | Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| SPEC-06 | Learn enough Go to read the assistant and mcp services and change their prompts and tool lists, with Mohammed | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up Reviewed (2026-12-11): a callback the lead asked for on a call ('call me back tomorrow at 5') was read in the agency's time zone and hours, so a Toronto lead of an agency in Los Angeles got a callback at 20:00 their time. It is now the lead's own time, from their number, moved into the hours that count for them (their region's law and the agency's hours). Tested in TestReadingCaptionsForSignals. Noted then: the signals are word rules, so a lead's 'don't call me until Tuesday' also suggested an opt-out (changed 2026-12-11, below). Completed (2026-12-11, compared with how carriers and agent-assist tools caption calls): the app's caption bar now shows the real call, both sides, named ('You' and the lead), with the words as they are said and each finished line after; a line the phone line was unsure of shows as unsure, and the bar says when captions are off or paused with the recording. The dialer asks Telnyx for both tracks with interim results, keeps who said each line and how sure the carrier was, reads signals from the lead's lines only (the agent saying 'call me back' is not the lead asking), and the app asks only for the lines after the last one it has. The owner or an admin can pick Spanish captions (D285); signals are read from English captions only. Tested in TestLiveCaptionsHearBothSidesAsTheyAreSaid and the app's call-captions tests. Our own captions (2026-12-11, the owner's decision: captions made on our servers, not taken from an outside transcription service): the new captions service (services/captions) hears the call on our servers with an open streaming speech model (sherpa-onnx, English model Apache 2.0); Telnyx only streams the call's audio to it, both sides, at an address the dialer signs per call; it sends each line to the dialer with a shared token, as it is said and when it is finished, with how sure it was. The carrier's transcription is no longer asked for. Spanish needs its model built into the image once its licence is checked. 'Don't call me until Tuesday', 'not till 5', 'busy until tomorrow' are now a callback at that time, not an opt-out (an opt-out said as well still counts). Tested in TestOnlyOurCaptionsServerFeedsCaptions, TestLiveCaptionsHearBothSidesAsTheyAreSaid, TestReadingCaptionsForSignals and the captions service's tests, one of which hears a real phone recording. To check before launch: Telnyx's media streaming settings on one real call, and the captions server's address published through the gateway. Trying captions without a call (2026-12-15): Settings, Live captions, Try captions plays a sample call (the agent and the lead, English or Spanish, synthetic voices) or uses the microphone; the page streams it to our speech engine through a practice address the dialer signs (POST /api/v1/calls/captions-try), and the lines, live words and the lead's translations come back on the same socket. Nothing is stored, no call is made, 5 minutes at most, 20 a person an hour. The web app's security policy names the engine with VITE_CALLERWHALE_CAPTIONS_URL (the Actions variable CALLERWHALE_CAPTIONS_URL, wss://captions.callerwhale.com/media), without which trying is blocked in production. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-12 | Lead summaries, drafted texts and emails, and 'How do I...' (assistant) Reviewed (2026-12-11): the link check its drafts share with the website helper kept an address that only started like the site's; fixed with AI-13. Noted, not changed: a drafted text's length (under 300 characters) is asked of the model, not enforced; the agent sees and edits every draft, and nothing is sent from the assistant. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price Reviewed (2026-12-11): an AI reply was kept if it merely said it would not state a price: nothing checked, so a visitor who talked the model round got a price. An AI reply that states an amount of money is now replaced by a pointer to the pricing page. Also, a web address was kept when it only started like the site's, so https://callerwhale.com.evil.example reached the page; only the site's own scheme and host are kept now. Tested in TestTheWebsiteAIKeepsOnlyItsOwnLinksAndNeverAPrice. Noted, not changed: the visitor sends the whole conversation, the AI's earlier turns included, so they can put words in its mouth; the rules, the price check and the link check still hold. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (mcp) Reviewed (2026-12-11): no bug found in the mcp service. Every tool checks the connection's scope, auth checks the token and the person's access on every call (a sign-in kept 20 seconds), and no tool reaches calls, texts or money. Noted, not changed: the per-connection rate limit's memory is never cleared, which grows only with the number of connections. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-16 | Drafted replies in support conversations, never sent by themselves Reviewed (2026-12-11): no new bug; its drafting was reviewed with CRM-47 (#365), which made the newest message always reach the AI. Noted, not changed: the customer's words go to the AI as facts, so a customer can try to steer the draft; the member of staff reads and changes every draft before sending. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-19 | Translated captions, on our own server: the lead's finished lines shown in the agent's language too (first Spanish to English and English to Spanish), each translated line under the heard one and marked as a translation; the AI suggestions still read only the heard words. An open model run on CPU next to the captions server (candidates: Mozilla's Bergamot models from mozilla/firefox-translations-models, MPL-2.0, made for CPU; OPUS-MT through CTranslate2, CC-BY-4.0); each model's licence checked before it ships. Also: the Spanish speech model's licence (Banafo Kroko, on Hugging Face, not reachable here) checked, or a Spanish model with a known licence (NVIDIA Parakeet TDT 0.6B v3 or NeMo's multilingual fast conformer, both CC-BY-4.0) Built (2026-12-11): services/translate, its own image and container (port 8131, private: only the dialer reaches it). Mozilla's teacher models for en-es and es-en (MPL-2.0; the smaller student models use a decoder CTranslate2 cannot run), downloaded with checked hashes and converted to CTranslate2 int8 while the image is built (about 210 MB a pair); about a fifth of a second a line on one core. The dialer sends each of the lead's finished lines when the agency picked another language (PUT /api/v1/calls/captions-translation {to: en, es or empty}, owner or admin) and keeps the translation beside the line (call_captions.translation, deleted with it); a translation follows its line by a moment and never holds it back. The caption bar shows it under the heard line. Still to do: a settings screen for the captions language and the translation (both are set through the API today), Spanish captions themselves (the Spanish speech model's licence is still unchecked), and a check of the translations on real calls. Slips seen in testing: 'celda' for a phone 'cell', names turned into English ones (Arturo, Arthur). Engine (2026-12-11, the owner's decision: one engine, a Go core with the C++ model libraries, Python only where it helps): engines/speech-engine replaces services/captions and services/translate. One container hears each side of the call, finishes each line and translates it in one process, then sends the finished line with its translation together. The words shown while someone is still talking are heard again by the accurate model about once a second, so they are as good as the finished line: words wrong while speaking fell from 26.3% to 7.4% on the test set, and every finished line is punctuated (25 of 25). A line arrives about a second after it is said; translation takes 55 to 78 ms a line, against about 200 ms before. Python stays for building the translation models into the image and for the accuracy test (engines/speech-engine/tools), and the Go tool cmd/speech-eval scores the engine's own way of hearing. The owner or an admin picks both languages in Settings, Workspace, Live captions. Spanish (2026-12-11): heard without a streaming model, so no model of unchecked licence is needed: Silero VAD (MIT) finds where each line starts and ends, and NVIDIA Parakeet TDT 0.6B v3 (CC-BY-4.0) hears the line so far about once a second, then the whole line. On 25 Spanish call lines in four synthetic voices: 8.3% of live words and 7.8% of finished words wrong, every line punctuated, against 13.7% and 10.3% for the Kroko streaming model alone (numbers left out of the count). Spanish captions are in the image by default. Bigger and better (2026-12-11): Spanish's accurate model is now Moondream's Parakeet Ultra (CC-BY-4.0, a post-training of Parakeet v3, same size and work): 5.9% of live words and 6.9% of finished words wrong on the same set, against v3's 8.3% and 7.8%. Tried for English too and kept off: as the finished pass it got 9.6% wrong against v2's 7.4%. Full size (2026-12-11): the full-size (fp32) Ultra, fetched from Hugging Face, gets 3.4% of live and 3.9% of finished Spanish words wrong, against int8's 5.9% and 6.9%, at 0.64 s of work per second of call against 0.50 s; it adds about 2.4 GB to the image and memory. Full-size v2 for English did worse than its int8 version (8.5% against 7.4%), so English stays int8. Real-estate words (2026-12-15): the English accurate pass listens for a list of the trade's words (hear/hotwords-en.txt: ARV, escrow, lien, HOA, DocuSign…); on 20 lines full of them, finished words wrong fell from 14.9% to 13.6%, the general set unchanged at 7.4%. Bigger models tried and left out: Whisper large-v3, turbo and distil-large-v3.5 for English (8.1–13.3% wrong, 3–17 s of work per second of call); MADLAD-400 3B, M2M-100 1.2B and Opus-MT big for translation (none better both ways than Mozilla's, chrF 75.3 en→es and 80.1 es→en on 30 call lines). Each finished line is translated one sentence at a time (2026-12-15): given two, the models sometimes dropped the second ('What kind of offer are we talking about? I'm not sure what it's worth right now.' came back as only the question). | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Magdy

**Co-founder · COO.** 26 tasks: 19 not built, 7 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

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

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| BIZ-13 | Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-15 | Weekly meeting and status format between Mohammed and Magdy | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-16 | Hiring: the profile of a Go developer to help with the backend | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| INF-01 | Learn the setup: production branches, the image swap, each Coolify app | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-03 | The first restore test, then once a month | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-05 | The ClamAV container for scanning files on leads | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| INF-09 | Tune alert lines with real traffic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| INF-10 | Set the agent, assistant and billing settings in Coolify (AGENT_TOKEN, ASSISTANT_, crm-core's BILLING_) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| INF-20 | The engine gets its own pyproject.toml and lock file (it still installs from requirements.txt) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-21 | Billing stops restarting: the short core-api= token leaves BILLING_TOKENS | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-23 | Delete the old build caches and leftovers (Caller Whale CRM/target/, Turf/), with the owner's approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-24 | The provisioning service: its plan is reserved, nothing is built | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| INF-26 | Set the tokens for heartbeats and monitoring, have backups and restore tests report in, and try the monitoring screens against the real Prometheus and Loki | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-12 | Production branches (three are left) and the publish tool, refreshed after every merge to main | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-13 | CI with the required CI summary check on every pull request | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (grafana-proxy) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-15 | Safety and protection: main's ruleset, one CI workflow that always runs, desktop apps with their own workflows | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-16 | Images built in CI on main, pushed to the GitHub container registry, tagged with the commit | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-17 | Coolify runs every service from its image, pinned by digest, deployed after approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-25 | The monitoring screens' numbers: fixed questions to Prometheus and Loki through alert-relay | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Reem

**Lead developer · eager to learn.** 56 tasks: 42 not built, 14 built and waiting for work and review; 3 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Reem owns

```mermaid
mindmap
  root((Reem))
    Owns
      The CRM and website front ends, with Nadra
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
    "Not built" : 42
    "Built, to review" : 14
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Data quality; Pre-merge checks and browser tests |
| **Does** | CRM screens and the website; Data quality; Pre-merge checks and browser tests; Merging pull requests; Pilot |
| **Is asked first** | Server features (Go) and architecture; Specs and the API contract; Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| DAT-02 | Turn on the CRM's import check (P-5) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DAT-03 | US-only phone numbers at import | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| DSK-02 | The older desktop app (apps/lists-desktop): keep or archive | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DSK-04 | The desktop app on Mac | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| QA-01 | Learn the CRM as each role sees it (owner, team lead, agent, client) using a test agency (Reem and Nadra together) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-02 | Run every check by hand on the current build and report what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| QA-03 | A bug report template (steps, expected, actual, screenshot, role, browser) and where bugs go (Reem and Nadra together) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-04 | Write the checks for each new screen as it is built (WEB tasks) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| QA-05 | The release sign-off: the list that must pass before Mohammed approves a release | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| QA-06 | First automated browser tests for sign-in and the main CRM pages | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| QA-07 | Go through everything in to review by hand, as each role, and write down what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-40 | The browser phone answers by itself only the leg it expects, not anything that rings in those two minutes | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-05 | Handing on a callback to someone else | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-06 | Budgets and requests to raise them | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-07 | Clients' screens and the client's own view | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-08 | Do-not-call screens for agencies (the staff's review of shared numbers is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-09 | Scripts and the assistant's screens (scoring calls is built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-10 | Commission screen | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-12 | Email screens for agency and client sending domains | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-13 | The export and access screens (masked numbers and the call button are built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-15 | Overviews per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-16 | Keys for outside tools and outgoing events | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-17 | The CRM's outage banner, from the same status as the website | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-18 | Website forms per client | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-19 | Sending a lead to another agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-21 | Carrier registration per agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-22 | Feedback button and 'What's new' inside the CRM (the website's Dashboard has both); more help articles as screens are built | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-23 | Data requests from leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-24 | Shared learning agreement screens for agencies (the staff's view is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-33 | Chat search, attachments and announcements in the Inbox | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-34 | Drawing an area on the map and turning it into a call list | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| DAT-07 | Package the skip engine for the desktop app as a sidecar. Reviewed (2026-12-10): the packaged engine is a one-file executable, which unpacks itself into a temporary folder and runs a second process from it; the app stopped it by killing it outright (after an error or a hang, before an update, and when the app closed), so that folder (hundreds of megabytes) was left behind every time, and before an update the second process could still hold the executable the installer replaces. The app now closes the engine's input first, so it ends by itself and tidies up, and kills it only if it is still running after 5 seconds. Also: a packaged app whose bundled engine was missing fell back to a source checkout and a Python named by the environment; it now says the engine is missing. Then, from Sourcery's review: a kill now ends the second process too (Windows: the whole process tree; elsewhere: the engine's process group); a release build whose bundle could not be found at all reports the engine missing instead of running a checkout; while an update installs (and while the app closes) no call starts the engine again, and a failed install lets it start again; and an engine that did not answer in time is killed at once, so it cannot finish, in the grace period, an import the caller was told had failed and would retry. Tested in stopping_lets_the_engine_exit_by_itself, a_packaged_app_runs_only_its_bundled_engine, an_update_keeps_the_engine_stopped, killing_the_engine_ends_what_it_started and the updater tests. | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call. Reviewed (2026-12-10): on the real CRM, saving a check said 'Lead verdicts updated' but its verdicts stayed on that one device (the action was device-only) and went at the next sync, so a lead the check found do-not-call could still be dialled from the server; each changed verdict is now sent to the server as lead.verdict, which a data operator may send without edit rights, only when the person may save a check; Do not call also marks the lead do-not-call and blocks its number, and a verdict never lifts one. Tested in tests/remote.test.mjs (apps/crm) and TestACheckVerdictReachesTheServer (crm-core). The engine's tests marked a number do-not-call until 2026-12-01, so three began failing on that date; the date is now 2099. Checked, not changed: the desktop host and the dev bridge let the window reach only the Skip Tracing commands, and the dev bridge only from this computer and the page's own origin; a do-not-call number is never the best phone. Noted, not changed: a big list sends one change per lead, queued like any other | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (apps/crm-desktop) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it Reviewed (2026-12-10): the app sent the dialer only some of the outcomes both offer; 'Wrong person' and 'Reached' went as 'auto', so a call the caller marked Wrong person was logged as Reached. Every outcome both sides offer now goes as chosen (tested in apps/crm/tests/dialer-client.test.mjs). The rest holds: the browser sends only the lead, never a number; a hangup the dialer refuses keeps the call on screen; an outcome the dialer had already settled is reported, not saved twice. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-20 | Files on leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-25 | Staff screen for incidents and notices | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-35 | In the CRM: the phone panel, the Call button, the live board, goals, call quality, attendance and timesheets | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-36 | The invitation page, one for every link, and the access screens (history, end dates, requests, check-up) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-37 | The staff dashboard: agencies, people, reviews, search, switches, announcements, work, health, money, connections, calling rules, monitoring | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Nadra

**Developer.** 3 tasks: 3 not built, 0 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What Nadra owns

```mermaid
mindmap
  root((Nadra))
    Owns
      The CRM and website front ends, with Reem
      data quality, pre-merge checks and browser tests, with Reem
```

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Nadra's tasks
    "Not built" : 3
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Does** | CRM screens and the website; Data quality; Pre-merge checks and browser tests; Merging pull requests; Pilot |
| **Is asked first** | Server features (Go) and architecture; Specs and the API contract; Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads; end with one page: how it works, what looks weak, what is still unsure | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-08 | Set up the project on your own computer, write down every step that fails or is not explained, and fix the setup guide (Nadra with Reem) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| WEB-38 | Fix one screen problem found in week one, on importing or on a phone, with screenshots before and after | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## JooJoo

**CRO.** 6 tasks: 6 not built, 0 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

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
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title JooJoo's tasks
    "Not built" : 6
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Sales and first-line support |
| **Does** | Customer demo; Sales and first-line support; Pilot |
| **Is asked first** | Go / no-go |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| BIZ-08 | Final prices per tier: what each tier holds and the margin on each feature | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| BIZ-09 | List of 30 real-estate agencies or wholesalers to approach first, with contact and why they fit | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| BIZ-10 | Beta programme: what beta agencies get (free months, price lock), what they give back (feedback calls) | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| BIZ-11 | Demo script and a demo agency with sample data | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| BIZ-12 | Support routine: where questions arrive, who answers, how fast | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| BIZ-14 | Social accounts and the brand's voice for posts | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Geeha

**Mobile.** 3 tasks: 3 not built, 0 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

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
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Geeha's tasks
    "Not built" : 3
```

### In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Does** | Mobile app |

### The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| MOB-01 | Learn Flutter on a small prototype screen of the CRM | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| MOB-02 | Decide the mobile app's first scope (for example: leads, callbacks, calls on the go) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| MOB-04 | Build the mobile app: calls, texts and follow-ups away from the desk | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.

---

## Joe

**Security.** 15 tasks: 12 not built, 3 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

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

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-04 | The monthly update review (Dependabot), written down each month | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-07 | The breach procedure walked through once as a drill | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-08 | The glib fix with the desktop upgrade | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-15 | Review what is new and powerful: invitation links, second approvals, disabling accounts, stops and legal holds, calling rules, the monitoring questions | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-16 | Decide on the server addresses and security test notes in the public old docs: take them out, or leave them | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |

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
- **Two reviews, each with its own column.** A built task's code is first gone through by an AI (Claude): it looks for bugs, fixes what it finds with a test that fails without the fix, records what it found and what it left in the task, and links its pull request in **AI review**. Then a person reviews it and links their pull request or note in **Human review**. A task is done only after the person's review; the AI's review does not replace it, it makes it shorter.

- **Each task is also an issue on GitHub**, with its phase as the milestone and its area, owner and status as labels, so the work can be followed on the project board. The task list is still where a task is changed: after a change to a list is merged, `python tools/github-tasks.py --apply` brings the issues in step. How: [tasks on GitHub](../../2-work/tasks/README.md#on-github).

The task lists are in [tasks in depth](../../2-work/tasks/README.md).

### A change, from a branch to the servers

```mermaid
flowchart LR
    BR["A branch<br/>named for the change"] --> PR["A pull request<br/>into main"]
    PR --> CI{{"CI summary<br/>passes?"}}
    CI -->|"No"| BR
    CI -->|"Yes"| RV["Review<br/>Reem's and Nadra's pre-merge checks;<br/>Ahmed checks their work;<br/>Reem second on Go"]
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

### How Reem and Nadra work together

- One small pull request for each change, and each reviews the other's.
- Screenshots before and after for anything on screen.
- Before building something new: research with a time limit (half a day for a small task, two days for a big one), then one page saying
  what was learned, what will be built and what is still unsure. What is still unknown at the limit does not block: write it down and take
  the simplest way.
- Stuck for more than a few hours: say so.
- The code is public: no passwords, keys, costs or real people's data in it.

### Reem and Nadra: week one

```mermaid
flowchart LR
    subgraph D12["Days 1 and 2, together"]
        S["Set up the project<br/>QA-08"] --> R["The CRM as each role<br/>QA-01"] --> F["One bug report format<br/>QA-03"]
    end
    F --> RE["Reem, days 3 to 5<br/>first browser tests<br/>QA-06"]
    F --> NA["Nadra, day 3<br/>how importing works<br/>DAT-01"]
    NA --> FX["Nadra, days 4 and 5<br/>one screen fix<br/>WEB-38"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
```

| When | Who | What | Task |
| --- | --- | --- | --- |
| Days 1 and 2 | Both | Set up the project and write down what fails | QA-08 |
| Days 1 and 2 | Both | Go through the CRM as owner, team lead, agent and client, with a test agency | QA-01 |
| Days 1 and 2 | Both | Agree on one bug report format | QA-03 |
| Days 3 to 5 | Reem | First browser tests for sign-in and the main pages, run on their own computer, not the live site | QA-06 |
| Day 3 | Nadra | Learn how importing works and write one page about it | DAT-01 |
| Days 4 and 5 | Nadra | Fix one screen problem found, with screenshots | WEB-38 |

By the end of the week: both can run the project, there is a list of bugs with the worst first, the first browser tests, Nadra's one page
and one fix. Before day 1: GitHub access for both, and a test agency with made-up leads.

### Who decides

| Decision | Who |
| --- | --- |
| Open decisions, architecture, Go code; carriers; legal and compliance | Mohammed |
| Production approval, go / no-go | Mohammed |
| What is merged | Magdy |
| CRM and website screens | Ahmed answers for them, Reem and Nadra build them together |
| Specs and the API contract | Ahmed |
| Research on the tech (only that) | Mohammed |
| Security reviews | Joe; the dialer's security review is Ahmed's, with Joe |
| Sales and first-line support | JooJoo |

Every kind of work, with who does it, answers for it, is asked and is told, is in the
[RACI chart](../../2-work/plans/project-management/roles.md#the-raci-chart).
