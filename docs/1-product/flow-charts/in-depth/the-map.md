# A lead on the map

How a lead gets its place on the map, and what the map shows. The product side is in [leads map](../../what-it-is/in-depth/leads-map.md).

**State:** in progress, not finished. The server finds exact locations from US Census data (built, to review); "leads near here" is a scaffold.

## Placing a lead

```mermaid
flowchart TB
    L["A lead"] --> A{"Its own<br/>coordinates?"}
    A -->|"Yes"| P["✅ Placed exactly"]
    A -->|"No"| B{"Address found by<br/>the server?"}
    B -->|"Found"| P
    B -->|"Not found,<br/>or not yet"| Q{"A ZIP code?"}
    Q -->|"Yes"| Z["At the ZIP code's centre,<br/>marked approximate"]
    Q -->|"No"| N["Not on the map: counted<br/>as without a location"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P good
    class Z wait
    class N stop
    class A,B,Q ask
```

## Using the map

```mermaid
flowchart TB
    O["Open the map"] --> C{"Connected?"}
    C -->|"No"| X["The list shows; the map<br/>needs a connection"]
    C -->|"Yes"| V["A pin for every lead in view,<br/>and the list beside it"]
    V -->|"move the map"| V
    V -->|"zoom out"| G["Close pins grouped<br/>into a count"]
    G -->|"zoom in"| V
    V -->|"pick a pin or a card"| K["The lead's card:<br/>owner, address, stage"]
    K -->|"open it"| L["The lead's page"]
    K -->|"close it"| V
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X wait
    class C ask
```
