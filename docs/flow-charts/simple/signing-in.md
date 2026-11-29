# Signing in

**A password, then a second step.**

```mermaid
flowchart TB
    A["Open Caller Whale"] --> B{"How?"}
    B -->|"Email and password"| S["Second step"]
    B -->|"Google"| S
    S --> C["A code from an app, an email or Telegram,<br/>or a tap on another device"]
    C --> D{"More than one agency?"}
    D -->|"Yes"| P["Pick one"]
    D -->|"No"| OK["✅ In"]
    P --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class B,D ask
```

**Where it stands:** in progress, not finished. More detail: [signing in, in detail](../detailed/sign-in.md).
