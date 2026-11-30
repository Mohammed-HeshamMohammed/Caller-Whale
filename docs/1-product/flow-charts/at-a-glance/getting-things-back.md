# Getting things back

**Mistakes can be undone.**

```mermaid
flowchart TB
    Q{"What went wrong?"} -->|"Two leads merged"| M{"Within 7 days?"}
    Q -->|"A new list brought in"| I{"Within 24 hours,<br/>and not worked yet?"}
    Q -->|"A lead put away"| U["✅ Back"]
    Q -->|"A whole agency"| O{"The owner<br/>confirms?"}
    M -->|"Yes"| U
    M -->|"No"| N["Stays as it is"]
    I -->|"Yes"| U
    I -->|"No"| N
    O -->|"Yes"| G["Restored by Caller Whale"] --> U
    O -->|"No"| N
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U good
    class Q,M,I,O ask
```

**Where it stands:** partly in progress; the recycle bin is planned. More detail: [getting things back, in depth](../in-depth/getting-things-back.md).
