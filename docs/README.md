# Caller Whale docs

Everything written about Caller Whale that is not code: what it is, what is planned, who does what, and how the live system
is run. Code-level notes stay next to the code (each app and service has its own README).

> **This repository is public.** Anyone can read what is here. Keep passwords, keys, bank details, salaries and anything a
> customer told us in confidence out of it.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Start here

| If you want to… | Open |
| --- | --- |
| Know what Caller Whale is, in five minutes | [The product at a glance](1-product/what-it-is/at-a-glance/README.md) |
| See how each part works, as a picture | [Flow charts](1-product/flow-charts/README.md) |
| Know what is being built and when | [Plans](2-work/plans/README.md) |
| Pick up a task | [Tasks](2-work/tasks/README.md) |
| See what is built but not reviewed | [To review](2-work/reviews/to-review.md) |
| Know who owns what | [Team](3-company/team/README.md) |
| Release a change, or run the live system | [Operations](3-company/operations/README.md) |
| Print, attach or send a PDF | [PDF library](pdf-library/README.md) |

## The folders

The folders are numbered in the order you would read them. Wherever a topic has two versions, they are called the same:

- **at-a-glance/**: for anyone. Pictures first, few words.
- **in-depth/**: for the team. Every rule, every step, checked against the code.

```
docs/
├── 1-product/                 what Caller Whale is and how it works
│   ├── what-it-is/            the product: who it is for, each part, where each part stands
│   │   ├── at-a-glance/
│   │   └── in-depth/
│   ├── flow-charts/           how each part works, drawn step by step
│   │   ├── at-a-glance/
│   │   └── in-depth/
│   ├── design/                how the apps look and feel
│   └── pricing-and-market/    costs, prices, market, competitors (features/: one file per feature)
├── 2-work/                    the work: from an idea to a built and reviewed part
│   ├── ideas/                 ideas nobody has picked yet
│   ├── research/              what was looked up before deciding
│   ├── plans/                 picked work
│   │   ├── at-a-glance/
│   │   ├── in-depth/
│   │   └── project-management/   the whole as one project: phases, Gantt chart, RACI, risks
│   ├── tasks/                 a task for every part, who has it, its status
│   │   ├── at-a-glance/
│   │   └── in-depth/
│   └── reviews/               reviews and what changed because of them
├── 3-company/                 the people and the rules around the work
│   ├── team/                  who is on the team and what each person owns
│   ├── legal/                 terms, privacy, consent, calling rules
│   └── operations/            running the live system
├── 4-history/                 finished plans and old decisions (old-docs/: the old docs folder, as one package)
└── pdf-library/               the product, plans, tasks and team pages as PDFs
```

| Folder | What you find there | Examples |
| --- | --- | --- |
| [1-product](1-product/README.md) | The product as a whole: what it is, who it is for, how each part works, how it looks, what it costs. Start here if you are new. | What is Caller Whale, a call drawn step by step |
| [2-work](2-work/README.md) | The work, in the order it moves: ideas, research, plans, tasks, reviews. | The messaging plan, the security tasks |
| [3-company](3-company/README.md) | The team, settled legal matters, and running the live system. | Who decides what, the retention schedule, backups |
| [4-history](4-history/README.md) | Finished plans and replaced decisions, kept so the reasons are not lost. | A plan whose work is done |
| [pdf-library](pdf-library/README.md) | The product, flow charts, plans, tasks and team pages as PDFs, and each folder's pages together in one PDF. | The product guide, all the tasks in depth |

## Where does a new document go?

Ask what the document is *for*:

- An idea nobody has picked yet → `2-work/ideas/`.
- Looking something up before a decision → `2-work/research/`.
- Work someone is building now or next → `2-work/plans/`, and its open items → `2-work/tasks/`.
- Explaining how something works, as a picture → `1-product/flow-charts/`.
- What a feature costs and sells for → `1-product/pricing-and-market/features/`.
- A review and what came out of it → `2-work/reviews/`.
- A settled legal answer → `3-company/legal/` (the reading behind it stays in `2-work/research/`).
- Keeping the live system running → `3-company/operations/`.
- Anything finished or replaced → move it to `4-history/`. Don't delete it.
- A PDF → never by hand: `node tools/docs-pdf.mjs` writes `pdf-library/` from the pages.

If something fits two folders, put it in the one that matches what a reader would look for first, and link to it from the other.

## How a piece of work moves

```
ideas/  →  research/  →  plans/  →  tasks/  →  reviews/  →  4-history/
picked     looked up     decided    built one  built work   finished
           before        and        by one     is reviewed
           deciding      planned
```

Built is not done: a built part still needs work and review. When work changes the product, update `1-product/what-it-is/`.
When it changes how something works, update or add its diagram in `1-product/flow-charts/`.

## Writing a doc

- File names are lowercase words joined by hyphens: `calls-and-texts.md`, `backups-and-recovery.md`.
- Markdown (`.md`) for writing. Diagrams as Mermaid inside the Markdown, so they show on GitHub and can be edited as text.
- Start with one or two lines saying what the doc is and what state it is in (idea, planned, built, retired).
- Write dates as `2026-11-28`, never "yesterday" or "last week".
- Link to other docs with relative links, e.g. `[the plan](../plans/in-depth/messaging-sms-voice.md)`.
- A topic with two versions keeps them in `at-a-glance/` and `in-depth/`, with the same names in both where it can.

## The old docs

`4-history/old-docs/` holds the whole docs folder as it was on 2026-11-27, when it left the repository. It is kept unchanged, as
one package: read from it, don't edit it. When something from there is needed again, write a fresh version in the right folder above.

Where things were in the old layout:

| Looking for | In `4-history/old-docs/` |
| --- | --- |
| Product identity and goals | `product/` |
| Plans still in progress (messaging and SMS, AI connectors, provisioning, web rebuild, people and teams) | `plans/` |
| Finished plans (auth, gateway, billing, crm-core, second factor and others), ER diagrams, the first PLAN.md | `history/` |
| Team, roles, how the work flows | `team/` |
| Tasks per area (the old copy; the live lists are in [tasks](2-work/tasks/README.md)) | `team/tasks/` |
| Legal (breach response, key custody, retention, lawyer brief) | `legal/` |
| Legal research (campaign laws by state, learning store) | `legal/research/` |
| Pricing, features, payment methods, positioning | `pricing-and-market/` |
| Running the servers (backups, deploys, Grafana, tokens, logs, security upkeep) | `operations/` |
| Design sheets, website theme, references | `design/` |
| Screenshots | `assets/screenshots/` |
