# Tasks in detail

A task for every part of Caller Whale, done or not, grouped by area. Each list is also a PDF ([pdf/](pdf/README.md)), and all of
them are in one [page](all-in-one.md) and one [PDF](pdf/caller-whale-tasks-in-detail.pdf). The same in pictures: [simple/](../simple/README.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched. A **done** task is one piece of work that is built
and tested; the part it belongs to can still be in progress. Each part's state is in
[where each part stands](../../product/detailed/status.md).

**Nothing here is assigned yet.** Magdy assigns tasks from these lists, small ones first during each person's 2 to 4 week trial; the person who
takes one writes their name in **Taken by**, and the task moves through the statuses below.

In all: **171 left** (open, taken or in review) and **50 done**.

| Area | List | Left | Done | Usually for |
| --- | --- | --- | --- | --- |
| Company and business | [business.md](business.md) | 16 | 0 | Malaa, JooJoo, Geeha, Magdy |
| Legal and compliance | [legal.md](legal.md) | 22 | 0 | Rana, with the lawyer |
| CRM backend (Go) | [crm-backend.md](crm-backend.md) | 21 | 18 | Mohammed, Reem as she learns Go |
| Calls and texts | [calls-and-texts.md](calls-and-texts.md) | 18 | 9 | Malaa (leads the mobile network), Islam (carriers, SIP setup), Mohammed (code) |
| Web screens | [web-frontend.md](web-frontend.md) | 30 | 4 | Reem |
| Data and imports | [data.md](data.md) | 10 | 3 | Omar (data), Mohammed and Reem (code for now) |
| Infrastructure | [infrastructure.md](infrastructure.md) | 11 | 3 | Eslam |
| Security | [security.md](security.md) | 12 | 2 | Joe (anti-cloning with Rana) |
| Testing | [testing.md](testing.md) | 6 | 0 | Hussein |
| AI and connections | [ai-and-connections.md](ai-and-connections.md) | 11 | 4 | Rana (prompts, tools, tests), Mohammed (Go) |
| Product specs and the API contract | [product-specs.md](product-specs.md) | 6 | 0 | Rana |
| Mobile (started) and desktop (parked) | [mobile-and-desktop.md](mobile-and-desktop.md) | 7 | 1 | Geeha (mobile) |
| Docs | [docs.md](docs.md) | 1 | 6 | Mohammed |

## How a task is written

| Column | Meaning |
| --- | --- |
| **ID** | Area letters and a number (`CRM-03`). Never reused, even when a task is dropped |
| **Task** | What is done when it is finished, in one or two sentences |
| **Needs** | Other task IDs, or a decision, that must come first |
| **Source** | The plan, step or decision it comes from |
| **Taken by** | Empty until someone takes it |
| **Status** | `open` → `taken` → `in review` → `done` (or `dropped`, with the reason) |

A finished task stays in its list with status `done`, in the list's **Done** table, so the record of what is built is kept. When a list gets long,
done tasks can move to a `done.md` beside it.

## Where tasks come from

Most of the engineering tasks are what the [people, teams, chats and clients plan](../../history/old-docs/plans/people-teams-chats-clients/README.md)
lists as **Left** for each step: the server side of most steps is built, and their screens and outside setup are not. The rest
come from the other [open plans](../../history/old-docs/plans/README.md) and from what the company needs before the first customer.
