# A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: Caller asks to hand the lead on
    Requested --> Accepted: The other person accepts
    Requested --> Declined: The other person declines
    Requested --> Cancelled: The caller cancels
    Accepted --> [*]: Lead now belongs to them
    Declined --> [*]: Lead stays with the caller
    Cancelled --> [*]: Lead stays with the caller
```

A handoff stays inside the lead's team.

## Booking a meeting

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant Core as crm-core
    participant Cal as Google Calendar<br/>(if connected)
    actor Cl as Closer

    C->>App: Book a meeting for this lead
    App->>Core: Free times of the team's closers
    Core->>Cal: When is each closer busy?
    Cal-->>Core: Busy times (nothing else)
    Core-->>App: Free slots, inside each closer's hours
    C->>App: Pick a slot
    App->>Core: Book it
    Core->>Core: Appointment task on the closer's list
    Core->>Cal: Event in the closer's "Caller Whale" calendar<br/>(time and a link, never the lead's name)
    Core-->>Cl: New appointment
```

## Then the deal

```mermaid
flowchart LR
    A["Qualified"] --> B["Appointment"] --> C["Offer preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> W["Closed won"]
    A & B & C & D & E & F --> L["Closed lost"]
    W --> K["Closer and booking caller credited;<br/>lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class L stop
    class K person
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.
