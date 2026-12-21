# Data and imports at a glance

**9 not built, 4 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 4 of 13 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Data and imports
    "Not built" : 9
    "Built, to review" : 4
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 6
    bar [1, 3, 1, 0, 0, 0, 4]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    DAT-08 The import path
    DAT-09 Skip tracing on the computer
    DAT-10 The learning store learning
    DAT-07 Package the skip engine for the desktop app as a sidecar. Reviewed 2026-12-10
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#9333EA', 'pie3': '#DB2777'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 5
    "Reem" : 3
    "Nadra" : 1
```

## Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DAT-04 Skip tracing and its use counted in budgets
      DAT-05 The learning store's switch-on, once the legal checklist is done
      DAT-11 Skip tracing on the server services/skip-tracing
      DAT-12 Exact locations and 'leads near here' on the server scaffolds/leads-map
      DAT-13 Finding new numbers for an owner. Must not be advertised until it is built
    Reem
      DAT-02 Turn on the CRM's import check P-5
      DAT-03 US-only phone numbers at import
      DAT-06 Business numbers for Mohammed and JooJoo
    Nadra
      DAT-01 Learn the import path end to end
```

## What has to come first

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
