# Stopping texts and calls

What a lead's "stop" does, and how an agency's texting standing is kept. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## A reply that says stop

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

## On a call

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

## Texting standing, over 30 days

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
