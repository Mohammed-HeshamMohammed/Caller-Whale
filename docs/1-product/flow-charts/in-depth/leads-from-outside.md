# Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## Ways in and out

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

## Sending a lead to another agency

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
