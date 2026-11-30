# Provisioning service at a glance

**When a customer buys a plan, Caller Whale buys from the providers for them. Reserved: nothing is built.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## What it would do

```mermaid
flowchart LR
    P["💳 A customer pays for a plan"] --> B["Caller Whale buys a phone number<br/>and the minutes behind the plan"]
    B --> R["📝 A record of what was bought<br/>and what it cost"]
    Q["A workspace nears its allowance"] --> T["Extra minutes put in the bank<br/>before it runs out"]
    F["A purchase fails"] --> V["It shows, and can be retried"]
```

The whole plan: [Provisioning service](../in-depth/provisioning-service.md).
