# A lead calls back

**Who the phone rings when a lead calls the agency.**

```mermaid
flowchart TB
    L["📞 A lead calls"] --> A["Their own caller"]
    A -->|"busy"| B["Another free caller<br/>in the team"]
    B -->|"nobody free"| C["The team lead"]
    C -->|"nobody free"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a lead calls back, in detail](../detailed/incoming-call.md).
