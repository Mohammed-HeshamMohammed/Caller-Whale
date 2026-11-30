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
    D->>B: Check only: the team, the person, the client
    alt Room left in all of them
        B-->>D: Yes
        D->>D: The call or text goes
        opt It was answered, or sent
            D->>B: Charge it once, talk time rounded up to the minute
        end
    else One is used up
        B-->>D: Refused, naming which one
        D-->>P: Why, and how to ask for more
        P->>B: Ask to raise it
    end
```

## Who sets them

```mermaid
flowchart TB
    O["Owner and admins set budgets<br/>per team, person or client;<br/>team leads for their people"] --> U["Calls, texts and AI<br/>use them up"]
    U --> Q{"Room left this month?"}
    Q -->|"Yes"| G["✅ It goes, then it is counted"] --> U
    Q -->|"No"| R["Refused, naming which budget"]
    R --> A["The person asks to raise it"]
    A --> D{"Whoever set it<br/>decides"}
    D -->|"Raises it"| U
    D -->|"Leaves it"| W["Waits for next month"] --> U
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class G good
    class R stop
    class W wait
    class Q,D ask
```
