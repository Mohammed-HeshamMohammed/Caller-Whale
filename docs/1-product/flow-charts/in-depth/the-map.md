# A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](../../what-it-is/in-depth/leads-map.md).

**State:** in progress, not finished. The server's exact locations and "leads near here" are a scaffold.

## Placing a lead

```mermaid
flowchart LR
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["📍 Exact"]
    A -->|"No"| B{"Address looked up,<br/>once, when asked?"}
    B -->|"Yes"| P
    B -->|"Not yet"| Z["📍 ZIP code centre,<br/>marked approximate"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A,B ask
```

## Using the map

```mermaid
flowchart LR
    O["Open the map"] --> V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    V -->|"pick a pin"| C["The lead's card:<br/>owner, address, stage"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```
