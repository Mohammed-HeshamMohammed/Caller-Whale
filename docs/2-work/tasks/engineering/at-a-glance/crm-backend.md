# CRM backend at a glance

**10 not built, 38 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title CRM backend
    "Built, to review" : 38
    "Not built" : 10
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 7
    bar [0, 4, 0, 1, 1, 0, 5]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    CRM-01 Personal chats
    CRM-02 Message requests, block, report 90-day copies and limits
    CRM-03 Notification categories, Read and Unread, per-category settings server side
    CRM-04 The daily email during a plan's grace period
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
    CRM-40 Goals per agency, team and person, with each person's progress
    CRM-41 QA scorecards: calls scored against a checklist with points
    CRM-42 Shifts, attendance and timesheets, counted from each person's status
    CRM-43 Staff stops and caps per agency
    CRM-44 Invitation links that give the access
    CRM-45 Access history, access that ends on a date, invite requests, the access check-up
    CRM-46 Staff roles Support and Viewer
    CRM-47 The staff dashboard's server
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      CRM-05 Deleting a closed agency's data after 30 days - , dry run
      CRM-14 Notice to the receiving owner when a lead is sent from another agency
      CRM-15 The apps send idle_seconds and on_call with each refresh
      CRM-16 Turn on the teams_v2 switch for a first agency and watch it
      CRM-17 Using the shared learning figures in the AI's suggestions
      CRM-36 Call lists, mail lists and report files as PDF scaffolds/exports
      CRM-37 A whole workspace download
      CRM-38 A recycle bin for deleted lists
      CRM-39 Texts, push and in-app notifications from the notification service
      CRM-48 What the staff dashboard still leaves to build, each part once what it waits for is there
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Mohammed
      CRM-49 Decide whether call reviews
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    CRM_04["CRM-04<br/>The daily email during a..."]
    CRM_14["CRM-14<br/>Notice to the receiving..."]
    CRM_15["CRM-15<br/>The apps send..."]
    CRM_11["CRM-11<br/>Unusual-access alerts..."]
    CRM_03 --> CRM_04
    CRM_03 --> CRM_14
    CRM_03 --> CRM_15
    CRM_03 --> CRM_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_03,CRM_04,CRM_11 built
```

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    CRM_13["CRM-13<br/>Notice to the team's..."]
    CRM_03 --> CRM_13
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CRM_03,CRM_13 built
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

Every task with its details and who has it: [CRM backend](../in-depth/crm-backend.md).
