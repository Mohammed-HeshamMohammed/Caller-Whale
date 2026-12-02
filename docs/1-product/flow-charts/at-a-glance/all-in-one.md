# Caller Whale: flow charts at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [flow-charts-at-a-glance.pdf](../../../pdf-library/flow-charts/at-a-glance/flow-charts-at-a-glance.pdf).

## Contents

- [All the flow charts at a glance](#all-the-flow-charts-at-a-glance)
- [The path of a lead](#the-path-of-a-lead)
- [A list comes in](#a-list-comes-in)
- [Checking the numbers](#checking-the-numbers)
- [A call](#a-call)
- [A lead calls back](#a-lead-calls-back)
- [The phone in the app](#the-phone-in-the-app)
- [A text](#a-text)
- [When a lead says stop](#when-a-lead-says-stop)
- [Getting ready to call and text](#getting-ready-to-call-and-text)
- [Budgets](#budgets)
- [Passing a lead on](#passing-a-lead-on)
- [A deal](#a-deal)
- [An email](#an-email)
- [Team chat](#team-chat)
- [An invitation](#an-invitation)
- [Signing in](#signing-in)
- [Keeping the leads safe](#keeping-the-leads-safe)
- [Taking leads out](#taking-leads-out)
- [Getting things back](#getting-things-back)
- [A person asks about their data](#a-person-asks-about-their-data)
- [Leads from outside](#leads-from-outside)
- [AI helping](#ai-helping)
- [The leads map](#the-leads-map)
- [A client approves a list](#a-client-approves-a-list)
- [How it fits together](#how-it-fits-together)

---

## All the flow charts at a glance

**25 flows, one picture each, and how they fit together.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Where the flows stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#D97706', 'pie3': '#0D9488', 'pie4': '#16A34A'}}}%%
pie showData
    title 25 flows
    "In progress, not finished" : 15
    "Built, tested with a pretend phone company, to review" : 6
    "Built, not switched on yet, to review" : 2
    "Built, to review" : 2
```

### How the flows fit together

A lead's life from top to bottom, with the flows around it. The colour says where each flow stands.

```mermaid
flowchart TB
    LIST["A list comes in"] --> CHECK["Checking the numbers"]
    CHECK --> POOL["The team's leads<br/>(the path of a lead)"]
    CHECK --> APPROVE["A client approves a list"]
    APPROVE --> POOL
    OUT["Leads from outside"] --> POOL
    POOL --> MAP["The leads map"]
    POOL --> TALK["A call, a text<br/>or an email"]
    TALK --> PASS["Passing a lead on"]
    PASS --> DEAL["A deal"]
    CHAT["Team chat"] -->|"beside the work"| PASS
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef sim fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class TALK sim
```

Around the calls, texts and emails:

```mermaid
flowchart TB
    READY["Getting ready<br/>to call and text"] -->|"opens"| CT["A call, a text"]
    BUDGET["Budgets"] -->|"limit"| CT
    BACK["A lead calls back"] -->|"becomes"| CT
    SIP["The phone in the app"] -->|"carries the voice"| CT
    AI["AI helping"] -->|"helps"| CT
    AI -->|"helps"| MAIL["An email"]
    CT --> STOP["❌ When a lead says stop"]
    CT --> PASS["Passing a lead on"]
    MAIL --> PASS
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef sim fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class READY,BACK,CT,STOP,SIP sim
    class BUDGET,MAIL off
    class AI built
```

And around everything:

```mermaid
flowchart TB
    INV["An invitation"] --> SIGN["Signing in"]
    SYS["How it fits together"] -.->|"every step goes<br/>through it"| SIGN
    SIGN --> SAFE["Keeping the leads safe"]
    SAFE --> EXP["Taking leads out"]
    SAFE --> REQ["A person asks about their data"]
    SAFE --> UNDO["↩ Getting things back"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class INV built
```

Blue: in progress. Amber: built and tested with a pretend phone company. Teal: built, not switched on yet. Green: built.

### Every flow, by area

| Area | Flow | Where it stands |
| --- | --- | --- |
| Leads and lists | [The path of a lead](lead-journey.md) | In progress |
| | [A list comes in](a-list-comes-in.md) | In progress |
| | [Checking the numbers](checking-numbers.md) | In progress, in the desktop app |
| | [Leads from outside](leads-from-outside.md) | In progress |
| | [A client approves a list](a-client-approves.md) | In progress |
| | [The leads map](the-map.md) | In progress |
| Calls and texts | [A call](a-call.md) | Built, tested with a pretend phone company, to review |
| | [A lead calls back](a-lead-calls-back.md) | Built, tested with a pretend phone company, to review |
| | [The phone in the app](the-browser-phone.md) | Built, tested with a pretend phone company, to review |
| | [A text](a-text.md) | Built, tested with a pretend phone company, to review |
| | [When a lead says stop](stopping-texts.md) | Built, tested with a pretend phone company, to review |
| | [Getting ready to call and text](ready-to-text.md) | Built, tested with a pretend phone company, to review |
| | [Budgets](budgets.md) | Built, not switched on yet, to review |
| Closing | [Passing a lead on](passing-a-lead-on.md) | In progress |
| | [A deal](a-deal.md) | In progress |
| Talking | [An email](an-email.md) | Built, not switched on yet, to review |
| | [Team chat](team-chat.md) | In progress |
| | [AI helping](ai-help.md) | Built, to review |
| Safety and data | [An invitation](an-invitation.md) | Built, to review |
| | [Signing in](signing-in.md) | In progress |
| | [Keeping the leads safe](keeping-leads-safe.md) | In progress |
| | [Taking leads out](exporting.md) | In progress |
| | [Getting things back](getting-things-back.md) | Partly in progress; the recycle bin is planned |
| | [A person asks about their data](a-data-request.md) | In progress |
| The whole | [How it fits together](the-system.md) | In progress |

The same flows with every rule and every part of the system: [flow charts in depth](../in-depth/README.md).

---

## The path of a lead

**Every lead takes the same path, from a list to a deal.**

```mermaid
flowchart TB
    A["A list comes in"] --> B["Its numbers are checked"]
    B --> C["The team lead shares it out,<br/>or a caller claims it"]
    C --> D["A caller calls or texts"]
    D --> E{"How did it go?"}
    E -->|"No answer, or<br/>call back later"| D
    E -->|"Interested"| F{"Does a closer<br/>take it?"}
    E -->|"Not interested"| X["Closed"]
    E -->|"Don't call me"| Y["❌ Blocked for everyone"]
    F -->|"No"| D
    F -->|"Yes"| G{"The deal"}
    G -->|"Won"| W["✅ Closed won"]
    G -->|"Lost"| LO["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class Y,LO stop
    class E,F,G ask
```

**Where it stands:** in progress, not finished. Calls and texts are tested with a pretend phone company. More detail: [the path of a lead, in depth](../in-depth/lead-journey.md).

---

## A list comes in

**From a file to clean leads, ready to call.**

```mermaid
flowchart TB
    A["Pick any CSV or Excel file"] --> B["It is sent in small pieces"]
    B --> Q{"Readable?"}
    Q -->|"No"| X["❌ Told why"]
    Q -->|"Yes"| C["Say what each column is"]
    C --> D["Fake numbers dropped,<br/>best number first"]
    D --> E{"Same person twice?"}
    E -->|"Surely"| F["Made into one"]
    E -->|"Maybe"| G["You decide"]
    E -->|"Another team has them"| W["The owner decides"]
    E -->|"No"| H["A new lead"]
    F & G & W & H --> R["✅ Clean leads in the team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class X stop
    class W wait
    class Q,E ask
```

The original file is never changed.

**Where it stands:** in progress, not finished. More detail: [a list comes in, in depth](../in-depth/list-import.md).

---

## Checking the numbers

**Before calling, every number on a list is checked.**

```mermaid
flowchart TB
    N["A number"] --> A{"Real?"}
    A -->|"No"| X["❌ Bad"]
    A -->|"Yes"| B{"On a do-not-call list?"}
    B -->|"Yes"| Y["❌ Blocked"]
    B -->|"No"| C{"What happened<br/>last time?"}
    C -->|"Wrong number"| X
    C -->|"Someone answered"| H["✅ Higher"]
    C -->|"Nothing, or<br/>nobody answered"| W{"Warning signs?"}
    W -->|"Yes"| L["Lower"]
    W -->|"No"| M["In the middle"]
    H & M & L --> R["✅ The best number goes first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class H,R good
    class X,Y stop
    class L wait
    class A,B,C,W ask
```

It checks the numbers a list already has. It does not find new ones.

**Where it stands:** in progress, not finished, in the desktop app. More detail: [checking the numbers, in depth](../in-depth/skip-tracing.md).

---

## A call

**From the click to the result on the lead.**

```mermaid
flowchart TB
    A["Click Call"] --> B{"Allowed? Not blocked?<br/>Right hours? Budget left?"}
    B -->|"No"| X["❌ Not called,<br/>and told why"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F{"A voicemail<br/>picked?"}
    D -->|"Nobody"| G["No answer"]
    F -->|"Yes"| V["It is left for you"]
    F -->|"No"| HU["Hung up"]
    E --> H["One click: the result,<br/>and the next step"]
    V & HU & G --> S["Saved by itself"]
    H --> L["✅ On the lead"]
    S --> L
    L --> Q{"More leads?"}
    Q -->|"Yes"| A
    Q -->|"No"| Z["Done"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class L good
    class B,D,F,Q ask
```

**Where it stands:** built and tested with a pretend phone company, not real phone lines yet, needs work and review. More detail: [a call, in depth](../in-depth/a-call.md).

---

## A lead calls back

**Who the phone rings when a lead calls the agency.**

```mermaid
flowchart TB
    L["A lead calls"] --> B{"A blocked lead?"}
    B -->|"Yes"| M["Only the team lead's<br/>phone rings, with a warning"]
    B -->|"No"| A{"Their own caller free?"}
    A -->|"Yes"| R["Their phone rings<br/>for 12 seconds"]
    A -->|"No"| E["Everyone on that number<br/>sees it, for 20 seconds"]
    R -->|"Not picked up"| E
    R -->|"Picked up"| T["✅ They talk"]
    E --> P{"Anybody picks up?"}
    P -->|"Yes: the first one"| T
    P -->|"No"| V["Voicemail, and a task<br/>to call them back"]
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

This is the agreed standard ([how a caller calls](../../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#5-who-an-incoming-call-rings-d397)).

**Where it stands:** decided, not built. Today the code rings one person and the call ends if they don't pick up; that is built and
tested with a pretend phone company, and needs work and review. More detail: [a lead calls back, in depth](../in-depth/incoming-call.md).

---

## The phone in the app

**How your voice gets on a call.**

```mermaid
flowchart TB
    A["Open the phone in the app"] --> B{"Allowed to call,<br/>and calling set up?"}
    B -->|"No"| X["❌ Not connected,<br/>and told why"]
    B -->|"Yes"| C["It signs in to the phone company<br/>with a login that soon ends"]
    C --> D["✅ Ready"]
    D --> Q{"What happens?"}
    Q -->|"Your lead answers"| P["You are put through"]
    Q -->|"A lead calls back"| R{"You pick up?"}
    Q -->|"A team lead joins"| J["You see who joined"]
    R -->|"Yes"| T["✅ You talk"]
    R -->|"No"| M["Your teammates on<br/>that number see it"] --> D
    P --> T
    T --> H["Hang up, and say how it went"]
    J --> T
    H --> D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D,T good
    class X stop
    class B,Q,R ask
```

Your voice goes straight to the phone company, not through Caller Whale's servers.

When a lead calls back and you don't pick up, the others on that number get it ([a lead calls back](a-lead-calls-back.md)).
Today the code still ends the call instead.

**Where it stands:** built and tested with a pretend phone company, with no real voice yet, needs work and review. More detail: [SIP and the browser phone, in depth](../in-depth/sip-and-the-browser-phone.md).

---

## A text

**What happens before a text goes, and when a reply comes.**

```mermaid
flowchart TB
    A["Write a text"] --> B{"Not blocked, and did<br/>the lead agree to texts?"}
    B -->|"No"| X["❌ Not sent"]
    B -->|"Yes"| C{"8:00 to 21:00 where<br/>the lead lives?"}
    C -->|"No"| W["Not now:<br/>schedule it"]
    W -->|"in the hours"| S
    C -->|"Yes"| S["✅ Sent"]
    S --> R{"A reply?"}
    R -->|"No"| N["Nothing more to do"]
    R -->|"STOP"| Y["❌ Blocked at once"]
    R -->|"Yes"| T{"Answered in<br/>15 minutes?"}
    T -->|"Yes"| OK["✅ Answered"]
    T -->|"No"| L["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,OK good
    class X,Y stop
    class W,L wait
    class B,C,R,T ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a text, in depth](../in-depth/a-text.md).

---

## When a lead says stop

**A lead who says stop is never bothered again.**

```mermaid
flowchart TB
    R["The lead replies"] --> Q{"Does it say stop?"}
    Q -->|"Just stop"| X["❌ Blocked at once"]
    Q -->|"Stop is part<br/>of a sentence"| P{"A person decides"}
    Q -->|"No"| OK["The chat goes on"]
    P -->|"They mean stop"| X
    P -->|"They do not"| OK
    C["On a call: don't call me"] --> D["Do not call, in one click"] --> X
    X -->|"they text START"| OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class OK good
    class Q,P ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [when a lead says stop, in depth](../in-depth/stopping-texts-and-calls.md).

---

## Getting ready to call and text

**Phone companies want every business that texts to register first.**

```mermaid
flowchart TB
    O["The owner sends<br/>the business details"] --> B{"The brand"}
    B -->|"refused"| F["Fix and send again"] --> B
    B -->|"approved"| C["✅ The agency may call"]
    C --> P{"The texting campaign"}
    P -->|"refused"| G["Fix and send again"] --> P
    P -->|"approved"| T["✅ The agency may text"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C,T good
    class F,G wait
    class B,P ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [getting ready to call and text, in depth](../in-depth/carrier-registration.md).

---

## Budgets

**Each month's calls and texts stay inside a budget.**

```mermaid
flowchart TB
    A["A call or a text"] --> B{"Room left in<br/>the month's budget?"}
    B -->|"Yes"| G["✅ It goes,<br/>then it is counted"]
    B -->|"No"| R["Not now:<br/>ask for more"]
    R --> D{"Raised?"}
    D -->|"Yes"| A
    D -->|"No"| W["Waits for next month"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class R stop
    class W wait
    class B,D ask
```

**Where it stands:** built, not switched on yet, needs work and review. More detail: [budgets, in depth](../in-depth/budgets.md).

---

## Passing a lead on

**A ready lead goes to a closer, and is never lost on the way.**

```mermaid
flowchart TB
    C["The caller"] --> Q{"Hand off,<br/>or book?"}
    Q -->|"Hand off"| W["Waits for the closer"]
    W --> A{"The closer"}
    A -->|"accepts"| OK["✅ The closer has it"]
    A -->|"declines"| C
    W -->|"the caller cancels"| C
    Q -->|"Book"| K{"A free time?"}
    K -->|"Yes"| M["✅ A meeting in the<br/>closer's calendar"]
    K -->|"No"| C
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK,M good
    class W wait
    class Q,A,K ask
```

Until the closer accepts, the lead stays with the caller.

**Where it stands:** in progress, not finished. More detail: [passing a lead on, in depth](../in-depth/a-handoff.md).

---

## A deal

**A deal moves stage by stage until it is won or lost.**

```mermaid
flowchart TB
    A["Qualified"] --> B["Appointment"] --> C["Offer preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> Q{"How does it end?"}
    A & B & C & D & E -.->|"can end early"| Q
    Q -->|"Won"| W["✅ Closed won"]
    Q -->|"Lost, with a reason"| L["❌ Closed lost"]
    W --> K["The closer and the caller<br/>both get the credit"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class L stop
    class Q ask
```

**Where it stands:** in progress, not finished. More detail: [a deal, in depth](../in-depth/a-deal.md).

---

## An email

**Write to a lead from the agency's own address.**

```mermaid
flowchart TB
    A["Write to a lead"] --> Q{"Has the lead<br/>unsubscribed?"}
    Q -->|"Yes"| X["❌ Not sent"]
    Q -->|"No"| B["Sent from the agency's own address,<br/>with an unsubscribe link"]
    B --> C{"What comes back?"}
    C -->|"A reply"| R["It lands on the lead"]
    C -->|"Unsubscribe"| X2["❌ Never emailed again"]
    C -->|"Nothing"| N["Nothing to do"]
    R --> W{"Answered in<br/>15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| T["A task for the team lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X,X2 stop
    class T wait
    class Q,C,W ask
```

Clicks are counted. Whether an email was opened is never tracked.

**Where it stands:** built, not switched on yet, needs work and review. More detail: [an email, in depth](../in-depth/an-email.md).

---

## Team chat

**The team talks beside the leads.**

```mermaid
flowchart TB
    A["Someone writes"] --> S["Caller Whale keeps it"]
    S --> Q{"Live link up?"}
    Q -->|"Yes"| T["✅ The team sees it at once"]
    Q -->|"No"| W["Seen a few seconds later"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class W wait
    class Q ask
```

**Where it stands:** in progress, not finished. More detail: [team chat, in depth](../in-depth/team-chat.md).

---

## An invitation

**One link gives the access.**

```mermaid
flowchart TB
    A["Someone is invited"] --> P{"Needs an<br/>approval first?"}
    P -->|"Yes"| W["Waits"]
    W -->|"Refused"| X["❌ The link never works"]
    W -->|"Approved"| L["The link"]
    P -->|"No"| L
    L --> O["They open it, and sign in<br/>or make an account"]
    O --> OK["✅ They are in"]
    OK --> E["Ends on its date,<br/>if it has one"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class X stop
    class W wait
    class P ask
```

**Where it stands:** built, needs work and review. More detail: [an invitation, in depth](../in-depth/an-invitation.md).

---

## Signing in

**A password, then a second step.**

```mermaid
flowchart TB
    A["Open Caller Whale"] --> B{"How?"}
    B -->|"Email and password"| P{"Right?"}
    P -->|"No"| B
    P -->|"Yes"| S{"A second step<br/>set up?"}
    B -->|"Google or Apple"| S
    S -->|"Yes"| C{"The right code,<br/>or a tap on another device?"}
    C -->|"No"| B
    C -->|"Yes"| D{"How many agencies?"}
    S -->|"No"| D
    D -->|"None"| N["Not invited yet"]
    D -->|"One"| OK["✅ In"]
    D -->|"Several"| K["Pick one"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class N stop
    class B,P,S,C,D ask
```

**Where it stands:** in progress, not finished. More detail: [signing in, in depth](../in-depth/sign-in.md).

---

## Keeping the leads safe

**Every look at a lead passes through these layers.**

```mermaid
flowchart TB
    U["A person"] --> A{"A robot?"}
    A -->|"Yes"| X["❌ Kept out"]
    A -->|"No"| B{"Password and second<br/>step right?"}
    B -->|"No"| X
    B -->|"Yes"| C{"Their agency's lead?"}
    C -->|"No"| X
    C -->|"Yes"| D{"One they may see?"}
    D -->|"No"| X
    D -->|"Yes"| E["••• 1234: the number hidden<br/>below team lead"]
    E --> F["Every look is recorded"]
    F --> G{"Far more than usual?"}
    G -->|"Yes"| H["The owner is alerted,<br/>the person slowed down"]
    G -->|"No"| OK["✅ The lead"]
    H --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class H wait
    class A,B,C,D,G ask
```

**Where it stands:** in progress, not finished. More detail: [keeping the leads safe, in depth](../in-depth/sign-in.md).

---

## Taking leads out

**Only some people may export leads, and every export is recorded.**

```mermaid
flowchart TB
    E["Export leads"] --> Q{"Who?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Allowed by<br/>the owner?"}
    T -->|"Yes"| A2["✅ Their team's leads"]
    T -->|"No"| X["❌ No"]
    Q -->|"Anyone else"| X
    A & A2 --> R["Recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class A,A2 good
    class X stop
    class Q,T ask
```

**Where it stands:** in progress, not finished. More detail: [taking leads out, in depth](../in-depth/exports.md).

---

## Getting things back

**Mistakes can be undone.**

```mermaid
flowchart TB
    Q{"What went wrong?"} -->|"Two leads merged"| M{"Within 7 days?"}
    Q -->|"A new list brought in"| I{"Within 24 hours,<br/>and not worked yet?"}
    Q -->|"A lead put away"| U["✅ Back"]
    Q -->|"A whole agency"| O{"The owner<br/>confirms?"}
    M -->|"Yes"| U
    M -->|"No"| N["Stays as it is"]
    I -->|"Yes"| U
    I -->|"No"| N
    O -->|"Yes"| G["Restored by Caller Whale"] --> U
    O -->|"No"| N
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U good
    class Q,M,I,O ask
```

**Where it stands:** partly in progress; the recycle bin is planned. More detail: [getting things back, in depth](../in-depth/getting-things-back.md).

---

## A person asks about their data

**Someone can ask what an agency holds on them, or ask to be deleted.**

```mermaid
flowchart TB
    Q["Someone asks"] --> F{"Anything about them?"}
    F -->|"No"| N["They are told so"]
    F -->|"Yes"| W{"What do they want?"}
    W -->|"To see it"| E["Sent as one file"]
    W -->|"To be deleted"| D["The owner deletes all of it"]
    D --> B["❌ Their number stays blocked,<br/>so nobody calls them again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B stop
    class F,W ask
```

**Where it stands:** in progress, not finished. More detail: [a person asks about their data, in depth](../in-depth/a-data-request.md).

---

## Leads from outside

**Leads can come in from websites, other tools and other agencies.**

```mermaid
flowchart TB
    W["A form on the<br/>agency's website"] --> C{"Blocked number?"}
    C -->|"No"| L["✅ A new lead"]
    C -->|"Yes"| B["Comes in as do-not-call"]
    T["Another tool"] -->|"adds it"| L
    T -->|"tries to call,<br/>text or spend"| X["❌ Never"]
    O["Another agency,<br/>with the person's OK"] --> Q{"Accepted?"}
    Q -->|"Yes"| L
    Q -->|"No"| R["Stays with them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class X stop
    class B wait
    class C,Q ask
```

Other tools can add leads, but can never call, text or spend.

**Where it stands:** in progress, not finished. More detail: [leads from outside, in depth](../in-depth/leads-from-outside.md).

---

## AI helping

**The AI helps a person. It never acts alone.**

```mermaid
flowchart TB
    L["The lead's history, without<br/>phone, email or address"] --> A["The AI writes the call out,<br/>suggests, drafts or sums up"]
    A --> P{"A person reads it"}
    P -->|"likes it, or changes it"| S["✅ The person sends it"]
    P -->|"does not"| X["Dropped"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class P ask
```

The AI is never sent a lead's phone number, email or address.

**Where it stands:** built, needs work and review. More detail: [ai helping, in depth](../in-depth/ai-help.md).

---

## The leads map

**Every lead as a pin on a map.**

```mermaid
flowchart TB
    L["A lead"] --> A{"Exact place known?"}
    A -->|"Yes"| P["On the map"]
    A -->|"No"| Q{"ZIP code known?"}
    Q -->|"Yes"| Z["Near the middle of<br/>its ZIP code"]
    Q -->|"No"| N["Only in the list"]
    P & Z --> M["✅ Pins and a list,<br/>like a property website"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class M good
    class Z,N wait
    class A,Q ask
```

**Where it stands:** in progress, not finished. More detail: [the leads map, in depth](../in-depth/the-map.md).

---

## A client approves a list

**Some clients want to see a list before anyone calls it.**

```mermaid
flowchart TB
    L["A list for the client"] --> Q{"Does this client<br/>approve lists first?"}
    Q -->|"No"| OK["✅ Calling starts"]
    Q -->|"Yes"| W["Sent to the client:<br/>nobody calls yet"]
    W --> A{"The client"}
    A -->|"approves"| OK
    A -->|"asks for changes"| C["The agency changes it"] --> W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W wait
    class Q,A ask
```

**Where it stands:** in progress, not finished. More detail: [a client approves a list, in depth](../in-depth/client-approval.md).

---

## How it fits together

**The apps, one front door, and the parts behind it.**

```mermaid
flowchart TB
    subgraph A["The apps"]
        direction LR
        D["Desktop"]
        W["Web app"]
        S["Website"]
        MB["Mobile<br/>planned"]
    end
    G["One front door"]
    subgraph B["Behind it"]
        direction LR
        K["Sign-in"]
        C["Leads"]
        P["Calls and texts"]
        T["Team chat"]
    end
    D & W & S --> G
    MB -.-> G
    G --> K & C & P & T
    P -->|"asks: may I call this lead?"| C
    P <-->|"calls, texts"| X["Telnyx,<br/>the phone company"]
    D & W <-->|"your voice"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class MB wait
```

**Where it stands:** in progress, not finished. The mobile app is planned. More detail: [how it fits together, in depth](../in-depth/system-map.md).
