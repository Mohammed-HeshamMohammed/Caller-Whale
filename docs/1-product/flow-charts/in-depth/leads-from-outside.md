# Leads from outside

Website forms, keys for other tools, events out, and sending a lead to another agency. The product side is in [CRM](../../what-it-is/in-depth/crm.md).

**State:** in progress, not finished.

## Ways in and out

```mermaid
flowchart LR
    F["🌐 A form on the<br/>agency's website"] -->|"with the consent<br/>wording ticked"| L["Leads"]
    K["🔌 A key for another tool"] -->|"add and read<br/>leads and deals"| L
    L -->|"booked, won"| E["Events out to<br/>another system"]
    K -.-x X["⛔ A key never calls,<br/>texts or spends"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class X stop
```

## Sending a lead to another agency

```mermaid
flowchart TB
    A["The person agrees"] --> S["The lead is referred to another<br/>Caller Whale agency"]
    S --> W["Only name, phone, email, address<br/>and a note go, with any block"]
    W --> Q{"The other agency"}
    Q -->|"accepts"| OK["✅ A lead there"]
    Q -->|"declines"| NO["Stays here"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class Q ask
```
