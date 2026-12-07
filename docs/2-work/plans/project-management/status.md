# Status report

**Each workstream: how much is built and whether it is on track. No task is done: what is built still needs work and review.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Share of tasks built, waiting for review, %"
    x-axis ["CRM", "Calls", "Screens", "Lists", "AI", "Security", "Hosting", "Desktop", "Checks", "Legal", "Business"]
    y-axis "Built, %" 0 --> 100
    bar [94, 34, 27, 31, 38, 19, 33, 12, 0, 0, 0]
```

```mermaid
%%{init: {'themeVariables': {'pie1': '#D97706', 'pie2': '#DC2626'}}}%%
pie showData
    title 11 workstreams
    "Amber: under way, with a problem" : 7
    "Red: blocked or not started" : 4
```

| Workstream | Built, to review | Of | Status | Why |
| --- | --- | --- | --- | --- |
| CRM server | 46 | 49 | Amber | Personal chats wait for the lawyer; what is built needs review |
| Calls and texts | 15 | 44 | Amber | Built against the pretend phone company, calling screens included; registration not started |
| Screens and website | 10 | 37 | Red | Calling, manager and staff screens built and not reviewed; many CRM screens still to come |
| Lists and skip tracing | 4 | 13 | Amber | Skip tracing not in budgets |
| AI | 6 | 16 | Amber | The connector is built but needs work and review; the rest is after launch |
| Security | 3 | 16 | Amber | Review not started |
| Hosting and releases | 9 | 27 | Amber | Repository moves built and to review; backups, alerts and the billing restart left |
| Desktop app | 1 | 8 | Amber | Signing and licence check left |
| Checks | 0 | 7 | Red | Not started |
| Legal | 0 | 24 | Red | Questions not yet sent; blocks launch |
| Business | 0 | 16 | Red | Not started |

Green: on track. Amber: under way with a problem. Red: blocked or not started. The counts come from the task lists; built tasks still need work and review, so none is done.

## What needs attention

1. Send the lawyer the questions: the legal text is on the critical path.
2. Open the Telnyx account and send the carrier registration.
3. Answer the open decisions.
4. Review what is built: nothing has been reviewed, and [the list](../../reviews/to-review.md) is growing.
