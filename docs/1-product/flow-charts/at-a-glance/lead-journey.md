# The path of a lead

**Every lead takes the same path, from a list to a deal.**

```mermaid
flowchart TB
    A["A list comes in"] --> B["Its numbers are checked"]
    B --> C["The team lead shares it out,<br/>or a caller claims it"]
    C --> D["A caller calls or texts"]
    D --> E{"How did it go?"}
    E -->|"No answer, or<br/>call back later"| D
    E -->|"Interested"| F{"Does a closer<br/>take it?"}
    E -->|"Not interested"| X["Closed"]
    E -->|"Don't call me"| Y["❌ Blocked for everyone"]
    F -->|"No"| D
    F -->|"Yes"| G{"The deal"}
    G -->|"Won"| W["✅ Closed won"]
    G -->|"Lost"| LO["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class Y,LO stop
    class E,F,G ask
```

**Where it stands:** in progress, not finished. Calls and texts are tested with a pretend phone company. More detail: [the path of a lead, in depth](../in-depth/lead-journey.md).
