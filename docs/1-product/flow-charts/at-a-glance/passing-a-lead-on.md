# Passing a lead on

**A ready lead goes to a closer, and is never lost on the way.**

```mermaid
flowchart TB
    C["The caller"] --> Q{"Hand off,<br/>or book?"}
    Q -->|"Hand off"| W["Waits for the closer"]
    W --> A{"The closer"}
    A -->|"accepts"| OK["✅ The closer has it"]
    A -->|"declines"| C
    W -->|"the caller cancels"| C
    Q -->|"Book"| K{"A free time?"}
    K -->|"Yes"| M["✅ A meeting in the<br/>closer's calendar"]
    K -->|"No"| C
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK,M good
    class W wait
    class Q,A,K ask
```

Until the closer accepts, the lead stays with the caller.

**Where it stands:** in progress, not finished. More detail: [passing a lead on, in depth](../in-depth/a-handoff.md).
