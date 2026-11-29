# All the plans, simply

**Five plans for work being built or about to be.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    subgraph G["Being built"]
        direction LR
        P["People, teams,<br/>chats and clients"]
        M["Messaging, texting<br/>and calling"]
        A["AI assistants and<br/>tool connections"]
    end
    subgraph N["Not started"]
        direction LR
        W["Web rebuild"]
        V["Provisioning service"]
    end
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class P,M,A wait
```


| Plan | Where it stands | Simply | In detail |
| --- | --- | --- | --- |
| People, teams, chats and clients | 33 of 54 steps built, 9 partly | [simply](people-teams-chats-clients.md) | [in detail](../detailed/people-teams-chats-clients/README.md) |
| Messaging, texting and calling | Chat, texts and calls built on the server, tested with a pretend phone company | [simply](messaging.md) | [in detail](../detailed/messaging-sms-voice.md) |
| AI assistants and tool connections | The connector is built; the rest is not started | [simply](ai-connections.md) | [in detail](../detailed/ai-connectors.md) |
| Provisioning service | Reserved, nothing built | [simply](provisioning.md) | [in detail](../detailed/provisioning-service.md) |
| Web rebuild | A draft for review, nothing started | [simply](web-rebuild.md) | [in detail](../detailed/web-rebuild/README.md) |
