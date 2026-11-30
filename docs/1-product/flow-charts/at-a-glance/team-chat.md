# Team chat

**The team talks beside the leads.**

```mermaid
flowchart TB
    A["Someone writes"] --> S["Caller Whale keeps it"]
    S --> Q{"Live link up?"}
    Q -->|"Yes"| T["✅ The team sees it at once"]
    Q -->|"No"| W["Seen a few seconds later"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class W wait
    class Q ask
```

**Where it stands:** in progress, not finished. More detail: [team chat, in depth](../in-depth/team-chat.md).
