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

## Who does which step

```mermaid
flowchart TB
    subgraph R["🔎 Researcher"]
        direction LR
        S1["Step 1: List in"] --> S2["Step 2: Clean it"]
    end
    subgraph M["🧭 Team lead"]
        direction LR
        S3["Step 3: Share out"]
    end
    subgraph C["📞 Caller"]
        direction LR
        S4["Step 4: Call or text"] --> S5["Step 5: Write it down"] --> S6["Step 6: Hand off"]
    end
    subgraph CL["🤝 Closer"]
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
flowchart LR
    F["📄 Any CSV<br/>or Excel file"] --> M["Say what each<br/>column is"]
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

### Step 6: passing it on

```mermaid
flowchart LR
    C["📞 Caller"] -->|"hand off"| W["Waits for<br/>the closer"]
    W -->|"accepted"| CL["🤝 Closer owns it"]
    W -->|"not yet"| C
    C -->|"book"| K["📅 A free time in<br/>the closer's calendar"]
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

### Step 7: the deal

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

## Around the path

```mermaid
mindmap
  root((Keeps the path working))
    💬 Team chat
      The team talks beside the leads
    📊 The manager's view
      Who is calling now
      What is overdue
      Weekly reports
    ⚖️ Calling rules
      Do-not-call
      Consent to text
      Calling hours
    🔒 Safety
      Two-step sign-in
      Hidden numbers
      Who opened what
```

---

More: [the flow charts](../../flow-charts/README.md) · in detail: [lists](../detailed/lists-and-importing.md),
[skip tracing](../detailed/skip-tracing.md), [dialer and SMS](../detailed/dialer-and-sms.md), [CRM](../detailed/crm.md)
