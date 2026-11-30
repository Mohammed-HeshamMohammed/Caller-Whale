# AI and connections

`assistant`, `mcp`. Plan: [AI assistants and tool connections](../../plans/in-depth/ai-connectors.md).

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | — | [AI connectors](../../plans/in-depth/ai-connectors.md), phase 0 | Ahmed | | open |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | AI-02 | Phase 2 | Ahmed | | open |
| AI-04 | Outside tools, ClickUp first | AI-03 | Phase 3 | Ahmed | | open |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | AI-04 | Phase 4 | Ahmed | | open |
| AI-06 | The AI's price, and the shared-learning discount's final size | BIZ-08 | Steps 26, 45 | Mohammed | | open |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | — | Team plan | Ahmed | | open |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | AI-07 | Team plan | Ahmed | | open |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | AI-02 | [AI connectors](../../plans/in-depth/ai-connectors.md) | Ahmed | | open |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | AI-07 | Steps 26, 45 | Ahmed | | open |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (`scaffolds/ai-campaigns`) | LAW-18 | [AI](../../../1-product/what-it-is/in-depth/ai.md) | Ahmed | | open |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Needs | Source | Owner | Taken by | Status |
| --- | --- | --- | --- | --- | --- | --- |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up | — | `services/telnyx/captions.go`, `apps/crm/src/LiveCaptions.jsx` | Ahmed | | built |
| AI-12 | Lead summaries, drafted texts and emails, and "How do I..." (`assistant`) | — | `services/assistant/agent.go` (lead_summary, draft_text, draft_email, call_summary, howto) | Ahmed | | built |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | — | `services/assistant/script.go` | Ahmed | | built |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (`mcp`) | — | `services/mcp`, `services/auth/connectors.go` | Ahmed | | built |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | AI-01 | `services/auth/connectors.go`, `services/mcp` (whoami, plan_and_usage, list_people, request_change), the website's Connections tab | Mohammed | | built |
