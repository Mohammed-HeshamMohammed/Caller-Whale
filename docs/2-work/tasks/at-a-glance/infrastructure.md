# Infrastructure at a glance

**11 not built, 3 built and waiting for work and review.** **Nothing is finished yet, and no task is done.** A built task is in the code and tested, but still needs work and review before it is done.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Infrastructure
    "Not built" : 11
    "Built, to review" : 3
```

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    INF-12 Production branches and the publish tool, refreshed after every merge to main
    INF-13 CI with the required CI summary check on every pull request
    INF-14 Monitoring in Grafana, behind its own sign-in check grafana-proxy
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-01 Learn the setup: production branches, the image swap, each Coolify app
      INF-02 Set up the daily off-server backups of every database in Coolify, kept 30 days
      INF-03 The first restore test, then once a month
      INF-04 Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana
      INF-05 The ClamAV container for scanning files on leads
      INF-06 Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic
      INF-07 Google Cloud app for calendars, and Google's verification of it
      INF-08 Delete the two old stopped Coolify apps
      INF-09 Tune alert lines with real traffic
      INF-10 Set the agent, assistant and billing settings in Coolify
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-11 A runbook for the on-call person: what each alert means and the first thing to do
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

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
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_02["INF-02<br/>Set up the daily..."]
    INF_03["INF-03<br/>The first restore test"]
    INF_02 --> INF_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    TEL_05["TEL-05<br/>Move the dialer from..."]
    INF_09["INF-09<br/>Tune alert lines with..."]
    TEL_05 --> INF_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    INF_04["INF-04<br/>Set up ntfy and the two..."]
    INF_11["INF-11<br/>A runbook for the on-call..."]
    INF_04 --> INF_11
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [Infrastructure](../in-depth/infrastructure.md).
