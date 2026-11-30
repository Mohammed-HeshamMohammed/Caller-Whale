# Tasks

A task for every part of Caller Whale, built or not. The tasks are split by **field** (engineering, product, company), then by
area, and every task has a **phase**: its scope in the [project plan](../plans/project-management/phases.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. **No task is done yet.** A **built**
task is in the code and tested, but it still needs work and review before it counts as done. Each part's state is in
[where each part stands](../../1-product/what-it-is/in-depth/status.md).

<!-- counts: written by tools/docs-tasks.py -->
In all: **256 tasks**. **176** are not built yet (open, taken or in review), and **80** are built but need work and review. None is done.

| Field | Area | Not built | Built, to review | Owners | Buddies |
| --- | --- | --- | --- | --- | --- |
| [Engineering](engineering/README.md) | [CRM backend](engineering/in-depth/crm-backend.md) ([at a glance](engineering/at-a-glance/crm-backend.md)) | 21 | 28 | [Mohammed](../../3-company/team/mohammed.md) | [Rana](../../3-company/team/rana.md) |
| [Engineering](engineering/README.md) | [Calls and texts](engineering/in-depth/calls-and-texts.md) ([at a glance](engineering/at-a-glance/calls-and-texts.md)) | 19 | 13 | [Mohammed](../../3-company/team/mohammed.md), [Rana](../../3-company/team/rana.md), [Ahmed](../../3-company/team/ahmed.md), [Reem](../../3-company/team/reem.md) | [Rana](../../3-company/team/rana.md), [Mohammed](../../3-company/team/mohammed.md) |
| [Engineering](engineering/README.md) | [Web screens](engineering/in-depth/web-frontend.md) ([at a glance](engineering/at-a-glance/web-frontend.md)) | 28 | 9 | [Reem](../../3-company/team/reem.md) |  |
| [Engineering](engineering/README.md) | [Data and imports](engineering/in-depth/data.md) ([at a glance](engineering/at-a-glance/data.md)) | 9 | 4 | [Mohammed](../../3-company/team/mohammed.md), [Reem](../../3-company/team/reem.md) | [Rana](../../3-company/team/rana.md) |
| [Engineering](engineering/README.md) | [AI and connections](engineering/in-depth/ai-and-connections.md) ([at a glance](engineering/at-a-glance/ai-and-connections.md)) | 10 | 6 | [Ahmed](../../3-company/team/ahmed.md), [Mohammed](../../3-company/team/mohammed.md) | [Rana](../../3-company/team/rana.md) |
| [Engineering](engineering/README.md) | [Security](engineering/in-depth/security.md) ([at a glance](engineering/at-a-glance/security.md)) | 12 | 3 | [Joe](../../3-company/team/joe.md), [Ahmed](../../3-company/team/ahmed.md) |  |
| [Engineering](engineering/README.md) | [Infrastructure](engineering/in-depth/infrastructure.md) ([at a glance](engineering/at-a-glance/infrastructure.md)) | 18 | 9 | [Magdy](../../3-company/team/magdy.md), [Mohammed](../../3-company/team/mohammed.md) | [Rana](../../3-company/team/rana.md) |
| [Engineering](engineering/README.md) | [Mobile and desktop](engineering/in-depth/mobile-and-desktop.md) ([at a glance](engineering/at-a-glance/mobile-and-desktop.md)) | 7 | 1 | [Reem](../../3-company/team/reem.md), [Geeha](../../3-company/team/geeha.md), [Mohammed](../../3-company/team/mohammed.md) | [Rana](../../3-company/team/rana.md) |
| [Engineering](engineering/README.md) | [Testing](engineering/in-depth/testing.md) ([at a glance](engineering/at-a-glance/testing.md)) | 7 | 0 | [Reem](../../3-company/team/reem.md) |  |
| [Product](product/README.md) | [Product specs](product/in-depth/product-specs.md) ([at a glance](product/at-a-glance/product-specs.md)) | 6 | 0 | [Rana](../../3-company/team/rana.md), [Ahmed](../../3-company/team/ahmed.md) | [Mohammed](../../3-company/team/mohammed.md) |
| [Product](product/README.md) | [Docs](product/in-depth/docs.md) ([at a glance](product/at-a-glance/docs.md)) | 1 | 7 | [Mohammed](../../3-company/team/mohammed.md) | [Rana](../../3-company/team/rana.md) |
| [Company](company/README.md) | [Company and business](company/in-depth/business.md) ([at a glance](company/at-a-glance/business.md)) | 16 | 0 | [Mohammed](../../3-company/team/mohammed.md), [JooJoo](../../3-company/team/joojoo.md), [Magdy](../../3-company/team/magdy.md), [Rana](../../3-company/team/rana.md) | [Rana](../../3-company/team/rana.md), [Mohammed](../../3-company/team/mohammed.md) |
| [Company](company/README.md) | [Legal and compliance](company/in-depth/legal.md) ([at a glance](company/at-a-glance/legal.md)) | 22 | 0 | [Rana](../../3-company/team/rana.md), [Mohammed](../../3-company/team/mohammed.md) | [Mohammed](../../3-company/team/mohammed.md), [Rana](../../3-company/team/rana.md) |
<!-- /counts -->

## Ways in

| Page | What it shows |
| --- | --- |
| [All the tasks at a glance](overview.md) | Pictures: how many are built and not, by area, by phase and by owner |
| [Tasks by phase](by-phase.md) | Every task under its phase, from start and decisions to after launch |
| [Each person's tasks](../../3-company/team/README.md) | A page per person, with the tasks they own |
| [PDF library](../../pdf-library/tasks/README.md) | Every list as a PDF, each field in one PDF, and all the tasks in one |

Every task was checked against the code. A built task's **Source** names the code that shows it is built; an open task is
one the code does not have yet, and a task that is partly built says only what is left. Tasks that need people, accounts or
the server (business, legal, setup) cannot be seen in the code and stay open until someone marks them.

**Every task has an owner**, from the team's roles (the [roles page](../plans/project-management/roles.md) of the project plan):
the person who answers for that kind of work. Magdy, who leads engineering day to day, hands tasks out; the person who takes one
writes their name in **Taken by**, and the task moves through the statuses below. How the work moves: [how we work](../../3-company/team/how-we-work.md).

## How a task is written

| Column | Meaning |
| --- | --- |
| **ID** | Area letters and a number (`CRM-03`). Never reused, even when a task is dropped |
| **Task** | What is done when it is finished, in one or two sentences |
| **Phase** | Its scope: the phase of the [project plan](../plans/project-management/phases.md#what-each-phase-delivers) it belongs to, 0 to 6 |
| **Needs** | Other task IDs, or a decision, that must come first |
| **Source** | The plan, step or decision it comes from, linked to the plan |
| **Owner** | Who answers for it, from the team's roles |
| **Buddy** | The owner's set partner, from the [roles page](../plans/project-management/roles.md#buddies): Rana on Mohammed's tasks, Mohammed on Rana's |
| **Taken by** | Empty until someone takes it |
| **Status** | `open` → `taken` → `built` (in the code, needs work and review) → `in review` → `done` (or `dropped`, with the reason) |

| Phase | Scope |
| --- | --- |
| 0 | Start and decisions: learning the setup, the open decisions, choosing the lawyer |
| 1 | Finish the server: the steps of the people plan, billing and monitoring, the repository moves |
| 2 | Outside setup and legal: the company, Telnyx and the carriers, prices, the lawyer's texts |
| 3 | Screens and web rebuild: the CRM screens, the website, the desktop app |
| 4 | Testing and pilot: the security review, checks by hand, a first agency |
| 5 | Launch: go / no-go, release sign-off, support |
| 6 | After launch: AI connections 2 to 4, Twilio, the mobile app, provisioning |

A built task stays in its list with status `built`, in the list's **Built, needs work and review** table, until it has been
reviewed and finished; then it becomes `done`. When a list gets long, done tasks can move to a `done.md` beside it.

## Where tasks come from

Most of the engineering tasks are what the [people, teams, chats and clients plan](../plans/in-depth/people-teams-chats-clients/README.md#build-order)
lists as **Left** for each step: the server side of most steps is built, and their screens and outside setup are not. Each
such task's **Source** links to its step and decisions in that plan. The rest come from the other
[open plans](../plans/in-depth/README.md) and from what the company needs before the first customer. When a plan changes,
change its tasks in the same pull request, then run `python tools/docs-tasks.py` and `node tools/docs-pdf.mjs`.
