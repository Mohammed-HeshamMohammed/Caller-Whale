# Infrastructure

Coolify and the VPS, CI and images, production branches, monitoring, backups, databases. How-tos: [operations](../../../4-history/old-docs/operations).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| INF-01 | Learn the setup: [production branches](../../../4-history/old-docs/operations/production-branches.md), the [image swap](../../../4-history/old-docs/history/plans/coolify-image-swap.md), each Coolify app | — | Team plan | Magdy | | open |
| INF-02 | Set up the daily off-server backups of every database in Coolify, kept 30 days | — | Step 41, [backups](../../../4-history/old-docs/operations/backups-and-recovery.md) | Magdy | | open |
| INF-03 | The first restore test, then once a month | INF-02 | Step 41 | Magdy | | open |
| INF-04 | Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana | — | Step 42 | Magdy | | open |
| INF-05 | The ClamAV container for scanning files on leads | — | Step 38 | Magdy | | open |
| INF-06 | Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic | BIZ-02 | Step 29 | Magdy | | open |
| INF-07 | Google Cloud app for calendars, and Google's verification of it | BIZ-02 | Step 28 | Magdy | | open |
| INF-08 | Delete the two old stopped Coolify apps (Landing Web, Dashboard) once the new ones are proven | — | [Image swap](../../../4-history/old-docs/history/plans/coolify-image-swap.md) | Magdy | | open |
| INF-09 | Tune alert lines with real traffic | TEL-05 | Steps 39, 42 | Magdy | | open |
| INF-10 | Set the agent, assistant and billing settings in Coolify (`AGENT_TOKEN`, `ASSISTANT_*`, crm-core's `BILLING_*`) | — | Step 26 | Magdy | | open |
| INF-11 | A runbook for the on-call person: what each alert means and the first thing to do | INF-04 | Step 42 | Magdy | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| INF-12 | Production branches and the publish tool, refreshed after every merge to main | — | `tools/publish-production.mjs` | Magdy | | built |
| INF-13 | CI with the required CI summary check on every pull request | — | `.github/workflows/ci.yml` | Magdy | | built |
| INF-14 | Monitoring in Grafana, behind its own sign-in check (`grafana-proxy`) | — | `services/grafana-proxy`, `deploy/monitoring` | Magdy | | built |
