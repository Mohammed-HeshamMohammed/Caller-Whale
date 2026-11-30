# Merging, archiving and deleting a lead

Two copies of the same person, a lead put away, and a lead removed for good. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## A merge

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

## Archive or delete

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
