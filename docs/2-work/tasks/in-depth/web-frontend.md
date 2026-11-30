# Web screens

`apps/crm` (the CRM web app at app.callerwhale.com) and `apps/website` (callerwhale.com and its Dashboard). Most steps of the
[people, teams, chats and clients plan](../../plans/in-depth/people-teams-chats-clients/README.md#build-order) have their server side built
and are waiting for these screens. The website's own rebuild is the [web rebuild plan](../../plans/in-depth/web-rebuild/README.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| WEB-01 | Inbox switch, new-chat search, requests and block screens; per-agency badges in the switcher | CRM-01, CRM-02 | Step 8 | Reem | | open |
| WEB-02 | Notification categories, Read and Unread tabs, per-category settings | CRM-03 | Step 14 | Reem | | open |
| WEB-03 | The team switch in the CRM for agents in several teams (several team leads, deputies and seat requests are already on the website's access page) | — | Step 11 | Reem | | open |
| WEB-04 | Lead threads: the CRM's screen for texts with a lead, takeover and reassignment | — | Step 10 | Reem | | open |
| WEB-05 | Handing on a callback to someone else | — | Step 21 | Reem | | open |
| WEB-06 | Budgets and requests to raise them | — | Step 22 | Reem | | open |
| WEB-07 | Clients' screens and the client's own view | — | Step 23 | Reem | | open |
| WEB-08 | Do-not-call screens for agencies and staff | — | Step 25 | Reem | | open |
| WEB-09 | Scripts, call review and the assistant's screens | — | Step 26 | Reem | | open |
| WEB-10 | Commission screen | — | Step 27 | Reem | | open |
| WEB-11 | Closers' availability and booking in the CRM, and the closer joining the call (the deals pipeline screen exists) | — | Step 28 | Reem | | open |
| WEB-12 | Email screens for agency and client sending domains | — | Step 29 | Reem | | open |
| WEB-13 | The call button that dials through the dialer, and the export and access screens (masked numbers are already on screen) | — | Step 30 | Reem | | open |
| WEB-14 | First setup for a new agency, with its checklist, and the walk-through per role | — | Step 31 | Reem | | open |
| WEB-15 | Overviews per role | CRM-12 | Step 32 | Reem | | open |
| WEB-16 | Keys for outside tools and outgoing events | — | Step 33 | Reem | | open |
| WEB-17 | The CRM's outage banner, from the same status as the website | — | Step 34 | Reem | | open |
| WEB-18 | Website forms per client | — | Step 36 | Reem | | open |
| WEB-19 | Sending a lead to another agency | — | Step 37 | Reem | | open |
| WEB-21 | Carrier registration per agency | TEL-04 | Step 39 | Reem | | open |
| WEB-22 | Feedback button and "What's new" inside the CRM (the website's Dashboard has both); more help articles as screens are built | — | Step 40 | Reem | | open |
| WEB-23 | Data requests from leads | — | Step 44 | Reem | | open |
| WEB-24 | Shared learning agreement screens | LAW-05 | Step 45 | Reem | | open |
| WEB-25 | Staff screen for incidents and notices | — | Step 34 | Reem | | open |
| WEB-26 | Web rebuild: baseline inventory of every page, section and route (keep, improve or remake) | — | Web rebuild W01 | Reem | | open |
| WEB-27 | Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes | WEB-26 | Web rebuild W03 | Reem | | open |
| WEB-28 | Web rebuild: public pages, account pages, Dashboard pages, in the plan's order | WEB-27 | Web rebuild W08-W10 | Reem | | open |
| WEB-33 | Chat search, attachments and announcements in the Inbox | CRM-01 | [Team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Reem | | open |
| WEB-34 | Drawing an area on the map and turning it into a call list | DAT-12 | [Leads map](../../../1-product/what-it-is/in-depth/leads-map.md) | Reem | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| WEB-29 | The CRM's screens, the same in the desktop and web apps: Overview, Leads, Deals, Handoffs, Tasks, Calendar, Inbox, Mail, Source lists, Skip Tracing, Team, Reports | — | `apps/crm/src` (Sidebar.jsx, Work.jsx, Leads.jsx, Management.jsx), `apps/crm-web` | Reem | | built |
| WEB-30 | The website: home and product pages, sign-in, account page, Dashboard, staff dashboard | — | `apps/website/src` (Home.tsx, Dashboard.tsx, Profile.tsx, OwnerViews.tsx) | Reem | | built |
| WEB-31 | The leads map in the apps, with pins, the list in view and grouping | — | `apps/crm/src/LeadsMap.jsx`, `PropertyMap.jsx` | Reem | | built |
| WEB-32 | The sample workspace: the desktop app with made-up leads and no server, for demos | — | `apps/crm/src/workspace-store.ts`, `data.ts` | Reem | | built |
| WEB-20 | Files on leads | INF-05 | `apps/crm/src/remote/api.ts`: lead files list, upload, download, delete | Reem | | built |
