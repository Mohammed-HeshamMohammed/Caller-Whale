# A text

**What happens before a text goes, and when a reply comes.**

```mermaid
flowchart TB
    A["Write a text"] --> B{"Did the lead agree<br/>to texts?"}
    B -->|"No"| X["⛔ Not sent"]
    B -->|"Yes"| C{"Between 8:00<br/>and 21:00?"}
    C -->|"No"| W["⏸️ Sent in the morning"]
    C -->|"Yes"| S["✅ Sent"]
    S --> R["💬 The reply lands on the lead"]
    R -->|"no answer in 15 minutes"| T["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S good
    class X stop
    class W wait
    class B,C ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a text, in detail](../detailed/a-text.md).
