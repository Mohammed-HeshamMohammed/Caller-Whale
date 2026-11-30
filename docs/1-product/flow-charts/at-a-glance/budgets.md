# Budgets

**Each month's calls and texts stay inside a budget.**

```mermaid
flowchart TB
    A["A call or a text"] --> B{"Room left in<br/>the month's budget?"}
    B -->|"Yes"| G["✅ It goes,<br/>then it is counted"]
    B -->|"No"| R["Not now:<br/>ask for more"]
    R --> D{"Raised?"}
    D -->|"Yes"| A
    D -->|"No"| W["Waits for next month"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class R stop
    class W wait
    class B,D ask
```

**Where it stands:** built, not switched on yet, needs work and review. More detail: [budgets, in depth](../in-depth/budgets.md).
