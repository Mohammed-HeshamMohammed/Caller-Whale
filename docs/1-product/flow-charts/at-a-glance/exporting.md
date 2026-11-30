# Taking leads out

**Only some people may export leads, and every export is recorded.**

```mermaid
flowchart TB
    E["Export leads"] --> Q{"Who?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Allowed by<br/>the owner?"}
    T -->|"Yes"| A2["✅ Their team's leads"]
    T -->|"No"| X["❌ No"]
    Q -->|"Anyone else"| X
    A & A2 --> R["Recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class A,A2 good
    class X stop
    class Q,T ask
```

**Where it stands:** in progress, not finished. More detail: [taking leads out, in depth](../in-depth/exports.md).
