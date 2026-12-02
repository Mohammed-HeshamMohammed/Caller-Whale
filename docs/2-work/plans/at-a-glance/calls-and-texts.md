# Calls and texts: the standard at a glance

**How calls must work, agreed topic by topic. Topics 1 to 3 are closed: decided, not built.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The topics

```mermaid
flowchart LR
    T1["1 How a caller calls"] --> T2["2 Dialing style"] --> T3["3 When someone<br/>answers"] --> T4["4 Incoming"] --> T5["5 Transfers<br/>and joining"] --> T6["6 Results"]
    T6 --> T7["7 Numbers"] --> T8["8 Recording<br/>and captions"] --> T9["9 Rules"] --> T10["10 Money<br/>and limits"] --> T11["11 Going live"] --> TX["Then texts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class T1,T2,T3 good
```

Green: agreed. Blue: not yet.

## The rule

```mermaid
mindmap
  root((Every topic))
    What is decided is the standard
    What can vary is a switch
      Owner, admins and team leads
      Or the AI helps, a manager confirms
    The legal rules are not switches
```

## A lead calls back

```mermaid
flowchart TB
    A["A lead calls"] --> B["Their own caller rings<br/>first, 12 seconds"]
    B -->|"answers"| D["Connected. Everyone<br/>sees who took it"]
    B -->|"does not"| C["Everyone with that number<br/>rings at once, 20 seconds"]
    C -->|"first to connect"| D
    C -->|"nobody"| E["Voicemail, and a task<br/>to call back within the hour"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class D good
    class E wait
```

If the own caller is on a call, everyone with that number sees it at once. If they are on Break, Off or closed, it goes straight to everyone.

## Which lead is dialed next

```mermaid
flowchart LR
    A["Due callbacks"] --> B["New leads"] --> C["Retries"] --> D["Locked until<br/>the result is saved"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class D good
```

Blocked leads, and leads outside their hours or at their limits, are skipped. The priority engine sorts inside each group.

## When someone answers

```mermaid
flowchart TB
    A["Somebody answers"] --> B{"Person or machine?"}
    B -->|"A person, not sure,<br/>or still listening at 2 seconds"| C{"A free caller?"}
    B -->|"A machine"| V["Voicemail, and the drop<br/>when it is open"]
    C -->|"Yes"| D["Connected within<br/>2 seconds"]
    C -->|"No"| E["The message,<br/>with an opt-out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    class D good
    class V wait
    class E stop
    class B,C ask
```

Our calls ring at least 15 seconds before they are cut. Detection is premium on several lines and predictive, standard on one-line auto
dial, and off on manual calls.

## In short

| Question | Answer |
| --- | --- |
| Where do I call from? | One place at a time: web, desktop or phone. The others only notify. |
| Which number do I use? | The one the lead knows. A new lead gets the closest area code. Closers use their own. |
| What if I am auto dialing? | The call still comes: auto dial stops, or you hold, send to voicemail or pass it on. |
| A blocked lead calls? | Only the team lead sees it. The block stays. |
| My microphone is bad? | It is checked when your shift starts and when your headset changes. |
| Can one agency use all the lines? | No. Each has a limit, and 20% is kept for incoming. |
| Does it dial one lead at a time? | Yes. Several lines and predictive are built, but Coming soon until Caller Whale turns them on. |
| How often is a lead called? | 2 times in 24 hours, 6 in total, 4 hours apart. Never more than 3 in 24 hours. |
| What stops auto dial? | Break, Meeting, shift off, a lost app, the team lead or the owner. |
| I do not save the result? | Nothing is dialed. After 10 minutes it is Reached and I am on Break. |
| Somebody answers and nobody is free? | The message, with press 9 or "stop" to opt out, and a Top Priority task. It should never happen. |
| How long does our call ring? | At least 15 seconds, by law. |
| Who pays for machine detection? | Nobody extra: it is in every plan. |
| Can I leave a recorded voicemail? | Built, but Coming soon until the lawyer answers. Speaking live after the beep is always fine. |
| Can my agency change this? | Yes, on one Calls settings page, except the legal rules and the line limit. |

Every rule: [how a caller calls](../in-depth/calls-and-texts/01-how-a-caller-calls.md), [dialing style](../in-depth/calls-and-texts/02-dialing-style.md), [when someone answers](../in-depth/calls-and-texts/03-when-someone-answers.md). All the topics: [the standard](../in-depth/calls-and-texts/README.md).
