# Security at a glance

**13 not built, 3 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 16 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Security
    "Not built" : 13
    "Built, to review" : 3
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 9
    bar [3, 1, 0, 2, 7, 0, 0]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    SEC-13 The gateway's shield
    SEC-14 Each agency sees only its own data, enforced by the database on every request
    SEC-09 The web apps ship no source maps in production, and their code is minified
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#4F46E5', 'pie2': '#0D9488'}}}%%
pie showData
    title Left, by owner
    "Joe" : 12
    "Ahmed" : 1
```

## Left (1 of 2)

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

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Joe
      SEC-15 Review what is new and powerful
      SEC-16 Decide on the server addresses and security test notes in the public old docs
    Ahmed
      SEC-03 Review the dialer before it leaves simulate mode
```

## What has to come first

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
