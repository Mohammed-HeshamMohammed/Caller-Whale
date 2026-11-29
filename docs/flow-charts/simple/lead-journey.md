# The path of a lead

**Every lead takes the same path, from a list to a deal.**

```mermaid
flowchart TB
    A["📄 A list comes in"] --> B["🔎 Its numbers are checked"]
    B --> C["🧭 The team lead shares it out"]
    C --> D["📞 A caller calls or texts"]
    D --> E{"How did it go?"}
    E -->|"Call back later"| D
    E -->|"Interested"| F["🤝 Passed to a closer"]
    E -->|"Not interested"| X["Closed"]
    E -->|"Don't call me"| Y["⛔ Blocked for everyone"]
    F --> G{"The deal"}
    G -->|"Won"| W["✅ Closed won"]
    G -->|"Lost"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class Y stop
    class E,G ask
    class C,F person
```

**Where it stands:** in progress, not finished. Calls and texts are tested with a pretend phone company. More detail: [the path of a lead, in detail](../detailed/lead-journey.md).
