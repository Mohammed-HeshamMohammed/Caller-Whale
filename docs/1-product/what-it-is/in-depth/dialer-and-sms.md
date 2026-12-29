# Dialer and SMS

Calling and texting leads from inside Caller Whale. The main service: the part people pay for.

**The standard.** How calls work for every agency is being agreed topic by topic in the
[calls and texts standard](../../../2-work/plans/in-depth/calls-and-texts/README.md): [how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md)
[dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md) and [when someone answers](../../../2-work/plans/in-depth/calls-and-texts/03-when-someone-answers.md) are decided. Where this page says "today", the code does it differently, and the
standard is decided, not built.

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
    Decided, not built
      Several lines and predictive, Coming soon
      Incoming order, numbers by area code
    Planned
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

### A lead calls back (the standard, D397 to D400)

Today the code rings one person and then the call ends; the order below is decided, not built.

```mermaid
flowchart TB
    L["A lead calls"] --> B{"A blocked lead?"}
    B -->|"Yes"| M["Rings only the team lead,<br/>with a warning"]
    B -->|"No"| A{"Their own caller?"}
    A -->|"Free or auto dialing"| R["Rings them alone,<br/>12 seconds"]
    A -->|"On a call"| E["Shown to them and everyone<br/>on the number, 20 seconds"]
    A -->|"Break, Off or closed"| E
    R -->|"Not taken"| E
    R -->|"Answered"| T["✅ They talk"]
    E --> P{"Does anybody take it?"}
    P -->|"Yes: the first to connect"| T
    P -->|"No"| V["Voicemail, and a callback<br/>task within the hour"]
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
    class A,B,P ask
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
| **Auto dialing** | Today: the next lead is called as soon as the last call is wrapped up, from a queue kept in the browser. The standard: it starts with the shift on, the voice check passed and a list; the server keeps the queue; a 3 second countdown, 25 seconds of ringing, due callbacks first, and at most 2 calls a lead in 24 hours ([dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)). | Built, simulator, to review; the standard is decided, not built |
| **Several lines at once** | Dial 2 or 3 leads together and connect the caller to the first person who answers; predictive dialing for teams of at least 5. Switches the owner, admins and team leads turn on, never callers. Both stay **Coming soon** for everyone until the lawyer has answered. | Decided, not built |
| **Answering machine detection** | A machine is hung up on, or a recorded voicemail is left after the beep. Caller Whale's owner picks the detection for every agency: the server's setting (Telnyx standard unless changed), Telnyx standard, Telnyx premium, **our own detector** (our speech engine listens for what voicemails say and for the beep; the caller is connected at once) or off. The standard: premium on several lines and predictive, standard on one-line auto dial, none on manual calls ([when someone answers](../../../2-work/plans/in-depth/calls-and-texts/03-when-someone-answers.md)). | Built, simulator, to review; our own detector not yet proven on real calls |
| **Voicemail drops** | Record a message once; leave it on any machine in one click. The standard: a default message per list, played by itself after the beep, at most once a week per lead. Behind a platform switch at **Coming soon** until the lawyer answers. | Built, simulator, to review; Coming soon |
| **Recording** | The owner turns it on for the agency or a team. A spoken notice plays first; the caller can pause it. | Built, simulator, to review |
| **Listen, whisper, take over** | A team lead joins a live call: listen only, speak to the caller only, or take the call. | Built, simulator, to review |
| **Transfer** | The caller passes a live lead to a closer. | Built, simulator, to review |
| **Incoming calls** | Today: a lead calling back rings one person, then the call ends. The standard: their own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task ([the chart above](#a-lead-calls-back-the-standard-d397-to-d400)). | Built, simulator, to review; the standard is decided, not built |
| **Live captions and suggestions** | The call is written out as it happens, on Caller Whale's own speech engine, with a translation if wanted; captions can be tried without a call. The AI may suggest what to say. See [AI](ai.md). | Built, to review |
| **Status** | Taking calls, Break, Meeting or Off; only Taking calls is rung or can call. "On a call" is worked out by itself. Managers see each status live ([D427](../../../2-work/plans/in-depth/all-in-one.md)). | Built, to review |

### Calling from the CRM

| Part | What it does | State |
| --- | --- | --- |
| **Calls screen** | Places the call through the dialer when the build knows the dialer's address (`VITE_CALLERWHALE_DIALER_URL`), follows it once a second, and saves the result on the dialer, so it is logged once. A number that is not a lead can be called from the dial pad once a manager turns it on (Settings, Workspace, Dial pad: everyone, a team, or themselves); it is off to begin with. The sample workspace stays a demo. The card says whether it is a real call or practice mode. A call is found and checked in a moment also in an agency with hundreds of thousands of leads. A caller who closes a call the dialer already logged gets no error, and "Do not call" is kept however late it is said. | Built, to review |
| **Phone panel** | Not for clients. The status is set in the menu under your picture, and a dot on the picture shows it. The panel appears for an incoming call, a call in progress (with mute and hang up) and its wrap-up. "Practice mode" while the phone service simulates. | Built, to review; needs its own address (`VITE_CALLERWHALE_PHONE_URL`), until then it says calling is not connected yet |
| **Call button** | On each lead, calls through the phone panel. | Built, to review; same address |
| **Live board** | On the Team page, for managers: each person's status, today's calls and reached, live calls with Listen, Whisper and Take over. | Built, to review; same address |
| **Caller's audio** | When a person answers an outgoing call, the caller's browser phone is joined to it. Until then the CRM plays the ring itself, so a message from the phone company (a phone that is switched off) is not heard. Before anything is dialed the microphone and the browser phone are checked, and a call the caller could not talk on is not placed. **Check sound** on the dial pad shows the microphone moving, plays a ring and chooses the microphone and headphones for that computer. | Built, to review |
| **Option B** | A demo shortcut: the browser itself calls one of the team's own phones through a Telnyx trial account. Only numbers listed when the app is built. | Built, to review |

The two ways use different settings and different code (`calling.ts` and `remote/phone.ts`). Decided: both screens stay, with one
phone underneath, and a person's calls are active in one place at a time
([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#1-one-person-one-active-place-d393)). Not built: nothing yet stops the same
call being placed twice after a lost answer or from two tabs.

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
| **Texts in the Inbox** | Read and answered beside the team's chats and beside a call, with the reason when a text may not go. | Built, simulator, to review |
| **Texts from unknown numbers** | Shown in the Inbox to whoever answers that number and those above them, and made a lead there before anyone texts back ([CRM](crm.md)). | Built, simulator, to review |

## Calling rules

| Rule | What it does | State |
| --- | --- | --- |
| **Do-not-call** | A blocked number is never called or texted, for the whole agency. | In progress |
| **Consent to text** | Texting needs the lead to have texted first, consent recorded on a call or a form, or consent for the whole list. After 6 months without contact it is asked again. | Built, to review |
| **Contact hours** | Calls and texts only between 8:00 and 21:00, or shorter hours the agency sets. | Built, to review |
| **The lead's own time zone** | The hours are counted in the lead's time, from the number's area code. An area code in two time zones must fit both; an unknown one uses the agency's. It goes by the number, not by where the person lives. | Built, to review |
| **Calling rules by area code** | Staff enter hours, days and calls in a day for an area code, and texts too if wanted. The list is empty until someone enters the lawyer's. | Built, to review |
| **Other countries** | Numbers outside the US and Canada, and Caribbean and premium codes, are never called or texted unless opened (`TELNYX_ALLOWED_PREFIXES`), by place or one whole number at a time. A whole number opened outside the US and Canada has no calling hours. A call outside them ends after 30 minutes. | Built, to review |
| **Texts that may not go out** | A public link shortener, a topic carriers refuse, or a request for secrets stops the text. | Built, to review |
| **Stops and caps by staff** | Staff can stop one agency's calls or texts, or cap its calls per lead, per day and at once. The owner is told. | Built, to review |
| **How often a lead is called** | At most 2 calls in 24 hours, 6 in total, 4 hours apart; then the lead is Tried enough. The owner adjusts these inside fixed ranges (3 in 24 hours is the most), team leads only stricter ([dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md#7-how-often-a-lead-is-called-d410)). | Decided, not built |
| **Lines** | Each agency has a stated limit of lines at once, set by Caller Whale and split between its teams; 20% of it, at least one line, is kept for incoming calls ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#9-lines-d401)). | Decided, not built |
| **Carrier registration (10DLC)** | Every agency registers with the US carriers through Telnyx before it texts, under Settings → Carrier registration: as a company (EIN), or as an individual with one number who can become a company later. Calls do not wait for it. | Built, to review |
| **Texting standing** | Too many opt-outs or complaints over 30 days: warned, then limited, then suspended. | Built, to review |

## Numbers and budgets

- **Local numbers.** A number belongs to the agency and is open to everyone or given to people or a team. A new lead is called from the
  caller's closest number (same area code, city, state, then the default); after that a lead is always called and texted from the number
  it already knows ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#4-which-number-a-call-goes-out-from-d395-d396)). Today one
  person has a number, plus optionally a team.
- **Budgets.** Monthly minutes and texts per team, person or client. A call or text is checked before it goes and charged after.
  When one runs out, the person can ask for more. (Billing is built and parked, and needs work and review; see [accounts, security and billing](accounts-security-billing.md).)
- **Number health and rotation:** planned.
- **A second carrier (Twilio):** planned. The place for it is kept in the code.

## Diagrams

[A call](../../flow-charts/in-depth/a-call.md), [SIP and the browser phone](../../flow-charts/in-depth/sip-and-the-browser-phone.md) and [a text](../../flow-charts/in-depth/a-text.md).
