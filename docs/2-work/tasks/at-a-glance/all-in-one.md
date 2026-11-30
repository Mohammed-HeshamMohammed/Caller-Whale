# Caller Whale: tasks at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [tasks-at-a-glance.pdf](../../../pdf-library/tasks/at-a-glance/tasks-at-a-glance.pdf).

## Contents

- [All the tasks at a glance](#all-the-tasks-at-a-glance)
- [CRM backend at a glance](#crm-backend-at-a-glance)
- [Calls and texts at a glance](#calls-and-texts-at-a-glance)
- [Web screens at a glance](#web-screens-at-a-glance)
- [Data and imports at a glance](#data-and-imports-at-a-glance)
- [AI and connections at a glance](#ai-and-connections-at-a-glance)
- [Security at a glance](#security-at-a-glance)
- [Infrastructure at a glance](#infrastructure-at-a-glance)
- [Mobile and desktop at a glance](#mobile-and-desktop-at-a-glance)
- [Testing at a glance](#testing-at-a-glance)
- [Product specs at a glance](#product-specs-at-a-glance)
- [Legal and compliance at a glance](#legal-and-compliance-at-a-glance)
- [Company and business at a glance](#company-and-business-at-a-glance)
- [Docs at a glance](#docs-at-a-glance)

---

## All the tasks at a glance

**165 not built, 57 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Every task
    "Not built" : 165
    "Built, to review" : 57
```

### Tasks not built, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [19, 18, 29, 9, 10, 11, 11, 7, 6, 6, 22, 16, 1]
```

### Tasks built, waiting for work and review, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#0D9488'}}}}%%
xychart-beta
    title "Built, to review"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [20, 9, 5, 4, 5, 3, 3, 1, 0, 0, 0, 0, 7]
```

### Tasks not built, by owner

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks not built, by owner"
    x-axis ["Mohammed", "Ahmed", "Magdy", "Reem", "Rana", "JooJoo", "Geeha", "Joe"]
    y-axis "Tasks" 0 --> 49
    bar [42, 13, 14, 44, 33, 6, 3, 10]
```

### Each person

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

### Each area

| Area | Not built | Built, to review | At a glance | In depth |
| --- | --- | --- | --- | --- |
| CRM backend | 19 | 20 | [at a glance](crm-backend.md) | [in depth](../in-depth/crm-backend.md) |
| Calls and texts | 18 | 9 | [at a glance](calls-and-texts.md) | [in depth](../in-depth/calls-and-texts.md) |
| Web screens | 29 | 5 | [at a glance](web-frontend.md) | [in depth](../in-depth/web-frontend.md) |
| Data and imports | 9 | 4 | [at a glance](data.md) | [in depth](../in-depth/data.md) |
| AI and connections | 10 | 5 | [at a glance](ai-and-connections.md) | [in depth](../in-depth/ai-and-connections.md) |
| Security | 11 | 3 | [at a glance](security.md) | [in depth](../in-depth/security.md) |
| Infrastructure | 11 | 3 | [at a glance](infrastructure.md) | [in depth](../in-depth/infrastructure.md) |
| Mobile and desktop | 7 | 1 | [at a glance](mobile-and-desktop.md) | [in depth](../in-depth/mobile-and-desktop.md) |
| Testing | 6 | 0 | [at a glance](testing.md) | [in depth](../in-depth/testing.md) |
| Product specs | 6 | 0 | [at a glance](product-specs.md) | [in depth](../in-depth/product-specs.md) |
| Legal and compliance | 22 | 0 | [at a glance](legal.md) | [in depth](../in-depth/legal.md) |
| Company and business | 16 | 0 | [at a glance](business.md) | [in depth](../in-depth/business.md) |
| Docs | 1 | 7 | [at a glance](docs.md) | [in depth](../in-depth/docs.md) |

---

## CRM backend at a glance

**19 not built, 20 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title CRM backend
    "Built, to review" : 20
    "Not built" : 19
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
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
    CRM-08 Booking through the calendar counts once for commission
    CRM-09 A removed person's calendar events move when their work is handed on
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      CRM-01 Personal chats
      CRM-02 Message requests, block, report 90-day copies and limits
      CRM-03 Notification categories, Read and Unread, per-category settings server side
      CRM-04 The daily email during a plan's grace period
      CRM-05 Deleting a closed agency's data after 30 days
      CRM-06 Clients
      CRM-07 Skip tracing use counted in budgets
      CRM-10 Email: the agency's own wait time, HTML email, bounces and complaints feeding the rates
      CRM-11 Unusual-access alerts sent to the owner and admins as a notification
      CRM-12 Overview cards from billing, auth and the dialer put together on the dashboard
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      CRM-13 Notice to the team's leads when a website-form lead arrives
      CRM-14 Notice to the receiving owner when a lead is sent from another agency
      CRM-15 The apps send idle_seconds and on_call with each refresh
      CRM-16 Turn on the teams_v2 switch for a first agency and watch it
      CRM-17 Using the shared learning figures in the AI's suggestions
      CRM-36 Call lists, mail lists and report files as PDF scaffolds/exports
      CRM-37 A whole workspace download
      CRM-38 A recycle bin for deleted lists
      CRM-39 Texts, push and in-app notifications from the notification service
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
    CRM_15["CRM-15<br/>The apps send..."]
    CRM_03 --> CRM_04
    CRM_03 --> CRM_11
    CRM_03 --> CRM_13
    CRM_03 --> CRM_14
    CRM_03 --> CRM_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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
```

```mermaid
flowchart LR
    LAW_12["LAW-12<br/>Retention periods"]
    CRM_05["CRM-05<br/>Deleting a closed..."]
    LAW_12 --> CRM_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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

Every task with its details and who has it: [CRM backend](../in-depth/crm-backend.md).

---

## Calls and texts at a glance

**18 not built, 9 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488', 'pie3': '#D97706'}}}%%
pie showData
    title Calls and texts
    "Not built" : 17
    "Built, to review" : 9
    "Being worked on" : 1
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    TEL-16 Click to call and auto dialing, tried with the simulator
    TEL-17 Machine detection, voicemail drops and recording with its spoken notice
    TEL-18 Listen, whisper, take over and transfer
    TEL-19 Incoming calls: the lead's agent, then free agents, then team leads, then voicemail
    TEL-20 Texts
    TEL-21 Consent to text, contact hours, carrier registration and texting standing
    TEL-22 Budgets: every call and text checked with billing before it goes and charged after
    TEL-23 Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts
    TEL-24 The built-in Telnyx simulator, with the scenario tests every call plays
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#DB2777', 'pie3': '#0D9488', 'pie4': '#9333EA'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 8
    "Rana" : 6
    "Ahmed" : 2
    "Reem" : 2
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      TEL-05 Move the dialer from simulate mode to real calls, one test agency first
      TEL-06 Split traffic from dialer-sms onto the six telnyx- containers
      TEL-07 Each lead's own time zone for calling hours and scheduled texts
      TEL-08 Number checks and number health
      TEL-11 Budgets for bulk texts
      TEL-25 Several lines at once, keeping dropped calls under 3%
      TEL-26 A second carrier Twilio; the place for it is kept in the code
      TEL-27 Texts with leads in the Inbox, beside the team's chats
    Rana
      TEL-01 Learn the Telnyx setup as it runs today
      TEL-02 Open the real Telnyx account in the company's name and start 10DLC brand registration
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Rana
      TEL-03 Decide who registers with the carriers
      TEL-04 10DLC campaign per agency, with the lawyer's wording
      TEL-10 Tune complaint and opt-out rate limits with real traffic
      TEL-12 Opt-out and consent rules for texts
    Ahmed
      TEL-09 Captions on incoming calls; the agent's own words in captions; Spanish
      TEL-13 The AI reading replies and captions for opt-outs today: word rules
    Reem
      TEL-14 Test the microphone and browser calling inside the desktop app's window
      TEL-15 Wire the CRM's Calls screen to the dialer, so a click calls through it - Ahmed, in review
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_02["BIZ-02<br/>Register the US company..."]
    TEL_02["TEL-02<br/>Open the real Telnyx..."]
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    TEL_05["TEL-05<br/>Move the dialer from..."]
    SEC_03["SEC-03<br/>Review the dialer before..."]
    TEL_06["TEL-06<br/>Split traffic from..."]
    TEL_10["TEL-10<br/>Tune complaint and..."]
    TEL_25["TEL-25<br/>Several lines at once"]
    TEL_26["TEL-26<br/>A second carrier (Twilio)"]
    BIZ_02 --> TEL_02
    TEL_02 --> TEL_04
    LAW_10 --> TEL_04
    TEL_02 --> TEL_05
    SEC_03 --> TEL_05
    TEL_05 --> TEL_06
    TEL_05 --> TEL_10
    TEL_05 --> TEL_25
    TEL_05 --> TEL_26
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

**29 not built, 5 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Web screens
    "Not built" : 29
    "Built, to review" : 5
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    WEB-29 The CRM's screens, the same in the desktop and web apps
    WEB-30 The website: home and product pages, sign-in, account page, Dashboard, staff dashboard
    WEB-31 The leads map in the apps, with pins, the list in view and grouping
    WEB-32 The sample workspace: the desktop app with made-up leads and no server, for demos
    WEB-20 Files on leads
```

### Left (1 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-01 Inbox switch, new-chat search, requests and block screens
      WEB-02 Notification categories, Read and Unread tabs, per-category settings
      WEB-03 The team switch in the CRM for agents in several teams
      WEB-04 Lead threads: the CRM's screen for texts with a lead, takeover and reassignment
      WEB-05 Handing on a callback to someone else
      WEB-06 Budgets and requests to raise them
      WEB-07 Clients' screens and the client's own view
      WEB-08 Do-not-call screens for agencies and staff
      WEB-09 Scripts, call review and the assistant's screens
      WEB-10 Commission screen
```

### Left (2 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-11 Closers' availability and booking in the CRM, and the closer joining the call
      WEB-12 Email screens for agency and client sending domains
      WEB-13 The call button that dials through the dialer, and the export and access screens
      WEB-14 First setup for a new agency, with its checklist, and the walk-through per role
      WEB-15 Overviews per role
      WEB-16 Keys for outside tools and outgoing events
      WEB-17 The CRM's outage banner, from the same status as the website
      WEB-18 Website forms per client
      WEB-19 Sending a lead to another agency
      WEB-21 Carrier registration per agency
```

### Left (3 of 3)

```mermaid
mindmap
  root((Left))
    Reem
      WEB-22 Feedback button and 'What's new' inside the CRM the website's Dashboard has both
      WEB-23 Data requests from leads
      WEB-24 Shared learning agreement screens
      WEB-25 Staff screen for incidents and notices
      WEB-26 Web rebuild: baseline inventory of every page, section and route keep, improve or remake
      WEB-27 Web rebuild: full home, sign-in and Dashboard layouts in both themes and sizes
      WEB-28 Web rebuild: public pages, account pages, Dashboard pages, in the plan's order
      WEB-33 Chat search, attachments and announcements in the Inbox
      WEB-34 Drawing an area on the map and turning it into a call list
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    CRM_01["CRM-01<br/>Personal chats"]
    WEB_01["WEB-01<br/>Inbox switch"]
    CRM_02["CRM-02<br/>Message requests"]
    WEB_33["WEB-33<br/>Chat search"]
    CRM_01 --> WEB_01
    CRM_02 --> WEB_01
    CRM_01 --> WEB_33
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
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

Every task with its details and who has it: [Web screens](../in-depth/web-frontend.md).

---

## Data and imports at a glance

**9 not built, 4 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Data and imports
    "Not built" : 9
    "Built, to review" : 4
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DAT-08 The import path
    DAT-09 Skip tracing on the computer
    DAT-10 The learning store learning: keyed hashes and shapes only, off by default
    DAT-07 Package the skip engine for the desktop app as a sidecar
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#9333EA'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 5
    "Reem" : 4
```

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DAT-04 Skip tracing and its use counted in budgets
      DAT-05 The learning store's switch-on, once the legal checklist is done
      DAT-11 Skip tracing on the server scaffolds/skip-tracing
      DAT-12 Exact locations and 'leads near here' on the server scaffolds/leads-map
      DAT-13 Finding new numbers for an owner. Must not be advertised until it is built
    Reem
      DAT-01 Learn the import path end to end
      DAT-02 Turn on the CRM's import check P-5
      DAT-03 US-only phone numbers at import
      DAT-06 Business numbers for Mohammed and JooJoo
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

**10 not built, 5 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title AI and connections
    "Not built" : 10
    "Built, to review" : 5
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    AI-11 Live captions and suggestions on calls, with signals that pre-select the wrap-up
    AI-12 Lead summaries, drafted texts and emails, and 'How do I...' assistant
    AI-13 The website helper chat: a written script first, then an AI that never states a price
    AI-14 AI assistants connect at mcp.callerwhale.com
    AI-02 Connector skeleton
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Ahmed" : 9
    "Mohammed" : 1
```

### Left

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
    AI_01["AI-01<br/>The decisions the AI..."]
    AI_02 --> AI_03
    AI_03 --> AI_04
    AI_04 --> AI_05
    AI_02 --> AI_09
    AI_01 --> AI_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_02 built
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

**11 not built, 3 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Security
    "Not built" : 11
    "Built, to review" : 3
```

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
    "Joe" : 10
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

**11 not built, 3 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Infrastructure
    "Not built" : 11
    "Built, to review" : 3
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    INF-12 Production branches and the publish tool, refreshed after every merge to main
    INF-13 CI with the required CI summary check on every pull request
    INF-14 Monitoring in Grafana, behind its own sign-in check grafana-proxy
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-01 Learn the setup: production branches, the image swap, each Coolify app
      INF-02 Set up the daily off-server backups of every database in Coolify, kept 30 days
      INF-03 The first restore test, then once a month
      INF-04 Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana
      INF-05 The ClamAV container for scanning files on leads
      INF-06 Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic
      INF-07 Google Cloud app for calendars, and Google's verification of it
      INF-08 Delete the two old stopped Coolify apps
      INF-09 Tune alert lines with real traffic
      INF-10 Set the agent, assistant and billing settings in Coolify
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-11 A runbook for the on-call person: what each alert means and the first thing to do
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

Every task with its details and who has it: [Infrastructure](../in-depth/infrastructure.md).

---

## Mobile and desktop at a glance

**7 not built, 1 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Mobile and desktop
    "Not built" : 7
    "Built, to review" : 1
```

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

**6 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Testing
    "Not built" : 6
```

### Left

```mermaid
mindmap
  root((Left))
    Reem
      QA-01 Learn the CRM as each role sees it owner, team lead, agent, client using a test agency
      QA-02 Run every check by hand on the current build and report what fails
      QA-03 A bug report template
      QA-04 Write the checks for each new screen as it is built WEB tasks
      QA-05 The release sign-off: the list that must pass before Mohammed approves a release
      QA-06 First automated browser tests for sign-in and the main CRM pages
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

## Product specs at a glance

**6 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Product specs
    "Not built" : 6
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#DB2777', 'pie2': '#0D9488'}}}%%
pie showData
    title Left, by owner
    "Rana" : 5
    "Ahmed" : 1
```

### Left

```mermaid
mindmap
  root((Left))
    Rana
      SPEC-01 Read contracts/api-v1.yaml and contracts/events.md against the running gateway
      SPEC-02 A spec template
      SPEC-03 Specs for the next web screens Reem builds, one per screen, from the web rebuild
      SPEC-04 Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request
      SPEC-05 The product numbers
    Ahmed
      SPEC-06 Learn enough Go to read the assistant and mcp services and change their prompts and tool...
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    SPEC_02["SPEC-02<br/>A spec template"]
    SPEC_03["SPEC-03<br/>Specs for the next web..."]
    SPEC_02 --> SPEC_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    SPEC_01["SPEC-01<br/>Read..."]
    SPEC_04["SPEC-04<br/>Every new endpoint added..."]
    SPEC_01 --> SPEC_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Product specs](../in-depth/product-specs.md).

---

## Legal and compliance at a glance

**22 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Legal and compliance
    "Not built" : 22
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#DB2777', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Rana" : 21
    "Mohammed" : 1
```

### Left (1 of 3)

```mermaid
mindmap
  root((Left))
    Rana
      LAW-01 Shortlist US lawyers who know TCPA, texting and privacy, with prices
      LAW-02 Send the lawyer the question list, grouped and with the research behind each
      LAW-03 Terms of service and privacy policy, covering personal chats, reports and shared learning
      LAW-04 The data processing agreement owners accept at setup
      LAW-05 The separate agreement and notice for shared AI learning
      LAW-06 Recording and joining-a-call notices, by state
      LAW-07 Consent line on website forms
      LAW-08 Consent before passing a lead to another agency
      LAW-09 The opt-out word list for texts, and what counts as an opt-out
      LAW-10 10DLC campaign wording what the texts are for, sample messages, opt-in
```

### Left (2 of 3)

```mermaid
mindmap
  root((Left))
    Rana
      LAW-11 What is sent to a person who asks for their data
      LAW-12 Retention periods: messages, recordings, records, stale leads, closed agencies
      LAW-13 A client leaving an agency: what happens to their leads
      LAW-14 Registry checks do not call through each agency's own access, and their cost
      LAW-15 The breach procedure: the lawyer's part
      LAW-16 Name the server's country in the terms
      LAW-17 The learning store's switch-on checklist, checked item by item
      LAW-18 Campaigns email and text: which states' rules apply and what they cost, kept current
      LAW-19 An end-user licence agreement EULA for the desktop app
      LAW-20 Strengthen section 6 of the terms
```

### Left (3 of 3)

```mermaid
mindmap
  root((Left))
    Rana
      LAW-21 Register the Caller Whale name and logo as a US trademark
    Mohammed
      LAW-22 Everyone on the team signs an agreement that the code and work belong to the company
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    LAW_01["LAW-01<br/>Shortlist US lawyers who..."]
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_03["LAW-03<br/>Terms of service and..."]
    LAW_04["LAW-04<br/>The data processing..."]
    LAW_05["LAW-05<br/>The separate agreement..."]
    LAW_06["LAW-06<br/>Recording and..."]
    LAW_07["LAW-07<br/>Consent line on website..."]
    LAW_08["LAW-08<br/>Consent before passing a..."]
    LAW_09["LAW-09<br/>The opt-out word list for..."]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    LAW_11["LAW-11<br/>What is sent to a person..."]
    LAW_01 --> LAW_02
    LAW_02 --> LAW_03
    LAW_02 --> LAW_04
    LAW_02 --> LAW_05
    LAW_02 --> LAW_06
    LAW_02 --> LAW_07
    LAW_02 --> LAW_08
    LAW_02 --> LAW_09
    LAW_02 --> LAW_10
    LAW_02 --> LAW_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_12["LAW-12<br/>Retention periods"]
    LAW_13["LAW-13<br/>A client leaving an agency"]
    LAW_14["LAW-14<br/>Registry checks"]
    LAW_15["LAW-15<br/>The breach procedure"]
    LAW_03["LAW-03<br/>Terms of service and..."]
    LAW_16["LAW-16<br/>Name the server's country..."]
    LAW_05["LAW-05<br/>The separate agreement..."]
    LAW_17["LAW-17<br/>The learning store's..."]
    LAW_19["LAW-19<br/>An end-user licence..."]
    LAW_20["LAW-20<br/>Strengthen section 6 of..."]
    LAW_01["LAW-01<br/>Shortlist US lawyers who..."]
    LAW_21["LAW-21<br/>Register the Caller Whale..."]
    LAW_22["LAW-22<br/>Everyone on the team..."]
    LAW_02 --> LAW_12
    LAW_02 --> LAW_13
    LAW_02 --> LAW_14
    LAW_02 --> LAW_15
    LAW_03 --> LAW_16
    LAW_05 --> LAW_17
    LAW_02 --> LAW_19
    LAW_02 --> LAW_20
    LAW_01 --> LAW_21
    LAW_01 --> LAW_22
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Legal and compliance](../in-depth/legal.md).

---

## Company and business at a glance

**16 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Company and business
    "Not built" : 16
```

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A', 'pie3': '#D97706', 'pie4': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 6
    "JooJoo" : 6
    "Magdy" : 3
    "Rana" : 1
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    JooJoo
      BIZ-08 Final prices per tier: what each tier holds and the margin on each feature
      BIZ-09 List of 30 real-estate agencies or wholesalers to approach first
      BIZ-10 Beta programme
      BIZ-11 Demo script and a demo agency with sample data
      BIZ-12 Support routine: where questions arrive, who answers, how fast
      BIZ-14 Social accounts and the brand's voice for posts
    Mohammed
      BIZ-02 Register the US company and get its EIN
      BIZ-03 Open the company's bank account
      BIZ-04 Find an accountant for US taxes and bookkeeping
      BIZ-05 Monthly budget
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      BIZ-06 Set the spending limit Magdy may approve without Mohammed
      BIZ-07 Paddle seller account live and Stripe account, in the company's name
    Magdy
      BIZ-13 Team onboarding pack: what Caller Whale is, the repo, the docs, who to ask
      BIZ-15 Weekly meeting and status format between Mohammed and Magdy
      BIZ-16 Hiring: the profile of a Go developer to help with the backend
    Rana
      BIZ-01 Research how to register the company in the US
```

### What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    BIZ_01["BIZ-01<br/>Research how to register..."]
    BIZ_02["BIZ-02<br/>Register the US company..."]
    BIZ_03["BIZ-03<br/>Open the company's bank..."]
    BIZ_04["BIZ-04<br/>Find an accountant for US..."]
    BIZ_07["BIZ-07<br/>Paddle seller account"]
    BIZ_01 --> BIZ_02
    BIZ_02 --> BIZ_03
    BIZ_02 --> BIZ_04
    BIZ_02 --> BIZ_07
    BIZ_03 --> BIZ_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_05["BIZ-05<br/>Monthly budget"]
    BIZ_06["BIZ-06<br/>Set the spending limit..."]
    BIZ_08["BIZ-08<br/>Final prices per tier"]
    BIZ_10["BIZ-10<br/>Beta programme"]
    BIZ_05 --> BIZ_06
    BIZ_05 --> BIZ_08
    BIZ_08 --> BIZ_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Company and business](../in-depth/business.md).

---

## Docs at a glance

**1 not built, 7 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Docs
    "Built, to review" : 7
    "Not built" : 1
```

### Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DOC-01 The at-a-glance product pages, pictures first, with a PDF each and all in one
    DOC-02 The in-depth product pages
    DOC-03 Flow charts, at a glance and in depth, each with a PDF and all in one
    DOC-04 The PDF tool: colours by meaning, diagrams drawn large enough to read
    DOC-05 Every page says plainly that nothing is finished yet, and no page carries a creation date
    DOC-07 Tasks, at a glance and in depth, with a PDF each and all in one
    DOC-08 Every task checked against the code
```

### Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DOC-06 Keep every page true to the code
```

Every task with its details and who has it: [Docs](../in-depth/docs.md).
