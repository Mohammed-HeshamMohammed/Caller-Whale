# Getting ready to call and text

**Phone companies want every business that texts to register first.**

```mermaid
flowchart LR
    O["👑 The owner sends<br/>the business details"] --> B["The brand is checked"]
    B -->|"✅ approved"| C["📞 The agency may call"]
    C --> P["The texting campaign<br/>is checked"]
    P -->|"✅ approved"| T["💬 The agency may text"]
    B -->|"refused"| F["Fix and send again"]
    F --> B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O person
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [getting ready to call and text, in detail](../detailed/carrier-registration.md).
