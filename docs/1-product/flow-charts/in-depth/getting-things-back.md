# Getting things back

Undoing mistakes, from one merge to a whole agency. The product side is in [exports, backup and restore](../../what-it-is/in-depth/exports-backup-restore.md).

**State:** restore by staff built; archive, merge undo and import removal in progress; the recycle bin and restoring to a day the owner picks are built, to review.

## What can be undone, and for how long

```mermaid
flowchart TB
    Q{"What went wrong?"} -->|"Two leads merged"| M{"Within 7 days?"}
    M -->|"Yes"| U1["✅ Two leads again"]
    M -->|"No"| N1["❌ Stays merged"]
    Q -->|"A list brought in"| I{"Within 24 hours, and<br/>no lead worked yet?"}
    I -->|"Yes"| U2["✅ Removed in one go"]
    I -->|"No"| N2["Remove its leads<br/>one by one"]
    Q -->|"A lead archived"| U3["✅ Back, one action"]
    Q -->|"A lead deleted for good"| G["Only with a restore<br/>of the whole agency"]
    Q -->|"A list deleted"| D["Recycle bin, 30 days:<br/>put back, or gone for good"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class U1,U2,U3 good
    class N1 stop
    class D wait
    class Q,M,I ask
```

## Restoring one agency

```mermaid
flowchart TB
    A["Staff put a backup into a<br/>separate restore copy"] --> S["Staff ask for the restore,<br/>with their second step"]
    S --> C{"The agency's owner confirms,<br/>with their second step?"}
    C -->|"Not yet"| W["Waits"] --> C
    C -->|"Yes"| R["Staff run it: the agency's data<br/>is replaced with the copy's"]
    W -->|"staff cancel it"| X["❌ Cancelled"]
    C -->|"confirmed, then<br/>staff cancel"| X
    R --> B["Numbers blocked since stay blocked"]
    R --> D["People deleted on request<br/>are deleted again"]
    R --> V["Every device starts over"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class W wait
    class X stop
    class C ask
```

The owner can also ask, with their second step, to go back to one of the last 30 daily backups: asking is the confirmation, and staff run it.

Server backups of every database are kept off the server; see operations.
