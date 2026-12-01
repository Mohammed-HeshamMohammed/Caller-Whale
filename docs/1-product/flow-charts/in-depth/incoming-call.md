# A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. This page shows the code as it is; how it must work was agreed on
2026-12-01: [how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md).

## Who it rings

```mermaid
flowchart TB
    L["A lead calls a number"] --> N{"Is it one of an<br/>agency's numbers?"}
    N -->|"No"| X["Not connected"]
    N -->|"Yes"| K{"Does the caller match<br/>a lead?"}
    K -->|"No"| O{"The number's owner<br/>available?"}
    O -->|"Yes"| R0["Rings the number's owner"]
    O -->|"No"| V["Voicemail is recorded"]
    K -->|"Yes"| A{"The lead's own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team available?"}
    B -->|"Yes"| R2["Rings that agent"]
    B -->|"No"| C{"A team lead, or then<br/>a deputy, available?"}
    C -->|"Yes"| R3["Rings them"]
    C -->|"No"| V
    R0 & R1 & R2 & R3 --> Q{"Do they pick up?"}
    Q -->|"Yes"| T["They talk; logged on the lead"]
    Q -->|"No"| M["The call ends: nobody else is rung"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class X,M stop
    class V wait
    class N,K,O,A,B,C,Q ask
```

## Behind the screen

```mermaid
sequenceDiagram
    actor L as Lead
    participant T as Telnyx or the simulator
    participant D as dialer-sms
    participant Core as crm-core
    actor A as Agent
    L->>T: Calls the agency's number
    T->>D: Incoming call, signed message
    D->>T: Answer
    D->>Core: Which lead is this, and who works it?
    Core-->>D: The agent, the team, its leads and deputies
    D->>D: Who is available, with a SIP login?
    alt Somebody is
        D->>T: Transfer to the first one's SIP address
        T->>A: The SIP leg rings their browser phone
        A->>L: Talk
        T-->>D: Hung up
        D->>Core: Log the call
    else Nobody is
        D->>T: Record a voicemail
        T-->>D: The recording
        D->>Core: The recording, on the lead
    end
```

It rings **one** person: the first available one, in that order. Nothing yet rings the next one when that person does not pick up
(task [TEL-33](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)). The dialer answers every incoming call itself before ringing anyone, so a call that ends in voicemail, or that nobody picks
up, is logged as **Reached** today: that is a question for the [review](../../../2-work/reviews/to-review.md). Available means their status says so and they have a SIP login. Whether their
browser phone is connected at that moment is not checked: see [SIP and the browser phone](sip-and-the-browser-phone.md).

A lead's number is matched to the lead, so the call opens on the right page.
