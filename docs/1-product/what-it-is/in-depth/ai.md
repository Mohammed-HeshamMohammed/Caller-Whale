# AI

Where Caller Whale uses AI, and the limits it keeps. The rule throughout: AI helps a person, it never acts on a lead by itself,
and it never spends money.

| Part | What it does | State |
| --- | --- | --- |
| **Live captions** | The call is written out while it happens, in a window beside the lead, on Caller Whale's own speech engine: no call audio or text goes to an outside company. The lead's words can be shown in a second language (English and Spanish), and captions can be tried without a call. The owner can require them for every call. | Built, to review |
| **Suggestions on a call** | The AI suggests what to say next. The owner turns it on; a team lead can turn it off for the team; a person can hide it. | Built, to review |
| **Lead summary** | A short summary of a lead's history. | Built, to review |
| **Drafted texts and emails** | The AI drafts; the person reads, changes and sends. Never a text to a blocked number. | Built, to review |
| **"How do I..."** | Ask how to do something in Caller Whale. Private, not kept. | Built, to review |
| **Drafted support replies** | In the staff dashboard, a drafted answer to a support conversation, never sent by itself, at most 200 a day. The conversation goes to the AI. Off until it is set up. | Built, to review |
| **Website helper** | The round button on callerwhale.com: common questions answered from a written script, the rest by an AI that sticks to Caller Whale and never states a price. | In progress |
| **AI assistants (MCP)** | Connect Claude, ChatGPT or Gemini to Caller Whale at `mcp.callerwhale.com`. The person picks which tools it may use; nothing it does can call, text or spend. | Built, to review |
| **AI campaigns** | AI writes a message for each lead, sends in steps and reads the replies. | Scaffold (`scaffolds/ai-campaigns`) |

## In pictures

### The rule: AI helps, a person acts

```mermaid
flowchart TB
    A["AI suggests,<br/>drafts or summarises"] --> P{"A person reads it"}
    P -->|"changes it, or<br/>takes it as it is"| S["✅ The person sends or saves"]
    P -->|"drops it"| N["Nothing happens"]
    A -->|"acting alone,<br/>spending money"| X["❌ Never"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class S good
    class X stop
    class P ask
```

### What the AI is sent

```mermaid
flowchart TB
    L["What the person<br/>may see"] --> F["Phone, email and<br/>address taken out"]
    F --> B{"Under the daily cap<br/>and the budget?"}
    B -->|"Yes"| AI["The AI"] --> D["A draft, for the person to read"]
    B -->|"No"| X["❌ Refused"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    class X stop
    class B ask
```

### Where it stands

```mermaid
mindmap
  root((AI))
    Built, to review
      Live captions
      Suggestions on a call
      Lead summary
      Drafted texts and emails
      Drafted support replies
      How do I
      AI assistants via MCP
    In progress
      Website helper
    Scaffold
      AI campaigns
```

## What the AI is sent

Only what the person may see, and **never** the lead's phone, email or address. Message text on the website helper is never
logged.

## What it costs

Each AI use is counted in billing: about a lead to its team and client, otherwise to the person. Budgets and a daily cap per
person stop it. (Billing is built and parked, and needs work and review.)

## Learning from lists

Two separate things, both off by default:

- **The learning store** (`services/learning`) keeps keyed hashes and shapes of imported data, never the leads themselves. An
  agency can opt out; a person can be erased.
- **Shared learning by agreement.** An owner can agree to share counts only: how often calls reach people at each hour of the week.
  No agency, person, number, client or text. A figure is shown only when at least three agencies make it up. Agreeing gives a
  discount on AI use.
