# Passing a lead on

**A ready lead goes to a closer, and is never lost on the way.**

```mermaid
flowchart TB
    C["📞 The caller"] -->|"hand off"| W["⏸️ Waits for the closer"]
    W -->|"accepts"| OK["🤝 The closer has it"]
    W -->|"declines"| C
    C -->|"book"| K["📅 A meeting in the<br/>closer's free time"]
    K --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W wait
    class OK person
```

Until the closer accepts, the lead stays with the caller.

**Where it stands:** in progress, not finished. More detail: [passing a lead on, in detail](../detailed/a-handoff.md).
