# AI

Where Caller Whale uses AI, and the limits it keeps. The rule throughout: AI helps a person, it never acts on a lead by itself,
and it never spends money.

| Part | What it does | State (2026-11-29) |
| --- | --- | --- |
| **Live captions** | The call is written out while it happens, in a window beside the lead. The owner can require it for every call. | Built |
| **Suggestions on a call** | The AI suggests what to say next. The owner turns it on; a team lead can turn it off for the team; a person can hide it. | Built |
| **Lead summary** | A short summary of a lead's history. | Built |
| **Drafted texts and emails** | The AI drafts; the person reads, changes and sends. Never a text to a blocked number. | Built |
| **"How do I..."** | Ask how to do something in Caller Whale. Private, not kept. | Built |
| **Website helper** | The round button on callerwhale.com: common questions answered from a written script, the rest by an AI that sticks to Caller Whale and never states a price. | Works |
| **AI assistants (MCP)** | Connect Claude, ChatGPT or Gemini to Caller Whale at `mcp.callerwhale.com`. The person picks which tools it may use; nothing it does can call, text or spend. | Built |
| **AI campaigns** | AI writes a message for each lead, sends in steps and reads the replies. | Scaffold (`scaffolds/ai-campaigns`) |

## What the AI is sent

Only what the person may see, and **never** the lead's phone, email or address. Message text on the website helper is never
logged.

## What it costs

Each AI use is counted in billing: about a lead to its team and client, otherwise to the person. Budgets and a daily cap per
person stop it. (Billing is built and parked.)

## Learning from lists

Two separate things, both off by default:

- **The learning store** (`services/learning`) keeps keyed hashes and shapes of imported data, never the leads themselves. An
  agency can opt out; a person can be erased.
- **Shared learning by agreement.** An owner can agree to share counts only: how often calls reach people at each hour of the week.
  No agency, person, number, client or text. A figure is shown only when at least three agencies make it up. Agreeing gives a
  discount on AI use.
