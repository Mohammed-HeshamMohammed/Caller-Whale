# Dialing style

Topic 2 of the [calls and texts standard](README.md): how calls are dialed, what starts and stops auto dial, its pace, which lead is next,
how often a lead is called, and what happens when several people answer.

**State:** decided 2026-12-02, not built. Where the code differs today is at the [end](#what-the-code-does-today).

## Words used here

| Word | Means |
| --- | --- |
| **Manual** | The caller presses Call for one lead. |
| **Auto dial** | The next lead is dialed by itself, one at a time. The standard. |
| **Several lines** | 2 or 3 leads of the list are dialed at once for one caller. The first to answer gets the caller. |
| **Predictive** | The system dials ahead, guessing when a caller will be free. |
| **Abandoned call** | A person answered a call of ours and nobody was there to talk. |
| **Cut call** | A call of ours that we ended while it was still ringing, before anybody answered. |
| **Free caller** | On shift, Available, not on a call, and allowed to auto dial. |
| **Managers** | The owner, admins and team leads. A team lead only for their own team. |
| **System admin** | Our own staff role on the platform (D391), not an agency's admin. |

## 1. Four ways to dial (D404)

| Way | Standard | Who can turn it on | Needs first |
| --- | --- | --- | --- |
| Manual | Always there | | The shift on |
| Auto dial, one lead at a time | On | Managers can turn it off per person | [Section 4](#4-starting-stopping-and-a-lost-connection-d407) |
| Several lines, 2 or 3 | Off | Owner and admins, then team leads for their team. Never a caller | [The platform switch](#2-the-platform-switch-d405), machine detection, counting abandoned calls |
| Predictive | Off | The same | The same, **at least 5 callers** on the same list, and several lines proven. Built last |

- Callers, closers and team leads may auto dial.
- Fewer than 5 callers on a predictive list: it uses several lines instead.
- **Both wait for machine detection.** Without it a voicemail would "answer first" and the real person would be dropped. Which detection
  runs where is settled in [topic 3](03-when-someone-answers.md#3-which-detection-d417).

## 2. The platform switch (D405)

Several lines and predictive are built, and shown as **Coming soon**. Each has its own switch, above every agency's:

| Setting | What an agency sees |
| --- | --- |
| **Coming soon** (standard) | It is shown, and cannot be turned on |
| **On** | Its owner and admins can turn it on |
| **Off** | It is not shown |

- Only Caller Whale's owner or a system admin changes it. It is one setting for everyone, and can be opened **for a single agency**, for example to test.
- Turning it off stops new calls of that kind at once. Calls already running finish.
- It stays at Coming soon until the lawyer has answered ([to confirm](#still-to-confirm)).

## 3. Shift, Break and Meeting (D406)

Each person starts and ends their own shift with the **shift indicator**. Managers see it live and keep the history.

```mermaid
flowchart TB
    A["The person starts<br/>their shift"] --> B["Available"]
    B --> C{"What changes?"}
    C -->|"Break"| D["Break: auto dial stops after<br/>the current call. Break time"]
    C -->|"Meeting, by hand or<br/>from the calendar"| E["Meeting: auto dial stops after<br/>the current call. Work time"]
    C -->|"Ends the shift"| F["Off"]
    C -->|"The app stays closed<br/>30 minutes"| G["The shift ends at the last<br/>activity, marked for the manager"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class B good
    class D,E,G wait
    class F stop
    class C ask
```

- **Managers see live:** who is on shift, late or missing. **The history:** start, end, calls, talk time, results, Break, Meeting and idle time.
- **Meeting** is a new status beside Available, Break and Off (amends D152). It counts as work and is shown separately. A manager sets a limit for the
  people under them or leaves it unlimited, and sees the hours calculated.
- **An incoming call during Meeting** goes straight to everyone on the number, as during Break.
- **Manual calls need the shift on too**, but no list.

**Four statuses (D427, built 2026-12-18).** Available is now called **Taking calls**, beside **Break**, **Meeting** and **Off**:

| Status | Rung, and can call? | What the person does |
|---|---|---|
| Taking calls | Yes | Everything |
| Meeting | No | Work time: everything but calls (reports, logs, leads, tasks, messages) |
| Break | No | A "You're on break" screen with "Back to work"; nothing is locked |
| Off | No | The day is over and time stops counting |

- The phone service refuses a call from someone on Break, in a Meeting or Off, with what to do.
- **Switching on its own**, by the agency's rules (Settings → Statuses, owner or admin): Taking calls with nothing done in the app for 5 minutes (0: never) becomes Break, and a person goes Off as their shift ends (after its grace minutes), once, so they can work late.
- **Only time somebody works is counted** (D451, built 2026-12-31):

| What happens | What the person gets | Counted up to |
|---|---|---|
| Nothing done for 5 minutes (no click, key, scroll by hand or call; moving the mouse is nothing) | Break | The last thing they did |
| A Meeting with nothing done for an hour | Break | That hour's end |
| The CRM is closed, asleep, offline or signed out elsewhere for 30 minutes | Off | The last thing they did; in a Meeting, when the CRM was last open |
| A call in progress | Nothing changes | - |

- Whoever comes back finds Break or Off and chooses Taking calls again; it never starts by itself.
- The live board shows each status and for how long; timesheets show Meeting and Break apart.
- The four are the standard: agencies do not rename them or add their own.

## 4. Starting, stopping and a lost connection (D407)

- **To start auto dial:** the shift is on, the voice check has passed ([topic 1](01-how-a-caller-calls.md)) and a list is chosen.
- **The server keeps the queue.** A refresh continues where it was.
- **The app is closed or the connection is lost:** no new call starts. After 20 seconds auto dial is off and the team lead sees it.
- **Break, Meeting or shift off:** it stops after the current call.
- **Who else can stop it, at once:** the team lead for a person, the owner for everyone.

## 5. Pace (D408)

| Part | Standard | Managers can set |
| --- | --- | --- |
| Countdown before the next call, with Pause and Skip | 3 seconds | 0 to 30 |
| Waiting for the result: nothing is dialed until it is saved | 10 minutes, then saved as Reached and the person goes on Break | 1 to 30 minutes |
| After Callback or Transfer | Auto dial pauses | Continue |
| How long a call rings | 25 seconds | 15 to 40 |

The minutes spent waiting for the result are **work time**. Break time starts when they run out. A manager can correct it.

## 6. Which lead is next (D409)

```mermaid
flowchart TB
    A["Auto dial needs a lead"] --> B["Their own leads, then their team's<br/>leads that have no caller"]
    B --> C{"May it be called now?"}
    C -->|"No: blocked, outside hours,<br/>at its limits, not due,<br/>or locked by somebody"| D["Skipped, not failed"]
    C -->|"Yes"| E["Due callbacks, then new leads,<br/>then retries"]
    E --> F["Inside each group:<br/>the priority engine's order"]
    F --> G["Locked on the server<br/>until its result is saved"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class G good
    class D wait
    class C ask
```

- **Order:** due callbacks, then new leads, then retries. A cut call goes first among the retries. Switch: newest first, oldest first, the
  list's order, or **random**. With every choice due callbacks stay first; random only mixes the rest.
- **The priority engine** sorts inside each group by itself. It is built as standard from a dataset the owner has and improves over time. On as
  standard; managers can turn it off or pin a lead to the top. Until it exists, the order above is used without it.
- **Time zones:** leads whose calling hours end soonest come first. Leads outside their hours are skipped.
- **Manual calls follow the hours too:** outside them the call is **blocked**, and the next allowed time is shown.
- **The lock:** from the moment a lead is dialed until its result is saved, nobody else can call it.
- **A lead added or blocked** while dialing is picked up or skipped at the next call.

## 7. How often a lead is called (D410)

| Setting | Standard | The owner can set |
| --- | --- | --- |
| Calls to one lead in 24 hours | 2 | 1 to 3 |
| Calls in total | 6 | 1 to 12 |
| Gap between calls | 4 hours | 1 to 72 hours |
| Voicemail and Not available come back after | 1 day | 1 to 30 days |
| Not interested comes back after | 90 days | 30 to 365 days |
| Not finished waits | 4 hours | 1 to 72 hours |

- The owner sets the agency's values. A team lead can only be **stricter**. Nobody goes past the last column.
- They count for manual and auto dial together. **Auto dial checks the return dates** when it picks a lead.
- **At the total,** the lead leaves the queue and shows as **Tried enough** for the team lead to decide.
- **A lead with several phone numbers:** the best one first, the next one on the next try. All count toward the same limits.
- **A Not finished call** counts if it rang.
- **Why 3 is the most:** some states are reported to cap sales calls on the same subject at 3 in 24 hours (Oklahoma, Maryland and, in most
  sources, Florida). The lawyer confirms.

## 8. Several people answer, and lost calls (D411)

```mermaid
flowchart TB
    A["Several leads ring<br/>for one caller"] --> B["The first to answer<br/>gets the caller"]
    A --> C{"What about<br/>the others?"}
    C -->|"Still ringing"| D["Cut once it has rung<br/>15 seconds. Not finished,<br/>first among the retries"]
    C -->|"Answered too"| E{"Another free<br/>caller?"}
    E -->|"Yes"| F["Goes to that caller"]
    E -->|"No"| G["The message: the agency's name,<br/>a number and an opt-out"]
    G --> H["Counts as abandoned,<br/>Top Priority task"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class B,F good
    class D wait
    class G,H stop
    class C,E ask
```

- **By design no call is lost.** If one is, its **Top Priority** task goes to the own caller, or the team lead if their shift is over. A
  person calls back **by hand**. It skips the gap, but never goes past 3 calls in 24 hours or outside calling hours.
- **A cut call** has no result to save. It counts as a try, and its wait applies. No call is cut before it has rung 15 seconds, as the law
  requires ([topic 3](03-when-someone-answers.md#1-ringing-at-least-15-seconds-d415)).
- **The message** and its opt-out are set in [topic 3](03-when-someone-answers.md#2-the-message-when-nobody-is-free-d416).
- **Abandoned calls:** a warning at 2%. At 3% it drops to one line by itself. Counting them is built before several lines.

## 9. A call comes in while auto dialing (D412)

The incoming call has priority. **No new call starts.** Calls already ringing go on.

```mermaid
flowchart TB
    A["A lead calls in. No new call<br/>is dialed, ours keep ringing"] --> B{"Which comes first?"}
    B -->|"The caller answers<br/>the incoming call"| C{"Another free caller?"}
    C -->|"Yes"| D["Ours keep ringing. A lead who<br/>picks up goes to that caller"]
    C -->|"No"| E["Ours ring at least 15 seconds,<br/>then are cut"]
    B -->|"A lead we dialed<br/>picks up"| F["The caller stays with that lead"]
    F --> G["The incoming call moves to everyone<br/>on the number, then voicemail"]
    B -->|"Neither"| H["Topic 1: after 12 seconds<br/>it rings everyone"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class D,F,G good
    class E wait
    class B,C ask
```

- When the caller stays with the lead who picked up, they still see the incoming call and can hold and answer, as in topic 1.
- This amends D398 for **auto dial**. A single call dialed by hand keeps topic 1's rule: answering drops it, once it has rung 15 seconds (D415).
- **A blocked lead calls in:** the standard stays topic 1's, only the team lead. Managers can instead choose **refused and only logged**
  (amends D399). It never reaches callers or auto dial, and choosing does not lift the block. A blocked lead is never dialed.

## 10. Lines run out (D413)

- With too few lines free, it uses fewer by itself and shows why. The lines kept for incoming calls are never used.
- Example: 3 callers with 3 lines each want 9 calls, but a limit of 10 leaves 8.

| What is reached | Who is told | What they can do |
| --- | --- | --- |
| The agency's own limit | Its owner and management | **Request more lines**, which goes to Caller Whale's owner |
| 80% of the phone company account, then all of it | Caller Whale's owner and the system admins | Meet the phone company to go above level 2 |

## 11. Reminders (D414)

| Who | When |
| --- | --- |
| Caller | 10 minutes before a callback, when it is due, and when a waiting lead can be called again |
| Team lead | A callback 15 minutes overdue, and a daily summary |
| Owner | A daily summary |

Managers adjust the times. Nothing sounds during a live call. D153 stays: an overdue callback stays with its caller, and the team lead can give
it to somebody else.

## 12. The switches

They are on the Calls settings page of [topic 1](01-how-a-caller-calls.md), with the same rules.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Auto dial | On | Off | Person |
| Several lines | Off | 2 or 3 lines, when the platform switch is on | Agency, team |
| Predictive | Off | On, when the platform switch is on | Agency, team |
| Countdown | 3 seconds | 0 to 30 | Agency, team |
| Waiting for the result | 10 minutes | 1 to 30 | Agency, team |
| After Callback or Transfer | Pause | Continue | Agency, team |
| Ring time | 25 seconds | 15 to 40 | Agency, team |
| Order | Callbacks, new, retries | Newest, oldest, the list's order, random | Agency, team |
| Priority engine | On | Off; pin a lead | Agency, team |
| Whose leads | Own, then the team's without a caller | Own only | Agency, team |
| How often a lead is called | [Section 7](#7-how-often-a-lead-is-called-d410) | Inside its ranges | Agency; a team only stricter |
| Meeting limit | Unlimited | Minutes a day | Team, person |
| A blocked lead calls in | Team lead | Adds: refused and only logged | Agency, team |
| Reminder times | [Section 11](#11-reminders-d414) | Other times | Agency, team |

**Not switches:** calling hours, blocked leads, 3 calls in 24 hours, the 3% drop to one line, the lead lock, and the platform switch.

## How we know it works

Each line is a check to pass before this counts as built.

1. Auto dial does not start without the shift, the voice check and a list.
2. Refresh while dialing: the queue continues. Close the app: no new call, off after 20 seconds, the team lead sees it.
3. Break, Meeting and shift off each let the current call finish and dial nothing more.
4. The team lead stops one person; the owner stops everyone.
5. Pause and Skip work in the countdown. No result: nothing is dialed, and after 10 minutes it is Reached and Break starts then.
6. Two people reach the same lead at the same moment: only one call is placed.
7. Outside hours: auto dial skips the lead, a manual call is refused and shows the next allowed time.
8. Voicemail today is not dialed again before its return date.
9. The 3rd call in 24 hours is refused at the standard, and the 4th even when the owner set 3. The 6th try makes it Tried enough.
10. A team lead cannot set a looser limit than the owner's.
11. Coming soon: no agency can turn it on. Opened for one agency: only that one can.
12. Turned off on the platform during calls: no new ones, the live ones finish.
13. Several lines: the first person gets the caller, a voicemail never does.
14. A second person answers: another free caller takes it; with none, the message, the count and the Top Priority task. No call is cut before 15 seconds of ringing.
15. At 3% abandoned it drops to one line by itself.
16. Incoming answered with nobody else free: ours ring at least 15 seconds and are then cut; a lead who picks up before then hears the message. A lead we dialed picks up first: the incoming call moves on.
17. The agency at its limit, and the account at 80%: the right people are told.
18. Nothing sounds during a live call.

## What the code does today

Read on 2026-12-01 and 2026-12-02.

| Part | Today | Task |
| --- | --- | --- |
| Auto dial | One lead at a time; the queue is in the browser (`Work.jsx`), so a refresh loses it | [TEL-16](../../../tasks/engineering/in-depth/calls-and-texts.md) is what is built; no task yet for the standard |
| Countdown | None | No task yet |
| Which leads | Every lead with a phone the person may edit, in the list's order; return dates are not checked | No task yet |
| Ring time | 30 seconds | No task yet |
| Result not saved | The phone service settles the call after 10 minutes from what the phone company said; the person's status does not change | No task yet |
| Callback or Transfer | Auto dial pauses, as decided | |
| Limits | Staff can cap an agency's calls per lead in 24 hours, per day and at once; no total, no gap, and the agency sets none of them | No task yet |
| Status | Available, Break, Off; a live board, shifts and attendance exist; no shift indicator and no Meeting | [CRM-42](../../../tasks/engineering/in-depth/crm-backend.md) |
| A shift left on | Counts up to 12 hours | [CRM-42](../../../tasks/engineering/in-depth/crm-backend.md) |
| Several lines | None | [TEL-25](../../../tasks/engineering/in-depth/calls-and-texts.md), worded to this page |
| Abandoned calls | Not counted | [TEL-44](../../../tasks/engineering/in-depth/calls-and-texts.md) counts one case |
| Machine detection not sure | Connects nobody | [TEL-43](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Predictive, the platform switch, the engine, the lead lock, line alerts, these reminders | Not found, or not checked for this page: look before building | No task yet |

Tasks are written from this page when the owner says to.

## Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| Are several lines and predictive allowed, and with what consent and in which states? | The lawyer | Both stay at Coming soon |
| Over what time are the 2% and 3% counted, and for what: agency, list or number? | The lawyer | Nothing is turned on |
| The 3 calls in 24 hours, by state | The lawyer | 3 is the most |
| May a message play when nobody is free, and what must it say? | The lawyer | Not recorded |
| How level 2's lines are raised | Telnyx (nothing is sent before the owner sees it) | 10 lines for everyone |
| The dataset for the priority engine: what it holds, and where it is | The owner, when it is built | The order without the engine |

**Our reading, to correct if wrong:** a free caller is one of the **same team**, and somebody who may not normally see the lead sees it only until the
result is saved (as in D400).

## What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D279: one lead at a time, never several numbers at once | One at a time is the standard. Several lines and predictive are built as switches, behind the platform switch (D404, D405) |
| D152: available, on a call, break, off | Meeting is added (D406) |
| D226: the team lead's overview shows who is available, on a call or on a break | It also shows who is on shift and who is in a meeting (D406) |
| D398: answering an incoming call drops the outgoing one | During auto dial ours keep ringing for another free caller, and are cut only when nobody is free (D412), and never before 15 seconds of ringing (D415) |
| D399: a blocked lead rings only the team lead, with a switch | Kept, and refused and only logged is one more option (D412) |
