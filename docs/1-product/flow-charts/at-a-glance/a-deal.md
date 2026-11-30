# A deal

**A deal moves stage by stage until it is won or lost.**

```mermaid
flowchart TB
    A["Qualified"] --> B["Appointment"] --> C["Offer preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> Q{"How does it end?"}
    A & B & C & D & E -.->|"can end early"| Q
    Q -->|"Won"| W["✅ Closed won"]
    Q -->|"Lost, with a reason"| L["❌ Closed lost"]
    W --> K["The closer and the caller<br/>both get the credit"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class L stop
    class Q ask
```

**Where it stands:** in progress, not finished. More detail: [a deal, in depth](../in-depth/a-deal.md).
