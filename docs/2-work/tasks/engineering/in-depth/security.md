# Security

Review of `gateway`, `auth`, `authz`, `grafana-proxy`; Cloudflare and firewall; secrets. Routine: [security upkeep](../../../../4-history/old-docs/operations/security-upkeep.md),
[rotating service tokens](../../../../4-history/old-docs/operations/rotating-service-tokens.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| SEC-01 | Read the security setup: the gateway's shield, sign-in and second step, authz grants, Cloudflare rules | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Joe |  | open | — | — |
| SEC-02 | Dismiss the withdrawn advisory on GitHub, with the reason | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open | — | — |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | [Steps 21, 22](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Ahmed |  | open | — | — |
| SEC-04 | The monthly update review (Dependabot), written down each month | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open | — | — |
| SEC-05 | The yearly secret change, tried once now on one service to prove the procedure | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Rotating service tokens](../../../../4-history/old-docs/operations/rotating-service-tokens.md) | Joe |  | open | — | — |
| SEC-06 | Choose and book the outside security test before opening, with what it must cover | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open | — | — |
| SEC-07 | The breach procedure walked through once as a drill | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-15 | [Step 34](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open | — | — |
| SEC-08 | The glib fix with the desktop upgrade | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked | [Step 43](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Joe |  | open | — | — |
| SEC-10 | Limits against scraping: rate limits per account and per address at the gateway, alerts on bulk reads, Cloudflare bot rules | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | SEC-01 | Anti-cloning | Joe |  | open | — | — |
| SEC-11 | The desktop app: code-signed installers, a licence check against the account at start, and Rust built stripped of symbols (updates are already signed) | [3](../../../plans/project-management/phases.md#what-each-phase-delivers) | Desktop un-parked, LAW-19 | Anti-cloning | Joe |  | open | — | — |
| SEC-12 | Who can read the repository: least access per person, two-factor sign-in on GitHub required, access removed the day someone leaves | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | Anti-cloning | Joe |  | open | — | — |
| SEC-15 | Review what is new and powerful: invitation links, second approvals, disabling accounts, stops and legal holds, calling rules, the monitoring questions | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [To review](../../../reviews/to-review.md) | Joe |  | open | — | — |
| SEC-16 | Decide on the server addresses and security test notes in the public old docs: take them out, or leave them | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `docs/4-history/old-docs` | Joe |  | open | — | — |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| SEC-13 | The gateway's shield: robot check on sign-up and sign-in, rate limits, pausing addresses that probe | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/gateway/shield.go`, `human.go` | Joe |  | built | — | — |
| SEC-14 | Each agency sees only its own data, enforced by the database on every request | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/crm-core/migrations` (row security by cw_org()) | Joe |  | built | — | — |
| SEC-09 | The web apps ship no source maps in production, and their code is minified | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `apps/crm/vite.config.mjs`, `apps/website/vite.config.ts`: Vite's production defaults, no source maps, minified | Joe |  | built | — | — |
