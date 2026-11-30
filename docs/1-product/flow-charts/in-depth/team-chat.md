# A team chat message

How a message in the Inbox reaches the rest of the team. The product side is in [team chat and inbox](../../what-it-is/in-depth/team-chat-and-inbox.md).

**State:** in progress, not finished.

## A message, live

```mermaid
sequenceDiagram
    actor A as Sender
    participant App as CRM app
    participant M as messaging
    participant L as live, Centrifugo
    participant B as The team's apps
    A->>App: Writes a message
    App->>M: Send
    M->>M: Store it
    M->>L: Publish to the chat
    L-->>B: The message, at once
```

## If the live link drops

```mermaid
flowchart LR
    D["Live link drops"] --> P["The Inbox asks the messaging<br/>service every few seconds"]
    P --> OK["A missed message<br/>is only a short delay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```
