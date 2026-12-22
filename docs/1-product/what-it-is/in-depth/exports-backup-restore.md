# Exports, backup and restore

Getting data out of Caller Whale, and getting it back when something goes wrong.

## In pictures

### Who may export leads

```mermaid
flowchart TB
    E["Leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner, admin"| O["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows it?"}
    T -->|"Yes"| OT["✅ Their own team"]
    T -->|"No"| X["❌ Refused"]
    Q -->|"Anyone else"| X
    O & OT --> R["Every export recorded"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class O,OT good
    class X stop
    class Q,T ask
```

### Getting things back

```mermaid
flowchart TB
    Q{"What to get back?"} -->|"Two leads merged"| M{"Within 7 days?"}
    Q -->|"A fresh import"| I{"Within 24 hours,<br/>not worked?"}
    Q -->|"An archived lead"| B1["✅ Back, one action"]
    Q -->|"A whole agency"| G{"The owner<br/>confirms?"}
    Q -->|"A deleted list"| D["Recycle bin, 30 days:<br/>put back, or gone for good"]
    M -->|"Yes"| B2["✅ Two leads again"]
    M -->|"No"| N2["Stays one lead"]
    I -->|"Yes"| B3["✅ Removed in one go"]
    I -->|"No"| N3["Lead by lead"]
    G -->|"Yes"| B4["✅ Staff restore it"]
    G -->|"No"| N4["Stays as it is"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B1,B2,B3,B4 good
    class D wait
    class Q,M,I,G ask
```

## Exports

| Export | Who may | State |
| --- | --- | --- |
| **Leads as CSV** | The owner and admins, any leads. A team lead only their own team, and only if the owner allows it. Callers never. | In progress |
| **A list's original file and its checked copy** | Whoever works the list, in the desktop app | In progress |
| **One person's records** (a data request) | The owner or an admin | In progress |
| **A person's own account data** | Anyone, for themselves | In progress |
| **Call lists, mail lists, report files (PDF or CSV)** | The same people as leads as CSV; the results report the owner and admins, or a team lead for their team. Do-not-call and blocked numbers are left out of call lists, and every list is recorded | Built, to review (`services/exports`); no button for them in the apps yet |
| **A whole workspace download** | The owner, with their second step. One zip: every CRM table as CSV and as JSON, the files on leads, and the calls and texts. Keys, secrets and link addresses are left out; it is ready within about 30 minutes, the owner is told, and it stays 7 days. Every request and download is recorded | Built, to review |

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
| **A recycle bin** for deleted lists, for 30 days: an admin puts a list back with its leads, or the owner or an admin deletes it for good sooner | Built, to review |
| **Restoring to a day** the agency's owner picks, from the last 30 daily backups (with the second step; Caller Whale's staff run it) | Built, to review |

A person deleted on request stays deleted after a restore: the restore deletes them again.
