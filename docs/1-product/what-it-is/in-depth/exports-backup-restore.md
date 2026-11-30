# Exports, backup and restore

Getting data out of Caller Whale, and getting it back when something goes wrong.

## In pictures

### Who may export leads

```mermaid
flowchart LR
    E["Leads as CSV"] --> O["👑 Owner, admins:<br/>any leads"]
    E --> T["🧭 Team lead:<br/>own team, if allowed"]
    E -.-x C["📞 Callers: never"]
    O --> R["📝 Every export recorded"]
    T --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,T,C person
```

### Getting things back

```mermaid
flowchart LR
    M["A merge"] -->|"undo within 7 days"| B["Back"]
    I["A fresh import"] -->|"remove within 24 hours"| B
    A["An archived lead"] -->|"one action"| B
    G["A whole agency"] -->|"restored by staff,<br/>owner confirms"| B
    D["A deleted list"] -.->|"recycle bin, 30 days:<br/>scaffold"| B
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## Exports

| Export | Who may | State |
| --- | --- | --- |
| **Leads as CSV** | The owner and admins, any leads. A team lead only their own team, and only if the owner allows it. Callers never. | In progress |
| **A list's original file and its checked copy** | Whoever works the list, in the desktop app | In progress |
| **One person's records** (a data request) | The owner or an admin | In progress |
| **A person's own account data** | Anyone, for themselves | In progress |
| **Call lists, mail lists, report files (PDF)** | | Scaffold (`scaffolds/exports`) |
| **A whole workspace download** | | Scaffold |

Every export of leads is recorded: who, when, which leads. Cells that look like spreadsheet formulas are written as plain text, so
an export cannot run anything when it is opened.

## Backup and restore

| What | State |
| --- | --- |
| **Server backups** of every database, kept off the server | Run by Caller Whale; see [operations](../../../3-company/operations/README.md) |
| **Restoring one agency** from a backup, by Caller Whale's staff with the agency owner's confirmation (both with their second step) | Built, to review |
| **Archived leads** come back with one action | In progress |
| **Undoing a merge** within 7 days | In progress |
| **Removing a fresh import** within 24 hours | In progress |
| **A recycle bin** for deleted lists, for 30 days | Scaffold (`scaffolds/backup-restore`) |
| **Point-in-time restore** chosen by the agency | Scaffold |

A person deleted on request stays deleted after a restore: the restore deletes them again.
