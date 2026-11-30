# A lead calls back

**Who the phone rings when a lead calls the agency.**

```mermaid
flowchart TB
    L["A lead calls"] --> A{"Their own caller free?"}
    A -->|"Yes"| R["Their phone rings"]
    A -->|"No"| B{"Someone else in<br/>the team free?"}
    B -->|"Yes"| R
    B -->|"No"| C{"A team lead free?"}
    C -->|"Yes"| R
    C -->|"No"| V["Voicemail"]
    R --> P{"Picked up?"}
    P -->|"Yes"| T["✅ They talk"]
    P -->|"No"| M["The call ends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class V,M wait
    class A,B,C,P ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a lead calls back, in depth](../in-depth/incoming-call.md).
