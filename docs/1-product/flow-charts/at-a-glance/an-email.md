# An email

**Write to a lead from the agency's own address.**

```mermaid
flowchart TB
    A["Write to a lead"] --> Q{"Has the lead<br/>unsubscribed?"}
    Q -->|"Yes"| X["❌ Not sent"]
    Q -->|"No"| B["Sent from the agency's own address,<br/>with an unsubscribe link"]
    B --> C{"What comes back?"}
    C -->|"A reply"| R["It lands on the lead"]
    C -->|"Unsubscribe"| X2["❌ Never emailed again"]
    C -->|"Nothing"| N["Nothing to do"]
    R --> W{"Answered in<br/>15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| T["A task for the team lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X,X2 stop
    class T wait
    class Q,C,W ask
```

Clicks are counted. Whether an email was opened is never tracked.

**Where it stands:** built, not switched on yet, needs work and review. More detail: [an email, in depth](../in-depth/an-email.md).
