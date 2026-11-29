# Where each part stands

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every part of Caller Whale and its state, in one table. The words are explained in
[the product README](../README.md#the-words-for-a-parts-state). Checked against the code. Update this page when a part changes
state.

> This page says what is **built**. Whether each server is running on the live server right now is in
> [operations](../../operations/README.md).

## In pictures

### Parts by state

```mermaid
pie showData
    title The 46 parts on this page
    "In progress" : 21
    "Planned" : 9
    "Built" : 7
    "Built, simulator" : 4
    "Scaffold" : 4
    "Built, parked" : 1
```

## The apps

| Part | State | Notes |
| --- | --- | --- |
| Desktop app | In progress | Windows. Mac later. |
| Web app (app.callerwhale.com) | In progress | Same screens as the desktop app. |
| Website (callerwhale.com) | In progress | Sign-up is by invitation. |
| Mobile app | Planned | Not started. |
| Lists app (older) | Built | Replaced for most work by the desktop app. |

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
| Google Calendar for closers | Built | Needs Google's sign-in set up. |
| Reports and overviews | In progress | |
| Website forms, keys, events out | In progress | |
| Referring a lead to another agency | In progress | |
| Leads map | In progress | Server lookups are a scaffold. |

## Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator | The Calls screen still shows its demo. |
| Several lines at once | Planned | |
| Recording, voicemail drops, machine detection | Built, simulator | |
| Listen, whisper, take over, transfer | Built, simulator | |
| Texts, threads, templates, scheduled and bulk | Built, simulator | |
| Do-not-call | In progress | |
| Consent to text, contact hours, carrier registration | Built | |
| The lead's own time zone and state rules | Planned | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Real calls through Telnyx | Planned | Next, after the Calls screen is wired. |

## Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | In progress | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | In progress | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built | |
| Website helper chat | In progress | |
| AI assistants (MCP) | Built | |
| AI campaigns | Scaffold | |

## Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | In progress | |
| Roles and what each may see | In progress | |
| Masked numbers, who-opened-what, unusual access | In progress | |
| Leads as CSV | In progress | |
| Call lists, mail lists, PDF reports | Scaffold | |
| Restoring one agency (by staff) | Built | |
| Recycle bin, point-in-time restore | Scaffold | |
| Data requests (access and delete) | In progress | |
| Billing, plans, budgets | Built, parked | Checkout is not open. |
