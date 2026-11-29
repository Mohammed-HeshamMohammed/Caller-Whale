# A call

**From the click to the result on the lead.**

```mermaid
flowchart TB
    A["Click Call"] --> B{"Allowed? Not blocked?<br/>Right hours?"}
    B -->|"No"| X["⛔ Not called"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F["Voicemail left for you"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click: the result,<br/>and the next step"]
    F --> H
    G --> H
    H --> I["Next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class B,D ask
```

**Where it stands:** built and tested with a pretend phone company, not real phone lines yet, needs work and review. More detail: [a call, in detail](../detailed/a-call.md).
