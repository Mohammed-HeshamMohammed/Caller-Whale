# Caller Whale: the project plan, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [project-plan.pdf](../../../pdf-library/plans/project-management/project-plan.pdf).

## Contents

- [The project at a glance](#the-project-at-a-glance)
- [Project charter](#project-charter)
- [Phases and gates](#phases-and-gates)
- [Time plan](#time-plan)
- [Milestones](#milestones)
- [Work breakdown](#work-breakdown)
- [Critical path](#critical-path)
- [Roles](#roles)
- [Risks](#risks)
- [Resources and costs](#resources-and-costs)
- [Quality](#quality)
- [Communication](#communication)
- [Changes](#changes)
- [Status report](#status-report)
- [Decisions](#decisions)
- [Launch readiness](#launch-readiness)

---

## The project at a glance

**Caller Whale as one project: the phases, the time plan, the milestones, who does what and the risks.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Where the work stands

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488', 'pie3': '#16A34A'}}}%%
pie showData
    title 279 tasks, 1 done
    "Not built" : 175
    "Built, to review" : 103
    "Done" : 1
```

1 task is done. A built task is in the code and tested, but still needs work and review before it is done. The counts come from the task lists, checked against the code.

### The phases

```mermaid
flowchart LR
    P0["0 Start and<br/>decisions"] --> P1["1 Finish<br/>the server"]
    P0 --> P2["2 Outside setup<br/>and legal"]
    P0 --> P3["3 Screens and<br/>web rebuild"]
    P1 --> P4
    P2 --> P4["4 Testing<br/>and pilot"]
    P3 --> P4
    P4 --> P5["5 Launch"]
    P5 --> P6["6 After<br/>launch"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P0,P1,P2 wait
```

Amber: under way. Blue: not started.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title The phases, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section Phases
    Start and decisions :active, p0, 2024-01-01, 14d
    Outside setup and legal :active, p1, 2024-01-01, 84d
    Finish the server :active, p2, 2024-01-01, 84d
    Screens and web rebuild :p3, 2024-01-15, 112d
    Testing and pilot :p4, 2024-04-08, 56d
    Launch :p5, 2024-06-03, 14d
    After launch :p6, 2024-06-17, 84d
```

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

### The pages

| Page | What it answers |
| --- | --- |
| [Project charter](charter.md) | Why, what is in and out, what success is |
| [Phases and gates](phases.md) | The phases and what each must show before the next |
| [Time plan](time-plan.md) | The Gantt chart, week by week |
| [Milestones](milestones.md) | The points that show progress |
| [Work breakdown](work-breakdown.md) | Every piece of work, in a tree |
| [Critical path](critical-path.md) | What has to come first, and what sets the launch week |
| [Roles](roles.md) | Who does what: the RACI chart |
| [Risks](risks.md) | What could go wrong and what is done about it |
| [Resources and costs](resources-and-costs.md) | People, services and what costs money |
| [Quality](quality.md) | What done means and how it is checked |
| [Communication](communication.md) | Who hears what, how often, where |
| [Changes](change-control.md) | How a change to the plan is made |
| [Status report](status.md) | Each workstream: green, amber or red |
| [Decisions](decisions.md) | Decisions still open |
| [Launch readiness](launch-readiness.md) | What must be true to launch |

---

## Project charter

**Why the project exists, what it delivers and how success is judged.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The goal

```mermaid
flowchart LR
    NOW["Today: lists, calls, texts<br/>and follow-ups in many tools"] --> CW(("Caller Whale"))
    CW --> GOAL["One place for calling teams,<br/>so a team gets the most done"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CW hub
    class GOAL good
```

### What is in and what is out

```mermaid
mindmap
  root((Scope))
    In
      The CRM: leads, lists, clients, deals
      Calls and texts through Telnyx
      Team chat and email
      The desktop app and skip tracing
      The website and the dashboard
      AI help and the AI connector
      Billing and monitoring
    Out of the first launch
      Group texts
      A second phone company
      Buying numbers by itself
      Phone apps
```

### Objectives

| # | Objective | Measured by |
| --- | --- | --- |
| 1 | A team can call and text its leads from one screen | A real call and text from the CRM (milestone M6) |
| 2 | Every server feature in the people plan is built and tested | All 54 steps built (M4) |
| 3 | The legal text is approved before anyone outside uses it | The lawyer's sign-off (M5) |
| 4 | A first agency uses it for real work | Three weeks of pilot with no blocking problem (M9) |
| 5 | It launches | Go / no-go says go (M10) |

### Success criteria

```mermaid
flowchart TB
    S1["Every check by hand passes"] --> OK(("Launch"))
    S2["No open high-severity<br/>security issue"] --> OK
    S3["Calls and texts follow the law<br/>by state: quiet hours, opt-out"] --> OK
    S4["Backups restore;<br/>monitoring alerts"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
```

### Who runs it

| Part | Who |
| --- | --- |
| Answers for the project, approves production, says go or no-go | Mohammed, founder and CEO |
| Co-leads it and directs the engineers | Ahmed |
| Runs engineering day to day, merges, the servers | Magdy, co-founder and COO |
| The team | Eight people: Mohammed, Ahmed, Magdy, Reem, Rana, JooJoo, Geeha and Joe. What each owns is on the [roles](roles.md) page |

### Constraints and assumptions

| Kind | What |
| --- | --- |
| Constraint | A small team: work ships in small steps, each behind its own switch |
| Constraint | One VPS with Coolify; each service in its own container |
| Constraint | Billing and monitoring wait until the repository moves (steps 48 to 54) are done |
| Constraint | Nobody outside uses it before the lawyer approves the text |
| Assumption | Telnyx accepts the carrier registration |
| Assumption | The desktop app's window allows the microphone for calls |

The plans behind this charter, as text, are in the PDFs *Caller Whale: plans at a glance* (plans-at-a-glance.pdf) and *Caller Whale: plans in depth* (plans-in-depth.pdf).

---

## Phases and gates

**Seven phases. Each ends at a gate: what must be shown before the next one starts.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The phases and their gates

```mermaid
flowchart TB
    P0["0 Start and decisions"] --> G0{{"Gate: every<br/>decision answered"}}
    G0 -->|"not yet"| P0
    G0 -->|"passed"| P1["1 Finish the server"]
    G0 -->|"passed"| P2["2 Outside setup and legal"]
    P1 --> G1{{"Gate: 54 steps<br/>built and tested"}}
    P2 --> G2{{"Gate: registration accepted,<br/>legal text approved"}}
    G0 -->|"passed"| P3["3 Screens and web rebuild"]
    G1 -->|"passed"| P4
    G1 -->|"not yet"| P1
    P3 --> G3{{"Gate: every screen<br/>on the real server"}}
    G2 -->|"not yet"| P2
    G2 -->|"passed"| P4["4 Testing and pilot"]
    G3 -->|"passed"| P4
    G3 -->|"not yet"| P3
    P4 --> G4{{"Gate: checks pass,<br/>pilot done"}}
    G4 -->|"not yet"| P4
    G4 -->|"passed"| P5["5 Launch"]
    P5 --> G5{{"Gate: go / no-go"}}
    G5 -->|"no go"| P4
    G5 -->|"go"| P6["6 After launch"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P0,P1,P2 wait
    class G0,G1,G2,G3,G4,G5 ask
```

Amber: under way. Blue: not started. Purple: a gate.

### What each phase delivers

| Phase | Delivers | Weeks | Gate |
| --- | --- | --- | --- |
| 0 Start and decisions | Answers to the open decisions; questions to the lawyer | W01-W02 | Every decision answered |
| 1 Finish the server | The 10 partly built steps, personal chats, the repository moves, billing and monitoring | W01-W16 | All 54 people-plan steps built and tested |
| 2 Outside setup and legal | Telnyx account and carrier registration; terms, privacy, DPA | W01-W12 | Registration accepted; the lawyer signs off |
| 3 Screens and web rebuild | CRM screens on the real server; the rebuilt website and dashboard; desktop signing | W03-W18 | Every screen uses the real server |
| 4 Testing and pilot | Security review, checks by hand, three weeks with a first agency | W15-W22 | Every check passes; the pilot raised nothing blocking |
| 5 Launch | Go / no-go, release, monitoring watched | W23-W24 | Go / no-go says go |
| 6 After launch | AI connections phases 2 to 4, Twilio, group texts, provisioning | W25-W36 | Each plan's own "done when" |

### Tasks in each phase

<!-- phase counts: written by tools/docs-tasks.py -->
Each task's **Phase** column says which phase it belongs to: its scope.

| Phase | Tasks not built | Built, to review |
| --- | --- | --- |
| [0 Start and decisions](../../tasks/by-phase.md#0-start-and-decisions) | 25 | 7 |
| [1 Finish the server](../../tasks/by-phase.md#1-finish-the-server) | 26 | 77 |
| [2 Outside setup and legal](../../tasks/by-phase.md#2-outside-setup-and-legal) | 35 | 0 |
| [3 Screens and web rebuild](../../tasks/by-phase.md#3-screens-and-web-rebuild) | 49 | 14 |
| [4 Testing and pilot](../../tasks/by-phase.md#4-testing-and-pilot) | 18 | 1 |
| [5 Launch](../../tasks/by-phase.md#5-launch) | 6 | 0 |
| [6 After launch](../../tasks/by-phase.md#6-after-launch) | 16 | 4 |
<!-- /phase counts -->

Phases overlap: the server, outside setup and legal all start in week 1, because the lawyer and the carriers take weeks.

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

---

## Time plan

**The Gantt chart: every piece of work, week by week, to launch and after.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title Getting to launch, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section Start
    Open decisions answered :active, crit, dec, 2024-01-01, 14d
    section Legal
    Questions to the lawyer :active, crit, lq, 2024-01-01, 14d
    Lawyer reviews terms, privacy, DPA :crit, lr, 2024-01-15, 56d
    Final legal text in the apps :crit, lf, 2024-03-11, 14d
    section Phone company
    Telnyx account, registration sent :ca, 2024-01-01, 14d
    Carriers review the registration :cr, 2024-01-15, 28d
    Real calls and texts tested :ct, 2024-02-12, 21d
    section Server
    Finish the 10 partly built steps :active, sp, 2024-01-01, 42d
    Personal chats and notifications (6-9, 14) :crit, sc, 2024-03-25, 28d
    Repository moves (steps 48-54) :rp, 2024-01-15, 42d
    Billing and monitoring switched on :bm, 2024-02-26, 28d
    section Screens
    CRM screens on the server :cs, 2024-01-15, 98d
    Chat screens in the CRM :crit, cc, 2024-04-22, 14d
    Desktop app signing, licence check, glib :dk, 2024-03-04, 35d
    section Web rebuild
    Audit and design :w0, 2024-01-15, 35d
    Foundation and public pages :w1, 2024-02-19, 35d
    Sign-in, dashboard, staff mode :w2, 2024-03-25, 42d
    section Checks
    Security review :sr, 2024-04-22, 14d
    Checks by hand, every step :crit, qa, 2024-04-08, 35d
    Pilot with a first agency :crit, pi, 2024-05-13, 21d
    section Launch
    Go / no-go :crit, gn, 2024-06-03, 7d
    Launch :crit, ln, 2024-06-10, 7d
```

Amber: under way. Red: on the critical path, so a week late here is a week late at launch. Blue: not started.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title After launch, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section AI connections
    Phase 2, CRM data for the connector :a2, 2024-06-17, 56d
    Phase 3, other tools (ClickUp first) :a3, 2024-07-15, 56d
    Phase 4, limits, audit, kill switch :a4, 2024-08-12, 28d
    section Phone company
    Twilio as the second phone company :tw, 2024-06-17, 28d
    Group texts, if customers ask :gt, 2024-07-29, 28d
    section Provisioning
    Numbers and minutes bought by itself :pv, 2024-07-01, 42d
```

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

### The time plan as a table

| Work | Weeks | Length |
| --- | --- | --- |
| Open decisions answered | W01-W02 | 2 weeks |
| Questions to the lawyer | W01-W02 | 2 weeks |
| Lawyer reviews terms, privacy, DPA | W03-W10 | 8 weeks |
| Final legal text in the apps | W11-W12 | 2 weeks |
| Telnyx account, registration sent | W01-W02 | 2 weeks |
| Carriers review the registration | W03-W06 | 4 weeks |
| Real calls and texts tested | W07-W09 | 3 weeks |
| Finish the 10 partly built steps | W01-W06 | 6 weeks |
| Personal chats and notifications (6-9, 14) | W13-W16 | 4 weeks |
| Repository moves (steps 48-54) | W03-W08 | 6 weeks |
| Billing and monitoring switched on | W09-W12 | 4 weeks |
| CRM screens on the server | W03-W16 | 14 weeks |
| Chat screens in the CRM | W17-W18 | 2 weeks |
| Desktop app signing, licence check, glib | W10-W14 | 5 weeks |
| Audit and design | W03-W07 | 5 weeks |
| Foundation and public pages | W08-W12 | 5 weeks |
| Sign-in, dashboard, staff mode | W13-W18 | 6 weeks |
| Security review | W17-W18 | 2 weeks |
| Checks by hand, every step | W15-W19 | 5 weeks |
| Pilot with a first agency | W20-W22 | 3 weeks |
| Go / no-go | W23-W23 | 1 week |
| Launch | W24-W24 | 1 week |
| Phase 2, CRM data for the connector | W25-W32 | 8 weeks |
| Phase 3, other tools (ClickUp first) | W29-W36 | 8 weeks |
| Phase 4, limits, audit, kill switch | W33-W36 | 4 weeks |
| Twilio as the second phone company | W25-W28 | 4 weeks |
| Group texts, if customers ask | W31-W34 | 4 weeks |
| Numbers and minutes bought by itself | W27-W32 | 6 weeks |

---

## Milestones

**Ten points that show the project moving. None is reached yet.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title Milestones
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section Milestones
    M1 Decisions made :milestone, m1, 2024-01-15, 0d
    M2 Registration sent :milestone, m2, 2024-01-15, 0d
    M3 Repository moved :milestone, m3, 2024-02-26, 0d
    M4 Server features built :milestone, m4, 2024-04-22, 0d
    M5 Legal text approved :milestone, m5, 2024-03-25, 0d
    M6 Real phones work :milestone, m6, 2024-03-04, 0d
    M7 Screens complete :milestone, m7, 2024-05-06, 0d
    M8 Checks passed :milestone, m8, 2024-05-13, 0d
    M9 Pilot done :milestone, m9, 2024-06-03, 0d
    M10 Launch :milestone, m10, 2024-06-17, 0d
```

| # | Milestone | By the end of | Reached when | Owner | Status |
| --- | --- | --- | --- | --- | --- |
| M1 | Decisions made | W02 | Every open decision has an answer | Mohammed | Not reached |
| M2 | Registration sent | W02 | Carrier registration submitted | Mohammed | Not reached |
| M3 | Repository moved | W08 | Steps 48 to 54 merged | Magdy | Nearly: steps 49 to 54 merged, step 48 partly ([INF-21](../../tasks/engineering/in-depth/infrastructure.md)) |
| M4 | Server features built | W16 | Every people-plan step built and tested | Mohammed | Not reached |
| M5 | Legal text approved | W12 | The lawyer signs off terms, privacy and DPA | Mohammed | Not reached |
| M6 | Real phones work | W09 | A real call and text from the CRM | Mohammed | Not reached |
| M7 | Screens complete | W18 | Every CRM and web screen on the real server | Reem | Not reached |
| M8 | Checks passed | W19 | Every check by hand passes | Reem | Not reached |
| M9 | Pilot done | W22 | A first agency used it for three weeks | Mohammed | Not reached |
| M10 | Launch | W24 | Go / no-go says go; released | Mohammed | Not reached |

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

---

## Work breakdown

**The whole project as a tree: workstreams, then the pieces of work in each.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Building it

```mermaid
mindmap
  root((Building it))
    Server
      People, teams, chats, clients
      Messaging, texting, calling
      Repository moves 48 to 54
      Billing and monitoring
    Screens
      CRM screens on the server
      Desktop app
      Website rebuild
    Outside setup
      Telnyx account
      Carrier registration
      DNS and hosting
      Code signing
```

### Around it

```mermaid
mindmap
  root((Around it))
    Legal
      Terms of service
      Privacy policy
      Data processing agreement
      Calling and texting law
    Business
      The company and its accounts
      Prices and plans
      A first agency for the pilot
    Checks
      Security review
      Checks by hand
      The pilot
    After launch
      AI connections 2 to 4
      Twilio and group texts
      Provisioning
```

### Work packages and their task lists

<!-- work packages: written by tools/docs-tasks.py -->
| Work package | Owner | Task list | Not built | Built, to review |
| --- | --- | --- | --- | --- |
| CRM server | Mohammed | [CRM backend](../../tasks/engineering/in-depth/crm-backend.md) | 2 | 46 |
| Calls and texts | Mohammed | [Calls and texts](../../tasks/engineering/in-depth/calls-and-texts.md) | 29 | 16 |
| Tech research | Rana | [Tech research](../../tasks/engineering/in-depth/tech-research.md) | 2 | 0 |
| Screens and website | Reem | [Web screens](../../tasks/engineering/in-depth/web-frontend.md) | 27 | 10 |
| Lists and skip tracing | Reem | [Data and imports](../../tasks/engineering/in-depth/data.md) | 9 | 4 |
| AI | Ahmed | [AI and connections](../../tasks/engineering/in-depth/ai-and-connections.md) | 12 | 7 |
| Security | Joe | [Security](../../tasks/engineering/in-depth/security.md) | 13 | 3 |
| Hosting and releases | Magdy | [Infrastructure](../../tasks/engineering/in-depth/infrastructure.md) | 18 | 9 |
| Desktop app | Reem (screens), Geeha (mobile) | [Mobile and desktop](../../tasks/engineering/in-depth/mobile-and-desktop.md) | 7 | 1 |
| Checks | Reem | [Testing](../../tasks/engineering/in-depth/testing.md) | 7 | 0 |
| Specs | Ahmed | [Product specs](../../tasks/product/in-depth/product-specs.md) | 6 | 0 |
| Legal | Mohammed, with the lawyer | [Legal and compliance](../../tasks/company/in-depth/legal.md) | 24 | 0 |
| Business | Mohammed, JooJoo | [Company and business](../../tasks/company/in-depth/business.md) | 16 | 0 |
| Docs | Mohammed | [Docs](../../tasks/product/in-depth/docs.md) | 3 | 7 |
<!-- /work packages -->

Every task, with its ID, in the [task lists](../../tasks/README.md), and every task under its phase in [tasks by phase](../../tasks/by-phase.md).

---

## Critical path

**What has to come first. The red chain sets the launch week: if any red piece slips, launch slips.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    D["Decisions<br/>W01-W02"] --> LR["Lawyer review<br/>W03-W10"]
    LQ["Questions to the lawyer<br/>W01-W02"] --> LR
    LR --> LF["Final legal text<br/>W11-W12"]
    LF --> SC["Personal chats on the server<br/>W13-W16"]
    SC --> CC["Chat screens in the CRM<br/>W17-W18"]
    CS["CRM screens<br/>W03-W16"] --> QA["Checks by hand<br/>W15-W19"]
    CC --> QA
    QA --> PI["Pilot<br/>W20-W22"]
    CA["Telnyx registration<br/>W01-W06"] --> CT["Real calls and texts<br/>W07-W09"]
    CT --> PI
    RP["Repository moves<br/>W03-W08"] --> BM["Billing and monitoring<br/>W09-W12"]
    BM --> PI
    PI --> GN{{"Go / no-go<br/>W23"}}
    GN -->|"no go: fix it"| QA
    GN -->|"go"| LN(("Launch<br/>W24"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D,LQ,LR,LF,SC,CC,QA,PI,GN stop
    class LN good
```

Red: the critical path. Blue: has slack, so a few weeks can slip without moving launch.

### Slack on the other chains

| Chain | Ends | Needed by | Slack |
| --- | --- | --- | --- |
| Telnyx registration, then real calls and texts | W09 | The pilot, W20 | 10 weeks |
| Repository moves, then billing and monitoring | W12 | The pilot, W20 | 7 weeks |
| CRM screens | W16 | Checks by hand, W15 to W19 | About 3 weeks |
| Web rebuild | W18 | The pilot, W20 | 1 week |

Carrier registration has the most slack on paper but the least certainty: it can take days or weeks, so it starts in week 1.

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

---

## Roles

**Who is on the team, what each person owns, and who does what. R does the work, A answers for it, C is asked first, I is told.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The team

| Person | Role | Owns |
| --- | --- | --- |
| Mohammed | Founder · CEO | All Go code, architecture, production approval; the company, EIN and bank; legal and compliance, with the lawyer; carriers, the Telnyx account, 10DLC, numbers and SIP setup |
| Ahmed | Co-lead with Mohammed · strongest in AI, agentic, CNN | Directs the engineers and builds with them; the customer demo; the dialer security review; checks Reem's pull requests; AI and agentic work, AI prompts; specs and the API contract |
| Magdy | Co-founder · COO | Leads engineering day to day; merges pull requests; the servers |
| Reem | Lead developer · eager to learn | The CRM and website front ends; learning Go; data quality, pre-merge checks, second reviewer on Go pull requests, browser tests |
| Rana | Tech researcher | Research on the tech only: carriers, Telnyx, numbers and SIP, and the tools the product is built on. Nothing else: no legal, business or other work |
| JooJoo | CRO | Sales, demos, first-line support |
| Geeha | Mobile | The mobile app |
| Joe | Security | Security: reviews, hardening and the security task list |

### Who owns what

```mermaid
mindmap
  root((The team))
    Mohammed, CEO
      All Go code
      Architecture
      Production approval
      Company, EIN, bank
      Legal and compliance
      Carriers, Telnyx, 10DLC, SIP
    Ahmed, co-lead
      Directs the engineers
      Customer demo
      Dialer security review
      AI, agentic, prompts
      Specs and API contract
    Magdy, COO
      Engineering day to day
      Merges pull requests
      Servers
    Reem, lead developer
      CRM and website screens
      Data quality
      Pre-merge checks, browser tests
    Rana, tech researcher
      Research on the tech only
    JooJoo, CRO
      Sales and demos
      First-line support
    Geeha
      Mobile app
    Joe
      Security
```

### How a change reaches the customers

```mermaid
flowchart LR
    B["Built<br/>(Reem, Geeha, Mohammed)"] --> C{{"Pre-merge checks<br/>Reem"}}
    C -->|"fail"| B
    C -->|"pass"| R{{"Review<br/>Ahmed checks Reem's work;<br/>Reem second on Go"}}
    R -->|"changes asked"| B
    R -->|"approved"| M["Merged<br/>Magdy"]
    M --> P{{"Production approval<br/>Mohammed"}}
    P -->|"rejected"| B
    P -->|"approved"| S(("Live on the servers<br/>Magdy"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    class C,R,P ask
    class S good
```

Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.

### The RACI chart

| Work | Mohammed | Ahmed | Magdy | Reem | Rana | JooJoo | Geeha | Joe | Lawyer |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Open decisions | **A, R** | C | C | | | | | | |
| Server features (Go) and architecture | **A, R** | C | I | C | | | | | |
| CRM screens and the website | I | **A** | C | **R** | | | | | |
| Mobile app | I | C | **A** | | | | **R** | | |
| AI, agentic work and prompts | C | **A, R** | | | | | | | |
| Specs and the API contract | C | **A, R** | | C | | | | | |
| Carriers, Telnyx, 10DLC, numbers, SIP | **A, R** | | | | | | | | C |
| Terms, privacy, compliance | **A** | | | | | | | | **R** |
| Tech research | | | | | **A, R** | | | | |
| Security review | I | C | | | | | | **A, R** | |
| Dialer security review | I | **A, R** | | | | | | R | |
| Data quality | C | | | **A, R** | | | | | |
| Pre-merge checks and browser tests | | C | C | **A, R** | | | | | |
| Merging pull requests | | C | **A, R** | R | | | | | |
| Servers | C | | **A, R** | | | | | | |
| Customer demo | I | **A, R** | | | | R | | | |
| Sales and first-line support | I | C | | | | **A, R** | | | |
| Company, EIN and bank | **A, R** | | | | | | | | |
| Pilot | **A** | R | R | R | | R | | | |
| Go / no-go | **A, R** | C | C | C | | C | | C | C |
| Release and publish | **A** (production approval) | | **R** | | | | | | |

One person answers (A) for each row. **Rana does only research, and only on the tech**: carriers, Telnyx, numbers and SIP, and the tools the product is built on. She does no legal, business or other work that is not tech, and she works on her own: she is not paired with anyone, and she is on no other row. The topics are on [tech research topics](../../research/tech-research-topics.md).

---

## Risks

**What could go wrong, how likely it is, how bad it would be and what is done about it.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'themeVariables': {'quadrant1Fill': '#FEE2E2', 'quadrant2Fill': '#FEF3C7', 'quadrant3Fill': '#DCFCE7', 'quadrant4Fill': '#FEF3C7', 'quadrant1TextFill': '#7F1D1D', 'quadrant2TextFill': '#78350F', 'quadrant3TextFill': '#14532D', 'quadrant4TextFill': '#78350F', 'quadrantPointFill': '#1E3A8A', 'quadrantPointTextFill': '#0C1A3A', 'quadrantXAxisTextFill': '#0C1A3A', 'quadrantYAxisTextFill': '#0C1A3A'}, 'quadrantChart': {'chartWidth': 640, 'chartHeight': 560, 'pointLabelFontSize': 18, 'quadrantLabelFontSize': 20, 'xAxisLabelFontSize': 18, 'yAxisLabelFontSize': 18, 'pointRadius': 8}}}%%
quadrantChart
    x-axis Less likely --> More likely
    y-axis Less harm --> More harm
    quadrant-1 Act now
    quadrant-2 Plan for it
    quadrant-3 Watch
    quadrant-4 Reduce it
    R1: [0.8, 0.88]
    R2: [0.55, 0.92]
    R3: [0.88, 0.7]
    R4: [0.3, 0.75]
    R5: [0.65, 0.62]
    R6: [0.42, 0.5]
    R7: [0.55, 0.35]
    R8: [0.15, 0.88]
    R9: [0.75, 0.45]
    R10: [0.6, 0.15]
```

Top right: likely and harmful, acted on now.

### The risk register

| # | Risk | Likely | Harm | What is done | Owner | Status |
| --- | --- | --- | --- | --- | --- | --- |
| R1 | Carrier registration slow or refused | High | High | Start it in week 1; Twilio as the backup | Mohammed | Open |
| R2 | The lawyer's text comes late | Medium | High | Send the questions early; build what does not depend on it first | Mohammed | Open |
| R3 | A small team: one person away stops work | High | High | Small steps behind switches; every task written down | Magdy | Open |
| R4 | The desktop window blocks the microphone | Medium | High | Test a call from the desktop app in week 1 | Reem | Open |
| R5 | Calls marked as spam | Medium | High | Registered numbers; number standing watched | Mohammed | Open |
| R6 | Calling or texting law changes | Medium | Medium | Rules by state kept in code; the lawyer reviews | Mohammed, with the lawyer | Open |
| R7 | Telnyx prices or limits differ from its web pages | Medium | Medium | Budgets cap spend; check on our own account | Mohammed | Open |
| R8 | A security problem found late | Low | High | Security review before the pilot | Joe | Open |
| R9 | Screens take longer than planned | Medium | Medium | Screens ship one by one; the web rebuild can follow launch | Reem | Open |
| R10 | Google verification takes weeks | Medium | Low | Only needed after launch, for AI phase 3 | Ahmed | Open |

---

## Resources and costs

**The people, the services the project runs on and what costs money. Prices that are not known are marked so.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### What it runs on

```mermaid
flowchart LR
    GH["GitHub: code,<br/>checks, releases"] --> CO["Coolify on one VPS:<br/>a container per service"]
    CF["Cloudflare: DNS<br/>and bot protection"] --> CO
    CO --> TX["Telnyx: calls<br/>and texts"]
    CO --> GR["Grafana:<br/>monitoring"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CO hub
```

### Costs

| Item | When | Cost |
| --- | --- | --- |
| The VPS and Coolify | Now | The current server; new services fit on it |
| Telnyx numbers, minutes and texts | From the first real call | Per use; checked on our own account before the pilot |
| Carrier registration fees | Week 1 | To be confirmed on the Telnyx account |
| The do-not-call registry | Before calling | Set by the FTC each year; to be confirmed |
| The lawyer | Weeks 1 to 12 | To be agreed with the lawyer |
| Code signing for the desktop app | Weeks 10 to 14 | To be priced |
| AI use | From the pilot | Per use; budgets cap it per agency |

Each agency's own calls, texts and AI are paid by that agency's plan; budgets stop spend at its limit.

### People

| Who | Needed for |
| --- | --- |
| Mohammed | Decisions, the Go services, architecture, production approval, the company and bank, go / no-go |
| Ahmed | Directing the engineers, AI and agentic work, the dialer security review, the customer demo |
| Magdy | Engineering day to day, merging, the servers |
| Reem | The CRM screens, the website, data quality, pre-merge checks, browser tests |
| Rana | Research on the tech only: carriers, Telnyx, numbers and SIP, and the tools the product is built on |
| JooJoo | Sales, demos, first-line support |
| Geeha | The mobile app |
| Joe | Security |
| Lawyer | Terms, privacy, DPA, calling and texting law |
| Pilot agency | Three weeks of real use |

Each person's role is on the [roles](roles.md) page.

---

## Quality

**What "done" means for each piece of work, and the checks that prove it.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### When a piece of work is done

```mermaid
flowchart LR
    B["Built"] --> T{{"Its tests pass?"}}
    T -->|"No"| B
    T -->|"Yes"| CI{{"CI summary passes on<br/>the pull request?"}}
    CI -->|"No"| B
    CI -->|"Yes"| RV{{"Review: Ahmed checks<br/>Reem's work; Reem second on Go"}}
    RV -->|"changes asked"| B
    RV -->|"approved"| OW{{"Mohammed approves it<br/>for production?"}}
    OW -->|"No"| B
    OW -->|"Yes"| SW["On the servers,<br/>behind its own switch"]
    SW --> HC{{"Checked by hand?"}}
    HC -->|"Fails"| B
    HC -->|"Passes"| ON(("On for<br/>everyone"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class ON good
```

### The checks

| Check | What it proves | When |
| --- | --- | --- |
| Go tests against PostgreSQL | The server does what the step says | Every pull request |
| The pretend phone company | Calls and texts work without a real carrier | Every pull request |
| CI summary | Every check passed; nothing merges without it | Every pull request |
| Checks by hand | A person can do each step in the web app | Before the next step starts |
| Real phone tests | Real calls and texts through Telnyx | After carrier registration |
| Security review | No high-severity problem is open | Weeks 17 to 18 |
| Accessibility | WCAG 2.2 AA: keyboard, focus, both themes, 200% zoom | Web rebuild |
| Speed | Public pages: LCP 2.5 s or less, INP 200 ms or less, CLS 0.1 or less | Web rebuild |
| Backups | A backup restores | Before the pilot |
| The pilot | Real work for three weeks | Weeks 20 to 22 |

---

## Communication

**Who hears what, how often and where.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    W["Work is built"] --> PR["A pull request<br/>with what changed"]
    PR --> CI{{"CI summary and<br/>review pass?"}}
    CI -->|"No: told on the<br/>pull request"| W
    CI -->|"Yes"| M["Merged<br/>to main"]
    M --> T["Task list and<br/>status report updated"]
    T --> O(("Mohammed"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class O hub
```

| What | Who | How often | Where |
| --- | --- | --- | --- |
| A pull request per change | The team | Every change | GitHub |
| Checks passed or failed | The team | Every pull request | CI summary on GitHub |
| Status report | Magdy, to Mohammed | Every week | The status report page |
| Tasks taken, built, in review, done | The team | When a task moves | The task lists |
| Decisions | Mohammed, asking the team | When made | The decision list (D-numbers) in the people plan |
| Questions to the lawyer | Mohammed and the lawyer | In batches | Email |
| Outages | Everyone using it | When they happen | The public status page and the outage banner |
| What's new | Customers | Each release | What's new in the dashboard |

---

## Changes

**How a change to the plan is asked for, decided and recorded.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    R["A change is asked for"] --> I["Its effect written down:<br/>weeks, cost, risk"]
    I --> D{{"Mohammed decides"}}
    D -->|"yes"| DN["A D-number in<br/>the decision list"]
    D -->|"no"| X["Recorded as<br/>not taken"]
    DN --> P["The plan, time plan<br/>and tasks updated"]
    P --> PR["Pull request,<br/>CI summary, merge"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D ask
    class DN,P,PR good
    class X stop
```

| Kind of change | Who decides |
| --- | --- |
| A task's wording or order inside a workstream | Magdy, told in the pull request |
| A milestone moves | Mohammed |
| Something comes into or leaves the scope | Mohammed |
| Anything on the critical path | Mohammed |
| Anything about the law | Mohammed, after the lawyer |

---

## Status report

**Each workstream: how much is built and whether it is on track. No task is done: what is built still needs work and review.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Share of tasks built, waiting for review, %"
    x-axis ["CRM", "Calls", "Screens", "Lists", "AI", "Security", "Hosting", "Desktop", "Checks", "Legal", "Business"]
    y-axis "Built, %" 0 --> 100
    bar [94, 36, 27, 31, 37, 19, 33, 12, 0, 0, 0]
```

```mermaid
%%{init: {'themeVariables': {'pie1': '#D97706', 'pie2': '#DC2626'}}}%%
pie showData
    title 11 workstreams
    "Amber: under way, with a problem" : 7
    "Red: blocked or not started" : 4
```

| Workstream | Built, to review | Of | Status | Why |
| --- | --- | --- | --- | --- |
| CRM server | 46 | 49 | Amber | Personal chats wait for the lawyer; what is built needs review |
| Calls and texts | 16 | 45 | Amber | Built against the pretend phone company, calling screens included; registration not started |
| Screens and website | 10 | 37 | Red | Calling, manager and staff screens built and not reviewed; many CRM screens still to come |
| Lists and skip tracing | 4 | 13 | Amber | Skip tracing not in budgets |
| AI | 7 | 19 | Amber | The connector is built but needs work and review; the rest is after launch |
| Security | 3 | 16 | Amber | Review not started |
| Hosting and releases | 9 | 27 | Amber | Repository moves built and to review; backups, alerts and the billing restart left |
| Desktop app | 1 | 8 | Amber | Signing and licence check left |
| Checks | 0 | 7 | Red | Not started |
| Legal | 0 | 24 | Red | Questions not yet sent; blocks launch |
| Business | 0 | 16 | Red | Not started |

Green: on track. Amber: under way with a problem. Red: blocked or not started. The counts come from the task lists; built tasks still need work and review, so none is done.

### What needs attention

1. Send the lawyer the questions: the legal text is on the critical path.
2. Open the Telnyx account and send the carrier registration.
3. Answer the open decisions.
4. Review what is built: nothing has been reviewed, and [the list](../../reviews/to-review.md) is growing.

---

## Decisions

**Decisions still open. Each one, once made, gets a D-number in the decision list.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
mindmap
  root((Open decisions))
    AI connections
      Connector now or after crm-data
      Which assistant first
      The name mcp.callerwhale.com
      Which plans get connectors
      Who gives the MyVirtualTracker API
    Messaging
      Centrifugo or Twilio Conversations
      Who registers with the carriers
      Mixed threads in the first release
```

| # | Decision | Plan | Needed by | Status |
| --- | --- | --- | --- | --- |
| 1 | Grow the AI connector now, or wait for crm-data | AI connections | After launch | Open |
| 2 | Which assistant first: Claude, ChatGPT or Gemini | AI connections | After launch | Open |
| 3 | `mcp.callerwhale.com` as the name, with its DNS and Coolify entries | AI connections | After launch | Open; the gateway and the `mcp` service already use the name |
| 4 | Who at MyVirtualTracker can give the API documentation | AI connections | After launch | Open |
| 5 | Which plans get connectors | AI connections | After launch | Open |
| 6 | Team chat on Centrifugo, or Twilio Conversations | Messaging | W02 | Open |
| 7 | Who registers with the carriers: each customer's business under our account | Messaging | W01 | Open |
| 8 | Mixed threads in the first release, or later | Messaging | W02 | Open |
| — | Telnyx first, Twilio as backup | Messaging | — | Decided |
| — | How a caller calls, topic 1 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-01 (D392 to D403) |
| — | Dialing style, topic 2 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-02 (D404 to D414) |
| — | When someone answers, topic 3 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-02 (D415 to D425) |

The plans these come from: *Caller Whale: plans in depth* (plans-in-depth.pdf).

---

## Launch readiness

**What must be true before launch. Go / no-go checks every line; one "no" means no launch.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    L1["Terms, privacy,<br/>DPA approved"] --> G{{"Go / no-go"}}
    L2["Rules by state<br/>in code"] --> G
    P1["Every CRM screen<br/>on the real server"] --> G
    P2["Real calls and<br/>texts work"] --> G
    P3["Billing charges<br/>the right plan"] --> G
    R1["Monitoring alerts<br/>reach someone"] --> G
    R2["A backup<br/>restores"] --> G
    R3["Rollback<br/>is ready"] --> G
    V1["Everything built<br/>is reviewed"] --> G
    S1["No open high-severity<br/>security issue"] --> G
    PP["The pilot<br/>is done"] --> G
    SU["Help and feedback<br/>are live"] --> G
    G -->|"every line is yes"| LA(("Launch"))
    G -->|"one no"| NO["Not yet: fix it<br/>and check again"] --> G
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G ask
    class LA good
    class NO wait
```

None of these is true yet.

### The checklist

| Area | Must be true | Proven by | Status |
| --- | --- | --- | --- |
| Legal | The lawyer approved terms, privacy and the DPA | The lawyer's sign-off | Not yet |
| Reviews | Everything in [to review](../../reviews/to-review.md) has been reviewed | The reviews | Not yet |
| Legal | Quiet hours, opt-out and do-not-call enforced by state | Tests and checks by hand | Built on the server, with rules by area code still empty; not reviewed or checked by hand |
| Phones | Carrier registration accepted | The Telnyx account | Not yet |
| Phones | A real call and a real text from the CRM | Real phone tests | Not yet |
| Product | Every CRM screen uses the real server | Checks by hand | Not yet |
| Product | Billing charges the right plan | A test agency's bill | Not yet |
| Security | No high-severity issue open | The security review | Not yet |
| Running | Monitoring alerts reach someone | A test alert | Not yet |
| Running | A backup restores | A restore drill | Not yet |
| Running | Rollback to the last release works | A rollback drill | Not yet |
| Pilot | A first agency used it for three weeks | The pilot's notes | Not yet |
| Support | Help pages and the feedback button live | Checks by hand | Not yet |
