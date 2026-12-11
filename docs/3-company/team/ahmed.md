# Ahmed

**Co-lead with Mohammed · strongest in AI, agentic, CNN.** 26 tasks: 21 not built, 5 built and waiting for work and review; 5 reviewed by AI, 0 by a person.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What Ahmed owns

```mermaid
mindmap
  root((Ahmed))
    Owns
      Directs the engineers and builds with them
      the customer demo
      the dialer security review
      checks Reem's pull requests
      AI and agentic work, AI prompts
      specs and the API contract
    Answers for
      CRM screens and the website
      AI, agentic work and prompts
      Specs and the API contract
      Dialer security review
      Customer demo
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Ahmed's tasks
    "Not built" : 21
    "Built, to review" : 5
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | CRM screens and the website; AI, agentic work and prompts; Specs and the API contract; Dialer security review; Customer demo |
| **Does** | AI, agentic work and prompts; Specs and the API contract; Dialer security review; Customer demo; Pilot |
| **Is asked first** | Open decisions; Server features (Go) and architecture; Mobile app; Security review; Pre-merge checks and browser tests; Merging pull requests; Sales and first-line support; Go / no-go |

## The tasks

| ID | Task | Area | Phase | Status | Reviewed by |
| --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-04 | Outside tools, ClickUp first | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [2 Outside setup and legal](../../2-work/tasks/by-phase.md#2-outside-setup-and-legal) | Not built | — |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (scaffolds/ai-campaigns) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [6 After launch](../../2-work/tasks/by-phase.md#6-after-launch) | Not built | — |
| AI-17 | Our captions server runs in production: the captions app on Coolify at captions.callerwhale.com, reached only through the gateway (CAPTIONS_HOST: only the audio socket Telnyx opens, GET /media), the shared CAPTIONS_TOKEN in it and in the dialer, the dialer's CAPTIONS_STREAM_URL, its health watched with the other services, then one real call checked end to end (Telnyx's audio-streaming messages were written without its documentation, which this environment cannot reach) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-18 | More accurate captions, all on our own server: (1) each call's own hotwords (the lead's name, street and city, the agency's name and words like 'callback') given to the recogniser with beam search (sherpa-onnx create_stream(hotwords=…), modified_beam_search); (2) a second, more accurate pass over each finished line (sherpa-onnx's two-pass recipe: NVIDIA Parakeet TDT 0.6B int8 for English, CC-BY-4.0; Moonshine or Whisper tiny, MIT, if a core cannot keep up), with the streaming model kept for the words as they are said; (3) punctuation and capitals (sherpa-onnx's online English punctuation model); (4) noise removal for bad lines (sherpa-onnx's GTCRN speech enhancement), kept only if it measures better; (5) a word-error test set of recorded phone audio, run before any model change, with each change kept only if it lowers the error at the same speed. Begun (2026-12-11, #674): (2) is built: each finished English line is heard again by Parakeet TDT 0.6B v2, in the image at /models/en-final; on 25 call-like lines in synthetic voices as noisy 8 kHz phone audio, words wrong fell from 25.2% to 6.7% and names missed from 12 of 18 to 3, at about a quarter of a core per call. Beam search alone did not help (24.8%); the NeMo streaming model helped less (15.2%) at six times the work. The test is in services/captions/eval; it still needs recorded calls in place of the synthetic voices. Left: (1) hotwords, (3) punctuation for the words as they are said, (4) noise removal | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-19 | Translated captions, on our own server: the lead's finished lines shown in the agent's language too (first Spanish to English and English to Spanish), each translated line under the heard one and marked as a translation; the AI suggestions still read only the heard words. An open model run on CPU next to the captions server (candidates: Mozilla's Bergamot models from mozilla/firefox-translations-models, MPL-2.0, made for CPU; OPUS-MT through CTranslate2, CC-BY-4.0); each model's licence checked before it ships. Also: the Spanish speech model's licence (Banafo Kroko, on Hugging Face, not reachable here) checked, or a Spanish model with a known licence (NVIDIA Parakeet TDT 0.6B v3 or NeMo's multilingual fast conformer, both CC-BY-4.0) | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [Security](../../2-work/tasks/engineering/in-depth/security.md) | [4 Testing and pilot](../../2-work/tasks/by-phase.md#4-testing-and-pilot) | Not built | — |
| SPEC-01 | Read contracts/api-v1.yaml and contracts/events.md against the running gateway; list what is missing or out of date | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SPEC-02 | A spec template: the problem, who it is for, the screens, the API calls, the acceptance checks Reem tests | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| SPEC-03 | Specs for the next web screens Reem builds, one per screen, from the web rebuild | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [3 Screens and web rebuild](../../2-work/tasks/by-phase.md#3-screens-and-web-rebuild) | Not built | — |
| SPEC-04 | Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| SPEC-05 | The product numbers: sign-ups, active agencies, calls and texts per seat, as SQL queries with Reem, shown in Grafana with Magdy | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [5 Launch](../../2-work/tasks/by-phase.md#5-launch) | Not built | — |
| SPEC-06 | Learn enough Go to read the assistant and mcp services and change their prompts and tool lists, with Mohammed | [Product specs](../../2-work/tasks/product/in-depth/product-specs.md) | [0 Start and decisions](../../2-work/tasks/by-phase.md#0-start-and-decisions) | Not built | — |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | [Calls and texts](../../2-work/tasks/engineering/in-depth/calls-and-texts.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Not built | — |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up Reviewed (2026-12-11): a callback the lead asked for on a call ('call me back tomorrow at 5') was read in the agency's time zone and hours, so a Toronto lead of an agency in Los Angeles got a callback at 20:00 their time. It is now the lead's own time, from their number, moved into the hours that count for them (their region's law and the agency's hours). Tested in TestReadingCaptionsForSignals. Noted then: the signals are word rules, so a lead's 'don't call me until Tuesday' also suggested an opt-out (changed 2026-12-11, below). Completed (2026-12-11, compared with how carriers and agent-assist tools caption calls): the app's caption bar now shows the real call, both sides, named ('You' and the lead), with the words as they are said and each finished line after; a line the phone line was unsure of shows as unsure, and the bar says when captions are off or paused with the recording. The dialer asks Telnyx for both tracks with interim results, keeps who said each line and how sure the carrier was, reads signals from the lead's lines only (the agent saying 'call me back' is not the lead asking), and the app asks only for the lines after the last one it has. The owner or an admin can pick Spanish captions (D285); signals are read from English captions only. Tested in TestLiveCaptionsHearBothSidesAsTheyAreSaid and the app's call-captions tests. Our own captions (2026-12-11, the owner's decision: captions made on our servers, not taken from an outside transcription service): the new captions service (services/captions) hears the call on our servers with an open streaming speech model (sherpa-onnx, English model Apache 2.0); Telnyx only streams the call's audio to it, both sides, at an address the dialer signs per call; it sends each line to the dialer with a shared token, as it is said and when it is finished, with how sure it was. The carrier's transcription is no longer asked for. Spanish needs its model built into the image once its licence is checked. 'Don't call me until Tuesday', 'not till 5', 'busy until tomorrow' are now a callback at that time, not an opt-out (an opt-out said as well still counts). Tested in TestOnlyOurCaptionsServerFeedsCaptions, TestLiveCaptionsHearBothSidesAsTheyAreSaid, TestReadingCaptionsForSignals and the captions service's tests, one of which hears a real phone recording. To check before launch: Telnyx's media streaming settings on one real call, and the captions server's address published through the gateway. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-12 | Lead summaries, drafted texts and emails, and 'How do I...' (assistant) Reviewed (2026-12-11): the link check its drafts share with the website helper kept an address that only started like the site's; fixed with AI-13. Noted, not changed: a drafted text's length (under 300 characters) is asked of the model, not enforced; the agent sees and edits every draft, and nothing is sent from the assistant. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price Reviewed (2026-12-11): an AI reply was kept if it merely said it would not state a price: nothing checked, so a visitor who talked the model round got a price. An AI reply that states an amount of money is now replaced by a pointer to the pricing page. Also, a web address was kept when it only started like the site's, so https://callerwhale.com.evil.example reached the page; only the site's own scheme and host are kept now. Tested in TestTheWebsiteAIKeepsOnlyItsOwnLinksAndNeverAPrice. Noted, not changed: the visitor sends the whole conversation, the AI's earlier turns included, so they can put words in its mouth; the rules, the price check and the link check still hold. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (mcp) Reviewed (2026-12-11): no bug found in the mcp service. Every tool checks the connection's scope, auth checks the token and the person's access on every call (a sign-in kept 20 seconds), and no tool reaches calls, texts or money. Noted, not changed: the per-connection rate limit's memory is never cleared, which grows only with the number of connections. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |
| AI-16 | Drafted replies in support conversations, never sent by themselves Reviewed (2026-12-11): no new bug; its drafting was reviewed with CRM-47 (#365), which made the newest message always reach the AI. Noted, not changed: the customer's words go to the AI as facts, so a customer can try to steer the draft; the member of staff reads and changes every draft before sending. | [AI and connections](../../2-work/tasks/engineering/in-depth/ai-and-connections.md) | [1 Finish the server](../../2-work/tasks/by-phase.md#1-finish-the-server) | Built, to review | AI |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
