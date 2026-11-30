# A person's data request

When someone asks what an agency holds on them, or asks to be deleted. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## The request

```mermaid
flowchart TB
    Q["Someone asks"] --> E["The owner or an admin enters it:<br/>their phone, email and the day"]
    E --> F{"Any record of them<br/>in the agency?"}
    F -->|"No"| N["Told so; the request is closed"]
    F -->|"Yes"| W{"What did they ask?"}
    W -->|"What do you hold?"| X["Exported as one file"]
    W -->|"Delete me"| O{"The owner, with their<br/>second step?"}
    O -->|"No"| R["❌ Refused"]
    O -->|"Yes"| H{"Agency under<br/>a legal hold?"}
    H -->|"Yes"| R
    H -->|"No"| D["Deleted from the CRM;<br/>the dialer removes calls and texts"]
    D --> B["❌ Their number and email stay blocked,<br/>so nobody contacts them again"]
    D --> K["Deleted again after any restore"]
    X --> Z["The request and its dates are kept"]
    B --> Z
    K --> Z
    N --> Z
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,B stop
    class Z good
    class F,W,O,H ask
```
