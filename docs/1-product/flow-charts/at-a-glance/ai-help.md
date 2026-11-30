# AI helping

**The AI helps a person. It never acts alone.**

```mermaid
flowchart TB
    L["The lead's history, without<br/>phone, email or address"] --> A["The AI writes the call out,<br/>suggests, drafts or sums up"]
    A --> P{"A person reads it"}
    P -->|"likes it, or changes it"| S["✅ The person sends it"]
    P -->|"does not"| X["Dropped"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class P ask
```

The AI is never sent a lead's phone number, email or address.

**Where it stands:** built, needs work and review. More detail: [ai helping, in depth](../in-depth/ai-help.md).
