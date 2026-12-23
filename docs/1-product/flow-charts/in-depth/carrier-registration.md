# Getting ready to text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it texts. Calls do not need it. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits a company
    not_submitted --> code_needed: The owner submits as an individual
    code_needed --> brand_pending: The code from the text is entered
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> brand_pending: An individual registers a company
    approved --> campaign_failed: Suspended by the carriers
    approved --> [*]
```

## What it allows

```mermaid
flowchart TB
    S["✅ The agency may call"] --> K{"Company or individual?"}
    K -->|"A company"| B{"Brand verified?"}
    K -->|"An individual"| I["Enters the code<br/>texted to their mobile"] --> B
    B -->|"Refused"| F["Corrected and<br/>sent again"] --> B
    B -->|"Not yet"| N["Calls only"] -->|"checked every 10 minutes"| B
    B -->|"Yes"| P{"Campaign approved?"}
    P -->|"Refused"| G["Corrected and<br/>sent again"] --> P
    P -->|"Not yet"| O["Calls only"] -->|"checked every 10 minutes"| P
    P -->|"Yes, a company"| A["All its numbers are<br/>put on the campaign"] --> T["✅ The agency may text"]
    P -->|"Yes, an individual"| A1["One number is put<br/>on the campaign"] --> T
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S,T good
    class N,O,F,G wait
    class K,B,P ask
    class I person
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.

An individual who registers a company later keeps texting from the old registration until the new one is approved. Then every number moves to it and the old one is ended.
