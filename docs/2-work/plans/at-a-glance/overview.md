# All the plans at a glance

**Seven plans for work being built or about to be.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart TB
    P["People, teams,<br/>chats and clients"] -->|"who may see<br/>and text a lead"| M["Messaging, texting<br/>and calling"]
    P -->|"roles and records"| S["Staff dashboard"]
    P -->|"what an AI may do"| A["AI assistants and<br/>tool connections"]
    M -->|"how calls<br/>must work"| C["Calls and texts:<br/>the standard"]
    M -->|"numbers and minutes<br/>to buy"| V["Provisioning service"]
    S -->|"its screens move into"| W["Web rebuild"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class P,M,A,S,C wait
```


| Plan | Where it stands | At a glance | In depth |
| --- | --- | --- | --- |
| People, teams, chats and clients | 39 of 54 steps built, 10 partly | [at a glance](people-teams-chats-clients.md) | [in depth](../in-depth/people-teams-chats-clients/README.md) |
| Messaging, texting and calling | Chat, texts and calls built on the server, tested with a pretend phone company | [at a glance](messaging.md) | [in depth](../in-depth/messaging-sms-voice.md) |
| Calls and texts: the standard | Being agreed topic by topic; topics 1 and 2 are decided, not built | [at a glance](calls-and-texts.md) | [in depth](../in-depth/calls-and-texts/README.md) |
| AI assistants and tool connections | The connector is built; the rest is not started | [at a glance](ai-connections.md) | [in depth](../in-depth/ai-connectors.md) |
| Staff dashboard | Most of it built, none of it reviewed | | [in depth](../in-depth/staff-dashboard.md) |
| Provisioning service | Reserved, nothing built | [at a glance](provisioning.md) | [in depth](../in-depth/provisioning-service.md) |
| Web rebuild | A draft for review, nothing started | [at a glance](web-rebuild.md) | [in depth](../in-depth/web-rebuild/README.md) |
