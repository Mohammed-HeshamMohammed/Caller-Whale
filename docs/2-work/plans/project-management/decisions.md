# Decisions

**Decisions still open. Each one, once made, gets a D-number in the decision list.**

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

```mermaid
mindmap
  root((Open decisions))
    AI connections
      Connector now or after crm-data
      Which assistant first
      The name mcp.callerwhale.com
      Which plans get connectors
      Who gives the MyVirtualTracker API
    Messaging
      Centrifugo or Twilio Conversations
      Who registers with the carriers
      Mixed threads in the first release
```

| # | Decision | Plan | Needed by | Status |
| --- | --- | --- | --- | --- |
| 1 | Grow the AI connector now, or wait for crm-data | AI connections | After launch | Open |
| 2 | Which assistant first: Claude, ChatGPT or Gemini | AI connections | After launch | Open |
| 3 | `mcp.callerwhale.com` as the name, with its DNS and Coolify entries | AI connections | After launch | Open; the gateway and the `mcp` service already use the name |
| 4 | Who at MyVirtualTracker can give the API documentation | AI connections | After launch | Open |
| 5 | Which plans get connectors | AI connections | After launch | Open |
| 6 | Team chat on Centrifugo, or Twilio Conversations | Messaging | W02 | Open |
| 7 | Who registers with the carriers: each customer's business under our account | Messaging | W01 | Open |
| 8 | Mixed threads in the first release, or later | Messaging | W02 | Open |
| — | Telnyx first, Twilio as backup | Messaging | — | Decided |
| — | How a caller calls, topic 1 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-01 (D392 to D403) |
| — | Dialing style, topic 2 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-02 (D404 to D414) |
| — | When someone answers, topic 3 of [calls and texts](../in-depth/calls-and-texts/README.md) | Messaging | — | Decided 2026-12-02 (D415 to D425) |

The plans these come from: *Caller Whale: plans in depth* (plans-in-depth.pdf).
