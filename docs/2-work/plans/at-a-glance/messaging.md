# Messaging, texting and calling at a glance

**Team chat, texts and calls with leads, built on what already exists. Telnyx is the first phone company.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## The steps

```mermaid
flowchart TB
    S0["Step 0: open the phone company account,<br/>start carrier registration"] --> S1["Step 1: team chat, live"]
    S1 --> S2["Step 2: texting a lead,<br/>opt-out, quiet hours"]
    S2 --> S3["Step 3: team notes beside<br/>the lead's messages"]
    S3 --> S4["Step 4: calling from the browser,<br/>auto dialing, the call log"]
    S4 --> S5["Step 5: group texts,<br/>only if customers ask"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class S1,S2,S4 wait
```

Amber: built on the server and tested with a pretend phone company, not finished. Blue: not started.

## Three rules

```mermaid
mindmap
  root((The rules))
    A team note can never leave by text
    The phone company never holds the history
    Email stays on the Mail page for now
```

## Phone companies, in order

```mermaid
flowchart LR
    T["Telnyx first"] --> W["Twilio second"]
    W --> R["A route table picks the cheapest<br/>that can do the job"]
```

The whole plan, with its rules and costs: [the plan](../in-depth/messaging-sms-voice.md) and [its detail](../in-depth/messaging-sms-voice-detail.md).
