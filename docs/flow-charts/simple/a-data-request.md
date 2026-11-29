# A person asks about their data

**Someone can ask what an agency holds on them, or ask to be deleted.**

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner finds everything<br/>about them"]
    F --> E["Sends it as one file"]
    F --> D["Or deletes all of it"]
    D --> B["⛔ Their number stays blocked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
```

**Where it stands:** in progress, not finished. More detail: [a person asks about their data, in detail](../detailed/a-data-request.md).
