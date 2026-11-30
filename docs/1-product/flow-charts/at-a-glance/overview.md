# All the flow charts at a glance

**25 flows, one picture each, and how they fit together.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Where the flows stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#D97706', 'pie3': '#0D9488', 'pie4': '#16A34A'}}}%%
pie showData
    title 25 flows
    "In progress, not finished" : 15
    "Built, tested with a pretend phone company, to review" : 6
    "Built, not switched on yet, to review" : 2
    "Built, to review" : 2
```

## How the flows fit together

A lead's life from top to bottom, with the flows around it. The colour says where each flow stands.

```mermaid
flowchart TB
    LIST["A list comes in"] --> CHECK["Checking the numbers"]
    CHECK --> POOL["The team's leads<br/>(the path of a lead)"]
    CHECK --> APPROVE["A client approves a list"]
    APPROVE --> POOL
    OUT["Leads from outside"] --> POOL
    POOL --> MAP["The leads map"]
    POOL --> TALK["A call, a text<br/>or an email"]
    TALK --> PASS["Passing a lead on"]
    PASS --> DEAL["A deal"]
    CHAT["Team chat"] -->|"beside the work"| PASS
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef sim fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class TALK sim
```

Around the calls, texts and emails:

```mermaid
flowchart TB
    READY["Getting ready<br/>to call and text"] -->|"opens"| CT["A call, a text"]
    BUDGET["Budgets"] -->|"limit"| CT
    BACK["A lead calls back"] -->|"becomes"| CT
    SIP["The phone in the app"] -->|"carries the voice"| CT
    AI["AI helping"] -->|"helps"| CT
    AI -->|"helps"| MAIL["An email"]
    CT --> STOP["❌ When a lead says stop"]
    CT --> PASS["Passing a lead on"]
    MAIL --> PASS
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef sim fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class READY,BACK,CT,STOP,SIP sim
    class BUDGET,MAIL off
    class AI built
```

And around everything:

```mermaid
flowchart TB
    INV["An invitation"] --> SIGN["Signing in"]
    SYS["How it fits together"] -.->|"every step goes<br/>through it"| SIGN
    SIGN --> SAFE["Keeping the leads safe"]
    SAFE --> EXP["Taking leads out"]
    SAFE --> REQ["A person asks about their data"]
    SAFE --> UNDO["↩ Getting things back"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class INV built
```

Blue: in progress. Amber: built and tested with a pretend phone company. Teal: built, not switched on yet. Green: built.

## Every flow, by area

| Area | Flow | Where it stands |
| --- | --- | --- |
| Leads and lists | [The path of a lead](lead-journey.md) | In progress |
| | [A list comes in](a-list-comes-in.md) | In progress |
| | [Checking the numbers](checking-numbers.md) | In progress, in the desktop app |
| | [Leads from outside](leads-from-outside.md) | In progress |
| | [A client approves a list](a-client-approves.md) | In progress |
| | [The leads map](the-map.md) | In progress |
| Calls and texts | [A call](a-call.md) | Built, tested with a pretend phone company, to review |
| | [A lead calls back](a-lead-calls-back.md) | Built, tested with a pretend phone company, to review |
| | [The phone in the app](the-browser-phone.md) | Built, tested with a pretend phone company, to review |
| | [A text](a-text.md) | Built, tested with a pretend phone company, to review |
| | [When a lead says stop](stopping-texts.md) | Built, tested with a pretend phone company, to review |
| | [Getting ready to call and text](ready-to-text.md) | Built, tested with a pretend phone company, to review |
| | [Budgets](budgets.md) | Built, not switched on yet, to review |
| Closing | [Passing a lead on](passing-a-lead-on.md) | In progress |
| | [A deal](a-deal.md) | In progress |
| Talking | [An email](an-email.md) | Built, not switched on yet, to review |
| | [Team chat](team-chat.md) | In progress |
| | [AI helping](ai-help.md) | Built, to review |
| Safety and data | [An invitation](an-invitation.md) | Built, to review |
| | [Signing in](signing-in.md) | In progress |
| | [Keeping the leads safe](keeping-leads-safe.md) | In progress |
| | [Taking leads out](exporting.md) | In progress |
| | [Getting things back](getting-things-back.md) | Partly in progress; the recycle bin is planned |
| | [A person asks about their data](a-data-request.md) | In progress |
| The whole | [How it fits together](the-system.md) | In progress |

The same flows with every rule and every part of the system: [flow charts in depth](../in-depth/README.md).
