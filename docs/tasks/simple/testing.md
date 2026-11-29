# Testing, simply

**6 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Testing
    "Left" : 6
    "Done" : 0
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
