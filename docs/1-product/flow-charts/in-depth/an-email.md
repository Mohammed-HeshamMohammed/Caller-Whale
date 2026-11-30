# An email with a lead

From setting up the agency's domain to a reply landing on the lead. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** built in crm-core, needs work and review. It needs Amazon's email service (SES) set up before it sends.

## Setting up the domain

```mermaid
flowchart TB
    O["Owner or admin adds<br/>the agency's domain"] --> R["Adds the DNS records<br/>Caller Whale gives"]
    R --> C{"Records found?"}
    C -->|"Not yet"| W["Waits; check again"] --> C
    C -->|"Yes"| P{"Postal address set?"}
    P -->|"No"| S["Set it first: every<br/>email carries it"] --> P
    P -->|"Yes"| OK["✅ Emails go out<br/>from that domain"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class OK good
    class W,S wait
    class C,P ask
```

## Sending and replies

```mermaid
sequenceDiagram
    actor P as Person
    participant Core as crm-core
    participant S as Amazon SES
    actor L as Lead
    P->>Core: Send an email to the lead
    alt No verified domain, no address, or the lead unsubscribed
        Core-->>P: Refused, with the reason
    else Allowed
        Core->>S: Plain text, signed, postal address, unsubscribe link
        S->>L: The email
        alt The lead replies
            L->>S: A reply
            S->>Core: The reply
            Core->>Core: On the lead, without the quoted email
            opt Nobody answers in 15 minutes
                Core->>Core: A task for the team lead
            end
        else The lead unsubscribes
            L->>Core: Presses the link and confirms
            Core->>Core: Address blocked for the whole agency
        else Nothing comes back
            Note over Core: A click on a link is counted, an open never is
        end
    end
```

Clicks are counted. Opens are never tracked. An unsubscribe blocks the address for the whole agency.
