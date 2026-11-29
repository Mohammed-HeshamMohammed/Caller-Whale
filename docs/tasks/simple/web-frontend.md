# Web screens, simply

**29 left, 5 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Web screens
    "Left" : 29
    "Done" : 5
```

## Done

```mermaid
mindmap
  root((Done))
    WEB-29 The CRM's screens
    WEB-30 The website
    WEB-31 The leads map in the apps
    WEB-32 The sample workspace
    WEB-20 Files on leads
```

## Left (1 of 3)

```mermaid
mindmap
  root((Left))
    WEB-01 Inbox switch
    WEB-02 Notification categories
    WEB-03 The team switch in the CRM for agents...
    WEB-04 Lead threads
    WEB-05 Handing on a callback to someone else
    WEB-06 Budgets and requests to raise them
    WEB-07 Clients' screens and the client's own...
    WEB-08 Do-not-call screens for agencies and...
    WEB-09 Scripts
    WEB-10 Commission screen
```

## Left (2 of 3)

```mermaid
mindmap
  root((Left))
    WEB-11 Closers' availability and booking in...
    WEB-12 Email screens for agency and client...
    WEB-13 The call button that dials through the...
    WEB-14 First setup for a new agency
    WEB-15 Overviews per role
    WEB-16 Keys for outside tools and outgoing...
    WEB-17 The CRM's outage banner
    WEB-18 Website forms per client
    WEB-19 Sending a lead to another agency
    WEB-21 Carrier registration per agency
```

## Left (3 of 3)

```mermaid
mindmap
  root((Left))
    WEB-22 Feedback button and 'What's new' inside...
    WEB-23 Data requests from leads
    WEB-24 Shared learning agreement screens
    WEB-25 Staff screen for incidents and notices
    WEB-26 Web rebuild
    WEB-27 Web rebuild
    WEB-28 Web rebuild
    WEB-33 Chat search
    WEB-34 Drawing an area on the map and turning...
```

## What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    CRM_03["CRM-03<br/>Notification categories"]
    WEB_02["WEB-02<br/>Notification categories"]
    CRM_03 --> WEB_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    CRM_12["CRM-12<br/>Overview cards from..."]
    WEB_15["WEB-15<br/>Overviews per role"]
    CRM_12 --> WEB_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    TEL_04["TEL-04<br/>10DLC campaign per agency"]
    WEB_21["WEB-21<br/>Carrier registration per..."]
    TEL_04 --> WEB_21
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    LAW_05["LAW-05<br/>The separate agreement..."]
    WEB_24["WEB-24<br/>Shared learning agreement..."]
    LAW_05 --> WEB_24
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    DAT_12["DAT-12<br/>Exact locations and..."]
    WEB_34["WEB-34<br/>Drawing an area on the..."]
    DAT_12 --> WEB_34
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    INF_05["INF-05<br/>The ClamAV container for..."]
    WEB_20["WEB-20<br/>Files on leads"]
    INF_05 --> WEB_20
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class WEB_20 good
```

Every task with its details and who has it: [Web screens](../detailed/web-frontend.md).
