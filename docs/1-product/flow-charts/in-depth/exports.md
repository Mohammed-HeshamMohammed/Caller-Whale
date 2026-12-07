# An export

Who may take leads out of Caller Whale, and what happens when they do. The product side is in [exports, backup and restore](../../what-it-is/in-depth/exports-backup-restore.md).

**State:** leads as CSV in progress. Call lists, mail lists and PDF reports are built, to review, and not deployed yet.

## Who may export leads

```mermaid
flowchart TB
    E["Export leads as CSV"] --> Q{"Who asks?"}
    Q -->|"Owner or admin"| A["✅ Any leads"]
    Q -->|"Team lead"| T{"Owner allows<br/>team leads?"}
    T -->|"Yes"| TT{"A team they lead?"}
    T -->|"No"| X["❌ Refused"]
    TT -->|"Yes"| A2["✅ That team's leads"]
    TT -->|"No"| X
    Q -->|"Anyone else"| X
    A & A2 --> R["Recorded: who, what, when"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class A,A2 good
    class X stop
    class Q,T,TT ask
```

## Making the file

```mermaid
flowchart LR
    S["The leads chosen"] --> F["Cells that look like formulas<br/>written as plain text"]
    F --> W["The CSV file"]
    W --> R["Recorded: who,<br/>when, which leads"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

An export cannot run anything when it is opened.
