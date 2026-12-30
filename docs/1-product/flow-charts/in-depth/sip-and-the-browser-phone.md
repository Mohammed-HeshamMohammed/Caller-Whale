# SIP and the browser phone

How a person's voice gets on a call: the SIP login, the browser phone, the SIP legs the dialer adds, and the handler that reads what the
carrier reports. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md#sip-and-the-browser-phone).

**State:** built and tried with the simulator, needs work and review. The simulator has no audio, so no voice has gone through it yet.
Code: `services/telnyx` (server.go, calls.go, live.go, outcome.go, telnyx.go), `apps/crm/src/remote/phone.ts`.

## Who connects to what

The voice never passes through Caller Whale's servers. The carrier's account key never reaches the browser: it gets only a token.

```mermaid
flowchart TB
    B["The CRM's browser phone<br/>(Telnyx WebRTC kit)"] -->|"asks for a login"| D["dialer-sms"]
    D -->|"makes the SIP login and<br/>its short-lived token"| S["Telnyx: the credential<br/>SIP connection"]
    D -->|"the token"| B
    B <-->|"voice, straight to the carrier"| S
    D -->|"dial, answer, transfer,<br/>hang up"| C["Telnyx: the Call<br/>Control application"]
    C -->|"signed webhooks"| D
    S <--> C
    C <--> P["The phone network"]
    P <--> L["The lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L person
```

## Getting a SIP login

```mermaid
flowchart TB
    A["The browser phone starts"] --> R{"Does their role<br/>allow calls?"}
    R -->|"No"| X["❌ Refused"]
    R -->|"Yes"| M{"Simulating?"}
    M -->|"Yes"| SI["Practice mode: a pretend<br/>login, no audio"]
    M -->|"No"| C{"Is the SIP connection set<br/>(TELNYX_SIP_CONNECTION_ID)?"}
    C -->|"No"| X
    C -->|"Yes"| H{"Has this person a<br/>SIP login already?"}
    H -->|"No"| N["One is made at Telnyx<br/>and kept, one per person"] --> T
    H -->|"Yes"| T["A short-lived token<br/>is asked for"]
    T --> Q{"Did Telnyx answer?"}
    Q -->|"No: try again<br/>in a moment"| T
    Q -->|"Yes"| K["✅ The token goes to the browser"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class K good
    class X stop
    class SI wait
    class R,M,C,H,Q ask
```

## The browser phone

```mermaid
stateDiagram-v2
    [*] --> Off
    Off --> Connecting: the panel opens, or a status other than Off
    Connecting --> Practice: the phone service simulates
    Connecting --> Ready: signed in to Telnyx
    Connecting --> Error: no login, or Telnyx refuses
    Ready --> Ringing: a SIP leg arrives
    Ringing --> Talking: answered
    Ringing --> Ready: declined, or they hang up
    Talking --> Ready: hung up
    Ready --> Off: the connection closes
    Error --> Connecting: started again
    Off --> [*]
```

```mermaid
flowchart TB
    R["A SIP leg rings the browser"] --> Q{"Is it expected? Within 2 minutes of<br/>placing a call, or 1 of joining one"}
    Q -->|"Yes"| A["Answered by itself"]
    Q -->|"No"| I["Shown as an incoming call"]
    I --> P{"The person"}
    P -->|"answers"| T["✅ Talking"]
    P -->|"declines"| H["Hung up"]
    A --> T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class Q,P ask
```

## The SIP legs

The call with the lead is one leg. Each person who joins is another, told apart by the `client_state` the dialer gives it.

| Leg | Rings | Started by | `client_state` |
| --- | --- | --- | --- |
| The lead's | The lead's number | Dialing, or the lead calling in | the call's id |
| The agent's | `sip:<their login>@sip.telnyx.com` | A person answering, or an incoming call | `<id>:agent` |
| A closer's | A phone number or a SIP address | The agent transferring | `<id>:transfer` |
| A team lead's | `sip:<their login>@sip.telnyx.com` | Listen, whisper or take over | `<id>:join:<join id>` |

### The agent's leg

```mermaid
flowchart TB
    O{"Which way?"} -->|"Out: a person answered"| L{"Has the caller<br/>a SIP login?"}
    O -->|"In: a lead called, and<br/>someone is available"| L2["That person's SIP login"]
    L -->|"No"| N["❌ Logged: nobody<br/>hears the lead"]
    L -->|"Yes"| T["The lead's leg is transferred<br/>to their SIP address"]
    L2 --> T
    T --> B{"Is their browser<br/>phone connected?"}
    B -->|"Yes"| R["It rings there"] --> OK["✅ They talk"]
    B -->|"No"| F["❌ Nobody picks up"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class N,F stop
    class O,L,B ask
```

