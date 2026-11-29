# CRM backend, simply

**21 left, 18 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title CRM backend
    "Left" : 21
    "Done" : 18
```

## Done

```mermaid
mindmap
  root((Done))
    CRM-18 Leads
    CRM-19 Handoffs that move only on accept
    CRM-20 Clients
    CRM-21 Reports and overviews
    CRM-22 Website forms
    CRM-23 Referring a lead to another agency
    CRM-24 Merging leads with a 7-day undo
    CRM-25 Team chat on the server
    CRM-26 Email with leads from the agency's own...
    CRM-27 Sign-in
    CRM-28 Roles and what each may see
    CRM-29 Masked numbers
    CRM-30 Data requests
    CRM-31 Restoring one agency from a backup
    CRM-32 Billing
    CRM-33 Caller Whale's own emails
    CRM-34 Google Calendar for closers
    CRM-35 Leads as CSV for the people allowed
```

## Left (1 of 3)

```mermaid
mindmap
  root((Left))
    CRM-01 Personal chats
    CRM-02 Message requests, block, report
    CRM-03 Notification categories
    CRM-04 The daily email during a plan's grace...
    CRM-05 Deleting a closed agency's data after...
    CRM-06 Clients
    CRM-07 Budgets
    CRM-08 Booking through the calendar counts...
    CRM-09 A removed person's calendar events move...
    CRM-10 Email
```

## Left (2 of 3)

```mermaid
mindmap
  root((Left))
    CRM-11 Unusual-access alerts sent to the owner...
    CRM-12 Overview cards from billing
    CRM-13 Notice to the team's leads when a...
    CRM-14 Notice to the receiving owner when a...
    CRM-15 The apps send idle_seconds and on_call...
    CRM-16 Turn on the teams_v2 switch for a first...
    CRM-17 Using the shared learning figures in...
    CRM-36 Call lists
    CRM-37 A whole workspace download
    CRM-38 A recycle bin for deleted lists
```

## Left (3 of 3)

```mermaid
mindmap
  root((Left))
    CRM-39 Texts
```

## What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    CRM_01["CRM-01<br/>Personal chats"]
    CRM_02["CRM-02<br/>Message requests"]
    CRM_01 --> CRM_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    LAW_12["LAW-12<br/>Retention periods"]
    CRM_05["CRM-05<br/>Deleting a closed..."]
    LAW_12 --> CRM_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    CRM_06["CRM-06<br/>Clients"]
    CRM_07["CRM-07<br/>Budgets"]
    CRM_06 --> CRM_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    INF_06["INF-06<br/>Amazon SES"]
    CRM_10["CRM-10<br/>Email"]
    INF_06 --> CRM_10
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    WEB_03["WEB-03<br/>Teams and roles screens"]
    CRM_16["CRM-16<br/>Turn on the teams_v2..."]
    WEB_03 --> CRM_16
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    LAW_17["LAW-17<br/>The learning store's..."]
    CRM_17["CRM-17<br/>Using the shared learning..."]
    LAW_17 --> CRM_17
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    INF_07["INF-07<br/>Google Cloud app for..."]
    CRM_34["CRM-34<br/>Google Calendar for..."]
    INF_07 --> CRM_34
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class CRM_34 good
```

Every task with its details and who has it: [CRM backend](../detailed/crm-backend.md).
