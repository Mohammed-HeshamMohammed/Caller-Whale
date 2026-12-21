# Tasks

A task for every part of Caller Whale, built or not. The tasks are split by **field** (engineering, product, company), then by
area, and every task has a **phase**: its scope in the [project plan](../plans/project-management/phases.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. **No task is done yet.** A **built**
task is in the code and tested, but it still needs work and review before it counts as done. Each part's state is in
[where each part stands](../../1-product/what-it-is/in-depth/status.md).

<!-- counts: written by tools/docs-tasks.py -->
In all: **281 tasks**. **177** are not built yet (open, taken or in review), and **103** are built but need work and review; **1** is done. **72** have had an AI review and **0** a person's review.

**Not built**, **Built, to review** and **Done** add up to every task of the area. **AI reviewed** counts tasks whose code an AI has gone through for bugs, fixed what it found with tests and recorded in the task; a task still open whose built part was reviewed counts too, so it can be more than the built ones. **Human reviewed** counts tasks a person has reviewed. A built task is done only after a person's review.

| Field | Area | Not built | Built, to review | Done | AI reviewed | Human reviewed | Owners |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [Engineering](engineering/README.md) | [CRM backend](engineering/in-depth/crm-backend.md) ([at a glance](engineering/at-a-glance/crm-backend.md)) | 2 | 46 | 1 | 47 | 0 | [Mohammed](../../3-company/team/mohammed.md) |
| [Engineering](engineering/README.md) | [Calls and texts](engineering/in-depth/calls-and-texts.md) ([at a glance](engineering/at-a-glance/calls-and-texts.md)) | 29 | 16 | 0 | 15 | 0 | [Mohammed](../../3-company/team/mohammed.md), [Reem](../../3-company/team/reem.md), [Ahmed](../../3-company/team/ahmed.md) |
| [Engineering](engineering/README.md) | [Web screens](engineering/in-depth/web-frontend.md) ([at a glance](engineering/at-a-glance/web-frontend.md)) | 28 | 10 | 0 | 0 | 0 | [Reem](../../3-company/team/reem.md), [Nadra](../../3-company/team/nadra.md) |
| [Engineering](engineering/README.md) | [Data and imports](engineering/in-depth/data.md) ([at a glance](engineering/at-a-glance/data.md)) | 9 | 4 | 0 | 4 | 0 | [Mohammed](../../3-company/team/mohammed.md), [Reem](../../3-company/team/reem.md), [Nadra](../../3-company/team/nadra.md) |
| [Engineering](engineering/README.md) | [AI and connections](engineering/in-depth/ai-and-connections.md) ([at a glance](engineering/at-a-glance/ai-and-connections.md)) | 12 | 7 | 0 | 6 | 0 | [Ahmed](../../3-company/team/ahmed.md), [Mohammed](../../3-company/team/mohammed.md) |
| [Engineering](engineering/README.md) | [Security](engineering/in-depth/security.md) ([at a glance](engineering/at-a-glance/security.md)) | 13 | 3 | 0 | 0 | 0 | [Joe](../../3-company/team/joe.md), [Ahmed](../../3-company/team/ahmed.md) |
| [Engineering](engineering/README.md) | [Infrastructure](engineering/in-depth/infrastructure.md) ([at a glance](engineering/at-a-glance/infrastructure.md)) | 18 | 9 | 0 | 0 | 0 | [Magdy](../../3-company/team/magdy.md), [Mohammed](../../3-company/team/mohammed.md) |
| [Engineering](engineering/README.md) | [Mobile and desktop](engineering/in-depth/mobile-and-desktop.md) ([at a glance](engineering/at-a-glance/mobile-and-desktop.md)) | 7 | 1 | 0 | 0 | 0 | [Reem](../../3-company/team/reem.md), [Geeha](../../3-company/team/geeha.md), [Mohammed](../../3-company/team/mohammed.md) |
| [Engineering](engineering/README.md) | [Testing](engineering/in-depth/testing.md) ([at a glance](engineering/at-a-glance/testing.md)) | 8 | 0 | 0 | 0 | 0 | [Reem](../../3-company/team/reem.md), [Nadra](../../3-company/team/nadra.md) |
| [Engineering](engineering/README.md) | [Tech research](engineering/in-depth/tech-research.md) ([at a glance](engineering/at-a-glance/tech-research.md)) | 2 | 0 | 0 | 0 | 0 | [Mohammed](../../3-company/team/mohammed.md) |
| [Product](product/README.md) | [Product specs](product/in-depth/product-specs.md) ([at a glance](product/at-a-glance/product-specs.md)) | 6 | 0 | 0 | 0 | 0 | [Ahmed](../../3-company/team/ahmed.md) |
| [Product](product/README.md) | [Docs](product/in-depth/docs.md) ([at a glance](product/at-a-glance/docs.md)) | 3 | 7 | 0 | 0 | 0 | [Mohammed](../../3-company/team/mohammed.md) |
| [Company](company/README.md) | [Company and business](company/in-depth/business.md) ([at a glance](company/at-a-glance/business.md)) | 16 | 0 | 0 | 0 | 0 | [Mohammed](../../3-company/team/mohammed.md), [JooJoo](../../3-company/team/joojoo.md), [Magdy](../../3-company/team/magdy.md) |
| [Company](company/README.md) | [Legal and compliance](company/in-depth/legal.md) ([at a glance](company/at-a-glance/legal.md)) | 24 | 0 | 0 | 0 | 0 | [Mohammed](../../3-company/team/mohammed.md) |
| **In all** | | **177** | **103** | **1** | **72** | **0** | |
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

## On GitHub

Every task also has an [issue on GitHub](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/issues?q=is%3Aissue+label%3Atask), labelled `task`,
so the work can be followed on a board. **The task lists here stay the source of truth**: change a task in its list, merge it, then run
`python tools/github-tasks.py --apply` on the merged main. It makes the issues of new tasks, brings every issue's title, text, labels and
milestone in step with its row, and closes the issue of a done or dropped task (taking its status label off). Without `--apply` it only
shows what it would change. An issue's title starts with the task's ID (`CRM-03: ...`); its text is the task, its phase, owner, status
and reviews, with a link back to its row.

| On GitHub | What it holds |
| --- | --- |
| [Milestones](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/milestones) | One per phase of the [project plan](../plans/project-management/phases.md), `Phase 0: Start and decisions` to `Phase 6: After launch`: each issue is in its task's phase |
| [Labels](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/labels) | `task` on every task's issue; `area: ...` (the task's list); `owner: ...` (its owner); `status: not built`, `status: being worked on`, `status: in review` or `status: built` while it is open; `AI reviewed` or `human reviewed` once it has had that review. Other labels a person adds are kept |
| [Projects](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/projects) | The board of every task. Made in the browser (GitHub lets a project be made only there or through its GraphQL API): **New project**, then in its **Workflows** turn on **Auto-add to project** with the filter `is:issue label:task`, so every task's issue, now and later, is on it, and nothing else. Issues already there are added once with **Add item** and the same filter |

