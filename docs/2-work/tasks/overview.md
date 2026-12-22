# All the tasks at a glance

**174 not built, 106 built and waiting for work and review, 1 done.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 72 of 281 by AI, 0 by a person.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488', 'pie3': '#16A34A'}}}%%
pie showData
    title Every task
    "Not built" : 174
    "Built, to review" : 106
    "Done" : 1
```

## Tasks not built, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Research", "Specs", "Docs", "Business", "Legal"]
    y-axis "Tasks" 0 --> 33
    bar [2, 27, 28, 8, 12, 13, 18, 7, 8, 2, 6, 3, 16, 24]
```

## Tasks built, waiting for work and review, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Built, to review"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Research", "Specs", "Docs", "Business", "Legal"]
    y-axis "Tasks" 0 --> 33
    bar [46, 18, 10, 5, 7, 3, 9, 1, 0, 0, 0, 7, 0, 0]
```

## Tasks not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 52
    bar [27, 26, 35, 47, 18, 6, 15]
```

**0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](by-phase.md).

## Tasks not built, by owner

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Nadra", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 74
    bar [69, 20, 19, 42, 3, 6, 3, 12]
```

## Each person

Who owns each kind of work is on the [roles page](../plans/project-management/roles.md) of the project plan, and each person's tasks are on their [team page](../../3-company/team/README.md).

| Person | Not built | Built, to review | Done | AI reviewed | Human reviewed |
| --- | --- | --- | --- | --- | --- |
| Mohammed | 69 | 76 | 1 | 64 | 0 |
| Ahmed | 20 | 6 | 0 | 5 | 0 |
| Magdy | 19 | 7 | 0 | 0 | 0 |
| Reem | 42 | 14 | 0 | 3 | 0 |
| Nadra | 3 | 0 | 0 | 0 | 0 |
| JooJoo | 6 | 0 | 0 | 0 | 0 |
| Geeha | 3 | 0 | 0 | 0 | 0 |
| Joe | 12 | 3 | 0 | 0 | 0 |

## Each area

**Not built**, **Built, to review** and **Done** add up to every task of the area. **AI reviewed** counts tasks whose code an AI has gone through for bugs, fixed what it found with tests and recorded in the task; a task still open whose built part was reviewed counts too, so it can be more than the built ones. **Human reviewed** counts tasks a person has reviewed. A built task is done only after a person's review.

| Field | Area | Not built | Built, to review | Done | AI reviewed | Human reviewed | At a glance | In depth |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [Engineering](engineering/README.md) | CRM backend | 2 | 46 | 1 | 47 | 0 | [at a glance](engineering/at-a-glance/crm-backend.md) | [in depth](engineering/in-depth/crm-backend.md) |
| [Engineering](engineering/README.md) | Calls and texts | 27 | 18 | 0 | 15 | 0 | [at a glance](engineering/at-a-glance/calls-and-texts.md) | [in depth](engineering/in-depth/calls-and-texts.md) |
| [Engineering](engineering/README.md) | Web screens | 28 | 10 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/web-frontend.md) | [in depth](engineering/in-depth/web-frontend.md) |
| [Engineering](engineering/README.md) | Data and imports | 8 | 5 | 0 | 4 | 0 | [at a glance](engineering/at-a-glance/data.md) | [in depth](engineering/in-depth/data.md) |
| [Engineering](engineering/README.md) | AI and connections | 12 | 7 | 0 | 6 | 0 | [at a glance](engineering/at-a-glance/ai-and-connections.md) | [in depth](engineering/in-depth/ai-and-connections.md) |
| [Engineering](engineering/README.md) | Security | 13 | 3 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/security.md) | [in depth](engineering/in-depth/security.md) |
| [Engineering](engineering/README.md) | Infrastructure | 18 | 9 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/infrastructure.md) | [in depth](engineering/in-depth/infrastructure.md) |
| [Engineering](engineering/README.md) | Mobile and desktop | 7 | 1 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/mobile-and-desktop.md) | [in depth](engineering/in-depth/mobile-and-desktop.md) |
| [Engineering](engineering/README.md) | Testing | 8 | 0 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/testing.md) | [in depth](engineering/in-depth/testing.md) |
| [Engineering](engineering/README.md) | Tech research | 2 | 0 | 0 | 0 | 0 | [at a glance](engineering/at-a-glance/tech-research.md) | [in depth](engineering/in-depth/tech-research.md) |
| [Product](product/README.md) | Product specs | 6 | 0 | 0 | 0 | 0 | [at a glance](product/at-a-glance/product-specs.md) | [in depth](product/in-depth/product-specs.md) |
| [Product](product/README.md) | Docs | 3 | 7 | 0 | 0 | 0 | [at a glance](product/at-a-glance/docs.md) | [in depth](product/in-depth/docs.md) |
| [Company](company/README.md) | Company and business | 16 | 0 | 0 | 0 | 0 | [at a glance](company/at-a-glance/business.md) | [in depth](company/in-depth/business.md) |
| [Company](company/README.md) | Legal and compliance | 24 | 0 | 0 | 0 | 0 | [at a glance](company/at-a-glance/legal.md) | [in depth](company/in-depth/legal.md) |
| **In all** | | **174** | **106** | **1** | **72** | **0** | | |

These pages are made from the in-depth lists by `tools/docs-tasks.py`: change a list, run `python tools/docs-tasks.py`, then `node tools/docs-pdf.mjs`.
