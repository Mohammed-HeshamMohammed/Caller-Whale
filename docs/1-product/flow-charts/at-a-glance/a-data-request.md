# A person asks about their data

**Someone can ask what an agency holds on them, or ask to be deleted.**

```mermaid
flowchart TB
    Q["Someone asks"] --> F{"Anything about them?"}
    F -->|"No"| N["They are told so"]
    F -->|"Yes"| W{"What do they want?"}
    W -->|"To see it"| E["Sent as one file"]
    W -->|"To be deleted"| D["The owner deletes all of it"]
    D --> B["❌ Their number stays blocked,<br/>so nobody calls them again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B stop
    class F,W ask
```

**Where it stands:** in progress, not finished. More detail: [a person asks about their data, in depth](../in-depth/a-data-request.md).
