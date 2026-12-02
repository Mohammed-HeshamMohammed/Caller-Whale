# When someone answers

Topic 3 of the [calls and texts standard](README.md): telling a person from a machine, what happens in the first seconds, special
answers, voicemail drops, and how abandoned calls are counted. It also corrects two rules of [topic 2](02-dialing-style.md).

**State:** decided 2026-12-02, not built. Where the code differs today is at the [end](#what-the-code-does-today).

This is not legal advice. The rules quoted are the US federal ones (47 CFR 64.1200); the lawyer confirms them and the states.

## Words used here

| Word | Means |
| --- | --- |
| **Machine detection** | Listening to the first seconds of an answer to tell a person from an answering machine. |
| **Standard, premium, our own** | The phone company's two kinds of detection, and the one we build on our own server later ([TEL-41](../../../tasks/engineering/in-depth/calls-and-texts.md)). Premium costs about $0.0065 a call against $0.002, listens longer and knows iPhone call screening. |
| **Greeting** | The first words of whoever answers, "Hello?" or a voicemail message. |
| **Abandoned call** | A person answered a call of ours and no caller was connected within 2 seconds of the end of their greeting. |
| **The message** | What a person hears when nobody is free: who called, a number to call back, and a way to opt out on the spot. |
| **Voicemail drop** | A recorded message of ours left on an answering machine after the beep. |
| **Ringless voicemail** | A message put straight into a voicemail box without the phone ringing. |
| **Free caller** | As in topic 2: on shift, Available, not on a call, allowed to auto dial, in the same team. |

## 1. Ringing at least 15 seconds (D415)

The law says a sales call must ring **at least 15 seconds or 4 rings** before we hang up. Other dialers enforce it the same way: 8x8 and
Cisco's outbound dialer both require a ring time of at least 15 seconds, and ReadyMode slows its dialing by itself to stay under the
abandoned limit.

- **No call of ours is cut before it has rung 15 seconds.** This corrects topic 2, which cut ringing calls at once when the caller was
  taken (D411) or answered an incoming call with nobody else free (D412).
- **Whoever answers in those 15 seconds** goes to a free caller. With none free, they hear [the message](#2-the-message-when-nobody-is-free-d416)
  and it counts as abandoned, with topic 2's Top Priority task.
- **After 15 seconds** a call still ringing can be cut. It is Not finished, first among the retries, as in topic 2.
- **The ring time switch** (topic 2, 25 seconds, 15 to 40) never goes below 15.
- **Dialing slows by itself** as the abandoned count rises: fewer lines at once before topic 2's warning at 2%, one line at 3%.

```mermaid
flowchart TB
    A["Our call is ringing"] --> B{"Answered?"}
    B -->|"Not yet, under 15 seconds"| A
    B -->|"Not yet, 15 seconds or more,<br/>and we need the line"| C["Cut. Not finished,<br/>first among the retries"]
    B -->|"Yes"| D{"A free caller?"}
    D -->|"Yes"| E["Connected within<br/>2 seconds"]
    D -->|"No"| F["The message,<br/>counts as abandoned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E good
    class C wait
    class F stop
    class B,D ask
```

## 2. The message when nobody is free (D416)

The law requires it whenever a person answers and no caller is connected within 2 seconds. It is a legal rule, so it is **not a switch**.

- **It plays within 2 seconds** of the end of their greeting.
- **It says only:** that it was a sales call, the agency's name, a number they can call back to be put on the do-not-call list, and how to
  opt out now. No selling.
- **The opt-out works on the spot.** The agency chooses how:

| Way | What the person does |
| --- | --- |
| **Press 9** (standard) | Presses 9 during the message |
| **Say "stop"** | Says it, for people who cannot press a key |

- An opt-out blocks the number at once, as a do-not-call request.
- **The wording** is the same for every agency, with its name and number filled in. The lawyer checks it before it is recorded.

## 3. Which detection (D417)

| Engine | Cost to us | When |
| --- | --- | --- |
| Standard | About $0.002 a call | Today |
| Premium | About $0.0065 a call | When the phone company account is live |
| Our own | Our server's cost | When our own SIP server is built ([TEL-41](../../../tasks/engineering/in-depth/calls-and-texts.md)) |

- **Caller Whale's owner or a system admin** picks which engines are used, for everyone or for a single agency.
- **Detection is included in every plan.** Agencies never pay extra for it, as with other dialers.

## 4. Where detection runs (D418)

So it costs only where it matters, the standard is:

| Way of dialing | Detection | Why |
| --- | --- | --- |
| Several lines and predictive | **Premium** | A wrong guess there gives a voicemail the caller and drops a real person |
| Auto dial, one lead | **Standard** | Cheaper; the caller waits on the line anyway |
| Manual | **None** | The caller hears everything and decides |

- **The agency can turn detection on or off for each way of dialing.** Which engine runs stays the platform's choice (section 3).
- Several lines and predictive need it to work well; with it off, machines reach the callers more often.

## 5. The first seconds (D419)

```mermaid
flowchart TB
    A["Somebody answers"] --> B{"What does<br/>detection say?"}
    B -->|"A person"| C{"A free caller?"}
    B -->|"Not sure"| C
    B -->|"Still listening<br/>at 2 seconds"| C
    B -->|"A machine"| M["Section 7: voicemail"]
    C -->|"Yes"| D{"Their phone picks<br/>up in 2 seconds?"}
    C -->|"No"| F["The message,<br/>counts as abandoned"]
    D -->|"Yes"| E["✅ Connected"]
    D -->|"No"| G{"Another free caller?"}
    G -->|"Yes"| E
    G -->|"No"| F
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E good
    class M wait
    class F stop
    class B,C,D,G ask
```

- **Connect at 2 seconds:** if detection has not decided after 2 seconds and a caller is free, the caller is connected and hears the rest.
  Managers can turn this off; then detection may take longer, and each person who waits more than 2 seconds counts toward the 3%. The
  screen says so beside the switch.
- **Not sure:** the caller is connected.
- **The caller's phone does not pick up within 2 seconds:** the next free caller gets it, else the message. This is the standard, not a switch.

## 6. When detection is wrong (D420)

| Mistake | What happens |
| --- | --- |
| **It said machine, but it was a person** | The caller never heard them. When the lead is called again and says so, the caller marks **"Was a person"**. Managers see the rate per agency. |
| **It said person, but it is a machine** | The caller presses **"It's a voicemail"**: the call ends, or the voicemail drop plays and the caller moves on. |

## 7. Special answers (D421)

| Answer | What happens | Switch |
| --- | --- | --- |
| **iPhone call screening** ("Who is calling?") | The caller is connected and says who is calling | The agency can choose a **recorded name** instead. It is a recorded voice on a sales call, so it stays off until the lawyer answers |
| **A phone menu** ("Press 1...") | The caller is connected and gets a keypad | |
| **Silence** | The caller is connected for 5 seconds, then decides. Automatic suggestions help, such as "say hello again" or "probably a dead line, hang up" | |
| **Fax** | Hang up; the result is Wrong number, as today | |
| **A machine** | Hang up, or the voicemail drop (section 9) | |

## 8. Recording and detection (D422)

Recording itself is topic 8; here only when it starts.

| Option | What happens |
| --- | --- |
| **From the answer** (standard, as today) | The notice plays to whoever answers, a voicemail included, and the whole call is recorded. Some agencies need it all |
| **Only once a person is detected** | Nothing is played or recorded until detection says person |

The agency chooses. The notice's wording per state is still the lawyer's (D276).

## 9. Voicemail drops (D423)

- **A main feature, and built,** but behind a **platform switch** like topic 2's: Coming soon (standard), On or Off, changed only by Caller
  Whale's owner or a system admin, for everyone or for a single agency.
- **Why it waits:** the law wants written consent for recorded sales messages, and the FCC treats messages left in a voicemail box as calls.
  It stays at Coming soon until the lawyer answers. Later it may be **only for leads with written consent**.
- **The pricing page** shows it as coming soon (done 2026-12-02).
- **Ringless voicemail:** never.
- **A caller speaking live after the beep** is always allowed. It is not a recording.

## 10. How a drop works (D424)

```mermaid
flowchart TB
    A["Before dialing: the list's<br/>default message is chosen"] --> B["A machine answers"]
    B --> C{"Beep before or after<br/>detection ends?"}
    C -->|"After"| D["Waits for the beep"]
    C -->|"Before"| E["Plays at once"]
    D --> F["The message plays by itself,<br/>up to 30 seconds"]
    E --> F
    B --> G["The caller moves<br/>to the next call"]
    F --> H["✅ Voicemail saved,<br/>with the message"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class H good
    class C ask
```

- **Who records them:** the owner, admins and team leads, per team or client (D278). A switch lets callers record their own, approved by the
  team lead.
- **When it is picked:** each list has a **default message**, chosen before dialing because the phone company needs it then. The caller can
  change it with one click during the call. This amends D278, which said it is picked on reaching the voicemail.
- **How it plays:** after the beep, by itself, while the caller goes on. At most 30 seconds. It works whether the beep comes before or after
  detection ends.
- **How often:** one drop per lead in 7 days, 3 in total. The owner can only lower these.

## 11. Results and counts (D425)

- **Result:** Voicemail is saved by itself, with or without a message. The caller does not wait. The lead comes back on topic 2's dates.
- **Every answer is kept:** person, machine, not sure, silence, fax, and the time to connect. Managers see the rates per list and per number,
  which also shows a number being labeled as spam.
- **The 3%:** the law counts per campaign over 30 days, out of calls answered by a person. We count **per list and per agency** over 30 days,
  and act on whichever is worse: the warning at 2%, one line at 3% (topic 2).

## 12. The switches

They are on the Calls settings page of [topic 1](01-how-a-caller-calls.md), with the same rules.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Opt-out in the message | Press 9 | Say "stop" | Agency |
| Detection, per way of dialing | Section 4 | On or off for each | Agency, team |
| Connect at 2 seconds | On | Off | Agency, team |
| iPhone call screening | The caller speaks | A recorded name, once the lawyer allows it | Agency |
| When recording starts | From the answer | Once a person is detected | Agency, team |
| Who records voicemail messages | Owner, admins, team leads | Callers too, approved by the team lead | Agency, team |
| Default voicemail message | None | One per list | List |
| Voicemail drops per lead | 1 in 7 days, 3 in total | Only lower | Agency |

**Platform switches**, Caller Whale's owner or a system admin only: which detection engines run, and voicemail drops (Coming soon).

**Not switches:** the 15 seconds of ringing, the message and its content, connecting within 2 seconds when someone is free, and never
ringless voicemail.

## How we know it works

Each line is a check to pass before this counts as built.

1. No call of ours is cut before 15 seconds of ringing, in any way of dialing, also when an incoming call is answered.
2. The ring time cannot be set below 15 seconds.
3. A person answers with nobody free: the message starts within 2 seconds of their greeting and says only what section 2 lists.
4. Pressing 9, or saying "stop" when the agency chose it, blocks the number at once.
5. Premium runs on several lines, standard on one-line auto dial, none on manual calls, unless the agency changed it.
6. The platform admin switches an agency to another engine: only that agency changes.
7. Still listening at 2 seconds with a caller free: the caller is connected. Not sure: the caller is connected.
8. The caller's phone does not pick up in 2 seconds: the next free caller gets it, else the message.
9. "Was a person" and "It's a voicemail" work and are counted.
10. iPhone screening, a phone menu and silence connect the caller; a fax hangs up as Wrong number.
11. Recording from the answer and only once a person is detected both work.
12. Voicemail drops at Coming soon: no agency can use them. Opened for one agency: only that one can.
13. A drop plays after the beep in both orders, is cut at 30 seconds, and the caller is already on the next call.
14. A second drop within 7 days, or a fourth in total, is refused.
15. The abandoned rate per list and per agency matches the calls; the worse one triggers the warning and the drop to one line.

## What the code does today

Read on 2026-12-02.

| Part | Today | Task |
| --- | --- | --- |
| Ringing calls | Topic 2's cutting is not built; nothing enforces 15 seconds | [TEL-25](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Detection | Telnyx standard, on for every call unless the app turns it off (`TELNYX_AMD`, "detect") | [TEL-17](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Not sure, silence | Nobody is connected; silence is Dead call | [TEL-43](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Caller's phone does not pick up | Not handled | [TEL-44](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| The message | None | No task yet |
| Fax | Hang up, Wrong number, as decided | |
| Recording notice | Plays on answer, before detection, as the standard | |
| Voicemail drop | Plays only when the greeting ends after detection said machine; a beep before that never drops. Picked before dialing | [TEL-17](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Our own detection | None | [TEL-41](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Platform switch, opt-out, "Was a person", counting per list | Not found, or not checked for this page: look before building | No task yet |

Tasks are written from this page when the owner says to.

## Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| May voicemail drops be used, and with what consent? | The lawyer | Coming soon |
| The message's wording, and is saying "stop" enough as the opt-out? | The lawyer | Not recorded |
| May a recorded name answer iPhone call screening? | The lawyer | Off |
| Is a 2026 FCC notice asking whether the 3% and the 15 seconds still make sense? Found only in a secondary source | The lawyer | The rules as they stand |
| The states' own rules on ringing, abandoned calls and recorded messages | The lawyer | The federal rules |

## What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D398: answering an incoming call drops our call still ringing | Dropped only once it has rung 15 seconds; a lead who picks up before then hears the message (D415) |
| D411: calls still ringing are cut when the first person answers | Cut only after 15 seconds; the message gets an opt-out (D415, D416) |
| D412: ours are cut when nobody else is free | Cut only after 15 seconds; whoever answers before then hears the message (D415) |
| D278: an agent picks a voicemail message on reaching a voicemail | A default per list, chosen before dialing and changed in one click; drops behind a platform switch (D423, D424) |
| Topic 2 §1: where detection runs is settled in topic 3 | Sections 3 and 4 |
