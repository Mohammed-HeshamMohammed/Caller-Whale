# How Caller Whale works

**Every lead takes the same path, from a list to a deal.** A **lead** is one person to call about one property.

## The path of a lead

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

## Who does which step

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

## Each step, in a picture

### Step 1 and 2: a list comes in clean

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

### Step 3: every lead gets one owner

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

### Step 4 and 5: one call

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

### Step 6: passing it on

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

### Step 7: the deal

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

## Around the path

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
