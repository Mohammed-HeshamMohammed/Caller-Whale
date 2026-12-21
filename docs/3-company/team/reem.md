# Reem

**Lead developer · eager to learn.** 57 tasks: 43 not built, 14 built and waiting for work and review; 3 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What Reem owns

```mermaid
mindmap
  root((Reem))
    Owns
      The CRM and website front ends, with Nadra
      learning Go
      data quality, pre-merge checks, second reviewer on Go pull requests, browser tests
    Answers for
      Data quality
      Pre-merge checks and browser tests
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Reem's tasks
    "Not built" : 43
    "Built, to review" : 14
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | Data quality; Pre-merge checks and browser tests |
| **Does** | CRM screens and the website; Data quality; Pre-merge checks and browser tests; Merging pull requests; Pilot |
| **Is asked first** | Server features (Go) and architecture; Specs and the API contract; Go / no-go |

## The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| DAT-01 | Learn the import path end to end: upload, reading, cleaning, matching, the merge into leads | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| DAT-02 | Turn on the CRM's import check (P-5) | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DAT-03 | US-only phone numbers at import | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DAT-06 | Business numbers for Mohammed and JooJoo: what a sign-up, an import and a call cost us, from the real data | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| DSK-01 | Upgrade the desktop app's glib dependency (still 0.18.5; Tauri is on version 2) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| DSK-02 | The older desktop app (apps/lists-desktop): keep or archive | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| DSK-04 | The desktop app on Mac | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| QA-01 | Learn the CRM as each role sees it (owner, team lead, agent, client) using a test agency | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-02 | Run every check by hand on the current build and report what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| QA-03 | A bug report template (steps, expected, actual, screenshot, role, browser) and where bugs go | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| QA-04 | Write the checks for each new screen as it is built (WEB tasks) | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| QA-05 | The release sign-off: the list that must pass before Mohammed approves a release | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| QA-06 | First automated browser tests for sign-in and the main CRM pages | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| QA-07 | Go through everything in to review by hand, as each role, and write down what fails | [Testing](../../2-work/tasks/engineering/in-depth/testing.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| TEL-40 | The browser phone answers by itself only the leg it expects, not anything that rings in those two minutes | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-05 | Handing on a callback to someone else | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-06 | Budgets and requests to raise them | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-07 | Clients' screens and the client's own view | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-08 | Do-not-call screens for agencies (the staff's review of shared numbers is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-09 | Scripts and the assistant's screens (scoring calls is built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-10 | Commission screen | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-12 | Email screens for agency and client sending domains | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-13 | The export and access screens (masked numbers and the call button are built: WEB-35) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-15 | Overviews per role | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-16 | Keys for outside tools and outgoing events | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-17 | The CRM's outage banner, from the same status as the website | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-18 | Website forms per client | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-19 | Sending a lead to another agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-21 | Carrier registration per agency | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-22 | Feedback button and 'What's new' inside the CRM (the website's Dashboard has both); more help articles as screens are built | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-23 | Data requests from leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-24 | Shared learning agreement screens for agencies (the staff's view is built: WEB-37) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-33 | Chat search, attachments and announcements in the Inbox | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| WEB-34 | Drawing an area on the map and turning it into a call list | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| DAT-07 | Package the skip engine for the desktop app as a sidecar. Reviewed (2026-12-10): the packaged engine is a one-file executable, which unpacks itself into a temporary folder and runs a second process from it; the app stopped it by killing it outright (after an error or a hang, before an update, and when the app closed), so that folder (hundreds of megabytes) was left behind every time, and before an update the second process could still hold the executable the installer replaces. The app now closes the engine's input first, so it ends by itself and tidies up, and kills it only if it is still running after 5 seconds. Also: a packaged app whose bundled engine was missing fell back to a source checkout and a Python named by the environment; it now says the engine is missing. Then, from Sourcery's review: a kill now ends the second process too (Windows: the whole process tree; elsewhere: the engine's process group); a release build whose bundle could not be found at all reports the engine missing instead of running a checkout; while an update installs (and while the app closes) no call starts the engine again, and a failed install lets it start again; and an engine that did not answer in time is killed at once, so it cannot finish, in the grace period, an import the caller was told had failed and would retry. Tested in stopping_lets_the_engine_exit_by_itself, a_packaged_app_runs_only_its_bundled_engine, an_update_keeps_the_engine_stopped, killing_the_engine_ends_what_it_started and the updater tests. | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| DAT-09 | Skip tracing on the computer: the engine in the desktop app, verdicts, call statuses, do-not-call. Reviewed (2026-12-10): on the real CRM, saving a check said 'Lead verdicts updated' but its verdicts stayed on that one device (the action was device-only) and went at the next sync, so a lead the check found do-not-call could still be dialled from the server; each changed verdict is now sent to the server as lead.verdict, which a data operator may send without edit rights, only when the person may save a check; Do not call also marks the lead do-not-call and blocks its number, and a verdict never lifts one. Tested in tests/remote.test.mjs (apps/crm) and TestACheckVerdictReachesTheServer (crm-core). The engine's tests marked a number do-not-call until 2026-12-01, so three began failing on that date; the date is now 2099. Checked, not changed: the desktop host and the dev bridge let the window reach only the Skip Tracing commands, and the dev bridge only from this computer and the page's own origin; a do-not-call number is never the best phone. Noted, not changed: a big list sends one change per lead, queued like any other | [Data and imports](../../2-work/tasks/engineering/in-depth/data.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| DSK-03 | The desktop app wraps the CRM screens and runs the skip tracing engine, with its own updates (apps/crm-desktop) | [Mobile and desktop](../../2-work/tasks/engineering/in-depth/mobile-and-desktop.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it Reviewed (2026-12-10): the app sent the dialer only some of the outcomes both offer; 'Wrong person' and 'Reached' went as 'auto', so a call the caller marked Wrong person was logged as Reached. Every outcome both sides offer now goes as chosen (tested in apps/crm/tests/dialer-client.test.mjs). The rest holds: the browser sends only the lead, never a number; a hangup the dialer refuses keeps the call on screen; an outcome the dialer had already settled is reported, not saved twice. | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | AI |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-20 | Files on leads | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-25 | Staff screen for incidents and notices | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-35 | In the CRM: the phone panel, the Call button, the live board, goals, call quality, attendance and timesheets | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-36 | The invitation page, one for every link, and the access screens (history, end dates, requests, check-up) | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |
| WEB-37 | The staff dashboard: agencies, people, reviews, search, switches, announcements, work, health, money, connections, calling rules, monitoring | [Web screens](../../2-work/tasks/engineering/in-depth/web-frontend.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Built, to review | — |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
