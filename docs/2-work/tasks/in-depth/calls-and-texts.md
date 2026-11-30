# Calls and texts

`dialer-sms`, the six `telnyx-*` containers, `centrifugo`. Plan: [messaging, texting and calling](../../plans/in-depth/messaging-sms-voice.md).
Nothing calls or texts a real lead until the dialer leaves simulate mode and 10DLC is approved.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| TEL-01 | Learn the Telnyx setup as it runs today: simulate mode, the six containers, webhooks, budgets | — | [Coolify setup: dialer](../../../4-history/old-docs/operations/coolify-setup-dialer.md) | Rana | | open |
| TEL-02 | Open the real Telnyx account in the company's name and start 10DLC brand registration | BIZ-02 | Messaging plan step 0 | Rana | | open |
| TEL-03 | Decide who registers with the carriers: each customer's business under our account, and what we collect at sign-up | Rana's research | Messaging plan, decision 3 | Rana | | open |
| TEL-04 | 10DLC campaign per agency, with the lawyer's wording | TEL-02, LAW-10 | Step 39 | Rana | | open |
| TEL-05 | Move the dialer from simulate mode to real calls, one test agency first | TEL-02, SEC-03 | Messaging plan step 4 | Mohammed | | open |
| TEL-06 | Split traffic from `dialer-sms` onto the six `telnyx-*` containers | TEL-05 | [Service registry](../../../../contracts/services.md) | Mohammed | | open |
| TEL-07 | Each lead's own time zone for calling hours and scheduled texts | — | Steps 10, 21 | Mohammed | | open |
| TEL-08 | Number checks and number health | — | Step 21, D213-D216 | Mohammed | | open |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | — | Step 26, D285 | Ahmed | | open |
| TEL-10 | Tune complaint and opt-out rate limits with real traffic | TEL-05 | Step 39 | Rana | | open |
| TEL-11 | Budgets for bulk texts | — | Steps 10, 22 | Mohammed | | open |
| TEL-12 | Opt-out and consent rules for texts | LAW-09 | Steps 10, 25, D207-D209, D351, D353, D354 | Rana | | open |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | TEL-12 | Steps 25, 26, D352 | Ahmed | | open |
| TEL-14 | Test the microphone and browser calling inside the desktop app's window | — | Messaging plan step 0 | Reem | | open |
| TEL-15 | Wire the CRM's Calls screen to the dialer, so a click calls through it | — | [Turf#178](https://github.com/Mohammed-HeshamMohammed/Turf/pull/178) | Reem | Ahmed | in review |
| TEL-25 | Several lines at once, keeping dropped calls under 3% | TEL-05 | [Dialer and SMS](../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed | | open |
| TEL-26 | A second carrier (Twilio); the place for it is kept in the code | TEL-05 | [Dialer and SMS](../../../1-product/what-it-is/in-depth/dialer-and-sms.md) | Mohammed | | open |
| TEL-27 | Texts with leads in the Inbox, beside the team's chats | WEB-04 | [Team chat and inbox](../../../1-product/what-it-is/in-depth/team-chat-and-inbox.md) | Mohammed | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| TEL-16 | Click to call and auto dialing, tried with the simulator | — | `services/telnyx/calls.go` | Mohammed | | built |
| TEL-17 | Machine detection, voicemail drops and recording with its spoken notice | — | `services/telnyx/calls.go`, `outcome.go` | Mohammed | | built |
| TEL-18 | Listen, whisper, take over and transfer | — | `services/telnyx/calls.go`, `live.go` | Mohammed | | built |
| TEL-19 | Incoming calls: the lead's agent, then free agents, then team leads, then voicemail | — | `services/telnyx/calls.go` (incoming calls) | Mohammed | | built |
| TEL-20 | Texts: one thread per lead, takeovers, notes, templates, scheduled and bulk texts, the unanswered-text alert | — | `services/telnyx/threads.go`, `sms.go`, `schedule.go` | Mohammed | | built |
| TEL-21 | Consent to text, contact hours, carrier registration and texting standing | — | `services/telnyx/carrier.go`, `standing.go`, `schedule.go` | Rana | | built |
| TEL-22 | Budgets: every call and text checked with billing before it goes and charged after | — | `services/telnyx/budget.go`, `services/billing/callerwhale_billing/budgets.py` | Mohammed | | built |
| TEL-23 | Opt-outs by word rules: stop texts, stop calls, both, or wait for a person; START lifts | — | `services/telnyx/optout.go` | Mohammed | | built |
| TEL-24 | The built-in Telnyx simulator, with the scenario tests every call plays | — | `services/telnyx/sim.go`, `scenarios.go` | Mohammed | | built |
