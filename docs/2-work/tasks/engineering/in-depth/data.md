# Data and imports

`engines/skip-engine`, `importing-lists`, `importing-worker`, `learning`.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-*` READMEs | Reem |  | open | — | — |
| DAT-02 | Turn on the CRM's import check (P-5) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 39](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Reem |  | open | — | — |
| DAT-03 | US-only phone numbers at import | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | DAT-01 | [Step 25](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D272](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision), [D273](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Reem |  | open | — | — |
| DAT-04 | Skip tracing and its use counted in budgets | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | CRM-07 | [Step 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order), [D218](../../../plans/in-depth/people-teams-chats-clients/README.md#every-decision) | Mohammed |  | open | — | — |
| DAT-05 | The learning store's switch-on, once the legal checklist is done | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | [Learning store compliance](../../../../4-history/old-docs/legal/research/learning-store-compliance.md) | Mohammed |  | open | — | — |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | INF-02 | [Team plan](../../../../3-company/team/README.md) | Reem |  | open | — | — |
| DAT-11 | Skip tracing on the server (`scaffolds/skip-tracing`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open | — | — |
| DAT-12 | Exact locations and "leads near here" on the server (`scaffolds/leads-map`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Leads map](../../../../1-product/what-it-is/in-depth/leads-map.md) | Mohammed |  | open | — | — |
| DAT-13 | Finding new numbers for an owner. Must not be advertised until it is built | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Skip tracing](../../../../1-product/what-it-is/in-depth/skip-tracing.md) | Mohammed |  | open | — | — |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| DAT-08 | The import path: upload in pieces, column mapping, tidying, repeats, merge into leads (`importing-lists`, `importing-worker`, `crm-core`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/importing-lists`, `services/importing-worker`, `services/crm-core/imports.go` | Mohammed |  | built | — | — |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call. Reviewed (2026-12-10): on the real CRM, saving a check said "Lead verdicts updated" but its verdicts stayed on that one device (the action was device-only) and went at the next sync, so a lead the check found do-not-call could still be dialled from the server; each changed verdict is now sent as a lead change, and Do not call also marks the lead do-not-call on the server. Tested in `tests/remote.test.mjs` (apps/crm). Checked, not changed: the desktop host and the dev bridge let the window reach only the Skip Tracing commands, and the dev bridge only from this computer and the page's own origin; a do-not-call number is never the best phone. Noted, not changed: a big list sends one change per lead, queued like any other | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `engines/skip-engine`, `apps/crm/src/engine.ts` | Reem |  | built | [#369](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/369) | — |
| DAT-10 | The learning store (`learning`): keyed hashes and shapes only, off by default | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-17 | `services/learning` | Mohammed |  | built | — | — |
| DAT-07 | Package the skip engine for the desktop app as a sidecar | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | `apps/crm-desktop/src/sidecar.rs`; `tauri.package.conf.json` ships `engines/skip-engine` | Reem |  | built | — | — |
