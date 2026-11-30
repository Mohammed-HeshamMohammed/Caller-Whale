# The system map

Every part of Caller Whale and how they connect. Each part is its own container, so one failing does not take the others down.
Ports and jobs are in [the service registry](../../../../contracts/services.md).

**State:** everything drawn is built, except the mobile app (dashed: planned). The scaffolds are listed below the
map.

## Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants<br/>via mcp"]
        Mob["Mobile app"]:::later
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["The services behind it (private network)"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    GW --> Auth & CRM & Imp & Tel & Chat & More
    classDef later stroke-dasharray: 5 5
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

The services use these outside providers:

```mermaid
flowchart LR
    Tel["dialer-sms"] --> Telnyx["Telnyx<br/>phone carrier"]
    Auth["auth"] --> Firebase["Firebase<br/>passwords"]
    CRM["crm-core"] --> SES["Amazon SES<br/>email to leads"]
    Notif["notifications"] --> SMTP["Mail server<br/>Caller Whale's emails"]
    Bill["billing"] --> Paddle["Paddle<br/>payments"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

Paddle also sends billing signed messages about payments, through the gateway.

## Who talks to whom inside

```mermaid
flowchart LR
    Imp["importing-lists"] --> Wk["importing-worker"] --> Core["crm-core"]
    Tel["dialer-sms"] -->|"may they call? log the call"| Core
    Tel -->|"minutes and texts"| Bill["billing"]
    Core -->|"what may they do?"| Authz["authz"]
    Auth["auth"] --> Authz
    Bill --> Authz
    Core -->|"emails, reports"| Notif["notifications"]
    Auth -->|"codes, invitations"| Notif
    Core --> Learn["learning"]
    Msg["messaging"] --> Live["live"]
    Tel -->|"status changes"| Core
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| ai-campaigns, exports, backup-restore, leads-map, skip-tracing (server) | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

## The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle takes payments; billing records what Paddle's signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
