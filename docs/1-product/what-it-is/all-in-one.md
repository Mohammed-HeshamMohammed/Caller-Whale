# Caller Whale: product guide, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [product-guide.pdf](../../pdf-library/product/product-guide.pdf).

## Contents

- [What is Caller Whale](#what-is-caller-whale)
- [Who it is for](#who-it-is-for)
- [How Caller Whale works](#how-caller-whale-works)
- [The main service: calling and texting](#the-main-service-calling-and-texting)
- [Everything else](#everything-else)
- [A day with Caller Whale](#a-day-with-caller-whale)
- [Lists and importing](#lists-and-importing)
- [Skip tracing](#skip-tracing)
- [Dialer and SMS](#dialer-and-sms)
- [CRM](#crm)
- [Team chat and inbox](#team-chat-and-inbox)
- [Leads map](#leads-map)
- [AI](#ai)
- [Exports, backup and restore](#exports-backup-and-restore)
- [Accounts, security and billing](#accounts-security-and-billing)
- [The staff dashboard](#the-staff-dashboard)
- [The apps](#the-apps-1)
- [A day with Caller Whale](#a-day-with-caller-whale-1)
- [Where each part stands](#where-each-part-stands)
- [Words we use](#words-we-use)
- [The path of a lead](#the-path-of-a-lead-1)
- [A list import](#a-list-import)
- [How a number is checked](#how-a-number-is-checked)
- [A call](#a-call-1)
- [A lead calls back](#a-lead-calls-back)
- [SIP and the browser phone](#sip-and-the-browser-phone-1)
- [A text](#a-text-1)
- [A text thread](#a-text-thread)
- [Stopping texts and calls](#stopping-texts-and-calls)
- [Getting ready to text](#getting-ready-to-text)
- [Budgets for calls and texts](#budgets-for-calls-and-texts)
- [A handoff, and booking a meeting](#a-handoff-and-booking-a-meeting)
- [A deal](#a-deal)
- [An email with a lead](#an-email-with-a-lead-1)
- [A team chat message](#a-team-chat-message)
- [An invitation](#an-invitation)
- [Signing in](#signing-in)
- [An export](#an-export)
- [Getting things back](#getting-things-back-1)
- [A person's data request](#a-persons-data-request-2)
- [Leads from outside](#leads-from-outside)
- [AI on a call and after](#ai-on-a-call-and-after)
- [Merging, archiving and deleting a lead](#merging-archiving-and-deleting-a-lead)
- [A lead on the map](#a-lead-on-the-map)
- [A client approves a list](#a-client-approves-a-list)
- [The system map](#the-system-map)

---

## What is Caller Whale

**One place for calling teams: lists, calls, texts and follow-ups together, so a team gets the most done.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### Before and after

```mermaid
flowchart LR
    S["Spreadsheet<br/>the list"] --> CW
    D["Dialer<br/>the calls"] --> CW
    C["CRM<br/>the notes"] --> CW
    T["Texting app"] --> CW
    K["Calendar"] --> CW
    G["Group chat"] --> CW
    CW(("Caller Whale<br/>all of it,<br/>in one place"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CW hub
```

Six tools a team used to juggle, now one.

### What a team does in it

```mermaid
flowchart LR
    A["Bring in<br/>a list"] --> B["Call<br/>and text"] --> C["Write down<br/>what happened"] --> D["Pass good leads<br/>to a closer"] --> E["Deal"]
    C -->|"call back later"| B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every lead always has **an owner** and **a next step with a date**.

### The promise

```mermaid
mindmap
  root((Caller Whale))
    More calls per hour
      Next call starts by itself
      Few clicks between calls
    Nothing falls through
      Every lead has an owner
      Callbacks come back on time
    The manager sees everything
      Who is calling now
      Today's numbers
    All in one place
      No switching between apps
```

### The apps

```mermaid
flowchart TB
    A(("One account,<br/>the same leads"))
    A --> D["Desktop app<br/>Windows<br/>In progress"]
    A --> W["Web app<br/>app.callerwhale.com<br/>In progress"]
    A --> S["Website<br/>callerwhale.com<br/>In progress"]
    A -.-> M["Mobile app<br/>iPhone and Android<br/>❌ Planned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A hub
    class M wait
```

### The name

A play on *killer whale*: the orca is the brand animal, and "caller" is the work. Always **Caller Whale**, two words.

---

More: [who it is for](at-a-glance/who-it-is-for.md) · [how it works](at-a-glance/how-it-works.md) · [everything on one page](at-a-glance/explained-simply.md) ·
[in depth](in-depth/the-apps.md)

---

## Who it is for

**Calling teams first. When a choice has to be made, it is made for the calling team.**

### The team

```mermaid
flowchart LR
    O["Owner<br/>runs the agency"] -.-> M
    R["Researcher<br/>brings lists in"] --> M["Team lead<br/>shares the leads out"]
    M --> C["Caller<br/>calls and texts"]
    C -->|"a ready lead"| CL["Closer<br/>takes it to a deal"]
    CL -.->|"only what is shared"| CLI["Client<br/>the agency calls for"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,R,M,C,CL,CLI person
```

A lead moves along the arrows. Each person does one part of the work.

### What each one gets

```mermaid
mindmap
  root((The team))
    Caller
      Calls fast
      The lead's history on screen
      The result in one click
    Researcher
      Lists in, cleaned
      The best number first
    Closer
      Ready leads
      Everything said before
      Booked meetings
    Team lead
      Shares leads out
      Sees who is calling
      Listens in and helps
    Owner
      Every team
      People, settings, clients
```

### Big team or one person

```mermaid
flowchart TB
    subgraph T["A calling team"]
        direction LR
        T1["Researcher"] --> T2["Team lead"] --> T3["Callers"] --> T4["Closer"]
    end
    subgraph S["A solo operator, the same steps alone"]
        direction LR
        S1["List in"] --> S2["Shared to oneself"] --> S3["Calls"] --> S4["Deal"]
    end
    T -->|"one person<br/>does it all"| S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T1,T2,T3,T4,S1,S2,S3,S4 person
```

The same tools for both. A solo operator gets a screen made for one person.

### Everyone else it serves

```mermaid
mindmap
  root((Also for))
    Real-estate investors and wholesalers
      Calling owners from their own lists
    Realtors and agents
      Finding sellers, keeping follow-ups going
    Other call centers
      Any team calling people from lists
    Clients and partners
      See only what a team shares
```

---

More: [what Caller Whale is](at-a-glance/what-is-caller-whale.md) · [how it works](at-a-glance/how-it-works.md) ·
[a day with each person](at-a-glance/a-day.md)

---

## How Caller Whale works

**Every lead takes the same path, from a list to a deal.** A **lead** is one person to call about one property.

### The path of a lead

```mermaid
flowchart TD
    A["Step 1: Bring in a list"] --> B["Step 2: Clean it and<br/>check the numbers"]
    B --> C["Step 3: Share out<br/>the leads"]
    C --> D["Step 4: Call or text"]
    D --> E["Step 5: Write down<br/>what happened"]
    E --> F{"What next?"}
    F -->|"No answer, or<br/>call back later"| D
    F -->|"Ready for a closer"| G{"Step 6: Does a<br/>closer take it?"}
    F -->|"Not interested"| H["Closed"]
    F -->|"Do not call"| Y["❌ Blocked for<br/>the whole agency"]
    G -->|"Not yet"| D
    G -->|"Yes"| I{"Step 7: The deal"}
    I -->|"Won"| W["✅ Closed won"]
    I -->|"Lost"| L["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class Y,L stop
    class F,G,I ask
```

### Who does which step

```mermaid
flowchart TB
    subgraph R["Researcher"]
        direction LR
        S1["Step 1: List in"] --> S2["Step 2: Clean it"]
    end
    subgraph M["Team lead"]
        direction LR
        S3["Step 3: Share out"]
    end
    subgraph C["Caller"]
        direction LR
        S4["Step 4: Call or text"] --> S5["Step 5: Write it down"] --> S6["Step 6: Hand off"]
    end
    subgraph CL["Closer"]
        direction LR
        S7["Step 7: Deal"]
    end
    S2 --> S3 --> S4
    S6 --> S7
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

A solo operator does all seven.

### Each step, in a picture

#### Step 1 and 2: a list comes in clean

```mermaid
flowchart TB
    F["Any CSV<br/>or Excel file"] --> M["Say what each<br/>column is"]
    M --> T["Fake numbers dropped,<br/>blocked numbers stay blocked"]
    T --> D{"Same owner,<br/>same property?"}
    D -->|"Surely"| J["Made into one lead"]
    D -->|"Maybe"| Y["You decide,<br/>side by side"]
    D -->|"Another team has it"| W["The owner decides"]
    D -->|"No"| N["A new lead"]
    J & Y & W & N --> P["✅ Clean leads in the team's pool,<br/>best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class W wait
    class D ask
```

The original file is never changed.

#### Step 3: every lead gets one owner

```mermaid
flowchart LR
    P["The team's pool"] -->|"the team lead gives"| C1["Caller A"]
    P -->|"a caller claims"| C2["Caller B"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C1,C2 person
```

#### Step 4 and 5: one call

```mermaid
flowchart TB
    A["Click Call, or the dialer<br/>picks the next lead"] --> B{"Allowed? Not blocked?<br/>Right hours?"}
    B -->|"No"| X["❌ Not called,<br/>and told why"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F["Your voicemail is left,<br/>or it hangs up"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click: the result<br/>and the next step"]
    F & G --> S["Saved by itself"]
    H & S --> I["✅ On the lead;<br/>the next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class I good
    class B,D ask
```

#### Step 6: passing it on

```mermaid
flowchart TB
    C["Caller"] --> Q{"Hand off,<br/>or book?"}
    Q -->|"Hand off"| W["Waits for the closer"]
    W --> A{"The closer"}
    A -->|"accepts"| CL["✅ The closer owns it"]
    A -->|"declines"| C
    Q -->|"Book"| K["A free time in<br/>the closer's calendar"]
    K --> CL2["✅ The closer meets the lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W wait
    class CL,CL2 good
    class C person
    class Q,A ask
```

A handed-off lead stays with the caller until the closer accepts, so it is never lost in between.

#### Step 7: the deal

```mermaid
flowchart TB
    A["Qualified"] --> B["Appointment"] --> C["Offer<br/>preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> Q{"How does it end?"}
    A & B & C & D & E -.->|"can end early"| Q
    Q -->|"Won"| G["✅ Closed won:<br/>caller and closer credited"]
    Q -->|"Lost, with a reason"| H["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class H stop
    class Q ask
```

A won deal credits the caller and the closer.

### Around the path

```mermaid
mindmap
  root((Keeps the path working))
    Team chat
      The team talks beside the leads
    The manager's view
      Who is calling now
      What is overdue
      Weekly reports
    Calling rules
      Do-not-call
      Consent to text
      Calling hours
    Safety
      Two-step sign-in
      Hidden numbers
      Who opened what
```

---

More: [the flow charts](../flow-charts/README.md) · in depth: [lists](in-depth/lists-and-importing.md),
[skip tracing](in-depth/skip-tracing.md), [dialer and SMS](in-depth/dialer-and-sms.md), [CRM](in-depth/crm.md)

---

## The main service: calling and texting

**Calling and texting leads from inside Caller Whale. This is the part people pay for. Everything else is there to make the
calling better.**

### Everything feeds the calling

```mermaid
flowchart LR
    L["Clean lists"] --> D
    S["Checked numbers"] --> D
    K["The lead's history"] --> D
    D(("Calling<br/>and texting"))
    D --> R["Results"]
    D --> H["Handoffs"]
    D --> N["The team's numbers"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class D hub
    class H person
```

### A call

```mermaid
flowchart TB
    A["Click Call, or the dialer<br/>picks the next lead"] --> B{"Allowed? Not blocked?<br/>Right hours?"}
    B -->|"No"| X["❌ Not called,<br/>and told why"]
    B -->|"Yes"| C["It rings"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk"]
    D -->|"A machine"| F["Your voicemail is left,<br/>or it hangs up"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click: the result<br/>and the next step"]
    F & G --> S["Saved by itself"]
    H & S --> I["✅ On the lead;<br/>the next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class I good
    class B,D ask
```

### A text

```mermaid
flowchart TB
    A["Write a text,<br/>or pick a template"] --> B{"Not blocked, consent,<br/>right hours?"}
    B -->|"No"| X["❌ Held back,<br/>and told why"]
    B -->|"Yes"| C["✅ Sent"]
    C --> D{"A reply?"}
    D -->|"No"| N["Nothing more to do"]
    D -->|"STOP"| Y["❌ Blocked at once"]
    D -->|"Yes"| W{"Answered in<br/>15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| Z["The team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Y stop
    class C,OK good
    class Z wait
    class B,D,W ask
```

### Where it stands

```mermaid
mindmap
  root((Where it stands))
    In progress, not finished
      Call log and results
      Do-not-call blocking
    Built, tested with a simulator
      Click to call
      Auto dialing
      Texts
      Recording, voicemail drops, machine detection
      Local numbers
      Live captions and tips
      Consent to text, calling hours
      The lead's own time zone
    Built, to review
      Calling from the CRM
      The phone in the app
      Live board
    ❌ Decided, not built
      Several lines at once, Coming soon
      The agreed incoming order
```

A **simulator** is a pretend phone company. Real phone lines come next, through Telnyx. The calling screens are built and wait for review and their settings.

### The calling rules

```mermaid
flowchart TB
    A["A call or a text"] --> B{"Do-not-call?"}
    B -->|"Yes"| X["❌ Blocked for<br/>the whole agency"]
    B -->|"No"| T{"A text?"}
    T -->|"Yes"| Q{"Consent?"}
    Q -->|"No"| Z["❌ Held back"]
    Q -->|"Yes"| C
    T -->|"No, a call"| C{"8:00 to 21:00 where<br/>the lead lives?"}
    C -->|"No"| Y["Not now"]
    C -->|"Yes"| D["✅ Goes out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Z stop
    class D good
    class Y wait
    class B,T,Q,C ask
```

---

More: [in depth](in-depth/dialer-and-sms.md) · the flow charts: [a call](../flow-charts/in-depth/a-call.md),
[a text](../flow-charts/in-depth/a-text.md)

---

## Everything else

**The rest of Caller Whale. Each part feeds the calling: better lists, better follow-ups, a team that works together.**

### How each part helps the calling

```mermaid
flowchart LR
    I["Importing lists"] -->|"clean lists"| D
    S["Skip tracing"] -->|"fewer bad numbers"| D
    K["CRM"] -->|"an owner and a<br/>next step for each lead"| D
    C["Team chat and inbox"] -->|"talk where<br/>the work is"| D
    M["Leads map"] -->|"plan by area"| D
    A["AI"] -->|"less writing"| D
    E["Exports, backup"] -->|"nothing lost"| D
    X["Accounts and security"] -->|"data kept safe"| D
    D(("The calling"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class D hub
```

### Where it stands

```mermaid
mindmap
  root((Where it stands))
    In progress, not finished
      Importing lists
      Skip tracing, desktop app
      CRM
      Team chat
      Leads map
      Leads to a spreadsheet
      Sign-in, roles, protection
    Built, not on yet
      Email with leads
      AI helpers
      Restore by staff
      Goals, scorecards, attendance
      The staff dashboard
      Plans and payment
    ❌ Planned
      AI campaigns
      Call lists and PDF reports
      A recycle bin for lists
      Exact map locations
```

### Each part in one line

| Part | In one line |
| --- | --- |
| [Importing lists](in-depth/lists-and-importing.md) | Any CSV or Excel; columns named, repeats merged, the original kept. |
| [Skip tracing](in-depth/skip-tracing.md) | Checks and ranks the numbers a list has; blocks do-not-call. |
| [CRM](in-depth/crm.md) | Leads, stages, tasks, handoffs, booking, deals, clients, reports. |
| [Team chat and inbox](in-depth/team-chat-and-inbox.md) | Chats and groups for the team; email with leads. |
| [Leads map](in-depth/leads-map.md) | Every lead as a pin, by area. |
| [AI](in-depth/ai.md) | Captions and tips on calls, summaries, drafted texts and emails, AI assistants such as Claude. |
| [Exports, backup and restore](in-depth/exports-backup-restore.md) | Leads out as CSV; an agency restored from a backup. |
| [The staff dashboard](in-depth/staff-dashboard.md) | Where Caller Whale's own people look after the agencies. |
| [Accounts, security and billing](in-depth/accounts-security-billing.md) | Two-step sign-in, roles, hidden numbers, plans. |

The words In progress, Built and Planned are explained in [the product README](README.md#the-words-for-a-parts-state).

---

## A day with Caller Whale

**One day on a calling team, person by person.** It shows Caller Whale as it is designed.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

### The day at a glance

```mermaid
flowchart TB
    T1["08.30 · Researcher<br/>brings a list in, checks the numbers"] --> T2["09.00 · Team lead<br/>shares the leads out"]
    T2 --> T3["09.15 · Caller<br/>starts the dialer"] --> T4["11.00 · Team lead<br/>listens in, scores a call"]
    T4 --> T5["14.00 · Caller<br/>books a meeting"] --> T6["15.30 · Closer<br/>accepts handoffs, moves a deal"]
    T6 --> T7["17.00 · Owner<br/>looks at the day"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T1,T2,T3,T4,T5,T6,T7 person
```

### How the work passes between them

```mermaid
flowchart LR
    R["Researcher<br/>a clean list"] -->|"leads in the pool"| M["Team lead<br/>shares them out"]
    M -->|"leads to call"| C["Caller<br/>calls and texts"]
    C -->|"an interested lead"| CL["Closer<br/>works the deal"]
    CL --> W["✅ Closed won"]
    O["Owner<br/>sets it all up"] -.-> M
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class R,M,C,CL,O person
```

### The caller

```mermaid
flowchart TB
    A["Sign in:<br/>'needs you today'"] --> S["Start the shift,<br/>voice check"]
    S --> B["Start the dialer<br/>on a list"]
    B --> C{"Who answers?"}
    C -->|"A machine"| D["Voicemail left for you"]
    C -->|"Nobody"| N["No answer, tried later"]
    C -->|"A person"| E["Talk, with the<br/>lead on screen"]
    E --> F["One click:<br/>result and next step"]
    F --> Q{"Interested?"}
    Q -->|"Yes"| G["Book a meeting<br/>or hand off"]
    Q -->|"No"| M{"More leads?"}
    D & N & G --> M
    M -->|"Yes"| B
    M -->|"No"| Z["The day's numbers in Team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Z good
    class C,Q,M ask
```

Between calls, texts from leads come in beside each lead. At the end of the day, **Team** shows their numbers.

### The researcher

```mermaid
flowchart LR
    A["A new<br/>county list"] --> B["Upload, say what<br/>each column is"]
    B --> C["Decide on<br/>possible repeats"]
    C --> D["Check the numbers,<br/>do-not-call blocked"]
    D --> E["Clean leads in the<br/>team's pool"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### The team lead

```mermaid
mindmap
  root((Team lead))
    Morning
      Overdue callbacks
      New leads to share out
    All day
      Who is on shift
      Who is calling
      Who is on a break or in a meeting
    Coaching
      Listen in
      Whisper a tip
      Score the call
    Monday
      The weekly report by email
```

### The closer

```mermaid
flowchart LR
    A["Today's<br/>meetings"] --> B["Accept<br/>handoffs"]
    B --> C["Call the lead"]
    C --> D["Move the deal<br/>a stage on"]
    D --> E["✅ Closed won:<br/>closer and caller<br/>both credited"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class E good
```

### The owner

```mermaid
mindmap
  root((Owner))
    Sets up the agency
      Hours, teams, numbers
      Two-step sign-in for everyone
    People
      Invites them
      Gives each a role
    Clients
      Decides what each one sees
      Decides who may export
    Watches
      Alerts
      Every team's numbers
```

### Two more people

```mermaid
flowchart TB
    subgraph S["Solo operator"]
        direction LR
        S1["List in"] --> S2["Check it"] --> S3["Call it"] --> S4["Close the deal"]
    end
    subgraph K["Client"]
        direction LR
        K1["Signs in"] --> K2["Sees only<br/>what is shared"] --> K3{"A list to<br/>approve?"}
        K3 -->|"Yes"| K4["Approves it, or<br/>asks for changes"]
        K3 -->|"No"| K5["Reads what<br/>was shared"]
    end
    S ~~~ K
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class K3 ask
```

A solo operator does every step alone, on a screen sized for one. A client is someone the agency calls for, like an investor.

---

More: [who it is for](at-a-glance/who-it-is-for.md) · [how it works](at-a-glance/how-it-works.md) · in depth: [a day with each role](in-depth/roles.md)

---

## Lists and importing

How a list of leads gets into Caller Whale: upload, say what each column is, tidy, find repeats, merge into leads.

**State:** in progress, not finished, in the desktop and web apps. Code: `services/importing-lists` (takes the upload),
`services/importing-worker` (reads and cleans it), `services/crm-core` (turns rows into leads).

### In pictures

#### A list, from file to leads

```mermaid
flowchart TB
    A["Upload a CSV or Excel file<br/>sent in small checked pieces"] --> Q{"Readable?"}
    Q -->|"No"| X["❌ Failed, with the reason"]
    Q -->|"Yes"| B["Say what each column is<br/>Caller Whale guesses, the person confirms"]
    B --> C["Read again: only the kept<br/>columns are stored, already tidied"]
    C --> D{"Same lead?"}
    D -->|"Surely"| E["Merged"]
    D -->|"Maybe"| F["The person decides,<br/>side by side"]
    D -->|"Another team holds it"| G["Waits: the owner or<br/>an admin decides"]
    D -->|"No"| H["A new lead"]
    E & F & G & H --> P["✅ Leads ready in the team,<br/>unassigned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class G wait
    class X stop
    class Q,D ask
```

#### What happens to the rows

```mermaid
mindmap
  root((The rows))
    Tidy phones
      Made-up numbers left out
      Type from the heading
    Best number first
      Mobile
      then landline
      then VoIP
    Two owners in one cell
      John and Mary Smith become two owners
    Repeats
      Same name and phone, email or address
      Street equals St
    Do-not-call
      Blocked numbers come in blocked
```

#### Safe by design

```mermaid
flowchart TB
    U["Upload"] --> O["Original file kept<br/>30 days, never changed"] --> OD["Then deleted"]
    U --> X["Unkept columns<br/>never stored"]
    U --> R{"Undo it?"}
    R -->|"Within 24 hours,<br/>nobody worked it"| RU["✅ Removed in one go"]
    R -->|"Later, or worked"| RN["Lead by lead"]
    U --> C{"Consent to text<br/>for the list?"}
    C -->|"Yes"| CY["Calls and texts"]
    C -->|"No"| CN["Calls only"]
    U --> A{"A client who<br/>approves lists?"}
    A -->|"Yes"| AY["Nobody calls until<br/>they approve"]
    A -->|"No"| AN["Ready to work"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class RU good
    class AY wait
    class R,C,A ask
```

### What a person does

1. **Upload.** Pick a file: CSV or Excel, from a county, PropStream, another dialer, anywhere. Big files are sent in small checked
   pieces, so a dropped connection carries on where it stopped.
2. **Say what each column is.** Caller Whale reads the file once without storing it, shows each column with a sample, and guesses
   what it is (owner name, mobile, landline, email, property address...). The person confirms or changes the guesses. Empty
   columns and columns about relatives ("Relative 3 MOBILE 2") are not offered.
3. **Wait a moment.** Caller Whale reads the file again and stores only the columns that were kept, already tidied.
4. **Decide on repeats.** Rows that are clearly the same lead are merged. Rows that might be the same are shown side by side for
   the person to decide.
5. **Work the leads.** The new leads appear in the team the list went to, unassigned, ready to be shared out.

### What Caller Whale does with the rows

| Step | What happens |
| --- | --- |
| **Tidy phones** | Made-up numbers and area codes that do not exist are left out. Each number gets its type when the heading says it ("Owner MOBILE 1"). |
| **Best number first** | A lead gets the best phone to call first: a mobile before a landline before an internet (VoIP) number. Every other phone and email stays on the lead. |
| **Two owners in one cell** | "John & Mary Smith" becomes two owners of one lead. |
| **Repeats** | A lead is an owner and a property. The same name with the same phone, email or address is a repeat, unless the rows are for different properties. Nearly the same names are asked about. "Street" and "St", "North" and "N" are the same address. |
| **Another team's lead** | A row that matches a lead another team already holds does not change that lead. It waits, and the owner or an admin decides: keep theirs, keep both, or move it here. |
| **Do-not-call** | A number already blocked in the agency comes in blocked. |

### Safe by design

- **The original is never changed.** The uploaded file is kept for 30 days, then deleted. The screens say until when.
- **Undo a fresh import.** Within 24 hours, an import nobody has worked yet can be removed in one go by whoever imported it, a
  team lead, an admin or the owner.
- **Columns that were not kept are not stored at all.**
- **Consent to text** can be recorded for the whole list while importing. Without it, the list's leads are called but not texted.
- **Client approval.** A list for a client who wants to approve lists first is not called or texted until the client says yes.

### The older Lists desktop app

`apps/lists-desktop` is the first Caller Whale app: lists, areas and skip tracing on one computer, in a project folder. Its
[README](../../../apps/lists-desktop/README.md) has the full detail. It also combines lists, never adds the same list twice and
shows property pictures and FEMA flood zones. The main CRM app took over importing; skip tracing still runs from this engine.

### Diagram

[A list import, step by step](../flow-charts/in-depth/list-import.md).

---

## Skip tracing

Checking the phone numbers a list already has, ranking them, and blocking the ones that must not be called.

**State:** in progress, not finished in the desktop app, through the Skip Tracing engine (`engines/skip-engine`, Python, shipped inside
the app). For people on the web page the same engine runs on the server (`services/skip-tracing`): it checks every lead of a list
already in the CRM, up to 500,000, and saves the verdicts onto the leads.

> **What it is not.** Caller Whale's skip tracing checks the numbers a list already has. It does not find new numbers for an
> owner. Finding new numbers is planned, and must not be advertised until it is built.

### In pictures

#### The five steps

```mermaid
flowchart TB
    A["Step 1: Phone columns<br/>which columns hold phones"] --> B["Step 2: Call outcomes<br/>earlier results, any dialer"]
    B --> C["Step 3: Warning signs<br/>what counts against a number"]
    C --> D["Step 4: Results<br/>a verdict and a reason each"]
    D --> E["Step 5: Save a checked copy<br/>the original is never changed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

#### How one number is judged

```mermaid
flowchart TB
    N["A number on the list"] --> V{"A real number?"}
    V -->|"No"| W["❌ Wrong"]
    V -->|"Yes"| B{"Earlier calls?"}
    B -->|"Wrong number,<br/>disconnected"| W
    B -->|"Reached the person"| OK["✅ Corroborated"]
    B -->|"Both"| L["Suspicious"]
    B -->|"None, voicemail,<br/>no answer"| C{"Warning signs?"}
    C -->|"Yes"| L
    C -->|"No"| U["Unverified"]
    W & OK & L & U --> A{"On the registry or<br/>the agency's block list?"}
    A -->|"Yes"| X["❌ Blocked, always"]
    A -->|"No"| R["A verdict and a reason; each<br/>lead's best number marked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W,X stop
    class OK,R good
    class L wait
    class V,B,C,A ask
```

#### How a call status is read

```mermaid
flowchart TB
    W["A dialer's words:<br/>LVM, NI, RCB, Disco"] --> A{"The agency decided<br/>this wording before?"}
    A -->|"Yes"| D["✅ That decision wins"]
    A -->|"No"| B{"Every word understood, and not<br/>DNC with another meaning?"}
    B -->|"Yes"| D2["✅ Settled"]
    B -->|"No"| C["A small model on the computer<br/>can only confirm or flag"]
    C --> P["A person decides"]
    P -->|"kept for next time"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class D,D2 good
    class P wait
    class A,B ask
```

### What a person does

The Skip Tracing screen goes in five steps:

1. **Phone columns.** Say which columns hold phones (Caller Whale proposes them, with samples).
2. **Call outcomes.** Bring in the results of earlier calls, from Caller Whale or from another dialer's export (ReadyMode's call
   log is read as it comes). Caller Whale reads what each call status means.
3. **Warning signs.** Choose what should count against a number: old evidence, a number on many unrelated rows, a number in a
   block nobody uses.
4. **Results.** Every number gets a verdict and a reason, and the best number of each lead is marked. Repeated leads are shown.
5. **Save a checked copy.** A new copy of the list with the verdicts added. The original is never changed.

### What it checks

| Check | What it means |
| --- | --- |
| **Do-not-call** | The National Do Not Call Registry file (downloaded by the agency, loaded on the computer, or added to a check on the web page and deleted after it) and the agency's own block list. A number on either is always blocked. |
| **Earlier calls** | Wrong number, disconnected and do-not-call results count against a number. Voicemail and no answer only show activity; they prove nothing. |
| **Number blocks (NANPA)** | A number in a block that was never handed out is suspicious. |
| **Line type** | Mobile, landline or VoIP, from the list's headings, or from an optional paid Twilio lookup the agency sets up and pays for itself. |
| **Repeated leads** | Rows that are the same lead are grouped; one owner with several properties is not a repeat. |

### How call statuses are read

Dialers write results in their own words ("LVM", "NI", "RCB", "Disco"...). Caller Whale reads them in this order:

1. The agency's own earlier decisions for the same wording. These always win.
2. Rules for common dialer wording. A status is settled only when every word is understood.
3. A small model on the computer, which can only confirm or flag; it never guesses alone.

**Do-not-call is never dropped on a guess.** A status like "DNC: interested" always waits for a person.

### Diagram

[How a number is checked](../flow-charts/in-depth/skip-tracing.md).

---

## Dialer and SMS

Calling and texting leads from inside Caller Whale. The main service: the part people pay for.

**The standard.** How calls work for every agency is being agreed topic by topic in the
[calls and texts standard](../../2-work/plans/in-depth/calls-and-texts/README.md): [how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md)
[dialing style](../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md) and [when someone answers](../../2-work/plans/in-depth/calls-and-texts/03-when-someone-answers.md) are decided. Where this page says "today", the code does it differently, and the
standard is decided, not built.

**State:** the server side is built and tried end to end with a built-in simulator of Telnyx, and still needs work and review. It has not made a real
call to a lead. The CRM has two ways to call it, the Calls screen and the phone panel ([below](#calling-from-the-crm)), both built and neither reviewed. Code: `services/telnyx` (runs as
one program, `dialer-sms`, until it is split into six containers).

### In pictures

#### Where it stands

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

#### After a call: what the carrier says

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

#### A lead calls back (the standard, D397 to D400)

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

#### Texting standing, over 30 days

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

### Calls

| Feature | What it does | State |
| --- | --- | --- |
| **Click to call** | The caller clicks a lead and hears them through the computer. Caller Whale always dials its own copy of the lead's number, never one the screen sent. | Built, simulator, to review |
| **Auto dialing** | Today: the next lead is called as soon as the last call is wrapped up, from a queue kept in the browser. The standard: it starts with the shift on, the voice check passed and a list; the server keeps the queue; a 3 second countdown, 25 seconds of ringing, due callbacks first, and at most 2 calls a lead in 24 hours ([dialing style](../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)). | Built, simulator, to review; the standard is decided, not built |
| **Several lines at once** | Dial 2 or 3 leads together and connect the caller to the first person who answers; predictive dialing for teams of at least 5. Switches the owner, admins and team leads turn on, never callers. Both stay **Coming soon** for everyone until the lawyer has answered. | Decided, not built |
| **Answering machine detection** | A machine is hung up on, or a recorded voicemail is left after the beep. Caller Whale's owner picks the detection for every agency: the server's setting (Telnyx standard unless changed), Telnyx standard, Telnyx premium, **our own detector** (our speech engine listens for what voicemails say and for the beep; the caller is connected at once) or off. The standard: premium on several lines and predictive, standard on one-line auto dial, none on manual calls ([when someone answers](../../2-work/plans/in-depth/calls-and-texts/03-when-someone-answers.md)). | Built, simulator, to review; our own detector not yet proven on real calls |
| **Voicemail drops** | Record a message once; leave it on any machine in one click. The standard: a default message per list, played by itself after the beep, at most once a week per lead. Behind a platform switch at **Coming soon** until the lawyer answers. | Built, simulator, to review; Coming soon |
| **Recording** | The owner turns it on for the agency or a team. A spoken notice plays first; the caller can pause it. | Built, simulator, to review |
| **Listen, whisper, take over** | A team lead joins a live call: listen only, speak to the caller only, or take the call. | Built, simulator, to review |
| **Transfer** | The caller passes a live lead to a closer. | Built, simulator, to review |
| **Incoming calls** | Today: a lead calling back rings one person, then the call ends. The standard: their own caller for 12 seconds, then everyone on the number for 20, then voicemail and a callback task ([the chart above](#a-lead-calls-back-the-standard-d397-to-d400)). | Built, simulator, to review; the standard is decided, not built |
| **Live captions and suggestions** | The call is written out as it happens, on Caller Whale's own speech engine, with a translation if wanted; captions can be tried without a call. The AI may suggest what to say. See [AI](in-depth/ai.md). | Built, to review |
| **Status** | Taking calls, Break, Meeting or Off; only Taking calls is rung or can call. "On a call" is worked out by itself. Managers see each status live ([D427](../../2-work/plans/in-depth/all-in-one.md)). | Built, to review |

#### Calling from the CRM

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
([how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#1-one-person-one-active-place-d393)). Not built: nothing yet stops the same
call being placed twice after a lost answer or from two tabs.

#### SIP and the browser phone

| Part | What it does | State |
| --- | --- | --- |
| **SIP login** | Each person gets one at Telnyx, made the first time their phone starts. The browser gets only a short-lived token, never the account key. | Built, simulator, to review; live needs the SIP connection |
| **Browser phone** | Signs in to Telnyx and carries the voice straight to it. It has no reconnect of its own: when the connection closes it is off until started again. | Built, to review; never had real voice |
| **SIP legs** | The agent, a closer and a team lead each join a call on their own leg. | Built, simulator, to review |
| **Transfer** | To a phone number or a SIP address. | Built, simulator, to review; the target is not limited |
| **SIP codes** | Busy, rejected, not in service and carrier failures become results on the lead. | Built, simulator, to review |
| **Webhook handler** | Checks each message's signature and age, keeps each event once, and reacts to it. | Built, simulator, to review |
| **Our own SIP server, wholesale carriers** | Asterisk or similar, our own machine detection, cheapest route first. | Planned |

Every step, leg and code: [SIP and the browser phone](../flow-charts/in-depth/sip-and-the-browser-phone.md).

#### What happens after a call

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

### Texts

| Feature | What it does | State |
| --- | --- | --- |
| **One thread per lead** | All texts with a lead in one place, with one sender: the lead's agent, unless a team lead takes it over. | Built, simulator, to review |
| **Internal notes** | Notes inside the thread that the lead never sees. | Built, simulator, to review |
| **Unanswered texts** | A reply nobody answers within 15 minutes (the agency sets this) tells the team lead. | Built, simulator, to review |
| **Templates** | Saved texts with the lead's name filled in. | Built, simulator, to review |
| **Scheduled and bulk texts** | Send later, or one text to many leads (team leads and up). | Built, simulator, to review |
| **Opt-out** | "STOP", "leave me alone" or "stop texting me" blocks at once. "Stop" inside a sentence waits for a person. | Built, simulator, to review |
| **Texts in the Inbox** | Read and answered beside the team's chats and beside a call, with the reason when a text may not go. | Built, simulator, to review |
| **Texts from unknown numbers** | Shown in the Inbox to whoever answers that number and those above them, and made a lead there before anyone texts back ([CRM](in-depth/crm.md)). | Built, simulator, to review |

### Calling rules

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
| **How often a lead is called** | At most 2 calls in 24 hours, 6 in total, 4 hours apart; then the lead is Tried enough. The owner adjusts these inside fixed ranges (3 in 24 hours is the most), team leads only stricter ([dialing style](../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md#7-how-often-a-lead-is-called-d410)). | Decided, not built |
| **Lines** | Each agency has a stated limit of lines at once, set by Caller Whale and split between its teams; 20% of it, at least one line, is kept for incoming calls ([how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#9-lines-d401)). | Decided, not built |
| **Carrier registration (10DLC)** | Every agency registers with the US carriers through Telnyx before it texts, under Settings → Carrier registration: as a company (EIN), or as an individual with one number who can become a company later. Calls do not wait for it. | Built, to review |
| **Texting standing** | Too many opt-outs or complaints over 30 days: warned, then limited, then suspended. | Built, to review |

### Numbers and budgets

- **Local numbers.** A number belongs to the agency and is open to everyone or given to people or a team. A new lead is called from the
  caller's closest number (same area code, city, state, then the default); after that a lead is always called and texted from the number
  it already knows ([how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#4-which-number-a-call-goes-out-from-d395-d396)). Today one
  person has a number, plus optionally a team.
- **Budgets.** Monthly minutes and texts per team, person or client. A call or text is checked before it goes and charged after.
  When one runs out, the person can ask for more. (Billing is built and parked, and needs work and review; see [accounts, security and billing](in-depth/accounts-security-billing.md).)
- **Number health and rotation:** planned.
- **A second carrier (Twilio):** planned. The place for it is kept in the code.

### Diagrams

[A call](../flow-charts/in-depth/a-call.md), [SIP and the browser phone](../flow-charts/in-depth/sip-and-the-browser-phone.md) and [a text](../flow-charts/in-depth/a-text.md).

---

## CRM

Where the leads live: who owns each one, what happened, and what comes next. Every other part of Caller Whale feeds the CRM or
works from it.

**State:** in progress, not finished, in the desktop and web apps, on Caller Whale's own server. Code: `apps/crm` (the screens),
`services/crm-core` (the server, which also runs as `crm-merge` and `crm-outbox` for its background work). Changes appear for the
rest of the team as they happen.

### In pictures

#### The screens

```mermaid
mindmap
  root((The CRM))
    Every day
      Overview: needs you today
      Tasks
      Calendar
    Leads
      Leads
      Source lists
      Skip Tracing
    Talking
      Calls
      Inbox
      Mail
    Closing
      Handoffs
      Deals
    Running the team
      Team
      Reports
```

#### A lead's life

```mermaid
flowchart TB
    P["The team's pool"] -->|"shared out or claimed"| O["One owner"]
    O --> C["A call or a text"]
    C --> R{"The result"}
    R -->|"no answer"| C
    R -->|"call back"| T["A callback task"] --> C
    R -->|"not interested"| CL["Closed"]
    R -->|"do not call"| B["❌ Number blocked"]
    R -->|"interested"| H{"Hand off<br/>or book?"}
    H -->|"hand off"| W{"The closer"}
    W -->|"accepts"| D["A deal through its stages"]
    W -->|"declines"| O
    H -->|"book"| K["A meeting in<br/>the closer's free time"] --> D
    D --> G["✅ Closed won: closer and<br/>caller both credited"]
    D --> X["❌ Closed lost,<br/>with a reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class X,B stop
    class T wait
    class R,H,W ask
```

#### Who may do what

```mermaid
flowchart TB
    OW["Owner<br/>everything, billing, deleting for good"] --> AD["Admin<br/>people, teams, clients, settings"]
    AD --> TL["Team lead and deputy<br/>their own teams"]
    TL --> CL["Closer<br/>handed-off and booked leads"]
    TL --> CA["Caller<br/>their own leads"]
    TL --> RE["Researcher<br/>lists in, checked"]
    OW -.->|"chooses what to share"| CI["Client<br/>only what is shared"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OW,TL,CL,CA,RE,CI person
```

#### Leads in, and out

```mermaid
flowchart TB
    F["Website forms"] --> L["Leads"]
    K["Keys for outside tools"] -->|"add, read"| L
    K -->|"call, text, spend"| X["❌ Never"]
    R["Another agency,<br/>with the person's agreement"] --> Q{"Accepted?"}
    Q -->|"Yes"| L
    Q -->|"No"| N["Stays there"]
    L -->|"booked, won"| E["Events out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class Q ask
```

#### A person's data request

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner or an admin finds<br/>every record by phone or email"]
    F --> W{"What did they ask?"}
    W -->|"To see it"| X["Exported as one file"]
    W -->|"To be deleted"| D["The owner deletes all of it,<br/>with the second step"]
    D --> B["❌ Their number<br/>stays blocked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B stop
    class W ask
```

### The screens

| Screen | What it is for |
| --- | --- |
| **Overview** | "Needs you today": overdue callbacks, work to hand on, emails waiting, lists a client asked to change. Then today's results. |
| **Leads** | Every lead the person may see, with counts at the top (callbacks due, never called), search, filters (stage, person, phone quality, callback due) shown as chips that can be cleared, and bulk changes. Opening one shows its heading (stage and callback), summary, notes (the note box is above them), the source record, and a Next step panel: the open task, the stage as a row of buttons, the callback with a Clear button, and the person responsible. Names start every word with a capital letter ([D428](../../2-work/plans/in-depth/all-in-one.md)). |
| **Calls** | The dialer and the call log. Calls go through the dialer where it is set up (built, to review); see [calling from the CRM](in-depth/dialer-and-sms.md#calling-from-the-crm). The header counts the queue, callbacks due and today's calls reached. The queue can be searched and filtered (all, due now, callbacks, never called) and marks a callback whose time has come. The outcomes are grouped: reached them, did not reach them, bad data. During a call there is **Mute** and a **Handoff form** to fill in as the lead talks. The call log is a sortable table with period, outcome and caller filters and a CSV download. Calls to numbers that are not leads are in it for 90 days: a caller sees theirs, someone who sees the whole agency everyone's. |
| **Deals** | The pipeline: each deal in its stage, up to "Closed won" or "Closed lost". |
| **Handoffs** | Leads passed between people, waiting to be accepted or declined, with the handoff form's questions and answers. |
| **Tasks** | Callbacks, follow-ups and appointments, with dates. |
| **Calendar** | Tasks and appointments by day. |
| **Inbox** | Texts with leads, and the team's chats and groups, newest first. A lead's texts are one conversation, answered by one person; a team lead, an admin or the owner can take it over and hand it back. When a text may not go, the conversation says why where the message box would be, with what helps: see [when a text or an email cannot go](#when-a-text-or-an-email-cannot-go). The **SMS** button beside a call opens the same conversation without leaving the call. See [team chat and inbox](in-depth/team-chat-and-inbox.md). |
| **A number that is not a lead** | A text from one shows in the Inbox as "Not a lead yet", to whoever answers unknown people on the number it was sent to, their team lead, the owner and admins. **Add as a lead** asks for a name; **It is one of my leads** gives a lead there is this number. The texts move to that lead, and only then can anyone text back. Callers see the last four digits and cannot change a lead's number ([D447](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Conversation with a client** | Each client has one, under Partner in the Inbox. It opens by itself once the client's first person has signed in and someone at the agency uses Caller Whale. The owner and admins are always in it and choose which managers and callers join. The client sees that conversation and the names of the people in it, and no other chat, note or person of the agency. It carries text, replies and reactions ([D448](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Mail** | Email with leads: one conversation per lead and subject, with Inbox, Sent, Drafts and Archived. New email goes to a lead with an email address, from the agency's own domain. |
| **Source lists** | The lists that were imported, and their imports. See [lists and importing](in-depth/lists-and-importing.md). |
| **Skip Tracing** | Checking a list's numbers. See [skip tracing](in-depth/skip-tracing.md). |
| **Team** | Five tabs: People; Activity (Live now, Results); Goals; Call quality; Time & shifts. See [the Team page](#the-team-page). |
| **Reports** | Calls, people reached, appointments, deals won and their value, by person, team and client. |

#### When a text or an email cannot go

The server decides, and the page asks it before anyone writes ([D446](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)).
There is never a dead button: the reason is on the page in plain words, with a button for what helps.

| Why | What the person can do |
| --- | --- |
| The phone carriers have not approved the agency yet | The owner opens **Carrier registration**; everyone else reads that the owner does it |
| The lead never agreed to texts | "They agreed on a call" or "They agreed on a form" |
| The number is not a lead | "Add as a lead" or "It is one of my leads" |
| Nobody was in contact for 6 months | Call, and ask again |
| The lead asked for no more texts | Nothing, until they text START |
| Their last text may mean "stop" | Answer whether it does |
| It is outside the hours the lead may be texted | Write now: it goes out when they open |
| Someone else answers this lead | Take over, or ask for the lead back |
| Email to leads is not set up at Caller Whale | Nothing yet: it waits for Amazon SES |
| The agency has no postal address or sending domain | The owner opens the email settings |
| The lead unsubscribed, or has no email address or phone number | Open the lead |

Texts come in within about 5 seconds, emails within a minute. What was sent shows Sending, Sent, Delivered or Not delivered. A caller
sees the end of a phone number only. The sample workspace keeps its made-up conversations and sends nothing.

The menu under your picture has your status, goals, account and sign-out. The Caller Whale menu has the workspace: overview, lists,
sidebar, connection, sync and settings.

### A lead's life

- **Owner.** Every lead belongs to one person. A team lead shares leads out, or lets callers claim them from the team's pool, up to
  a limit of open leads each.
- **Stage and next step.** Each call result moves the lead's stage, and the next step gets a date. A callback becomes a task.
- **Notes, files and tags.** Notes on every lead; files (PDF, Word, Excel, photos up to 25 MB), each scanned for viruses before
  anyone can open it; agency and team tags.
- **Merge.** Two copies of the same person can be merged. Their notes, calls, tasks, deals and tags move to one. It can be undone
  for 7 days.
- **Archive.** Callers archive; only the owner or an admin deletes a lead for good.
- **Keeping time.** The owner sets how long an unworked lead is kept. Nothing is deleted by itself: the owner removes what is due.

### Handoffs, booking and deals

- **Handoff.** A caller asks to pass a lead to someone else in the team. The lead only moves when that person accepts. Until then
  it stays with the caller. The owner or an admin can build the agency's own **handoff form** (yes or no, multiple choice and text
  questions, required or shown after an earlier answer); until then it is a note. A later change to the form never changes what a
  closer was told.
- **Booking.** A caller books a meeting in a closer's free time. Closers set their hours; with Google Calendar connected, their busy
  times are left out and the booking appears in a "Caller Whale" calendar of their own. Caller Whale never reads their other events.
- **Deals.** A deal moves through the agency's stages (or a client's own). When it is "Closed won", the closer and the caller who
  booked it are both credited, and the lead closes.
- **Commissions** (optional, off until the owner turns them on): an amount per appointment and a share of each won deal, by role or
  person. Caller Whale counts it; it never pays anyone.

### Teams and roles

| Role | May |
| --- | --- |
| **Owner** | Everything, including billing, deleting leads for good and closing the agency. One per agency. |
| **Admin** | Run the agency: people, teams, clients, lists, settings. |
| **Team lead** (manager), **deputy** | Run their own teams: share out leads, set tasks, join calls, see the team's numbers. |
| **Closer** | Take handed-off and booked leads, work deals. |
| **Caller** (agent) | Call and text their leads, write down results, book and hand off. |
| **Researcher** | Bring lists in and check them. |
| **Client** | See only what the agency chooses to share. |
| **Solo** | One person doing it all, with a screen sized for one. |

Team settings decide whether callers may claim leads, how many open leads one caller may hold, whether callers see each other's
numbers, and whether they may see (but not change) all the team's leads.

### Clients

An agency often calls for someone else: an investor, a brokerage. Each one is a **client** in Caller Whale. A list and its leads
can belong to a client; scripts and pipeline stages can be the client's own. The agency chooses what to share with the client's
people: a lead, a call, a deal, a file. They talk with the agency in one conversation in the Inbox, and in notes on a shared
property. A **partner**, such as a lender or a title company, has only the notes. When the agency writes a note it chooses who
reads it: nobody outside, the client, or the partners. A client who wants to approve lists first gets them before anyone calls.

### The Team page

Managers (and a solo caller, for their own part) get these tabs. Each is split into sections so a page is never one long list.

| Tab | Sections | What is in it |
| --- | --- | --- |
| **People** | | Each person's leads, open tasks and how they are doing; invitations and members are managed on the website. |
| **Activity** | Live now, Results | *Live now* is the live board, filtered by status (on a call, taking calls, meeting, break, off), with Listen, Whisper and Take over. It shows only where the phone is connected. *Results* counts calls, people reached (with a percent), qualified, tasks done and overdue tasks per person for today, 7 or 30 days, with each person's recent activity and a CSV download. |
| **Goals** | | How far each person has come toward their goals today, this week or this month, who has no goal yet (with a button to set one), and every goal set, each changed or removed in place. |
| **Call quality** | To review, Reviews and scores, Scorecards | *To review*: the calls of the people someone manages (30 days), with caller and talk time, filters by caller, outcome and "not reviewed yet", and a Review button. *Reviews and scores*: reviews given, opening to their checklist and comment, and 30-day averages. *Scorecards*: make, edit, duplicate and remove (only for those who may make them). |
| **Time & shifts** | Timesheets, Shifts | Worked time, late and absent per day, and each person's shift hours. |

A pace marker ("should be here by now") is not shown on Goals: there are no working hours to measure a day against.

### Settings

Under the whale menu, Workspace settings. The owner and admins see everything; a team lead sees the first two and cannot change them.
Every one is kept on the server and works at once ([D443](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)).

| Tab | What it decides |
| --- | --- |
| **Workspace** | The agency's name and time zone, calls a day for each caller, who works here, the dial pad and live captions. |
| **Follow-up rules** | In how many days a missed call is tried again, after how many hours a handoff nobody answered becomes a task for the team's lead, and whether a qualified lead gets the task "Start the deal". Each can be off. |
| **Handoff form**, **Statuses**, **Carrier registration** | What a handoff asks, when a status changes by itself, and the registration texts need. |
| **Phone numbers** | Who calls and texts from each number. The owner also takes new ones the plan comes with (searched by area code, city, state or digits, [D445](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)), puts one on hold, gives one back, and moves one to or from another agency with a code ([D444](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). Paying for more is in the dashboard. |
| **People & permissions** | Who sees full phone numbers; what each role may do; the agency's own roles. |
| **Communication** | Calling and texting hours (by the lead's clock, inside 8:00 to 21:00), the nearest number, recording for everyone or by team, how long recordings are kept, how long a text or email may wait, the postal address and the sending domain. |
| **Services & storage** | Whether each part of Caller Whale works now, and how much file storage is used. |

**Reports, Scheduled reports:** totals by email every Monday or on the 1st, about the agency, a team or a client, to whoever set it or to
the client's people. The owner and admins set any; a team lead sets their teams'.

### For managers

- **Statuses:** Taking calls, Break, Meeting and Off. Only Taking calls is rung or places calls. Break shows a "You're on break"
  screen. By the agency's rules (Settings, Statuses), no activity for 15 minutes means Break and the end of a shift means Off
  ([D427](../../2-work/plans/in-depth/all-in-one.md)). Built, to review.
- **Live board:** each person's status and for how long, today's numbers, and live calls to join. Built, to review; it needs the
  phone's address.
- **Goals:** a number to reach per day, week or month, for the agency, a team or one person: calls, people reached, qualified,
  callbacks, tasks done, leads worked. A person's goal beats the team's, which beats the agency's. The owner and admins set any;
  team leads set their teams' and their people's. Someone in two teams gets the goal of the first one. Each person sees only the
  goals for them, their teams, the agency and the people they follow. Goals open from the menu under your picture; whoever may set
  the agency's goal is asked once, with a reminder until one is saved. Built, to review.
- **Give leads:** hand leads to people or take them back (whoever may assign leads). The window first asks which leads (list, stage, only
  those with a phone number; every stage but Closed by default), then who holds them now (the pool, one person or anyone, with how many
  each), then what to do: *give them to people* (one person, or several sharing them evenly, open tasks move with the leads) or *take them
  back* into the pool. They can be picked at random: a fresh random set each run, shared evenly, and a restart continues where it stopped.
  The holder is never offered as the receiver and the pool is not offered for leads already in it; the server refuses both too
  ([D430](../../2-work/plans/in-depth/all-in-one.md)). Runs go in batches in the background, so the window can be closed.
- **Call reviews:** team leads score a call against the agency's checklist (1 to 5 per item) and leave a comment.
- **QA scorecards:** a second, newer way to score: a scorecard with points, the recent calls of the people someone manages (30 days,
  with the recording), 30-day averages, and the caller marks each review as seen. Nobody reviews themselves. A call is scored with
  the agency's scorecards or its caller's team's, and a review keeps the items it was scored against. Built, to review.
  Older recordings may not play: the carrier's links can expire.
- **Shifts, attendance and timesheets:** worked and break minutes per day from each person's status, start time against their shift,
  late minutes, absences; a manager corrects a day with a reason and approves it; CSV download. Built, to review; time only counts once
  people set a status. Timesheets show Meeting apart, and over its limit. Today a status left on counts 12 hours at most. Not yet:
  Meeting from the calendar.
- **Scripts:** one per client, with a team's own version if it wants one. Callers read them; they don't change them.
- **Weekly or monthly reports** by email: calls, reached, appointments, deals won. Never a lead's details.
- **Training material** assigned to people, with a due date and progress.
- **Setup checklist** for a new agency: name, hours, first team, first client, invitations, two-step sign-in, the data agreement.

### Getting leads in from elsewhere

- **Website forms.** The agency makes a form and puts it on its own website. Each answer becomes a lead, with the consent wording
  the person ticked.
- **Keys for outside tools.** Another tool can add leads and read leads and deals. A key can never call, text or spend.
- **Events out.** Caller Whale can tell another system when a lead is booked or a deal is won.
- **Sending a lead to another agency.** With the person's agreement, a lead can be referred to another Caller Whale agency, which
  accepts or declines it. Only the name, phone, email, address and a note go; any block on the number goes with them.

### A person's data request

When someone asks what an agency holds on them, or asks to be deleted, the owner or an admin finds every record with their phone
or email, exports it as one file, or deletes all of it. Their number stays blocked so they are not called again.

### Diagrams

[A handoff](../flow-charts/in-depth/a-handoff.md) and [the path of a lead](../flow-charts/in-depth/lead-journey.md).

---

## Team chat and inbox

The team talks beside the leads: chats and groups in the **Inbox**, and email with leads in **Mail**. Chat and email are kept
apart on purpose: email keeps its own mailbox, threads and replies.

### In pictures

#### How a chat message travels

```mermaid
flowchart TB
    A["A person writes"] --> M["messaging stores it,<br/>with a row in its outbox"]
    M --> Q{"Live link up?"}
    Q -->|"Yes"| L["The live server reads the outbox<br/>and tells the team's apps"]
    Q -->|"No"| P["The Inbox asks every<br/>few seconds"]
    L & P --> B["✅ In the team's Inbox"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B good
    class P wait
    class Q ask
```

#### An email with a lead

```mermaid
flowchart TB
    D{"The agency's domain checked, and<br/>the lead not unsubscribed?"} -->|"No"| N["❌ Not sent, with the reason"]
    D -->|"Yes"| S["Sent: plain text, signed,<br/>postal address, unsubscribe link"]
    S --> C{"What comes back?"}
    C -->|"A reply"| R["It lands on the lead"]
    C -->|"Unsubscribe"| X["❌ Address blocked<br/>for the whole agency"]
    C -->|"Nothing"| Z["Nothing to do"]
    R --> W{"Answered in 15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| T["A task for the team lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class N,X stop
    class OK good
    class T wait
    class D,C,W ask
```

#### Where it stands

```mermaid
mindmap
  root((Chat and mail))
    In progress
      Chats and groups
      Replies, mentions, reactions
      Polls, unread counts
      Caller Whale's own emails
    Built, to review
      Email with leads, needs SES
      Texts in the Inbox, need registration
      Announcements on the server
      Conversation with a client
    Planned
      Search, attachments
      Notifications when closed
```

### Team chat (Inbox)

**State:** in progress, not finished. The CRM's Inbox reads and sends through the messaging service (`services/messaging`), and new
messages arrive live through the live server (`services/live`, Centrifugo). If the live connection drops, the Inbox asks again
every few seconds, so a missed message is only a short delay.

| Feature | State |
| --- | --- |
| Direct chats between two people of the agency | In progress |
| Groups | In progress |
| Replies, mentions, reactions, edits, deletes | In progress |
| Polls | In progress |
| Unread counts | In progress |
| One conversation between each client and the agency | Built, to review: sent, received and shown on both sides, and the owner and admins choose who is in it ([D448](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)) |
| Announcements | Built on the server, to review; screens planned |
| Search | Planned |
| Attachments | Planned |
| Notifications when the app is closed | Planned |
| Texts with leads in the same Inbox | Built, to review: sent, received and read in the Inbox and beside a call. They stay in the dialer, and the Inbox shows both ([D446](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). Live texting waits for the carrier registration; see [dialer and SMS](in-depth/dialer-and-sms.md) |

### Email with leads (Mail)

**State:** built in `services/crm-core` and connected to the CRM's Mail page, to review. It needs Amazon's email service (SES) set
up before it sends; until then Mail says that email to leads is not open yet.

- **From the agency's own domain.** The owner or an admin adds the agency's domain (or a client's) and the DNS records Caller
  Whale gives them; once checked, emails go out from it.
- **Plain text, signed** "name | agency", ending with the agency's postal address and an unsubscribe link, as the law asks.
- **Replies land on the lead**, without the quoted email. A reply nobody answers within 15 minutes becomes a task for the team lead.
- **Clicks are counted; opens are never tracked.**
- **Unsubscribe** blocks the address for the whole agency.

### Email from Caller Whale itself

Sign-in codes, invitations, address confirmations and scheduled reports are sent by the notification service
(`services/notifications`), the only part of Caller Whale that holds a mail login. **In progress.**

### Notifications outside the app

The same service tells people about their notifications outside the list. **Built (CRM-39); the settings screen is still to come.**
Each person chooses, for each category (work, personal, account and security):

- **Browser notifications** (on by default): only the kind of notification, never lead details;
- **Email at once** (on for account and security only): the notice's text and a link to the app;
- **A daily email digest** (on for work and personal): what is still unread, once a day in the morning;
- **Texts** (off by default): a short generic text to a number the person confirms with a code.

Any of them can be switched off, and a category switched off in the app reaches nobody anywhere. An open app also shows a new notice
at once (live updates through the live server).

---

## Leads map

The leads on a map, so a team can plan calls and visits by area.

**State:** in progress, not finished. The map is in the desktop and web apps (`apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx`), on
OpenStreetMap's tiles. On the server, `crm-places` finds where each property is from free US Census data (built, to review).
Reverse lookups and "leads near here" (`scaffolds/leads-map`) are a scaffold.

### In pictures

#### How a lead gets on the map

```mermaid
flowchart TB
    L["A lead"] --> A{"Has its own<br/>coordinates?"}
    A -->|"Yes"| P["✅ Placed exactly"]
    A -->|"No"| B{"Address found by<br/>the server?"}
    B -->|"Found"| P
    B -->|"Not found,<br/>or not yet"| Q{"A ZIP code?"}
    Q -->|"Yes"| Z["ZIP code centre,<br/>marked approximate"]
    Q -->|"No"| N["Counted as without<br/>a location"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class Z wait
    class N stop
    class A,B,Q ask
```

#### What it does, and not yet

```mermaid
mindmap
  root((Leads map))
    Does
      A pin for every lead
      The list of what is in view
      Pins grouped when zoomed out
      Do-not-call marked
      Exact places found on the server
    Not yet
      Leads near here
      Draw an area, make a call list
```

### What a person does

- Open the map, like a property search map: a pin for every lead they may see, and beside it a list of what is in view. Moving
  the map changes the list.
- Zoomed out, nearby pins are grouped into a count. Do-not-call leads are marked.
- Point at a card to light its pin; pick a pin to bring its card forward: owner, address, stage.
- On a lead's own page, see where its property is.

A lead is placed from its own coordinates, or by the server from its address: at once at its ZIP code's centre, marked
"approximate", then at its exact place from the US Census Bureau's free geocoder. Only the street, city, state and ZIP are sent.
Each property is looked up once, again if its address changes.

### What it does not do yet

- **"Leads near here"** search: planned (scaffold).
- **Drawing an area** and turning it into a call list: planned.

### In the older Lists desktop app

The Lists app (`apps/lists-desktop`) shows areas a list covers, property pictures, and the FEMA flood zone of a property when its
coordinates are known. Only the coordinates are sent to FEMA.

---

## AI

Where Caller Whale uses AI, and the limits it keeps. The rule throughout: AI helps a person, it never acts on a lead by itself,
and it never spends money.

| Part | What it does | State |
| --- | --- | --- |
| **Live captions** | The call is written out while it happens, in a window beside the lead, on Caller Whale's own speech engine: no call audio or text goes to an outside company. The lead's words can be shown in a second language (English and Spanish), and captions can be tried without a call. The owner can require them for every call. | Built, to review |
| **Suggestions on a call** | The AI suggests what to say next. The owner turns it on; a team lead can turn it off for the team; a person can hide it. | Built, to review |
| **Lead summary** | A short summary of a lead's history. | Built, to review |
| **Drafted texts and emails** | The AI drafts; the person reads, changes and sends. Never a text to a blocked number. | Built, to review |
| **"How do I..."** | Ask how to do something in Caller Whale. Private, not kept. | Built, to review |
| **Drafted support replies** | In the staff dashboard, a drafted answer to a support conversation, never sent by itself, at most 200 a day. The conversation goes to the AI. Off until it is set up. | Built, to review |
| **Website helper** | The round button on callerwhale.com: common questions answered from a written script, the rest by an AI that sticks to Caller Whale and never states a price. | In progress |
| **AI assistants (MCP)** | Connect Claude, ChatGPT or Gemini to Caller Whale at `mcp.callerwhale.com`. The person picks which tools it may use; nothing it does can call, text or spend. | Built, to review |
| **AI campaigns** | AI writes a message for each lead, sends in steps and reads the replies. | Scaffold (`scaffolds/ai-campaigns`) |

### In pictures

#### The rule: AI helps, a person acts

```mermaid
flowchart TB
    A["AI suggests,<br/>drafts or summarises"] --> P{"A person reads it"}
    P -->|"changes it, or<br/>takes it as it is"| S["✅ The person sends or saves"]
    P -->|"drops it"| N["Nothing happens"]
    A -->|"acting alone,<br/>spending money"| X["❌ Never"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class X stop
    class P ask
```

#### What the AI is sent

```mermaid
flowchart TB
    L["What the person<br/>may see"] --> F["Phone, email and<br/>address taken out"]
    F --> B{"Under the daily cap<br/>and the budget?"}
    B -->|"Yes"| AI["The AI"] --> D["A draft, for the person to read"]
    B -->|"No"| X["❌ Refused"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class B ask
```

#### Where it stands

```mermaid
mindmap
  root((AI))
    Built, to review
      Live captions
      Suggestions on a call
      Lead summary
      Drafted texts and emails
      Drafted support replies
      How do I
      AI assistants via MCP
    In progress
      Website helper
    Scaffold
      AI campaigns
```

### What the AI is sent

Only what the person may see, and **never** the lead's phone, email or address. Message text on the website helper is never
logged.

### What it costs

Each AI use is counted in billing: about a lead to its team and client, otherwise to the person. Budgets and a daily cap per
person stop it. (Billing is built and parked, and needs work and review.)

### Learning from lists

Two separate things, both off by default:

- **The learning store** (`services/learning`) keeps keyed hashes and shapes of imported data, never the leads themselves. An
  agency can opt out; a person can be erased.
- **Shared learning by agreement.** An owner can agree to share counts only: how often calls reach people at each hour of the week.
  No agency, person, number, client or text. A figure is shown only when at least three agencies make it up. Agreeing gives a
  discount on AI use.

---

## Exports, backup and restore

Getting data out of Caller Whale, and getting it back when something goes wrong.

### In pictures

#### Who may export leads

```mermaid
flowchart TB
    E["Leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner, admin"| O["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows it?"}
    T -->|"Yes"| OT["✅ Their own team"]
    T -->|"No"| X["❌ Refused"]
    Q -->|"Anyone else"| X
    O & OT --> R["Every export recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class O,OT good
    class X stop
    class Q,T ask
```

#### Getting things back

```mermaid
flowchart TB
    Q{"What to get back?"} -->|"Two leads merged"| M{"Within 7 days?"}
    Q -->|"A fresh import"| I{"Within 24 hours,<br/>not worked?"}
    Q -->|"An archived lead"| B1["✅ Back, one action"]
    Q -->|"A whole agency"| G{"The owner<br/>confirms?"}
    Q -->|"A deleted list"| D["Recycle bin, 30 days:<br/>put back, or gone for good"]
    M -->|"Yes"| B2["✅ Two leads again"]
    M -->|"No"| N2["Stays one lead"]
    I -->|"Yes"| B3["✅ Removed in one go"]
    I -->|"No"| N3["Lead by lead"]
    G -->|"Yes"| B4["✅ Staff restore it"]
    G -->|"No"| N4["Stays as it is"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B1,B2,B3,B4 good
    class D wait
    class Q,M,I,G ask
```

### Exports

| Export | Who may | State |
| --- | --- | --- |
| **Leads as CSV** | The owner and admins, any leads. A team lead only their own team, and only if the owner allows it. Callers never. | In progress |
| **A list's original file and its checked copy** | Whoever works the list, in the desktop app | In progress |
| **One person's records** (a data request) | The owner or an admin | In progress |
| **A person's own account data** | Anyone, for themselves | In progress |
| **Call lists, mail lists, report files (PDF or CSV)** | The same people as leads as CSV; the results report the owner and admins, or a team lead for their team. Do-not-call and blocked numbers are left out of call lists, and every list is recorded | Built, to review (`services/exports`); no button for them in the apps yet |
| **A whole workspace download** | The owner, with their second step. One zip: every CRM table as CSV and as JSON, the files on leads, and the calls and texts. Keys, secrets and link addresses are left out; it is ready within about 30 minutes, the owner is told, and it stays 7 days. Every request and download is recorded | Built, to review |

Every export of leads is recorded: who, when, which leads. Cells that look like spreadsheet formulas are written as plain text, so
an export cannot run anything when it is opened.

### Backup and restore

| What | State |
| --- | --- |
| **Server backups** of every database, kept off the server | Run by Caller Whale; see [operations](../../3-company/operations/README.md) |
| **Restoring one agency** from a backup, by Caller Whale's staff with the agency owner's confirmation (both with their second step) | Built, to review |
| **Archived leads** come back with one action | In progress |
| **Undoing a merge** within 7 days | In progress |
| **Removing a fresh import** within 24 hours | In progress |
| **A recycle bin** for deleted lists, for 30 days: an admin puts a list back with its leads, or the owner or an admin deletes it for good sooner | Built, to review |
| **Restoring to a day** the agency's owner picks, from the last 30 daily backups (with the second step; Caller Whale's staff run it) | Built, to review |

A person deleted on request stays deleted after a restore: the restore deletes them again.

---

## Accounts, security and billing

Who someone is, what they may do, how the leads are kept safe, and how an agency pays.

### In pictures

#### Layers that keep the leads safe

```mermaid
flowchart TB
    U["A person"] --> G{"Past the gateway?<br/>robot check, rate limits"}
    G -->|"No"| X["❌ Kept out"]
    G -->|"Yes"| S{"Password or Google,<br/>then the second step?"}
    S -->|"Wrong"| X
    S -->|"Right"| A{"Their agency's data?<br/>enforced by the database"}
    A -->|"No"| X
    A -->|"Yes"| R{"One their role may see?"}
    R -->|"No"| X
    R -->|"Yes"| M["••• 1234 masked numbers,<br/>below team lead"]
    M --> W["Every open and export recorded"]
    W --> Q{"Far more than usual?"}
    Q -->|"Yes"| AL["An alert for the owner,<br/>and slowed down"]
    Q -->|"No"| OK["✅ The lead"]
    AL --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class AL wait
    class G,S,A,R,Q ask
```

#### Sessions and the second step

```mermaid
mindmap
  root((Signing in))
    Second step
      Authenticator app
      Code by email or Telegram
      Approval on another device
      Recovery codes
    Again every 7 days
      Owners, admins, team leads, staff
    Sessions
      30 days
      12 hours on a shared computer
      Never signed out on a call
```

#### How money moves

```mermaid
flowchart TB
    A["The agency pays"] --> P["Paddle or Stripe,<br/>the payment provider"]
    P --> Q{"Paid?"}
    Q -->|"Yes"| T["The provider tells Caller Whale,<br/>in a signed message"]
    T --> C["✅ The plan is on. Money never<br/>passes through Caller Whale"]
    Q -->|"No"| G["7 days of grace,<br/>owner and admins warned"]
    G -->|"paid"| T
    G -->|"still not"| R["30 days read-only"]
    R -->|"paid"| T
    R -->|"still not"| X["❌ Closed to everyone<br/>but the owner"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C good
    class G,R wait
    class X stop
    class Q ask
```

### Accounts and sign-in

**State:** in progress, not finished. Code: `services/auth` (who someone is), `services/authz` (what they may do), `services/gateway`
(the one door to every server).

- **Sign in** with email and password, or with Google. The desktop app signs in through the person's own browser, never inside
  its window.
- **Sign-up is by invitation** for now. See [invitations](#invitations) below.
- **A second step:** an authenticator app, a code by email or Telegram, or approval on another device. Recovery codes for a lost
  phone. Owners, admins, team leads and staff give it again every 7 days. The owner can require it of everyone.
- **Sessions** last 30 days, or 12 hours on a shared computer. The owner sets an idle limit (8 hours by default). A caller on a
  call is never signed out.
- **One sign-in** for callerwhale.com and app.callerwhale.com: signing in on either signs the same person in on the other, and
  signing out of either signs both out. The desktop app, and a sign-in without "Keep me signed in", stay on their own.
- **One person, several agencies:** a person can belong to more than one agency and pick which one to work in.
- **Ownership** can be handed to another member, who must accept.
- **Support access:** Caller Whale's support can only look into an agency the owner opened to them, for the hours the owner chose.

### Invitations

**State:** built, to review. Drawn in [an invitation](../flow-charts/in-depth/an-invitation.md).

| Part | What it does |
| --- | --- |
| **The link gives the access** | Opening it and signing in, or signing up inside it, is enough. Every link opens one page that says who invites, what it gives and the steps left. |
| **Agency invitations** | Tied to one email address. They last 7 days, or the 1 to 30 days the owner picks. |
| **Management invitations** | A staff role, and from the owner or cofounder also a place in their agency or an agency of the person's own. With an email: one person, once, 7 days. At most 50 a day. System admins invite testers only. |
| **Open links** | A management invitation without an email: the first person to open it and sign in gets it, once, within 24 hours. A new account confirms its email first. |
| **Link name, card, message** | The link can carry a name; the preview in a chat shows the person's name and a message. A named link shows the invited address masked, since a name can be guessed. |
| **Withdrawing** | The invitation leaves the list and its link is wiped. |
| **Copy link** | A waiting invitation's link can be copied again. A link with a random key is made anew, so the one sent before stops working. |
| **Used and ended links** | Used invitations stay listed for a week, saying who used them; an ended link says it no longer works. |
| **Team leads' invitations** | The owner can make them wait for an approval before they are sent. |
| **Access that ends** | An invitation, a staff role or a place in an agency can end after 1 to 365 days. Both people are emailed two days before. It ends even if whoever set it has since left. Never the owner or a founder. |
| **Second approval** | A management invitation that gives system admin or an agency does nothing until the owner or cofounder approves it. What the owner and cofounder send themselves does not wait. |
| **Access history** | Who was invited, accepted, changed or removed, and when; kept two years. |
| **Access check-up** | Who has not been active for 30 days or more, and testers with no end date. |

### Caller Whale's staff

Founders, system admins, **Support** (works in the staff dashboard, manages nothing), **Viewer** (reads only) and testers.
Pausing an agency, giving a membership, sending breach notices and making a system admin wait for a second founder, unless there is
only one. Built, to review: see [the staff dashboard](in-depth/staff-dashboard.md).

### Protecting the leads

| Protection | What it does | State |
| --- | --- | --- |
| **Each agency sees only its own data** | Enforced by the database itself on every request, not only by the screens. | In progress |
| **Each role sees only its leads** | A caller sees their leads; a team lead their teams'. | In progress |
| **Masked numbers** | Anyone below team lead sees "••• 1234". The dialer still calls the real number. The owner can show a team full numbers. | In progress |
| **Who opened what** | Opening a lead and every export are recorded, kept 90 days by default. | In progress |
| **Unusual access** | Someone opening far more leads than usual raises an alert for the owner and is slowed down. Nothing is blocked. | In progress |
| **Bot protection** | The gateway checks for robots on sign-up and sign-in, rate-limits everyone, and pauses addresses that probe for things that are not there. | In progress |
| **Legal hold** | Staff can hold an agency: the database refuses every deletion of its leads, notes and files, by any path, and the owner cannot ask for a restore. | Built, to review |
| **Virus scan on files** | Every file on a lead is scanned before anyone can open it. | In progress |

### Billing

**State:** built (`services/billing`), needs work and review, and parked until the main steps are done. Checkout is not open.

- **Money never passes through Caller Whale.** The payment provider (Paddle or Stripe) takes it; Caller Whale records what the provider says.
- **Stripe** is built beside Paddle: a payment page, a page to manage the card and invoices, and plans paid by an emailed invoice. It is
  connected to a Stripe test account only; nothing is on sale yet.
- **Paying:** the agency's owner chooses a plan in the dashboard on the website, enters a fresh sign-in code and pays on Stripe's own page.
  Nobody else in the agency can open it. Built, to review.
- **Only people who call are paid for (D432).** Callers, closers and researchers always take a seat. The owner, admins and team leads take one
  only while they make calls; without calls they are free on every plan, in any number, and still read, assign, coach and answer texts.

  | Plan | Fits |
  | --- | --- |
  | Solo | One person who does everything, or one caller with managers above them |
  | Duo | Two partners who both call, or two callers with managers above them |
  | Team | 3 or more people who call, with managers above them |

- **Team is for 3 people who call, or more.** The owner says how many, and pays for each; seats, minutes and the other limits follow that number.
- **Moving to a bigger plan (D433):** the owner presses **Upgrade** on the dashboard, chooses any bigger plan, or more people on Team, and agrees
  on Stripe's page, which shows the difference to pay today. Moving to a smaller plan goes through staff for now. Built, to review.
- **Plans** are planned as Solo, Duo, Team and Pro, with a trial for a new agency. The website's prices
  are the ones to be charged (Solo $199, Duo $299, Team $139 a person; decided 2026-12-27); Pro is not sold until its price is settled. See
  [pricing and market](../pricing-and-market/README.md).
- **Call minutes, texts and AI use** are counted against the plan and against monthly budgets per team, person or client.
- **Seats:** when a smaller plan leaves more people than seats, the owner picks who keeps one. Managers not picked stop making calls; the others
  are suspended, not removed.
- **Usage alerts:** the founders are emailed when an agency passes 80% or all of its minutes. Built, to review.
- **Closing an agency** (by the owner) can be undone within 30 days.

### Diagram

[Signing in](../flow-charts/in-depth/sign-in.md).

---

## The staff dashboard

Where Caller Whale's own people look after the agencies. It is part of the website, after the second step.

**State:** built, needs work and review. Nothing on this page has been reviewed, and most screens were only looked at with made-up
data. Code: `apps/website` (the screens), `services/auth`, `services/crm-core`, `services/billing` and `services/alert-relay`.
What is left to build is in [the plan](../../2-work/plans/in-depth/staff-dashboard.md).

### In pictures

#### What is in it

```mermaid
mindmap
  root((Staff dashboard))
    Agencies
      Every agency, one page each
      Who may need a call
      Stops, caps, legal hold
    People
      One page per person
      Disable, sign out everywhere
      Staff roles and access history
    Reviews
      Account resets
      Reported invitations
      Shared do-not-call
      Status page, breach notices
      Second approvals
    Work
      Sales inbox, tasks, renewals
      Abuse, traceback, privacy requests
      Contracts, outages, on call
    Money
      Usage, profit, payments
      Plans ending, retention
    Running
      Monitoring
      Feature switches
      Announcements
      Keys, webhooks, connected apps
```

#### A dangerous action

```mermaid
flowchart TB
    A["A dangerous action is asked for"] --> B{"Who asks?"}
    B -->|"The owner or cofounder,<br/>with a fresh second step"| R["✅ Done at once"]
    B -->|"A system admin"| W["Waits"]
    W --> D{"The owner or cofounder<br/>decides"}
    D -->|"Approves"| S{"May the asker<br/>still do it?"}
    S -->|"Yes"| R2["✅ Done once, as the asker"]
    S -->|"No"| X["❌ Refused"]
    D -->|"Refuses"| X
    W -->|"the asker takes it back,<br/>or 7 days pass"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,R2 good
    class X stop
    class W wait
    class B,D,S ask
```

### Who may open it

| Role | May |
| --- | --- |
| **Owner, cofounder** (founders) | Everything. |
| **System admin** | Manage, but never approve a dangerous action. |
| **Support** | Work in it: incidents, invitation reports, support conversations, do-not-call. Manages nothing: no roles, money, agencies or announcements. |
| **Viewer** | Read the same pages; every change is refused. |

### The parts

| Part | What it does |
| --- | --- |
| **Agencies** | Every agency with search and filters, the ones that may need a call first. Each page: owner, plan, seats, people, teams, support, history, and calls, reached, callers and minutes over 30 days. |
| **People** | One page per person: account, second steps, devices, agencies, and private notes kept by staff. Disable, enable or sign out everywhere; never oneself or a founder. Support can also resend the confirmation email, send a password-reset link (to the person's own email) and sign someone out everywhere; a viewer only looks. |
| **Members** | Every member, searched, filtered, sorted and paged on the server (50 a page), so all are reachable. Number cards that filter (agency owners, joined this month, not seen in 30 days, two-step off, email not confirmed, not in an agency, disabled), a picker for one agency, columns that can be hidden and dragged, a ⋯ menu per row and a bar for the people picked, each showing only what the signed-in role may do. An owner's row opens their team. Only the owner and cofounder give memberships or export every member; system admins keep disable and enable. Every change is logged. A card per person on a phone. |
| **Reviews** | Account resets, reported invitations, shared do-not-call (staff search, add and download the shared numbers; a confirmed number is marked on every agency's leads within a minute), status page incidents and planned maintenance, breach notices, second approvals. |
| **Second approval** | Pausing an agency, giving a membership, breach notices, making a system admin, and management invitations that give system admin or an agency. The owner and cofounder do these at once, with a second step done just now; what other staff ask for waits for one of them. |
| **Calling and data** | Stop an agency's calls or texts, caps, legal hold, calling rules by area code, carrier standing, restores, shared learning, practice agencies (24 made-up leads, calls and texts stopped). **Captions and voicemail:** the owner picks, for every agency, how captions trade speed for accuracy (automatic, fastest, balanced, most accurate) and who tells a voicemail from a person (the server's setting, Telnyx standard or premium, our own detector, or off). Other staff see the choice. |
| **Work** | The sales inbox (contact form messages come in by themselves, kept 180 days), tasks, renewals, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, playbooks. These are records and reminders: they do not do the thing. |
| **Customer health** | A score, the first 90 days, plans ending. |
| **Usage and money** | Money by month (income and costs together, and what is left), usage by agency and month, profit, payments and failed payments, revenue movement, retention, CSV. Calls and texts are what the phone company charged, read from its records every hour; phone numbers, storage and payment fees are the prices entered under Costs per customer; the AI is what it really cost. Payments made in Stripe's test mode show as "Test, no money" and are never income ([D435](../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Costs and income** | Owner and cofounders only. Add a cost or other income with the day it is from, costs per customer (a phone number, a GB, a payment, and a call minute for months without the phone company's own charges), and a **Debts** tab: what the company owes and what is owed to it, with an owner, a cofounder, a staff member or someone outside (a bank, a lender, a customer). Each debt has a reason, amount, currency, start day, optional due day and note; payments are added as made, a debt is Paid at zero and Overdue past its due day; totals and a by-person list. Borrowing is not income and lending is not a cost: payments show on their own "Debt payments" column and leave "Left" alone. Every change goes in the access history ([D429](../../2-work/plans/in-depth/all-in-one.md)). |
| **Search** | The top bar, or Ctrl+K: every page, tab and setting, open work, help articles, agencies, members, staff, invitations and support conversations. |
| **Feature switches** | Every switch, which agencies have it on, and a change log. |
| **Announcements** | To everyone, trials, one plan or chosen agencies. |
| **Connections and checks** | Keys, webhooks and connected apps across agencies with an off switch, shared devices, terms accepted, the sign-in service's missing settings. |
| **Heartbeats** | Backups, restore tests and test calls report in; a failure or a silence is emailed. Off until its token is set. |
| **Monitoring** | Server, containers, services, traffic, logs and alerts, with Grafana in the last tab. Grafana still decides the alerts. Off until its token is set; not tried against a real Prometheus or Loki. |
| **Support and feedback** | Help articles written by staff, drafted replies, "would you recommend us" answers. |
| **History** | Staff actions and access changes, kept two years. A word searched in the logs is recorded too. |
| **Emails to the founders** | Sensitive staff actions, an agency near its minutes, and a weekly summary. |

What the owner must still set: [owner settings](../../2-work/owner-settings.md).

---

## The apps

Caller Whale comes as several apps on one account. A person signs in once and sees the same leads everywhere.

| App | Where | What it is for | State |
| --- | --- | --- | --- |
| **Desktop app** | Windows (Mac later) | A full day of calling. The CRM, plus skip tracing on the computer. | In progress |
| **Web app** | app.callerwhale.com | The same CRM in the browser, from any computer, without installing anything. Signing in is required. | In progress |
| **Website** | callerwhale.com | Learning about Caller Whale, signing in, the account page, downloads, and the staff dashboard. | In progress |
| **Mobile app** | iOS and Android | Calls, texts and follow-ups away from the desk. | Planned, not started |
| **Lists app** (older) | Windows | Lists, areas and skip tracing on one computer, in a project folder. | Built, to review; replaced by the desktop app for most work |

### In pictures

#### One account, every app

```mermaid
flowchart TB
    A(("One account,<br/>the same leads"))
    A --> D["Desktop app<br/>Windows<br/>In progress"]
    A --> W["Web app<br/>app.callerwhale.com<br/>In progress"]
    A --> S["Website<br/>callerwhale.com<br/>In progress"]
    A -.-> M["Mobile app<br/>❌ Planned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A hub
    class M wait
```

#### Desktop and web: the same screens

```mermaid
flowchart TB
    C["apps/crm<br/>the CRM screens"] --> D["apps/crm-desktop<br/>a window, plus skip tracing<br/>and updates"]
    C --> W["apps/crm-web<br/>the browser"]
    D --> G["The gateway"]
    W --> G
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Desktop and web: one CRM

The desktop and web apps are the **same screens** (`apps/crm`). The desktop app wraps them in a window (`apps/crm-desktop`, Tauri)
and adds what only a computer can do: running the skip tracing engine on the computer, downloads, and its own updates. The web
app packages the same screens for the browser (`apps/crm-web`).

There is also a **sample workspace**: the desktop app opened with made-up leads and no server, for demos and trying things out.

### The website

callerwhale.com (`apps/website`):

- **Home page and product pages** for visitors. Sign-up says "by invitation" for now.
- **Sign in, recovery and the account page:** name, phone, picture, linked Google or Apple sign-in, and the person's roles.
- **The dashboard:** the person's agencies and invitations; "Open the CRM".
- **The invitation page:** one page for every invitation link. Built, to review.
- **The staff dashboard:** for Caller Whale's founders, system admins, support and viewers, after their second step: agencies,
  people, reviews, work, money, calling and monitoring. Built, to review; see [the staff dashboard](in-depth/staff-dashboard.md).
- **The helper chat** at the bottom right. See [AI](in-depth/ai.md).

### Behind the apps

Every app talks to Caller Whale's servers through one door, the gateway. The [system map](../flow-charts/in-depth/system-map.md) shows
every part and how they connect.

---

## A day with Caller Whale

What a normal day looks like for each person on a calling team. It describes the product as designed; where a part is not
finished yet, [where each part stands](in-depth/status.md) says so.

### In pictures

#### How the work passes between people

```mermaid
flowchart LR
    R["Researcher<br/>a clean list"] -->|"leads in the pool"| M["Team lead<br/>shares them out"]
    M -->|"leads to call"| C["Caller<br/>calls and texts"]
    C -->|"an interested lead"| CL["Closer<br/>works the deal"]
    CL --> W["✅ Closed won"]
    O["Owner<br/>sets it all up"] -.-> M
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class R,M,C,CL,O person
```

#### The day

```mermaid
flowchart TB
    T1["08.30 · Researcher<br/>brings a list in, checks the numbers"] --> T2["09.00 · Team lead<br/>shares the leads out"]
    T2 --> T3["09.15 · Caller<br/>starts the dialer"] --> T4["11.00 · Team lead<br/>listens in, scores a call"]
    T4 --> T5["14.00 · Caller<br/>books a meeting"] --> T6["15.30 · Closer<br/>accepts handoffs, moves a deal"]
    T6 --> T7["17.00 · Owner<br/>looks at the day"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T1,T2,T3,T4,T5,T6,T7 person
```

### The caller

1. Signs in on the desktop app. **Overview** shows "needs you today": three callbacks due this morning, one text waiting.
2. Starts their shift (the microphone is checked), opens **Calls** and starts the dialer on a list of their leads. Due callbacks come first. Each lead's details, history, script and last notes are on screen as it
   rings.
3. A machine answers: Caller Whale leaves the recorded voicemail and moves on.
4. A person answers. The caller talks, with captions and suggestions beside them if the agency has them on.
5. After the call: one click for the result, a note, and the next step with a date. "Call back Thursday" becomes a task.
6. A lead is interested. The caller books a meeting in a closer's free time, or hands the lead to a closer.
7. Between calls, a reply comes in by text. The caller answers it in the lead's thread.
8. At the end of the day, **Team** shows their numbers: calls, people reached, appointments.

### The researcher

1. Gets a new county export.
2. In **Source lists**, uploads it, says what each column is, and decides on the rows that might be repeats.
3. In **Skip Tracing**, checks the numbers: brings in last month's call results, loads this month's do-not-call file, reads the
   verdicts and saves a checked copy.
4. The clean leads are in the team's pool, the best number first, ready to be shared out.

### The closer

1. Opens **Tasks** and **Calendar**: today's booked meetings, with everything said before on each lead.
2. Accepts two leads waiting in **Handoffs**.
3. Calls the lead, moves the deal to the next stage in **Deals**.
4. A deal is won: it is marked "Closed won", and both the closer and the caller who booked it are credited.

### The team lead (manager)

1. Opens **Overview** for the team: overdue callbacks, unassigned leads, emails waiting.
2. Shares the new leads out to the callers, or opens the pool for them to claim.
3. Watches **Team**: who is on shift, who is calling, who is on a break or in a meeting.
4. Listens in on a new caller's call, whispers a tip, then scores the call against the checklist.
5. Gets the weekly report by email on Monday.

### The owner

Everything a team lead does, for every team, plus:

- Sets up the agency: hours, teams, clients, numbers, the carrier registration, two-step sign-in for everyone.
- Invites people and gives them roles.
- Decides what each client sees, and who may export.
- Reads the alerts: unusual access, a client asking to change a list.
- Pays for the plan and sets the monthly budgets.

### The solo operator

One person, all of it: brings in a list, checks it, calls it, closes the deal. Caller Whale shows a screen sized for one, without
the team parts in the way.

### The client

Someone the agency calls for: an investor or a brokerage. Signs in and sees only what the agency shared: some leads, a call, a
deal, a file. Approves new lists before they are called, if they asked for that.

---

## Where each part stands

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every part of Caller Whale and its state, in one table. The words are explained in
[the product README](README.md#the-words-for-a-parts-state). Checked against the code. Nothing here has been reviewed: what waits is in [to review](../../2-work/reviews/to-review.md). Update this page when a part changes
state.

> This page says what is **built**. Built is not done: everything built still needs work and review. Whether each server is running on the live server right now is in
> [operations](../../3-company/operations/README.md).

### In pictures

#### Parts by state

```mermaid
pie showData
    title The 76 parts on this page, none done
    "Built, to review" : 38
    "In progress" : 21
    "Planned" : 8
    "Built, simulator, to review" : 5
    "Decided, not built" : 2
    "Scaffold" : 1
    "Built, parked, to review" : 1
```

### The apps

| Part | State | Notes |
| --- | --- | --- |
| Desktop app | In progress | Windows. Mac later. |
| Web app (app.callerwhale.com) | In progress | Same screens as the desktop app. |
| Website (callerwhale.com) | In progress | Sign-up is by invitation. |
| Mobile app | Planned | Not started. |
| Lists app (older) | Built, to review | Replaced for most work by the desktop app. |

### Lists and leads

| Part | State | Notes |
| --- | --- | --- |
| Importing lists | In progress | Upload, column mapping, tidying, repeats. |
| Skip tracing (on the computer) | In progress | Desktop app. |
| Skip tracing (on the server) | Built, to review | For the web app; checks a whole CRM list. |
| Finding new numbers for an owner | Planned | Must not be advertised. |
| Leads, tasks, notes, tags, files | In progress | |
| Handoffs, booking, deals, commissions | In progress | |
| Clients and client approval | In progress | |
| Google Calendar for closers | Built, to review | Needs Google's sign-in set up. |
| Reports and overviews | In progress | |
| Goals for the agency, a team or a person | Built, to review | |
| QA scorecards | Built, to review | Beside the older call reviews. |
| Shifts, attendance, timesheets | Built, to review | Counts once people set a status. Two sections, Timesheets and Shifts. |
| Statuses: Taking calls, Break, Meeting, Off | Built, to review | |
| The agency's own handoff form, filled during the call | Built, to review | |
| Team page: Activity, Goals, Call quality, Time & shifts tabs | Built, to review | Split into sections; the live board needs the phone's address. |
| Calls page and Leads page (queue, filters, call log, lead page) | Built, to review | |
| Give leads: who holds them, take back, random | Built, to review | |
| Website forms, keys, events out | In progress | |
| Referring a lead to another agency | In progress | |
| Leads map | In progress | The server finds each property's place from US Census data. |

### Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator, to review | |
| SIP logins, legs, transfers, codes and the webhook handler | Built, simulator, to review | No real voice yet; live needs the SIP connection. |
| Calls screen through the dialer | Built, to review | The web build is given the dialer's address; the dialer there runs the simulator. |
| Phone panel, Call button, live board | Built, to review | Says "not connected yet" until its own address is set. |
| Real calls to the team's own phones (Option B) | Built, to review | A demo shortcut, off until its numbers are set. |
| Several lines at once, predictive dialing | Decided, not built | Switches managers turn on; "Coming soon" for everyone until the lawyer answers ([dialing style](../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)). |
| The agreed incoming order and limits per lead | Decided, not built | The [calls and texts standard](../../2-work/plans/in-depth/calls-and-texts/README.md), topics 1 and 2. |
| Recording, voicemail drops, machine detection | Built, simulator, to review | Voicemail drops Coming soon until the lawyer answers. |
| Our own voicemail detector, picked by the owner | Built, to review | Not yet proven on real calls. |
| Listen, whisper, take over, transfer | Built, simulator, to review | |
| Texts, threads, templates, scheduled and bulk | Built, simulator, to review | |
| Do-not-call | In progress | |
| Consent to text, contact hours, carrier registration | Built, to review | |
| Calling hours in the lead's own time zone | Built, to review | By the number's area code. |
| Calling rules by area code | Built, to review | Empty until the lawyer's list is entered. |
| Stops and caps per agency, closed countries, texts that may not go out | Built, to review | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Our own SIP server, machine detection, wholesale carriers | Planned | |
| Real calls through Telnyx | Planned | Next. |

### Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | In progress | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built, to review | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | In progress | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built, to review | Captions and translation run on our own speech engine. |
| Website helper chat | In progress | |
| Drafted support replies | Built, to review | For staff. Off until set up. |
| AI assistants (MCP) | Built, to review | |
| AI campaigns | Scaffold | |

### Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | In progress | |
| One sign-in for the website and the web app | Built, to review | |
| Invitation links, open links, names and cards | Built, to review | |
| Access history, end dates, requests, check-up | Built, to review | |
| Roles and what each may see | In progress | |
| Masked numbers, who-opened-what, unusual access | In progress | |
| Leads as CSV | In progress | |
| Call lists, mail lists, PDF reports | Built, to review | No button in the apps yet. |
| Restoring one agency (by staff) | Built, to review | |
| Recycle bin, restoring to a day the owner picks | Built, to review | |
| Data requests (access and delete) | In progress | |
| Legal hold | Built, to review | |
| Billing, plans, budgets | Built, parked, to review | Checkout is not open: nothing is on sale yet. Stripe is built beside Paddle with the owner's payment buttons on the website, and connected to a test account only. |

### Looking after the agencies

| Part | State | Notes |
| --- | --- | --- |
| Staff dashboard: agencies, people, reviews, search, switches, announcements | Built, to review | See [the staff dashboard](in-depth/staff-dashboard.md). |
| Staff dashboard: Members page (search, filters, pages, support actions, notes) | Built, to review | |
| Costs and income: costs, other income, money by month, debts | Built, to review | Owner and cofounders only. |
| Shared do-not-call: staff list, add and download | Built, to review | |
| Staff roles Support and Viewer; second approval | Built, to review | |
| Staff work, customer health, usage and money | Built, to review | Records and reminders; they do not do the thing. |
| Backups and tests that report in | Built, to review | Off until its token is set. |
| Monitoring screens | Built, to review | Off until its token is set. |

---

## Words we use

The words Caller Whale uses, in its screens and its docs. Use these words, and use them this way.

### The words, by kind

```mermaid
mindmap
  root((Words we use))
    People
      Agency, owner, team
      Team lead, deputy
      Caller, closer, researcher
      Client
    Leads
      Lead, list, import
      Repeat, pool
      Stage, next step
    Calling
      Dialer, auto dialing
      Do-not-call, consent
      Voicemail drop
      SIP login, leg, webhook
    Running it
      Goal, scorecard, timesheet
      Founder, legal hold
    Closing
      Handoff, booking
      Deal, pipeline
```

### Every word

| Word | Means |
| --- | --- |
| **Agency** | One customer of Caller Whale: a calling team or company, with its owner, people, teams, leads and plan. In the code: *workspace* or *org*. |
| **Owner** | The one person who owns an agency. |
| **Team** | A group of people inside an agency, with its own team lead, leads and settings. |
| **Team lead** | The manager of a team. A **deputy** helps them. |
| **Caller** | Someone who calls and texts leads. In the code: *agent*. |
| **Closer** | Someone who takes a ready lead forward to a deal. |
| **Researcher** | Someone who brings lists in and checks them. |
| **Client** | Someone the agency calls for (an investor, a brokerage), who sees only what the agency shares. |
| **Lead** | An owner and a property: the person to call, about one property. One owner with three properties is three leads. |
| **List** | A file of leads brought into Caller Whale. In the screens: *source list*. In the code: *project* or *import*. |
| **Import** | Bringing a list in: upload, column mapping, tidying and repeats. |
| **Repeat** | Two rows or leads that are the same owner and property. In the code: *duplicate*. |
| **Pool** | A team's unassigned leads, which callers may claim when the team allows it. |
| **Stage** | Where a lead is: New, Contacted, Interested, Qualified, Closed. A deal has its own stages (see *pipeline*). |
| **Next step** | What happens next with a lead, and when. Every open lead has one. |
| **Callback** | A promise to call a lead again at a time; it becomes a task. |
| **Handoff** | Passing a lead to someone else. It moves only when they accept. |
| **Appointment** | A meeting booked in a closer's free time. A call logged "Transfer" also counts as one. |
| **Deal** | What a closer works towards, through the pipeline's stages to "Closed won" or "Closed lost". |
| **Pipeline** | The stages a deal goes through. By default: Qualified, Appointment, Offer preparation, Offer sent, Negotiation, Under contract, then Closed won or Closed lost. The agency or a client can set their own. |
| **Skip tracing** | In Caller Whale: checking and ranking the phone numbers a lead already has. Not finding new numbers. |
| **Best number** | The phone Caller Whale puts first for a lead: a good mobile before a landline before VoIP. |
| **Do-not-call (DNC)** | A number that must not be called (or texted). From the national registry, the agency's own block list, or Caller Whale's shared list. |
| **Block** | A do-not-call mark on one number, for calls, texts or both. |
| **Consent to text** | Proof that a lead agreed to get texts. Needed before any text goes. |
| **10DLC** | The US carriers' registration for texting from ordinary ten-digit numbers. Every agency registers its own brand. |
| **Auto dialing** | Calling the next lead from a list once the last call's result is saved, after a short countdown. Needs the shift on. |
| **Several lines at once** | Dialing 2 or 3 leads together and connecting to the first who answers. In the industry: *power* or *parallel dialing*. A switch managers turn on, "Coming soon" until the lawyer answers. |
| **Predictive dialing** | Dialing more leads than there are free callers, guessing how many will answer. Only for teams of at least 5; built last. |
| **Abandoned call** | A call a person answers but no caller joins within 2 seconds of their greeting. US rules allow at most 3%. |
| **Shift** | The time a person says they are working, started and ended with the shift indicator. Managers see it live. |
| **Meeting** | A status that counts as work but takes no calls; managers may set a limit. |
| **SIP** | The standard way phone systems set up calls over the internet. Caller Whale uses it to reach a person's browser phone. |
| **SIP login** | A person's own sign-in at the carrier for the browser phone. In the code: *agent credential*, *telephony credential*. |
| **SIP connection** | The place at Telnyx that SIP logins belong to. |
| **SIP address** | Where a SIP leg rings, like `sip:name@sip.telnyx.com`. |
| **SIP code** | The number a failed call comes back with: 486 busy, 404 not in service, and so on. |
| **SIP trunk** | A plain phone line bought over SIP. Planned, with our own SIP server. |
| **Leg** | One side of a call: the lead's, the agent's, a closer's, a team lead's. |
| **Browser phone** | The phone inside the app, over WebRTC (voice in the browser). |
| **Call Control** | Telnyx's way to dial, answer, transfer and hang up by request. |
| **Webhook** | A signed message the carrier sends when something happens. |
| **Wrap-up** | The moment after a call when the caller picks the result and the next step. |
| **Result** | What happened on a call: reached, no answer, voicemail, not interested, callback, do not call, transfer... In the code: *disposition* or *outcome*. |
| **Voicemail drop** | A recorded message left on an answering machine in one click. "Coming soon" until the lawyer answers. |
| **Machine detection** | Telling a person from an answering machine in the first seconds of an answer. Standard, premium, or our own later. |
| **Masked number** | A phone shown as "••• 1234" to people who should not see it whole. |
| **Second step** | The extra sign-in check after the password: an authenticator code, a code by email or Telegram, or approval on another device. In the code: *MFA*. |
| **Simulator** | A pretend Telnyx inside Caller Whale, used to try calls and texts end to end without real phone lines. |
| **Telnyx** | The phone carrier Caller Whale's calls and texts go through. |
| **Live board** | The managers' view of who is available, on a break or on a call, with the live calls. Shift and Meeting are decided, not built. |
| **Goal** | A number to reach per day, week or month, for the agency, a team or a person. |
| **Scorecard** | A checklist with points a call is scored against. |
| **Timesheet** | A person's worked and break time per day, corrected and approved by a manager. |
| **Open link** | An invitation without an email address: the first person to open it and sign in gets it. |
| **Founder** | Caller Whale's owner or cofounder. |
| **System admin, Support, Viewer, Tester** | Caller Whale's other staff roles; see [the staff dashboard](in-depth/staff-dashboard.md#who-may-open-it). |
| **Second approval** | The owner's or cofounder's yes before a dangerous action another staff member asks for runs. Their own never wait. |
| **Legal hold** | Staff's mark on an agency: none of its leads can be deleted until it is lifted. |
| **Traceback** | A carrier or regulator asking who made a call. |
| **Practice agency** | An agency with made-up leads whose calls and texts stay stopped. |
| **Heartbeat** | A backup or a test reporting that it ran. |
| **Scaffold** | A part of the code that exists as an empty service, with nothing it should do built yet. |
| **Caller Whale** | Always two words, capital C and W. **Turf** is the old project name and stays inside the code only; the repository is named Caller-Whale. |

---

## The path of a lead

From a list someone brings in, to a won or lost deal. The at-a-glance version is in
[how it works](at-a-glance/how-it-works.md); this one shows who does each step and where a lead can stop.

**State:** as designed. Calls and texts are tried with the simulator; see [where each part stands](in-depth/status.md).

### From a list to a caller

```mermaid
flowchart TD
    subgraph R["Researcher"]
        A["Upload a list"] --> B["Say what each column is"]
        B --> C{"A repeat?"}
        C -->|"Surely"| C1["Merged into one lead"]
        C -->|"Maybe"| C2["The person decides"]
        C -->|"Another team's lead"| C3["Waits for the owner or an admin"]
        C -->|"No"| C4["A new lead"]
        C1 & C2 & C4 --> D["Check the numbers<br/>(skip tracing, in the desktop app)"]
        C3 -->|"decided"| D
    end
    D --> CL{"A client who approves<br/>lists first?"}
    CL -->|"Yes"| AP["Waits: no calls or texts<br/>until the client approves"] --> E
    CL -->|"No"| E
    subgraph M["Team lead"]
        E["In the team's pool,<br/>unassigned"] --> F{"Share out,<br/>or let claim?"}
        F -->|"Share out"| G["The lead has an owner"]
        F -->|"A caller claims it,<br/>under their limit"| G
    end
    G --> H["To the caller"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C3,AP wait
    class C,CL,F ask
```

### From the caller to interested

```mermaid
flowchart TD
    H["Call or text"] --> I["The result, a note,<br/>and the next step"]
    I --> J{"Result"}
    J -->|"No answer, voicemail"| K0["Tried again later"] --> H
    J -->|"Call back"| K["A callback task<br/>with a date"] --> H
    J -->|"Wrong number,<br/>disconnected"| WN{"Another number<br/>on the lead?"}
    WN -->|"Yes"| H
    WN -->|"No"| NN["No number left to call"]
    J -->|"Not interested"| X["Lead closed"]
    J -->|"Do not call"| Y["❌ Number blocked for<br/>the whole agency"]
    J -->|"Interested"| L["Passed on"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class Y,NN stop
    class K,K0 wait
    class J,WN ask
```

### From interested to a deal

```mermaid
flowchart TD
    L{"Book or<br/>hand off?"} -->|"Book"| BK{"A closer with<br/>a free time?"}
    L -->|"Hand off"| HO{"Does the closer<br/>accept?"}
    BK -->|"Yes"| M["A meeting"] --> O["A deal in the pipeline"]
    BK -->|"No"| C["Back with the caller"]
    HO -->|"No"| C
    HO -->|"Yes"| O
    O --> P{"How does it end?"}
    P -->|"Won"| W["✅ Closer and caller credited,<br/>the lead closes"]
    P -->|"Lost, with a reason"| LO["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class LO stop
    class C wait
    class L,BK,HO,P ask
```

### Where a lead can stop early

| Where | Why | What happens |
| --- | --- | --- |
| Import | A row matches a lead another team holds | It waits; the owner or an admin decides. |
| Skip tracing | Every number is blocked or bad | The lead stays, with no number to call. |
| Before a call | The client has not approved the list yet | Nobody calls or texts it. |
| Before a text | No consent to text | Calls only. |
| On a call | "Do not call" | The number is blocked for every lead of the agency. |

---

## A list import

What happens between "upload" and "the leads are ready", and which part of Caller Whale does each step. The product side is in
[lists and importing](in-depth/lists-and-importing.md).

**State:** in progress, not finished.

### What the person sees

```mermaid
flowchart TB
    A["Pick a file"] --> B["Uploading, in pieces"]
    B -->|"line drops"| B2["Carries on where it stopped"] --> B
    B -->|"not finished in 48 hours"| X["❌ Cancelled"]
    B -->|"all pieces in"| R["Read once"]
    R --> RQ{"Readable?"}
    RQ -->|"No"| F["❌ Failed, with the reason"]
    RQ -->|"Yes"| C["Say what each column is"]
    C --> D["Loading and tidying"]
    D --> E{"Possible repeats?"}
    E -->|"Yes"| G["Decide on each"] --> M["Ready to add"]
    E -->|"No"| M
    E -->|"Nothing new in it"| N["✅ Done: every row was<br/>already there"]
    M --> MM["Merging into leads"] --> OK["✅ Leads ready in the team"]
    C & G & M -->|"cancelled"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK,N good
    class X,F stop
    class RQ,E ask
```

### Behind the screen

```mermaid
sequenceDiagram
    actor P as Person
    participant App as CRM app
    participant G as Gateway
    participant Up as importing-lists<br/>(upload)
    participant W as importing-worker
    participant Core as crm-core
    participant DB as CRM database

    P->>App: Pick a file
    App->>G: Start upload
    G->>Up: Start upload
    Up->>Core: May this person import here?
    Core-->>Up: Yes
    loop Every 1 MB piece
        App->>Up: Piece, with its checksum
        Up-->>App: Kept
    end
    App->>Up: Done
    Up->>DB: Queue the import
    W->>DB: Take the next import
    W->>Up: Fetch the pieces
    W->>W: Read once: headings, samples
    W->>DB: Ask about the columns
    App->>P: What is each column?
    P->>App: Answers
    App->>Core: Save the answers
    W->>W: Read again, tidy phones,<br/>best number first
    W->>DB: Store kept columns only,<br/>find repeats
    App->>P: These might be repeats
    P->>App: Decisions
    App->>Core: Merge into leads
    Core->>DB: New leads, unassigned in the team
    Core-->>App: Live update: leads ready
```

### Rules on the way

- A piece is checked against its size and checksum; a restart carries on with the pieces already there.
- Columns that were not kept are never stored.
- The original file is kept 30 days, then deleted. Cancelled and failed imports are deleted at once.
- A row matching another team's lead waits for the owner or an admin.
- Within 24 hours, an import nobody has worked can be removed in one go.

---

## How a number is checked

What skip tracing does with each phone number of a lead. The product side is in
[skip tracing](in-depth/skip-tracing.md).

**State:** in progress, not finished in the desktop app (`engines/skip-engine`).

### The five steps on screen

```mermaid
flowchart LR
    A["Step 1: Phone columns"] --> B["Step 2: Call outcomes"]
    B --> C["Step 3: Warning signs"]
    C --> D["Step 4: Results"]
    D --> E["Step 5: Save a checked copy"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### One number

```mermaid
flowchart TD
    N["A phone number<br/>from the list"] --> V{"A real number?"}
    V -->|"No"| Wr["Wrong"]
    V -->|"Yes"| H{"Earlier calls<br/>on this number?"}
    H -->|"Wrong number, wrong<br/>person, disconnected"| Wr
    H -->|"Reached the person"| Co["Corroborated"]
    H -->|"Both"| Su["Suspicious,<br/>with the reason"]
    H -->|"None, voicemail,<br/>no answer"| W{"Warning signs?<br/>(unused block, many names, ...)"}
    W -->|"Yes"| Su
    W -->|"No"| Un["Unverified:<br/>nothing against it"]
    Wr & Co & Su & Un --> D{"On a do-not-call list<br/>(registry file, agency's blocks)?"}
    D -->|"Yes"| B["❌ Blocked, whatever<br/>its quality"]
    D -->|"No, but wrong"| B2["❌ Not recommended"]
    D -->|"No"| R["Ranked: quality,<br/>then fewer warnings"]
    R --> Best["✅ The best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B,B2 stop
    class Best,Co good
    class Su wait
    class V,H,W,D ask
```

### Reading a call status

```mermaid
flowchart TD
    S["A call status from a dialer,<br/>e.g. 'LVM' or 'DNC: interested'"] --> D1{"Decided before<br/>in this project?"}
    D1 -->|"Yes"| Use["✅ Use that decision"]
    D1 -->|"No"| D2{"Every word understood, and<br/>not do-not-call with another meaning?"}
    D2 -->|"Yes"| Settle["✅ Settled"]
    D2 -->|"No"| Model["A local model confirms or flags;<br/>it never decides alone"]
    Model --> Ask["A person decides"]
    Ask -->|"kept for next time"| Use
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Use,Settle good
    class Ask wait
    class D1,D2 ask
```

Do-not-call is never dropped on a guess.

---

## A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

This page shows what the code does today. The agreed standard adds checks that are decided, not built: the shift on and the voice
check passed, the lines kept for incoming calls (20% of the agency's limit, split by team), and at most 2 calls a lead in 24 hours,
6 in total, 4 hours apart ([how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md),
[dialing style](../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)).

### The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["Does their role<br/>allow calls?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| C["May this lead be called? Not blocked,<br/>the client has approved the list, calls not stopped<br/>or over a cap, the area code's rules"]
    C -->|"No"| X
    C -->|"Yes"| K["A number in a<br/>country that is open?"]
    K -->|"No"| X
    K -->|"Yes"| L["Under the agency's<br/>calls at once?"]
    L -->|"No"| X
    L -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time)?"]
    E -->|"No"| X
    E -->|"Yes"| G["Minutes left<br/>in the budget?"]
    G -->|"No"| X
    G -->|"Yes"| H["Dial the CRM's own<br/>copy of the number"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class B,C,D,E,G,K,L ask
    class A person
```

### The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer
    participant Core as crm-core
    participant T as Telnyx or<br/>the simulator
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: The lead, the number, the rules
    alt A check fails
        D-->>App: Refused, with the reason
        App-->>C: Shows why
    else Every check passes
        D->>T: Dial
        T->>L: Rings
        alt A person answers
            T-->>D: Answered
            D->>T: Transfer to the caller's SIP address
            T->>C: The SIP leg rings the browser phone, which answers
            D->>T: Play the notice and record, if switched on
            C->>L: They talk
            T-->>D: Hung up
            C->>App: Result, note, next step
            App->>D: The result
        else A machine, and a voicemail was picked
            T-->>D: Machine, then its beep
            D->>T: Play the voicemail
            T-->>D: Played
            D->>T: Hang up
        else A machine, no voicemail picked
            T-->>D: Machine
            D->>T: Hang up
        else Nobody, busy, not in service
            T-->>D: Hung up, with the reason
        end
        D->>D: Wait a few seconds for late messages
        Note over D: A person answered and no result yet: wait 10 minutes, then Reached
        D->>Core: Log the call, once
        Core->>Core: Stage, callback task, do-not-call, numbers
        Core-->>App: The lead updates
    end
```

### How the result is decided

```mermaid
flowchart TD
    H["The call ended"] --> T{"Passed to a closer<br/>who answered?"}
    T -->|"Yes"| R1["Transfer"]
    T -->|"No"| A{"Answered?"}
    A -->|"Yes"| M{"By what?"}
    M -->|"Machine"| R2["Voicemail"]
    M -->|"Fax"| R3["Wrong number"]
    M -->|"Silence"| R4["Dead call"]
    M -->|"A person"| P{"Did the caller<br/>pick a result?"}
    P -->|"Yes"| R5["What they picked"]
    P -->|"Not in 10 minutes"| Q{"Did the call drop?"}
    Q -->|"Yes"| R4
    Q -->|"No"| R6["Reached"]
    A -->|"No"| N{"Why not?"}
    N -->|"Not in service"| R7["Disconnected"]
    N -->|"Busy or rejected"| R8["Not available"]
    N -->|"The carrier failed"| R4
    N -->|"Rang out, or hung up first"| R9["No answer"]
    R1 & R2 & R3 & R4 & R5 & R6 & R7 & R8 & R9 --> L["Logged on the lead, once"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L good
    class T,A,M,P,Q,N ask
```

### Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| Fax | Wrong number |
| Silence, or the carrier failed | Dead call |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |

The SIP legs, the codes and the webhook handler behind this: [SIP and the browser phone](../flow-charts/in-depth/sip-and-the-browser-phone.md).

---

## A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. This page shows the code as it is; how it must work was agreed on
2026-12-01: [how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md).

### Who it rings

```mermaid
flowchart TB
    L["A lead calls a number"] --> N{"Is it one of an<br/>agency's numbers?"}
    N -->|"No"| X["Not connected"]
    N -->|"Yes"| K{"Does the caller match<br/>a lead?"}
    K -->|"No"| O{"The number's owner<br/>available?"}
    O -->|"Yes"| R0["Rings the number's owner"]
    O -->|"No"| V["Voicemail is recorded"]
    K -->|"Yes"| A{"The lead's own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team available?"}
    B -->|"Yes"| R2["Rings that agent"]
    B -->|"No"| C{"A team lead, or then<br/>a deputy, available?"}
    C -->|"Yes"| R3["Rings them"]
    C -->|"No"| V
    R0 & R1 & R2 & R3 --> Q{"Do they pick up?"}
    Q -->|"Yes"| T["They talk; logged on the lead"]
    Q -->|"No"| M["The call ends: nobody else is rung"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T good
    class X,M stop
    class V wait
    class N,K,O,A,B,C,Q ask
```

### Behind the screen

```mermaid
sequenceDiagram
    actor L as Lead
    participant T as Telnyx or the simulator
    participant D as dialer-sms
    participant Core as crm-core
    actor A as Agent
    L->>T: Calls the agency's number
    T->>D: Incoming call, signed message
    D->>T: Answer
    D->>Core: Which lead is this, and who works it?
    Core-->>D: The agent, the team, its leads and deputies
    D->>D: Who is available, with a SIP login?
    alt Somebody is
        D->>T: Transfer to the first one's SIP address
        T->>A: The SIP leg rings their browser phone
        A->>L: Talk
        T-->>D: Hung up
        D->>Core: Log the call
    else Nobody is
        D->>T: Record a voicemail
        T-->>D: The recording
        D->>Core: The recording, on the lead
    end
```

It rings **one** person: the first available one, in that order. Nothing yet rings the next one when that person does not pick up
(task [TEL-33](../../2-work/tasks/engineering/in-depth/calls-and-texts.md)). The dialer answers every incoming call itself before ringing anyone, so a call that ends in voicemail, or that nobody picks
up, is logged as **Reached** today: that is a question for the [review](../../2-work/reviews/to-review.md). Available means their status says so and they have a SIP login. Whether their
browser phone is connected at that moment is not checked: see [SIP and the browser phone](../flow-charts/in-depth/sip-and-the-browser-phone.md).

A lead's number is matched to the lead, so the call opens on the right page.

---

## SIP and the browser phone

How a person's voice gets on a call: the SIP login, the browser phone, the SIP legs the dialer adds, and the handler that reads what the
carrier reports. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md#sip-and-the-browser-phone).

**State:** built and tried with the simulator, needs work and review. The simulator has no audio, so no voice has gone through it yet.
Code: `services/telnyx` (server.go, calls.go, live.go, outcome.go, telnyx.go), `apps/crm/src/remote/phone.ts`.

### Who connects to what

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

### Getting a SIP login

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

### The browser phone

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

### The SIP legs

The call with the lead is one leg. Each person who joins is another, told apart by the `client_state` the dialer gives it.

| Leg | Rings | Started by | `client_state` |
| --- | --- | --- | --- |
| The lead's | The lead's number | Dialing, or the lead calling in | the call's id |
| The agent's | `sip:<their login>@sip.telnyx.com` | A person answering, or an incoming call | `<id>:agent` |
| A closer's | A phone number or a SIP address | The agent transferring | `<id>:transfer` |
| A team lead's | `sip:<their login>@sip.telnyx.com` | Listen, whisper or take over | `<id>:join:<join id>` |

#### The agent's leg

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
their browser phone is connected at that moment (task [TEL-38](../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

This page shows what the code does today. The agreed standard differs: an incoming call rings the lead's own caller for 12 seconds, then
everyone on the number at once, and a person's calls are active in one place only
([how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md)).

#### A transfer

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
[TEL-37](../../2-work/tasks/engineering/in-depth/calls-and-texts.md)).

#### Listen, whisper, take over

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

### The webhook handler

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

### What each call event does

| Event | The dialer |
| --- | --- |
| `call.initiated`, incoming | Answers it |
| `call.answered`, outgoing, machine detection off | Puts the agent's SIP leg through |
| `call.answered`, incoming | Rings the first available person's SIP leg, or records a voicemail (today; the standard order is in [how a caller calls](../../2-work/plans/in-depth/calls-and-texts/01-how-a-caller-calls.md#5-who-an-incoming-call-rings-d397)) |
| `call.answered`, outgoing, recording on | Plays the notice, then records |
| `call.answered`, incoming, recording on | Plays the notice before anyone is rung, and records once somebody takes the call |
| Machine detection ended: a person | Puts the agent's SIP leg through |
| Machine detection ended: a machine, no voicemail picked | Hangs up |
| Greeting ended, voicemail picked | Plays it, then hangs up |
| `call.transcription` | Keeps the caption line and reads it for signals |
| `call.recording.saved` | Keeps the recording's link, and tells the CRM |
| `call.hangup` on the lead's leg | Settles the call a few seconds later |

Machine detection that is **not sure** puts nobody through and hangs up on nobody: whether the agent should hear it is a question for the
[review](../../2-work/reviews/to-review.md).

### What a SIP code means for the lead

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

### What has to be set up

| At Telnyx | Setting | For |
| --- | --- | --- |
| A Call Control application, with the webhook address | `TELNYX_CONNECTION_ID` | Calls |
| A **credential SIP connection** | `TELNYX_SIP_CONNECTION_ID` | The browser phone |
| The public key | `TELNYX_PUBLIC_KEY` | Checking webhooks |
| The API key | `TELNYX_API_KEY` | Every request |

Steps: [services/telnyx/README.md](../../../services/telnyx/README.md). The browser also needs the microphone, which the web app allows,
and a path to `rtc.telnyx.com`, which its security header allows only when calling is set up.

### Later: our own SIP server

Planned, not started ([the messaging plan](../../2-work/plans/in-depth/messaging-sms-voice.md#carriers-in-order-decided-2026-11-14), stages C to E):
our own telephony (Asterisk or similar), which lets the app talk to our server, our own machine detection, and wholesale SIP carriers.

---

## A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### May it be sent?

```mermaid
flowchart TD
    A["A caller writes a text<br/>(or picks a template)"] --> R{"Does their role allow texting,<br/>and is the agency's texting<br/>approved and not suspended?"}
    R -->|"No"| X["❌ Refused, with the reason"]
    R -->|"Yes"| P{"Link shortener, refused topic<br/>or a request for secrets?"}
    P -->|"Yes"| X
    P -->|"No"| S{"Is this person the<br/>thread's sender?"}
    S -->|"No"| X
    S -->|"Yes"| B{"Blocked or opted out,<br/>list not approved yet,<br/>or country closed?"}
    B -->|"Yes"| X
    B -->|"No"| W{"Is a reply waiting<br/>to be read as stop or not?"}
    W -->|"Yes"| X
    W -->|"No"| C{"Consent to text, and contact<br/>in the last 6 months?"}
    C -->|"No"| X
    C -->|"Yes"| OK["✅ It may be sent"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class OK good
    class R,P,S,B,W,C ask
```

### When it goes

```mermaid
flowchart TD
    OK["It may be sent"] --> T{"Now or later?"}
    T -->|"Now"| H{"Inside the<br/>lead's hours?"}
    H -->|"No"| X["❌ Refused: schedule it"]
    H -->|"Yes"| U{"Room in<br/>the budget?"}
    U -->|"No"| X2["❌ Refused: ask for more"]
    U -->|"Yes"| G["Sent through Telnyx"]
    T -->|"Later"| Q["Scheduled, moved<br/>inside the lead's hours"]
    Q -->|"its time comes"| RC{"Still allowed, and<br/>room in the budget?"}
    RC -->|"No"| CA["❌ Cancelled, with the reason"]
    RC -->|"Yes"| G
    G --> DL{"Delivered?"}
    DL -->|"Yes"| D1["✅ Delivered"]
    DL -->|"No"| FA["❌ Failed, shown in the thread"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,X2,CA,FA stop
    class D1 good
    class Q wait
    class T,H,U,RC,DL ask
```

### A reply comes in

```mermaid
flowchart TD
    R["The lead replies"] --> M["Kept, and matched to the lead"]
    M --> CP{"Does it complain<br/>(spam, lawyer, report)?"}
    CP -->|"Yes"| CO["Counts against the<br/>agency's texting standing"]
    CP -->|"No"| S{"What does it say?"}
    CO --> S
    S -->|"Only an opt-out"| B1["❌ Blocked at once:<br/>texts, calls or both"]
    S -->|"An opt-out word<br/>inside a sentence"| B2["Nothing more is sent"]
    B2 --> Z{"The sender decides"}
    Z -->|"It is an opt-out"| B1
    Z -->|"It is not"| T["In the lead's thread"]
    S -->|"START"| B3["Lifts the block<br/>a reply made"] --> T
    S -->|"Anything else"| T
    T --> W{"Answered within the<br/>agency's wait (15 minutes)?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| N["The team's leads and deputies are told"]
    N --> OK2["They answer, or take the thread over"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B1 stop
    class OK good
    class B2,N wait
    class CP,S,Z,W ask
```

### Who sends in a thread

One person sends in each lead's thread: the lead's caller. A team lead, deputy, admin or the owner can take it over, hand it back,
or be asked to hand it back. Internal notes in the thread are never sent to the lead.

---

## A text thread

Who sends a lead's texts, who may take the thread over, and what happens to a reply nobody answers. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### One thread, one sender

```mermaid
flowchart TB
    I["Internal notes,<br/>never sent to the lead"] -.->|"beside"| T["A lead's texts:<br/>one thread"]
    T --> S["The sender:<br/>the lead's agent"]
    S -->|"someone above takes it over"| O["The holder: owner or admin,<br/>then team lead, then deputy, by rank"]
    O -->|"hands it back, or leaves<br/>a reply too long"| S
    S -->|"asks for it back"| O
    S -->|"the lead gets a new owner"| N["The new owner<br/>becomes the sender"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,O,N person
```

### A reply nobody answers

```mermaid
flowchart TB
    R["The lead replies"] --> Q{"Inside working hours?"}
    Q -->|"No"| H["The wait stops until<br/>the hours start again"] --> W
    Q -->|"Yes"| W{"Answered within the agency's<br/>wait? 15 minutes by default"}
    W -->|"Yes"| OK["✅ Nothing to do"]
    W -->|"No"| K{"Who holds the thread?"}
    K -->|"The agent"| L{"Does the team have<br/>leads or deputies?"}
    K -->|"Someone who took it over"| B["It returns to the agent,<br/>and both are told"]
    L -->|"Yes"| A["They are told"]
    L -->|"No"| O["The owner is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class H,A,O,B wait
    class Q,W,K,L ask
```

### Scheduled and bulk texts

```mermaid
flowchart TB
    S["One text with a send time"] --> C{"The same checks<br/>as sending now"}
    BU["One text to up to 500 leads:<br/>owner, admins, team leads"] --> E["Each lead on its own"] --> C
    C -->|"Fail"| N["❌ Not scheduled:<br/>listed with the reason"]
    C -->|"Pass"| H["Scheduled, moved inside<br/>the lead's hours"]
    H -->|"its time comes"| R{"Still allowed? Not blocked,<br/>the sender still may,<br/>room in the budget"}
    R -->|"Yes"| G["✅ Sent"]
    R -->|"No"| X["❌ Cancelled, with the reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class N,X stop
    class G good
    class H wait
    class C,R ask
```

---

## Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### A reply that says stop

```mermaid
flowchart TB
    R["A reply from a lead"] --> Q{"What does it say?"}
    Q -->|"stop texting me"| T["❌ Texts blocked at once"]
    Q -->|"stop calling me"| C["❌ Calls blocked at once"]
    Q -->|"STOP, leave me alone"| B["❌ Both blocked at once"]
    Q -->|"an opt-out word<br/>inside a sentence"| W["Nothing is sent"]
    Q -->|"anything else"| OK["An ordinary reply"]
    W --> D{"The thread's sender<br/>decides"}
    D -->|"It is an opt-out"| B
    D -->|"It is not"| OK
    T & C & B --> L["On the agency's block list"]
    L --> U{"How it can be lifted"}
    U -->|"the lead texts START"| OK2["The block their own<br/>reply made is lifted"]
    U -->|"the owner or an admin,<br/>with a reason"| OK3["Lifted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T,C,B,L stop
    class W wait
    class OK,OK2,OK3 good
    class Q,D,U ask
```

The carrier sends the STOP confirmation on registered numbers.

### On a call

```mermaid
flowchart TB
    L["The lead says<br/>don't call me"] --> K{"Captions on?"}
    K -->|"Yes"| C["Captions spot it, and the wrap-up<br/>pre-selects Do not call"]
    K -->|"No"| M["The agent picks<br/>Do not call"]
    C --> A{"Does the agent<br/>confirm?"}
    A -->|"No"| N["They pick another result:<br/>nothing is blocked"]
    A -->|"Yes"| W{"Who did the lead mean?"}
    M --> W
    W -->|"This agency"| X["❌ Blocked for the agency"]
    W -->|"Anyone"| Y["❌ Blocked for the agency, and<br/>sent to Caller Whale's shared list"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,Y stop
    class K,A,W ask
```

### Texting standing, over 30 days

```mermaid
flowchart TB
    OK["In good standing"] --> J{"Over 30 days, at least 100 texts:<br/>above a line?"}
    J -->|"No"| OK
    J -->|"Yes"| W["Warned"]
    W -->|"above the next line,<br/>a day or more later"| L["Limited:<br/>100 texts a day"]
    L -->|"above the next line,<br/>a day or more later"| S["❌ Suspended:<br/>no texts"]
    W -->|"7 calm days"| OK
    L -->|"7 calm days"| OK
    S -->|"the owner may appeal"| R{"Caller Whale's staff<br/>review it"}
    R -->|"Ended"| OK
    R -->|"Kept"| S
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
    class J,R ask
```

The standing is checked every 10 minutes.

---

## Getting ready to text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it texts. Calls do not need it. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits a company
    not_submitted --> code_needed: The owner submits as an individual
    code_needed --> brand_pending: The code from the text is entered
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> brand_pending: An individual registers a company
    approved --> campaign_failed: Suspended by the carriers
    approved --> [*]
```

### What it allows

```mermaid
flowchart TB
    S["✅ The agency may call"] --> K{"Company or individual?"}
    K -->|"A company"| B{"Brand verified?"}
    K -->|"An individual"| I["Enters the code<br/>texted to their mobile"] --> B
    B -->|"Refused"| F["Corrected and<br/>sent again"] --> B
    B -->|"Not yet"| N["Calls only"] -->|"checked every 10 minutes"| B
    B -->|"Yes"| P{"Campaign approved?"}
    P -->|"Refused"| G["Corrected and<br/>sent again"] --> P
    P -->|"Not yet"| O["Calls only"] -->|"checked every 10 minutes"| P
    P -->|"Yes, a company"| A["All its numbers are<br/>put on the campaign"] --> T["✅ The agency may text"]
    P -->|"Yes, an individual"| A1["One number is put<br/>on the campaign"] --> T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,T good
    class N,O,F,G wait
    class K,B,P ask
    class I person
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.

An individual who registers a company later keeps texting from the old registration until the new one is approved. Then every number moves to it and the old one is ended.

---

## Budgets for calls and texts

How a call or a text is checked against the month's budgets before it goes, and charged after. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built, needs work and review. Billing is built and parked, so budgets are not switched on yet.

### Checked before, charged after

```mermaid
sequenceDiagram
    actor P as Person
    participant D as dialer-sms
    participant B as billing
    P->>D: Call or text a lead
    D->>B: Check only: the team, the person, the client
    alt Room left in all of them
        B-->>D: Yes
        D->>D: The call or text goes
        opt It was answered, or sent
            D->>B: Charge it once, talk time rounded up to the minute
        end
    else One is used up
        B-->>D: Refused, naming which one
        D-->>P: Why, and how to ask for more
        P->>B: Ask to raise it
    end
```

### Who sets them

```mermaid
flowchart TB
    O["Owner and admins set budgets<br/>per team, person or client;<br/>team leads for their people"] --> U["Calls, texts and AI<br/>use them up"]
    U --> Q{"Room left this month?"}
    Q -->|"Yes"| G["✅ It goes, then it is counted"] --> U
    Q -->|"No"| R["Refused, naming which budget"]
    R --> A["The person asks to raise it"]
    A --> D{"Whoever set it<br/>decides"}
    D -->|"Raises it"| U
    D -->|"Leaves it"| W["Waits for next month"] --> U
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
    class Q,D ask
```

---

## A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: The caller asks, with a note
    Requested --> Accepted: The other person, or a manager, accepts
    Requested --> Declined: They decline
    Requested --> Cancelled: The caller, or a manager, cancels
    Accepted --> [*]: The lead, its open tasks and a deal are theirs
    Declined --> [*]: The lead stays with the caller
    Cancelled --> [*]: The lead stays with the caller
```

A handoff stays inside the lead's team.

What is checked before it is asked:

```mermaid
flowchart TB
    A["Hand this lead on"] --> B{"Is the lead<br/>theirs to hand on?"}
    B -->|"No"| X["❌ Refused, with the reason"]
    B -->|"Yes"| C{"May the other person accept handoffs,<br/>and are they in the lead's team?"}
    C -->|"No"| X
    C -->|"Yes"| D{"The list's qualification<br/>details filled in?"}
    D -->|"No"| X
    D -->|"Yes"| E{"Already an open handoff<br/>on this lead?"}
    E -->|"Yes"| X
    E -->|"No"| OK["✅ Requested, due in 2 days"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class B,C,D,E ask
```

### Booking a meeting

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant Core as crm-core
    participant Cal as Google Calendar<br/>(if connected)
    actor Cl as Closer

    C->>App: Book a meeting for this lead
    App->>Core: Free times of the team's closers
    opt The closer connected Google Calendar
        Core->>Cal: When are they busy?
        Cal-->>Core: Busy times, nothing else
    end
    alt Nobody has a free time
        Core-->>App: No free times
    else There are free times
        Core-->>App: Free slots, inside each closer's hours
        C->>App: Pick a slot
        App->>Core: Book it
        alt The slot was taken meanwhile
            Core-->>App: Pick another
        else Still free
            Core->>Core: The appointment, and a task for the closer
            Core->>Cal: An event, never with the lead's name
            Core-->>Cl: A new appointment
        end
    end
    opt Cancelled by the caller, the closer or a team lead
        Core->>Core: The appointment and its task go
        Core->>Cal: The event goes
    end
```

### Then the deal

```mermaid
flowchart LR
    H["Accepted"] --> D["A deal, in Qualified"]
    B["Booked"] -->|"the closer works it"| D
    D --> S["Through the stages"]
    S --> W["✅ Closed won"]
    S --> L["❌ Closed lost,<br/>with a reason"]
    W --> K["Closer and booking caller<br/>credited; lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class L stop
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.

---

## A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### The stages

```mermaid
stateDiagram-v2
    state "Open" as Open {
        state "Offer preparation" as OfferPrep
        state "Offer sent" as OfferSent
        state "Under contract" as Contract
        [*] --> Qualified
        Qualified --> Appointment
        Appointment --> OfferPrep
        OfferPrep --> OfferSent
        OfferSent --> Negotiation
        Negotiation --> Contract
    }
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Open
    Open --> Won: won, from any stage
    Open --> Lost: lost, from any stage, with a reason
    Won --> Open: moved back, the credit is taken back
    Lost --> Open: moved back
    Won --> [*]
    Lost --> [*]
```

The arrows between stages show the usual order; a deal can be set to any stage. These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

### When it is won

```mermaid
flowchart TB
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    C --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    W -->|"moved back to an open stage"| U["The credit is taken back<br/>and the lead opens again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W good
    class U wait
    class K ask
```

Caller Whale counts commissions; it never pays anyone.

---

## An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

### Setting up the domain

```mermaid
flowchart TB
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Records found?"}
    C -->|"Not yet"| W["Waits; check again"] --> C
    C -->|"Yes"| P{"Postal address set?"}
    P -->|"No"| S["Set it first: every<br/>email carries it"] --> P
    P -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W,S wait
    class C,P ask
```

### Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    alt No verified domain, no address, or the lead unsubscribed
        Core-->>P: Refused, with the reason
    else Allowed
        Core->>S: Plain text, signed, postal address, unsubscribe link
        S->>L: The email
        alt The lead replies
            L->>S: A reply
            S->>Core: The reply
            Core->>Core: On the lead, without the quoted email
            opt Nobody answers in 15 minutes
                Core->>Core: A task for the team lead
            end
        else The lead unsubscribes
            L->>Core: Presses the link and confirms
            Core->>Core: Address blocked for the whole agency
        else Nothing comes back
            Note over Core: A click on a link is counted, an open never is
        end
    end
```

Clicks are counted. Opens are never tracked. An unsubscribe blocks the address for the whole agency.

---

## A team chat message

How a message in the Inbox reaches the rest of the team. The product side is in [team chat and inbox](in-depth/team-chat-and-inbox.md).

**State:** in progress, not finished.

### A message, live

```mermaid
sequenceDiagram
    actor A as Sender
    participant App as CRM app
    participant M as messaging
    participant Z as authz
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>Z: Is the sender in this workspace?
    alt No
        M-->>App: Refused
    else Yes
        M->>M: Saves the message, and a row in its outbox
        M-->>App: Saved
        L->>M: Reads the outbox
        L-->>B: Something changed in this chat
        B->>M: Asks for the new messages
        M-->>B: The messages they may see
    end
```

### If the live link drops

```mermaid
flowchart TB
    S["The Inbox is open"] --> D{"Live link up?"}
    D -->|"Yes"| P["Messages arrive at once"] --> D
    D -->|"No"| Q["The Inbox asks the messaging<br/>service every few seconds"]
    Q --> OK["A missed message is<br/>only a short delay"]
    Q -->|"the link comes back"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P,OK good
    class Q wait
    class D ask
```

---

## An invitation

From making the link to the access ending. The product side is in
[accounts, security and billing](in-depth/accounts-security-billing.md#invitations).

**State:** built, needs work and review. The signed-in steps of the invitation page were not clicked through when it was built.

### Before the link works

```mermaid
flowchart TD
    A["An invitation is made"] --> K{"Which kind?"}
    K -->|"Into an agency,<br/>by a team lead"| S{"Does the owner want<br/>to approve these?"}
    S -->|"Yes"| W["Waits for the owner or an admin:<br/>not emailed, the link answers not found"]
    S -->|"No"| L["The link works"]
    K -->|"Into an agency,<br/>by the owner or an admin"| L
    K -->|"Into the management, giving<br/>system admin or an agency"| F{"Sent by the owner<br/>or cofounder?"}
    F -->|"No"| W2["Waits for the owner<br/>or cofounder"]
    F -->|"Yes"| L
    K -->|"Into the management,<br/>anything else"| L
    W -->|"Approved"| L
    W2 -->|"Approved"| L
    W -->|"Refused"| X["❌ Ended"]
    W2 -->|"Refused"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class L good
    class X stop
    class W,W2 wait
    class K,S,F ask
```

### Opening a link with an email

```mermaid
flowchart TD
    A["Open a link with<br/>an email on it"] --> V{"Waiting, and<br/>not ended or declined?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| C{"Signed in?"}
    C -->|"As someone else"| E["Nothing given:<br/>sign out first"]
    C -->|"No"| D["Sign in or sign up, the address<br/>filled in and locked"]
    C -->|"With that address"| OK["✅ Access given"]
    E -->|"signed out"| D
    D --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class E wait
    class V,C ask
```

### Opening an open link


```mermaid
flowchart TD
    A["Open a link<br/>without an email"] --> V{"Waiting, and<br/>not ended or used?"}
    V -->|"No"| X["❌ Does not work"]
    V -->|"Yes"| O{"The sender, a founder or<br/>someone with a staff role?"}
    O -->|"Yes"| N["A message; the link<br/>stays open"]
    O -->|"No"| H["They sign in or sign up,<br/>and the link is theirs"]
    H --> M{"Email confirmed?"}
    M -->|"Yes"| OK["✅ Access given"]
    M -->|"No"| MW["Confirm it"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class N,MW wait
    class V,O,M ask
```

### When the access ends

```mermaid
flowchart TD
    A["Access given"] --> Z{"An end date?"}
    Z -->|"No"| K["Stays until someone removes it"]
    Z -->|"Yes"| E["Two days before: both are emailed"]
    E --> C{"The date changed?"}
    C -->|"Later, or no end"| Z
    C -->|"No"| T["On the day: the access is taken away,<br/>and it is in the access history"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class T stop
    class E wait
    class Z,C ask
```

### Rules

- Agency invitations last 7 days, or the 1 to 30 days the owner picks. Management ones last 7 days; an open link 24 hours until claimed.
- Only the hash of a link's key is kept. Withdrawing wipes the key and the link's name.
- Opening your own open link, or opening it as a founder or staff, never uses it.
- A named link does not prove the email: a new account confirms it first.
- Creating or withdrawing a management invitation needs a second step from the last 5 minutes.
- Access can end after 1 to 365 days, counted from accepting. Both people are emailed two days before; the server then takes it away.
- Everything is written in the access history, kept two years.

---

## Signing in

How a person signs in, with the second step, and how each server then knows who they are. The product side is in
[accounts, security and billing](in-depth/accounts-security-billing.md).

**State:** in progress, not finished.

### What the person does

```mermaid
flowchart TD
    A["Open callerwhale.com,<br/>the web app or the desktop app"] --> S{"Already signed in<br/>on the website?"}
    S -->|"Yes"| AG["Known: on to<br/>their agencies"]
    S -->|"No"| B{"How?"}
    B -->|"Google or Apple"| D["Their page, in the<br/>person's own browser"]
    B -->|"Email and password"| P{"Password right?"}
    P -->|"No, under five tries<br/>in 15 minutes"| B
    P -->|"No, five tries"| W["Wait 15 minutes"]
    P -->|"Yes"| E{"A second step<br/>set up?"}
    D --> E
    E -->|"No"| AG
    E -->|"Yes"| F{"Right code, or a yes<br/>on another device?"}
    F -->|"Yes"| AG
    F -->|"No, five tries"| X["Start again"]
    F -->|"No, under five"| T["Try again"] --> F
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class AG good
    class W,X,T wait
    class S,B,P,E,F ask
```

The ways to give the second step: an authenticator code, a code by email or Telegram, approval on another device, or a recovery code.

### Into an agency

```mermaid
flowchart TD
    AG["Known"] --> N{"How many agencies?"}
    N -->|"None"| X["Told they are not invited"]
    N -->|"Several"| I["Pick one"] --> R
    N -->|"One"| R{"Does the role, or the owner,<br/>ask for a second step?"}
    R -->|"No"| J["✅ Into the CRM"]
    R -->|"Yes"| G{"Given in the<br/>last 7 days?"}
    G -->|"Yes"| J
    G -->|"No"| F2["Give it, or set one up"] --> J
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class J good
    class X stop
    class F2 wait
    class N,R,G ask
```

### Behind the screen

```mermaid
sequenceDiagram
    actor P as Person
    participant App as App or website
    participant G as Gateway
    participant A as auth
    participant F as Firebase<br/>(holds passwords)
    participant Core as crm-core
    participant Z as authz

    P->>App: Email and password
    App->>G: Sign in
    G->>G: Robot check, rate limit
    alt Looks like a robot, or too many tries
        G-->>App: Refused
    else Let through
        G->>A: Sign in
        A->>F: Is the password right?
        alt No
            F-->>A: No
            A-->>App: Wrong, and counted toward the lock
        else Yes
            F-->>A: Yes
            opt A second step is set up
                A-->>App: Second step, please
                P->>App: Code
                App->>A: Code
            end
            A-->>App: Short-lived signed token and a refresh token
        end
    end
    App->>G: Any CRM request, with the token and the agency
    G->>G: Token signature good, not expired?
    G->>Core: The request
    Core->>Core: Check the token again, with auth's public keys
    Core->>Z: What may this person do in this agency?
    Z-->>Core: Their rights, or none
    Core-->>App: Only what they may see, or refused
```

### Rules

- Five wrong passwords for one email in 15 minutes locks it for a while. Five wrong codes end the try.
- Caller Whale keeps no passwords; Firebase does. Auth is the only part that talks to Firebase.
- Every server checks the token itself, with auth's public keys. Nobody asks auth on every request.
- Owners, admins, team leads and staff give their second step again every 7 days.
- Sessions last 30 days, 12 hours on a shared computer, and end early after the agency's idle limit (never during a call).
- Signing out of the website signs the CRM out at once.

---

## An export

Who may take leads out of Caller Whale, and what happens when they do. The product side is in [exports, backup and restore](in-depth/exports-backup-restore.md).

**State:** leads as CSV in progress. Call lists, mail lists and PDF reports are built, to review, and not deployed yet.

### Who may export leads

```mermaid
flowchart TB
    E["Export leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows<br/>team leads?"}
    T -->|"Yes"| TT{"A team they lead?"}
    T -->|"No"| X["❌ Refused"]
    TT -->|"Yes"| A2["✅ That team's leads"]
    TT -->|"No"| X
    Q -->|"Anyone else"| X
    A & A2 --> R["Recorded: who, what, when"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class A,A2 good
    class X stop
    class Q,T,TT ask
```

### Making the file

```mermaid
flowchart LR
    S["The leads chosen"] --> F["Cells that look like formulas<br/>written as plain text"]
    F --> W["The CSV file"]
    W --> R["Recorded: who,<br/>when, which leads"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

An export cannot run anything when it is opened.

---

## Getting things back

Undoing mistakes, from one merge to a whole agency. The product side is in [exports, backup and restore](in-depth/exports-backup-restore.md).

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and restoring to a day the owner picks are built, to review.

### What can be undone, and for how long

```mermaid
flowchart TB
    Q{"What went wrong?"} -->|"Two leads merged"| M{"Within 7 days?"}
    M -->|"Yes"| U1["✅ Two leads again"]
    M -->|"No"| N1["❌ Stays merged"]
    Q -->|"A list brought in"| I{"Within 24 hours, and<br/>no lead worked yet?"}
    I -->|"Yes"| U2["✅ Removed in one go"]
    I -->|"No"| N2["Remove its leads<br/>one by one"]
    Q -->|"A lead archived"| U3["✅ Back, one action"]
    Q -->|"A lead deleted for good"| G["Only with a restore<br/>of the whole agency"]
    Q -->|"A list deleted"| D["Recycle bin, 30 days:<br/>put back, or gone for good"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U1,U2,U3 good
    class N1 stop
    class D wait
    class Q,M,I ask
```

### Restoring one agency

```mermaid
flowchart TB
    A["Staff put a backup into a<br/>separate restore copy"] --> S["Staff ask for the restore,<br/>with their second step"]
    S --> C{"The agency's owner confirms,<br/>with their second step?"}
    C -->|"Not yet"| W["Waits"] --> C
    C -->|"Yes"| R["Staff run it: the agency's data<br/>is replaced with the copy's"]
    W -->|"staff cancel it"| X["❌ Cancelled"]
    C -->|"confirmed, then<br/>staff cancel"| X
    R --> B["Numbers blocked since stay blocked"]
    R --> D["People deleted on request<br/>are deleted again"]
    R --> V["Every device starts over"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W wait
    class X stop
    class C ask
```

The owner can also ask, with their second step, to go back to one of the last 30 daily backups: asking is the confirmation, and staff run it.

Server backups of every database are kept off the server; see operations.

---

## A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### The request

```mermaid
flowchart TB
    Q["Someone asks"] --> E["The owner or an admin enters it:<br/>their phone, email and the day"]
    E --> F{"Any record of them<br/>in the agency?"}
    F -->|"No"| N["Told so; the request is closed"]
    F -->|"Yes"| W{"What did they ask?"}
    W -->|"What do you hold?"| X["Exported as one file"]
    W -->|"Delete me"| O{"The owner, with their<br/>second step?"}
    O -->|"No"| R["❌ Refused"]
    O -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| R
    H -->|"No"| D["Deleted from the CRM;<br/>the dialer removes calls and texts"]
    D --> B["❌ Their number and email stay blocked,<br/>so nobody contacts them again"]
    D --> K["Deleted again after any restore"]
    X --> Z["The request and its dates are kept"]
    B --> Z
    K --> Z
    N --> Z
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,B stop
    class Z good
    class F,W,O,H ask
```

---

## Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### Ways in and out

```mermaid
flowchart TB
    F["A form on the agency's website"] --> FC{"Filled by a robot,<br/>or too many sends?"}
    FC -->|"Yes"| X["❌ Nothing is stored"]
    FC -->|"No"| B{"Number on a block list?"}
    B -->|"Yes"| L2["A lead, marked do-not-call"]
    B -->|"No"| L["A lead in the form's team,<br/>with the consent they ticked"]
    K["A key for another tool"] --> KC{"Switched on, and<br/>asks what it may?"}
    KC -->|"No, or to call,<br/>text or spend"| X
    KC -->|"Add a lead"| L
    KC -->|"Read leads or deals"| RD["✅ Answered, and recorded"]
    L -->|"booked or won"| E["An event to another system,<br/>with ids only"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class L,RD good
    class X stop
    class L2 wait
    class FC,B,KC ask
```

### Sending a lead to another agency

```mermaid
flowchart TB
    A{"Did the person agree<br/>to be passed on?"} -->|"No"| X["❌ Not sent"]
    A -->|"Yes"| S["The owner or an admin sends it:<br/>contact details, a note and any block"]
    S --> W["The sender's copy closes<br/>as Sent to"]
    W --> Q{"The other agency"}
    Q -->|"accepts"| OK["✅ A lead there, in their team;<br/>consent to text does not come"]
    Q -->|"declines"| NO["The sender's copy opens again"]
    Q -->|"no answer, and the<br/>sender cancels"| NO
    OK --> R["The sender sees how it ended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class W wait
    class A,Q ask
```

---

## AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

### On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"No"| M["No captions: the agent<br/>picks the result alone"]
    Q -->|"Yes"| T["The lead's side is written out"]
    T --> S{"Do word rules<br/>spot a signal?"}
    S -->|"No"| M
    S -->|"A callback, agreeing to meet,<br/>an opt-out, price asked"| W["The wrap-up's result<br/>is pre-selected"]
    W --> A{"The agent"}
    A -->|"confirms"| R["✅ Saved on the lead"]
    A -->|"picks another"| M
    M --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class Q,S,A ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

### Who switches suggestions on

```mermaid
flowchart LR
    O{"Has the owner<br/>turned them on?"} -->|"No"| X["No suggestions"]
    O -->|"Yes"| TL{"Has the team lead<br/>turned them off?"}
    TL -->|"Yes"| X
    TL -->|"No"| P{"Has the person<br/>hidden them?"}
    P -->|"Yes"| X
    P -->|"No"| OK["✅ Suggestions show"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class O,TL,P ask
```

### What the AI is sent

```mermaid
flowchart TB
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> B{"Under the daily cap<br/>and the budget?"}
    B -->|"No"| X["Refused"]
    B -->|"Yes"| AI["The AI"]
    AI --> D["A draft or a summary"]
    D --> P{"The person reads it"}
    P -->|"changes and sends"| S["✅ Sent or saved by the person"]
    P -->|"drops it"| N["Nothing is sent or kept"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class X stop
    class B,P ask
```

### AI assistants (MCP)

```mermaid
flowchart TB
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks what it may do,<br/>on Caller Whale's consent page"]
    T --> M["The assistant asks<br/>mcp.callerwhale.com"]
    M --> K{"What does it ask?"}
    K -->|"To read: who am I, plan<br/>and usage, people and teams"| R["✅ Only what the person may see"]
    K -->|"To change people or teams"| C{"The person confirms<br/>inside Caller Whale?"}
    C -->|"Yes"| OK["✅ Done, as the person"]
    C -->|"No"| X["❌ Nothing happens"]
    K -->|"To call, text or spend"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,OK good
    class X stop
    class K,C ask
```

---

## Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### A merge

```mermaid
flowchart TB
    A["Two copies of the same person"] --> R{"A team lead, admin or owner, same client,<br/>and no open handoff on either?"}
    R -->|"No"| X["❌ Refused, with the reason"]
    R -->|"Yes"| M["Merged: notes, calls, tasks, deals,<br/>handoffs and tags move to one"]
    M --> Q{"Undo within 7 days?"}
    Q -->|"Yes"| U["Two leads again"]
    Q -->|"No"| K["Stays one lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U,K good
    class X stop
    class R,Q ask
```

### Archive or delete

```mermaid
flowchart TB
    L["A lead"] --> Q{"What is asked?"}
    Q -->|"Archive, by someone<br/>who may edit it"| A["Archived"] -->|"one action"| L
    Q -->|"Delete for good"| W{"Owner or admin?"}
    W -->|"No"| X["❌ Refused: archive it"]
    W -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| X
    H -->|"No"| D["❌ Deleted for good"]
    L -->|"unworked past the<br/>owner's keeping time"| R["Listed as due"]
    R --> O{"The owner decides"}
    O -->|"Remove"| H
    O -->|"Keep, with a reason"| L
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,D stop
    class A,R wait
    class Q,W,H,O ask
```

Nothing is deleted by itself.

---

## A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](in-depth/leads-map.md).

**State:** in progress, not finished. The server finds exact locations from US Census data (built, to review); "leads near here" is a scaffold.

### Placing a lead

```mermaid
flowchart TB
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["✅ Placed exactly"]
    A -->|"No"| B{"Address found by<br/>the server?"}
    B -->|"Found"| P
    B -->|"Not found,<br/>or not yet"| Q{"A ZIP code?"}
    Q -->|"Yes"| Z["At the ZIP code's centre,<br/>marked approximate"]
    Q -->|"No"| N["Not on the map: counted<br/>as without a location"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class Z wait
    class N stop
    class A,B,Q ask
```

### Using the map

```mermaid
flowchart TB
    O["Open the map"] --> C{"Connected?"}
    C -->|"No"| X["The list shows; the map<br/>needs a connection"]
    C -->|"Yes"| V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    G -->|"zoom in"| V
    V -->|"pick a pin or a card"| K["The lead's card:<br/>owner, address, stage"]
    K -->|"open it"| L["The lead's page"]
    K -->|"close it"| V
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X wait
    class C ask
```

---

## A client approves a list

When a client wants to see a list before anyone calls it. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### Before anyone calls

```mermaid
flowchart TB
    L["A list for a client"] --> Q0{"Does this client<br/>approve lists first?"}
    Q0 -->|"No"| OK["✅ The team may call and text"]
    Q0 -->|"Yes"| W0["No calls, no texts"]
    W0 -->|"the agency sends it"| S["Sent to the client"]
    S --> Q{"The client's people"}
    Q -->|"approve"| OK
    Q -->|"ask for changes"| C["Shown on the agency's Overview,<br/>with their note"]
    C -->|"changed and sent again"| S
    Q -->|"no answer yet"| W0
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W0,S,C wait
    class Q0,Q ask
```

### What a client sees

```mermaid
flowchart LR
    A["The agency"] -->|"chooses"| S["Some leads, a call,<br/>a deal, a file"]
    S --> C["The client's people<br/>see only this"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
```

---

## The system map

Every part of Caller Whale and how they connect. Each part is its own container, so one failing does not take the others down.
Ports and jobs are in [the service registry](../../../contracts/services.md).

**State:** everything drawn is built, except the mobile app (amber: planned). The scaffolds are listed below the
map.

### Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants"]
        Mob["Mobile app<br/>planned"]
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["Behind it, private"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        Mcp["mcp<br/>AI assistants"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    Mob -.->|"later"| GW
    GW --> Auth & CRM & Imp & Tel & Chat & Mcp & More
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Mob wait
```

The services use these outside providers:

```mermaid
flowchart LR
    CW["Caller Whale's<br/>services"] --> Tel["dialer-sms"] -->|"calls, texts"| Telnyx["Telnyx"]
    Telnyx -->|"signed webhooks"| Tel
    Apps["The apps' browser phone"] -->|"asks for a SIP login"| Tel
    Apps <-->|"voice: SIP over WebRTC"| Telnyx
    CW --> Auth["auth"] -->|"passwords, Google<br/>and Apple sign-in"| Firebase["Firebase"]
    Auth -->|"codes"| Tg["Telegram"]
    CW --> GW["gateway"] -->|"robot check"| Re["Google reCAPTCHA"]
    CW --> CRM["crm-core"] -->|"email to leads"| SES["Amazon SES"]
    SES -->|"replies"| CRM
    CRM -->|"busy times, events"| GC["Google Calendar"]
    CW --> As["assistant"] -->|"drafts, summaries"| AI["AI providers"]
    CW --> Notif["notifications"] -->|"Caller Whale's emails"| SMTP["Mail server"]
    CW --> Bill["billing"]
    Paddle["Paddle and Stripe"] -->|"signed messages<br/>about payments"| Bill
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CW hub
```

Paddle and Stripe also send billing signed messages about payments, through the gateway.

### Who talks to whom inside

Who asks what a person may do:

```mermaid
flowchart LR
    GW["gateway"] --> Authz["authz:<br/>may this person?"]
    Auth["auth"] --> Authz
    Core["crm-core"] --> Authz
    Tel["dialer-sms"] --> Authz
    Msg["messaging"] --> Authz
    Bill["billing"] --> Authz
    Mcp["mcp"] -->|"whose token is this?"| Auth
    GP["grafana-proxy"] -->|"who is this,<br/>and their role?"| Auth
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Calls, lists and leads, and team chat:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"may they call? log the call,<br/>status changes"| Core["crm-core"]
    Wk["importing-worker"] -->|"rows, ready to merge"| Core
    Wk -->|"fetches the pieces"| Imp["importing-lists"]
    Imp -->|"may they import?"| Core
    Core -->|"hashes and shapes, if on"| Learn["learning"]
    Core -->|"live updates for the CRM"| Apps["The apps"]
    Live["live (Centrifugo)"] -->|"reads the outbox"| Msg["messaging"]
    Live -->|"live chat"| Apps
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Money and AI:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"minutes and texts"| Bill["billing"]
    Tel -->|"call summaries"| As["assistant"]
    Core["crm-core"] -->|"AI uses, storage"| Bill
    Core -->|"summaries, drafts"| As
    Auth["auth"] -->|"plans, usage"| Bill
    Auth -->|"drafted support replies"| As
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Emails and watching:

```mermaid
flowchart LR
    Core["crm-core"] -->|"reports"| Notif["notifications"]
    Auth["auth"] -->|"codes, invitations, alerts"| Notif
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

### Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| crm-places, skip-tracing | Servers beside crm-core: one places leads on the map from US Census data, one checks a CRM list's numbers | Built, to review |
| ai-campaigns, backup-restore, leads-map | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

### The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle or Stripe takes payments; billing records what their signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
