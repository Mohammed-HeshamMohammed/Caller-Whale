# All the tasks, simply

**165 not built, 57 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Every task
    "Not built" : 165
    "Built, to review" : 57
```

## Tasks not built, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [19, 18, 29, 9, 10, 11, 11, 7, 6, 6, 22, 16, 1]
```

## Tasks built, waiting for work and review, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Built, to review"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [20, 9, 5, 4, 5, 3, 3, 1, 0, 0, 0, 0, 7]
```

## Tasks not built, by owner

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 49
    bar [42, 13, 14, 44, 33, 6, 3, 10]
```

## Each person

Who owns each kind of work is on the [roles page](../../plans/project-management/roles.md) of the project plan.

| Person | Not built | Built, to review |
| --- | --- | --- |
| Mohammed | 42 | 38 |
| Ahmed | 13 | 4 |
| Magdy | 14 | 3 |
| Reem | 44 | 8 |
| Rana | 33 | 1 |
| JooJoo | 6 | 0 |
| Geeha | 3 | 0 |
| Joe | 10 | 3 |

## Each area

| Area | Not built | Built, to review | Simply | In detail |
| --- | --- | --- | --- | --- |
| CRM backend | 19 | 20 | [simply](crm-backend.md) | [in detail](../detailed/crm-backend.md) |
| Calls and texts | 18 | 9 | [simply](calls-and-texts.md) | [in detail](../detailed/calls-and-texts.md) |
| Web screens | 29 | 5 | [simply](web-frontend.md) | [in detail](../detailed/web-frontend.md) |
| Data and imports | 9 | 4 | [simply](data.md) | [in detail](../detailed/data.md) |
| AI and connections | 10 | 5 | [simply](ai-and-connections.md) | [in detail](../detailed/ai-and-connections.md) |
| Security | 11 | 3 | [simply](security.md) | [in detail](../detailed/security.md) |
| Infrastructure | 11 | 3 | [simply](infrastructure.md) | [in detail](../detailed/infrastructure.md) |
| Mobile and desktop | 7 | 1 | [simply](mobile-and-desktop.md) | [in detail](../detailed/mobile-and-desktop.md) |
| Testing | 6 | 0 | [simply](testing.md) | [in detail](../detailed/testing.md) |
| Product specs | 6 | 0 | [simply](product-specs.md) | [in detail](../detailed/product-specs.md) |
| Legal and compliance | 22 | 0 | [simply](legal.md) | [in detail](../detailed/legal.md) |
| Company and business | 16 | 0 | [simply](business.md) | [in detail](../detailed/business.md) |
| Docs | 1 | 7 | [simply](docs.md) | [in detail](../detailed/docs.md) |
