# Keeping the leads safe

**Every look at a lead passes through these layers.**

```mermaid
flowchart TB
    U["A person"] --> A{"A robot?"}
    A -->|"Yes"| X["❌ Kept out"]
    A -->|"No"| B{"Password and second<br/>step right?"}
    B -->|"No"| X
    B -->|"Yes"| C{"Their agency's lead?"}
    C -->|"No"| X
    C -->|"Yes"| D{"One they may see?"}
    D -->|"No"| X
    D -->|"Yes"| E["••• 1234: the number hidden<br/>below team lead"]
    E --> F["Every look is recorded"]
    F --> G{"Far more than usual?"}
    G -->|"Yes"| H["The owner is alerted,<br/>the person slowed down"]
    G -->|"No"| OK["✅ The lead"]
    H --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class H wait
    class A,B,C,D,G ask
```

**Where it stands:** in progress, not finished. More detail: [keeping the leads safe, in depth](../in-depth/sign-in.md).
