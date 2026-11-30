# A text thread

Who sends a lead's texts, who may take the thread over, and what happens to a reply nobody answers. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## One thread, one sender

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

## A reply nobody answers

```mermaid
flowchart LR
    R["💬 The lead replies"] --> W{"Answered within the<br/>agency's wait? 15 minutes<br/>by default"}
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

## Scheduled and bulk texts

```mermaid
flowchart LR
    S["A text with a send time"] --> H{"Inside 8:00 to 21:00,<br/>agency time?"}
    H -->|"Yes"| G["Sent"]
    H -->|"No"| Q["⏸️ Waits for the hours"]
    S --> B{"Number blocked<br/>meanwhile?"}
    B -->|"Yes"| X["⛔ Cancelled"]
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
