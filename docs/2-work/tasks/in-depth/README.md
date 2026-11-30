# Tasks in depth

A task for every part of Caller Whale, built or not, grouped by area. Each list is also a PDF ([PDF library](../../../pdf-library/tasks/in-depth/README.md)), and all of
them are in one [page](all-in-one.md) and one [PDF](../../../pdf-library/tasks/in-depth/tasks-in-depth.pdf). The same in pictures: [at a glance](../at-a-glance/README.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. **No task is done yet.** A **built**
task is in the code and tested, but it still needs work and review before it counts as done. Each part's state is in
[where each part stands](../../../1-product/what-it-is/in-depth/status.md).

Every task was checked against the code. A built task's **Source** names the code that shows it is built; an open task is
one the code does not have yet, and a task that is partly built says only what is left. Tasks that need people, accounts or
the server (business, legal, setup) cannot be seen in the code and stay open until someone marks them.

**Every task has an owner**, from the team's roles (the [roles page](../../plans/project-management/roles.md) of the project plan):
the person who answers for that kind of work. Magdy, who leads engineering day to day, hands tasks out; the person who takes one
writes their name in **Taken by**, and the task moves through the statuses below.

In all: **222 left**. **165** are not built yet (open, taken or in review), and **57** are built but need work and review. None is done.

| Area | List | Not built | Built, to review | Owners |
| --- | --- | --- | --- | --- |
| Company and business | [business.md](business.md) | 16 | 0 | Mohammed (company, EIN, bank), JooJoo (sales, demos, support), Rana (US company research), Magdy (team) |
| Legal and compliance | [legal.md](legal.md) | 22 | 0 | Rana, with the lawyer |
| CRM backend (Go) | [crm-backend.md](crm-backend.md) | 19 | 20 | Mohammed; Reem second reviewer as she learns Go |
| Calls and texts | [calls-and-texts.md](calls-and-texts.md) | 18 | 9 | Mohammed (code); Rana (carriers, Telnyx, 10DLC, numbers, SIP); Ahmed (dialer security review, AI on calls) |
| Web screens | [web-frontend.md](web-frontend.md) | 29 | 5 | Reem |
| Data and imports | [data.md](data.md) | 9 | 4 | Reem (data quality), Mohammed (Go) |
| Infrastructure | [infrastructure.md](infrastructure.md) | 11 | 3 | Magdy (servers) |
| Security | [security.md](security.md) | 11 | 3 | Joe; Ahmed for the dialer review |
| Testing | [testing.md](testing.md) | 6 | 0 | Reem (pre-merge checks, browser tests) |
| AI and connections | [ai-and-connections.md](ai-and-connections.md) | 10 | 5 | Ahmed (AI, agentic work, prompts); Mohammed (Go) |
| Product specs and the API contract | [product-specs.md](product-specs.md) | 6 | 0 | Rana; Ahmed for the AI prompts |
| Mobile (started) and desktop (parked) | [mobile-and-desktop.md](mobile-and-desktop.md) | 7 | 1 | Geeha (mobile), Reem (desktop screens) |
| Docs | [docs.md](docs.md) | 1 | 7 | Mohammed |

## How a task is written

| Column | Meaning |
| --- | --- |
| **ID** | Area letters and a number (`CRM-03`). Never reused, even when a task is dropped |
| **Task** | What is done when it is finished, in one or two sentences |
| **Needs** | Other task IDs, or a decision, that must come first |
| **Source** | The plan, step or decision it comes from |
| **Owner** | Who answers for it, from the team's roles |
| **Taken by** | Empty until someone takes it |
| **Status** | `open` → `taken` → `built` (in the code, needs work and review) → `in review` → `done` (or `dropped`, with the reason) |

A built task stays in its list with status `built`, in the list's **Built, needs work and review** table, until it has been
reviewed and finished; then it becomes `done`. When a list gets long, done tasks can move to a `done.md` beside it.

## Where tasks come from

Most of the engineering tasks are what the [people, teams, chats and clients plan](../../plans/in-depth/people-teams-chats-clients/README.md)
lists as **Left** for each step: the server side of most steps is built, and their screens and outside setup are not. The rest
come from the other [open plans](../../plans/in-depth/README.md) and from what the company needs before the first customer.
