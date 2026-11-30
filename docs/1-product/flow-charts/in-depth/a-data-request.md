# A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## The request

```mermaid
flowchart TB
    Q["Someone asks"] --> F["The owner or an admin finds every<br/>record with their phone or email"]
    F --> W{"What did they ask?"}
    W -->|"What do you hold?"| E["Export it as one file"]
    W -->|"Delete me"| D["Delete all of it"]
    D --> B["❌ Their number stays blocked,<br/>so they are not called again"]
    D --> K["Stays deleted after any restore"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class B stop
    class W ask
```
