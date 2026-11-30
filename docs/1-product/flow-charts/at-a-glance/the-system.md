# How it fits together

**The apps, one front door, and the parts behind it.**

```mermaid
flowchart TB
    subgraph A["The apps"]
        direction LR
        D["Desktop"]
        W["Web app"]
        S["Website"]
        MB["Mobile<br/>planned"]
    end
    G["One front door"]
    subgraph B["Behind it"]
        direction LR
        K["Sign-in"]
        C["Leads"]
        P["Calls and texts"]
        T["Team chat"]
    end
    D & W & S --> G
    MB -.-> G
    G --> K & C & P & T
    P -->|"asks: may I call this lead?"| C
    P <-->|"calls, texts"| X["Telnyx,<br/>the phone company"]
    D & W <-->|"your voice"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class MB wait
```

**Where it stands:** in progress, not finished. The mobile app is planned. More detail: [how it fits together, in depth](../in-depth/system-map.md).
