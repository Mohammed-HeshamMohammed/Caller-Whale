# Dialer and SMS

Calling and texting leads from inside Caller Whale. The main service: the part people pay for.

**State:** the server side is built and tried end to end with a built-in simulator of Telnyx, and still needs work and review. It has not made a real
call to a lead. The CRM has two ways to call it, the Calls screen and the phone panel ([below](#calling-from-the-crm)), both built and neither reviewed. Code: `services/telnyx` (runs as
one program, `dialer-sms`, until it is split into six containers).

## In pictures

### Where it stands

```mermaid
mindmap
  root((Calls and texts))
    Built, tried with the simulator, to review
      Click to call, auto dialing
      Machine detection, voicemail drops
      Recording
      Listen, whisper, take over, transfer
      Incoming calls
      SIP logins, legs and codes
      Texts, threads, templates
    Built, to review
      Captions and suggestions
      Consent, contact hours
      The lead's time zone
      Texts that may not go out
      Phone panel, Call button, live board
      Calling rules by area code
      Carrier registration
    In progress
      Do-not-call
    Planned
      Several lines at once
      Number health, a second carrier
```

### After a call: what the carrier says

```mermaid
flowchart TB
    C["The call ended"] --> A{"What does the<br/>carrier say?"}
    A -->|"A person answered"| P{"Did the caller<br/>pick a result?"}
    P -->|"Yes"| P2["What they picked"]
    P -->|"Not in 10 minutes"| P3["Reached, or Dead call<br/>if it dropped"]
    A -->|"Answering machine"| M2["Voicemail"]
    A -->|"Fax"| W2["Wrong number"]
    A -->|"Silence, or it failed"| DC["Dead call"]
    A -->|"Rang out"| N2["No answer"]
    A -->|"Busy, rejected"| B2["Not available"]
    A -->|"Not in service"| D2["Disconnected"]
    A -->|"Passed to a closer<br/>who answered"| T2["Transfer"]
    P2 & P3 & M2 & W2 & DC & N2 & B2 & D2 & T2 --> L["✅ Logged on the lead, once"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class A,P ask
```

### A lead calls back

```mermaid
flowchart TB
    L["A lead calls"] --> A{"Their own agent<br/>available?"}
    A -->|"Yes"| R["Rings that one person"]
    A -->|"No"| B{"Another agent of<br/>the team?"}
    B -->|"Yes"| R
    B -->|"No"| C{"A team lead<br/>or deputy?"}
    C -->|"Yes"| R
    C -->|"No"| V["Voicemail"]
    R --> P{"Picked up?"}
    P -->|"Yes"| T["✅ They talk"]
    P -->|"No"| M["The call ends: nobody<br/>else is rung yet"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class V wait
    class M stop
    class A,B,C,P ask
```

### Texting standing, over 30 days

```mermaid
flowchart TB
    OK["In good standing"] -->|"too many opt-outs<br/>or complaints"| W["Warned"]
    W -->|"more"| L["Limited"]
    L -->|"more"| S["❌ Suspended"]
    W -->|"7 calm days"| OK
    L -->|"7 calm days"| OK
    S -->|"staff review ends it"| OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W,L wait
    class S stop
```

## Calls

| Feature | What it does | State |
| --- | --- | --- |
| **Click to call** | The caller clicks a lead and hears them through the computer. Caller Whale always dials its own copy of the lead's number, never one the screen sent. | Built, simulator, to review |
| **Auto dialing** | The next lead is called as soon as the last call is wrapped up. | Built, simulator, to review |
| **Several lines at once** | Dial a few leads together, connect the caller to the first person who answers, keep dropped calls under 3%. | Planned |
| **Answering machine detection** | A machine is hung up on, or a recorded voicemail is left after the beep. | Built, simulator, to review |
| **Voicemail drops** | Record a message once; leave it on any machine in one click. | Built, simulator, to review |
| **Recording** | The owner turns it on for the agency or a team. A spoken notice plays first; the caller can pause it. | Built, simulator, to review |
| **Listen, whisper, take over** | A team lead joins a live call: listen only, speak to the caller only, or take the call. | Built, simulator, to review |
| **Transfer** | The caller passes a live lead to a closer. | Built, simulator, to review |
| **Incoming calls** | A lead calling back rings their agent, then the team's other free agents, then the team leads. Nobody free: voicemail. | Built, simulator, to review |
| **Live captions and suggestions** | The call is written out as it happens; the AI may suggest what to say. See [AI](ai.md). | Built, to review |
| **Status** | Each caller is available, on a break or off. "On a call" is worked out by itself. | Built, to review |

### Calling from the CRM

| Part | What it does | State |
| --- | --- | --- |
| **Calls screen** | Places the call through the dialer when the build knows the dialer's address (`VITE_CALLERWHALE_DIALER_URL`), follows it once a second, and saves the result on the dialer, so it is logged once. The sample workspace and numbers that are not a lead stay a demo. | Built, to review |
| **Phone panel** | On every page, not for clients: status (Available, Break, Off), the browser phone, the call with mute and hang up, incoming calls, and the wrap-up. "Practice mode" while the phone service simulates. | Built, to review; needs its own address (`VITE_CALLERWHALE_PHONE_URL`), until then it says calling is not connected yet |
| **Call button** | On each lead, calls through the phone panel. | Built, to review; same address |
| **Live board** | On the Team page, for managers: each person's status, today's calls and reached, live calls with Listen, Whisper and Take over. | Built, to review; same address |
| **Caller's audio** | When a person answers an outgoing call, the caller's browser phone is joined to it. | Built, to review |
| **Option B** | A demo shortcut: the browser itself calls one of the team's own phones through a Telnyx trial account. Only numbers listed when the app is built. | Built, to review |

The two ways use different settings and different code (`calling.ts` and `remote/phone.ts`). Whether they become one is a question
for the [review](../../../2-work/reviews/to-review.md). Nothing yet stops the same call being placed twice after a lost answer or
from two tabs.

### SIP and the browser phone

| Part | What it does | State |
| --- | --- | --- |
| **SIP login** | Each person gets one at Telnyx, made the first time their phone starts. The browser gets only a short-lived token, never the account key. | Built, simulator, to review; live needs the SIP connection |
| **Browser phone** | Signs in to Telnyx and carries the voice straight to it. It has no reconnect of its own: when the connection closes it is off until started again. | Built, to review; never had real voice |
| **SIP legs** | The agent, a closer and a team lead each join a call on their own leg. | Built, simulator, to review |
| **Transfer** | To a phone number or a SIP address. | Built, simulator, to review; the target is not limited |
| **SIP codes** | Busy, rejected, not in service and carrier failures become results on the lead. | Built, simulator, to review |
| **Webhook handler** | Checks each message's signature and age, keeps each event once, and reacts to it. | Built, simulator, to review |
| **Our own SIP server, wholesale carriers** | Asterisk or similar, our own machine detection, cheapest route first. | Planned |

Every step, leg and code: [SIP and the browser phone](../../flow-charts/in-depth/sip-and-the-browser-phone.md).

### What happens after a call

A few seconds after hang-up, Caller Whale decides the result from everything the carrier said, and the caller picks the rest
(reached, not interested, call back, do not call, transfer...) in one click. The call is then saved on the lead exactly as if it
had been logged by hand: stage, next step, callback task, do-not-call, the team's numbers.

| What the carrier says | Result on the lead |
| --- | --- |
| A person answered | What the caller picked |
| Answering machine | Voicemail |
| Rang out, no answer | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer |

## Texts

| Feature | What it does | State |
| --- | --- | --- |
| **One thread per lead** | All texts with a lead in one place, with one sender: the lead's agent, unless a team lead takes it over. | Built, simulator, to review |
| **Internal notes** | Notes inside the thread that the lead never sees. | Built, simulator, to review |
| **Unanswered texts** | A reply nobody answers within 15 minutes (the agency sets this) tells the team lead. | Built, simulator, to review |
| **Templates** | Saved texts with the lead's name filled in. | Built, simulator, to review |
| **Scheduled and bulk texts** | Send later, or one text to many leads (team leads and up). | Built, simulator, to review |
| **Opt-out** | "STOP", "leave me alone" or "stop texting me" blocks at once. "Stop" inside a sentence waits for a person. | Built, simulator, to review |
| **Texts in the Inbox** | Texts kept with the team's chats. | Planned |

## Calling rules

| Rule | What it does | State |
| --- | --- | --- |
| **Do-not-call** | A blocked number is never called or texted, for the whole agency. | In progress |
| **Consent to text** | Texting needs the lead to have texted first, consent recorded on a call or a form, or consent for the whole list. After 6 months without contact it is asked again. | Built, to review |
| **Contact hours** | Calls and texts only between 8:00 and 21:00, or shorter hours the agency sets. | Built, to review |
| **The lead's own time zone** | The hours are counted in the lead's time, from the number's area code. An area code in two time zones must fit both; an unknown one uses the agency's. It goes by the number, not by where the person lives. | Built, to review |
| **Calling rules by area code** | Staff enter hours, days and calls in a day for an area code, and texts too if wanted. The list is empty until someone enters the lawyer's. | Built, to review |
| **Other countries** | Numbers outside the US and Canada, and Caribbean and premium codes, are never called or texted unless opened (`TELNYX_ALLOWED_PREFIXES`). | Built, to review |
| **Texts that may not go out** | A public link shortener, a topic carriers refuse, or a request for secrets stops the text. | Built, to review |
| **Stops and caps by staff** | Staff can stop one agency's calls or texts, or cap its calls per lead, per day and at once. The owner is told. | Built, to review |
| **Carrier registration (10DLC)** | Every agency registers its texting brand with the US carriers through Telnyx. Nobody calls until the brand is verified, or texts until the campaign is approved. | Built, to review |
| **Texting standing** | Too many opt-outs or complaints over 30 days: warned, then limited, then suspended. | Built, to review |

## Numbers and budgets

- **Local numbers.** Each team can have its own number; a lead is always called and texted from the number it already knows.
- **Budgets.** Monthly minutes and texts per team, person or client. A call or text is checked before it goes and charged after.
  When one runs out, the person can ask for more. (Billing is built and parked, and needs work and review; see [accounts, security and billing](accounts-security-billing.md).)
- **Number health and rotation:** planned.
- **A second carrier (Twilio):** planned. The place for it is kept in the code.

## Diagrams

[A call](../../flow-charts/in-depth/a-call.md), [SIP and the browser phone](../../flow-charts/in-depth/sip-and-the-browser-phone.md) and [a text](../../flow-charts/in-depth/a-text.md).
