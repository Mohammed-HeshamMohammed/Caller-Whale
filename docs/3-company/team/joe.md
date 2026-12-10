# Joe

**Security.** 15 tasks: 12 not built, 3 built and waiting for work and review; 0 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What Joe owns

```mermaid
mindmap
  root((Joe))
    Owns
      Security: reviews, hardening and the security task list
    Answers for
      Security review
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Joe's tasks
    "Not built" : 12
    "Built, to review" : 3
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Security review |
| **Does** | Security review; Dialer security review |
| **Is asked first** | Go / no-go |

## The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-04 | The monthly update review (Dependabot), written down each month | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-07 | The breach procedure walked through once as a drill | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-08 | The glib fix with the desktop upgrade | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-15 | Review what is new and powerful: invitation links, second approvals, disabling accounts, stops and legal holds, calling rules, the monitoring questions | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-16 | Decide on the server addresses and security test notes in the public old docs: take them out, or leave them | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
