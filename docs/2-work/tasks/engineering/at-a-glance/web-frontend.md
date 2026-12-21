# Web screens at a glance

**28 not built, 10 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 38 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Web screens
    "Not built" : 28
    "Built, to review" : 10
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 29
    bar [1, 0, 0, 27, 0, 0, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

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

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#9333EA', 'pie2': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Reem" : 27
    "Nadra" : 1
```

## Left (1 of 3)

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

## Left (2 of 3)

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

## Left (3 of 3)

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

## What has to come first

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