The board's views, each made with **New view** on the project. A label cannot be a column or a group on its own (GitHub groups by all of an
issue's labels at once), so the views by status, area and owner are filters:

| View | Layout | Set up |
| --- | --- | --- |
| By phase | Table | Group by **Milestone** |
| Not built | Table | Filter `label:"status: not built"`, group by **Milestone** |
| Being worked on, in review | Table | Filter `label:"status: being worked on","status: in review"` |
| Built, to review | Table | Filter `label:"status: built"`, group by **Milestone** |
| One per area or owner, as needed | Table | Filter `label:"area: CRM backend"` or `label:"owner: Reem"` |

A roadmap needs dates: the phases have none yet. Once a phase has a date, set it as its milestone's **due date**, and a **Roadmap** view
can then show the milestones.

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
| **Taken by** | Empty until someone takes it |
| **Status** | `open` → `taken` → `built` (in the code, needs work and review) → `in review` → `done` (or `dropped`, with the reason) |
| **AI review** | The pull requests where an AI (Claude) went through the task's code for bugs, fixed them with tests and recorded what it found and left in the task. `—` until then |
| **Human review** | The pull request or note of a person's review of the task. `—` until then. A task is `done` only after this one |

| Phase | Scope |
| --- | --- |
| 0 | Start and decisions: learning the setup, the open decisions, choosing the lawyer |
| 1 | Finish the server: the steps of the people plan, billing and monitoring, the repository moves |
| 2 | Outside setup and legal: the company, Telnyx and the carriers, prices, the lawyer's texts |
| 3 | Screens and web rebuild: the CRM screens, the website, the desktop app |
| 4 | Testing and pilot: the security review, checks by hand, a first agency |
| 5 | Launch: go / no-go, release sign-off, support |
| 6 | After launch: AI connections 2 to 4, Twilio, the mobile app, provisioning |

The two review columns show how far a task has been checked: an AI review finds and fixes bugs and records what it left for a decision, and a person's review then approves it. The counts of both are on [all the tasks at a glance](overview.md), each field's page and each person's page.

A built task stays in its list with status `built`, in the list's **Built, needs work and review** table, until it has been
reviewed and finished; then it becomes `done`. When a list gets long, done tasks can move to a `done.md` beside it.

## Where tasks come from

Most of the engineering tasks are what the [people, teams, chats and clients plan](../plans/in-depth/people-teams-chats-clients/README.md#build-order)
lists as **Left** for each step: the server side of most steps is built, and their screens and outside setup are not. Each
such task's **Source** links to its step and decisions in that plan. The rest come from the other
[open plans](../plans/in-depth/README.md) and from what the company needs before the first customer. When a plan changes,
change its tasks in the same pull request, then run `python tools/docs-tasks.py` and `node tools/docs-pdf.mjs`.
