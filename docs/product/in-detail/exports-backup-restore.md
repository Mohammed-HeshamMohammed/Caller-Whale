# Exports, backup and restore

Getting data out of Caller Whale, and getting it back when something goes wrong.

## Exports

| Export | Who may | State (2026-11-29) |
| --- | --- | --- |
| **Leads as CSV** | The owner and admins, any leads. A team lead only their own team, and only if the owner allows it. Callers never. | Works |
| **A list's original file and its checked copy** | Whoever works the list, in the desktop app | Works |
| **One person's records** (a data request) | The owner or an admin | Works |
| **A person's own account data** | Anyone, for themselves | Works |
| **Call lists, mail lists, report files (PDF)** | | Scaffold (`scaffolds/exports`) |
| **A whole workspace download** | | Scaffold |

Every export of leads is recorded: who, when, which leads. Cells that look like spreadsheet formulas are written as plain text, so
an export cannot run anything when it is opened.

## Backup and restore

| What | State (2026-11-29) |
| --- | --- |
| **Server backups** of every database, kept off the server | Run by Caller Whale; see [operations](../../operations/README.md) |
| **Restoring one agency** from a backup, by Caller Whale's staff with the agency owner's confirmation (both with their second step) | Built |
| **Archived leads** come back with one action | Works |
| **Undoing a merge** within 7 days | Works |
| **Removing a fresh import** within 24 hours | Works |
| **A recycle bin** for deleted lists, for 30 days | Scaffold (`scaffolds/backup-restore`) |
| **Point-in-time restore** chosen by the agency | Scaffold |

A person deleted on request stays deleted after a restore: the restore deletes them again.
