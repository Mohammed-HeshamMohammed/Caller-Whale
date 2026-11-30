# Getting ready to call and text

Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it calls or texts. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built and tried with the simulator, needs work and review.

## The registration

```mermaid
stateDiagram-v2
    [*] --> not_submitted
    not_submitted --> brand_pending: The owner submits the business
    brand_pending --> brand_failed: Refused
    brand_failed --> brand_pending: Corrected and sent again
    brand_pending --> campaign_pending: Brand verified
    campaign_pending --> campaign_failed: Refused
    campaign_failed --> campaign_pending: Corrected and sent again
    campaign_pending --> approved: Campaign provisioned
    approved --> [*]
```

## What it allows

```mermaid
flowchart LR
    B["Brand verified"] --> C["📞 The agency may call"]
    P["Campaign provisioned"] --> T["💬 The agency may text;<br/>its numbers are put on the campaign"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Telnyx's 10DLC messages make the dialer read the registration again, and every 10 minutes it checks what is still on its way.
