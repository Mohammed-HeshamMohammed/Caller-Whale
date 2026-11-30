# A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

## The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["May this person<br/>call this lead?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| C["Number blocked<br/>(do-not-call)?"]
    C -->|"Yes"| X
    C -->|"No"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time),<br/>and the area code's rules?"]
    E -->|"No"| X
    E -->|"Yes"| K["Calls stopped or capped<br/>for this agency?"]
    K -->|"Yes"| X
    K -->|"No"| F["List waiting for<br/>client approval?"]
    F -->|"Yes"| X
    F -->|"No"| G["Minutes left<br/>in the budget?"]
    G -->|"No"| X
    G -->|"Yes"| H["Dial the CRM's own<br/>copy of the number"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class B,C,D,E,F,G,K ask
    class A person
```

## The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer<br/>(services/telnyx)
    participant Core as crm-core
    participant T as Telnyx<br/>(or the simulator)
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: Yes, the number, the rules
    D->>T: Dial, detect machines
    T->>L: Rings
    alt A person answers
        T-->>D: Answered (signed message)
        D->>T: Join the caller's browser phone
        D->>T: Record, if the agency asked
        C->>L: Talk
        C->>App: Wrap-up: result, note, next step
        App->>D: Result
    else A machine answers
        T-->>D: Machine
        D->>T: Leave the voicemail drop, hang up
    else No answer, busy, not in service
        T-->>D: What happened
    end
    T-->>D: Hung up
    D->>D: Wait a few seconds for late messages,<br/>decide the result
    D->>Core: Log the call (once, however often sent)
    Core->>Core: Stage, callback task,<br/>do-not-call, team numbers
    Core-->>App: Live update on the lead
```

## Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |
