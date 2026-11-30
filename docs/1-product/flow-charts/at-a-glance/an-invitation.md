# An invitation

**One link gives the access.**

```mermaid
flowchart TB
    A["Someone is invited"] --> P{"Needs an<br/>approval first?"}
    P -->|"Yes"| W["Waits"]
    W -->|"Refused"| X["❌ The link never works"]
    W -->|"Approved"| L["The link"]
    P -->|"No"| L
    L --> O["They open it, and sign in<br/>or make an account"]
    O --> OK["✅ They are in"]
    OK --> E["Ends on its date,<br/>if it has one"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class X stop
    class W wait
    class P ask
```

**Where it stands:** built, needs work and review. More detail: [an invitation, in depth](../in-depth/an-invitation.md).
