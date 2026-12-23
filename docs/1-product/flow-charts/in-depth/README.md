# Flow charts in depth

Every flow with its rules, and which part of Caller Whale does each step. For the team building it. The plain-words versions
are in [at a glance](../at-a-glance/README.md).

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

| Flow | Shows | PDF |
| --- | --- | --- |
| [The path of a lead](lead-journey.md) | From a list someone brings in, to a won or lost deal. The at-a-glance version is in [how it works](../../what-it-is/at-a-glance/how-it-works.md); this one shows who does each step and where a lead can stop. | [PDF](../../../pdf-library/flow-charts/in-depth/lead-journey.pdf) |
| [A list import](list-import.md) | What happens between "upload" and "the leads are ready", and which part of Caller Whale does each step. The product side is in [lists and importing](../../what-it-is/in-depth/lists-and-importing.md). | [PDF](../../../pdf-library/flow-charts/in-depth/list-import.pdf) |
| [How a number is checked](skip-tracing.md) | What skip tracing does with each phone number of a lead. The product side is in [skip tracing](../../what-it-is/in-depth/skip-tracing.md). | [PDF](../../../pdf-library/flow-charts/in-depth/skip-tracing.pdf) |
| [A call](a-call.md) | What happens when a caller calls a lead, from the click to the result on the lead. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md). | [PDF](../../../pdf-library/flow-charts/in-depth/a-call.pdf) |
| [A lead calls back](incoming-call.md) | What happens when a lead calls one of the agency's numbers. | [PDF](../../../pdf-library/flow-charts/in-depth/incoming-call.pdf) |
| [SIP and the browser phone](sip-and-the-browser-phone.md) | How a person's voice gets on a call: the SIP login, the browser phone, the SIP legs and codes, and the webhook handler. | [PDF](../../../pdf-library/flow-charts/in-depth/sip-and-the-browser-phone.pdf) |
| [A text](a-text.md) | Sending a text to a lead, and what happens when the lead replies. The product side is in [dialer and SMS](../../what-it-is/in-depth/dialer-and-sms.md). | [PDF](../../../pdf-library/flow-charts/in-depth/a-text.pdf) |
| [A text thread](a-text-thread.md) | Who sends a lead's texts, who may take the thread over, and what happens to a reply nobody answers. | [PDF](../../../pdf-library/flow-charts/in-depth/a-text-thread.pdf) |
| [Stopping texts and calls](stopping-texts-and-calls.md) | What a lead's "stop" does, and how an agency's texting standing is kept. | [PDF](../../../pdf-library/flow-charts/in-depth/stopping-texts-and-calls.pdf) |
| [Getting ready to text](carrier-registration.md) | Every agency registers its texting brand and campaign with the US carriers (10DLC) through Telnyx before it texts. Calls do not need it. | [PDF](../../../pdf-library/flow-charts/in-depth/carrier-registration.pdf) |
| [Budgets for calls and texts](budgets.md) | How a call or a text is checked against the month's budgets before it goes, and charged after. | [PDF](../../../pdf-library/flow-charts/in-depth/budgets.pdf) |
| [A handoff, and booking a meeting](a-handoff.md) | Two ways a caller passes a ready lead to a closer. | [PDF](../../../pdf-library/flow-charts/in-depth/a-handoff.pdf) |
| [A deal](a-deal.md) | A deal from the first stage to won or lost, and who is credited. | [PDF](../../../pdf-library/flow-charts/in-depth/a-deal.pdf) |
| [An email with a lead](an-email.md) | From setting up the agency's domain to a reply landing on the lead. | [PDF](../../../pdf-library/flow-charts/in-depth/an-email.pdf) |
| [A team chat message](team-chat.md) | How a message in the Inbox reaches the rest of the team. | [PDF](../../../pdf-library/flow-charts/in-depth/team-chat.pdf) |
| [An invitation](an-invitation.md) | From making the link to the access ending. The product side is in [accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md#invitations). | [PDF](../../../pdf-library/flow-charts/in-depth/an-invitation.pdf) |
| [Signing in](sign-in.md) | How a person signs in, with the second step, and how each server then knows who they are. The product side is in [accounts, security and billing](../../what-it-is/in-depth/accounts-security-billing.md). | [PDF](../../../pdf-library/flow-charts/in-depth/sign-in.pdf) |
| [An export](exports.md) | Who may take leads out of Caller Whale, and what happens when they do. | [PDF](../../../pdf-library/flow-charts/in-depth/exports.pdf) |
| [Getting things back](getting-things-back.md) | Undoing mistakes, from one merge to a whole agency. | [PDF](../../../pdf-library/flow-charts/in-depth/getting-things-back.pdf) |
| [A person's data request](a-data-request.md) | When someone asks what an agency holds on them, or asks to be deleted. | [PDF](../../../pdf-library/flow-charts/in-depth/a-data-request.pdf) |
| [Leads from outside](leads-from-outside.md) | Website forms, keys for other tools, events out, and sending a lead to another agency. | [PDF](../../../pdf-library/flow-charts/in-depth/leads-from-outside.pdf) |
| [AI on a call and after](ai-help.md) | Where the AI helps, what it is sent, and who switches each part on. | [PDF](../../../pdf-library/flow-charts/in-depth/ai-help.pdf) |
| [Merging, archiving and deleting a lead](merge-and-archive.md) | Two copies of the same person, a lead put away, and a lead removed for good. | [PDF](../../../pdf-library/flow-charts/in-depth/merge-and-archive.pdf) |
| [A lead on the map](the-map.md) | How a lead gets its place on the map, and what the map shows. | [PDF](../../../pdf-library/flow-charts/in-depth/the-map.pdf) |
| [A client approves a list](client-approval.md) | When a client wants to see a list before anyone calls it. | [PDF](../../../pdf-library/flow-charts/in-depth/client-approval.pdf) |
| [The system map](system-map.md) | Every part of Caller Whale and how they connect. Each part is its own container, so one failing does not take the others down. Ports and jobs are in [the service registry](../../../../contracts/services.md). | [PDF](../../../pdf-library/flow-charts/in-depth/system-map.pdf) |

All of them in one: [as one page](all-in-one.md) and [as one PDF](../../../pdf-library/flow-charts/in-depth/flow-charts-in-depth.pdf).

Each chart starts with its state and links to the product page that explains the same part in words. When the code changes
how something works, change its chart in the same change.
