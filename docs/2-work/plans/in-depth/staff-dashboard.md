# The staff dashboard

Everything picked from the three rounds of research on 2026-11-30 (what other platforms give their own staff, and what US calling rules point to), with where each stands. A vendor's numbers are not facts, and nothing here is legal advice.

## Built

| What | Where |
| --- | --- |
| A page for each person; disable, enable, sign out everywhere | Members, agency page, search |
| Emails to the founders about sensitive staff actions | by itself |
| Stop an agency's calls or texts; cap calls per lead, per day, at once | agency page, Calling and data |
| Numbers outside the US and Canada closed unless opened; Caribbean and premium codes closed | `TELNYX_ALLOWED_PREFIXES` |
| Texts with link shorteners, refused topics or requests for secrets stopped | phone service, `content.go` |
| Legal hold: no lead of a held agency is deleted by any path | agency page |
| Traceback search across agencies | Work, Traceback requests |
| Carrier and texting standing, restores, shared learning | Calling and data |
| Sales inbox (contact form messages come in by themselves), tasks, renewals, agency notes, abuse, traceback, privacy requests, business checks, contracts, agencies leaving, number transfers, outage reviews, on call, partner companies, security answers, referral partners, feedback talks, playbooks | Work |
| Health score, first 90 days, plans ending | Customer health |
| Usage by agency and month, profit by agency, payments and failed payments, revenue movement, retention, CSV | Usage and money |
| Email to the founders when an agency passes 80% or all of its minutes | by itself |
| Keys, webhooks and connected apps across agencies, with an off switch; shared devices; terms accepted | Connections and checks |
| Backups, restore tests and test calls report in; a failure or a silence is emailed | `POST /v1/heartbeats/{name}` |
| Staff access review every three months | Manage access |
| Planned maintenance on the status page | Reviews, Status page |

The kinds under **Work** are records and reminders. They do not do the thing: a business check does not block calling, an agency leaving is deleted by hand, a referral partner is not paid, and a number transfer is ordered with Telnyx.

## Left to build

| What | Waits for |
| --- | --- |
| Calling rules by state (hours, days, calls per day) | the lawyer's list; the caps and the stop are there to build on |
| Skip-tracing purpose and search log | which data sources are used, and what their contracts ask |
| State deletion lists (California and others) | whether Caller Whale is a data broker: the lawyer |
| View as an agency, read only | a read-only token every service honours; its own design and review |
| Allowed addresses or zero-trust for the staff dashboard | Cloudflare Access (an owner setting), or a separate staff site |
| Real AI cost by agency | the assistant must report tokens, not only uses |
| Email bounces and complaints | the mail provider's webhooks |
| Phone number list, Telnyx balance and bill check | the phone service's public host |
| Desktop releases: versions in use, gradual release, stop, minimum version | an update address of our own. Also needed before the repository goes private: the app downloads updates from this repository's releases |
| What is deployed and what waits for approval | a GitHub token (owner) |
| A test robot that signs in, calls and texts | accounts for it; it reports in through the heartbeats |
| Promo codes; paying referral partners | the payment provider's side |
| Feature use by agency; comparisons between agencies | agreement on what may be counted |
| Actions on many agencies at once; saved views; a home page per role | which ones are really repeated |
| AI helper for staff; setup templates; practice agency; help article editor; guided tips; phone version | being picked |
| Customer surveys sent by themselves; a weekly email to the founders | being picked |
| A second approval for management invitations that give system admin or an agency | the owner's answer |
| Settings check: which settings each service is missing, by name | being picked |
