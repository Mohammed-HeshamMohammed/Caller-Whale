# Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## A reply that says stop

```mermaid
flowchart TB
    R["💬 A reply from a lead"] --> Q{"Is it only an opt-out?"}
    Q -->|"stop texting me"| T["⛔ Texts blocked at once"]
    Q -->|"stop calling me"| C["⛔ Calls blocked:<br/>the agency's block list"]
    Q -->|"STOP or leave me alone"| B["⛔ Both blocked"]
    Q -->|"stop inside a sentence"| W["⏸️ Waiting: nothing is sent until<br/>the thread's sender decides"]
    S["START"] -->|"lifts what a reply made"| T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T,C,B stop
    class W wait
    class Q ask
```

The carrier sends the STOP confirmation on registered numbers.

## On a call

```mermaid
flowchart LR
    L["The lead says<br/>don't call me"] --> C["Captions spot an opt-out"]
    C --> P["The wrap-up pre-selects<br/>Do not call"]
    P --> A["The agent confirms"]
    A --> X["⛔ Number blocked for the agency,<br/>or for anyone when the lead said so"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

## Texting standing, over 30 days

```mermaid
flowchart LR
    O["Opt-outs and complaints<br/>counted over 30 days"] --> W["⚠️ Warned"] --> L["⏸️ Limited"] --> S["⛔ Suspended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S stop
    class W,L wait
```

The standing is checked every 10 minutes.