The dialer checks that a SIP login **exists** and, for an incoming call, that the person's status is Available. It does not check that
their browser phone is connected at that moment (task [TEL-38](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

This page shows what the code does today. The agreed standard differs: an incoming call rings the lead's own caller for 12 seconds, then
everyone on the number at once, and a person's calls are active in one place only
([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md)).

### A transfer

```mermaid
flowchart TB
    A["The agent transfers"] --> C{"Their own call (or they see all<br/>the agency's), in progress?"}
    C -->|"No"| X["❌ Refused"]
    C -->|"Yes"| V{"A phone number or<br/>a SIP address?"}
    V -->|"No"| X
    V -->|"Yes"| T["Telnyx rings it"]
    T --> Q{"Answered?"}
    Q -->|"Yes"| OK["✅ The closer has the lead;<br/>logged as Transfer"]
    Q -->|"No"| N["Logged as what happened<br/>on the lead's own leg"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class C,V,Q ask
```

The target is not checked against the allowed countries, the block list or the agency's own people (task
[TEL-37](../../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

### Listen, whisper, take over

```mermaid
flowchart TB
    J["Someone asks to join"] --> L{"Is the call live?"}
    L -->|"No"| X["❌ Refused"]
    L -->|"Yes"| R{"Not their own call, and a deputy,<br/>team lead, admin or owner?"}
    R -->|"No"| X
    R -->|"Yes"| S{"Have they a SIP login?"}
    S -->|"No"| X2["Set up calling first"]
    S -->|"Yes"| D["Their browser phone is dialled,<br/>joined to the call"]
    D --> M{"How?"}
    M -->|"Listen: monitor"| A["Hears both"]
    M -->|"Whisper"| B["Hears both, speaks<br/>to the agent only"]
    M -->|"Take over: barge"| C["Speaks to both"]
    A & B & C --> W["✅ The agent sees who joined"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class X stop
    class X2 wait
    class L,R,S,M ask
```

## The webhook handler

Everything the carrier reports, calls and texts, comes to `POST /webhooks/telnyx`.

```mermaid
flowchart TB
    W["A webhook arrives"] --> S{"Signed by the carrier,<br/>within 5 minutes?"}
    S -->|"No: 401"| X["❌ Refused"]
    S -->|"Yes"| E{"A Telnyx event?"}
    E -->|"No: 400"| X
    E -->|"Yes"| K{"Which kind?"}
    K -->|"message.*"| T["The text handler"]
    K -->|"10dlc.*"| G["The registration<br/>is read again"]
    K -->|"call.*"| F{"Which call is it?"}
    K -->|"anything else"| OK["✅ 200"]
    F -->|"by its control id,<br/>or our id in client_state"| N{"Seen this event<br/>before?"}
    F -->|"an incoming call to<br/>an agency's number"| M["A call record is made"] --> N
    F -->|"none of ours"| OK
    N -->|"Yes"| OK
    N -->|"No"| U["Its facts are added; the first<br/>or the surest one is kept"]
    U --> DB{"Saved?"}
    DB -->|"No"| R5["500: the carrier<br/>sends it again"]
    DB -->|"Yes"| RE["The dialer reacts"] --> OK
    T --> OK
    G --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class R5 wait
    class S,E,K,F,N,DB ask
```

## What each call event does

| Event | The dialer |
| --- | --- |
| `call.initiated`, incoming | Answers it |
| `call.answered`, outgoing, machine detection off | Puts the agent's SIP leg through |
| `call.answered`, incoming | Rings the first available person's SIP leg, or records a voicemail (today; the standard order is in [how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#5-who-an-incoming-call-rings-d397)) |
| `call.answered`, outgoing, recording on | Plays the notice, then records |
| `call.answered`, incoming, recording on | Plays the notice before anyone is rung, and records once somebody takes the call |
| Machine detection ended: a person | Puts the agent's SIP leg through |
| Machine detection ended: a machine, no voicemail picked | Hangs up |
| Greeting ended, voicemail picked | Plays it, then hangs up |
| `call.transcription` | Keeps the caption line and reads it for signals |
| `call.recording.saved` | Keeps the recording's link, and tells the CRM |
| `call.hangup` on the lead's leg | Settles the call a few seconds later |

Machine detection that is **not sure** puts nobody through and hangs up on nobody: whether the agent should hear it is a question for the
[review](../../../2-work/reviews/to-review.md).

## What a SIP code means for the lead

```mermaid
flowchart LR
    H["Not answered:<br/>the cause and the SIP code"] --> Q{"Which?"}
    Q -->|"404, 410, 484, 604"| D["Disconnected"]
    Q -->|"486, 600"| B["Not available: busy"]
    Q -->|"603, 607, 608"| R["Not available: rejected"]
    Q -->|"5xx"| F["Dead call: the carrier failed"]
    Q -->|"anything else"| N["No answer"]
    D & B & R & F & N --> L["✅ On the lead, with the<br/>code in the call's details"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class Q ask
```

## What has to be set up

| At Telnyx | Setting | For |
| --- | --- | --- |
| A Call Control application, with the webhook address | `TELNYX_CONNECTION_ID` | Calls |
| A **credential SIP connection** | `TELNYX_SIP_CONNECTION_ID` | The browser phone |
| The public key | `TELNYX_PUBLIC_KEY` | Checking webhooks |
| The API key | `TELNYX_API_KEY` | Every request |

Steps: [services/telnyx/README.md](../../../../services/telnyx/README.md). The browser also needs the microphone, which the web app allows,
and a path to `rtc.telnyx.com`, which its security header allows only when calling is set up.

## Later: our own SIP server

Planned, not started ([the messaging plan](../../../2-work/plans/in-depth/messaging-sms-voice.md#carriers-in-order-decided-2026-11-14), stages C to E):
our own telephony (Asterisk or similar), which lets the app talk to our server, our own machine detection, and wholesale SIP carriers.
