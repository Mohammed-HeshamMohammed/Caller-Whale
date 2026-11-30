# A team chat message

How a message in the Inbox reaches the rest of the team. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** in progress, not finished.

## A message, live

```mermaid
sequenceDiagram
    actor A as Sender
    participant App as CRM app
    participant M as messaging
    participant Z as authz
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>Z: Is the sender in this workspace?
    alt No
        M-->>App: Refused
    else Yes
        M->>M: Saves the message, and a row in its outbox
        M-->>App: Saved
        L->>M: Reads the outbox
        L-->>B: Something changed in this chat
        B->>M: Asks for the new messages
        M-->>B: The messages they may see
    end
```

## If the live link drops

```mermaid
flowchart TB
    S["The Inbox is open"] --> D{"Live link up?"}
    D -->|"Yes"| P["Messages arrive at once"] --> D
    D -->|"No"| Q["The Inbox asks the messaging<br/>service every few seconds"]
    Q --> OK["A missed message is<br/>only a short delay"]
    Q -->|"the link comes back"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P,OK good
    class Q wait
    class D ask
```
