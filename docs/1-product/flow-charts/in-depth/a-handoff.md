# A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: The caller asks, with a note
    Requested --> Accepted: The other person, or a manager, accepts
    Requested --> Declined: They decline
    Requested --> Cancelled: The caller, or a manager, cancels
    Accepted --> [*]: The lead, its open tasks and a deal are theirs
    Declined --> [*]: The lead stays with the caller
    Cancelled --> [*]: The lead stays with the caller
```

A handoff stays inside the lead's team.

What is checked before it is asked:

```mermaid
flowchart TB
    A["Hand this lead on"] --> B{"Is the lead<br/>theirs to hand on?"}
    B -->|"No"| X["❌ Refused, with the reason"]
    B -->|"Yes"| C{"May the other person accept handoffs,<br/>and are they in the lead's team?"}
    C -->|"No"| X
    C -->|"Yes"| D{"The list's qualification<br/>details filled in?"}
    D -->|"No"| X
    D -->|"Yes"| E{"Already an open handoff<br/>on this lead?"}
    E -->|"Yes"| X
    E -->|"No"| OK["✅ Requested, due in 2 days"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class B,C,D,E ask
```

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
    opt The closer connected Google Calendar
        Core->>Cal: When are they busy?
        Cal-->>Core: Busy times, nothing else
    end
    alt Nobody has a free time
        Core-->>App: No free times
    else There are free times
        Core-->>App: Free slots, inside each closer's hours
        C->>App: Pick a slot
        App->>Core: Book it
        alt The slot was taken meanwhile
            Core-->>App: Pick another
        else Still free
            Core->>Core: The appointment, and a task for the closer
            Core->>Cal: An event, never with the lead's name
            Core-->>Cl: A new appointment
        end
    end
    opt Cancelled by the caller, the closer or a team lead
        Core->>Core: The appointment and its task go
        Core->>Cal: The event goes
    end
```

## Then the deal

```mermaid
flowchart LR
    H["Accepted"] --> D["A deal, in Qualified"]
    B["Booked"] -->|"the closer works it"| D
    D --> S["Through the stages"]
    S --> W["✅ Closed won"]
    S --> L["❌ Closed lost,<br/>with a reason"]
    W --> K["Closer and booking caller<br/>credited; lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class L stop
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.
