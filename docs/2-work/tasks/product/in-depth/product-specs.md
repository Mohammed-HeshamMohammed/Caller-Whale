# Product specs and the API contract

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
