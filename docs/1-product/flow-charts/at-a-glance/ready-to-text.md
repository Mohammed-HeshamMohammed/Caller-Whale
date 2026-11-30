# Getting ready to call and text

**Phone companies want every business that texts to register first.**

```mermaid
flowchart TB
    O["The owner sends<br/>the business details"] --> B{"The brand"}
    B -->|"refused"| F["Fix and send again"] --> B
    B -->|"approved"| C["✅ The agency may call"]
    C --> P{"The texting campaign"}
    P -->|"refused"| G["Fix and send again"] --> P
    P -->|"approved"| T["✅ The agency may text"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C,T good
    class F,G wait
    class B,P ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [getting ready to call and text, in depth](../in-depth/carrier-registration.md).
