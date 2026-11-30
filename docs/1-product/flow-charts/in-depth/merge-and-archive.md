# Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## A merge

```mermaid
flowchart TB
    A["Two copies of the same person"] --> R{"A team lead, admin or owner, same client,<br/>and no open handoff on either?"}
    R -->|"No"| X["❌ Refused, with the reason"]
    R -->|"Yes"| M["Merged: notes, calls, tasks, deals,<br/>handoffs and tags move to one"]
    M --> Q{"Undo within 7 days?"}
    Q -->|"Yes"| U["Two leads again"]
    Q -->|"No"| K["Stays one lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U,K good
    class X stop
    class R,Q ask
```

## Archive or delete

```mermaid
flowchart TB
    L["A lead"] --> Q{"What is asked?"}
    Q -->|"Archive, by someone<br/>who may edit it"| A["Archived"] -->|"one action"| L
    Q -->|"Delete for good"| W{"Owner or admin?"}
    W -->|"No"| X["❌ Refused: archive it"]
    W -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| X
    H -->|"No"| D["❌ Deleted for good"]
    L -->|"unworked past the<br/>owner's keeping time"| R["Listed as due"]
    R --> O{"The owner decides"}
    O -->|"Remove"| H
    O -->|"Keep, with a reason"| L
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X,D stop
    class A,R wait
    class Q,W,H,O ask
```

Nothing is deleted by itself.
