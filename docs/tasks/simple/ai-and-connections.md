# AI and connections, simply

**11 left, 4 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title AI and connections
    "Left" : 11
    "Done" : 4
```

## Done

```mermaid
mindmap
  root((Done))
    AI-11 Live captions and suggestions on calls
    AI-12 Lead summaries
    AI-13 The website helper chat
    AI-14 AI assistants connect at...
```

## Left (1 of 2)

```mermaid
mindmap
  root((Left))
    AI-01 The decisions the AI connections plan...
    AI-02 Connector skeleton
    AI-03 CRM data for the connector
    AI-04 Outside tools, ClickUp first
    AI-05 Limits per connection
    AI-06 The AI's price
    AI-07 A test set for the assistant
    AI-08 The assistant's prompts kept in the...
    AI-09 The MCP tools' names
    AI-10 The cost of each assistant answer
```

## Left (2 of 2)

```mermaid
mindmap
  root((Left))
    AI-15 AI campaigns
```

## What has to come first

An arrow means the first task must be done before the next.

```mermaid
flowchart LR
    AI_01["AI-01<br/>The decisions the AI..."]
    AI_02["AI-02<br/>Connector skeleton"]
    AI_03["AI-03<br/>CRM data for the connector"]
    AI_04["AI-04<br/>Outside tools"]
    AI_05["AI-05<br/>Limits per connection"]
    AI_09["AI-09<br/>The MCP tools' names"]
    AI_01 --> AI_02
    AI_02 --> AI_03
    AI_03 --> AI_04
    AI_04 --> AI_05
    AI_02 --> AI_09
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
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
