# All the tasks at a glance

**177 not built, 80 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Every task
    "Not built" : 177
    "Built, to review" : 80
```

## Tasks not built, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Docs", "Business", "Legal"]
    y-axis "Tasks" 0 --> 33
    bar [21, 20, 28, 9, 10, 12, 18, 7, 7, 6, 1, 16, 22]
```

## Tasks built, waiting for work and review, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Built, to review"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Docs", "Business", "Legal"]
    y-axis "Tasks" 0 --> 33
    bar [28, 13, 9, 4, 6, 3, 9, 1, 0, 0, 7, 0, 0]
```

## Tasks not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 46
    bar [23, 38, 32, 41, 18, 6, 19]
```

**0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](by-phase.md).

## Tasks not built, by owner

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 54
    bar [49, 13, 19, 43, 33, 6, 3, 11]
```

## Each person

Who owns each kind of work is on the [roles page](../plans/project-management/roles.md) of the project plan, and each person's tasks are on their [team page](../../3-company/team/README.md).

| Person | Not built | Built, to review |
| --- | --- | --- |
| Mohammed | 49 | 51 |
| Ahmed | 13 | 5 |
| Magdy | 19 | 7 |
| Reem | 43 | 13 |
| Rana | 33 | 1 |
| JooJoo | 6 | 0 |
| Geeha | 3 | 0 |
| Joe | 11 | 3 |

## Each area

| Field | Area | Not built | Built, to review | At a glance | In depth |
| --- | --- | --- | --- | --- | --- |
| [Engineering](engineering/README.md) | CRM backend | 21 | 28 | [at a glance](engineering/at-a-glance/crm-backend.md) | [in depth](engineering/in-depth/crm-backend.md) |
| [Engineering](engineering/README.md) | Calls and texts | 20 | 13 | [at a glance](engineering/at-a-glance/calls-and-texts.md) | [in depth](engineering/in-depth/calls-and-texts.md) |
| [Engineering](engineering/README.md) | Web screens | 28 | 9 | [at a glance](engineering/at-a-glance/web-frontend.md) | [in depth](engineering/in-depth/web-frontend.md) |
| [Engineering](engineering/README.md) | Data and imports | 9 | 4 | [at a glance](engineering/at-a-glance/data.md) | [in depth](engineering/in-depth/data.md) |
| [Engineering](engineering/README.md) | AI and connections | 10 | 6 | [at a glance](engineering/at-a-glance/ai-and-connections.md) | [in depth](engineering/in-depth/ai-and-connections.md) |
| [Engineering](engineering/README.md) | Security | 12 | 3 | [at a glance](engineering/at-a-glance/security.md) | [in depth](engineering/in-depth/security.md) |
| [Engineering](engineering/README.md) | Infrastructure | 18 | 9 | [at a glance](engineering/at-a-glance/infrastructure.md) | [in depth](engineering/in-depth/infrastructure.md) |
| [Engineering](engineering/README.md) | Mobile and desktop | 7 | 1 | [at a glance](engineering/at-a-glance/mobile-and-desktop.md) | [in depth](engineering/in-depth/mobile-and-desktop.md) |
| [Engineering](engineering/README.md) | Testing | 7 | 0 | [at a glance](engineering/at-a-glance/testing.md) | [in depth](engineering/in-depth/testing.md) |
| [Product](product/README.md) | Product specs | 6 | 0 | [at a glance](product/at-a-glance/product-specs.md) | [in depth](product/in-depth/product-specs.md) |
| [Product](product/README.md) | Docs | 1 | 7 | [at a glance](product/at-a-glance/docs.md) | [in depth](product/in-depth/docs.md) |
| [Company](company/README.md) | Company and business | 16 | 0 | [at a glance](company/at-a-glance/business.md) | [in depth](company/in-depth/business.md) |
| [Company](company/README.md) | Legal and compliance | 22 | 0 | [at a glance](company/at-a-glance/legal.md) | [in depth](company/in-depth/legal.md) |

These pages are made from the in-depth lists by `tools/docs-tasks.py`: change a list, run `python tools/docs-tasks.py`, then `node tools/docs-pdf.mjs`.
