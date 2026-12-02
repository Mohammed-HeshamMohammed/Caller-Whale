# A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

This page shows what the code does today. The agreed standard adds checks that are decided, not built: the shift on and the voice
check passed, the lines kept for incoming calls (20% of the agency's limit, split by team), and at most 2 calls a lead in 24 hours,
6 in total, 4 hours apart ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md),
[dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)).

## The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["Does their role<br/>allow calls?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| C["May this lead be called? Not blocked,<br/>the client has approved the list, calls not stopped<br/>or over a cap, the area code's rules"]
    C -->|"No"| X
    C -->|"Yes"| K["A number in a<br/>country that is open?"]
    K -->|"No"| X
    K -->|"Yes"| L["Under the agency's<br/>calls at once?"]
    L -->|"No"| X
    L -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time)?"]
    E -->|"No"| X
    E -->|"Yes"| G["Minutes left<br/>in the budget?"]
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
    class B,C,D,E,G,K,L ask
    class A person
```

## The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer
    participant Core as crm-core
    participant T as Telnyx or<br/>the simulator
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: The lead, the number, the rules
    alt A check fails
        D-->>App: Refused, with the reason
        App-->>C: Shows why
    else Every check passes
        D->>T: Dial
        T->>L: Rings
        alt A person answers
            T-->>D: Answered
            D->>T: Transfer to the caller's SIP address
            T->>C: The SIP leg rings the browser phone, which answers
            D->>T: Play the notice and record, if switched on
            C->>L: They talk
            T-->>D: Hung up
            C->>App: Result, note, next step
            App->>D: The result
        else A machine, and a voicemail was picked
            T-->>D: Machine, then its beep
            D->>T: Play the voicemail
            T-->>D: Played
            D->>T: Hang up
        else A machine, no voicemail picked
            T-->>D: Machine
            D->>T: Hang up
        else Nobody, busy, not in service
            T-->>D: Hung up, with the reason
        end
        D->>D: Wait a few seconds for late messages
        Note over D: A person answered and no result yet: wait 10 minutes, then Reached
        D->>Core: Log the call, once
        Core->>Core: Stage, callback task, do-not-call, numbers
        Core-->>App: The lead updates
    end
```

## How the result is decided

```mermaid
flowchart TD
    H["The call ended"] --> T{"Passed to a closer<br/>who answered?"}
    T -->|"Yes"| R1["Transfer"]
    T -->|"No"| A{"Answered?"}
    A -->|"Yes"| M{"By what?"}
    M -->|"Machine"| R2["Voicemail"]
    M -->|"Fax"| R3["Wrong number"]
    M -->|"Silence"| R4["Dead call"]
    M -->|"A person"| P{"Did the caller<br/>pick a result?"}
    P -->|"Yes"| R5["What they picked"]
    P -->|"Not in 10 minutes"| Q{"Did the call drop?"}
    Q -->|"Yes"| R4
    Q -->|"No"| R6["Reached"]
    A -->|"No"| N{"Why not?"}
    N -->|"Not in service"| R7["Disconnected"]
    N -->|"Busy or rejected"| R8["Not available"]
    N -->|"The carrier failed"| R4
    N -->|"Rang out, or hung up first"| R9["No answer"]
    R1 & R2 & R3 & R4 & R5 & R6 & R7 & R8 & R9 --> L["Logged on the lead, once"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class T,A,M,P,Q,N ask
```

## Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| Fax | Wrong number |
| Silence, or the carrier failed | Dead call |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |

The SIP legs, the codes and the webhook handler behind this: [SIP and the browser phone](sip-and-the-browser-phone.md).
