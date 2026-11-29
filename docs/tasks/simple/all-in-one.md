# Caller Whale: tasks, simply, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [caller-whale-tasks-simply.pdf](pdf/caller-whale-tasks-simply.pdf).

## Contents

- [All the tasks, simply](#all-the-tasks-simply)
- [CRM backend, simply](#crm-backend-simply)
- [Calls and texts, simply](#calls-and-texts-simply)
- [Web screens, simply](#web-screens-simply)
- [Data and imports, simply](#data-and-imports-simply)
- [AI and connections, simply](#ai-and-connections-simply)
- [Security, simply](#security-simply)
- [Infrastructure, simply](#infrastructure-simply)
- [Mobile and desktop, simply](#mobile-and-desktop-simply)
- [Testing, simply](#testing-simply)
- [Product specs, simply](#product-specs-simply)
- [Legal and compliance, simply](#legal-and-compliance-simply)
- [Company and business, simply](#company-and-business-simply)
- [Docs, simply](#docs-simply)

---

## All the tasks, simply

**165 left, 57 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Every task
    "Left" : 165
    "Done" : 57
```

### Tasks left, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Tasks left"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [19, 18, 29, 9, 10, 11, 11, 7, 6, 6, 22, 16, 1]
```

### Tasks done, by area

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#16A34A'}}}}%%
xychart-beta
    title "Tasks done"
    x-axis ["CRM", "Calls", "Web", "Data", "AI", "Security", "Infra", "Apps", "Testing", "Specs", "Legal", "Business", "Docs"]
    y-axis "Tasks" 0 --> 34
    bar [20, 9, 5, 4, 5, 3, 3, 1, 0, 0, 0, 0, 7]
```

### Each area

| Area | Left | Done | Simply | In detail |
| --- | --- | --- | --- | --- |
| CRM backend | 19 | 20 | [simply](crm-backend.md) | [in detail](../detailed/crm-backend.md) |
| Calls and texts | 18 | 9 | [simply](calls-and-texts.md) | [in detail](../detailed/calls-and-texts.md) |
| Web screens | 29 | 5 | [simply](web-frontend.md) | [in detail](../detailed/web-frontend.md) |
| Data and imports | 9 | 4 | [simply](data.md) | [in detail](../detailed/data.md) |
| AI and connections | 10 | 5 | [simply](ai-and-connections.md) | [in detail](../detailed/ai-and-connections.md) |
| Security | 11 | 3 | [simply](security.md) | [in detail](../detailed/security.md) |
| Infrastructure | 11 | 3 | [simply](infrastructure.md) | [in detail](../detailed/infrastructure.md) |
| Mobile and desktop | 7 | 1 | [simply](mobile-and-desktop.md) | [in detail](../detailed/mobile-and-desktop.md) |
| Testing | 6 | 0 | [simply](testing.md) | [in detail](../detailed/testing.md) |
| Product specs | 6 | 0 | [simply](product-specs.md) | [in detail](../detailed/product-specs.md) |
| Legal and compliance | 22 | 0 | [simply](legal.md) | [in detail](../detailed/legal.md) |
| Company and business | 16 | 0 | [simply](business.md) | [in detail](../detailed/business.md) |
| Docs | 1 | 7 | [simply](docs.md) | [in detail](../detailed/docs.md) |

---

## CRM backend, simply

**19 left, 20 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title CRM backend
    "Left" : 19
    "Done" : 20
```

### Done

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
    CRM-08 Booking through the calendar counts...
    CRM-09 A removed person's calendar events move...
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    CRM-01 Personal chats
    CRM-02 Message requests, block, report
    CRM-03 Notification categories
    CRM-04 The daily email during a plan's grace...
    CRM-05 Deleting a closed agency's data after...
    CRM-06 Clients
    CRM-07 Skip tracing use counted in budgets
    CRM-10 Email
    CRM-11 Unusual-access alerts sent to the owner...
    CRM-12 Overview cards from billing
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    CRM-13 Notice to the team's leads when a...
    CRM-14 Notice to the receiving owner when a...
    CRM-15 The apps send idle_seconds and on_call...
    CRM-16 Turn on the teams_v2 switch for a first...
    CRM-17 Using the shared learning figures in...
    CRM-36 Call lists
    CRM-37 A whole workspace download
    CRM-38 A recycle bin for deleted lists
    CRM-39 Texts
```

### What has to come first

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
    CRM_07["CRM-07<br/>Skip tracing use counted..."]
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
    WEB_03["WEB-03<br/>The team switch in the..."]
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

---

## Calls and texts, simply

**18 left, 9 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#D97706', 'pie3': '#16A34A'}}}%%
pie showData
    title Calls and texts
    "Left" : 17
    "Being worked on" : 1
    "Done" : 9
```

### Done

```mermaid
mindmap
  root((Done))
    TEL-16 Click to call and auto dialing
    TEL-17 Machine detection
    TEL-18 Listen, whisper, take over and transfer
    TEL-19 Incoming calls
    TEL-20 Texts
    TEL-21 Consent to text
    TEL-22 Budgets
    TEL-23 Opt-outs by word rules
    TEL-24 The built-in Telnyx simulator
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    TEL-01 Learn the Telnyx setup as it runs today
    TEL-02 Open the real Telnyx account in the...
    TEL-03 Decide who registers with the carriers
    TEL-04 10DLC campaign per agency
    TEL-05 Move the dialer from simulate mode to...
    TEL-06 Split traffic from dialer-sms onto the...
    TEL-07 Each lead's own time zone for calling...
    TEL-08 Number checks and number health
    TEL-09 Captions on incoming calls
    TEL-10 Tune complaint and opt-out rate limits...
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    TEL-11 Budgets for bulk texts
    TEL-12 Opt-out and consent rules for texts
    TEL-13 The AI reading replies and captions for...
    TEL-14 Test the microphone and browser calling...
    TEL-15 Wire the CRM's Calls screen to the... - Ahmed, in review
    TEL-25 Several lines at once
    TEL-26 A second carrier Twilio
    TEL-27 Texts with leads in the Inbox
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    WEB_04["WEB-04<br/>Lead threads"]
    TEL_27["TEL-27<br/>Texts with leads in the..."]
    WEB_04 --> TEL_27
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Calls and texts](../detailed/calls-and-texts.md).

---

## Web screens, simply

**29 left, 5 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Web screens
    "Left" : 29
    "Done" : 5
```

### Done

```mermaid
mindmap
  root((Done))
    WEB-29 The CRM's screens
    WEB-30 The website
    WEB-31 The leads map in the apps
    WEB-32 The sample workspace
    WEB-20 Files on leads
```

### Left (1 of 3)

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

### Left (2 of 3)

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

### Left (3 of 3)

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

### What has to come first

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

---

## Data and imports, simply

**9 left, 4 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Data and imports
    "Left" : 9
    "Done" : 4
```

### Done

```mermaid
mindmap
  root((Done))
    DAT-08 The import path
    DAT-09 Skip tracing on the computer
    DAT-10 The learning store learning
    DAT-07 Package the skip engine for the desktop...
```

### Left

```mermaid
mindmap
  root((Left))
    DAT-01 Learn the import path end to end
    DAT-02 Turn on the CRM's import check P-5
    DAT-03 US-only phone numbers at import
    DAT-04 Skip tracing and its use counted in...
    DAT-05 The learning store's switch-on
    DAT-06 Business numbers for Malaa and JooJoo
    DAT-11 Skip tracing on the server
    DAT-12 Exact locations and 'leads near here'...
    DAT-13 Finding new numbers for an owner. Must...
```

### What has to come first

An arrow means the first task must be done before the next.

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
    class DAT_10 good
```

```mermaid
flowchart LR
    CRM_07["CRM-07<br/>Skip tracing use counted..."]
    DAT_04["DAT-04<br/>Skip tracing and its use..."]
    CRM_07 --> DAT_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    INF_02["INF-02<br/>Set up the daily..."]
    DAT_06["DAT-06<br/>Business numbers for..."]
    INF_02 --> DAT_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Data and imports](../detailed/data.md).

---

## AI and connections, simply

**10 left, 5 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title AI and connections
    "Left" : 10
    "Done" : 5
```

### Done

```mermaid
mindmap
  root((Done))
    AI-11 Live captions and suggestions on calls
    AI-12 Lead summaries
    AI-13 The website helper chat
    AI-14 AI assistants connect at...
    AI-02 Connector skeleton
```

### Left

```mermaid
mindmap
  root((Left))
    AI-01 The decisions the AI connections plan...
    AI-03 CRM data for the connector
    AI-04 Outside tools, ClickUp first
    AI-05 Limits per connection
    AI-06 The AI's price
    AI-07 A test set for the assistant
    AI-08 The assistant's prompts kept in the...
    AI-09 The MCP tools' names
    AI-10 The cost of each assistant answer
    AI-15 AI campaigns
```

### What has to come first

An arrow means the first task must be done before the next.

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
    class AI_02 good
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
```

```mermaid
flowchart LR
    BIZ_08["BIZ-08<br/>Final prices per tier"]
    AI_06["AI-06<br/>The AI's price"]
    BIZ_08 --> AI_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    LAW_18["LAW-18<br/>Campaigns (email and text)"]
    AI_15["AI-15<br/>AI campaigns"]
    LAW_18 --> AI_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [AI and connections](../detailed/ai-and-connections.md).

---

## Security, simply

**11 left, 3 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Security
    "Left" : 11
    "Done" : 3
```

### Done

```mermaid
mindmap
  root((Done))
    SEC-13 The gateway's shield
    SEC-14 Each agency sees only its own data
    SEC-09 The web apps ship no source maps in...
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    SEC-01 Read the security setup
    SEC-02 Dismiss the withdrawn advisory on GitHub
    SEC-03 Review the dialer before it leaves...
    SEC-04 The monthly update review
    SEC-05 The yearly secret change
    SEC-06 Choose and book the outside security...
    SEC-07 The breach procedure walked through...
    SEC-08 The glib fix with the desktop upgrade
    SEC-10 Limits against scraping
    SEC-11 The desktop app
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    SEC-12 Who can read the repository
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    LAW_15["LAW-15<br/>The breach procedure"]
    SEC_07["SEC-07<br/>The breach procedure..."]
    LAW_15 --> SEC_07
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    LAW_19["LAW-19<br/>An end-user licence..."]
    SEC_11["SEC-11<br/>The desktop app"]
    LAW_19 --> SEC_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Security](../detailed/security.md).

---

## Infrastructure, simply

**11 left, 3 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Infrastructure
    "Left" : 11
    "Done" : 3
```

### Done

```mermaid
mindmap
  root((Done))
    INF-12 Production branches and the publish tool
    INF-13 CI with the required CI summary check...
    INF-14 Monitoring in Grafana
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    INF-01 Learn the setup
    INF-02 Set up the daily off-server backups of...
    INF-03 The first restore test
    INF-04 Set up ntfy and the two alert settings
    INF-05 The ClamAV container for scanning files...
    INF-06 Amazon SES
    INF-07 Google Cloud app for calendars
    INF-08 Delete the two old stopped Coolify apps
    INF-09 Tune alert lines with real traffic
    INF-10 Set the agent
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    INF-11 A runbook for the on-call person
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    INF_02["INF-02<br/>Set up the daily..."]
    INF_03["INF-03<br/>The first restore test"]
    INF_02 --> INF_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    TEL_05["TEL-05<br/>Move the dialer from..."]
    INF_09["INF-09<br/>Tune alert lines with..."]
    TEL_05 --> INF_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    INF_04["INF-04<br/>Set up ntfy and the two..."]
    INF_11["INF-11<br/>A runbook for the on-call..."]
    INF_04 --> INF_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Infrastructure](../detailed/infrastructure.md).

---

## Mobile and desktop, simply

**7 left, 1 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Mobile and desktop
    "Left" : 7
    "Done" : 1
```

### Done

```mermaid
mindmap
  root((Done))
    DSK-03 The desktop app wraps the CRM screens...
```

### Left

```mermaid
mindmap
  root((Left))
    MOB-01 Learn Flutter on a small prototype...
    MOB-02 Decide the mobile app's first scope
    MOB-03 Decide whether the desktop app stays or...
    DSK-01 Upgrade the desktop app's glib...
    DSK-02 The older desktop app
    DSK-04 The desktop app on Mac
    MOB-04 Build the mobile app
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

Every task with its details and who has it: [Mobile and desktop](../detailed/mobile-and-desktop.md).

---

## Testing, simply

**6 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Testing
    "Left" : 6
    "Done" : 0
```

### Left

```mermaid
mindmap
  root((Left))
    QA-01 Learn the CRM as each role sees it
    QA-02 Run every check by hand on the current...
    QA-03 A bug report template
    QA-04 Write the checks for each new screen as...
    QA-05 The release sign-off
    QA-06 First automated browser tests for...
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

```mermaid
flowchart LR
    QA_03["QA-03<br/>A bug report template"]
    QA_04["QA-04<br/>Write the checks for each..."]
    QA_03 --> QA_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Testing](../detailed/testing.md).

---

## Product specs, simply

**6 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Product specs
    "Left" : 6
    "Done" : 0
```

### Left

```mermaid
mindmap
  root((Left))
    SPEC-01 Read contracts/api-v1.yaml and...
    SPEC-02 A spec template
    SPEC-03 Specs for the next web screens Reem...
    SPEC-04 Every new endpoint added to api-v1.yaml...
    SPEC-05 The product numbers
    SPEC-06 Learn enough Go to read the assistant...
```

### What has to come first

An arrow means the first task must be done before the next.

```mermaid
flowchart LR
    SPEC_02["SPEC-02<br/>A spec template"]
    SPEC_03["SPEC-03<br/>Specs for the next web..."]
    SPEC_02 --> SPEC_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    SPEC_01["SPEC-01<br/>Read..."]
    SPEC_04["SPEC-04<br/>Every new endpoint added..."]
    SPEC_01 --> SPEC_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Product specs](../detailed/product-specs.md).

---

## Legal and compliance, simply

**22 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Legal and compliance
    "Left" : 22
    "Done" : 0
```

### Left (1 of 3)

```mermaid
mindmap
  root((Left))
    LAW-01 Shortlist US lawyers who know TCPA
    LAW-02 Send the lawyer the question list
    LAW-03 Terms of service and privacy policy
    LAW-04 The data processing agreement owners...
    LAW-05 The separate agreement and notice for...
    LAW-06 Recording and joining-a-call notices
    LAW-07 Consent line on website forms
    LAW-08 Consent before passing a lead to...
    LAW-09 The opt-out word list for texts
    LAW-10 10DLC campaign wording
```

### Left (2 of 3)

```mermaid
mindmap
  root((Left))
    LAW-11 What is sent to a person who asks for...
    LAW-12 Retention periods
    LAW-13 A client leaving an agency
    LAW-14 Registry checks
    LAW-15 The breach procedure: the lawyer's part
    LAW-16 Name the server's country in the terms
    LAW-17 The learning store's switch-on checklist
    LAW-18 Campaigns email and text
    LAW-19 An end-user licence agreement
    LAW-20 Strengthen section 6 of the terms
```

### Left (3 of 3)

```mermaid
mindmap
  root((Left))
    LAW-21 Register the Caller Whale name and logo...
    LAW-22 Everyone on the team signs an agreement...
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

Every task with its details and who has it: [Legal and compliance](../detailed/legal.md).

---

## Company and business, simply

**16 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Company and business
    "Left" : 16
    "Done" : 0
```

### Left (1 of 2)

```mermaid
mindmap
  root((Left))
    BIZ-01 Research how to register the company in...
    BIZ-02 Register the US company and get its EIN
    BIZ-03 Open the company's bank account
    BIZ-04 Find an accountant for US taxes and...
    BIZ-05 Monthly budget
    BIZ-06 Set the spending limit Malaa may...
    BIZ-07 Paddle seller account
    BIZ-08 Final prices per tier
    BIZ-09 List of 30 real-estate agencies or...
    BIZ-10 Beta programme
```

### Left (2 of 2)

```mermaid
mindmap
  root((Left))
    BIZ-11 Demo script and a demo agency with...
    BIZ-12 Support routine
    BIZ-13 Team onboarding pack
    BIZ-14 Social accounts and the brand's voice...
    BIZ-15 Weekly meeting and status format...
    BIZ-16 Hiring
```

### What has to come first

An arrow means the first task must be done before the next.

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
```

Every task with its details and who has it: [Company and business](../detailed/business.md).

---

## Docs, simply

**1 left, 7 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

### Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Docs
    "Left" : 1
    "Done" : 7
```

### Done

```mermaid
mindmap
  root((Done))
    DOC-01 The simple product pages
    DOC-02 The detailed product pages
    DOC-03 Flow charts
    DOC-04 The PDF tool
    DOC-05 Every page says plainly that nothing is...
    DOC-07 Tasks
    DOC-08 Every task checked against the code
```

### Left

```mermaid
mindmap
  root((Left))
    DOC-06 Keep every page true to the code
```

Every task with its details and who has it: [Docs](../detailed/docs.md).
