# Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | — | `services/importing-*` READMEs | Reem | | open |
| DAT-02 | Turn on the CRM's import check (P-5) | DAT-01 | Step 39 | Reem | | open |
| DAT-03 | US-only phone numbers at import | DAT-01 | Step 25, D272, D273 | Reem | | open |
| DAT-04 | Skip tracing and its use counted in budgets | CRM-07 | Step 22, D218 | Mohammed | | open |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | LAW-17 | [Learning store compliance](../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Mohammed | | open |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | INF-02 | Team plan | Reem | | open |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | — | [Skip tracing](../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed | | open |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | — | [Leads map](../../../1-product/what-it-is/in-depth/leads-map.md) | Mohammed | | open |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | — | [Skip tracing](../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`) | — | `services/importing-lists`, `services/importing-worker`, `services/crm-core/imports.go` | Mohammed | | built |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | — | `engines/skip-engine`, `apps/crm/src/engine.ts` | Reem | | built |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | LAW-17 | `services/learning` | Mohammed | | built |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | Desktop un-parked | `apps/crm-desktop/src/sidecar.rs`; `tauri.package.conf.json` ships `engines/skip-engine` | Reem | | built |
