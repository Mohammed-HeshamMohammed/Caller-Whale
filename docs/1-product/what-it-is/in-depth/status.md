# Where each part stands

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

Every part of Caller Whale and its state, in one table. The words are explained in
[the product README](../README.md#the-words-for-a-parts-state). Checked against the code. Nothing here has been reviewed: what waits is in [to review](../../../2-work/reviews/to-review.md). Update this page when a part changes
state.

> This page says what is **built**. Built is not done: everything built still needs work and review. Whether each server is running on the live server right now is in
> [operations](../../../3-company/operations/README.md).

## In pictures

### Parts by state

```mermaid
pie showData
    title The 76 parts on this page, none done
    "Built, to review" : 38
    "In progress" : 21
    "Planned" : 8
    "Built, simulator, to review" : 5
    "Decided, not built" : 2
    "Scaffold" : 1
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
| Skip tracing (on the server) | Built, to review | For the web app; checks a whole CRM list. |
| Finding new numbers for an owner | Planned | Must not be advertised. |
| Leads, tasks, notes, tags, files | In progress | |
| Handoffs, booking, deals, commissions | In progress | |
| Clients and client approval | In progress | |
| Google Calendar for closers | Built, to review | Needs Google's sign-in set up. |
| Reports and overviews | In progress | |
| Goals for the agency, a team or a person | Built, to review | |
| QA scorecards | Built, to review | Beside the older call reviews. |
| Shifts, attendance, timesheets | Built, to review | Counts once people set a status. Two sections, Timesheets and Shifts. |
| Statuses: Taking calls, Break, Meeting, Off | Built, to review | |
| The agency's own handoff form, filled during the call | Built, to review | |
| Team page: Activity, Goals, Call quality, Time & shifts tabs | Built, to review | Split into sections; the live board needs the phone's address. |
| Calls page and Leads page (queue, filters, call log, lead page) | Built, to review | |
| Give leads: who holds them, take back, random | Built, to review | |
| Website forms, keys, events out | In progress | |
| Referring a lead to another agency | In progress | |
| Leads map | In progress | The server finds each property's place from US Census data. |

## Calls and texts

| Part | State | Notes |
| --- | --- | --- |
| Click to call, auto dialing | Built, simulator, to review | |
| SIP logins, legs, transfers, codes and the webhook handler | Built, simulator, to review | No real voice yet; live needs the SIP connection. |
| Calls screen through the dialer | Built, to review | The web build is given the dialer's address; the dialer there runs the simulator. |
| Phone panel, Call button, live board | Built, to review | Says "not connected yet" until its own address is set. |
| Real calls to the team's own phones (Option B) | Built, to review | A demo shortcut, off until its numbers are set. |
| Several lines at once, predictive dialing | Decided, not built | Switches managers turn on; "Coming soon" for everyone until the lawyer answers ([dialing style](../../../2-work/plans/in-depth/calls-and-texts/02-dialing-style.md)). |
| The agreed incoming order and limits per lead | Decided, not built | The [calls and texts standard](../../../2-work/plans/in-depth/calls-and-texts/README.md), topics 1 and 2. |
| Recording, voicemail drops, machine detection | Built, simulator, to review | Voicemail drops Coming soon until the lawyer answers. |
| Our own voicemail detector, picked by the owner | Built, to review | Not yet proven on real calls. |
| Listen, whisper, take over, transfer | Built, simulator, to review | |
| Texts, threads, templates, scheduled and bulk | Built, simulator, to review | |
| Do-not-call | In progress | |
| Consent to text, contact hours, carrier registration | Built, to review | |
| Calling hours in the lead's own time zone | Built, to review | By the number's area code. |
| Calling rules by area code | Built, to review | Empty until the lawyer's list is entered. |
| Stops and caps per agency, closed countries, texts that may not go out | Built, to review | |
| Number health and rotation | Planned | |
| Second carrier (Twilio) | Planned | |
| Our own SIP server, machine detection, wholesale carriers | Planned | |
| Real calls through Telnyx | Planned | Next. |

## Talking and AI

| Part | State | Notes |
| --- | --- | --- |
| Team chat (Inbox) | In progress | |
| Announcements, chat search, attachments | Planned | |
| Email with leads (Mail) | Built, to review | Needs Amazon SES set up. |
| Caller Whale's own emails (codes, invites, reports) | In progress | |
| Texts, push and in-app notifications | Planned | |
| Live captions, suggestions, summaries, drafts | Built, to review | Captions and translation run on our own speech engine. |
| Website helper chat | In progress | |
| Drafted support replies | Built, to review | For staff. Off until set up. |
| AI assistants (MCP) | Built, to review | |
| AI campaigns | Scaffold | |

## Safety, data and money

| Part | State | Notes |
| --- | --- | --- |
| Sign-in, second step, sessions, invitations | In progress | |
| One sign-in for the website and the web app | Built, to review | |
| Invitation links, open links, names and cards | Built, to review | |
| Access history, end dates, requests, check-up | Built, to review | |
| Roles and what each may see | In progress | |
| Masked numbers, who-opened-what, unusual access | In progress | |
| Leads as CSV | In progress | |
| Call lists, mail lists, PDF reports | Built, to review | No button in the apps yet. |
| Restoring one agency (by staff) | Built, to review | |
| Recycle bin, restoring to a day the owner picks | Built, to review | |
| Data requests (access and delete) | In progress | |
| Legal hold | Built, to review | |
| Billing, plans, budgets | Built, parked, to review | Checkout is not open: nothing is on sale yet. Stripe is built beside Paddle with the owner's payment buttons on the website, and connected to a test account only. |

## Looking after the agencies

| Part | State | Notes |
| --- | --- | --- |
| Staff dashboard: agencies, people, reviews, search, switches, announcements | Built, to review | See [the staff dashboard](staff-dashboard.md). |
| Staff dashboard: Members page (search, filters, pages, support actions, notes) | Built, to review | |
| Costs and income: costs, other income, money by month, debts | Built, to review | Owner and cofounders only. |
| Shared do-not-call: staff list, add and download | Built, to review | |
| Staff roles Support and Viewer; second approval | Built, to review | |
| Staff work, customer health, usage and money | Built, to review | Records and reminders; they do not do the thing. |
| Backups and tests that report in | Built, to review | Off until its token is set. |
| Monitoring screens | Built, to review | Off until its token is set. |
