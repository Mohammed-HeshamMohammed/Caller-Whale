# Caller Whale

**A place for real-estate and calling teams, with a dialer built in and the easiest workflow, so a team gets the most done.**

Six tools a calling team juggles, in one place. Every lead keeps an owner and a next step.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
flowchart LR
    S["📄 Spreadsheet"] --> CW
    D["📞 Dialer"] --> CW
    C["🗂️ CRM"] --> CW
    T["💬 Texting app"] --> CW
    K["📅 Calendar"] --> CW
    G["👥 Group chat"] --> CW
    CW(("🐋 Caller Whale"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    class CW hub
```

```mermaid
flowchart LR
    A["Bring in<br/>a list"] --> B["Clean it, check<br/>the numbers"] --> C["Share out<br/>the leads"] --> D["Call<br/>or text"]
    D --> E["Write down<br/>what happened"] --> F["Hand off or<br/>book a meeting"] --> G["Deal"]
    E -->|"Call back"| D
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef hub fill:#1E3A8A,stroke:#172554,color:#FFFFFF
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef stop fill:#FEE2E2,stroke:#DC2626,color:#7F1D1D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#4C1D95
    classDef person fill:#CCFBF1,stroke:#0D9488,color:#134E4A
```

## What the team gets

| The promise | How |
| --- | --- |
| **More calls per hour** | Click to call and auto dialing, with as few clicks as possible between calls. |
| **Nothing falls through** | Every lead has an owner and a dated next step. Callbacks come back on time. |
| **The manager sees everything** | Who is calling now, what happened on each call, the team's numbers, weekly reports. |
| **All in one place** | Lists, dialer, texts, CRM and team chat together. |
| **Calling rules built in** | Do-not-call, consent to text, contact hours and carrier registration, enforced by the product. |
| **Leads kept safe** | Two-step sign-in, roles, masked numbers, and a record of who opened what. |

## Who it is for

Calling teams and agencies first: **callers**, **researchers** who prepare lists, **closers** who take a ready lead forward and
**managers** who run the team. Also real-estate investors and wholesalers, solo operators, realtors, other call centers, and the
**clients** a team calls for, who see only what the team shares.

## The parts

| Part | What it does | State |
| --- | --- | --- |
| Importing lists | Any CSV or Excel; columns mapped, repeats merged, the original kept. | In progress |
| Skip tracing | Checks and ranks the numbers a list has; blocks do-not-call. | In progress (desktop) |
| CRM | Leads, tasks, handoffs, booking, deals, clients, reports. | In progress |
| Dialer and texts | Click to call, auto dialing, voicemail drops, recording, texts. | Tried with a simulator |
| Team chat, email | Chats and groups; email with leads from the agency's own domain. | Chat in progress; email built |
| AI | Live captions, suggestions, summaries, drafts; AI assistants. | Built |
| Apps | Desktop (Windows), web (app.callerwhale.com); mobile planned. | In progress |
