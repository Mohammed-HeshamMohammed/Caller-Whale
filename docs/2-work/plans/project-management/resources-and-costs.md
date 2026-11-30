# Resources and costs

**The people, the services the project runs on and what costs money. Prices that are not known are marked so.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What it runs on

```mermaid
flowchart LR
    GH["GitHub: code,<br/>checks, releases"] --> CO["Coolify on one VPS:<br/>a container per service"]
    CF["Cloudflare: DNS<br/>and bot protection"] --> CO
    CO --> TX["Telnyx: calls<br/>and texts"]
    CO --> GR["Grafana:<br/>monitoring"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class CO hub
```

## Costs

| Item | When | Cost |
| --- | --- | --- |
| The VPS and Coolify | Now | The current server; new services fit on it |
| Telnyx numbers, minutes and texts | From the first real call | Per use; checked on our own account before the pilot |
| Carrier registration fees | Week 1 | To be confirmed on the Telnyx account |
| The do-not-call registry | Before calling | Set by the FTC each year; to be confirmed |
| The lawyer | Weeks 1 to 12 | To be agreed with the lawyer |
| Code signing for the desktop app | Weeks 10 to 14 | To be priced |
| AI use | From the pilot | Per use; budgets cap it per agency |

Each agency's own calls, texts and AI are paid by that agency's plan; budgets stop spend at its limit.

## People

| Who | Needed for |
| --- | --- |
| Mohammed | Decisions, the Go services, architecture, production approval, the company and bank, go / no-go |
| Ahmed | Directing the engineers, AI and agentic work, the dialer security review, the customer demo |
| Magdy | Engineering day to day, merging, the servers |
| Reem | The CRM screens, the website, data quality, pre-merge checks, browser tests |
| Rana | Specs, the API contract, compliance, carriers, Telnyx, 10DLC, numbers and SIP |
| JooJoo | Sales, demos, first-line support |
| Geeha | The mobile app |
| Joe | Security |

**Buddies:** Mohammed and Rana. Whenever Mohammed teams up on a piece of work, it is with Rana.
| Lawyer | Terms, privacy, DPA, calling and texting law |
| Pilot agency | Three weeks of real use |

Each person's role is on the [roles](roles.md) page.
