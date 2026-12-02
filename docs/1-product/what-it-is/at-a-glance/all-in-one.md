# Caller Whale at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [product-at-a-glance.pdf](../../../pdf-library/product/at-a-glance/product-at-a-glance.pdf).

## Contents

- [What is Caller Whale](#what-is-caller-whale)
- [Who it is for](#who-it-is-for)
- [How Caller Whale works](#how-caller-whale-works)
- [The main service: calling and texting](#the-main-service-calling-and-texting)
- [Everything else](#everything-else)
- [A day with Caller Whale](#a-day-with-caller-whale)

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

More: [who it is for](who-it-is-for.md) · [how it works](how-it-works.md) · [everything on one page](explained-simply.md) ·
[in depth](../in-depth/the-apps.md)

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

More: [what Caller Whale is](what-is-caller-whale.md) · [how it works](how-it-works.md) ·
[a day with each person](a-day.md)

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

More: [the flow charts](../../flow-charts/README.md) · in depth: [lists](../in-depth/lists-and-importing.md),
[skip tracing](../in-depth/skip-tracing.md), [dialer and SMS](../in-depth/dialer-and-sms.md), [CRM](../in-depth/crm.md)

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
      Shift indicator and Meeting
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

More: [in depth](../in-depth/dialer-and-sms.md) · the flow charts: [a call](../../flow-charts/in-depth/a-call.md),
[a text](../../flow-charts/in-depth/a-text.md)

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
| [Importing lists](../in-depth/lists-and-importing.md) | Any CSV or Excel; columns named, repeats merged, the original kept. |
| [Skip tracing](../in-depth/skip-tracing.md) | Checks and ranks the numbers a list has; blocks do-not-call. |
| [CRM](../in-depth/crm.md) | Leads, stages, tasks, handoffs, booking, deals, clients, reports. |
| [Team chat and inbox](../in-depth/team-chat-and-inbox.md) | Chats and groups for the team; email with leads. |
| [Leads map](../in-depth/leads-map.md) | Every lead as a pin, by area. |
| [AI](../in-depth/ai.md) | Captions and tips on calls, summaries, drafted texts and emails, AI assistants such as Claude. |
| [Exports, backup and restore](../in-depth/exports-backup-restore.md) | Leads out as CSV; an agency restored from a backup. |
| [The staff dashboard](../in-depth/staff-dashboard.md) | Where Caller Whale's own people look after the agencies. |
| [Accounts, security and billing](../in-depth/accounts-security-billing.md) | Two-step sign-in, roles, hidden numbers, plans. |

The words In progress, Built and Planned are explained in [the product README](../README.md#the-words-for-a-parts-state).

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

More: [who it is for](who-it-is-for.md) · [how it works](how-it-works.md) · in depth: [a day with each role](../in-depth/roles.md)
