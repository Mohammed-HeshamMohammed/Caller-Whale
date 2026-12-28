# How a caller calls

Topic 1 of the [calls and texts standard](README.md): where a person calls from, which number they use, who an incoming call rings, and
what happens after somebody takes it.

**State:** decided 2026-12-01, not built. Where the code differs today is at the [end](#what-the-code-does-today).

## Words used here

| Word | Means |
| --- | --- |
| **Own caller** | The person the lead is assigned to. After a handoff to a closer, that is the closer. |
| **Everyone on the number** | The people the number is assigned to, or the whole agency when it is open to everyone. Only those with calls active, and not on Break or Off. |
| **Known number** | The agency's number this lead last talked or texted with. |
| **Active place** | The one app (web, desktop or phone) where a person's calls work right now. |
| **Managers** | The owner, admins and team leads. A team lead only for their own team. |
| **Line** | One of the calls that can run at the same time on our phone company account. |

## 1. One person, one active place (D393)

- Both calling screens stay, the Calls screen and the phone panel, with **one phone underneath**.
- A person's calls are active in **one place only**. Other open places can only show that someone is calling; they cannot answer.
- **Take calls here** moves calls to another place and turns the old one off. It is blocked during a call.
- If the active place is closed, the person counts as unavailable. Their phone's notification still shows **Take calls here**; pressing it
  while the call rings lets them answer.
- One call at a time per person. A second one can only wait on hold ([section 6](#6-a-call-comes-in-while-they-are-dialing-or-talking-d398)).
- The place that started or answered a call is the **only one that controls it**: hang up, mute, hold, transfer, result.
- **Refresh or lost connection:** the app reconnects to the same call within 20 seconds. After that the lead hears a short message and the
  server ends the call. Once it has ended, the result can be saved from any place.

```mermaid
flowchart TB
    A["Calls are active<br/>in one place"] --> B{"What happens?"}
    B -->|"Take calls here<br/>is pressed elsewhere"| C{"On a call now?"}
    C -->|"Yes"| D["Blocked until<br/>the call ends"]
    C -->|"No"| E["The new place is active,<br/>the old one is off"]
    B -->|"The connection drops<br/>during a call"| F{"Back within<br/>20 seconds?"}
    F -->|"Yes"| G["The same call goes on"]
    F -->|"No"| H["Short message,<br/>the server ends the call"]
    H --> I["The result can be saved<br/>from any place"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class E,G,I good
    class H stop
    class D wait
    class B,C,F ask
```

## 2. Microphone and voice quality (D394)

- **When:** as soon as the shift indicator is turned on, and again **every time the headset or the active place changes**. The connection is
  watched during calls.
- **No microphone:** calling is blocked before anything is dialed, and the screen says why.
  Built (December 2026): each call checks the microphone and the browser phone first, and the dial pad has a sound check. Not built yet: the
  check when the shift starts, and the warnings for weak sound below.
- **Weak voice or internet:** a warning, not a block. The owner can make it a block.

| Measured | Warns when |
| --- | --- |
| Sound lost | over 3% |
| Delay | over 300 ms |
| Microphone | too quiet or too noisy |

- **The message:** "Your internet or microphone is weak. This is on your side, not Caller Whale, and your calls will sound bad."
- It says that **only when the check shows it is their side**. When the problem is ours or the phone company's, it says so.

## 3. Who has a number (D395)

- A number belongs to the **agency**. It is open to everyone, or assigned to one or several people or a team. Everyone who has it uses it on
  both screens, out and in.
- The owner and admins assign any number. A team lead assigns only inside their team's numbers.
- When a person leaves, their assignment ends at once. The number stays with the agency and their leads keep it.
- A number with nobody on it goes to its team, else to the owner.
- One number can carry **several calls at once**, if the phone company allows it ([to confirm](#still-to-confirm)).

## 4. Which number a call goes out from (D395, D396)

```mermaid
flowchart TB
    A["A caller calls a lead"] --> B{"Is the caller<br/>a closer?"}
    B -->|"Yes"| C["The closer's own number,<br/>with the lead's whole history"]
    B -->|"No"| D{"Does the lead know<br/>a number?"}
    D -->|"Yes"| E{"Is it still good?"}
    E -->|"Yes"| F["The known number:<br/>the last one used"]
    E -->|"No: spam or removed"| G["The team's next number.<br/>The caller, the team lead and<br/>everyone above are told"]
    D -->|"No"| H["Closest number from theirs<br/>and the open ones: same area code,<br/>city, state, then the default"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class C,F,H good
    class G wait
    class B,D,E ask
```

- **Choosing for a new lead** is automatic: same area code, then same city, then same state, then the person's default. They can pick another
  of their numbers. It looks at their own numbers and those open to everyone; a switch lets it use all the agency's.
- **Two known numbers:** the last one used. The agency can change it to the first one; that is the agency's choice, not ours.
- **Another caller of the same team**, not a closer, calls from the known number even when it is not assigned to them, for that lead only,
  and sees the history. That right ends when the lead leaves them.
- **A lead moved to another team** keeps its number until somebody there calls from a new one and the lead answers.

## 5. Who an incoming call rings (D397)

```mermaid
flowchart TB
    A["A call comes in"] --> B{"Is the caller<br/>a blocked lead?"}
    B -->|"Yes"| C["Section 7:<br/>the team lead only"]
    B -->|"No"| D{"Is it a lead with<br/>an own caller?"}
    D -->|"No"| G["Rings everyone<br/>on the number, 20 seconds"]
    D -->|"Yes"| E{"The own caller:"}
    E -->|"free or auto dialing"| F["Rings them alone, 12 seconds.<br/>Auto dial stops for them"]
    E -->|"on a call"| H["Shows to them and<br/>everyone on the number, 20 seconds"]
    E -->|"on Break, Off or closed"| G
    F --> I{"What do they do?"}
    I -->|"Answer"| R["Connected, everyone<br/>sees who took it"]
    I -->|"Decline, or time runs out"| G2["Rings everyone<br/>on the number, 20 seconds"]
    I -->|"Voicemail"| K["Voicemail"]
    I -->|"Pass to a teammate"| P["Section 6"]
    G & G2 & H --> L{"Does anybody take it?"}
    L -->|"Yes: first to connect wins"| J["Connected, everyone<br/>sees who took it"]
    L -->|"No: all ignored,<br/>or time ran out"| K
    H -->|"own caller chooses"| P
    K --> M["Section 8: a task to call back"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class J,R good
    class C stop
    class K,M wait
    class B,D,E,I,L ask
```

- **The server decides who won.** The first to connect has the call. Everyone else sees at once that it was taken and by whom; a late answer
  says "already taken". When two people answer, the one that connected first has it.
- **Everyone on the number sees it, busy or free.** People on a call see it silently, without a ring.
- **Only the own caller's auto dial stops** for the call. The others' auto dial goes on and stops only for the one who answers.
- **Own caller:** Answer (Hold and answer during a call), Decline, Voicemail, Pass to a teammate. **The others:** Answer (Hold and answer
  during a call), Ignore. Nobody sends someone else's lead to voicemail.
- **Unknown caller:** rings everyone on the number and offers **Make a lead**. Whoever presses it becomes that lead's caller.
- **Two calls at once** on one number: each rings its own lead's caller first.
- **One phone on two leads:** both are shown, the one contacted last is picked first.

## 6. A call comes in while they are dialing or talking (D398)

The standard is that **the call always comes**.

| When it comes | What they see | What they can do |
| --- | --- | --- |
| Auto dial, next call not started | Auto dial stops, the call rings | Answer, Decline, Voicemail, Pass to a teammate |
| Our outgoing call, dialed by hand, still ringing | The call is shown | Wait and answer when theirs ends; drop theirs and answer; Voicemail; Pass |
| On a call with a lead | The call is shown | Hold and answer, Voicemail, Pass to a teammate |
| Saving a result | The call rings; the result is kept as a draft | Answer, Decline, Voicemail, Pass |

- **Why an outgoing call that is still ringing cannot be held:** if that lead picks up while the caller is on the other call, they hear nobody.
  That counts as an abandoned call, which US rules limit to 3%. So answering the incoming call drops ours, and the dropped one goes back
  in the queue as **Not finished**. *Amended by topic 3 (D415):* ours is dropped only once it has rung 15 seconds, as the law requires; if
  the lead picks up before then, they hear [the message](03-when-someone-answers.md#2-the-message-when-nobody-is-free-d416). **During auto dial** other calls can keep ringing for a free teammate:
  [topic 2](02-dialing-style.md#9-a-call-comes-in-while-auto-dialing-d412).
- **Voicemail:** the own caller picks which of several recorded greetings the incoming person hears. Playing a recording to somebody **we**
  called is a different matter: [topic 3](03-when-someone-answers.md#9-voicemail-drops-d423), with the lawyer.
- **Pass to a teammate** rings that person for 20 seconds, then voicemail. It moves **only the call**, never the lead.
- **Hold:** a reminder after 60 seconds. Recording and captions pause. A held call uses a second line.
- **Afterwards** both results must be saved before auto dial continues.

## 7. A blocked lead calls in (D399)

- It rings **only the team lead**, with a clear warning. The team lead decides whether to answer. No team lead available: voicemail.
- Their calling us does **not** lift the block: we still may not call or text them.

## 8. After somebody else takes it, or nobody does (D400)

- **Somebody else answered:** the lead stays with its own caller, who is told who spoke to them and what happened. Moving the lead to whoever
  answered is the agency's other option.
- **The one who answered may not normally see that lead:** they see it during the call and while saving the result, then no more.
- **Nobody answered:** voicemail, and a **Call back** task for the own caller, due within the hour. If their shift is over it goes to the
  team lead.

## 9. Lines (D401)

- The lines on our phone company account are **shared by all agencies** (10 today). Every agency has a **stated limit** that we set, so one
  agency cannot use them all. The agency splits its limit between its teams.
- **20% of the agency's limit, at least 1 line, is kept free for incoming calls.** The agency can adjust the share.
- More agencies means we raise the account's limit first.

Example: an agency with a limit of 10 keeps 2 for incoming, so at most 8 outgoing calls run at once. With a limit of 3 it keeps 1.

## 10. Other calls (D402)

- **A number that is not a lead:** off. Managers turn it on for their callers, and for themselves if needed. Every calling rule still applies.
  Built: the switch is in Settings, Workspace, Dial pad, for everyone, a team, or the manager themselves. Do not call, calling hours, the daily
  limits and minutes all count. Only a number outside the US and Canada that we open by itself has no calling hours.
  A number that is one of the agency's leads is called as that lead, or refused if it is somebody else's. Choosing
  a role or one person comes with the settings page (section 11). These calls are in the Calls page's call log and its count of today's calls,
  for 90 days: a caller sees their own, someone who sees the whole agency everyone's. A team lead sees only their own.
- **Teammate calls:** inside Caller Whale, with no phone company and no minutes. Voice only, one to one, same agency, not recorded. They never
  stop a lead's call from coming in. Built after real calls work. A small relay server of ours is needed for networks that block direct calls.

## 11. The agency's playground: the Calls settings page (D392, D403)

One page in the workspace with every switch, each showing:

- its standard, and **Back to standard**
- who it applies to: agency, team, role or person, and the number where it makes sense. The closest one wins, never looser than the one above
- who changed it and when

The owner and admins change the agency's; a team lead their team's. The AI can suggest or change one, and a manager confirms first.

| Switch | Standard | Other options | Set for |
| --- | --- | --- | --- |
| Incoming during auto dial | Always comes | Only between calls; never while dialing | Agency, team, number |
| A blocked lead calls in | Team lead | Own caller with a warning; straight to voicemail; short message and hang up; refused and only logged (D412) | Agency, team |
| Weak voice or internet | Warn | Block calling | Agency |
| Numbers offered for a new lead | Theirs and the open ones | All the agency's | Agency, team |
| A lead that knows two numbers | Last one used | First one used | Agency |
| Somebody else answered | Lead stays with its own caller | Lead moves to whoever answered | Agency |
| Dialing a number that is not a lead (the dial pad) | Off | On | Team, role, person |
| Lines kept for incoming | 20%, at least 1 | Another share | Agency |
| How the limit is split | Shared by the teams | A number per team | Agency |

**Not switches:** blocked leads, calling hours, do not call, and the line limit we set.

## How we know it works

Each line is a check to pass before this counts as built.

1. Web, desktop and phone open: only the active one rings; the others notify and cannot answer.
2. Take calls here moves calls, and is refused during a call.
3. Refresh during a call: the same call within 20 seconds; after 20 seconds it ends and the result can be saved elsewhere.
4. No microphone: nothing is dialed. Weak internet at home warns; our own fault shows our message, not theirs.
5. A new lead gets the same area code, then city, then state, then the default.
6. A second caller of the team calls from the known number and loses it when the lead is moved away.
7. Own caller free: they ring alone for 12 seconds, then everyone for 20, then voicemail.
8. Own caller on a call: everyone on the number sees it at once; own caller on Break: everyone at once.
9. Two people answer in the same instant: one has the call, the other sees "already taken".
10. Eight people auto dialing: one incoming call stops only the own caller's auto dial.
11. A hand-dialed call still ringing and the incoming is answered: the outgoing is dropped, and no lead ever hears nobody.
12. Hold pauses recording and captions; auto dial waits for both results.
13. A blocked lead rings only the team lead, and stays blocked.
14. Somebody who may not see the lead sees it only until the result is saved.
15. With all outgoing lines used, an incoming call still gets in.
16. A team lead cannot set a switch looser than the agency's.

## What the code does today

| Part | Today | Task |
| --- | --- | --- |
| Screens | Two screens with two different call paths | [TEL-32](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Active place | None; a person is rung without checking that their app is connected | [TEL-38](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Numbers | One person per number, plus optionally a team | No task yet |
| Closest area code | Not used to choose the number | No task yet |
| Incoming | Rings **one** person, then ends | [TEL-33](../../../tasks/engineering/in-depth/calls-and-texts.md), worded to this page |
| Incoming nobody takes | Logged as Reached | [TEL-42](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Answering | The browser phone answers anything for two minutes after a call is placed | [TEL-40](../../../tasks/engineering/in-depth/calls-and-texts.md) |
| Hold, pass, greetings to pick, quality check, line limits per agency, the Calls settings page | Not checked for this page: look before building | No task yet |
| Teammate calls | None in the code (searched 2026-12-01) | No task yet |

Tasks are written from this page when the owner says to.

## Still to confirm

| Question | Who answers | Until then |
| --- | --- | --- |
| Does each phone that rings use one of the account's lines? | Telnyx (nothing is sent before the owner sees it) | Ringing everyone may cost several lines at once |
| May one number carry several calls at once? Their pages say yes, up to the account's lines | Telnyx | Counted on |
| Which abandoned call rule applies to calls dialed one by one | The lawyer | Treated as if it does |

## What it changes in earlier decisions

| Earlier | Now |
| --- | --- |
| D116: each team has its own numbers | Numbers belong to the agency and can also be open to everyone or assigned to several people (D395) |
| D117: a moved lead keeps its known number | Kept, until somebody in the new team calls from a new one and the lead answers; closers use their own number (D396) |
| D150: own agent, then the team one by one, then managers | Own caller, then everyone on the number at once, then voicemail (D397) |
| D152: incoming calls use the person's status | Kept, but being on a call or auto dialing no longer hides the call (D398) |
| D279: one lead at a time, never several numbers at once | Settled in [topic 2](02-dialing-style.md): one at a time is the standard, several lines is a switch (D404) |
