# Data and imports, simply

**9 left, 4 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Data and imports
    "Left" : 9
    "Done" : 4
```

## Done

```mermaid
mindmap
  root((Done))
    DAT-08 The import path
    DAT-09 Skip tracing on the computer
    DAT-10 The learning store learning: keyed hashes and shapes only, off by default
    DAT-07 Package the skip engine for the desktop app as a sidecar
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#9333EA'}}}%%
pie showData
    title Left, by owner
    "Mohammed" : 5
    "Reem" : 4
```

## Left

```mermaid
mindmap
  root((Left))
    Mohammed
      DAT-04 Skip tracing and its use counted in budgets
      DAT-05 The learning store's switch-on, once the legal checklist is done
      DAT-11 Skip tracing on the server scaffolds/skip-tracing
      DAT-12 Exact locations and 'leads near here' on the server scaffolds/leads-map
      DAT-13 Finding new numbers for an owner. Must not be advertised until it is built
    Reem
      DAT-01 Learn the import path end to end
      DAT-02 Turn on the CRM's import check P-5
      DAT-03 US-only phone numbers at import
      DAT-06 Business numbers for Mohammed and JooJoo
```

## What has to come first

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
