# Caller Whale: plans at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [plans-at-a-glance.pdf](../../../pdf-library/plans/at-a-glance/plans-at-a-glance.pdf).

## Contents

- [All the plans at a glance](#all-the-plans-at-a-glance)
- [People, teams, chats and clients at a glance](#people-teams-chats-and-clients-at-a-glance)
- [Messaging, texting and calling at a glance](#messaging-texting-and-calling-at-a-glance)
- [Calls and texts: the standard at a glance](#calls-and-texts-the-standard-at-a-glance)
- [AI assistants and tool connections at a glance](#ai-assistants-and-tool-connections-at-a-glance)
- [Provisioning service at a glance](#provisioning-service-at-a-glance)
- [Web rebuild at a glance](#web-rebuild-at-a-glance)

---

## All the plans at a glance

**Seven plans for work being built or about to be.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    P["People, teams,<br/>chats and clients"] -->|"who may see<br/>and text a lead"| M["Messaging, texting<br/>and calling"]
    P -->|"roles and records"| S["Staff dashboard"]
    P -->|"what an AI may do"| A["AI assistants and<br/>tool connections"]
    M -->|"how calls<br/>must work"| C["Calls and texts:<br/>the standard"]
    M -->|"numbers and minutes<br/>to buy"| V["Provisioning service"]
    S -->|"its screens move into"| W["Web rebuild"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P,M,A,S,C wait
```


| Plan | Where it stands | At a glance | In depth |
| --- | --- | --- | --- |
| People, teams, chats and clients | 39 of 54 steps built, 10 partly | [at a glance](people-teams-chats-clients.md) | [in depth](../in-depth/people-teams-chats-clients/README.md) |
| Messaging, texting and calling | Chat, texts and calls built on the server, tested with a pretend phone company | [at a glance](messaging.md) | [in depth](../in-depth/messaging-sms-voice.md) |
| Calls and texts: the standard | Being agreed topic by topic; topics 1 to 3 are decided, not built | [at a glance](calls-and-texts.md) | [in depth](../in-depth/calls-and-texts/README.md) |
| AI assistants and tool connections | The connector is built; the rest is not started | [at a glance](ai-connections.md) | [in depth](../in-depth/ai-connectors.md) |
| Staff dashboard | Most of it built, none of it reviewed | | [in depth](../in-depth/staff-dashboard.md) |
| Provisioning service | Reserved, nothing built | [at a glance](provisioning.md) | [in depth](../in-depth/provisioning-service.md) |
| Web rebuild | A draft for review, nothing started | [at a glance](web-rebuild.md) | [in depth](../in-depth/web-rebuild/README.md) |

---

## People, teams, chats and clients at a glance

**The biggest plan: 54 steps, each shipped on its own.** 39 built but waiting for work and review, 10 partly built, 5 not started. None is done.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Where the steps stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#D97706', 'pie3': '#2563EB'}}}%%
pie showData
    title 54 steps, none done
    "Built, to review" : 39
    "Partly built" : 10
    "Not started" : 5
```

Built means built and tested on the server, but not done: every built step still needs work and review, and the screens and outside setup for many steps are still to come.

### People and invitations

```mermaid
mindmap
  root((People and invitations))
    ✅ 1 Invitation fixes that need no new design
    ✅ 2 Inviter removed cancels pending invitations; blocked state; held seats; resend and extend
    ✅ 3 Invitations that carry teams
    ✅ 4 Tag #id, search rules, and the three settings phone, find me, message me
    ✅ 13 Owner gone agency paused and handing over ownership
    ✅ 15 Sign-up inside the invitation link
    ✅ 17 Solo workspace upgraded in place to an agency
    ✅ 19 Support access granted by the owner for a set time, recorded
    35 Sign-in with Google, Microsoft and Apple (partly built)
```

### Teams and leads

```mermaid
mindmap
  root((Teams and leads))
    ✅ 11 Teams and roles: several managers, deputies, agents in several teams with the team switch
    ✅ 12 Hand-on screen for a leaving, removed or suspended person's work; suspension holding
    16 Automatic team chats, the agency directory, the 15-minute edit window (partly built)
    20 Leads and teams: moving leads, handoffs inside a team, imports into a team (partly built)
    ✅ 30 Protecting an agency's leads
    ✅ 44 Data requests from leads
```

### Chats and notifications

```mermaid
mindmap
  root((Chats and notifications))
    ❌ 6 Personal chats: the second database, personal routes in the messaging service
    ❌ 7 Message requests, block, report 90-day copies, limits
    ❌ 8 Inbox switch, new-chat search, requests and block screens
    ❌ 9 Terms and privacy text for personal chats and reports needs the lawyer
    10 Lead threads: access by lead, one sender, takeover, reassignment, agent leaving (partly built)
    ❌ 14 Notification categories, Read and Unread tabs, per-category settings
```

### Calls, budgets, do-not-call

```mermaid
mindmap
  root((Calls, budgets, do-not-call))
    21 Phone numbers by person or team, the number a moved lead keeps, recordings following the lead (partly built)
    ✅ 22 Budgets: agency pool, optional team budgets, limits set by managers, charging the lead's team
    ✅ 25 "Do not call": the three kinds, Caller Whale's own database learning from every agency
    26 Scripts per client with a team's own version (partly built)
    ✅ 27 Commission tracking, optional per agency if it can be built
    ✅ 39 Carrier registration per agency 10DLC brand and campaign
```

### Clients, deals, email

```mermaid
mindmap
  root((Clients, deals, email))
    23 Clients: every list and lead marked with its client and who supplied it, the "own business" client (partly built)
    28 Pipeline stages per agency and client (partly built)
    ✅ 29 Email from the agency's or a client's sending domain, with replies returning to the lead's record
    ✅ 36 Website forms per client
    ✅ 37 Sending a lead to another agency
    ✅ 38 Files on leads: upload by whoever holds the lead, sharing by team leads and above, scanning
```

### AI

```mermaid
mindmap
  root((AI))
    ✅ 24 AI limits: the assistant and call helpers reach only what the person can
    ✅ 45 Shared learning by agreement
```

### Running the platform

```mermaid
mindmap
  root((Running the platform))
    ✅ 5 Web cache in the open tab
    18 Plan and billing effects on people (partly built)
    ✅ 31 First setup for a new agency guided, skippable, with a checklist, a walk-through per role
    ✅ 32 Overviews by role owner
    ✅ 33 Keys for outside tools limited, switchable, recorded
    ✅ 34 Public status page, outage banner and owner emails
    ✅ 40 Help and feedback
    ✅ 41 Backups and recovery
    ✅ 42 Monitoring and alerts
    ✅ 43 Security: fix the high-severity library weaknesses GitHub reports before step 1
```

### Repository and releases

```mermaid
mindmap
  root((Repository and releases))
    ✅ 46 Safety and protection
    ✅ 47 Images built in CI beside the branches, pushed to the GitHub container registry
    48 Coolify moves to images, one resource at a time (partly built)
    ✅ 49 npm workspaces: a root package.json over apps/* and packages/*
    ✅ 50 Shared Go modules
    ✅ 51 Services move to services/<name>
    ✅ 52 Apps and desktop move to apps/crm, apps/crm-desktop, apps/crm-web, apps/website
    ✅ 53 The engine moves to engines/skip-engine with its own pyproject.toml and lock file
    ✅ 54 Scaffolds to scaffolds/ and out of the production compose
```

✅ built, needs work and review · partly built says so · ❌ not started

### The order of work

```mermaid
flowchart TB
    A["Invitations, then teams and roles"] --> B["Name tags, the web cache"]
    B --> C["Personal chats and notifications<br/>once the lawyer's text is ready"]
    C --> D["Ownership, solo upgrade, plans, support access"]
    D --> E["Lead threads, numbers, live calls, budgets"]
    E --> F["Clients, AI limits, do-not-call"]
    F --> G["Scripts, call review, commission,<br/>pipeline, booking, email"]
    G --> H["Protecting leads, setup, reports,<br/>integrations, forms, files"]
    H --> I["Carrier registration, help, backups,<br/>monitoring, data requests"]
    I --> J["Repository and releases"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every step goes out behind its own switch and is tried by the owner before it is on for everyone.

Every step in full: [the plan](../in-depth/people-teams-chats-clients/README.md).

---

## Messaging, texting and calling at a glance

**Team chat, texts and calls with leads, built on what already exists. Telnyx is the first phone company.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The steps

```mermaid
flowchart TB
    S0["Step 0: open the phone company account,<br/>start carrier registration"] --> S1["Step 1: team chat, live"]
    S1 --> S2["Step 2: texting a lead,<br/>opt-out, quiet hours"]
    S2 --> S3["Step 3: team notes beside<br/>the lead's messages"]
    S3 --> S4["Step 4: calling from the browser,<br/>auto dialing, the call log"]
    S4 --> S5["Step 5: group texts,<br/>only if customers ask"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class S1,S2,S4 wait
```

Amber: built on the server and tested with a pretend phone company, not finished. Blue: not started.

### Three rules

```mermaid
mindmap
  root((The rules))
    A team note can never leave by text
    The phone company never holds the history
    Email stays on the Mail page for now
```

### Phone companies, in order

```mermaid
flowchart LR
    T["Telnyx first"] --> W["Twilio second"]
    W --> R["A route table picks the cheapest<br/>that can do the job"]
```

The whole plan, with its rules and costs: [the plan](../in-depth/messaging-sms-voice.md) and [its detail](../in-depth/messaging-sms-voice-detail.md).

---

## Calls and texts: the standard at a glance

**How calls must work, agreed topic by topic. Topics 1 to 3 are closed: decided, not built.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The topics

```mermaid
flowchart LR
    T1["1 How a caller calls"] --> T2["2 Dialing style"] --> T3["3 When someone<br/>answers"] --> T4["4 Incoming"] --> T5["5 Transfers<br/>and joining"] --> T6["6 Results"]
    T6 --> T7["7 Numbers"] --> T8["8 Recording<br/>and captions"] --> T9["9 Rules"] --> T10["10 Money<br/>and limits"] --> T11["11 Going live"] --> TX["Then texts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class T1,T2,T3 good
```

Green: agreed. Blue: not yet.

### The rule

```mermaid
mindmap
  root((Every topic))
    What is decided is the standard
    What can vary is a switch
      Owner, admins and team leads
      Or the AI helps, a manager confirms
    The legal rules are not switches
```

### A lead calls back

```mermaid
flowchart TB
    A["A lead calls"] --> B["Their own caller rings<br/>first, 12 seconds"]
    B -->|"answers"| D["Connected. Everyone<br/>sees who took it"]
    B -->|"does not"| C["Everyone with that number<br/>rings at once, 20 seconds"]
    C -->|"first to connect"| D
    C -->|"nobody"| E["Voicemail, and a task<br/>to call back within the hour"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class D good
    class E wait
```

If the own caller is on a call, everyone with that number sees it at once. If they are on Break, Off or closed, it goes straight to everyone.

### Which lead is dialed next

```mermaid
flowchart LR
    A["Due callbacks"] --> B["New leads"] --> C["Retries"] --> D["Locked until<br/>the result is saved"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class D good
```

Blocked leads, and leads outside their hours or at their limits, are skipped. The priority engine sorts inside each group.

### When someone answers

```mermaid
flowchart TB
    A["Somebody answers"] --> B{"Person or machine?"}
    B -->|"A person, not sure,<br/>or still listening at 2 seconds"| C{"A free caller?"}
    B -->|"A machine"| V["Voicemail, and the drop<br/>when it is open"]
    C -->|"Yes"| D["Connected within<br/>2 seconds"]
    C -->|"No"| E["The message,<br/>with an opt-out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class D good
    class V wait
    class E stop
    class B,C ask
```

Our calls ring at least 15 seconds before they are cut. Detection is premium on several lines and predictive, standard on one-line auto
dial, and off on manual calls.

### In short

| Question | Answer |
| --- | --- |
| Where do I call from? | One place at a time: web, desktop or phone. The others only notify. |
| Which number do I use? | The one the lead knows. A new lead gets the closest area code. Closers use their own. |
| What if I am auto dialing? | The call still comes: auto dial stops, or you hold, send to voicemail or pass it on. |
| A blocked lead calls? | Only the team lead sees it. The block stays. |
| My microphone is bad? | It is checked when your shift starts and when your headset changes. |
| Can one agency use all the lines? | No. Each has a limit, and 20% is kept for incoming. |
| Does it dial one lead at a time? | Yes. Several lines and predictive are built, but Coming soon until Caller Whale turns them on. |
| How often is a lead called? | 2 times in 24 hours, 6 in total, 4 hours apart. Never more than 3 in 24 hours. |
| What stops auto dial? | Break, Meeting, shift off, a lost app, the team lead or the owner. |
| I do not save the result? | Nothing is dialed. After 10 minutes it is Reached and I am on Break. |
| Somebody answers and nobody is free? | The message, with press 9 or "stop" to opt out, and a Top Priority task. It should never happen. |
| How long does our call ring? | At least 15 seconds, by law. |
| Who pays for machine detection? | Nobody extra: it is in every plan. |
| Can I leave a recorded voicemail? | Built, but Coming soon until the lawyer answers. Speaking live after the beep is always fine. |
| Can my agency change this? | Yes, on one Calls settings page, except the legal rules and the line limit. |

Every rule: [how a caller calls](../in-depth/calls-and-texts/01-how-a-caller-calls.md), [dialing style](../in-depth/calls-and-texts/02-dialing-style.md), [when someone answers](../in-depth/calls-and-texts/03-when-someone-answers.md). All the topics: [the standard](../in-depth/calls-and-texts/README.md).

---

## AI assistants and tool connections at a glance

**Use Caller Whale from Claude, ChatGPT or Gemini, and use other tools through Caller Whale.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What a person gets

```mermaid
flowchart LR
    A["An AI assistant"] -->|"which leads have a callback today?"| C(("Caller Whale"))
    C -->|"a task in ClickUp,<br/>a Google Meet"| T["Other tools"]

    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C hub
```

### The phases

```mermaid
flowchart TB
    P0["Phase 0: the decisions"] --> P1["Phase 1: the connector,<br/>sign-in and consent"]
    P1 --> P2["Phase 2: CRM data for the connector:<br/>leads, notes, callbacks, tasks"]
    P2 --> P3["Phase 3: other tools,<br/>ClickUp first"]
    P3 --> P4["Phase 4: limits, an audit page,<br/>alerts, a kill switch"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class P1 good
```

Green: the connector (the `mcp` service) is built. The rest is not started.

The whole plan: [AI assistants and tool connections](../in-depth/ai-connectors.md).

---

## Provisioning service at a glance

**When a customer buys a plan, Caller Whale buys from the providers for them. Reserved: nothing is built.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What it would do

```mermaid
flowchart TB
    P["A customer pays for a plan"] --> B["Buy a phone number and<br/>the minutes behind the plan"]
    Q["A workspace nears<br/>its allowance"] --> B2["Buy extra minutes<br/>before it runs out"]
    B & B2 --> C{"Bought?"}
    C -->|"Yes"| R["✅ A record of what was<br/>bought and what it cost"]
    C -->|"No"| V["It shows"] --> T{"Retried?"}
    T -->|"Yes"| C
    T -->|"No"| X["A person looks at it"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class V stop
    class C,T ask
```

The whole plan: [Provisioning service](../in-depth/provisioning-service.md).

---

## Web rebuild at a glance

**A clear public website and a useful private dashboard, page by page. A draft for review: nothing in it is started.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The order

```mermaid
flowchart TB
    A["Check every page:<br/>keep, improve or remake"] --> B["Decide, then design the home<br/>and the dashboard"]
    B --> C["Colours, layouts, routes,<br/>navigation"]
    C --> D["Public pages"]
    D --> E["Sign-in, sign-up,<br/>recovery"]
    E --> F["Dashboard: overview, usage,<br/>downloads, account"]
    F --> G["Staff mode and monitoring"]
    G --> H["Check everything, then release"]
```

### Who it is for

```mermaid
mindmap
  root((The web))
    Visitors
      Understand the product
      See what is really available
    Customers
      Reach their next task
      Without the marketing pages
    Staff
      Their own mode
      Monitoring
```

The whole plan, page by page: [Web rebuild](../in-depth/web-rebuild/README.md).
