# AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](../../what-it-is/in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

## On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"Yes"| T["The lead's side written out"]
    T --> S["Word rules spot signals: a callback asked,<br/>agreeing to meet, an opt-out, price asked"]
    S --> W["The wrap-up's result<br/>is pre-selected"]
    W --> A["The agent confirms<br/>or dismisses"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class Q ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

## Who switches suggestions on

```mermaid
flowchart LR
    O["👑 The owner turns them on"] --> TL["🧭 A team lead may turn<br/>them off for the team"]
    TL --> P["A person may hide them"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```

## What the AI is sent

```mermaid
flowchart LR
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> AI["✨ The AI"]
    AI --> D["A draft or a summary"]
    D --> P["The person reads,<br/>changes and sends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## AI assistants (MCP)

```mermaid
flowchart LR
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks which tools<br/>it may use"]
    T --> M["mcp.callerwhale.com"]
    M -.-x X["⛔ Nothing it does can call,<br/>text or spend"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```
