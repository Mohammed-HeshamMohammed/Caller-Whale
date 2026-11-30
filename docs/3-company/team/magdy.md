# Magdy

**Co-founder · COO.** 17 tasks: 14 not built, 3 built and waiting for work and review.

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
    "Not built" : 14
    "Built, to review" : 3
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

| ID | Task | Area | Status |
| --- | --- | --- | --- |
| BIZ-13 | Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask | [Company and business](../../2-work/tasks/in-depth/business.md) | Not built |
| BIZ-15 | Weekly meeting and status format between Mohammed and Magdy | [Company and business](../../2-work/tasks/in-depth/business.md) | Not built |
| BIZ-16 | Hiring: the profile of a Go developer to help with the backend | [Company and business](../../2-work/tasks/in-depth/business.md) | Not built |
| INF-01 | Learn the setup: production branches, the image swap, each Coolify app | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-03 | The first restore test, then once a month | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-05 | The ClamAV container for scanning files on leads | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-09 | Tune alert lines with real traffic | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-10 | Set the agent, assistant and billing settings in Coolify (AGENT_TOKEN, ASSISTANT_, crm-core's BILLING_) | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Not built |
| INF-12 | Production branches and the publish tool, refreshed after every merge to main | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Built, to review |
| INF-13 | CI with the required CI summary check on every pull request | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Built, to review |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (grafana-proxy) | [Infrastructure](../../2-work/tasks/in-depth/infrastructure.md) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
