# Operations

Running the live system: servers, deploys, backups, monitoring, secrets and what to do when something breaks.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## How a change reaches the servers

Read from `.github/workflows/images.yml` and `tools/`.

```mermaid
flowchart TB
    M["Merged to main"] --> CI{{"CI passes<br/>on main?"}}
    CI -->|"No"| FX["Fix it in a<br/>new pull request"] --> M
    CI -->|"Yes"| B["Images workflow builds the images<br/>whose files changed, tagged with<br/>their content and the commit"]
    B --> R["Pushed to the GitHub<br/>container registry"]
    R --> A{{"The production environment<br/>is approved?"}}
    A -->|"Rejected"| X["❌ The server keeps<br/>the image it has"]
    A -->|"Approved"| D["A deployment is recorded<br/>with each image's digest"]
    D --> P["The puller on the server<br/>(every two minutes) reads it"]
    P --> C(("Coolify runs the new<br/>image, by digest"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    class C good
    class X stop
    class CI,A ask
```

1. Merge to `main` ([how we work](../team/how-we-work.md)). Wait for CI on the merge commit.
2. The **Images** workflow builds and pushes what changed. A change to docs only builds nothing.
3. Approve the **production** deployment in GitHub (Actions, the Images run). A required reviewer is set, so nothing reaches the server
   before that, and runs wait in line until it is done.
4. The server's puller (`tools/coolify-pull.mjs`, a timer) applies it to Coolify. One failing app does not block the others.
5. Refresh the three production branches that are left: `node tools/publish-production.mjs --push`.

**Going back:** the registry keeps about the last five builds of each image. A written and tried rollback is not here yet; it is a line of
[launch readiness](../../2-work/plans/project-management/launch-readiness.md).

The desktop app is released by its own workflow (`desktop.yml`), not by Coolify.

## Where things are

| Looking for | Where |
| --- | --- |
| Every container, its port and its job | [Service registry](../../../contracts/services.md) |
| How the parts connect | [System map](../../1-product/flow-charts/in-depth/system-map.md) |
| Every setting of every part | `env/<name>.production.example` (names only, never values) |
| What only the owner can switch on | [Owner settings](../../2-work/owner-settings.md) |
| Monitoring and alerts | [deploy/monitoring](../../../deploy/monitoring/README.md), [the staff dashboard](../../1-product/what-it-is/in-depth/staff-dashboard.md) |
| What is open | [Infrastructure tasks](../../2-work/tasks/engineering/in-depth/infrastructure.md) |

## Runbooks

These are the older ones, as they were on 2026-11-27. Some of their paths and steps are out of date: **check each step
against the code before following it.** The on-call runbook (what each alert means and the first thing to do) is task INF-11, not
written yet.

| When | Older runbook |
| --- | --- |
| Backing up, or restoring a database or one agency | [Backups and recovery](../../4-history/old-docs/operations/backups-and-recovery.md), `tools/restore-test.mjs` |
| Changing a token between services | [Rotating service tokens](../../4-history/old-docs/operations/rotating-service-tokens.md), `tools/make-token.mjs` |
| A weakness in a library, the monthly update review | [Security upkeep](../../4-history/old-docs/operations/security-upkeep.md) |
| Reading the logs | [Runtime logs](../../4-history/old-docs/operations/runtime-logs.md) |
| The robot check at sign-in | [Bot protection](../../4-history/old-docs/operations/bot-protection.md) |
| Who may open Grafana | [Grafana access](../../4-history/old-docs/operations/grafana-access.md) |
| Setting an app up in Coolify | [CRM core](../../4-history/old-docs/operations/coolify-setup-crm-core.md), [dialer](../../4-history/old-docs/operations/coolify-setup-dialer.md), [messaging](../../4-history/old-docs/operations/coolify-setup-messaging.md) |
| Sending Caller Whale's own email | [Mail server](../../4-history/old-docs/operations/mail-server.md) |
| The production branches | [Production branches](../../4-history/old-docs/operations/production-branches.md) |
