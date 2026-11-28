# A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](../product/in-detail/dialer-and-sms.md).

**State (2026-11-29):** built and tried with the simulator.

## Sending

```mermaid
flowchart TD
    A["Caller writes a text<br/>(or picks a template)"] --> B{"Is this person the<br/>thread's sender?"}
    B -->|"No"| X["Refused: ask to take over"]
    B -->|"Yes"| C{"Number blocked<br/>for texts?"}
    C -->|"Yes"| X2["Refused"]
    C -->|"No"| D{"Consent to text?<br/>(lead texted first, consent on a<br/>call or form, or for the list)"}
    D -->|"No"| X3["Refused: record consent first"]
    D -->|"Yes"| E{"Campaign approved,<br/>standing not suspended?"}
    E -->|"No"| X4["Refused"]
    E -->|"Yes"| F{"Inside contact hours?"}
    F -->|"No"| Q["Scheduled for the morning"]
    F -->|"Yes"| G["Sent through Telnyx"]
    G --> H["Queued → sent → delivered<br/>(or failed)"]
```

## A reply comes in

```mermaid
flowchart TD
    R["Lead replies"] --> S{"What does it say?"}
    S -->|"Only an opt-out:<br/>STOP, leave me alone"| B1["Blocked at once<br/>(texts, calls or both)"]
    S -->|"'Stop' inside a sentence"| B2["Held: nothing is sent<br/>until a person decides"]
    S -->|"START"| B3["Lifts the block<br/>the reply made"]
    S -->|"Anything else"| T["In the lead's thread"]
    T --> W{"Answered within<br/>15 minutes?"}
    W -->|"Yes"| Done["Done"]
    W -->|"No"| N["Team lead is told"]
```

## Who sends in a thread

One person sends in each lead's thread: the lead's caller. A team lead, deputy, admin or the owner can take it over, hand it back,
or be asked to hand it back. Internal notes in the thread are never sent to the lead.
