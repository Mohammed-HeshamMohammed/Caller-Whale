# A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## The stages

```mermaid
stateDiagram-v2
    state "Offer preparation" as OfferPrep
    state "Offer sent" as OfferSent
    state "Under contract" as Contract
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Qualified
    Qualified --> Appointment
    Appointment --> OfferPrep
    OfferPrep --> OfferSent
    OfferSent --> Negotiation
    Negotiation --> Contract
    Contract --> Won
    Qualified --> Lost
    Appointment --> Lost
    OfferSent --> Lost
    Negotiation --> Lost
    Contract --> Lost
    Won --> [*]
    Lost --> [*]
```

These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

## When it is won

```mermaid
flowchart LR
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    W --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class K ask
```

Caller Whale counts commissions; it never pays anyone.
