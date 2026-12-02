# The phone in the app

**How your voice gets on a call.**

```mermaid
flowchart TB
    A["Open the phone in the app"] --> B{"Allowed to call,<br/>and calling set up?"}
    B -->|"No"| X["❌ Not connected,<br/>and told why"]
    B -->|"Yes"| C["It signs in to the phone company<br/>with a login that soon ends"]
    C --> D["✅ Ready"]
    D --> Q{"What happens?"}
    Q -->|"Your lead answers"| P["You are put through"]
    Q -->|"A lead calls back"| R{"You pick up?"}
    Q -->|"A team lead joins"| J["You see who joined"]
    R -->|"Yes"| T["✅ You talk"]
    R -->|"No"| M["Your teammates on<br/>that number see it"] --> D
    P --> T
    T --> H["Hang up, and say how it went"]
    J --> T
    H --> D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D,T good
    class X stop
    class B,Q,R ask
```

Your voice goes straight to the phone company, not through Caller Whale's servers.

When a lead calls back and you don't pick up, the others on that number get it ([a lead calls back](a-lead-calls-back.md)).
Today the code still ends the call instead.

**Where it stands:** built and tested with a pretend phone company, with no real voice yet, needs work and review. More detail: [SIP and the browser phone, in depth](../in-depth/sip-and-the-browser-phone.md).
