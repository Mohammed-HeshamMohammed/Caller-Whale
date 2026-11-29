# Accounts, security and billing

Who someone is, what they may do, how the leads are kept safe, and how an agency pays.

## In pictures

### Layers that keep the leads safe

```mermaid
flowchart TB
    U["A person"] --> G["🚪 The gateway<br/>robot check, rate limits"]
    G --> S["🔑 Password or Google,<br/>then a second step"]
    S --> A["🏢 Only their agency's data,<br/>enforced by the database"]
    A --> R["👤 Only their role's leads"]
    R --> M["••• 1234 masked numbers"]
    M --> W["📝 Every open and export recorded,<br/>unusual access raises an alert"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

### Sessions and the second step

```mermaid
mindmap
  root((Signing in))
    Second step
      Authenticator app
      Code by email or Telegram
      Approval on another device
      Recovery codes
    Again every 7 days
      Owners, admins, team leads, staff
    Sessions
      30 days
      12 hours on a shared computer
      Never signed out on a call
```

### How money moves

```mermaid
flowchart LR
    A["🏢 The agency pays"] --> P["Paddle,<br/>the payment provider"]
    P -->|"tells Caller Whale"| C["Caller Whale records it:<br/>money never passes through"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class C person
```

## Accounts and sign-in

**State:** in progress, not finished. Code: `services/auth` (who someone is), `services/authz` (what they may do), `services/gateway`
(the one door to every server).

- **Sign in** with email and password, or with Google. The desktop app signs in through the person's own browser, never inside
  its window.
- **Sign-up is by invitation** for now. An invitation is tied to one email address and lasts an hour.
- **A second step:** an authenticator app, a code by email or Telegram, or approval on another device. Recovery codes for a lost
  phone. Owners, admins, team leads and staff give it again every 7 days. The owner can require it of everyone.
- **Sessions** last 30 days, or 12 hours on a shared computer. The owner sets an idle limit (8 hours by default). A caller on a
  call is never signed out.
- **Signing out of the website** signs the CRM out too.
- **One person, several agencies:** a person can belong to more than one agency and pick which one to work in.
- **Ownership** can be handed to another member, who must accept.
- **Support access:** Caller Whale's support can only look into an agency the owner opened to them, for the hours the owner chose.

## Protecting the leads

| Protection | What it does | State |
| --- | --- | --- |
| **Each agency sees only its own data** | Enforced by the database itself on every request, not only by the screens. | In progress |
| **Each role sees only its leads** | A caller sees their leads; a team lead their teams'. | In progress |
| **Masked numbers** | Anyone below team lead sees "••• 1234". The dialer still calls the real number. The owner can show a team full numbers. | In progress |
| **Who opened what** | Opening a lead and every export are recorded, kept 90 days by default. | In progress |
| **Unusual access** | Someone opening far more leads than usual raises an alert for the owner and is slowed down. Nothing is blocked. | In progress |
| **Bot protection** | The gateway checks for robots on sign-up and sign-in, rate-limits everyone, and pauses addresses that probe for things that are not there. | In progress |
| **Virus scan on files** | Every file on a lead is scanned before anyone can open it. | In progress |

## Billing

**State:** built (`services/billing`), needs work and review, and parked until the main steps are done. Checkout is not open.

- **Money never passes through Caller Whale.** The payment provider (Paddle) takes it; Caller Whale records what the provider says.
- **Plans** are planned as Solo, Duo, Team and Pro, with a trial for a new agency. Prices are drafts: see
  [pricing and market](../../pricing-and-market/README.md).
- **Call minutes, texts and AI use** are counted against the plan and against monthly budgets per team, person or client.
- **Seats:** when a smaller plan leaves more people than seats, the owner picks who stays.
- **Closing an agency** (by the owner) can be undone within 30 days.

## Diagram

[Signing in](../../flow-charts/detailed/sign-in.md).
