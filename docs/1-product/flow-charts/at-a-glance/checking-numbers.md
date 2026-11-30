# Checking the numbers

**Before calling, every number on a list is checked.**

```mermaid
flowchart TB
    N["A number"] --> A{"Real?"}
    A -->|"No"| X["❌ Bad"]
    A -->|"Yes"| B{"On a do-not-call list?"}
    B -->|"Yes"| Y["❌ Blocked"]
    B -->|"No"| C{"What happened<br/>last time?"}
    C -->|"Wrong number"| X
    C -->|"Someone answered"| H["✅ Higher"]
    C -->|"Nothing, or<br/>nobody answered"| W{"Warning signs?"}
    W -->|"Yes"| L["Lower"]
    W -->|"No"| M["In the middle"]
    H & M & L --> R["✅ The best number goes first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class H,R good
    class X,Y stop
    class L wait
    class A,B,C,W ask
```

It checks the numbers a list already has. It does not find new ones.

**Where it stands:** in progress, not finished, in the desktop app. More detail: [checking the numbers, in depth](../in-depth/skip-tracing.md).
