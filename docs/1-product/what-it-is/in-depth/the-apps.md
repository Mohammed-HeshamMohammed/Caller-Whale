# The apps

Caller Whale comes as several apps on one account. A person signs in once and sees the same leads everywhere.

| App | Where | What it is for | State |
| --- | --- | --- | --- |
| **Desktop app** | Windows (Mac later) | A full day of calling. The CRM, plus skip tracing on the computer. | In progress |
| **Web app** | app.callerwhale.com | The same CRM in the browser, from any computer, without installing anything. Signing in is required. | In progress |
| **Website** | callerwhale.com | Learning about Caller Whale, signing in, the account page, downloads, and the staff dashboard. | In progress |
| **Mobile app** | iOS and Android | Calls, texts and follow-ups away from the desk. | Planned, not started |
| **Lists app** (older) | Windows | Lists, areas and skip tracing on one computer, in a project folder. | Built, to review; replaced by the desktop app for most work |

## In pictures

### One account, every app

```mermaid
flowchart TB
    A(("One account,<br/>the same leads"))
    A --> D["Desktop app<br/>Windows<br/>In progress"]
    A --> W["Web app<br/>app.callerwhale.com<br/>In progress"]
    A --> S["Website<br/>callerwhale.com<br/>In progress"]
    A -.-> M["Mobile app<br/>❌ Planned"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class A hub
    class M wait
```

### Desktop and web: the same screens

```mermaid
flowchart TB
    C["apps/crm<br/>the CRM screens"] --> D["apps/crm-desktop<br/>a window, plus skip tracing<br/>and updates"]
    C --> W["apps/crm-web<br/>the browser"]
    D --> G["The gateway"]
    W --> G
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## Desktop and web: one CRM

The desktop and web apps are the **same screens** (`apps/crm`). The desktop app wraps them in a window (`apps/crm-desktop`, Tauri)
and adds what only a computer can do: running the skip tracing engine on the computer, downloads, and its own updates. The web
app packages the same screens for the browser (`apps/crm-web`).

There is also a **sample workspace**: the desktop app opened with made-up leads and no server, for demos and trying things out.

## The website

callerwhale.com (`apps/website`):

- **Home page and product pages** for visitors. Sign-up says "by invitation" for now.
- **Sign in, recovery and the account page:** name, phone, picture, linked Google or Apple sign-in, and the person's roles.
- **The dashboard:** the person's agencies and invitations; "Open the CRM".
- **The invitation page:** one page for every invitation link. Built, to review.
- **The staff dashboard:** for Caller Whale's founders, system admins, support and viewers, after their second step: agencies,
  people, reviews, work, money, calling and monitoring. Built, to review; see [the staff dashboard](staff-dashboard.md).
- **The helper chat** at the bottom right. See [AI](ai.md).

## Behind the apps

Every app talks to Caller Whale's servers through one door, the gateway. The [system map](../../flow-charts/in-depth/system-map.md) shows
every part and how they connect.
