# The staff dashboard

Where Caller Whale's own people look after the agencies. It is part of the website, after the second step.

**State:** built, needs work and review. Nothing on this page has been reviewed, and most screens were only looked at with made-up
data. Code: `apps/website` (the screens), `services/auth`, `services/crm-core`, `services/billing` and `services/alert-relay`.
What is left to build is in [the plan](../../../2-work/plans/in-depth/staff-dashboard.md).

## In pictures

### What is in it

```mermaid
mindmap
  root((Staff dashboard))
    Agencies
      Every agency, one page each
      Who may need a call
      Stops, caps, legal hold
    People
      One page per person
      Disable, sign out everywhere
      Staff roles and access history
    Reviews
      Account resets
      Reported invitations
      Shared do-not-call
      Status page, breach notices
      Second approvals
    Work
      Sales inbox, tasks, renewals
      Abuse, traceback, privacy requests
      Contracts, outages, on call
    Money
      Usage, profit, payments
      Plans ending, retention
    Running
      Monitoring
      Feature switches
      Announcements
      Keys, webhooks, connected apps
```

### A dangerous action

```mermaid
flowchart TB
    A["A dangerous action is asked for"] --> B{"Who asks?"}
    B -->|"The owner or cofounder,<br/>with a fresh second step"| R["✅ Done at once"]
    B -->|"A system admin"| W["Waits"]
    W --> D{"The owner or cofounder<br/>decides"}
    D -->|"Approves"| S{"May the asker<br/>still do it?"}
    S -->|"Yes"| R2["✅ Done once, as the asker"]
    S -->|"No"| X["❌ Refused"]
    D -->|"Refuses"| X
    W -->|"the asker takes it back,<br/>or 7 days pass"| X
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class R,R2 good
    class X stop
    class W wait
    class B,D,S ask
```

## Who may open it

| Role | May |
| --- | --- |
| **Owner, cofounder** (founders) | Everything. |
| **System admin** | Manage, but never approve a dangerous action. |
| **Support** | Work in it: incidents, invitation reports, support conversations, do-not-call. Manages nothing: no roles, money, agencies or announcements. |
| **Viewer** | Read the same pages; every change is refused. |

## The parts

| Part | What it does |
| --- | --- |
| **Agencies** | Every agency with search and filters, the ones that may need a call first. Each page: owner, plan, seats, people, teams, support, history, and calls, reached, callers and minutes over 30 days. |
| **People** | One page per person: account, second steps, devices, agencies, and private notes kept by staff. Disable, enable or sign out everywhere; never oneself or a founder. Support can also resend the confirmation email, send a password-reset link (to the person's own email) and sign someone out everywhere; a viewer only looks. |
| **Members** | Every member, searched, filtered, sorted and paged on the server (50 a page), so all are reachable. Number cards that filter (agency owners, joined this month, not seen in 30 days, two-step off, email not confirmed, not in an agency, disabled), a picker for one agency, columns that can be hidden and dragged, a ⋯ menu per row and a bar for the people picked, each showing only what the signed-in role may do. An owner's row opens their team. Only the owner and cofounder give memberships or export every member; system admins keep disable and enable. Every change is logged. A card per person on a phone. |
| **Reviews** | Account resets, reported invitations, shared do-not-call (staff search, add and download the shared numbers; a confirmed number is marked on every agency's leads within a minute), status page incidents and planned maintenance, breach notices, second approvals. |
| **Second approval** | Pausing an agency, giving a membership, breach notices, making a system admin, and management invitations that give system admin or an agency. The owner and cofounder do these at once, with a second step done just now; what other staff ask for waits for one of them. |
| **Calling and data** | Stop an agency's calls or texts, caps, legal hold, calling rules by area code, carrier standing, restores, shared learning, practice agencies (24 made-up leads, calls and texts stopped). **Captions and voicemail:** the owner picks, for every agency, how captions trade speed for accuracy (automatic, fastest, balanced, most accurate) and who tells a voicemail from a person (the server's setting, Telnyx standard or premium, our own detector, or off). Other staff see the choice. |
| **Work** | The sales inbox (contact form messages come in by themselves, kept 180 days), tasks, renewals, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, playbooks. These are records and reminders: they do not do the thing. |
| **Customer health** | A score, the first 90 days, plans ending. |
| **Usage and money** | Money by month (income and costs together, and what is left), usage by agency and month, profit, payments and failed payments, revenue movement, retention, CSV. Calls and texts are what the phone company charged, read from its records every hour; phone numbers, storage and payment fees are the prices entered under Costs per customer; the AI is what it really cost. Payments made in Stripe's test mode show as "Test, no money" and are never income ([D435](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). |
| **Costs and income** | Owner and cofounders only. Add a cost or other income with the day it is from, costs per customer (a phone number, a GB, a payment, and a call minute for months without the phone company's own charges), and a **Debts** tab: what the company owes and what is owed to it, with an owner, a cofounder, a staff member or someone outside (a bank, a lender, a customer). Each debt has a reason, amount, currency, start day, optional due day and note; payments are added as made, a debt is Paid at zero and Overdue past its due day; totals and a by-person list. Borrowing is not income and lending is not a cost: payments show on their own "Debt payments" column and leave "Left" alone. Every change goes in the access history ([D429](../../../2-work/plans/in-depth/all-in-one.md)). |
| **Search** | The top bar, or Ctrl+K: every page, tab and setting, open work, help articles, agencies, members, staff, invitations and support conversations. |
| **Feature switches** | Every switch, which agencies have it on, and a change log. |
| **Announcements** | To everyone, trials, one plan or chosen agencies. |
| **Connections and checks** | Keys, webhooks and connected apps across agencies with an off switch, shared devices, terms accepted, the sign-in service's missing settings. |
| **Heartbeats** | Backups, restore tests and test calls report in; a failure or a silence is emailed. Off until its token is set. |
| **Monitoring** | Server, containers, services, traffic, logs and alerts, with Grafana in the last tab. Grafana still decides the alerts. Off until its token is set; not tried against a real Prometheus or Loki. |
| **Support and feedback** | Help articles written by staff, drafted replies, "would you recommend us" answers. |
| **History** | Staff actions and access changes, kept two years. A word searched in the logs is recorded too. |
| **Emails to the founders** | Sensitive staff actions, an agency near its minutes, and a weekly summary. |

What the owner must still set: [owner settings](../../../2-work/owner-settings.md).
