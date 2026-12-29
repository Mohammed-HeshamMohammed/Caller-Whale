# The staff dashboard

Everything picked from the three rounds of research on 2026-11-30 (what other platforms give their own staff, and what US calling rules point to), with where each stands. A vendor's numbers are not facts, and nothing here is legal advice.

## Built

Built is not done: none of this has been reviewed. What to look at is in [to review](../../reviews/to-review.md).

| What | Where |
| --- | --- |
| A page for each person; disable, enable, sign out everywhere | Members, agency page, search |
| Emails to the founders about sensitive staff actions | by itself |
| Stop an agency's calls or texts; cap calls per lead, per day, at once (the agency's own line limit and per-lead limits are decided in the [calls standard](calls-and-texts/README.md), D401 and D410, not built) | agency page, Calling and data |
| Numbers outside the US and Canada closed unless opened; Caribbean and premium codes closed | `TELNYX_ALLOWED_PREFIXES` |
| Texts with link shorteners, refused topics or requests for secrets stopped | phone service, `content.go` |
| Legal hold: no lead of a held agency is deleted by any path | agency page |
| Traceback search across agencies | Work, Traceback requests |
| Carrier and texting standing, restores, shared learning | Calling and data |
| Sales inbox (contact form messages come in by themselves), tasks, renewals, agency notes, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, security answers, referral partners, feedback talks, playbooks | Work |
| Health score, first 90 days, plans ending | Customer health |
| Usage by agency and month, profit by agency, payments and failed payments, revenue movement, retention, CSV | Usage and money |
| Real AI cost by agency: each answer's tokens and OpenRouter's charge, from the in-app assistant and call summaries, added up by agency and month in the CRM and taken off what each agency leaves when the figures are in US dollars (CRM-48). Staff drafts and the website's assistant belong to no agency and are not counted | Usage and money, Profit by agency |
| Real cost of calls and texts by agency (D435): the phone service reads the phone company's records every hour and adds them up by day and agency; charges that name no agency show as "Not tied to one agency". Months without them are minutes at the owner's price. Phone numbers held are priced by the month | Usage and money, Profit by agency; Overview |
| Email to the founders when an agency passes 80% or all of its minutes | by itself |
| Keys, webhooks and connected apps across agencies, with an off switch; shared devices; terms accepted | Connections and checks |
| Backups, restore tests and test calls report in; a failure or a silence is emailed | `POST /v1/heartbeats/{name}` |
| Staff access review every three months | Manage access |
| A second approval for management invitations that give system admin or an agency of their own: the link does nothing until a founder approves. The owner's and cofounder's own never wait (D438), and either may decide any | Manage access, Reviews |
| Planned maintenance on the status page | Reviews, Status page |
| Many records changed at once; the same task, note or renewal for many agencies; saved views (kept in the browser); support lands on Work | Work, Agencies |
| A weekly email to the founders, on Monday from 07:00 UTC | by itself |
| "Would you recommend us", asked of owners and admins after 30 days and then every 90; a low answer is due in two days | the agency's dashboard; answers under Work, Feedback talks |
| Help articles written, changed or hidden by the staff | Support and feedback; shows on /help |
| A drafted reply to a support conversation, never sent by itself, at most 200 a day. The conversation goes to the AI. Off until set | `AUTH_ASSISTANT_URL`, `AUTH_ASSISTANT_TOKEN` |
| Calling rules by area code: hours, days, calls in a day, texts too if wanted. Empty until someone enters the lawyer's list | Calling and data, Calling rules |
| Practice agencies: 24 made-up leads, calls and texts stopped | Calling and data |
| Every service's missing settings, by name and by service: sign-in, notifications, messaging, the CRM, the assistant, learning and the dialer (CRM-48). One that cannot be asked is named with why. authz, mcp, the gateway, live, billing and the Python services are not covered: they have no optional settings, or none that turn a feature off | Connections and checks |
| Email bounces and complaints: a permanent bounce or a complaint stops email to that address, and an agency's rates move it through warned, limited and suspended; the owner is told and can appeal (CRM-10). Staff see every agency's rates, step and appeal, and clear a step (CRM-48) | Calling and data, Email standing; `EMAIL_SES_CONFIGURATION_SET` |
| A short explanation on each page | each page |

The kinds under **Work** are records and reminders. They do not do the thing: a business check does not block calling, an agency leaving is deleted by hand, a referral partner is not paid, and a number transfer is ordered with Telnyx.

## Left to build

| What | Waits for |
| --- | --- |
| Calling rules: what each state asks | the lawyer's list, entered as calling rules. A rule goes by the number's area code, not by where the person lives |
| Skip-tracing purpose and search log | which data sources are used, and what their contracts ask |
| State deletion lists (California and others) | whether Caller Whale is a data broker: the lawyer |
| View as an agency without asking its owner | the owner's decision. With the owner's leave it exists: they let support in for a time (Support access), and staff then see everything and change only settings |
| Allowed addresses or zero-trust for the staff dashboard | Cloudflare Access (an owner setting), or a separate staff site |
| Phone number list, Telnyx balance and bill check | the phone service's public host |
| Desktop releases: versions in use, gradual release, stop, minimum version | an update address of our own. Also needed before the repository goes private: the app downloads updates from this repository's releases |
| What is deployed and what waits for approval | a GitHub token (owner) |
| A test robot that signs in, calls and texts | accounts for it; it reports in through the heartbeats |
| Promo codes; paying referral partners | the payment provider's side |
| Feature use by agency; comparisons between agencies | agreement on what may be counted |
| Setup templates (ready scripts and material for a new agency) | a screen for scripts in the CRM: the service has them, the app shows none yet |
| A phone app for the staff | being picked; the dashboard already works at phone width in a browser |
