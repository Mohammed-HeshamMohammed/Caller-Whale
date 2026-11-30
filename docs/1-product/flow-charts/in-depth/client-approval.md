# A client approves a list

When a client wants to see a list before anyone calls it. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## Before anyone calls

```mermaid
flowchart TB
    L["A list for a client who<br/>approves lists first"] --> W["⏸️ Waiting for the client:<br/>no calls, no texts"]
    W --> Q{"The client"}
    Q -->|"approves"| OK["✅ The team may call and text"]
    Q -->|"asks for changes"| C["Shows on the agency's Overview"]
    C --> W
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class Q ask
```

## What a client sees

```mermaid
flowchart LR
    A["🏢 The agency"] -->|"chooses"| S["Some leads, a call,<br/>a deal, a file"]
    S --> C["👀 The client's people<br/>see only this"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
```
