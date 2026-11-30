# A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## Who it rings

```mermaid
flowchart TB
    L["📞 A lead calls an agency number"] --> A{"Their own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team free?"}
    B -->|"Yes"| R2["Rings the team's<br/>free agents"]
    B -->|"No"| C{"A team lead free?"}
    C -->|"Yes"| R3["Rings the team leads"]
    C -->|"No"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B,C ask
```

## Behind the screen

```mermaid
sequenceDiagram
    actor L as Lead
    participant T as Telnyx or the simulator
    participant D as dialer-sms
    participant Core as crm-core
    actor A as Agent
    L->>T: Calls the agency's number
    T->>D: Incoming call, signed message
    D->>Core: Who works this lead, who is free?
    Core-->>D: The agent, the team, the team leads
    D->>T: Ring the first one free
    T->>A: Rings
    A->>L: Talk
    D->>Core: Log the call as Reached
```

A lead's number is matched to the lead, so the call opens on the right page.
