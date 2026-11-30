# Ahmed

**Co-lead with Mohammed · strongest in AI, agentic, CNN.** 17 tasks: 13 not built, 4 built and waiting for work and review.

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
    Answers for
      CRM screens and the website
      AI, agentic work and prompts
      Dialer security review
      Customer demo
```

## Where the tasks stand

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#0D9488'}}}%%
pie showData
    title Ahmed's tasks
    "Not built" : 13
    "Built, to review" : 4
```

## In the RACI chart

R does the work, A answers for it, C is asked first, I is told. The whole chart is on the [roles page](../../2-work/plans/project-management/roles.md).

| | Work |
| --- | --- |
| **Answers for** | CRM screens and the website; AI, agentic work and prompts; Dialer security review; Customer demo |
| **Does** | AI, agentic work and prompts; Dialer security review; Customer demo; Pilot |
| **Is asked first** | Open decisions; Server features (Go) and architecture; Mobile app; Specs and the API contract; Security review; Pre-merge checks and browser tests; Merging pull requests; Sales and first-line support; Go / no-go |

## The tasks

| ID | Task | Area | Status |
| --- | --- | --- | --- |
| AI-01 | The decisions the AI connections plan asks for, prepared as options | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-03 | CRM data for the connector: leads, notes, callbacks, tasks | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-04 | Outside tools, ClickUp first | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-05 | Limits per connection, owners' audit page, alerts, a kill switch per scope | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-07 | A test set for the assistant: real questions with the answer each must give, run before every prompt or model change | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-08 | The assistant's prompts kept in the repository, each change checked against AI-07 | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-09 | The MCP tools' names, descriptions and inputs, written so an AI picks the right one; checked with AI-07 | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-10 | The cost of each assistant answer (tokens per question), measured on AI-07 and given to Mohammed for AI-06 | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| AI-15 | AI campaigns: a message per lead, sent in steps, replies read (scaffolds/ai-campaigns) | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Not built |
| SEC-03 | Review the dialer before it leaves simulate mode: webhook signatures, budgets, who can call | [Security](../../2-work/tasks/in-depth/security.md) | Not built |
| SPEC-06 | Learn enough Go to read the assistant and mcp services and change their prompts and tool lists, with Mohammed | [Product specs](../../2-work/tasks/in-depth/product-specs.md) | Not built |
| TEL-09 | Captions on incoming calls; the agent's own words in captions; Spanish | [Calls and texts](../../2-work/tasks/in-depth/calls-and-texts.md) | Not built |
| TEL-13 | The AI reading replies and captions for opt-outs (today: word rules) | [Calls and texts](../../2-work/tasks/in-depth/calls-and-texts.md) | Not built |
| AI-11 | Live captions and suggestions on calls, with signals that pre-select the wrap-up | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Built, to review |
| AI-12 | Lead summaries, drafted texts and emails, and 'How do I...' (assistant) | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Built, to review |
| AI-13 | The website helper chat: a written script first, then an AI that never states a price | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Built, to review |
| AI-14 | AI assistants connect at mcp.callerwhale.com; nothing they do can call, text or spend (mcp) | [AI and connections](../../2-work/tasks/in-depth/ai-and-connections.md) | Built, to review |

This page is made by `tools/docs-tasks.py` from the roles page and the task lists: change those, then run `python tools/docs-tasks.py`.
