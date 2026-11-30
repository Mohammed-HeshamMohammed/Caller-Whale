# Who it is for

**Calling teams first. When a choice has to be made, it is made for the calling team.**

## The team

```mermaid
flowchart LR
    O["Owner<br/>runs the agency"] -.-> M
    R["Researcher<br/>brings lists in"] --> M["Team lead<br/>shares the leads out"]
    M --> C["Caller<br/>calls and texts"]
    C -->|"a ready lead"| CL["Closer<br/>takes it to a deal"]
    CL -.->|"only what is shared"| CLI["Client<br/>the agency calls for"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,R,M,C,CL,CLI person
```

A lead moves along the arrows. Each person does one part of the work.

## What each one gets

```mermaid
mindmap
  root((The team))
    Caller
      Calls fast
      The lead's history on screen
      The result in one click
    Researcher
      Lists in, cleaned
      The best number first
    Closer
      Ready leads
      Everything said before
      Booked meetings
    Team lead
      Shares leads out
      Sees who is calling
      Listens in and helps
    Owner
      Every team
      People, settings, clients
```

## Big team or one person

```mermaid
flowchart TB
    subgraph T["A calling team"]
        direction LR
        T1["Researcher"] --> T2["Team lead"] --> T3["Callers"] --> T4["Closer"]
    end
    subgraph S["A solo operator, the same steps alone"]
        direction LR
        S1["List in"] --> S2["Shared to oneself"] --> S3["Calls"] --> S4["Deal"]
    end
    T -->|"one person<br/>does it all"| S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T1,T2,T3,T4,S1,S2,S3,S4 person
```

The same tools for both. A solo operator gets a screen made for one person.

## Everyone else it serves

```mermaid
mindmap
  root((Also for))
    Real-estate investors and wholesalers
      Calling owners from their own lists
    Realtors and agents
      Finding sellers, keeping follow-ups going
    Other call centers
      Any team calling people from lists
    Clients and partners
      See only what a team shares
```

---

More: [what Caller Whale is](what-is-caller-whale.md) · [how it works](how-it-works.md) ·
[a day with each person](a-day.md)
