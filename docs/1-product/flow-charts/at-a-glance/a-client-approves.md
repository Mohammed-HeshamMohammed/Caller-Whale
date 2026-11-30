# A client approves a list

**Some clients want to see a list before anyone calls it.**

```mermaid
flowchart TB
    L["A list for the client"] --> Q{"Does this client<br/>approve lists first?"}
    Q -->|"No"| OK["✅ Calling starts"]
    Q -->|"Yes"| W["Sent to the client:<br/>nobody calls yet"]
    W --> A{"The client"}
    A -->|"approves"| OK
    A -->|"asks for changes"| C["The agency changes it"] --> W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W wait
    class Q,A ask
```

**Where it stands:** in progress, not finished. More detail: [a client approves a list, in depth](../in-depth/client-approval.md).
