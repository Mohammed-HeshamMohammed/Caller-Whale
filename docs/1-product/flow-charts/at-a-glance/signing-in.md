# Signing in

**A password, then a second step.**

```mermaid
flowchart TB
    A["Open Caller Whale"] --> B{"How?"}
    B -->|"Email and password"| P{"Right?"}
    P -->|"No"| B
    P -->|"Yes"| S{"A second step<br/>set up?"}
    B -->|"Google or Apple"| S
    S -->|"Yes"| C{"The right code,<br/>or a tap on another device?"}
    C -->|"No"| B
    C -->|"Yes"| D{"How many agencies?"}
    S -->|"No"| D
    D -->|"None"| N["Not invited yet"]
    D -->|"One"| OK["✅ In"]
    D -->|"Several"| K["Pick one"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class N stop
    class B,P,S,C,D ask
```

**Where it stands:** in progress, not finished. More detail: [signing in, in depth](../in-depth/sign-in.md).
