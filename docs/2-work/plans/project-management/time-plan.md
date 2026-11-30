# Time plan

**The Gantt chart: every piece of work, week by week, to launch and after.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title Getting to launch, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section Start
    Open decisions answered :active, crit, dec, 2024-01-01, 14d
    section Legal
    Questions to the lawyer :active, crit, lq, 2024-01-01, 14d
    Lawyer reviews terms, privacy, DPA :crit, lr, 2024-01-15, 56d
    Final legal text in the apps :crit, lf, 2024-03-11, 14d
    section Phone company
    Telnyx account, registration sent :ca, 2024-01-01, 14d
    Carriers review the registration :cr, 2024-01-15, 28d
    Real calls and texts tested :ct, 2024-02-12, 21d
    section Server
    Finish the 10 partly built steps :active, sp, 2024-01-01, 42d
    Personal chats and notifications (6-9, 14) :crit, sc, 2024-03-25, 28d
    Repository moves (steps 48-54) :rp, 2024-01-15, 42d
    Billing and monitoring switched on :bm, 2024-02-26, 28d
    section Screens
    CRM screens on the server :cs, 2024-01-15, 98d
    Chat screens in the CRM :crit, cc, 2024-04-22, 14d
    Desktop app signing, licence check, glib :dk, 2024-03-04, 35d
    section Web rebuild
    Audit and design :w0, 2024-01-15, 35d
    Foundation and public pages :w1, 2024-02-19, 35d
    Sign-in, dashboard, staff mode :w2, 2024-03-25, 42d
    section Checks
    Security review :sr, 2024-04-22, 14d
    Checks by hand, every step :crit, qa, 2024-04-08, 35d
    Pilot with a first agency :crit, pi, 2024-05-13, 21d
    section Launch
    Go / no-go :crit, gn, 2024-06-03, 7d
    Launch :crit, ln, 2024-06-10, 7d
```

Amber: under way. Red: on the critical path, so a week late here is a week late at launch. Blue: not started.

```mermaid
%%{init: {'theme': 'base', 'themeCSS': '.tick text { font-size: 14px; fill: #334155; } .taskTextOutsideRight, .taskTextOutsideLeft, .taskText { font-size: 15px; }', 'gantt': {'barHeight': 30, 'barGap': 8, 'fontSize': 16, 'sectionFontSize': 15, 'leftPadding': 135, 'rightPadding': 20, 'topPadding': 60, 'gridLineStartPadding': 40}, 'themeVariables': {'fontSize': '16px', 'taskBkgColor': '#93C5FD', 'taskBorderColor': '#1D4ED8', 'taskTextColor': '#0C1A3A', 'taskTextOutsideColor': '#0C1A3A', 'taskTextDarkColor': '#0C1A3A', 'activeTaskBkgColor': '#FCD34D', 'activeTaskBorderColor': '#B45309', 'doneTaskBkgColor': '#86EFAC', 'doneTaskBorderColor': '#15803D', 'critBkgColor': '#FCA5A5', 'critBorderColor': '#B91C1C', 'sectionBkgColor': '#EFF6FF', 'altSectionBkgColor': '#FFFFFF', 'sectionBkgColor2': '#F0FDFA', 'gridColor': '#E2E8F0', 'todayLineColor': '#FFFFFF'}}}%%
gantt
    title After launch, week by week
    dateFormat YYYY-MM-DD
    axisFormat W%V
    tickInterval 1week
    todayMarker off
    section AI connections
    Phase 2, CRM data for the connector :a2, 2024-06-17, 56d
    Phase 3, other tools (ClickUp first) :a3, 2024-07-15, 56d
    Phase 4, limits, audit, kill switch :a4, 2024-08-12, 28d
    section Phone company
    Twilio as the second phone company :tw, 2024-06-17, 28d
    Group texts, if customers ask :gt, 2024-07-29, 28d
    section Provisioning
    Numbers and minutes bought by itself :pv, 2024-07-01, 42d
```

Weeks are estimates for planning, not promises. Week 1 (W01) is the week this plan starts; no calendar dates are set.

## The time plan as a table

| Work | Weeks | Length |
| --- | --- | --- |
| Open decisions answered | W01-W02 | 2 weeks |
| Questions to the lawyer | W01-W02 | 2 weeks |
| Lawyer reviews terms, privacy, DPA | W03-W10 | 8 weeks |
| Final legal text in the apps | W11-W12 | 2 weeks |
| Telnyx account, registration sent | W01-W02 | 2 weeks |
| Carriers review the registration | W03-W06 | 4 weeks |
| Real calls and texts tested | W07-W09 | 3 weeks |
| Finish the 10 partly built steps | W01-W06 | 6 weeks |
| Personal chats and notifications (6-9, 14) | W13-W16 | 4 weeks |
| Repository moves (steps 48-54) | W03-W08 | 6 weeks |
| Billing and monitoring switched on | W09-W12 | 4 weeks |
| CRM screens on the server | W03-W16 | 14 weeks |
| Chat screens in the CRM | W17-W18 | 2 weeks |
| Desktop app signing, licence check, glib | W10-W14 | 5 weeks |
| Audit and design | W03-W07 | 5 weeks |
| Foundation and public pages | W08-W12 | 5 weeks |
| Sign-in, dashboard, staff mode | W13-W18 | 6 weeks |
| Security review | W17-W18 | 2 weeks |
| Checks by hand, every step | W15-W19 | 5 weeks |
| Pilot with a first agency | W20-W22 | 3 weeks |
| Go / no-go | W23-W23 | 1 week |
| Launch | W24-W24 | 1 week |
| Phase 2, CRM data for the connector | W25-W32 | 8 weeks |
| Phase 3, other tools (ClickUp first) | W29-W36 | 8 weeks |
| Phase 4, limits, audit, kill switch | W33-W36 | 4 weeks |
| Twilio as the second phone company | W25-W28 | 4 weeks |
| Group texts, if customers ask | W31-W34 | 4 weeks |
| Numbers and minutes bought by itself | W27-W32 | 6 weeks |
