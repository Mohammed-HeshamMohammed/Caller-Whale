# Testing at a glance

**6 not built, 0 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB'}}}%%
pie showData
    title Testing
    "Not built" : 6
```

## Left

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

## What has to come first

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
