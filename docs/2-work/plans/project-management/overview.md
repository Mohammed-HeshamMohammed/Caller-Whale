# The project at a glance

**Caller Whale as one project: the phases, the time plan, the milestones, who does what and the risks.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## Where the work stands

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488', 'pie3': '#16A34A'}}}%%
pie showData
    title 275 tasks, 1 done
    "Not built" : 173
    "Built, to review" : 101
    "Done" : 1
```

1 task is done. A built task is in the code and tested, but still needs work and review before it is done. The counts come from the task lists, checked against the code.

## The phases

```mermaid
flowchart LR
    P0["0 Start and<br/>decisions"] --> P1["1 Finish<br/>the server"]
    P0 --> P2["2 Outside setup<br/>and legal"]
    P0 --> P3["3 Screens and<br/>web rebuild"]
    P1 --> P4
    P2 --> P4["4 Testing<br/>and pilot"]
    P3 --> P4
    P4 --> P5["5 Launch"]
    P5 --> P6["6 After<br/>launch"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P0,P1,P2 wait
```

Amber: under way. Blue: not started.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title The phases, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section Phases
    Start and decisions :active, p0, 2024-01-01, 14d
    Outside setup and legal :active, p1, 2024-01-01, 84d
    Finish the server :active, p2, 2024-01-01, 84d
    Screens and web rebuild :p3, 2024-01-15, 112d
    Testing and pilot :p4, 2024-04-08, 56d
    Launch :p5, 2024-06-03, 14d
    After launch :p6, 2024-06-17, 84d
```

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

## The pages

| Page | What it answers |
| --- | --- |
| [Project charter](charter.md) | Why, what is in and out, what success is |
| [Phases and gates](phases.md) | The phases and what each must show before the next |
| [Time plan](time-plan.md) | The Gantt chart, week by week |
| [Milestones](milestones.md) | The points that show progress |
| [Work breakdown](work-breakdown.md) | Every piece of work, in a tree |
| [Critical path](critical-path.md) | What has to come first, and what sets the launch week |
| [Roles](roles.md) | Who does what: the RACI chart |
| [Risks](risks.md) | What could go wrong and what is done about it |
| [Resources and costs](resources-and-costs.md) | People, services and what costs money |
| [Quality](quality.md) | What done means and how it is checked |
| [Communication](communication.md) | Who hears what, how often, where |
| [Changes](change-control.md) | How a change to the plan is made |
| [Status report](status.md) | Each workstream: green, amber or red |
| [Decisions](decisions.md) | Decisions still open |
| [Launch readiness](launch-readiness.md) | What must be true to launch |
