# People, teams, chats and clients at a glance

**The biggest plan: 54 steps, each shipped on its own.** 39 built but waiting for work and review, 10 partly built, 5 not started. None is done.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Where the steps stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#D97706', 'pie3': '#2563EB'}}}%%
pie showData
    title 54 steps, none done
    "Built, to review" : 39
    "Partly built" : 10
    "Not started" : 5
```

Built means built and tested on the server, but not done: every built step still needs work and review, and the screens and outside setup for many steps are still to come.

## People and invitations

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

## Teams and leads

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

## Chats and notifications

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

## Calls, budgets, do-not-call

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

## Clients, deals, email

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

## AI

```mermaid
mindmap
  root((AI))
    ✅ 24 AI limits: the assistant and call helpers reach only what the person can
    ✅ 45 Shared learning by agreement
```

## Running the platform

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

## Repository and releases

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

## The order of work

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
