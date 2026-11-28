# The apps

Caller Whale comes as several apps on one account. A person signs in once and sees the same leads everywhere.

| App | Where | What it is for | State (2026-11-29) |
| --- | --- | --- | --- |
| **Desktop app** | Windows (Mac later) | A full day of calling. The CRM, plus skip tracing on the computer. | Built, released through its own workflow |
| **Web app** | app.callerwhale.com | The same CRM in the browser, from any computer, without installing anything. Signing in is required. | Works |
| **Website** | callerwhale.com | Learning about Caller Whale, signing in, the account page, downloads, and the staff dashboard. | Works |
| **Mobile app** | iOS and Android | Calls, texts and follow-ups away from the desk. | Planned, not started |
| **Lists app** (older) | Windows | Lists, areas and skip tracing on one computer, in a project folder. | Built; replaced by the desktop app for most work |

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
- **The staff dashboard:** for Caller Whale's owner, cofounder and system admins, after their second step: staff roles,
  invitation reports, and monitoring (Grafana, behind its own sign-in check).
- **The helper chat** at the bottom right. See [AI](ai.md).

## Behind the apps

Every app talks to Caller Whale's servers through one door, the gateway. The [system map](../../flow-charts/system-map.md) shows
every part and how they connect.
