# Getting things back

Undoing mistakes, from one merge to a whole agency. The product side is in [exports, backup and restore](../../what-it-is/in-depth/exports-backup-restore.md).

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and point-in-time restore are a scaffold.

## What can be undone, and for how long

```mermaid
flowchart LR
    M["A merge of two leads"] -->|"within 7 days"| U["Undone"]
    I["A fresh import<br/>nobody has worked"] -->|"within 24 hours"| U
    A["An archived lead"] -->|"any time, one action"| U
    D["A deleted list"] -.->|"recycle bin, 30 days:<br/>scaffold"| U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## Restoring one agency

```mermaid
flowchart TB
    S["Caller Whale's staff,<br/>with their second step"] --> C["The agency's owner confirms,<br/>with their second step"]
    C --> R["The agency is restored<br/>from a server backup"]
    R --> X["People deleted on request<br/>are deleted again"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class S person
```

Server backups of every database are kept off the server; see operations.
