# Phases and gates

**Seven phases. Each ends at a gate: what must be shown before the next one starts.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The phases and their gates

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

## What each phase delivers

| Phase | Delivers | Weeks | Gate |
| --- | --- | --- | --- |
| 0 Start and decisions | Answers to the open decisions; questions to the lawyer | W01-W02 | Every decision answered |
| 1 Finish the server | The 10 partly built steps, personal chats, the repository moves, billing and monitoring | W01-W16 | All 54 people-plan steps built and tested |
| 2 Outside setup and legal | Telnyx account and carrier registration; terms, privacy, DPA | W01-W12 | Registration accepted; the lawyer signs off |
| 3 Screens and web rebuild | CRM screens on the real server; the rebuilt website and dashboard; desktop signing | W03-W18 | Every screen uses the real server |
| 4 Testing and pilot | Security review, checks by hand, three weeks with a first agency | W15-W22 | Every check passes; the pilot raised nothing blocking |
| 5 Launch | Go / no-go, release, monitoring watched | W23-W24 | Go / no-go says go |
| 6 After launch | AI connections phases 2 to 4, Twilio, group texts, provisioning | W25-W36 | Each plan's own "done when" |

## Tasks in each phase

<!-- phase counts: written by tools/docs-tasks.py -->
Each task's **Phase** column says which phase it belongs to: its scope.

| Phase | Tasks not built | Built, to review |
| --- | --- | --- |
| [0 Start and decisions](../../tasks/by-phase.md#0-start-and-decisions) | 25 | 7 |
| [1 Finish the server](../../tasks/by-phase.md#1-finish-the-server) | 26 | 76 |
| [2 Outside setup and legal](../../tasks/by-phase.md#2-outside-setup-and-legal) | 35 | 0 |
| [3 Screens and web rebuild](../../tasks/by-phase.md#3-screens-and-web-rebuild) | 49 | 14 |
| [4 Testing and pilot](../../tasks/by-phase.md#4-testing-and-pilot) | 19 | 0 |
| [5 Launch](../../tasks/by-phase.md#5-launch) | 6 | 0 |
| [6 After launch](../../tasks/by-phase.md#6-after-launch) | 16 | 4 |
<!-- /phase counts -->

Phases overlap: the server, outside setup and legal all start in week 1, because the lawyer and the carriers take weeks.

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.
