# A list comes in

**From a file to clean leads, ready to call.**

```mermaid
flowchart TB
    A["Pick any CSV or Excel file"] --> B["It is sent in small pieces"]
    B --> Q{"Readable?"}
    Q -->|"No"| X["❌ Told why"]
    Q -->|"Yes"| C["Say what each column is"]
    C --> D["Fake numbers dropped,<br/>best number first"]
    D --> E{"Same person twice?"}
    E -->|"Surely"| F["Made into one"]
    E -->|"Maybe"| G["You decide"]
    E -->|"Another team has them"| W["The owner decides"]
    E -->|"No"| H["A new lead"]
    F & G & W & H --> R["✅ Clean leads in the team"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R good
    class X stop
    class W wait
    class Q,E ask
```

The original file is never changed.

**Where it stands:** in progress, not finished. More detail: [a list comes in, in depth](../in-depth/list-import.md).
