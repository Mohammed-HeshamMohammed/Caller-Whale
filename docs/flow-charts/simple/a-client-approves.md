# A client approves a list

**Some clients want to see a list before anyone calls it.**

```mermaid
flowchart LR
    L["📄 A list for the client"] --> W["⏸️ Waits: nobody calls"]
    W --> A{"The client"}
    A -->|"approves"| OK["✅ Calling starts"]
    A -->|"asks for changes"| W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class A ask
```

**Where it stands:** in progress, not finished. More detail: [a client approves a list, in detail](../detailed/client-approval.md).
