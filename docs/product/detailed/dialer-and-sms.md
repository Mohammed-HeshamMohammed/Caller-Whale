# Dialer and SMS

Calling and texting leads from inside Caller Whale. The main service: the part people pay for.

**State (2026-11-29):** the server side is built and tried end to end with a built-in simulator of Telnyx. It has not made a real
call yet. The CRM's Calls screen still shows its demo; wiring it to the server is the next step. Code: `services/telnyx` (runs as
one program, `dialer-sms`, until it is split into six containers).

## Calls

| Feature | What it does | State |
| --- | --- | --- |
| **Click to call** | The caller clicks a lead and hears them through the computer. Caller Whale always dials its own copy of the lead's number, never one the screen sent. | Built, simulator |
| **Auto dialing** | The next lead is called as soon as the last call is wrapped up. | Built, simulator |
| **Several lines at once** | Dial a few leads together, connect the caller to the first person who answers, keep dropped calls under 3%. | Planned |
| **Answering machine detection** | A machine is hung up on, or a recorded voicemail is left after the beep. | Built, simulator |
| **Voicemail drops** | Record a message once; leave it on any machine in one click. | Built, simulator |
| **Recording** | The owner turns it on for the agency or a team. A spoken notice plays first; the caller can pause it. | Built, simulator |
| **Listen, whisper, take over** | A team lead joins a live call: listen only, speak to the caller only, or take the call. | Built, simulator |
| **Transfer** | The caller passes a live lead to a closer. | Built, simulator |
| **Incoming calls** | A lead calling back rings their agent, then the team's other free agents, then the team leads. Nobody free: voicemail. | Built, simulator |
| **Live captions and suggestions** | The call is written out as it happens; the AI may suggest what to say. See [AI](ai.md). | Built |
| **Status** | Each caller is available, on a break or off. "On a call" is worked out by itself. | Built |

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
| **One thread per lead** | All texts with a lead in one place, with one sender: the lead's agent, unless a team lead takes it over. | Built, simulator |
| **Internal notes** | Notes inside the thread that the lead never sees. | Built, simulator |
| **Unanswered texts** | A reply nobody answers within 15 minutes (the agency sets this) tells the team lead. | Built, simulator |
| **Templates** | Saved texts with the lead's name filled in. | Built, simulator |
| **Scheduled and bulk texts** | Send later, or one text to many leads (team leads and up). | Built, simulator |
| **Opt-out** | "STOP", "leave me alone" or "stop texting me" blocks at once. "Stop" inside a sentence waits for a person. | Built, simulator |
| **Texts in the Inbox** | Texts kept with the team's chats. | Planned |

## Calling rules

| Rule | What it does | State |
| --- | --- | --- |
| **Do-not-call** | A blocked number is never called or texted, for the whole agency. | Works |
| **Consent to text** | Texting needs the lead to have texted first, consent recorded on a call or a form, or consent for the whole list. After 6 months without contact it is asked again. | Built |
| **Contact hours** | Calls and texts only between 8:00 and 21:00 in the agency's time zone, or shorter hours the agency sets. | Built |
| **The lead's own time zone and state rules** | Checked before each call. | Planned |
| **Carrier registration (10DLC)** | Every agency registers its texting brand with the US carriers through Telnyx. Nobody calls until the brand is verified, or texts until the campaign is approved. | Built |
| **Texting standing** | Too many opt-outs or complaints over 30 days: warned, then limited, then suspended. | Built |

## Numbers and budgets

- **Local numbers.** Each team can have its own number; a lead is always called and texted from the number it already knows.
- **Budgets.** Monthly minutes and texts per team, person or client. A call or text is checked before it goes and charged after.
  When one runs out, the person can ask for more. (Billing is built and parked; see [accounts, security and billing](accounts-security-billing.md).)
- **Number health and rotation:** planned.
- **A second carrier (Twilio):** planned. The place for it is kept in the code.

## Diagrams

[A call](../../flow-charts/a-call.md) and [a text](../../flow-charts/a-text.md).
