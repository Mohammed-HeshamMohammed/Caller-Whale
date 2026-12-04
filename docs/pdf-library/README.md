# PDF library

The product, flow charts, plans, tasks and team pages as PDFs, to print, attach or send to someone who will not open GitHub. The folders here match the docs
folders, so a page in `docs/2-work/tasks/engineering/in-depth/` has its PDF in `pdf-library/tasks/engineering/in-depth/`.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Each folder in one PDF

| PDF | What is in it | Every PDF in the folder |
| --- | --- | --- |
| [product-guide.pdf](product/product-guide.pdf) | The whole product guide: every product page and every in-depth flow chart. | [product](product/README.md) |
| [one-page-overview.pdf](product/at-a-glance/one-page-overview.pdf) | Caller Whale on one page. | [product at a glance](product/at-a-glance/README.md) |
| [product-at-a-glance.pdf](product/at-a-glance/product-at-a-glance.pdf) | The product, pictures first, few words. | [product at a glance](product/at-a-glance/README.md) |
| [product-in-depth.pdf](product/in-depth/product-in-depth.pdf) | Every part of the product, with every rule and its state. | [product in depth](product/in-depth/README.md) |
| [flow-charts-at-a-glance.pdf](flow-charts/at-a-glance/flow-charts-at-a-glance.pdf) | Every flow in plain words, one picture each. | [flow charts at a glance](flow-charts/at-a-glance/README.md) |
| [flow-charts-in-depth.pdf](flow-charts/in-depth/flow-charts-in-depth.pdf) | Every flow with every rule and which part of the system does each step. | [flow charts in depth](flow-charts/in-depth/README.md) |
| [plans-at-a-glance.pdf](plans/at-a-glance/plans-at-a-glance.pdf) | Each plan in pictures. | [plans at a glance](plans/at-a-glance/README.md) |
| [plans-in-depth.pdf](plans/in-depth/plans-in-depth.pdf) | Every plan in full. | [plans in depth](plans/in-depth/README.md) |
| [project-plan.pdf](plans/project-management/project-plan.pdf) | The whole as one project: phases, Gantt chart, RACI, risks. | [project management](plans/project-management/README.md) |
| [tasks-at-a-glance.pdf](tasks/tasks-at-a-glance.pdf) | Every area's tasks in pictures, all three fields. | [tasks](tasks/README.md) |
| [tasks-in-depth.pdf](tasks/tasks-in-depth.pdf) | Every task, its phase, who has it and its status, all three fields. | [tasks](tasks/README.md) |
| [by-phase.pdf](tasks/by-phase.pdf) | Every task under its phase of the project plan. | [tasks](tasks/README.md) |
| engineering, product, company | Each field's tasks in one PDF, at a glance and in depth. | [tasks](tasks/README.md) |
| [team.pdf](team/team.pdf) | Who is on the team, a page per person, and how we work. | [team](team/README.md) |
| [tech-research-topics.pdf](research/tech-research-topics.pdf) | What to research about the technology and the market: 20 topics in 6 groups. | [research](../2-work/research/README.md) |

## How they are made

Never edit a PDF by hand: change the page, then run `node tools/docs-pdf.mjs` from the repository root. How the PDFs are
laid out, linked and coloured is in [product/README.md](product/README.md).
