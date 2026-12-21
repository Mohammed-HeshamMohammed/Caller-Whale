# Nadra

**Developer.** 3 tasks: 3 not built, 0 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What Nadra owns

```mermaid
mindmap
  root((Nadra))
    Owns
      The CRM and website front ends, with Reem
      data quality, pre-merge checks and browser tests, with Reem
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Nadra's tasks
    "Not built" : 3
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Does** | CRM screens and the website; Data quality; Pre-merge checks and browser tests; Merging pull requests; Pilot |
| **Is asked first** | Server features (Go) and architecture; Specs and the API contract; Go / no-go |

## The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads; end with one page: how it works, what looks weak, what is still unsure | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-08 | Set up the project on your own computer, write down every step that fails or is not explained, and fix the setup guide (Nadra with Reem) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| WEB-38 | Fix one screen problem found in week one, on importing or on a phone, with screenshots before and after | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
