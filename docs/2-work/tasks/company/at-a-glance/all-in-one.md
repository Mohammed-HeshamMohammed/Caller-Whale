# Caller Whale: company tasks at a glance, all in one

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every page in one, made by `tools/docs-pdf.mjs` from the pages themselves: change a page, never this file. The same as a PDF: [company-tasks-at-a-glance.pdf](../../../../pdf-library/tasks/company/at-a-glance/company-tasks-at-a-glance.pdf).

## Contents

- [Company and business at a glance](#company-and-business-at-a-glance)
- [Legal and compliance at a glance](#legal-and-compliance-at-a-glance)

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

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 8
    bar [5, 0, 6, 0, 3, 2, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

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
      BIZ-15 Weekly meeting and status format between Mohammed with Rana buddies and Magdy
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
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_03["BIZ-03<br/>Open the company's bank..."]
    BIZ_07["BIZ-07<br/>Paddle seller account"]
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

## Legal and compliance at a glance

**24 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

### Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Legal and compliance
    "Not built" : 24
```

### Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 22
    bar [3, 0, 20, 0, 0, 0, 1]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

### Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#DB2777', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Rana" : 23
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
      LAW-23 The privacy notice says how long contact form messages are kept
      LAW-24 Timesheets: what may be used for pay, and what people must be told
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
    LAW_01 --> LAW_02
    LAW_02 --> LAW_03
    LAW_02 --> LAW_04
    LAW_02 --> LAW_05
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_06["LAW-06<br/>Recording and..."]
    LAW_07["LAW-07<br/>Consent line on website..."]
    LAW_08["LAW-08<br/>Consent before passing a..."]
    LAW_09["LAW-09<br/>The opt-out word list for..."]
    LAW_02 --> LAW_06
    LAW_02 --> LAW_07
    LAW_02 --> LAW_08
    LAW_02 --> LAW_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_10["LAW-10<br/>10DLC campaign wording"]
    LAW_11["LAW-11<br/>What is sent to a person..."]
    LAW_12["LAW-12<br/>Retention periods"]
    LAW_13["LAW-13<br/>A client leaving an agency"]
    LAW_02 --> LAW_10
    LAW_02 --> LAW_11
    LAW_02 --> LAW_12
    LAW_02 --> LAW_13
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_03["LAW-03<br/>Terms of service and..."]
    LAW_05["LAW-05<br/>The separate agreement..."]
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_14["LAW-14<br/>Registry checks"]
    LAW_15["LAW-15<br/>The breach procedure"]
    LAW_16["LAW-16<br/>Name the server's country..."]
    LAW_17["LAW-17<br/>The learning store's..."]
    LAW_02 --> LAW_14
    LAW_02 --> LAW_15
    LAW_03 --> LAW_16
    LAW_05 --> LAW_17
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_19["LAW-19<br/>An end-user licence..."]
    LAW_20["LAW-20<br/>Strengthen section 6 of..."]
    LAW_01["LAW-01<br/>Shortlist US lawyers who..."]
    LAW_21["LAW-21<br/>Register the Caller Whale..."]
    LAW_22["LAW-22<br/>Everyone on the team..."]
    LAW_02 --> LAW_19
    LAW_02 --> LAW_20
    LAW_01 --> LAW_21
    LAW_01 --> LAW_22
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_02["LAW-02<br/>Send the lawyer the..."]
    LAW_23["LAW-23<br/>The privacy notice says..."]
    LAW_24["LAW-24<br/>Timesheets"]
    LAW_02 --> LAW_23
    LAW_02 --> LAW_24
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Legal and compliance](../in-depth/legal.md).
