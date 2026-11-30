# The leads map

**Every lead as a pin on a map.**

```mermaid
flowchart TB
    L["A lead"] --> A{"Exact place known?"}
    A -->|"Yes"| P["On the map"]
    A -->|"No"| Q{"ZIP code known?"}
    Q -->|"Yes"| Z["Near the middle of<br/>its ZIP code"]
    Q -->|"No"| N["Only in the list"]
    P & Z --> M["✅ Pins and a list,<br/>like a property website"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class M good
    class Z,N wait
    class A,Q ask
```

**Where it stands:** in progress, not finished. More detail: [the leads map, in depth](../in-depth/the-map.md).
