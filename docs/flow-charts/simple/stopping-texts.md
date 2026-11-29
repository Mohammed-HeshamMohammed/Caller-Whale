# When a lead says stop

**A lead who says stop is never bothered again.**

```mermaid
flowchart TB
    R["💬 The lead replies"] --> Q{"Is it just stop?"}
    Q -->|"Yes"| X["⛔ Blocked at once"]
    Q -->|"Stop is part<br/>of a sentence"| P["⏸️ A person decides"]
    C["📞 On a call: don't call me"] --> D["Do not call, in one click"]
    D --> X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class P wait
    class Q ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [when a lead says stop, in detail](../detailed/stopping-texts-and-calls.md).
