# Critical path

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

## Slack on the other chains

| Chain | Ends | Needed by | Slack |
| --- | --- | --- | --- |
| Telnyx registration, then real calls and texts | W09 | The pilot, W20 | 10 weeks |
| Repository moves, then billing and monitoring | W12 | The pilot, W20 | 7 weeks |
| CRM screens | W16 | Checks by hand, W15 to W19 | About 3 weeks |
| Web rebuild | W18 | The pilot, W20 | 1 week |

Carrier registration has the most slack on paper but the least certainty: it can take days or weeks, so it starts in week 1.

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.
