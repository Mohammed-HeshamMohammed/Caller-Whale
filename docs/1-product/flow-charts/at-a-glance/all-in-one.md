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

**24 flows, one picture each, and how they fit together.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Where the flows stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#D97706', 'pie3': '#0D9488', 'pie4': '#16A34A'}}}%%
pie showData
    title 24 flows
    "In progress, not finished" : 15
    "Built, tested with a pretend phone company, to review" : 5
    "Built, not switched on yet, to review" : 2
    "Built, to review" : 2
```

### How the flows fit together

A lead's life from top to bottom, with the flows around it. The colour says where each flow stands.

```mermaid
flowchart TB
    LIST["A list comes in"] --> CHECK["Checking the numbers"]
    OUT["Leads from outside"] --> POOL
    CHECK --> POOL["The team's leads"]
    APPROVE["A client approves a list"] -.-> POOL
    POOL --> CALL["A call"]
    POOL --> TEXT["A text"]
    READY["Getting ready to call and text"] -.-> CALL
    BUDGET["Budgets"] -.-> CALL
    BACK["A lead calls back"] --> CALL
    TEXT --> STOP["❌ When a lead says stop"]
    CALL --> STOP
    CALL --> PASS["Passing a lead on"]
    PASS --> DEAL["A deal"]
    CALL -.-> AI["AI helping"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef sim fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class CALL,TEXT,READY,BACK,STOP sim
    class BUDGET off
    class AI built
```

And around everything:

```mermaid
flowchart LR
    SYS["How it fits together"] --> SIGN["Signing in"]
    INV["An invitation"] --> SIGN
    SIGN --> SAFE["Keeping the leads safe"]
    SAFE --> EXP["Taking leads out"]
    SAFE --> REQ["A person asks about their data"]
    SAFE --> UNDO["↩ Getting things back"]
    CHAT["Team chat"] ~~~ MAIL["An email"] ~~~ MAP["The leads map"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef off fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef built fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class MAIL off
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
    B --> C["The team lead shares it out"]
    C --> D["A caller calls or texts"]
    D --> E{"How did it go?"}
    E -->|"Call back later"| D
    E -->|"Interested"| F["Passed to a closer"]
    E -->|"Not interested"| X["Closed"]
    E -->|"Don't call me"| Y["❌ Blocked for everyone"]
    F --> G{"The deal"}
    G -->|"Won"| W["✅ Closed won"]
    G -->|"Lost"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class Y stop
    class E,G ask
    class C,F person
```

**Where it stands:** in progress, not finished. Calls and texts are tested with a pretend phone company. More detail: [the path of a lead, in depth](../in-depth/lead-journey.md).

---

## A list comes in

**From a file to clean leads, ready to call.**

```mermaid
flowchart TB
    A["Pick any CSV or Excel file"] --> B["It is sent in small pieces"]
    B --> C["Say what each column is"]
    C --> D["Fake numbers dropped,<br/>best number first"]
    D --> E{"Same person twice?"}
    E -->|"Surely"| F["Made into one"]
    E -->|"Maybe"| G["You decide"]
    E -->|"No"| H["A new lead"]
    F --> R["✅ Clean leads in the team"]
    G --> R
    H --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class R good
    class E ask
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
    C -->|"Wrong number"| L["Lower"]
    C -->|"Someone answered"| H["✅ Higher"]
    L --> R["The best number goes first"]
    H --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class H good
    class X,Y stop
    class L wait
    class A,B,C ask
```

It checks the numbers a list already has. It does not find new ones.

**Where it stands:** in progress, not finished, in the desktop app. More detail: [checking the numbers, in depth](../in-depth/skip-tracing.md).

---

## A call

**From the click to the result on the lead.**

```mermaid
flowchart TB
    A["Click Call"] --> B{"Allowed? Not blocked?<br/>Right hours?"}
    B -->|"No"| X["❌ Not called"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F["Voicemail left for you"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click: the result,<br/>and the next step"]
    F --> H
    G --> H
    H --> I["Next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class B,D ask
```

**Where it stands:** built and tested with a pretend phone company, not real phone lines yet, needs work and review. More detail: [a call, in depth](../in-depth/a-call.md).

---

## A lead calls back

**Who the phone rings when a lead calls the agency.**

```mermaid
flowchart TB
    L["A lead calls"] --> A["Their own caller"]
    A -->|"busy"| B["Another free caller<br/>in the team"]
    B -->|"nobody free"| C["The team lead"]
    C -->|"nobody free"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a lead calls back, in depth](../in-depth/incoming-call.md).

---

## A text

**What happens before a text goes, and when a reply comes.**

```mermaid
flowchart TB
    A["Write a text"] --> B{"Did the lead agree<br/>to texts?"}
    B -->|"No"| X["❌ Not sent"]
    B -->|"Yes"| C{"Between 8:00<br/>and 21:00?"}
    C -->|"No"| W["Sent in the morning"]
    C -->|"Yes"| S["✅ Sent"]
    S --> R["The reply lands on the lead"]
    R -->|"no answer in 15 minutes"| T["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S good
    class X stop
    class W wait
    class B,C ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [a text, in depth](../in-depth/a-text.md).

---

## When a lead says stop

**A lead who says stop is never bothered again.**

```mermaid
flowchart TB
    R["The lead replies"] --> Q{"Is it just stop?"}
    Q -->|"Yes"| X["❌ Blocked at once"]
    Q -->|"Stop is part<br/>of a sentence"| P["A person decides"]
    C["On a call: don't call me"] --> D["Do not call, in one click"]
    D --> X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class P wait
    class Q ask
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [when a lead says stop, in depth](../in-depth/stopping-texts-and-calls.md).

---

## Getting ready to call and text

**Phone companies want every business that texts to register first.**

```mermaid
flowchart LR
    O["The owner sends<br/>the business details"] --> B["The brand is checked"]
    B -->|"✅ approved"| C["The agency may call"]
    C --> P["The texting campaign<br/>is checked"]
    P -->|"✅ approved"| T["The agency may text"]
    B -->|"refused"| F["Fix and send again"]
    F --> B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O person
```

**Where it stands:** built and tested with a pretend phone company, needs work and review. More detail: [getting ready to call and text, in depth](../in-depth/carrier-registration.md).

---

## Budgets

**Each month's calls and texts stay inside a budget.**

```mermaid
flowchart LR
    A["A call or a text"] --> B{"Room left in<br/>the month's budget?"}
    B -->|"Yes"| G["✅ It goes,<br/>then it is counted"]
    B -->|"No"| R["Ask for more"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class G good
    class B ask
```

**Where it stands:** built, not switched on yet, needs work and review. More detail: [budgets, in depth](../in-depth/budgets.md).

---

## Passing a lead on

**A ready lead goes to a closer, and is never lost on the way.**

```mermaid
flowchart TB
    C["The caller"] -->|"hand off"| W["Waits for the closer"]
    W -->|"accepts"| OK["The closer has it"]
    W -->|"declines"| C
    C -->|"book"| K["A meeting in the<br/>closer's free time"]
    K --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W wait
    class OK person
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
    F --> W["✅ Closed won"]
    F --> L["❌ Closed lost"]
    W --> K["The closer and the caller<br/>both get the credit"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class L stop
```

**Where it stands:** in progress, not finished. More detail: [a deal, in depth](../in-depth/a-deal.md).

---

## An email

**Write to a lead from the agency's own address.**

```mermaid
flowchart TB
    A["Write to a lead"] --> B["Sent from the agency's own address,<br/>with an unsubscribe link"]
    B --> R["The reply lands on the lead"]
    R -->|"no answer in 15 minutes"| T["A task for the team lead"]
    B -->|"unsubscribe"| X["❌ Never emailed again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

Clicks are counted. Whether an email was opened is never tracked.

**Where it stands:** built, not switched on yet, needs work and review. More detail: [an email, in depth](../in-depth/an-email.md).

---

## Team chat

**The team talks beside the leads.**

```mermaid
flowchart LR
    A["Someone writes"] --> S["Caller Whale keeps it"]
    S --> T["The whole team sees it<br/>at once"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S person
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
    B -->|"Email and password"| S["Second step"]
    B -->|"Google"| S
    S --> C["A code from an app, an email or Telegram,<br/>or a tap on another device"]
    C --> D{"More than one agency?"}
    D -->|"Yes"| P["Pick one"]
    D -->|"No"| OK["✅ In"]
    P --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class B,D ask
```

**Where it stands:** in progress, not finished. More detail: [signing in, in depth](../in-depth/sign-in.md).

---

## Keeping the leads safe

**Every look at a lead passes through these layers.**

```mermaid
flowchart TB
    U["A person"] --> A["One front door,<br/>robots kept out"]
    A --> B["Password and a second step"]
    B --> C["Only their agency's leads"]
    C --> D["Only their own leads"]
    D --> E["••• 1234: numbers hidden"]
    E --> F["Every look is recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

**Where it stands:** in progress, not finished. More detail: [keeping the leads safe, in depth](../in-depth/sign-in.md).

---

## Taking leads out

**Only some people may export leads, and every export is recorded.**

```mermaid
flowchart TB
    E["Export leads"] --> Q{"Who?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead, if allowed"| T["✅ Their team's leads"]
    Q -->|"Caller"| X["❌ No"]
    A --> R["Recorded"]
    T --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,T good
    class X stop
    class Q ask
```

**Where it stands:** in progress, not finished. More detail: [taking leads out, in depth](../in-depth/exports.md).

---

## Getting things back

**Mistakes can be undone.**

```mermaid
flowchart LR
    M["Two leads merged"] -->|"undo within 7 days"| U["✅ Back"]
    I["A new list brought in"] -->|"undo within 24 hours"| U
    A["A lead put away"] -->|"one click"| U
    G["A whole agency"] -->|"restored by Caller Whale"| U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class U good
```

**Where it stands:** partly in progress; the recycle bin is planned. More detail: [getting things back, in depth](../in-depth/getting-things-back.md).

---

## A person asks about their data

**Someone can ask what an agency holds on them, or ask to be deleted.**

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner finds everything<br/>about them"]
    F --> E["Sends it as one file"]
    F --> D["Or deletes all of it"]
    D --> B["❌ Their number stays blocked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
```

**Where it stands:** in progress, not finished. More detail: [a person asks about their data, in depth](../in-depth/a-data-request.md).

---

## Leads from outside

**Leads can come in from websites, other tools and other agencies.**

```mermaid
flowchart LR
    W["A form on the<br/>agency's website"] --> L["New leads"]
    T["Another tool"] --> L
    O["Another agency,<br/>with the person's OK"] --> L
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Other tools can add leads, but can never call, text or spend.

**Where it stands:** in progress, not finished. More detail: [leads from outside, in depth](../in-depth/leads-from-outside.md).

---

## AI helping

**The AI helps a person. It never acts alone.**

```mermaid
flowchart TB
    A["The AI writes the call out,<br/>suggests, drafts or sums up"] --> P["A person reads it"]
    P --> S["The person decides<br/>and sends"]
    L["The lead's phone, email<br/>and address"] -.-x A
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

The AI is never sent a lead's phone number, email or address.

**Where it stands:** built, needs work and review. More detail: [ai helping, in depth](../in-depth/ai-help.md).

---

## The leads map

**Every lead as a pin on a map.**

```mermaid
flowchart LR
    L["A lead"] --> A{"Exact place known?"}
    A -->|"Yes"| P["On the map"]
    A -->|"No"| Z["Near the middle of<br/>its ZIP code"]
    P --> M["Pins and a list,<br/>like a property website"]
    Z --> M
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A ask
```

**Where it stands:** in progress, not finished. More detail: [the leads map, in depth](../in-depth/the-map.md).

---

## A client approves a list

**Some clients want to see a list before anyone calls it.**

```mermaid
flowchart LR
    L["A list for the client"] --> W["Waits: nobody calls"]
    W --> A{"The client"}
    A -->|"approves"| OK["✅ Calling starts"]
    A -->|"asks for changes"| W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class A ask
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
    end
    G["One front door"]
    subgraph B["Behind it"]
        direction LR
        C["Leads"]
        P["Calls and texts"]
        T["Team chat"]
        K["Sign-in"]
    end
    A --> G --> B
    P --> X["Telnyx,<br/>the phone company"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

**Where it stands:** in progress, not finished. The mobile app is planned. More detail: [how it fits together, in depth](../in-depth/system-map.md).
