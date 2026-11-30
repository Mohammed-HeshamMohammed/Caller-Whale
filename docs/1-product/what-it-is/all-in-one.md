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
- [A lead calls back](#a-lead-calls-back-1)
- [A text](#a-text-1)
- [A text thread](#a-text-thread)
- [Stopping texts and calls](#stopping-texts-and-calls)
- [Getting ready to call and text](#getting-ready-to-call-and-text)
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
    subgraph S["A solo operator"]
        direction LR
        S1["One person does every step"]
    end
    T ~~~ S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T1,T2,T3,T4,S1 person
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
    F -->|"Call back later"| D
    F -->|"Ready for a closer"| G["Step 6: Hand off<br/>or book a meeting"]
    F -->|"Not interested /<br/>do not call"| H["Closed"]
    G --> I["Step 7: Deal"]
    I -->|"Won or lost"| H
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F ask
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
flowchart LR
    F["Any CSV<br/>or Excel file"] --> M["Say what each<br/>column is"]
    M --> T["Fake numbers<br/>dropped"]
    T --> D["Repeats<br/>merged"]
    D --> N["Best number first,<br/>do-not-call blocked"]
    N --> P["✅ Clean leads<br/>in the team's pool"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class P good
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
flowchart LR
    A["Click Call"] --> B["Allowed?<br/>Not blocked?<br/>Right hours?"]
    B --> C{"Who answers?"}
    C -->|"A person"| D["Talk"]
    C -->|"A machine"| E["Voicemail<br/>left for you"]
    C -->|"Nobody"| F["No answer"]
    D --> G["One click:<br/>the result and<br/>the next step"]
    E --> G
    F --> G
    G --> H["Next call<br/>starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B,C ask
```

#### Step 6: passing it on

```mermaid
flowchart LR
    C["Caller"] -->|"hand off"| W["Waits for<br/>the closer"]
    W -->|"accepted"| CL["Closer owns it"]
    W -->|"not yet"| C
    C -->|"book"| K["A free time in<br/>the closer's calendar"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W wait
    class C,CL person
```

A handed-off lead stays with the caller until the closer accepts, so it is never lost in between.

#### Step 7: the deal

```mermaid
flowchart LR
    A["Qualified"] --> B["Appointment"] --> C["Offer<br/>preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> G["✅ Closed won"]
    F --> H["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class G good
    class H stop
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
flowchart LR
    A["Click Call,<br/>or the dialer<br/>picks the next lead"] --> B["Checks:<br/>not blocked?<br/>right hours?"]
    B --> C["It rings, from<br/>a local number"]
    C --> D{"Who answers?"}
    D -->|"A person"| E["Talk, with<br/>live captions<br/>and tips"]
    D -->|"A machine"| F["Voicemail<br/>left for you"]
    D -->|"Nobody"| G["No answer"]
    E --> H["One click:<br/>the result"]
    F --> H
    G --> H
    H --> I["Saved on the lead,<br/>next call starts"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B,D ask
```

### A text

```mermaid
flowchart LR
    A["Write a text,<br/>or pick a template"] --> B{"Consent?<br/>Right hours?"}
    B -->|"Yes"| C["Sent"]
    B -->|"No"| X["Held back"]
    C --> D["The reply lands<br/>on the lead"]
    D -->|"STOP"| Y["Texting blocked<br/>at once"]
    D -->|"No answer in<br/>15 minutes"| Z["The team lead<br/>is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X,Y stop
    class B ask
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
      Live board
    ❌ Planned
      Several lines at once
```

A **simulator** is a pretend phone company. Real phone lines come next, through Telnyx. The calling screens are built and wait for review and their settings.

### The calling rules

```mermaid
flowchart LR
    A["Every call<br/>and text"] --> B{"Do-not-call?"}
    B -->|"Yes"| X["❌ Blocked for<br/>the whole agency"]
    B -->|"No"| C{"Inside<br/>8:00 to 21:00?"}
    C -->|"No"| Y["Waits"]
    C -->|"Yes"| D["✅ Goes out"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class D good
    class X stop
    class Y wait
    class B,C ask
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
flowchart LR
    A["Sign in:<br/>'needs you today'"] --> B["Start<br/>the dialer"]
    B --> C{"Who answers?"}
    C -->|"A machine"| D["Voicemail<br/>left for you"]
    C -->|"A person"| E["Talk, with the<br/>lead on screen"]
    D --> F["One click:<br/>result and next step"]
    E --> F
    F -->|"Interested"| G["Book a meeting<br/>or hand off"]
    F -->|"Next"| B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C ask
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
      Who is calling
      Who is on a break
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
flowchart LR
    subgraph S["Solo operator"]
        direction LR
        S1["List in"] --> S2["Check it"] --> S3["Call it"] --> S4["Close the deal"]
    end
    subgraph K["Client"]
        direction LR
        K1["Signs in"] --> K2["Sees only<br/>what is shared"] --> K3["Approves new lists,<br/>if they asked to"]
    end
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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
    A["Upload a CSV or Excel file<br/>sent in small checked pieces"] --> B["Say what each column is<br/>Caller Whale guesses, the person confirms"]
    B --> C["Read again: only the kept<br/>columns are stored, already tidied"]
    C --> D{"Same lead?"}
    D -->|"Surely"| E["Merged"]
    D -->|"Maybe"| F["The person decides,<br/>side by side"]
    D -->|"Another team holds it"| G["Waits: the owner or<br/>an admin decides"]
    D -->|"No"| H["A new lead"]
    E --> P["✅ Leads ready in the team,<br/>unassigned"]
    F --> P
    G --> P
    H --> P
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class P good
    class G wait
    class D ask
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
flowchart LR
    U["Upload"] --> O["Original file kept<br/>30 days, never changed"]
    U --> X["Unkept columns<br/>never stored"]
    U --> R["Undo a fresh import<br/>within 24 hours"]
    U --> C["Consent to text<br/>for the whole list"]
    U --> A["Client approval<br/>before anyone calls"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A person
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
the app). The server version (`scaffolds/skip-tracing`) is a scaffold.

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
    N["A number on the list"] --> A{"On the registry or<br/>the agency's block list?"}
    A -->|"Yes"| X["❌ Blocked, always"]
    A -->|"No"| B{"Earlier calls?"}
    B -->|"Wrong number,<br/>disconnected"| L["Counts against it"]
    B -->|"Voicemail, no answer"| S["Activity only,<br/>proves nothing"]
    B -->|"None"| C{"In a block never<br/>handed out?"}
    C -->|"Yes"| L
    C -->|"No"| OK["No warning"]
    L --> V["A verdict and a reason;<br/>each lead's best number marked"]
    S --> V
    OK --> V
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class L wait
    class A,B,C ask
```

#### How a call status is read

```mermaid
flowchart LR
    W["A dialer's words:<br/>LVM, NI, RCB, Disco"] --> A{"The agency decided<br/>this wording before?"}
    A -->|"Yes"| D["✅ That decision wins"]
    A -->|"No"| B{"Every word<br/>understood by the rules?"}
    B -->|"Yes"| D2["✅ Settled"]
    B -->|"No"| C["A small model on the computer<br/>can only confirm or flag"]
    C --> P["A person decides"]
    W -.->|"DNC with anything else"| P
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class D,D2 good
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
| **Do-not-call** | The National Do Not Call Registry file (downloaded by the agency, loaded on the computer) and the agency's own block list. A number on either is always blocked. |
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
    Planned
      Several lines at once
      Number health, a second carrier
```

#### After a call: what the carrier says

```mermaid
flowchart LR
    C["The carrier says"] --> P["A person answered"] --> P2["What the caller picked"]
    C --> M["Answering machine"] --> M2["Voicemail"]
    C --> N["Rang out"] --> N2["No answer"]
    C --> B["Busy, rejected"] --> B2["Not available"]
    C --> D["Not in service"] --> D2["Disconnected"]
    C --> T["Passed to a closer<br/>who answered"] --> T2["Transfer"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

#### A lead calls back

```mermaid
flowchart LR
    L["A lead calls"] --> A["Their own agent"]
    A -->|"busy or away"| B["The team's other<br/>free agents"]
    B -->|"nobody free"| C["The team leads"]
    C -->|"nobody free"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

#### Texting standing, over 30 days

```mermaid
flowchart LR
    O["Too many opt-outs<br/>or complaints"] --> W["Warned"] --> L["Limited"] --> S["❌ Suspended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S stop
    class W,L wait
```

### Calls

| Feature | What it does | State |
| --- | --- | --- |
| **Click to call** | The caller clicks a lead and hears them through the computer. Caller Whale always dials its own copy of the lead's number, never one the screen sent. | Built, simulator, to review |
| **Auto dialing** | The next lead is called as soon as the last call is wrapped up. | Built, simulator, to review |
| **Several lines at once** | Dial a few leads together, connect the caller to the first person who answers, keep dropped calls under 3%. | Planned |
| **Answering machine detection** | A machine is hung up on, or a recorded voicemail is left after the beep. | Built, simulator, to review |
| **Voicemail drops** | Record a message once; leave it on any machine in one click. | Built, simulator, to review |
| **Recording** | The owner turns it on for the agency or a team. A spoken notice plays first; the caller can pause it. | Built, simulator, to review |
| **Listen, whisper, take over** | A team lead joins a live call: listen only, speak to the caller only, or take the call. | Built, simulator, to review |
| **Transfer** | The caller passes a live lead to a closer. | Built, simulator, to review |
| **Incoming calls** | A lead calling back rings their agent, then the team's other free agents, then the team leads. Nobody free: voicemail. | Built, simulator, to review |
| **Live captions and suggestions** | The call is written out as it happens; the AI may suggest what to say. See [AI](in-depth/ai.md). | Built, to review |
| **Status** | Each caller is available, on a break or off. "On a call" is worked out by itself. | Built, to review |

#### Calling from the CRM

| Part | What it does | State |
| --- | --- | --- |
| **Calls screen** | Places the call through the dialer when the build knows the dialer's address (`VITE_CALLERWHALE_DIALER_URL`), follows it once a second, and saves the result on the dialer, so it is logged once. The sample workspace and numbers that are not a lead stay a demo. | Built, to review |
| **Phone panel** | On every page, not for clients: status (Available, Break, Off), the browser phone, the call with mute and hang up, incoming calls, and the wrap-up. "Practice mode" while the phone service simulates. | Built, to review; needs its own address (`VITE_CALLERWHALE_PHONE_URL`), until then it says calling is not connected yet |
| **Call button** | On each lead, calls through the phone panel. | Built, to review; same address |
| **Live board** | On the Team page, for managers: each person's status, today's calls and reached, live calls with Listen, Whisper and Take over. | Built, to review; same address |
| **Caller's audio** | When a person answers an outgoing call, the caller's browser phone is joined to it. | Built, to review |
| **Option B** | A demo shortcut: the browser itself calls one of the team's own phones through a Telnyx trial account. Only numbers listed when the app is built. | Built, to review |

The two ways use different settings and different code (`calling.ts` and `remote/phone.ts`). Whether they become one is a question
for the [review](../../2-work/reviews/to-review.md). Nothing yet stops the same call being placed twice after a lost answer or
from two tabs.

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
| **Texts in the Inbox** | Texts kept with the team's chats. | Planned |

### Calling rules

| Rule | What it does | State |
| --- | --- | --- |
| **Do-not-call** | A blocked number is never called or texted, for the whole agency. | In progress |
| **Consent to text** | Texting needs the lead to have texted first, consent recorded on a call or a form, or consent for the whole list. After 6 months without contact it is asked again. | Built, to review |
| **Contact hours** | Calls and texts only between 8:00 and 21:00, or shorter hours the agency sets. | Built, to review |
| **The lead's own time zone** | The hours are counted in the lead's time, from the number's area code. An area code in two time zones must fit both; an unknown one uses the agency's. It goes by the number, not by where the person lives. | Built, to review |
| **Calling rules by area code** | Staff enter hours, days and calls in a day for an area code, and texts too if wanted. The list is empty until someone enters the lawyer's. | Built, to review |
| **Other countries** | Numbers outside the US and Canada, and Caribbean and premium codes, are never called or texted unless opened (`TELNYX_ALLOWED_PREFIXES`). | Built, to review |
| **Texts that may not go out** | A public link shortener, a topic carriers refuse, or a request for secrets stops the text. | Built, to review |
| **Stops and caps by staff** | Staff can stop one agency's calls or texts, or cap its calls per lead, per day and at once. The owner is told. | Built, to review |
| **Carrier registration (10DLC)** | Every agency registers its texting brand with the US carriers through Telnyx. Nobody calls until the brand is verified, or texts until the campaign is approved. | Built, to review |
| **Texting standing** | Too many opt-outs or complaints over 30 days: warned, then limited, then suspended. | Built, to review |

### Numbers and budgets

- **Local numbers.** Each team can have its own number; a lead is always called and texted from the number it already knows.
- **Budgets.** Monthly minutes and texts per team, person or client. A call or text is checked before it goes and charged after.
  When one runs out, the person can ask for more. (Billing is built and parked, and needs work and review; see [accounts, security and billing](in-depth/accounts-security-billing.md).)
- **Number health and rotation:** planned.
- **A second carrier (Twilio):** planned. The place for it is kept in the code.

### Diagrams

[A call](../flow-charts/in-depth/a-call.md) and [a text](../flow-charts/in-depth/a-text.md).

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
    O --> R["A call result:<br/>stage moves, next step dated"]
    R -->|"call back"| T["A callback task"]
    T --> R
    R -->|"interested"| H{"Hand off<br/>or book?"}
    H -->|"hand off"| W["Waits until<br/>the closer accepts"]
    H -->|"book"| K["A meeting in<br/>the closer's free time"]
    W --> D["A deal through its stages"]
    K --> D
    D --> G["✅ Closed won: closer and<br/>caller both credited"]
    D --> X["❌ Closed lost"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class G good
    class X stop
    class W wait
    class H ask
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
flowchart LR
    F["Website forms"] --> L["Leads"]
    K["Keys for outside tools<br/>never call, text or spend"] --> L
    R["Another agency,<br/>with the person's agreement"] --> L
    L --> E["Events out:<br/>booked, won"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

#### A person's data request

```mermaid
flowchart LR
    Q["Someone asks"] --> F["The owner or an admin finds<br/>every record by phone or email"]
    F --> X["Export it as one file"]
    F --> D["Or delete all of it"]
    D --> B["❌ Their number<br/>stays blocked"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
```

### The screens

| Screen | What it is for |
| --- | --- |
| **Overview** | "Needs you today": overdue callbacks, work to hand on, emails waiting, lists a client asked to change. Then today's results. |
| **Leads** | Every lead the person may see, with search, filters, tags and stages. Opening one shows its details, history and next step. |
| **Calls** | The dialer and the call log. Calls go through the dialer where it is set up (built, to review); see [calling from the CRM](in-depth/dialer-and-sms.md#calling-from-the-crm). |
| **Deals** | The pipeline: each deal in its stage, up to "Closed won" or "Closed lost". |
| **Handoffs** | Leads passed between people, waiting to be accepted or declined. |
| **Tasks** | Callbacks, follow-ups and appointments, with dates. |
| **Calendar** | Tasks and appointments by day. |
| **Inbox** | Team chats and groups. See [team chat and inbox](in-depth/team-chat-and-inbox.md). |
| **Mail** | Email with leads. |
| **Source lists** | The lists that were imported, and their imports. See [lists and importing](in-depth/lists-and-importing.md). |
| **Skip Tracing** | Checking a list's numbers. See [skip tracing](in-depth/skip-tracing.md). |
| **Team** | People, teams and roles; who is calling now; each person's numbers. |
| **Reports** | Calls, people reached, appointments, deals won and their value, by person, team and client. |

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
  it stays with the caller.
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
people: a lead, a call, a deal, a file. A client who wants to approve lists first gets them before anyone calls.

### For managers

- **Live board:** who is available, on a call or on a break, today's numbers, and live calls to join. Built, to review; it needs the
  phone's address.
- **Goals:** a number to reach per day, week or month, for the agency, a team or one person: calls, people reached, qualified,
  callbacks, tasks done, leads worked. A person's goal beats the team's, which beats the agency's. The owner and admins set any;
  team leads set their teams' and their people's. Built, to review.
- **Call reviews:** team leads score a call against the agency's checklist (1 to 5 per item) and leave a comment.
- **QA scorecards:** a second, newer way to score: a scorecard with points, the recent calls of the people someone manages (30 days,
  with the recording), 30-day averages, and the caller marks each review as seen. Nobody reviews themselves. Built, to review.
  Older recordings may not play: the carrier's links can expire.
- **Shifts, attendance and timesheets:** worked and break minutes per day from each person's status, start time against their shift,
  late minutes, absences; a manager corrects a day with a reason and approves it; CSV download. A status left on counts 12 hours at
  most. Built, to review; time only counts once people set their status in the phone panel.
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
flowchart LR
    A["A person writes"] --> M["messaging service<br/>stores it"]
    M --> L["live server<br/>pushes it at once"]
    L --> B["The team's Inbox"]
    M -.->|"if the live link drops:<br/>asks every few seconds"| B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

#### An email with a lead

```mermaid
flowchart TB
    D["The agency's domain,<br/>checked once"] --> S["Email sent: plain text, signed,<br/>postal address, unsubscribe link"]
    S --> R["The reply lands on the lead"]
    R -->|"no answer in 15 minutes"| T["A task for the team lead"]
    S -->|"unsubscribe"| X["❌ Address blocked<br/>for the whole agency"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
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
      Announcements on the server
    Planned
      Search, attachments
      Notifications when closed
      Texts in the Inbox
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
| Announcements | Built on the server, to review; screens planned |
| Search | Planned |
| Attachments | Planned |
| Notifications when the app is closed | Planned |
| Texts with leads in the same Inbox | Planned (texts live in the dialer for now; see [dialer and SMS](in-depth/dialer-and-sms.md)) |

### Email with leads (Mail)

**State:** built in `services/crm-core`, needs work and review. It needs Amazon's email service (SES) set up before it sends.

- **From the agency's own domain.** The owner or an admin adds the agency's domain (or a client's) and the DNS records Caller
  Whale gives them; once checked, emails go out from it.
- **Plain text, signed** "name | agency", ending with the agency's postal address and an unsubscribe link, as the law asks.
- **Replies land on the lead**, without the quoted email. A reply nobody answers within 15 minutes becomes a task for the team lead.
- **Clicks are counted; opens are never tracked.**
- **Unsubscribe** blocks the address for the whole agency.

### Email from Caller Whale itself

Sign-in codes, invitations, address confirmations and scheduled reports are sent by the notification service
(`services/notifications`), the only part of Caller Whale that holds a mail login. **In progress.** Texts, push and in-app notifications
from that service are planned.

---

## Leads map

The leads on a map, so a team can plan calls and visits by area.

**State:** in progress, not finished. The map is in the desktop and web apps (`apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx`), on
OpenStreetMap's tiles. The server service for exact locations, reverse lookups and "leads near here" (`scaffolds/leads-map`) is a
scaffold.

### In pictures

#### How a lead gets on the map

```mermaid
flowchart LR
    L["A lead"] --> A{"Has its own<br/>coordinates?"}
    A -->|"Yes"| P["Placed exactly"]
    A -->|"No"| B{"Address looked up?<br/>once, when asked"}
    B -->|"Yes"| P
    B -->|"Not yet"| Z["ZIP code centre,<br/>marked approximate"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B ask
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
    Not yet
      Exact locations on the server
      Leads near here
      Draw an area, make a call list
```

### What a person does

- Open the map, like a property search map: a pin for every lead they may see, and beside it a list of what is in view. Moving
  the map changes the list.
- Zoomed out, nearby pins are grouped into a count. Do-not-call leads are marked.
- Point at a card to light its pin; pick a pin to bring its card forward: owner, address, stage.
- On a lead's own page, see where its property is.

A lead is placed from its own coordinates, from its address (looked up once, when asked), or at once and roughly from its ZIP
code's centre, marked "approximate".

### What it does not do yet

- **Exact locations** for every address, worked out on the server: planned (scaffold).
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
| **Live captions** | The call is written out while it happens, in a window beside the lead. The owner can require it for every call. | Built, to review |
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
flowchart LR
    A["AI suggests,<br/>drafts or summarises"] --> P["A person reads<br/>and changes it"]
    P --> S["The person sends"]
    A -.-x|"never"| X["❌ Acting on a lead alone,<br/>spending money"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

#### What the AI is sent

```mermaid
flowchart LR
    L["What the person<br/>may see"] --> F["Phone, email and<br/>address taken out"]
    F --> AI["The AI"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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
flowchart LR
    E["Leads as CSV"] --> O["Owner, admins:<br/>any leads"]
    E --> T["Team lead:<br/>own team, if allowed"]
    E -.-x C["Callers: never"]
    O --> R["Every export recorded"]
    T --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,T,C person
```

#### Getting things back

```mermaid
flowchart LR
    M["A merge"] -->|"undo within 7 days"| B["Back"]
    I["A fresh import"] -->|"remove within 24 hours"| B
    A["An archived lead"] -->|"one action"| B
    G["A whole agency"] -->|"restored by staff,<br/>owner confirms"| B
    D["A deleted list"] -.->|"recycle bin, 30 days:<br/>scaffold"| B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Exports

| Export | Who may | State |
| --- | --- | --- |
| **Leads as CSV** | The owner and admins, any leads. A team lead only their own team, and only if the owner allows it. Callers never. | In progress |
| **A list's original file and its checked copy** | Whoever works the list, in the desktop app | In progress |
| **One person's records** (a data request) | The owner or an admin | In progress |
| **A person's own account data** | Anyone, for themselves | In progress |
| **Call lists, mail lists, report files (PDF)** | | Scaffold (`scaffolds/exports`) |
| **A whole workspace download** | | Scaffold |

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
| **A recycle bin** for deleted lists, for 30 days | Scaffold (`scaffolds/backup-restore`) |
| **Point-in-time restore** chosen by the agency | Scaffold |

A person deleted on request stays deleted after a restore: the restore deletes them again.

---

## Accounts, security and billing

Who someone is, what they may do, how the leads are kept safe, and how an agency pays.

### In pictures

#### Layers that keep the leads safe

```mermaid
flowchart TB
    U["A person"] --> G["The gateway<br/>robot check, rate limits"]
    G --> S["Password or Google,<br/>then a second step"]
    S --> A["Only their agency's data,<br/>enforced by the database"]
    A --> R["Only their role's leads"]
    R --> M["••• 1234 masked numbers"]
    M --> W["Every open and export recorded,<br/>unusual access raises an alert"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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
flowchart LR
    A["The agency pays"] --> P["Paddle,<br/>the payment provider"]
    P -->|"tells Caller Whale"| C["Caller Whale records it:<br/>money never passes through"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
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
- **Signing out of the website** signs the CRM out too.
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
| **Link name, card, message** | The link can carry a name; the preview in a chat shows the person's name and a message. |
| **Withdrawing** | The invitation leaves the list and its link is wiped. |
| **Team leads' invitations** | The owner can make them wait for an approval before they are sent. |
| **Access that ends** | An invitation, a staff role or a place in an agency can end after 1 to 365 days. Both people are emailed two days before. Never the owner or a founder. |
| **Second approval** | A management invitation that gives system admin or an agency does nothing until another founder approves it. |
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
| **Legal hold** | Staff can hold an agency: the database refuses every deletion of its leads, by any path. | Built, to review |
| **Virus scan on files** | Every file on a lead is scanned before anyone can open it. | In progress |

### Billing

**State:** built (`services/billing`), needs work and review, and parked until the main steps are done. Checkout is not open.

- **Money never passes through Caller Whale.** The payment provider (Paddle) takes it; Caller Whale records what the provider says.
- **Plans** are planned as Solo, Duo, Team and Pro, with a trial for a new agency. Prices are drafts: see
  [pricing and market](../pricing-and-market/README.md).
- **Call minutes, texts and AI use** are counted against the plan and against monthly budgets per team, person or client.
- **Seats:** when a smaller plan leaves more people than seats, the owner picks who stays.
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
flowchart LR
    A["A founder or system admin asks"] --> B{"Another founder<br/>to ask?"}
    B -->|"No, and a founder asks"| R["Done at once"]
    B -->|"Yes"| W["Waits, up to 7 days"]
    W --> D{"Another founder<br/>decides"}
    D -->|"Approves"| R2["Done once, as the person who asked"]
    D -->|"Refuses"| X["❌ Not done"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class R,R2 good
    class X stop
    class W wait
    class B,D ask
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
| **People** | One page per person: account, second steps, devices, agencies. Disable, enable or sign out everywhere; never oneself or a founder. |
| **Reviews** | Account resets, reported invitations, shared do-not-call, status page incidents and planned maintenance, breach notices, second approvals. |
| **Second approval** | Pausing an agency, giving a membership, breach notices, making a system admin, and management invitations that give system admin or an agency. |
| **Calling and data** | Stop an agency's calls or texts, caps, legal hold, calling rules by area code, carrier standing, restores, shared learning, practice agencies (24 made-up leads, calls and texts stopped). |
| **Work** | The sales inbox (contact form messages come in by themselves, kept 180 days), tasks, renewals, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, playbooks. These are records and reminders: they do not do the thing. |
| **Customer health** | A score, the first 90 days, plans ending. |
| **Usage and money** | Usage by agency and month, profit, payments and failed payments, revenue movement, retention, CSV. |
| **Search** | Ctrl+K: agencies, members, staff, invitations, support conversations. |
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
2. Opens **Calls** and starts the dialer on their leads. Each lead's details, history, script and last notes are on screen as it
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
3. Watches **Team**: who is calling, who is on a break.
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
    title The 63 parts on this page, none done
    "Built, to review" : 25
    "In progress" : 21
    "Planned" : 8
    "Scaffold" : 4
    "Built, simulator, to review" : 4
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
| Skip tracing (on the server) | Scaffold | |
| Finding new numbers for an owner | Planned | Must not be advertised. |
| Leads, tasks, notes, tags, files | In progress | |
| Handoffs, booking, deals, commissions | In progress | |
| Clients and client approval | In progress | |
| Google Calendar for closers | Built, to review | Needs Google's sign-in set up. |
| Reports and overviews | In progress | |
| Goals for the agency, a team or a person | Built, to review | |
| QA scorecards | Built, to review | Beside the older call reviews. |
| Shifts, attendance, timesheets | Built, to review | Counts once people set their status. |
| Website forms, keys, events out | In progress | |
| Referring a lead to another agency | In progress | |
| Leads map | In progress | Server lookups are a scaffold. |

### Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator, to review | |
| Calls screen through the dialer | Built, to review | The web build is given the dialer's address; the dialer there runs the simulator. |
| Phone panel, Call button, live board | Built, to review | Says "not connected yet" until its own address is set. |
| Real calls to the team's own phones (Option B) | Built, to review | A demo shortcut, off until its numbers are set. |
| Several lines at once | Planned | |
| Recording, voicemail drops, machine detection | Built, simulator, to review | |
| Listen, whisper, take over, transfer | Built, simulator, to review | |
| Texts, threads, templates, scheduled and bulk | Built, simulator, to review | |
| Do-not-call | In progress | |
| Consent to text, contact hours, carrier registration | Built, to review | |
| Calling hours in the lead's own time zone | Built, to review | By the number's area code. |
| Calling rules by area code | Built, to review | Empty until the lawyer's list is entered. |
| Stops and caps per agency, closed countries, texts that may not go out | Built, to review | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Real calls through Telnyx | Planned | Next. |

### Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | In progress | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built, to review | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | In progress | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built, to review | |
| Website helper chat | In progress | |
| Drafted support replies | Built, to review | For staff. Off until set up. |
| AI assistants (MCP) | Built, to review | |
| AI campaigns | Scaffold | |

### Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | In progress | |
| Invitation links, open links, names and cards | Built, to review | |
| Access history, end dates, requests, check-up | Built, to review | |
| Roles and what each may see | In progress | |
| Masked numbers, who-opened-what, unusual access | In progress | |
| Leads as CSV | In progress | |
| Call lists, mail lists, PDF reports | Scaffold | |
| Restoring one agency (by staff) | Built, to review | |
| Recycle bin, point-in-time restore | Scaffold | |
| Data requests (access and delete) | In progress | |
| Legal hold | Built, to review | |
| Billing, plans, budgets | Built, parked, to review | Checkout is not open. |

### Looking after the agencies

| Part | State | Notes |
| --- | --- | --- |
| Staff dashboard: agencies, people, reviews, search, switches, announcements | Built, to review | See [the staff dashboard](in-depth/staff-dashboard.md). |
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
| **Auto dialing** | Calling the next lead as soon as the last call is wrapped up. |
| **Several lines at once** | Dialing a few leads together and connecting to the first who answers. In the industry: *power* or *parallel dialing*. |
| **Wrap-up** | The moment after a call when the caller picks the result and the next step. |
| **Result** | What happened on a call: reached, no answer, voicemail, not interested, callback, do not call, transfer... In the code: *disposition* or *outcome*. |
| **Voicemail drop** | A recorded message left on an answering machine in one click. |
| **Masked number** | A phone shown as "••• 1234" to people who should not see it whole. |
| **Second step** | The extra sign-in check after the password: an authenticator code, a code by email or Telegram, or approval on another device. In the code: *MFA*. |
| **Simulator** | A pretend Telnyx inside Caller Whale, used to try calls and texts end to end without real phone lines. |
| **Telnyx** | The phone carrier Caller Whale's calls and texts go through. |
| **Scaffold** | A part of the code that exists as an empty service, with nothing it should do built yet. |
| **Caller Whale** | Always two words, capital C and W. **Turf** is the old project name and stays inside the code only. |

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
        B --> C["Decide on possible repeats"]
        C --> D["Check the numbers<br/>(skip tracing)"]
    end
    subgraph M["Team lead"]
        E["Lead in the team's pool,<br/>unassigned"] --> F{"Share out<br/>or let claim?"}
        F -->|"Share out"| G["Lead has an owner"]
        F -->|"Caller claims it"| G
    end
    D --> E
    G --> H["To the caller"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F ask
```

### From the caller to a deal

```mermaid
flowchart TD
    subgraph C1["Caller"]
        H["Call or text"] --> I["Pick the result,<br/>write a note,<br/>set the next step"]
        I --> J{"Result"}
        J -->|"No answer, voicemail,<br/>call back"| K["Callback task<br/>with a date"]
        K --> H
        J -->|"Interested"| L{"Book or<br/>hand off?"}
    end
    subgraph CL["Closer"]
        N["Accept the handoff, or<br/>take the booked meeting"] --> O["Deal in the pipeline"]
        O --> P{"Closed"}
    end
    L -->|"Book a meeting"| N
    L -->|"Hand off"| N
    J -->|"Not interested"| X["Lead closed"]
    J -->|"Do not call"| Y["Number blocked<br/>for the whole agency"]
    Y --> X
    P -->|"Won: caller and<br/>closer credited"| X
    P -->|"Lost"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Y stop
    class J,L,P ask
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
flowchart LR
    A["Pick a file"] --> B["Uploading<br/>(in pieces)"]
    B --> C["Say what each<br/>column is"]
    C --> D["Loading<br/>and tidying"]
    D --> E["Decide on<br/>possible repeats"]
    E --> F["Leads ready<br/>in the team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F good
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
    N["A phone number<br/>from the list"] --> V["A real number?<br/>(format, area code)"]
    V -->|"No"| Bad["Invalid"]
    V -->|"Yes"| DNC["On a do-not-call list?<br/>(registry file, agency's blocks)"]
    DNC -->|"Yes"| Block["Blocked<br/>(never recommended)"]
    DNC -->|"No"| Hist["Earlier calls<br/>on this number?"]
    Hist -->|"Wrong number,<br/>disconnected"| Bad2["Bad"]
    Hist -->|"Reached the person"| Good["Good"]
    Hist -->|"None, voicemail,<br/>no answer"| Warn["Warning signs?<br/>(unused block, many names,<br/>old evidence)"]
    Warn -->|"Yes"| Sus["Suspicious,<br/>with the reason"]
    Warn -->|"No"| Ok["No recorded problem"]
    Good --> Rank["Rank the lead's numbers:<br/>quality, then mobile, landline, VoIP"]
    Ok --> Rank
    Sus --> Rank
    Rank --> Best["Best number first"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Block,Bad2 stop
    class V,DNC,Hist,Warn ask
```

### Reading a call status

```mermaid
flowchart TD
    S["A call status from a dialer,<br/>e.g. 'LVM' or 'DNC: interested'"] --> D1["Decided before<br/>in this project?"]
    D1 -->|"Yes"| Use["Use that decision"]
    D1 -->|"No"| D2["Every word understood<br/>by the rules?"]
    D2 -->|"Yes, and it is<br/>not ambiguous DNC"| Settle["Settled"]
    D2 -->|"No, or DNC with<br/>another meaning"| Model["Local model may confirm<br/>or flag, never decide alone"]
    Model --> Ask["Waits for a person"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Ask wait
    class D1,D2 ask
```

Do-not-call is never dropped on a guess.

---

## A call

What happens when a caller calls a lead, from the click to the result on the lead. The product side is in
[dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review. The CRM's calling screens are built, to review; real Telnyx calls are next.

### The checks before it rings

```mermaid
flowchart TD
    A["Caller clicks Call<br/>(or the dialer picks the next lead)"] --> B["May this person<br/>call this lead?"]
    B -->|"No"| X["Refused"]
    B -->|"Yes"| C["Number blocked<br/>(do-not-call)?"]
    C -->|"Yes"| X
    C -->|"No"| D["Agency's brand<br/>registered?"]
    D -->|"No"| X
    D -->|"Yes"| E["Inside contact hours<br/>(8:00-21:00, the lead's time),<br/>and the area code's rules?"]
    E -->|"No"| X
    E -->|"Yes"| K["Calls stopped or capped<br/>for this agency?"]
    K -->|"Yes"| X
    K -->|"No"| F["List waiting for<br/>client approval?"]
    F -->|"Yes"| X
    F -->|"No"| G["Minutes left<br/>in the budget?"]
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
    class B,C,D,E,F,G,K ask
    class A person
```

### The call itself

```mermaid
sequenceDiagram
    actor C as Caller
    participant App as CRM app
    participant D as Dialer<br/>(services/telnyx)
    participant Core as crm-core
    participant T as Telnyx<br/>(or the simulator)
    actor L as Lead

    C->>App: Call
    App->>D: Start a call to this lead
    D->>Core: May they? What is the number?
    Core-->>D: Yes, the number, the rules
    D->>T: Dial, detect machines
    T->>L: Rings
    alt A person answers
        T-->>D: Answered (signed message)
        D->>T: Join the caller's browser phone
        D->>T: Record, if the agency asked
        C->>L: Talk
        C->>App: Wrap-up: result, note, next step
        App->>D: Result
    else A machine answers
        T-->>D: Machine
        D->>T: Leave the voicemail drop, hang up
    else No answer, busy, not in service
        T-->>D: What happened
    end
    T-->>D: Hung up
    D->>D: Wait a few seconds for late messages,<br/>decide the result
    D->>Core: Log the call (once, however often sent)
    Core->>Core: Stage, callback task,<br/>do-not-call, team numbers
    Core-->>App: Live update on the lead
```

### Result on the lead

| What the carrier says | Result |
| --- | --- |
| A person answered | What the caller picked; "Reached" if they pick nothing in time |
| Answered, then dropped | What the caller picked, or "Dead call" |
| Answering machine | Voicemail |
| No answer, rang out | No answer |
| Busy, rejected | Not available |
| Not in service | Disconnected |
| Passed to a closer who answered | Transfer (counts as an appointment) |

---

## A lead calls back

What happens when a lead calls one of the agency's numbers. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### Who it rings

```mermaid
flowchart TB
    L["A lead calls an agency number"] --> A{"Their own agent<br/>available?"}
    A -->|"Yes"| R1["Rings their agent"]
    A -->|"No"| B{"Another agent of<br/>the team free?"}
    B -->|"Yes"| R2["Rings the team's<br/>free agents"]
    B -->|"No"| C{"A team lead free?"}
    C -->|"Yes"| R3["Rings the team leads"]
    C -->|"No"| V["Voicemail"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B,C ask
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
    D->>Core: Who works this lead, who is free?
    Core-->>D: The agent, the team, the team leads
    D->>T: Ring the first one free
    T->>A: Rings
    A->>L: Talk
    D->>Core: Log the call as Reached
```

A lead's number is matched to the lead, so the call opens on the right page.

---

## A text

Sending a text to a lead, and what happens when the lead replies. The product side is in
[dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### Sending

```mermaid
flowchart TD
    A["Caller writes a text<br/>(or picks a template)"] --> B["Is this person the<br/>thread's sender?"]
    B -->|"No"| X["Refused: ask to take over"]
    B -->|"Yes"| C["Number blocked<br/>for texts?"]
    C -->|"Yes"| X2["Refused"]
    C -->|"No"| D["Consent to text?<br/>(lead texted first, consent on a<br/>call or form, or for the list)"]
    D -->|"No"| X3["Refused: record consent first"]
    D -->|"Yes"| E["Campaign approved,<br/>standing not suspended?"]
    E -->|"No"| X4["Refused"]
    E -->|"Yes"| F["Inside contact hours?"]
    F -->|"No"| Q["Scheduled for the morning"]
    F -->|"Yes"| G["Sent through Telnyx"]
    G --> H["Queued → sent → delivered<br/>(or failed)"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class H good
    class X,X2,X3,X4 stop
    class B,C,D,E,F ask
    class A person
```

### A reply comes in

```mermaid
flowchart TD
    R["Lead replies"] --> S{"What does it say?"}
    S -->|"Only an opt-out:<br/>STOP, leave me alone"| B1["Blocked at once<br/>(texts, calls or both)"]
    S -->|"'Stop' inside a sentence"| B2["Held: nothing is sent<br/>until a person decides"]
    S -->|"START"| B3["Lifts the block<br/>the reply made"]
    S -->|"Anything else"| T["In the lead's thread"]
    T --> W["Answered within<br/>15 minutes?"]
    W -->|"Yes"| Done["Done"]
    W -->|"No"| N["Team lead is told"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B1 stop
    class S,W ask
    class N person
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
    T["A lead's texts:<br/>one thread"] --> S["The sender: the lead's agent"]
    S -->|"someone above takes it over"| O["Owner or admin, a lead of the team,<br/>its deputy, by rank"]
    O -->|"hand back"| S
    S -->|"ask back"| O
    T --> N["Internal notes,<br/>never sent to the lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O person
```

### A reply nobody answers

```mermaid
flowchart LR
    R["The lead replies"] --> W{"Answered within the<br/>agency's wait? 15 minutes<br/>by default"}
    W -->|"Yes"| OK["✅ Nothing to do"]
    W -->|"No"| A["The team's leads and deputies<br/>are told, or the owner<br/>when the team has none"]
    H["Outside working hours"] -.->|"the wait stops"| W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W ask
```

### Scheduled and bulk texts

```mermaid
flowchart LR
    S["A text with a send time"] --> H{"Inside 8:00 to 21:00,<br/>the lead's time?"}
    H -->|"Yes"| G["Sent"]
    H -->|"No"| Q["Waits for the hours"]
    S --> B{"Number blocked<br/>meanwhile?"}
    B -->|"Yes"| X["❌ Cancelled"]
    BU["One text to many leads:<br/>owner, admins, team leads"] --> L["One text per lead, plus the list<br/>of leads that cannot be texted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
    class Q wait
    class H,B ask
```

---

## Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### A reply that says stop

```mermaid
flowchart TB
    R["A reply from a lead"] --> Q{"Is it only an opt-out?"}
    Q -->|"stop texting me"| T["❌ Texts blocked at once"]
    Q -->|"stop calling me"| C["❌ Calls blocked:<br/>the agency's block list"]
    Q -->|"STOP or leave me alone"| B["❌ Both blocked"]
    Q -->|"stop inside a sentence"| W["Waiting: nothing is sent until<br/>the thread's sender decides"]
    S["START"] -->|"lifts what a reply made"| T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class T,C,B stop
    class W wait
    class Q ask
```

The carrier sends the STOP confirmation on registered numbers.

### On a call

```mermaid
flowchart LR
    L["The lead says<br/>don't call me"] --> C["Captions spot an opt-out"]
    C --> P["The wrap-up pre-selects<br/>Do not call"]
    P --> A["The agent confirms"]
    A --> X["❌ Number blocked for the agency,<br/>or for anyone when the lead said so"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

### Texting standing, over 30 days

```mermaid
flowchart LR
    O["Opt-outs and complaints<br/>counted over 30 days"] --> W["Warned"] --> L["Limited"] --> S["❌ Suspended"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S stop
    class W,L wait
```

The standing is checked every 10 minutes.

---

## Getting ready to call and text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it calls or texts. The product side is in [dialer and SMS](in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

### The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits the business
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> [*]
```

### What it allows

```mermaid
flowchart LR
    B["Brand verified"] --> C["The agency may call"]
    P["Campaign provisioned"] --> T["The agency may text;<br/>its numbers are put on the campaign"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.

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
    D->>B: Check only: minutes or a text for the team, the person, the client
    alt Room left
        B-->>D: Yes
        D->>D: The call or text goes
        D->>B: Charge it once, a call's talk time rounded up to the minute
    else A budget is used up
        B-->>D: Budget reached
        D-->>P: Ask for more
    end
```

### Who sets them

```mermaid
flowchart LR
    O["Owner and admins"] --> S["Budgets per team,<br/>person or client"]
    TL["A team lead"] --> S2["Budgets for<br/>their people"]
    U["Used up"] --> R["A request to raise it"] --> S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```

---

## A handoff, and booking a meeting

Two ways a caller passes a ready lead to a closer. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### A handoff

The lead moves only when the other person accepts. Until then it stays with the caller.

```mermaid
stateDiagram-v2
    [*] --> Requested: Caller asks to hand the lead on
    Requested --> Accepted: The other person accepts
    Requested --> Declined: The other person declines
    Requested --> Cancelled: The caller cancels
    Accepted --> [*]: Lead now belongs to them
    Declined --> [*]: Lead stays with the caller
    Cancelled --> [*]: Lead stays with the caller
```

A handoff stays inside the lead's team.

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
    Core->>Cal: When is each closer busy?
    Cal-->>Core: Busy times (nothing else)
    Core-->>App: Free slots, inside each closer's hours
    C->>App: Pick a slot
    App->>Core: Book it
    Core->>Core: Appointment task on the closer's list
    Core->>Cal: Event in the closer's "Caller Whale" calendar<br/>(time and a link, never the lead's name)
    Core-->>Cl: New appointment
```

### Then the deal

```mermaid
flowchart LR
    A["Qualified"] --> B["Appointment"] --> C["Offer preparation"] --> D["Offer sent"]
    D --> E["Negotiation"] --> F["Under contract"]
    F --> W["Closed won"]
    A & B & C & D & E & F --> L["Closed lost"]
    W --> K["Closer and booking caller credited;<br/>lead closed"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class L stop
    class K person
```

These are the default stages; an agency or a client can set their own. "Closed won" and "Closed lost" always end a deal.

---

## A deal

A deal from the first stage to won or lost, and who is credited. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### The stages

```mermaid
stateDiagram-v2
    state "Offer preparation" as OfferPrep
    state "Offer sent" as OfferSent
    state "Under contract" as Contract
    state "Closed won" as Won
    state "Closed lost" as Lost
    [*] --> Qualified
    Qualified --> Appointment
    Appointment --> OfferPrep
    OfferPrep --> OfferSent
    OfferSent --> Negotiation
    Negotiation --> Contract
    Contract --> Won
    Qualified --> Lost
    Appointment --> Lost
    OfferSent --> Lost
    Negotiation --> Lost
    Contract --> Lost
    Won --> [*]
    Lost --> [*]
```

These are the default stages; an agency or a client can set their own. Closed won and Closed lost always end a deal.

### When it is won

```mermaid
flowchart LR
    W["✅ Closed won"] --> C["The closer and the caller<br/>who booked it are credited"]
    W --> L["The lead closes"]
    W --> K{"Commissions on?"}
    K -->|"Yes"| A["Counted: an amount per appointment<br/>and a share of the deal"]
    K -->|"No"| N["Nothing counted"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class W good
    class K ask
```

Caller Whale counts commissions; it never pays anyone.

---

## An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

### Setting up the domain

```mermaid
flowchart LR
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Checked?"}
    C -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    C -->|"Not yet"| W["Waits"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class C ask
    class O person
```

### Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    Core->>S: Plain text, signed, postal address, unsubscribe link
    S->>L: The email
    L->>S: A reply
    S->>Core: The reply
    Core->>Core: On the lead, without the quoted email
    Note over Core: Nobody answers in 15 minutes, a task for the team lead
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
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>M: Store it
    M->>L: Publish to the chat
    L-->>B: The message, at once
```

### If the live link drops

```mermaid
flowchart LR
    D["Live link drops"] --> P["The Inbox asks the messaging<br/>service every few seconds"]
    P --> OK["A missed message<br/>is only a short delay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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
    K -->|"Into the management, giving<br/>system admin or an agency"| F{"Another founder<br/>to ask?"}
    F -->|"Yes"| W2["Waits for the other founder"]
    F -->|"No"| L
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

### Opening the link

```mermaid
flowchart TD
    A["Open the link"] --> B{"Email on the<br/>invitation?"}
    B -->|"Yes"| C{"Signed in with<br/>that address?"}
    C -->|"Yes"| OK["✅ Access given"]
    C -->|"No, signed out"| D["Sign in or sign up,<br/>the address filled in and locked"] --> OK
    C -->|"Someone else"| E["Nothing given:<br/>sign out and switch"]
    B -->|"No, an open link"| G{"First to use it?"}
    G -->|"No"| X["❌ Already used"]
    G -->|"Yes"| H["Claimed; a new account<br/>confirms its email first"] --> OK
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class X stop
    class E wait
    class B,C,G ask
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
    A["Open callerwhale.com,<br/>the web app or the desktop app"] --> B{"How?"}
    B -->|"Email and password"| C["Enter them"]
    B -->|"Google"| D["Google's page<br/>(in the person's own browser)"]
    C --> E["Second step<br/>needed?"]
    D --> E
    E -->|"No"| G["Signed in"]
    E -->|"Yes"| F["Authenticator code, email or Telegram code,<br/>approval on another device, or a recovery code"]
    F --> G
    G --> H["More than one agency?"]
    H -->|"Yes"| I["Pick one"]
    H -->|"No"| J["Into the CRM"]
    I --> J
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B,E,H ask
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
    G->>A: Sign in
    A->>F: Is the password right?
    F-->>A: Yes
    A-->>App: Second step, please
    P->>App: Code
    App->>A: Code
    A-->>App: Short-lived signed token + refresh token
    App->>G: Any CRM request, with the token and the agency
    G->>G: Token signature good, not expired?
    G->>Core: The request
    Core->>Core: Check the token again, with auth's public keys
    Core->>Z: What may this person do in this agency?
    Z-->>Core: Their rights
    Core-->>App: Only what they may see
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

**State:** leads as CSV in progress. Call lists, mail lists and PDF reports are a scaffold.

### Who may export leads

```mermaid
flowchart TB
    E["Export leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows<br/>team leads?"}
    T -->|"Yes"| A2["✅ Their own team"]
    T -->|"No"| X["❌ Refused"]
    Q -->|"Caller"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,A2 good
    class X stop
    class Q,T ask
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

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and point-in-time restore are a scaffold.

### What can be undone, and for how long

```mermaid
flowchart LR
    M["A merge of two leads"] -->|"within 7 days"| U["Undone"]
    I["A fresh import<br/>nobody has worked"] -->|"within 24 hours"| U
    A["An archived lead"] -->|"any time, one action"| U
    D["A deleted list"] -.->|"recycle bin, 30 days:<br/>scaffold"| U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Restoring one agency

```mermaid
flowchart TB
    S["Caller Whale's staff,<br/>with their second step"] --> C["The agency's owner confirms,<br/>with their second step"]
    C --> R["The agency is restored<br/>from a server backup"]
    R --> X["People deleted on request<br/>are deleted again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S person
```

Server backups of every database are kept off the server; see operations.

---

## A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### The request

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner or an admin finds every<br/>record with their phone or email"]
    F --> W{"What did they ask?"}
    W -->|"What do you hold?"| E["Export it as one file"]
    W -->|"Delete me"| D["Delete all of it"]
    D --> B["❌ Their number stays blocked,<br/>so they are not called again"]
    D --> K["Stays deleted after any restore"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
    class W ask
```

---

## Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### Ways in and out

```mermaid
flowchart LR
    F["A form on the<br/>agency's website"] -->|"with the consent<br/>wording ticked"| L["Leads"]
    K["A key for another tool"] -->|"add and read<br/>leads and deals"| L
    L -->|"booked, won"| E["Events out to<br/>another system"]
    K -.-x X["❌ A key never calls,<br/>texts or spends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

### Sending a lead to another agency

```mermaid
flowchart TB
    A["The person agrees"] --> S["The lead is referred to another<br/>Caller Whale agency"]
    S --> W["Only name, phone, email, address<br/>and a note go, with any block"]
    W --> Q{"The other agency"}
    Q -->|"accepts"| OK["✅ A lead there"]
    Q -->|"declines"| NO["Stays here"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class Q ask
```

---

## AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

### On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"Yes"| T["The lead's side written out"]
    T --> S["Word rules spot signals: a callback asked,<br/>agreeing to meet, an opt-out, price asked"]
    S --> W["The wrap-up's result<br/>is pre-selected"]
    W --> A["The agent confirms<br/>or dismisses"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Q ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

### Who switches suggestions on

```mermaid
flowchart LR
    O["The owner turns them on"] --> TL["A team lead may turn<br/>them off for the team"]
    TL --> P["A person may hide them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```

### What the AI is sent

```mermaid
flowchart LR
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> AI["The AI"]
    AI --> D["A draft or a summary"]
    D --> P["The person reads,<br/>changes and sends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### AI assistants (MCP)

```mermaid
flowchart LR
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks which tools<br/>it may use"]
    T --> M["mcp.callerwhale.com"]
    M -.-x X["❌ Nothing it does can call,<br/>text or spend"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

---

## Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### A merge

```mermaid
flowchart LR
    A["Two copies of<br/>the same person"] --> M["Merged: notes, calls, tasks,<br/>deals and tags move to one"]
    M -->|"within 7 days"| U["Undone"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Archive or delete

```mermaid
flowchart TB
    L["A lead"] --> Q{"Who?"}
    Q -->|"A caller"| A["Archived:<br/>comes back with one action"]
    Q -->|"Owner or admin"| D["Deleted for good"]
    K["The owner's keeping time"] --> R["Unworked leads that are due<br/>are shown: the owner removes them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Q ask
```

Nothing is deleted by itself.

---

## A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](in-depth/leads-map.md).

**State:** in progress, not finished. The server's exact locations and "leads near here" are a scaffold.

### Placing a lead

```mermaid
flowchart LR
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["Exact"]
    A -->|"No"| B{"Address looked up,<br/>once, when asked?"}
    B -->|"Yes"| P
    B -->|"Not yet"| Z["ZIP code centre,<br/>marked approximate"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B ask
```

### Using the map

```mermaid
flowchart LR
    O["Open the map"] --> V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    V -->|"pick a pin"| C["The lead's card:<br/>owner, address, stage"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

---

## A client approves a list

When a client wants to see a list before anyone calls it. The product side is in [CRM](in-depth/crm.md).

**State:** in progress, not finished.

### Before anyone calls

```mermaid
flowchart TB
    L["A list for a client who<br/>approves lists first"] --> W["Waiting for the client:<br/>no calls, no texts"]
    W --> Q{"The client"}
    Q -->|"approves"| OK["✅ The team may call and text"]
    Q -->|"asks for changes"| C["Shows on the agency's Overview"]
    C --> W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class Q ask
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

**State:** everything drawn is built, except the mobile app (dashed: planned). The scaffolds are listed below the
map.

### Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants<br/>via mcp"]
        Mob["Mobile app"]:::later
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["The services behind it (private network)"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    GW --> Auth & CRM & Imp & Tel & Chat & More
    classDef later stroke-dasharray: 5 5
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

The services use these outside providers:

```mermaid
flowchart LR
    Tel["dialer-sms"] --> Telnyx["Telnyx<br/>phone carrier"]
    Auth["auth"] --> Firebase["Firebase<br/>passwords"]
    CRM["crm-core"] --> SES["Amazon SES<br/>email to leads"]
    Notif["notifications"] --> SMTP["Mail server<br/>Caller Whale's emails"]
    Bill["billing"] --> Paddle["Paddle<br/>payments"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Paddle also sends billing signed messages about payments, through the gateway.

### Who talks to whom inside

```mermaid
flowchart LR
    Imp["importing-lists"] --> Wk["importing-worker"] --> Core["crm-core"]
    Tel["dialer-sms"] -->|"may they call? log the call"| Core
    Tel -->|"minutes and texts"| Bill["billing"]
    Core -->|"what may they do?"| Authz["authz"]
    Auth["auth"] --> Authz
    Bill --> Authz
    Core -->|"emails, reports"| Notif["notifications"]
    Auth -->|"codes, invitations"| Notif
    Core --> Learn["learning"]
    Msg["messaging"] --> Live["live"]
    Tel -->|"status changes"| Core
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| ai-campaigns, exports, backup-restore, leads-map, skip-tracing (server) | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

### The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle takes payments; billing records what Paddle's signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
