# Caller Whale: product tasks in depth, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [product-tasks-in-depth.pdf](../../../../pdf-library/tasks/product/in-depth/product-tasks-in-depth.pdf).

## Contents

- [Product specs and the API contract](#product-specs-and-the-api-contract)
- [Docs](#docs)

---

## Product specs and the API contract

Turning research into what engineers build: a spec per feature with its acceptance checks, and the API contract the apps and
services share (`contracts/api-v1.yaml`, `contracts/events.md`). The code stays with its owners; the spec says what done means.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| SPEC-01 | Read `contracts/api-v1.yaml` and `contracts/events.md` against the running gateway; list what is missing or out of date | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem and Nadra test | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| SPEC-03 | Specs for the next web screens Reem and Nadra build, one per screen, from the [web rebuild](../../../plans/in-depth/web-rebuild/README.md) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | SPEC-02 | [Web rebuild](../../../plans/in-depth/web-rebuild/README.md) | Ahmed |  | open | — | — |
| SPEC-04 | Every new endpoint added to `api-v1.yaml` before its code, and reviewed in the pull request | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | SPEC-01 | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | [5](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| SPEC-06 | Learn enough Go to read the `assistant` and `mcp` services and change their prompts and tool lists, with Mohammed | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |

---

## Docs

The product docs, flow charts and PDFs. How they are built: [product PDFs](../../../../pdf-library/product/README.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| DOC-06 | Keep every page true to the code: when a part changes state, change its page, its chart and the PDFs in the same change | [5](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Product](../../../../1-product/what-it-is/README.md) | Mohammed |  | open | — | — |
| DOC-09 | Tasks of an early phase that need a later one: move the phase or drop the need (TEL-06, AI-08, AI-10, CRM-17, WEB-34) | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md#questions-found-while-writing-this) | Mohammed |  | open | — | — |
| DOC-10 | Bring `services/telnyx/README.md` up to date: its "Not built yet", its state and its folder name are older than the code | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/README.md` | Mohammed |  | open | — | — |

### Built, needs work and review

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| DOC-01 | The at-a-glance product pages, pictures first, with a PDF each and all in one | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [at a glance](../../../../1-product/what-it-is/at-a-glance/README.md) | Mohammed |  | built | — | — |
| DOC-02 | The in-depth product pages, every rule and its state, pictures first, with a PDF each and all in one | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [in depth](../../../../1-product/what-it-is/in-depth/README.md) | Mohammed |  | built | — | — |
| DOC-03 | Flow charts, at a glance and in depth, each with a PDF and all in one | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Flow charts](../../../../1-product/flow-charts/README.md) | Mohammed |  | built | — | — |
| DOC-04 | The PDF tool: colours by meaning, diagrams drawn large enough to read | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `tools/docs-pdf.mjs` | Mohammed |  | built | — | — |
| DOC-05 | Every page says plainly that nothing is finished yet, and no page carries a creation date | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Where each part stands](../../../../1-product/what-it-is/in-depth/status.md) | Mohammed |  | built | — | — |
| DOC-07 | Tasks, at a glance and in depth, with a PDF each and all in one; the at-a-glance pages made from the lists by `tools/docs-tasks.py` | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Tasks](../../README.md) | Mohammed |  | built | — | — |
| DOC-08 | Every task checked against the code: built tasks name the code that shows them, partly built tasks say what is left | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `docs/2-work/tasks/README.md/` | Mohammed |  | built | — | — |
