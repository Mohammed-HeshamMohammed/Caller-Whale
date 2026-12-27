# The system map

Every part of Caller Whale and how they connect. Each part is its own container, so one failing does not take the others down.
Ports and jobs are in [the service registry](../../../../contracts/services.md).

**State:** everything drawn is built, except the mobile app (amber: planned). The scaffolds are listed below the
map.

## Layers

```mermaid
flowchart TB
    subgraph L1["The apps people use"]
        direction LR
        Desk["Desktop app<br/>(+ skip tracing engine)"]
        Web["Web app<br/>app.callerwhale.com"]
        Site["Website<br/>callerwhale.com"]
        AIA["AI assistants"]
        Mob["Mobile app<br/>planned"]
    end
    GW["The gateway: the one door<br/>tokens, rate limits, robot check"]
    subgraph L3["Behind it, private"]
        direction LR
        Auth["auth + authz<br/>who someone is,<br/>what they may do"]
        CRM["crm-core<br/>+ crm-merge, crm-outbox<br/>the CRM"]
        Imp["importing-lists<br/>+ importing-worker<br/>lists"]
        Tel["dialer-sms<br/>calls and texts"]
        Chat["messaging + live<br/>team chat"]
        Mcp["mcp<br/>AI assistants"]
        More["notifications, billing,<br/>assistant, learning"]
    end
    Desk & Web & Site & AIA --> GW
    Mob -.->|"later"| GW
    GW --> Auth & CRM & Imp & Tel & Chat & Mcp & More
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class Mob wait
```

The services use these outside providers:

```mermaid
flowchart LR
    CW["Caller Whale's<br/>services"] --> Tel["dialer-sms"] -->|"calls, texts"| Telnyx["Telnyx"]
    Telnyx -->|"signed webhooks"| Tel
    Apps["The apps' browser phone"] -->|"asks for a SIP login"| Tel
    Apps <-->|"voice: SIP over WebRTC"| Telnyx
    CW --> Auth["auth"] -->|"passwords, Google<br/>and Apple sign-in"| Firebase["Firebase"]
    Auth -->|"codes"| Tg["Telegram"]
    CW --> GW["gateway"] -->|"robot check"| Re["Google reCAPTCHA"]
    CW --> CRM["crm-core"] -->|"email to leads"| SES["Amazon SES"]
    SES -->|"replies"| CRM
    CRM -->|"busy times, events"| GC["Google Calendar"]
    CW --> As["assistant"] -->|"drafts, summaries"| AI["AI providers"]
    CW --> Notif["notifications"] -->|"Caller Whale's emails"| SMTP["Mail server"]
    CW --> Bill["billing"]
    Paddle["Paddle and Stripe"] -->|"signed messages<br/>about payments"| Bill
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CW hub
```

Paddle and Stripe also send billing signed messages about payments, through the gateway.

## Who talks to whom inside

Who asks what a person may do:

```mermaid
flowchart LR
    GW["gateway"] --> Authz["authz:<br/>may this person?"]
    Auth["auth"] --> Authz
    Core["crm-core"] --> Authz
    Tel["dialer-sms"] --> Authz
    Msg["messaging"] --> Authz
    Bill["billing"] --> Authz
    Mcp["mcp"] -->|"whose token is this?"| Auth
    GP["grafana-proxy"] -->|"who is this,<br/>and their role?"| Auth
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Calls, lists and leads, and team chat:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"may they call? log the call,<br/>status changes"| Core["crm-core"]
    Wk["importing-worker"] -->|"rows, ready to merge"| Core
    Wk -->|"fetches the pieces"| Imp["importing-lists"]
    Imp -->|"may they import?"| Core
    Core -->|"hashes and shapes, if on"| Learn["learning"]
    Core -->|"live updates for the CRM"| Apps["The apps"]
    Live["live (Centrifugo)"] -->|"reads the outbox"| Msg["messaging"]
    Live -->|"live chat"| Apps
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Money and AI:

```mermaid
flowchart LR
    Tel["dialer-sms"] -->|"minutes and texts"| Bill["billing"]
    Tel -->|"call summaries"| As["assistant"]
    Core["crm-core"] -->|"AI uses, storage"| Bill
    Core -->|"summaries, drafts"| As
    Auth["auth"] -->|"plans, usage"| Bill
    Auth -->|"drafted support replies"| As
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

Emails and watching:

```mermaid
flowchart LR
    Core["crm-core"] -->|"reports"| Notif["notifications"]
    Auth["auth"] -->|"codes, invitations, alerts"| Notif
    Auth -->|"monitoring numbers"| Relay["alert-relay"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
```

## Not drawn above

| Part | What it is | State |
| --- | --- | --- |
| crm-places, skip-tracing | Servers beside crm-core: one places leads on the map from US Census data, one checks a CRM list's numbers | Built, to review |
| ai-campaigns, backup-restore, leads-map | Future services in `scaffolds/` | Scaffolds, never deployed |
| Grafana, Prometheus, Loki, grafana-proxy, alert-relay | Watching the system run; staff only, behind their own sign-in check. The staff dashboard's monitoring screens read through alert-relay | Built, to review |

## The rules the map follows

1. **One door.** Only the gateway has a public address. Everything else is on the private network.
2. **Each part owns its data.** Its own database or schema, and its own login. No part reads another's tables.
3. **Tokens, not calls.** Every part checks a person's token with auth's public keys, instead of asking auth each time.
4. **One sender of Caller Whale's emails.** Only notifications holds a mail login.
5. **Money never passes through.** Paddle or Stripe takes payments; billing records what their signed messages say.
6. **Separate on purpose.** Calls and texts each get their own containers when the split is finished, so a burst of texts never
   delays a call.
