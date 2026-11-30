# A call

**From the click to the result on the lead.**

```mermaid
flowchart TB
    A["Click Call"] --> B{"Allowed? Not blocked?<br/>Right hours? Budget left?"}
    B -->|"No"| X["❌ Not called,<br/>and told why"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F{"A voicemail<br/>picked?"}
    D -->|"Nobody"| G["No answer"]
    F -->|"Yes"| V["It is left for you"]
    F -->|"No"| HU["Hung up"]
    E --> H["One click: the result,<br/>and the next step"]
    V & HU & G --> S["Saved by itself"]
    H --> L["✅ On the lead"]
    S --> L
    L --> Q{"More leads?"}
    Q -->|"Yes"| A
    Q -->|"No"| Z["Done"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class L good
    class B,D,F,Q ask
```

**Where it stands:** built and tested with a pretend phone company, not real phone lines yet, needs work and review. More detail: [a call, in depth](../in-depth/a-call.md).
