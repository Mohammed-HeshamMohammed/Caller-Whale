# Where each part stands

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every part of Caller Whale and its state, in one table. The words are explained in
[the product README](../README.md#the-words-for-a-parts-state). Checked against the code. Update this page when a part changes
state.

> This page says what is **built**. Built is not done: everything built still needs work and review. Whether each server is running on the live server right now is in
> [operations](../../../3-company/operations/README.md).

## In pictures

### Parts by state

```mermaid
pie showData
    title The 46 parts on this page, none done
    "In progress" : 21
    "Planned" : 9
    "Built, to review" : 7
    "Built, simulator, to review" : 4
    "Scaffold" : 4
    "Built, parked, to review" : 1
```

## The apps

| Part | State | Notes |
| --- | --- | --- |
| Desktop app | In progress | Windows. Mac later. |
| Web app (app.callerwhale.com) | In progress | Same screens as the desktop app. |
| Website (callerwhale.com) | In progress | Sign-up is by invitation. |
| Mobile app | Planned | Not started. |
| Lists app (older) | Built, to review | Replaced for most work by the desktop app. |

## Lists and leads

| Part | State | Notes |
| --- | --- | --- |
| Importing lists | In progress | Upload, column mapping, tidying, repeats. |
| Skip tracing (on the computer) | In progress | Desktop app. |
| Skip tracing (on the server) | Scaffold | |
| Finding new numbers for an owner | Planned | Must not be advertised. |
| Leads, tasks, notes, tags, files | In progress | |
| Handoffs, booking, deals, commissions | In progress | |
| Clients and client approval | In progress | |
| Google Calendar for closers | Built, to review | Needs Google's sign-in set up. |
| Reports and overviews | In progress | |
| Website forms, keys, events out | In progress | |
| Referring a lead to another agency | In progress | |
| Leads map | In progress | Server lookups are a scaffold. |

## Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator, to review | The Calls screen still shows its demo. |
| Several lines at once | Planned | |
| Recording, voicemail drops, machine detection | Built, simulator, to review | |
| Listen, whisper, take over, transfer | Built, simulator, to review | |
| Texts, threads, templates, scheduled and bulk | Built, simulator, to review | |
| Do-not-call | In progress | |
| Consent to text, contact hours, carrier registration | Built, to review | |
| The lead's own time zone and state rules | Planned | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Real calls through Telnyx | Planned | Next, after the Calls screen is wired. |

## Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | In progress | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built, to review | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | In progress | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built, to review | |
| Website helper chat | In progress | |
| AI assistants (MCP) | Built, to review | |
| AI campaigns | Scaffold | |

## Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | In progress | |
| Roles and what each may see | In progress | |
| Masked numbers, who-opened-what, unusual access | In progress | |
| Leads as CSV | In progress | |
| Call lists, mail lists, PDF reports | Scaffold | |
| Restoring one agency (by staff) | Built, to review | |
| Recycle bin, point-in-time restore | Scaffold | |
| Data requests (access and delete) | In progress | |
| Billing, plans, budgets | Built, parked, to review | Checkout is not open. |
