# AI and connections at a glance

**12 not built, 7 built and waiting for work and review.** **Nothing built is finished yet.** A built task is in the code and tested, but still needs work and review before it is done.

**Reviewed:** 6 of 19 by AI, 0 by a person. A task's reviews are in its list's **AI review** and **Human review** columns.

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title AI and connections
    "Not built" : 12
    "Built, to review" : 7
```

## Not built, by phase

```mermaid
%%{init: {'themeVariables': {'xyChart': {'plotColorPalette': '#2563EB'}}}}%%
xychart-beta
    title "Not built, by phase"
    x-axis ["0", "1", "2", "3", "4", "5", "6"]
    y-axis "Tasks" 0 --> 6
    bar [1, 4, 2, 0, 1, 0, 4]
```

The phases of the [project plan](../../../plans/project-management/phases.md): **0** Start and decisions · **1** Finish the server · **2** Outside setup and legal · **3** Screens and web rebuild · **4** Testing and pilot · **5** Launch · **6** After launch. Every task by phase: [by phase](../../by-phase.md).

## Built, needs work and review

```mermaid
mindmap
  root((Built, to review))
    AI-11 Live captions and suggestions on calls, with signals that pre-select the wrap-up Reviewed
    AI-12 Lead summaries, drafted texts and emails, and 'How do I...'
    AI-13 The website helper chat
    AI-14 AI assistants connect at mcp.callerwhale.com
    AI-02 Connector skeleton
    AI-16 Drafted replies in support conversations, never sent by themselves Reviewed 2026-12-11
    AI-19 Translated captions, on our own server
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#0D9488', 'pie2': '#2563EB'}}}%%
pie showData
    title Left, by owner
    "Ahmed" : 11
    "Mohammed" : 1
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    Ahmed
      AI-01 The decisions the AI connections plan asks for, prepared as options
      AI-03 CRM data for the connector: leads, notes, callbacks, tasks
      AI-04 Outside tools, ClickUp first
      AI-05 Limits per connection, owners' audit page, alerts, a kill switch per scope
      AI-07 A test set for the assistant
      AI-08 The assistant's prompts kept in the repository, each change checked against AI-07
      AI-09 The MCP tools' names, descriptions and inputs, written so an AI picks the right one
      AI-10 The cost of each assistant answer
      AI-15 AI campaigns: a message per lead, sent in steps, replies read scaffolds/ai-campaigns
      AI-17 Our captions server runs in production
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    Ahmed
      AI-18 More accurate captions, all on our own server
    Mohammed
      AI-06 The AI's price, and the shared-learning discount's final size
```

## What has to come first

An arrow means the first task must be done before the next. Teal: built, waiting for work and review. Amber: being worked on.

```mermaid
flowchart LR
    AI_02["AI-02<br/>Connector skeleton"]
    AI_03["AI-03<br/>CRM data for the connector"]
    AI_04["AI-04<br/>Outside tools"]
    AI_05["AI-05<br/>Limits per connection"]
    AI_09["AI-09<br/>The MCP tools' names"]
    AI_02 --> AI_03
    AI_03 --> AI_04
    AI_04 --> AI_05
    AI_02 --> AI_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_02 built
```

```mermaid
flowchart LR
    AI_01["AI-01<br/>The decisions the AI..."]
    AI_02["AI-02<br/>Connector skeleton"]
    AI_01 --> AI_02
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_02 built
```

```mermaid
flowchart LR
    AI_11["AI-11<br/>Live captions and..."]
    AI_17["AI-17<br/>Our captions server runs..."]
    AI_18["AI-18<br/>More accurate captions"]
    AI_19["AI-19<br/>Translated captions"]
    AI_11 --> AI_17
    AI_11 --> AI_18
    AI_11 --> AI_19
    AI_18 --> AI_19
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class AI_11,AI_19 built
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
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    BIZ_08["BIZ-08<br/>Final prices per tier"]
    AI_06["AI-06<br/>The AI's price"]
    BIZ_08 --> AI_06
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

```mermaid
flowchart LR
    LAW_18["LAW-18<br/>Campaigns (email and text)"]
    AI_15["AI-15<br/>AI campaigns"]
    LAW_18 --> AI_15
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Every task with its details and who has it: [AI and connections](../in-depth/ai-and-connections.md).
