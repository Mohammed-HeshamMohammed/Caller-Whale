# A text

**What happens before a text goes, and when a reply comes.**

```mermaid
flowchart TB
    A["Write a text"] --> B{"Not blocked, and did<br/>the lead agree to texts?"}
    B -->|"No"| X["❌ Not sent"]
    B -->|"Yes"| C{"8:00 to 21:00 where<br/>the lead lives?"}
    C -->|"No"| W["Not now:<br/>schedule it"]
    W -->|"in the hours"| S
    C -->|"Yes"| S["✅ Sent"]
    S --> R{"A reply?"}
    R -->|"No"| N["Nothing more to do"]
    R -->|"STOP"| Y["❌ Blocked at once"]
    R -->|"Yes"| T{"Answered in<br/>15 minutes?"}
    T -->|"Yes"| OK["✅ Answered"]
    T -->|"No"| L["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,OK good
    class X,Y stop
    class W,L wait
    class B,C,R,T ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a text, in depth](../in-depth/a-text.md).
