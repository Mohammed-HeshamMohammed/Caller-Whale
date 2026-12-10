# Team

Who is on the team, what each person owns and decides, and how work moves between people.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Who leads what

```mermaid
flowchart TB
    MO["Mohammed<br/>Founder, CEO<br/>Go code, architecture, production approval,<br/>carriers, legal"]
    AH["Ahmed<br/>Co-lead<br/>directs the engineers, AI, specs"]
    MA["Magdy<br/>Co-founder, COO<br/>engineering day to day, servers"]
    RA["Rana<br/>Tech researcher<br/>research on the tech only"]
    JJ["JooJoo<br/>CRO<br/>sales, demos, support"]
    subgraph ENG["The engineers"]
        RE["Reem<br/>Lead developer<br/>CRM and website screens"]
        GE["Geeha<br/>Mobile app"]
        JO["Joe<br/>Security"]
    end
    MO --> AH
    MO --> MA
    MO --> JJ
    AH --> ENG
    MA --> ENG
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef lead fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    class MO lead
```

## Tasks each person owns

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 75
    bar [70, 18, 19, 43, 2, 6, 3, 12]
```

## The people

| Person | Role | Owns | Not built | Built, to review | Done | AI reviewed | Human reviewed |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [Mohammed](mohammed.md) | Founder · CEO | All Go code, architecture, production approval; the company, EIN and bank; legal and compliance, with the lawyer; carriers, the Telnyx account, 10DLC, numbers and SIP setup | 70 | 72 | 1 | 50 | 0 |
| [Ahmed](ahmed.md) | Co-lead with Mohammed · strongest in AI, agentic, CNN | Directs the engineers and builds with them; the customer demo; the dialer security review; checks Reem's pull requests; AI and agentic work, AI prompts; specs and the API contract | 18 | 5 | 0 | 0 | 0 |
| [Magdy](magdy.md) | Co-founder · COO | Leads engineering day to day; merges pull requests; the servers | 19 | 7 | 0 | 0 | 0 |
| [Reem](reem.md) | Lead developer · eager to learn | The CRM and website front ends; learning Go; data quality, pre-merge checks, second reviewer on Go pull requests, browser tests | 43 | 14 | 0 | 2 | 0 |
| [Rana](rana.md) | Tech researcher | Research on the tech only: carriers, Telnyx, numbers and SIP, and the tools the product is built on. Nothing else: no legal, business or other work | 2 | 0 | 0 | 0 | 0 |
| [JooJoo](joojoo.md) | CRO | Sales, demos, first-line support | 6 | 0 | 0 | 0 | 0 |
| [Geeha](geeha.md) | Mobile | The mobile app | 3 | 0 | 0 | 0 | 0 |
| [Joe](joe.md) | Security | Security: reviews, hardening and the security task list | 12 | 3 | 0 | 0 | 0 |
| **In all** | | | **173** | **101** | **1** | **52** | **0** |

Outside the team: the lawyer (terms, privacy, calling and texting law), the phone company (Telnyx) and the pilot agency.

## More

- [How we work](how-we-work.md): how a task is taken, built, reviewed and released.
- [Roles and the RACI chart](../../2-work/plans/project-management/roles.md): who does, answers for, is asked and is told, for each kind of work.
- [Every task](../../2-work/tasks/README.md), with its owner, and [by phase](../../2-work/tasks/by-phase.md).

The people pages and the numbers here are made by `tools/docs-tasks.py` from the roles page and the task lists.
