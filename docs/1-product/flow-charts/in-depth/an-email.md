# An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

## Setting up the domain

```mermaid
flowchart LR
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Checked?"}
    C -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    C -->|"Not yet"| W["⏸️ Waits"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class OK good
    class W wait
    class C ask
    class O person
```

## Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    Core->>S: Plain text, signed, postal address, unsubscribe link
    S->>L: The email
    L->>S: A reply
    S->>Core: The reply
    Core->>Core: On the lead, without the quoted email
    Note over Core: Nobody answers in 15 minutes, a task for the team lead
```

Clicks are counted. Opens are never tracked. An unsubscribe blocks the address for the whole agency.
