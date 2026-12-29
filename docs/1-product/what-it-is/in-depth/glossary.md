# Words we use

The words Caller Whale uses, in its screens and its docs. Use these words, and use them this way.

## The words, by kind

```mermaid
mindmap
  root((Words we use))
    People
      Agency, owner, team
      Team lead, deputy
      Caller, closer, researcher
      Client
    Leads
      Lead, list, import
      Repeat, pool
      Stage, next step
    Calling
      Dialer, auto dialing
      Do-not-call, consent
      Voicemail drop
      SIP login, leg, webhook
    Running it
      Goal, scorecard, timesheet
      Founder, legal hold
    Closing
      Handoff, booking
      Deal, pipeline
```

## Every word

| Word | Means |
| --- | --- |
| **Agency** | One customer of Caller Whale: a calling team or company, with its owner, people, teams, leads and plan. In the code: *workspace* or *org*. |
| **Owner** | The one person who owns an agency. |
| **Team** | A group of people inside an agency, with its own team lead, leads and settings. |
| **Team lead** | The manager of a team. A **deputy** helps them. |
| **Caller** | Someone who calls and texts leads. In the code: *agent*. |
| **Closer** | Someone who takes a ready lead forward to a deal. |
| **Researcher** | Someone who brings lists in and checks them. |
| **Client** | Someone the agency calls for (an investor, a brokerage), who sees only what the agency shares. |
| **Lead** | An owner and a property: the person to call, about one property. One owner with three properties is three leads. |
| **List** | A file of leads brought into Caller Whale. In the screens: *source list*. In the code: *project* or *import*. |
| **Import** | Bringing a list in: upload, column mapping, tidying and repeats. |
| **Repeat** | Two rows or leads that are the same owner and property. In the code: *duplicate*. |
| **Pool** | A team's unassigned leads, which callers may claim when the team allows it. |
| **Stage** | Where a lead is: New, Contacted, Interested, Qualified, Closed. A deal has its own stages (see *pipeline*). |
| **Next step** | What happens next with a lead, and when. Every open lead has one. |
| **Callback** | A promise to call a lead again at a time; it becomes a task. |
| **Handoff** | Passing a lead to someone else. It moves only when they accept. |
| **Appointment** | A meeting booked in a closer's free time. A call logged "Transfer" also counts as one. |
| **Deal** | What a closer works towards, through the pipeline's stages to "Closed won" or "Closed lost". |
| **Pipeline** | The stages a deal goes through. By default: Qualified, Appointment, Offer preparation, Offer sent, Negotiation, Under contract, then Closed won or Closed lost. The agency or a client can set their own. |
| **Skip tracing** | In Caller Whale: checking and ranking the phone numbers a lead already has. Not finding new numbers. |
| **Best number** | The phone Caller Whale puts first for a lead: a good mobile before a landline before VoIP. |
| **Do-not-call (DNC)** | A number that must not be called (or texted). From the national registry, the agency's own block list, or Caller Whale's shared list. |
| **Block** | A do-not-call mark on one number, for calls, texts or both. |
| **Consent to text** | Proof that a lead agreed to get texts. Needed before any text goes. |
| **10DLC** | The US carriers' registration for texting from ordinary ten-digit numbers. Every agency registers its own brand. |
| **Auto dialing** | Calling the next lead from a list once the last call's result is saved, after a short countdown. Needs the shift on. |
| **Several lines at once** | Dialing 2 or 3 leads together and connecting to the first who answers. In the industry: *power* or *parallel dialing*. A switch managers turn on, "Coming soon" until the lawyer answers. |
| **Predictive dialing** | Dialing more leads than there are free callers, guessing how many will answer. Only for teams of at least 5; built last. |
| **Abandoned call** | A call a person answers but no caller joins within 2 seconds of their greeting. US rules allow at most 3%. |
| **Shift** | The time a person says they are working, started and ended with the shift indicator. Managers see it live. |
| **Meeting** | A status that counts as work but takes no calls; managers may set a limit. |
| **SIP** | The standard way phone systems set up calls over the internet. Caller Whale uses it to reach a person's browser phone. |
| **SIP login** | A person's own sign-in at the carrier for the browser phone. In the code: *agent credential*, *telephony credential*. |
| **SIP connection** | The place at Telnyx that SIP logins belong to. |
| **SIP address** | Where a SIP leg rings, like `sip:name@sip.telnyx.com`. |
| **SIP code** | The number a failed call comes back with: 486 busy, 404 not in service, and so on. |
| **SIP trunk** | A plain phone line bought over SIP. Planned, with our own SIP server. |
| **Leg** | One side of a call: the lead's, the agent's, a closer's, a team lead's. |
| **Browser phone** | The phone inside the app, over WebRTC (voice in the browser). |
| **Call Control** | Telnyx's way to dial, answer, transfer and hang up by request. |
| **Webhook** | A signed message the carrier sends when something happens. |
| **Wrap-up** | The moment after a call when the caller picks the result and the next step. |
| **Result** | What happened on a call: reached, no answer, voicemail, not interested, callback, do not call, transfer... In the code: *disposition* or *outcome*. |
| **Voicemail drop** | A recorded message left on an answering machine in one click. "Coming soon" until the lawyer answers. |
| **Machine detection** | Telling a person from an answering machine in the first seconds of an answer. Standard, premium, or our own later. |
| **Masked number** | A phone shown as "••• 1234" to people who should not see it whole. |
| **Second step** | The extra sign-in check after the password: an authenticator code, a code by email or Telegram, or approval on another device. In the code: *MFA*. |
| **Simulator** | A pretend Telnyx inside Caller Whale, used to try calls and texts end to end without real phone lines. |
| **Telnyx** | The phone carrier Caller Whale's calls and texts go through. |
| **Live board** | The managers' view of who is available, on a break or on a call, with the live calls. Shift and Meeting are decided, not built. |
| **Goal** | A number to reach per day, week or month, for the agency, a team or a person. |
| **Scorecard** | A checklist with points a call is scored against. |
| **Timesheet** | A person's worked and break time per day, corrected and approved by a manager. |
| **Open link** | An invitation without an email address: the first person to open it and sign in gets it. |
| **Founder** | Caller Whale's owner or cofounder. |
| **System admin, Support, Viewer, Tester** | Caller Whale's other staff roles; see [the staff dashboard](staff-dashboard.md#who-may-open-it). |
| **Second approval** | The owner's or cofounder's yes before a dangerous action another staff member asks for runs. Their own never wait. |
| **Legal hold** | Staff's mark on an agency: none of its leads can be deleted until it is lifted. |
| **Traceback** | A carrier or regulator asking who made a call. |
| **Practice agency** | An agency with made-up leads whose calls and texts stay stopped. |
| **Heartbeat** | A backup or a test reporting that it ran. |
| **Scaffold** | A part of the code that exists as an empty service, with nothing it should do built yet. |
| **Caller Whale** | Always two words, capital C and W. **Turf** is the old project name and stays inside the code only; the repository is named Caller-Whale. |
