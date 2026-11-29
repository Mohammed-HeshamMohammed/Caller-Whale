# Team chat and inbox

The team talks beside the leads: chats and groups in the **Inbox**, and email with leads in **Mail**. Chat and email are kept
apart on purpose: email keeps its own mailbox, threads and replies.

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
| Announcements | Built on the server; screens planned |
| Search | Planned |
| Attachments | Planned |
| Notifications when the app is closed | Planned |
| Texts with leads in the same Inbox | Planned (texts live in the dialer for now; see [dialer and SMS](dialer-and-sms.md)) |

## Email with leads (Mail)

**State:** built in `services/crm-core`. It needs Amazon's email service (SES) set up before it sends.

- **From the agency's own domain.** The owner or an admin adds the agency's domain (or a client's) and the DNS records Caller
  Whale gives them; once checked, emails go out from it.
- **Plain text, signed** "name | agency", ending with the agency's postal address and an unsubscribe link, as the law asks.
- **Replies land on the lead**, without the quoted email. A reply nobody answers within 15 minutes becomes a task for the team lead.
- **Clicks are counted; opens are never tracked.**
- **Unsubscribe** blocks the address for the whole agency.

## Email from Caller Whale itself

Sign-in codes, invitations, address confirmations and scheduled reports are sent by the notification service
(`services/notifications`), the only part of Caller Whale that holds a mail login. **In progress.** Texts, push and in-app notifications
from that service are planned.
