# Provisioning service at a glance

**When a customer buys a plan, Caller Whale buys from the providers for them. Reserved: nothing is built.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What it would do

```mermaid
flowchart TB
    P["A customer pays for a plan"] --> B["Buy a phone number and<br/>the minutes behind the plan"]
    Q["A workspace nears<br/>its allowance"] --> B2["Buy extra minutes<br/>before it runs out"]
    B & B2 --> C{"Bought?"}
    C -->|"Yes"| R["✅ A record of what was<br/>bought and what it cost"]
    C -->|"No"| V["It shows"] --> T{"Retried?"}
    T -->|"Yes"| C
    T -->|"No"| X["A person looks at it"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class V stop
    class C,T ask
```

The whole plan: [Provisioning service](../in-depth/provisioning-service.md).
