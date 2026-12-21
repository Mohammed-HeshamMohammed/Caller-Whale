# Risks

**What could go wrong, how likely it is, how bad it would be and what is done about it.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
%%{init: {'themeVariables': {'quadrant1Fill': '#FEE2E2', 'quadrant2Fill': '#FEF3C7', 'quadrant3Fill': '#DCFCE7', 'quadrant4Fill': '#FEF3C7', 'quadrant1TextFill': '#7F1D1D', 'quadrant2TextFill': '#78350F', 'quadrant3TextFill': '#14532D', 'quadrant4TextFill': '#78350F', 'quadrantPointFill': '#1E3A8A', 'quadrantPointTextFill': '#0C1A3A', 'quadrantXAxisTextFill': '#0C1A3A', 'quadrantYAxisTextFill': '#0C1A3A'}, 'quadrantChart': {'chartWidth': 640, 'chartHeight': 560, 'pointLabelFontSize': 18, 'quadrantLabelFontSize': 20, 'xAxisLabelFontSize': 18, 'yAxisLabelFontSize': 18, 'pointRadius': 8}}}%%
quadrantChart
    x-axis Less likely --> More likely
    y-axis Less harm --> More harm
    quadrant-1 Act now
    quadrant-2 Plan for it
    quadrant-3 Watch
    quadrant-4 Reduce it
    R1: [0.8, 0.88]
    R2: [0.55, 0.92]
    R3: [0.88, 0.7]
    R4: [0.3, 0.75]
    R5: [0.65, 0.62]
    R6: [0.42, 0.5]
    R7: [0.55, 0.35]
    R8: [0.15, 0.88]
    R9: [0.75, 0.45]
    R10: [0.6, 0.15]
```

Top right: likely and harmful, acted on now.

## The risk register

| # | Risk | Likely | Harm | What is done | Owner | Status |
| --- | --- | --- | --- | --- | --- | --- |
| R1 | Carrier registration slow or refused | High | High | Start it in week 1; Twilio as the backup | Mohammed | Open |
| R2 | The lawyer's text comes late | Medium | High | Send the questions early; build what does not depend on it first | Mohammed | Open |
| R3 | A small team: one person away stops work | High | High | Small steps behind switches; every task written down | Magdy | Open |
| R4 | The desktop window blocks the microphone | Medium | High | Test a call from the desktop app in week 1 | Reem | Open |
| R5 | Calls marked as spam | Medium | High | Registered numbers; number standing watched | Mohammed | Open |
| R6 | Calling or texting law changes | Medium | Medium | Rules by state kept in code; the lawyer reviews | Mohammed, with the lawyer | Open |
| R7 | Telnyx prices or limits differ from its web pages | Medium | Medium | Budgets cap spend; check on our own account | Mohammed | Open |
| R8 | A security problem found late | Low | High | Security review before the pilot | Joe | Open |
| R9 | Screens take longer than planned | Medium | Medium | Screens ship one by one; the web rebuild can follow launch | Reem and Nadra | Open |
| R10 | Google verification takes weeks | Medium | Low | Only needed after launch, for AI phase 3 | Ahmed | Open |
