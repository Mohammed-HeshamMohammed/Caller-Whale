# A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](../product/in-detail/crm.md).

**State (2026-11-29):** works.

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
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.
