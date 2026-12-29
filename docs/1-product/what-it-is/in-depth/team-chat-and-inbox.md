# Team chat and inbox

The team talks beside the leads: chats and groups in the **Inbox**, and email with leads in **Mail**. Chat and email are kept
apart on purpose: email keeps its own mailbox, threads and replies.

## In pictures

### How a chat message travels

```mermaid
flowchart TB
    A["A person writes"] --> M["messaging stores it,<br/>with a row in its outbox"]
    M --> Q{"Live link up?"}
    Q -->|"Yes"| L["The live server reads the outbox<br/>and tells the team's apps"]
    Q -->|"No"| P["The Inbox asks every<br/>few seconds"]
    L & P --> B["✅ In the team's Inbox"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class B good
    class P wait
    class Q ask
```

### An email with a lead

```mermaid
flowchart TB
    D{"The agency's domain checked, and<br/>the lead not unsubscribed?"} -->|"No"| N["❌ Not sent, with the reason"]
    D -->|"Yes"| S["Sent: plain text, signed,<br/>postal address, unsubscribe link"]
    S --> C{"What comes back?"}
    C -->|"A reply"| R["It lands on the lead"]
    C -->|"Unsubscribe"| X["❌ Address blocked<br/>for the whole agency"]
    C -->|"Nothing"| Z["Nothing to do"]
    R --> W{"Answered in 15 minutes?"}
    W -->|"Yes"| OK["✅ Answered"]
    W -->|"No"| T["A task for the team lead"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class N,X stop
    class OK good
    class T wait
    class D,C,W ask
```

### Where it stands

```mermaid
mindmap
  root((Chat and mail))
    In progress
      Chats and groups
      Replies, mentions, reactions
      Polls, unread counts
      Caller Whale's own emails
    Built, to review
      Email with leads, needs SES
      Texts in the Inbox, need registration
      Announcements on the server
      Conversation with a client
    Planned
      Search, attachments
      Notifications when closed
```

## Team chat (Inbox)

**State:** in progress, not finished. The CRM's Inbox reads and sends through the messaging service (`services/messaging`), and new
messages arrive live through the live server (`services/live`, Centrifugo). If the live connection drops, the Inbox asks again
every few seconds, so a missed message is only a short delay.

| Feature | State |
| --- | --- |
| Direct chats between two people of the agency | In progress |
| Groups | In progress |
| Replies, mentions, reactions, edits, deletes | In progress |
| Polls | In progress |
| Unread counts | In progress |
| One conversation between each client and the agency | Built, to review: sent, received and shown on both sides, and the owner and admins choose who is in it ([D448](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)) |
| Announcements | Built on the server, to review; screens planned |
| Search | Planned |
| Attachments | Planned |
| Notifications when the app is closed | Planned |
| Texts with leads in the same Inbox | Built, to review: sent, received and read in the Inbox and beside a call. They stay in the dialer, and the Inbox shows both ([D446](../../../2-work/plans/in-depth/people-teams-chats-clients/README.md)). Live texting waits for the carrier registration; see [dialer and SMS](dialer-and-sms.md) |

## Email with leads (Mail)

**State:** built in `services/crm-core` and connected to the CRM's Mail page, to review. It needs Amazon's email service (SES) set
up before it sends; until then Mail says that email to leads is not open yet.

- **From the agency's own domain.** The owner or an admin adds the agency's domain (or a client's) and the DNS records Caller
  Whale gives them; once checked, emails go out from it.
- **Plain text, signed** "name | agency", ending with the agency's postal address and an unsubscribe link, as the law asks.
- **Replies land on the lead**, without the quoted email. A reply nobody answers within 15 minutes becomes a task for the team lead.
- **Clicks are counted; opens are never tracked.**
- **Unsubscribe** blocks the address for the whole agency.

## Email from Caller Whale itself

Sign-in codes, invitations, address confirmations and scheduled reports are sent by the notification service
(`services/notifications`), the only part of Caller Whale that holds a mail login. **In progress.**

## Notifications outside the app

The same service tells people about their notifications outside the list. **Built (CRM-39); the settings screen is still to come.**
Each person chooses, for each category (work, personal, account and security):

- **Browser notifications** (on by default): only the kind of notification, never lead details;
- **Email at once** (on for account and security only): the notice's text and a link to the app;
- **A daily email digest** (on for work and personal): what is still unread, once a day in the morning;
- **Texts** (off by default): a short generic text to a number the person confirms with a code.

Any of them can be switched off, and a category switched off in the app reaches nobody anywhere. An open app also shows a new notice
at once (live updates through the live server).
