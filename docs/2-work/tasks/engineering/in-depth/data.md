# Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-*` READMEs | Reem |  | open |
| DAT-02 | Turn on the CRM's import check (P-5) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open |
| DAT-03 | US-only phone numbers at import | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 25](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D272](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D273](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Reem |  | open |
| DAT-04 | Skip tracing and its use counted in budgets | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-07 | [Step 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D218](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | [Learning store compliance](../../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Mohammed |  | open |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-02 | [Team plan](../../../../3-company/team/README.md) | Reem |  | open |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Leads map](../../../../1-product/what-it-is/in-depth/leads-map.md) | Mohammed |  | open |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`). Reviewed (2026-12-10): starting an upload made the new list in the CRM before checking the chosen team, so an import refused for its team left an empty list behind each time; the list is now made last, after the checks and after the job and its folder are ready, and the job is only saved once the list is made, so a refused or failed import leaves no list. Tested in `TeamChoiceTest` (importing-lists). Noted, not changed: if the CRM makes the list but its answer is lost, or saving the job fails in the instant after, an empty list is still left (the person uploading cannot always delete a list: that is the owner's and admins'); two uploads started at the same instant can pass the three-at-a-time limit together; a piece sent again after the upload is complete can still replace one the worker is about to read (only the uploader's own file, and its fingerprint is checked again) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-lists`, `services/importing-worker`, `services/crm-core/imports.go` | Mohammed |  | built |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `engines/skip-engine`, `apps/crm/src/engine.ts` | Reem |  | built |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | `services/learning` | Mohammed |  | built |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | `apps/crm-desktop/src/sidecar.rs`; `tauri.package.conf.json` ships `engines/skip-engine` | Reem |  | built |
