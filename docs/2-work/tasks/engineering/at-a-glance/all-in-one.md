# Caller Whale: engineering tasks at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [engineering-tasks-at-a-glance.pdf](../../../../pdf-library/tasks/engineering/at-a-glance/engineering-tasks-at-a-glance.pdf).

## Contents

- [CRM backend at a glance](#crm-backend-at-a-glance)
- [Calls and texts at a glance](#calls-and-texts-at-a-glance)
- [Web screens at a glance](#web-screens-at-a-glance)
- [Data and imports at a glance](#data-and-imports-at-a-glance)
- [AI and connections at a glance](#ai-and-connections-at-a-glance)
- [Security at a glance](#security-at-a-glance)
- [Infrastructure at a glance](#infrastructure-at-a-glance)
- [Mobile and desktop at a glance](#mobile-and-desktop-at-a-glance)
- [Testing at a glance](#testing-at-a-glance)
- [Tech research at a glance](#tech-research-at-a-glance)

---

## CRM backend at a glance

**2 not built, 46 built and waiting for work and review, 1 done.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 47 of 49 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB', 'pie3': '#16A34A'}}}%%
pie showData
    title CRM backend
    "Built, to review" : 46
    "Not built" : 2
    "Done" : 1
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 3
    bar [0, 0, 0, 0, 1, 0, 1]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    CRM-01 Personal chats
    CRM-02 Message requests, block, report 90-day copies and limits
    CRM-03 Notification categories, Read and Unread, per-category settings server side
    CRM-04 The daily email during a plan's grace period
    CRM-05 Deleting a closed agency's data after 30 days
    CRM-18 Leads, stages, tasks, notes, tags and files on the server, with virus checks on files
    CRM-19 Handoffs that move only on accept, booking in a closer's free time, deals and commissions
    CRM-20 Clients, what each one sees, and client approval of a list before calling
    CRM-21 Reports and overviews, and the weekly or monthly report by email
    CRM-22 Website forms, keys for outside tools, events out
    CRM-23 Referring a lead to another agency, with the person's agreement
    CRM-24 Merging leads with a 7-day undo, archiving, and the owner's keeping time
    CRM-25 Team chat on the server
    CRM-26 Email with leads from the agency's own domain crm-core
    CRM-27 Sign-in, the second step, sessions and invitations auth
    CRM-28 Roles and what each may see, enforced on every request authz
    CRM-29 Masked numbers, a record of who opened what, unusual-access alerts
    CRM-30 Data requests: find, export or delete everything about one person
    CRM-31 Restoring one agency from a backup, by staff with the owner's confirmation
    CRM-32 Billing
    CRM-33 Caller Whale's own emails: codes, invitations, reports notifications
    CRM-34 Google Calendar for closers: busy times and the Caller Whale calendar server side
    CRM-35 Leads as CSV for the people allowed, every export recorded, formulas written as text
    CRM-06 Clients
    CRM-07 Skip tracing use counted in budgets
    CRM-08 Booking through the calendar counts once for commission
    CRM-09 A removed person's calendar events move when their work is handed on
    CRM-10 Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates
    CRM-11 Unusual-access alerts sent to the owner and admins as a notification
    CRM-12 Overview cards from billing, auth and the dialer put together on the dashboard
    CRM-13 Notice to the team's leads when a website-form lead arrives
    CRM-14 Notice to the receiving owner when a lead is sent from another agency
    CRM-15 The apps send idle_seconds and on_call with each refresh
    CRM-17 Using the shared learning figures in the AI's suggestions
    CRM-36 Call lists, mail lists and report files as PDF services/exports
    CRM-37 A whole workspace download
    CRM-38 A recycle bin for deleted lists
    CRM-39 Texts, push and in-app notifications from the notification service
    CRM-40 Goals per agency, team and person, with each person's progress
    CRM-41 QA scorecards: calls scored against a checklist with points
    CRM-42 Shifts
    CRM-43 Staff stops and caps per agency
    CRM-44 Invitation links that give the access
    CRM-45 Access history, access that ends on a date, invite requests, the access check-up
    CRM-46 Staff roles Support and Viewer
    CRM-47 The staff dashboard's server
```

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      CRM-16 Turn on the teams_v2 switch for a first agency and watch it. On for Mohammed Hesham's...
      CRM-48 What the staff dashboard still leaves to build
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    CRM_04["CRM-04<br/>The daily email during a..."]
    CRM_11["CRM-11<br/>Unusual-access alerts..."]
    CRM_13["CRM-13<br/>Notice to the team's..."]
    CRM_14["CRM-14<br/>Notice to the receiving..."]
    CRM_03 --> CRM_04
    CRM_03 --> CRM_11
    CRM_03 --> CRM_13
    CRM_03 --> CRM_14
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_03,CRM_04,CRM_11,CRM_13,CRM_14 built
```

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    CRM_15["CRM-15<br/>The apps send..."]
    CRM_03 --> CRM_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_03,CRM_15 built
```

```mermaid
flowchart LR
    CRM_01["CRM-01<br/>Personal chats"]
    CRM_02["CRM-02<br/>Message requests"]
    CRM_01 --> CRM_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_01,CRM_02 built
```

```mermaid
flowchart LR
    WEB_03["WEB-03<br/>The team switch in the..."]
    CRM_16["CRM-16<br/>Turn on the teams_v2..."]
    WEB_03 --> CRM_16
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class WEB_03 built
```

```mermaid
flowchart LR
    INF_07["INF-07<br/>Google Cloud app for..."]
    CRM_34["CRM-34<br/>Google Calendar for..."]
    INF_07 --> CRM_34
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_34 built
```

```mermaid
flowchart LR
    CRM_06["CRM-06<br/>Clients"]
    CRM_07["CRM-07<br/>Skip tracing use counted..."]
    CRM_06 --> CRM_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_06,CRM_07 built
```

```mermaid
flowchart LR
    INF_06["INF-06<br/>Amazon SES"]
    CRM_10["CRM-10<br/>Email"]
    INF_06 --> CRM_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_10 built
```

```mermaid
flowchart LR
    LAW_17["LAW-17<br/>The learning store's..."]
    CRM_17["CRM-17<br/>Using the shared learning..."]
    LAW_17 --> CRM_17
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_17 built
```

Every task with its details and who has it: [CRM backend](../in-depth/crm-backend.md).

---

## Calls and texts at a glance

**27 not built, 18 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 15 of 45 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Calls and texts
    "Not built" : 27
    "Built, to review" : 18
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 14
    bar [0, 6, 4, 12, 2, 0, 3]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    TEL-43 Fix
    TEL-45 Fix
    TEL-46 Local presence
    TEL-16 Click to call and auto dialing of one lead with the queue in the browser
    TEL-17 Machine detection, voicemail drops and recording with its spoken notice Reviewed
    TEL-18 Listen, whisper, take over and transfer Reviewed 2026-12-10
    TEL-19 Incoming calls ring one person
    TEL-20 Texts
    TEL-21 Consent to text, contact hours, carrier registration and texting standing Reviewed
    TEL-22 Budgets
    TEL-23 Opt-outs by word rules
    TEL-24 The built-in Telnyx simulator, with the scenario tests every call plays Reviewed
    TEL-07 Each lead's own time zone for calling hours and scheduled texts Reviewed 2026-12-10
    TEL-15 Wire the CRM's Calls screen to the dialer, so a click calls through it Reviewed
    TEL-28 The caller's browser phone joined to an outgoing call when a person answers
    TEL-29 Texts stopped before they go link shorteners, refused topics, requests for secrets
    TEL-34 SIP logins and short-lived tokens for the browser phone
    TEL-35 The carrier's webhook handler
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488', 'pie3': '#9333EA'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 23
    "Ahmed" : 2
    "Reem" : 2
```

### Left (1 of 3)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-02 Open the real Telnyx account in the company's name and start 10DLC brand registration
      TEL-03 Decide who registers with the carriers
      TEL-04 10DLC campaign per agency, with the lawyer's wording
      TEL-05 Move the dialer from simulate mode to real calls, one test agency first
      TEL-06 Split traffic from dialer-sms onto the six telnyx- containers
      TEL-08 Number checks and number health
      TEL-10 Tune complaint and opt-out rate limits with real traffic
      TEL-11 Budgets for bulk texts
      TEL-12 Opt-out and consent rules for texts
      TEL-25 Several lines
```

### Left (2 of 3)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-26 A second carrier Twilio; the place for it is kept in the code
      TEL-27 Texts with leads in the Inbox, beside the team's chats
      TEL-30 The phone service keeps its own copy of recordings, so older calls can still be played
      TEL-31 A guard against the same call placed twice a lost answer, two tabs
      TEL-32 One way to call from the CRM
      TEL-33 An incoming call rings the lead's own caller for 12 seconds
      TEL-36 Make the credential SIP connection at Telnyx and set it
      TEL-37 Limit where a call may be transferred
      TEL-38 Ring only people whose browser phone is connected
      TEL-39 A SIP login ends when its person is disabled, removed or loses the calling role
```

### Left (3 of 3)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-41 Our own SIP server
      TEL-42 Fix
      TEL-44 Fix
    Ahmed
      TEL-09 Captions on incoming calls; the agent's own words in captions; Spanish
      TEL-13 The AI reading replies and captions for opt-outs today: word rules
    Reem
      TEL-14 Test the microphone and browser calling inside the desktop app's window
      TEL-40 The browser phone answers by itself only the leg it expects
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_02["BIZ-02<br/>Register the US company..."]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    BIZ_02 --> TEL_02
    TEL_02 --> TEL_04
    LAW_10 --> TEL_04
    TEL_02 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    SEC_03["SEC-03<br/>Review the dialer before..."]
    TEL_36["TEL-36<br/>Make the credential SIP..."]
    TEL_37["TEL-37<br/>Limit where a call may be..."]
    TEL_38["TEL-38<br/>Ring only people whose..."]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    SEC_03 --> TEL_05
    TEL_36 --> TEL_05
    TEL_37 --> TEL_05
    TEL_38 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_39["TEL-39<br/>A SIP login ends when its..."]
    TEL_40["TEL-40<br/>The browser phone answers..."]
    TEL_42["TEL-42<br/>Fix"]
    TEL_43["TEL-43<br/>Fix"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_39 --> TEL_05
    TEL_40 --> TEL_05
    TEL_42 --> TEL_05
    TEL_43 --> TEL_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class TEL_43 built
```

```mermaid
flowchart LR
    TEL_44["TEL-44<br/>Fix"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_06["TEL-06<br/>Split traffic from..."]
    TEL_10["TEL-10<br/>Tune complaint and..."]
    TEL_25["TEL-25<br/>Several lines"]
    TEL_44 --> TEL_05
    TEL_05 --> TEL_06
    TEL_05 --> TEL_10
    TEL_05 --> TEL_25
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_05["TEL-05<br/>Move the dialer from..."]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_26["TEL-26<br/>A second carrier (Twilio)"]
    TEL_36["TEL-36<br/>Make the credential SIP..."]
    TEL_41["TEL-41<br/>Our own SIP server"]
    TEL_05 --> TEL_26
    TEL_02 --> TEL_36
    TEL_26 --> TEL_41
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_09["LAW-09<br/>The opt-out word list for..."]
    TEL_12["TEL-12<br/>Opt-out and consent rules..."]
    TEL_13["TEL-13<br/>The AI reading replies..."]
    LAW_09 --> TEL_12
    TEL_12 --> TEL_13
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    WEB_04["WEB-04<br/>Lead threads"]
    TEL_27["TEL-27<br/>Texts with leads in the..."]
    WEB_04 --> TEL_27
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Calls and texts](../in-depth/calls-and-texts.md).

---

## Web screens at a glance

**28 not built, 10 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 38 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Web screens
    "Not built" : 28
    "Built, to review" : 10
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 29
    bar [1, 0, 0, 27, 0, 0, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    WEB-03 The team switch in the CRM for agents in several teams
    WEB-29 The CRM's screens, the same in the desktop and web apps
    WEB-30 The website: home and product pages, sign-in, account page, Dashboard, staff dashboard
    WEB-31 The leads map in the apps, with pins, the list in view and grouping
    WEB-32 The sample workspace: the desktop app with made-up leads and no server, for demos
    WEB-20 Files on leads
    WEB-25 Staff screen for incidents and notices
    WEB-35 In the CRM
    WEB-36 The invitation page, one for every link, and the access screens
    WEB-37 The staff dashboard
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#9333EA', 'pie2': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Reem" : 27
    "Nadra" : 1
```

### Left (1 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-01 Inbox switch, new-chat search, requests and block screens
      WEB-02 Notification categories, Read and Unread tabs, per-category settings
      WEB-04 Lead threads: the CRM's screen for texts with a lead, takeover and reassignment
      WEB-05 Handing on a callback to someone else
      WEB-06 Budgets and requests to raise them
      WEB-07 Clients' screens and the client's own view
      WEB-08 Do-not-call screens for agencies the staff's review of shared numbers is built: WEB-37
      WEB-09 Scripts and the assistant's screens scoring calls is built: WEB-35
      WEB-10 Commission screen
      WEB-11 Closers' availability and booking in the CRM, and the closer joining the call
```

### Left (2 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-12 Email screens for agency and client sending domains
      WEB-13 The export and access screens masked numbers and the call button are built: WEB-35
      WEB-14 First setup for a new agency, with its checklist, and the walk-through per role
      WEB-15 Overviews per role
      WEB-16 Keys for outside tools and outgoing events
      WEB-17 The CRM's outage banner, from the same status as the website
      WEB-18 Website forms per client
      WEB-19 Sending a lead to another agency
      WEB-21 Carrier registration per agency
      WEB-22 Feedback button and 'What's new' inside the CRM the website's Dashboard has both
```

### Left (3 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-23 Data requests from leads
      WEB-24 Shared learning agreement screens for agencies the staff's view is built: WEB-37
      WEB-26 Web rebuild: baseline inventory of every page, section and route keep, improve or remake
      WEB-27 Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes
      WEB-28 Web rebuild: public pages, account pages, Dashboard pages, in the plan's order
      WEB-33 Chat search, attachments and announcements in the Inbox
      WEB-34 Drawing an area on the map and turning it into a call list
    Nadra
      WEB-38 Fix one screen problem found in week one
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    CRM_02["CRM-02<br/>Message requests"]
    CRM_01["CRM-01<br/>Personal chats"]
    WEB_01["WEB-01<br/>Inbox switch"]
    WEB_33["WEB-33<br/>Chat search"]
    CRM_01 --> WEB_01
    CRM_02 --> WEB_01
    CRM_01 --> WEB_33
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_02,CRM_01 built
```

```mermaid
flowchart LR
    WEB_26["WEB-26<br/>Web rebuild"]
    WEB_27["WEB-27<br/>Web rebuild"]
    WEB_28["WEB-28<br/>Web rebuild"]
    WEB_26 --> WEB_27
    WEB_27 --> WEB_28
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    WEB_02["WEB-02<br/>Notification categories"]
    CRM_03 --> WEB_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_03 built
```

```mermaid
flowchart LR
    CRM_12["CRM-12<br/>Overview cards from..."]
    WEB_15["WEB-15<br/>Overviews per role"]
    CRM_12 --> WEB_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_12 built
```

```mermaid
flowchart LR
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    WEB_21["WEB-21<br/>Carrier registration per..."]
    TEL_04 --> WEB_21
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_05["LAW-05<br/>The separate agreement..."]
    WEB_24["WEB-24<br/>Shared learning agreement..."]
    LAW_05 --> WEB_24
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    DAT_12["DAT-12<br/>Exact locations and..."]
    WEB_34["WEB-34<br/>Drawing an area on the..."]
    DAT_12 --> WEB_34
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_05["INF-05<br/>The ClamAV container for..."]
    WEB_20["WEB-20<br/>Files on leads"]
    INF_05 --> WEB_20
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class WEB_20 built
```

```mermaid
flowchart LR
    QA_01["QA-01<br/>Learn the CRM as each..."]
    WEB_38["WEB-38<br/>Fix one screen problem..."]
    QA_01 --> WEB_38
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Web screens](../in-depth/web-frontend.md).

---

## Data and imports at a glance

**8 not built, 5 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 4 of 13 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Data and imports
    "Not built" : 8
    "Built, to review" : 5
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 5
    bar [1, 3, 1, 0, 0, 0, 3]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DAT-11 Skip tracing on the server services/skip-tracing. Built
    DAT-08 The import path
    DAT-09 Skip tracing on the computer
    DAT-10 The learning store learning
    DAT-07 Package the skip engine for the desktop app as a sidecar. Reviewed 2026-12-10
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#9333EA', 'pie3': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 4
    "Reem" : 3
    "Nadra" : 1
```

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DAT-04 Skip tracing and its use counted in budgets
      DAT-05 The learning store's switch-on, once the legal checklist is done
      DAT-12 Exact locations and 'leads near here' on the server
      DAT-13 Finding new numbers for an owner. Must not be advertised until it is built
    Reem
      DAT-02 Turn on the CRM's import check P-5
      DAT-03 US-only phone numbers at import
      DAT-06 Business numbers for Mohammed and JooJoo
    Nadra
      DAT-01 Learn the import path end to end
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    DAT_01["DAT-01<br/>Learn the import path end..."]
    DAT_02["DAT-02<br/>Turn on the CRM's import..."]
    DAT_03["DAT-03<br/>US-only phone numbers at..."]
    DAT_01 --> DAT_02
    DAT_01 --> DAT_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_17["LAW-17<br/>The learning store's..."]
    DAT_05["DAT-05<br/>The learning store's..."]
    DAT_10["DAT-10<br/>The learning store"]
    LAW_17 --> DAT_05
    LAW_17 --> DAT_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class DAT_10 built
```

```mermaid
flowchart LR
    CRM_07["CRM-07<br/>Skip tracing use counted..."]
    DAT_04["DAT-04<br/>Skip tracing and its use..."]
    CRM_07 --> DAT_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_07 built
```

```mermaid
flowchart LR
    INF_02["INF-02<br/>Set up the daily..."]
    DAT_06["DAT-06<br/>Business numbers for..."]
    INF_02 --> DAT_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Data and imports](../in-depth/data.md).

---

## AI and connections at a glance

**12 not built, 7 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 6 of 19 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title AI and connections
    "Not built" : 12
    "Built, to review" : 7
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 6
    bar [1, 4, 2, 0, 1, 0, 4]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    AI-11 Live captions and suggestions on calls, with signals that pre-select the wrap-up Reviewed
    AI-12 Lead summaries, drafted texts and emails, and 'How do I...'
    AI-13 The website helper chat
    AI-14 AI assistants connect at mcp.callerwhale.com
    AI-02 Connector skeleton
    AI-16 Drafted replies in support conversations, never sent by themselves Reviewed 2026-12-11
    AI-19 Translated captions, on our own server
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Ahmed" : 11
    "Mohammed" : 1
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Ahmed
      AI-01 The decisions the AI connections plan asks for, prepared as options
      AI-03 CRM data for the connector: leads, notes, callbacks, tasks
      AI-04 Outside tools, ClickUp first
      AI-05 Limits per connection, owners' audit page, alerts, a kill switch per scope
      AI-07 A test set for the assistant
      AI-08 The assistant's prompts kept in the repository, each change checked against AI-07
      AI-09 The MCP tools' names, descriptions and inputs, written so an AI picks the right one
      AI-10 The cost of each assistant answer
      AI-15 AI campaigns: a message per lead, sent in steps, replies read scaffolds/ai-campaigns
      AI-17 Our captions server runs in production
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Ahmed
      AI-18 More accurate captions, all on our own server
    Mohammed
      AI-06 The AI's price, and the shared-learning discount's final size
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    AI_02["AI-02<br/>Connector skeleton"]
    AI_03["AI-03<br/>CRM data for the connector"]
    AI_04["AI-04<br/>Outside tools"]
    AI_05["AI-05<br/>Limits per connection"]
    AI_09["AI-09<br/>The MCP tools' names"]
    AI_02 --> AI_03
    AI_03 --> AI_04
    AI_04 --> AI_05
    AI_02 --> AI_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_02 built
```

```mermaid
flowchart LR
    AI_01["AI-01<br/>The decisions the AI..."]
    AI_02["AI-02<br/>Connector skeleton"]
    AI_01 --> AI_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_02 built
```

```mermaid
flowchart LR
    AI_11["AI-11<br/>Live captions and..."]
    AI_17["AI-17<br/>Our captions server runs..."]
    AI_18["AI-18<br/>More accurate captions"]
    AI_19["AI-19<br/>Translated captions"]
    AI_11 --> AI_17
    AI_11 --> AI_18
    AI_11 --> AI_19
    AI_18 --> AI_19
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_11,AI_19 built
```

```mermaid
flowchart LR
    AI_07["AI-07<br/>A test set for the..."]
    AI_08["AI-08<br/>The assistant's prompts..."]
    AI_10["AI-10<br/>The cost of each..."]
    AI_07 --> AI_08
    AI_07 --> AI_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_08["BIZ-08<br/>Final prices per tier"]
    AI_06["AI-06<br/>The AI's price"]
    BIZ_08 --> AI_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_18["LAW-18<br/>Campaigns (email and text)"]
    AI_15["AI-15<br/>AI campaigns"]
    LAW_18 --> AI_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [AI and connections](../in-depth/ai-and-connections.md).

---

## Security at a glance

**13 not built, 3 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 16 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Security
    "Not built" : 13
    "Built, to review" : 3
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 9
    bar [3, 1, 0, 2, 7, 0, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    SEC-13 The gateway's shield
    SEC-14 Each agency sees only its own data, enforced by the database on every request
    SEC-09 The web apps ship no source maps in production, and their code is minified
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#4F46E5', 'pie2': '#0D9488'}}}%%
pie showData
    title Left, by owner
    "Joe" : 12
    "Ahmed" : 1
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Joe
      SEC-01 Read the security setup
      SEC-02 Dismiss the withdrawn advisory on GitHub, with the reason
      SEC-04 The monthly update review Dependabot, written down each month
      SEC-05 The yearly secret change, tried once now on one service to prove the procedure
      SEC-06 Choose and book the outside security test before opening, with what it must cover
      SEC-07 The breach procedure walked through once as a drill
      SEC-08 The glib fix with the desktop upgrade
      SEC-10 Limits against scraping
      SEC-11 The desktop app
      SEC-12 Who can read the repository
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Joe
      SEC-15 Review what is new and powerful
      SEC-16 Decide on the server addresses and security test notes in the public old docs
    Ahmed
      SEC-03 Review the dialer before it leaves simulate mode
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    SEC_01["SEC-01<br/>Read the security setup"]
    SEC_03["SEC-03<br/>Review the dialer before..."]
    SEC_06["SEC-06<br/>Choose and book the..."]
    SEC_10["SEC-10<br/>Limits against scraping"]
    SEC_01 --> SEC_03
    SEC_01 --> SEC_06
    SEC_01 --> SEC_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_15["LAW-15<br/>The breach procedure"]
    SEC_07["SEC-07<br/>The breach procedure..."]
    LAW_15 --> SEC_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_19["LAW-19<br/>An end-user licence..."]
    SEC_11["SEC-11<br/>The desktop app"]
    LAW_19 --> SEC_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Security](../in-depth/security.md).

---

## Infrastructure at a glance

**18 not built, 9 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 27 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Infrastructure
    "Not built" : 18
    "Built, to review" : 9
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 12
    bar [2, 10, 2, 1, 1, 1, 1]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    INF-15 Safety and protection
    INF-16 Images built in CI on main
    INF-17 Coolify runs every service from its image, pinned by digest, deployed after approval
    INF-18 npm workspaces and @callerwhale/ packages
    INF-19 The engine in engines/skip-engine
    INF-12 Production branches
    INF-13 CI with the required CI summary check on every pull request
    INF-14 Monitoring in Grafana, behind its own sign-in check grafana-proxy
    INF-25 The monitoring screens' numbers
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#D97706', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Magdy" : 16
    "Mohammed" : 2
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-20 The engine gets its own pyproject.toml and lock file
      INF-21 Billing stops restarting: the short core-api= token leaves BILLING_TOKENS
      INF-23 Delete the old build caches and leftovers
      INF-24 The provisioning service: its plan is reserved, nothing is built
      INF-01 Learn the setup: production branches, the image swap, each Coolify app
      INF-02 Set up the daily off-server backups of every database in Coolify, kept 30 days
      INF-03 The first restore test, then once a month
      INF-04 Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana
      INF-05 The ClamAV container for scanning files on leads
      INF-06 Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-07 Google Cloud app for calendars, and Google's verification of it
      INF-08 Delete the two old stopped Coolify apps
      INF-09 Tune alert lines with real traffic
      INF-10 Set the agent, assistant and billing settings in Coolify
      INF-11 A runbook for the on-call person: what each alert means and the first thing to do
      INF-26 Set the tokens for heartbeats and monitoring
    Mohammed
      INF-22 Decide whether to retire the three production branches that are left
      INF-27 Finish the owner settings for calling from the CRM and the invitation card
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_02["BIZ-02<br/>Register the US company..."]
    INF_06["INF-06<br/>Amazon SES"]
    INF_07["INF-07<br/>Google Cloud app for..."]
    BIZ_02 --> INF_06
    BIZ_02 --> INF_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_22["INF-22<br/>Decide whether to retire..."]
    INF_23["INF-23<br/>Delete the old build..."]
    INF_22 --> INF_23
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_02["INF-02<br/>Set up the daily..."]
    INF_03["INF-03<br/>The first restore test"]
    INF_02 --> INF_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_05["TEL-05<br/>Move the dialer from..."]
    INF_09["INF-09<br/>Tune alert lines with..."]
    TEL_05 --> INF_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_04["INF-04<br/>Set up ntfy and the two..."]
    INF_11["INF-11<br/>A runbook for the on-call..."]
    INF_04 --> INF_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_16["INF-16<br/>Images built in CI on main"]
    INF_17["INF-17<br/>Coolify runs every..."]
    INF_16 --> INF_17
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class INF_16,INF_17 built
```

Every task with its details and who has it: [Infrastructure](../in-depth/infrastructure.md).

---

## Mobile and desktop at a glance

**7 not built, 1 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 8 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Mobile and desktop
    "Not built" : 7
    "Built, to review" : 1
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 5
    bar [3, 1, 0, 1, 0, 0, 2]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DSK-03 The desktop app wraps the CRM screens and runs the skip tracing engine
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#EA580C', 'pie2': '#9333EA', 'pie3': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Geeha" : 3
    "Reem" : 3
    "Mohammed" : 1
```

### Left

```mermaid
mindmap
  root((Left))
    Geeha
      MOB-01 Learn Flutter on a small prototype screen of the CRM
      MOB-02 Decide the mobile app's first scope for example: leads, callbacks, calls on the go
      MOB-04 Build the mobile app: calls, texts and follow-ups away from the desk
    Reem
      DSK-01 Upgrade the desktop app's glib dependency still 0.18.5; Tauri is on version 2
      DSK-02 The older desktop app apps/lists-desktop: keep or archive
      DSK-04 The desktop app on Mac
    Mohammed
      MOB-03 Decide whether the desktop app stays or the mobile app takes its place
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    MOB_01["MOB-01<br/>Learn Flutter on a small..."]
    MOB_02["MOB-02<br/>Decide the mobile app's..."]
    MOB_03["MOB-03<br/>Decide whether the..."]
    MOB_04["MOB-04<br/>Build the mobile app"]
    MOB_01 --> MOB_02
    MOB_02 --> MOB_03
    MOB_02 --> MOB_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Mobile and desktop](../in-depth/mobile-and-desktop.md).

---

## Testing at a glance

**8 not built, 0 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 8 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Testing
    "Not built" : 8
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 5
    bar [3, 0, 0, 1, 3, 1, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#9333EA', 'pie2': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Reem" : 7
    "Nadra" : 1
```

### Left

```mermaid
mindmap
  root((Left))
    Reem
      QA-01 Learn the CRM as each role sees it
      QA-02 Run every check by hand on the current build and report what fails
      QA-03 A bug report template
      QA-04 Write the checks for each new screen as it is built WEB tasks
      QA-05 The release sign-off: the list that must pass before Mohammed approves a release
      QA-06 First automated browser tests for sign-in and the main CRM pages
      QA-07 Go through everything in to review by hand, as each role, and write down what fails
    Nadra
      QA-08 Set up the project on your own computer
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    QA_01["QA-01<br/>Learn the CRM as each..."]
    QA_02["QA-02<br/>Run every check by hand..."]
    QA_05["QA-05<br/>The release sign-off"]
    QA_06["QA-06<br/>First automated browser..."]
    QA_01 --> QA_02
    QA_02 --> QA_05
    QA_02 --> QA_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    QA_03["QA-03<br/>A bug report template"]
    QA_04["QA-04<br/>Write the checks for each..."]
    QA_03 --> QA_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Testing](../in-depth/testing.md).

---

## Tech research at a glance

**2 not built, 0 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 2 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Tech research
    "Not built" : 2
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 3
    bar [1, 0, 0, 1, 0, 0, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      RES-01 Research the Telnyx setup as it runs today
      RES-02 Research the official area code and time zone list and check our table against it
```

Every task with its details and who has it: [Tech research](../in-depth/tech-research.md).
