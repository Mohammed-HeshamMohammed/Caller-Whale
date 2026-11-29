# Status report

**Each workstream: how much is done and whether it is on track.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Share of tasks done, %"
    x-axis ["CRM", "Calls", "Screens", "Lists", "AI", "Security", "Hosting", "Desktop", "Checks", "Legal", "Business"]
    y-axis "Done, %" 0 --> 100
    bar [51, 33, 15, 31, 33, 21, 21, 12, 0, 0, 0]
```

```mermaid
%%{init: {'themeVariables': {'pie1': '#D97706', 'pie2': '#DC2626', 'pie3': '#16A34A'}}}%%
pie showData
    title 11 workstreams
    "Amber: under way, with a problem" : 6
    "Red: blocked or not started" : 4
    "Green: on track" : 1
```

| Workstream | Done | Of | Status | Why |
| --- | --- | --- | --- | --- |
| CRM server | 20 | 39 | 🟠 Amber | Personal chats wait for the lawyer |
| Calls and texts | 9 | 27 | 🟠 Amber | Built against the pretend phone company; registration not started |
| Screens and website | 5 | 34 | 🔴 Red | Most CRM screens still use demo data |
| Lists and skip tracing | 4 | 13 | 🟠 Amber | Skip tracing not in budgets |
| AI | 5 | 15 | 🟢 Green | The connector is built; the rest is after launch |
| Security | 3 | 14 | 🟠 Amber | Review not started |
| Hosting and releases | 3 | 14 | 🟠 Amber | Repository moves not started |
| Desktop app | 1 | 8 | 🟠 Amber | Signing and licence check left |
| Checks | 0 | 6 | 🔴 Red | Not started |
| Legal | 0 | 22 | 🔴 Red | Questions not yet sent; blocks launch |
| Business | 0 | 16 | 🔴 Red | Not started |

Green: on track. Amber: under way with a problem. Red: blocked or not started. The counts come from the task lists.

## What needs attention

1. Send the lawyer the questions: the legal text is on the critical path.
2. Open the Telnyx account and send the carrier registration.
3. Answer the open decisions.
