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

## A text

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
      Live board
    ❌ Planned
      Several lines at once
```

A **simulator** is a pretend phone company. Real phone lines come next, through Telnyx. The calling screens are built and wait for review and their settings.

## The calling rules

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

More: [in depth](../in-depth/dialer-and-sms.md) · the flow charts: [a call](../../flow-charts/in-depth/a-call.md),
[a text](../../flow-charts/in-depth/a-text.md)
