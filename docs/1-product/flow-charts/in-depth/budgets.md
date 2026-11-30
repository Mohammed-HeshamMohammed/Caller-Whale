# Budgets for calls and texts

How a call or a text is checked against the month's budgets before it goes, and charged after. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md).

**State:** built, needs work and review. Billing is built and parked, so budgets are not switched on yet.

## Checked before, charged after

```mermaid
sequenceDiagram
    actor P as Person
    participant D as dialer-sms
    participant B as billing
    P->>D: Call or text a lead
    D->>B: Check only: minutes or a text for the team, the person, the client
    alt Room left
        B-->>D: Yes
        D->>D: The call or text goes
        D->>B: Charge it once, a call's talk time rounded up to the minute
    else A budget is used up
        B-->>D: Budget reached
        D-->>P: Ask for more
    end
```

## Who sets them

```mermaid
flowchart LR
    O["👑 Owner and admins"] --> S["Budgets per team,<br/>person or client"]
    TL["🧭 A team lead"] --> S2["Budgets for<br/>their people"]
    U["Used up"] --> R["A request to raise it"] --> S
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class O,TL person
```
