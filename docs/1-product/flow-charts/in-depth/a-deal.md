# A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## The stages

```mermaid
stateDiagram-v2
    state "Open" as Open {
        state "Offer preparation" as OfferPrep
        state "Offer sent" as OfferSent
        state "Under contract" as Contract
        [*] --> Qualified
        Qualified --> Appointment
        Appointment --> OfferPrep
        OfferPrep --> OfferSent
        OfferSent --> Negotiation
        Negotiation --> Contract
    }
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Open
    Open --> Won: won, from any stage
    Open --> Lost: lost, from any stage, with a reason
    Won --> Open: moved back, the credit is taken back
    Lost --> Open: moved back
    Won --> [*]
    Lost --> [*]
```

The arrows between stages show the usual order; a deal can be set to any stage. These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

## When it is won

```mermaid
flowchart TB
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    C --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    W -->|"moved back to an open stage"| U["The credit is taken back<br/>and the lead opens again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class U wait
    class K ask
```

Caller Whale counts commissions; it never pays anyone.
