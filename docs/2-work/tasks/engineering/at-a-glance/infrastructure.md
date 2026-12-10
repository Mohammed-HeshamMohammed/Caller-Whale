# Infrastructure at a glance

**18 not built, 9 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 0 of 27 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Infrastructure
    "Not built" : 18
    "Built, to review" : 9
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 12
    bar [2, 10, 2, 1, 1, 1, 1]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    INF-15 Safety and protection
    INF-16 Images built in CI on main
    INF-17 Coolify runs every service from its image, pinned by digest, deployed after approval
    INF-18 npm workspaces and @callerwhale/ packages
    INF-19 The engine in engines/skip-engine
    INF-12 Production branches
    INF-13 CI with the required CI summary check on every pull request
    INF-14 Monitoring in Grafana, behind its own sign-in check grafana-proxy
    INF-25 The monitoring screens' numbers
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#D97706', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Magdy" : 16
    "Mohammed" : 2
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-20 The engine gets its own pyproject.toml and lock file
      INF-21 Billing stops restarting: the short core-api= token leaves BILLING_TOKENS
      INF-23 Delete the old build caches and leftovers
      INF-24 The provisioning service: its plan is reserved, nothing is built
      INF-01 Learn the setup: production branches, the image swap, each Coolify app
      INF-02 Set up the daily off-server backups of every database in Coolify, kept 30 days
      INF-03 The first restore test, then once a month
      INF-04 Set up ntfy and the two alert settings; check the alert rules load in the deployed Grafana
      INF-05 The ClamAV container for scanning files on leads
      INF-06 Amazon SES: login, leaving the sandbox, the reply domain's MX record, the SNS topic
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Magdy
      INF-07 Google Cloud app for calendars, and Google's verification of it
      INF-08 Delete the two old stopped Coolify apps
      INF-09 Tune alert lines with real traffic
      INF-10 Set the agent, assistant and billing settings in Coolify
      INF-11 A runbook for the on-call person: what each alert means and the first thing to do
      INF-26 Set the tokens for heartbeats and monitoring
    Mohammed
      INF-22 Decide whether to retire the three production branches that are left
      INF-27 Finish the owner settings for calling from the CRM and the invitation card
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
    INF_22["INF-22<br/>Decide whether to retire..."]
    INF_23["INF-23<br/>Delete the old build..."]
    INF_22 --> INF_23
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

```mermaid
flowchart LR
    INF_16["INF-16<br/>Images built in CI on main"]
    INF_17["INF-17<br/>Coolify runs every..."]
    INF_16 --> INF_17
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class INF_16,INF_17 built
```

Every task with its details and who has it: [Infrastructure](../in-depth/infrastructure.md).
