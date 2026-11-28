# What works today

Every part of Caller Whale and its state, in one table. The words are explained in
[the product README](../README.md#the-words-for-a-parts-state). Checked against the code on **2026-11-29**. Update this page when a
part changes state.

> This page says what is **built**. Whether each server is running on the live server right now is in
> [operations](../../operations/README.md).

## The apps

| Part | State | Notes |
| --- | --- | --- |
| Desktop app | Works | Windows. Mac later. |
| Web app (app.callerwhale.com) | Works | Same screens as the desktop app. |
| Website (callerwhale.com) | Works | Sign-up is by invitation. |
| Mobile app | Planned | Not started. |
| Lists app (older) | Built | Replaced for most work by the desktop app. |

## Lists and leads

| Part | State | Notes |
| --- | --- | --- |
| Importing lists | Works | Upload, column mapping, tidying, repeats. |
| Skip tracing (on the computer) | Works | Desktop app. |
| Skip tracing (on the server) | Scaffold | |
| Finding new numbers for an owner | Planned | Must not be advertised. |
| Leads, tasks, notes, tags, files | Works | |
| Handoffs, booking, deals, commissions | Works | |
| Clients and client approval | Works | |
| Google Calendar for closers | Built | Needs Google's sign-in set up. |
| Reports and overviews | Works | |
| Website forms, keys, events out | Works | |
| Referring a lead to another agency | Works | |
| Leads map | Works | Server lookups are a scaffold. |

## Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator | The Calls screen still shows its demo. |
| Several lines at once | Planned | |
| Recording, voicemail drops, machine detection | Built, simulator | |
| Listen, whisper, take over, transfer | Built, simulator | |
| Texts, threads, templates, scheduled and bulk | Built, simulator | |
| Do-not-call | Works | |
| Consent to text, contact hours, carrier registration | Built | |
| The lead's own time zone and state rules | Planned | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Real calls through Telnyx | Planned | Next, after the Calls screen is wired. |

## Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | Works | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | Works | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built | |
| Website helper chat | Works | |
| AI assistants (MCP) | Built | |
| AI campaigns | Scaffold | |

## Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | Works | |
| Roles and what each may see | Works | |
| Masked numbers, who-opened-what, unusual access | Works | |
| Leads as CSV | Works | |
| Call lists, mail lists, PDF reports | Scaffold | |
| Restoring one agency (by staff) | Built | |
| Recycle bin, point-in-time restore | Scaffold | |
| Data requests (access and delete) | Works | |
| Billing, plans, budgets | Built, parked | Checkout is not open. |
