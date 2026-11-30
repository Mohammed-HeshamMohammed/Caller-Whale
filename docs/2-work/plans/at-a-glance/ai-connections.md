# AI assistants and tool connections at a glance

**Use Caller Whale from Claude, ChatGPT or Gemini, and use other tools through Caller Whale.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What a person gets

```mermaid
flowchart LR
    A["🤖 An AI assistant"] -->|"which leads have a callback today?"| C(("🐋 Caller Whale"))
    C -->|"a task in ClickUp,<br/>a Google Meet"| T["🔌 Other tools"]

    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class C hub
```

## The phases

```mermaid
flowchart TB
    P0["Phase 0: the decisions"] --> P1["Phase 1: the connector,<br/>sign-in and consent"]
    P1 --> P2["Phase 2: CRM data for the connector:<br/>leads, notes, callbacks, tasks"]
    P2 --> P3["Phase 3: other tools,<br/>ClickUp first"]
    P3 --> P4["Phase 4: limits, an audit page,<br/>alerts, a kill switch"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class P1 good
```

Green: the connector (the `mcp` service) is built. The rest is not started.

The whole plan: [AI assistants and tool connections](../in-depth/ai-connectors.md).
