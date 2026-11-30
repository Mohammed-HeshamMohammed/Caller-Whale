# A list import

What happens between "upload" and "the leads are ready", and which part of Caller Whale does each step. The product side is in
[lists and importing](../../what-it-is/in-depth/lists-and-importing.md).

**State:** in progress, not finished.

## What the person sees

```mermaid
flowchart LR
    A["Pick a file"] --> B["Uploading<br/>(in pieces)"]
    B --> C["Say what each<br/>column is"]
    C --> D["Loading<br/>and tidying"]
    D --> E["Decide on<br/>possible repeats"]
    E --> F["Leads ready<br/>in the team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class F good
```

## Behind the screen

```mermaid
sequenceDiagram
    actor P as Person
    participant App as CRM app
    participant G as Gateway
    participant Up as importing-lists<br/>(upload)
    participant W as importing-worker
    participant Core as crm-core
    participant DB as CRM database

    P->>App: Pick a file
    App->>G: Start upload
    G->>Up: Start upload
    Up->>Core: May this person import here?
    Core-->>Up: Yes
    loop Every 1 MB piece
        App->>Up: Piece, with its checksum
        Up-->>App: Kept
    end
    App->>Up: Done
    Up->>DB: Queue the import
    W->>DB: Take the next import
    W->>Up: Fetch the pieces
    W->>W: Read once: headings, samples
    W->>DB: Ask about the columns
    App->>P: What is each column?
    P->>App: Answers
    App->>Core: Save the answers
    W->>W: Read again, tidy phones,<br/>best number first
    W->>DB: Store kept columns only,<br/>find repeats
    App->>P: These might be repeats
    P->>App: Decisions
    App->>Core: Merge into leads
    Core->>DB: New leads, unassigned in the team
    Core-->>App: Live update: leads ready
```

## Rules on the way

- A piece is checked against its size and checksum; a restart carries on with the pieces already there.
- Columns that were not kept are never stored.
- The original file is kept 30 days, then deleted. Cancelled and failed imports are deleted at once.
- A row matching another team's lead waits for the owner or an admin.
- Within 24 hours, an import nobody has worked can be removed in one go.
