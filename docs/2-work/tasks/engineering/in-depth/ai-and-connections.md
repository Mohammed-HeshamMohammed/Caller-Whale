# AI and connections

`assistant`, `mcp`. Plan: [AI assistants and tool connections](../../../plans/in-depth/ai-connectors.md).

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [0](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [AI connectors](../../../plans/in-depth/ai-connectors.md), phase 0 | Ahmed |  | open | — | — |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-02 | [AI connections Phase 2](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open | — | — |
| AI-04 | Outside tools, ClickUp first | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-03 | [AI connections Phase 3](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open | — | — |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-04 | [AI connections Phase 4](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open | — | — |
| AI-06 | The AI's price, and the shared-learning discount's final size | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | BIZ-08 | [Steps 26, 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Mohammed |  | open | — | — |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [4](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-07 | [Team plan](../../../../3-company/team/README.md) | Ahmed |  | open | — | — |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-02 | [AI connectors](../../../plans/in-depth/ai-connectors.md) | Ahmed |  | open | — | — |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [2](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-07 | [Steps 26, 45](../../../plans/in-depth/people-teams-chats-clients/README.md#build-order) | Ahmed |  | open | — | — |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (`scaffolds/ai-campaigns`) | [6](../../../plans/project-management/phases.md#what-each-phase-delivers) | LAW-18 | [AI](../../../../1-product/what-it-is/in-depth/ai.md) | Ahmed |  | open | — | — |

## Built, needs work and review

In the code and tested, but not done: each still needs work and review before it counts as done.

| ID | Task | Phase | Needs | Source | Owner | Taken by | Status | AI review | Human review |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up Reviewed (2026-12-11): a callback the lead asked for on a call ("call me back tomorrow at 5") was read in the agency's time zone and hours, so a Toronto lead of an agency in Los Angeles got a callback at 20:00 their time. It is now the lead's own time, from their number, moved into the hours that count for them (their region's law and the agency's hours). Tested in `TestReadingCaptionsForSignals`. Noted, not changed: the signals are word rules, so a lead's "don't call me until Tuesday" also suggests an opt-out; the agent confirms every one, and nothing blocks on its own. | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/telnyx/captions.go`, `apps/crm/src/LiveCaptions.jsx` | Ahmed |  | built | [#665](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/665) | — |
| AI-12 | Lead summaries, drafted texts and emails, and "How do I..." (`assistant`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/assistant/agent.go` (lead_summary, draft_text, draft_email, call_summary, howto) | Ahmed |  | built | — | — |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/assistant/script.go` | Ahmed |  | built | — | — |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (`mcp`) | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/mcp`, `services/auth/connectors.go` | Ahmed |  | built | — | — |
| AI-02 | Connector skeleton: OAuth in auth, consent page, Connections tab with Connect and Revoke, first tools | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | AI-01 | `services/auth/connectors.go`, `services/mcp` (whoami, plan_and_usage, list_people, request_change), the website's Connections tab | Mohammed |  | built | — | — |
| AI-16 | Drafted replies in support conversations, never sent by themselves | [1](../../../plans/project-management/phases.md#what-each-phase-delivers) | — | `services/auth/staff_tools.go`, `services/assistant`, [#240](https://github.com/Mohammed-HeshamMohammed/Caller-Whale/pull/240) | Ahmed |  | built | — | — |
