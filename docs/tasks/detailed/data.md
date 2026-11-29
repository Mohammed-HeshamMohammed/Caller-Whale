# Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Needs | Source | Taken by | Status |
| --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | — | `services/importing-*` READMEs | | open |
| DAT-02 | Turn on the CRM's import check (P-5) | DAT-01 | Step 39 | | open |
| DAT-03 | US-only phone numbers at import | DAT-01 | Step 25, D272, D273 | | open |
| DAT-04 | Skip tracing and its use counted in budgets | CRM-07 | Step 22, D218 | | open |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | LAW-17 | [Learning store compliance](../../history/old-docs/legal/research/learning-store-compliance.md) | | open |
| DAT-06 | Business numbers for Malaa and JooJoo: what a sign-up, an import and a call cost us, from the real data | INF-02 | Team plan | | open |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | Desktop un-parked | Step 52, D388 | | open |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | — | [Skip tracing](../../product/detailed/skip-tracing.md) |  | open |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | — | [Leads map](../../product/detailed/leads-map.md) |  | open |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | — | [Skip tracing](../../product/detailed/skip-tracing.md) |  | open |

## Done

Built and tested. A done task is one piece of work; the part it belongs to may still be in progress.

| ID | Task | Needs | Source | Taken by | Status |
| --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`) | — | [A list import](../../flow-charts/detailed/list-import.md) |  | done |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | — | [How a number is checked](../../flow-charts/detailed/skip-tracing.md) |  | done |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | LAW-17 | [AI](../../product/detailed/ai.md) |  | done |
