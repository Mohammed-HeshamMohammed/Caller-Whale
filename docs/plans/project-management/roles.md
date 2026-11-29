# Roles

**Who does what. R does the work, A answers for it, C is asked first, I is told.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    O(("👤 Owner")) --> B["Server team"]
    O --> W["Web team"]
    O --> L["Lawyer"]
    O --> T["Phone company"]
    O --> P["Pilot agency"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class O hub
    class L,T,P ask
```

Purple: outside the team.

## The RACI chart

| Work | Owner | Server team | Web team | Lawyer | Phone company | Pilot agency |
| --- | --- | --- | --- | --- | --- | --- |
| Open decisions | **A, R** | C | C | C | | |
| Server features | A | **R** | C | | | |
| Repository moves | A | **R** | C | | | |
| CRM screens | A | C | **R** | | | |
| Web rebuild | A | C | **R** | | | |
| Carrier registration | **A, R** | C | | C | **R** | |
| Terms, privacy, DPA | A | I | I | **R** | | |
| Calling and texting law | A | **R** (rules in code) | I | **C** | C | |
| Security review | A | **R** | **R** | | | |
| Checks by hand | **A, R** | R | R | | | |
| Pilot | A | R | R | | | **R** |
| Go / no-go | **A, R** | C | C | C | | C |
| Release and publish | A | **R** | R | | | I |

One person answers (A) for each row.
