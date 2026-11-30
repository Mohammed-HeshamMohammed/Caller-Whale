# AI on a call and after

Where the AI helps, what it is sent, and who switches each part on. The product side is in [AI](../../what-it-is/in-depth/ai.md).

**State:** built, needs work and review. AI campaigns are a scaffold.

## On a call

```mermaid
flowchart TB
    C["An answered call"] --> Q{"Captions required,<br/>or suggestions on?"}
    Q -->|"No"| M["No captions: the agent<br/>picks the result alone"]
    Q -->|"Yes"| T["The lead's side is written out"]
    T --> S{"Do word rules<br/>spot a signal?"}
    S -->|"No"| M
    S -->|"A callback, agreeing to meet,<br/>an opt-out, price asked"| W["The wrap-up's result<br/>is pre-selected"]
    W --> A{"The agent"}
    A -->|"confirms"| R["✅ Saved on the lead"]
    A -->|"picks another"| M
    M --> R
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class Q,S,A ask
```

The reading is word rules, the same for every agency, learning from nobody's calls.

## Who switches suggestions on

```mermaid
flowchart LR
    O{"Has the owner<br/>turned them on?"} -->|"No"| X["No suggestions"]
    O -->|"Yes"| TL{"Has the team lead<br/>turned them off?"}
    TL -->|"Yes"| X
    TL -->|"No"| P{"Has the person<br/>hidden them?"}
    P -->|"Yes"| X
    P -->|"No"| OK["✅ Suggestions show"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class X stop
    class O,TL,P ask
```

## What the AI is sent

```mermaid
flowchart TB
    L["What the person may see"] --> F["Phone, email and<br/>address taken out"]
    F --> B{"Under the daily cap<br/>and the budget?"}
    B -->|"No"| X["Refused"]
    B -->|"Yes"| AI["The AI"]
    AI --> D["A draft or a summary"]
    D --> P{"The person reads it"}
    P -->|"changes and sends"| S["✅ Sent or saved by the person"]
    P -->|"drops it"| N["Nothing is sent or kept"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class X stop
    class B,P ask
```

## AI assistants (MCP)

```mermaid
flowchart TB
    U["A person connects Claude,<br/>ChatGPT or Gemini"] --> T["Picks what it may do,<br/>on Caller Whale's consent page"]
    T --> M["The assistant asks<br/>mcp.callerwhale.com"]
    M --> K{"What does it ask?"}
    K -->|"To read: who am I, plan<br/>and usage, people and teams"| R["✅ Only what the person may see"]
    K -->|"To change people or teams"| C{"The person confirms<br/>inside Caller Whale?"}
    C -->|"Yes"| OK["✅ Done, as the person"]
    C -->|"No"| X["❌ Nothing happens"]
    K -->|"To call, text or spend"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,OK good
    class X stop
    class K,C ask
```
