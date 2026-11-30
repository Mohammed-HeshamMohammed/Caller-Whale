# Leads from outside

**Leads can come in from websites, other tools and other agencies.**

```mermaid
flowchart TB
    W["A form on the<br/>agency's website"] --> C{"Blocked number?"}
    C -->|"No"| L["✅ A new lead"]
    C -->|"Yes"| B["Comes in as do-not-call"]
    T["Another tool"] -->|"adds it"| L
    T -->|"tries to call,<br/>text or spend"| X["❌ Never"]
    O["Another agency,<br/>with the person's OK"] --> Q{"Accepted?"}
    Q -->|"Yes"| L
    Q -->|"No"| R["Stays with them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class X stop
    class B wait
    class C,Q ask
```

Other tools can add leads, but can never call, text or spend.

**Where it stands:** in progress, not finished. More detail: [leads from outside, in depth](../in-depth/leads-from-outside.md).
