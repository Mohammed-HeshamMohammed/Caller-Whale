# A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## Sending

```mermaid
flowchart TD
    A["Caller writes a text<br/>(or picks a template)"] --> B["Is this person the<br/>thread's sender?"]
    B -->|"No"| X["Refused: ask to take over"]
    B -->|"Yes"| C["Number blocked<br/>for texts?"]
    C -->|"Yes"| X2["Refused"]
    C -->|"No"| D["Consent to text?<br/>(lead texted first, consent on a<br/>call or form, or for the list)"]
    D -->|"No"| X3["Refused: record consent first"]
    D -->|"Yes"| E["Campaign approved,<br/>standing not suspended?"]
    E -->|"No"| X4["Refused"]
    E -->|"Yes"| F["Inside contact hours?"]
    F -->|"No"| Q["Scheduled for the morning"]
    F -->|"Yes"| G["Sent through Telnyx"]
    G --> H["Queued → sent → delivered<br/>(or failed)"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class H good
    class X,X2,X3,X4 stop
    class B,C,D,E,F ask
    class A person
```

## A reply comes in

```mermaid
flowchart TD
    R["Lead replies"] --> S{"What does it say?"}
    S -->|"Only an opt-out:<br/>STOP, leave me alone"| B1["Blocked at once<br/>(texts, calls or both)"]
    S -->|"'Stop' inside a sentence"| B2["Held: nothing is sent<br/>until a person decides"]
    S -->|"START"| B3["Lifts the block<br/>the reply made"]
    S -->|"Anything else"| T["In the lead's thread"]
    T --> W["Answered within<br/>15 minutes?"]
    W -->|"Yes"| Done["Done"]
    W -->|"No"| N["Team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B1 stop
    class S,W ask
    class N person
```

## Who sends in a thread

One person sends in each lead's thread: the lead's caller. A team lead, deputy, admin or the owner can take it over, hand it back,
or be asked to hand it back. Internal notes in the thread are never sent to the lead.
