# An email

**Write to a lead from the agency's own address.**

```mermaid
flowchart TB
    A["Write to a lead"] --> B["Sent from the agency's own address,<br/>with an unsubscribe link"]
    B --> R["The reply lands on the lead"]
    R -->|"no answer in 15 minutes"| T["A task for the team lead"]
    B -->|"unsubscribe"| X["⛔ Never emailed again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

Clicks are counted. Whether an email was opened is never tracked.

**Where it stands:** built, not switched on yet, needs work and review. More detail: [an email, in detail](../detailed/an-email.md).
