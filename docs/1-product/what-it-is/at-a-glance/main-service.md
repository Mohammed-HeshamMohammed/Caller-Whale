# The main service: calling and texting

**Calling and texting leads from inside Caller Whale. This is the part people pay for. Everything else is there to make the
calling better.**

## Everything feeds the calling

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

## A call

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

## A text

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

## Where it stands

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

## The calling rules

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
