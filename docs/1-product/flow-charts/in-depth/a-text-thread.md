# A text thread

Who sends a lead's texts, who may take the thread over, and what happens to a reply nobody answers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## One thread, one sender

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

## A reply nobody answers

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

## Scheduled and bulk texts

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
