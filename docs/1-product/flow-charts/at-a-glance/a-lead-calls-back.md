# A lead calls back

**Who the phone rings when a lead calls the agency.**

```mermaid
flowchart TB
    L["A lead calls"] --> B{"A blocked lead?"}
    B -->|"Yes"| M["Only the team lead's<br/>phone rings, with a warning"]
    B -->|"No"| A{"Their own caller free?"}
    A -->|"Yes"| R["Their phone rings<br/>for 12 seconds"]
    A -->|"No"| E["Everyone on that number<br/>sees it, for 20 seconds"]
    R -->|"Not picked up"| E
    R -->|"Picked up"| T["✅ They talk"]
    E --> P{"Anybody picks up?"}
    P -->|"Yes: the first one"| T
    P -->|"No"| V["Voicemail, and a task<br/>to call them back"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class V wait
    class M stop
    class A,B,P ask
```

This is the agreed standard ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#5-who-an-incoming-call-rings-d397)).

**Where it stands:** decided, not built. Today the code rings one person and the call ends if they don't pick up; that is built and
tested with a pretend phone company, and needs work and review. More detail: [a lead calls back, in depth](../in-depth/incoming-call.md).
