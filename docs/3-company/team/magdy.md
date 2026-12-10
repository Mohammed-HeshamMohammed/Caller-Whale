# Magdy

**Co-founder · COO.** 26 tasks: 19 not built, 7 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What Magdy owns

```mermaid
mindmap
  root((Magdy))
    Owns
      Leads engineering day to day
      merges pull requests
      the servers
    Answers for
      Mobile app
      Merging pull requests
      Servers
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Magdy's tasks
    "Not built" : 19
    "Built, to review" : 7
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Mobile app; Merging pull requests; Servers |
| **Does** | Merging pull requests; Servers; Pilot; Release and publish |
| **Is asked first** | Open decisions; CRM screens and the website; Pre-merge checks and browser tests; Go / no-go |
| **Is told** | Server features (Go) and architecture |

## The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| BIZ-13 | Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-15 | Weekly meeting and status format between Mohammed and Magdy | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| BIZ-16 | Hiring: the profile of a Go developer to help with the backend | [Company and business](../../2-work/tasks/company/in-depth/business.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| INF-01 | Learn the setup: production branches, the image swap, each Coolify app | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-03 | The first restore test, then once a month | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-05 | The ClamAV container for scanning files on leads | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| INF-09 | Tune alert lines with real traffic | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| INF-10 | Set the agent, assistant and billing settings in Coolify (AGENT_TOKEN, ASSISTANT_, crm-core's BILLING_) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| INF-20 | The engine gets its own pyproject.toml and lock file (it still installs from requirements.txt) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-21 | Billing stops restarting: the short core-api= token leaves BILLING_TOKENS | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-23 | Delete the old build caches and leftovers (Caller Whale CRM/target/, Turf/), with the owner's approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-24 | The provisioning service: its plan is reserved, nothing is built | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| INF-26 | Set the tokens for heartbeats and monitoring, have backups and restore tests report in, and try the monitoring screens against the real Prometheus and Loki | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| INF-12 | Production branches (three are left) and the publish tool, refreshed after every merge to main | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-13 | CI with the required CI summary check on every pull request | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (grafana-proxy) | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-15 | Safety and protection: main's ruleset, one CI workflow that always runs, desktop apps with their own workflows | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-16 | Images built in CI on main, pushed to the GitHub container registry, tagged with the commit | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-17 | Coolify runs every service from its image, pinned by digest, deployed after approval | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| INF-25 | The monitoring screens' numbers: fixed questions to Prometheus and Loki through alert-relay | [Infrastructure](../../2-work/tasks/engineering/in-depth/infrastructure.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
