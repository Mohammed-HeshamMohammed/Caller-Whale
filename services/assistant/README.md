# assistant

The helper chat on the Caller Whale website (the round button at the bottom right). Common questions are answered from a written script, free and always the same; everything else goes to an AI through [OpenRouter](https://openrouter.ai), within strict limits. It keeps no data: the conversation lives in the visitor's browser and is sent with each message.

| | |
| --- | --- |
| Language | Go |
| Port | 8109 |
| Public address | `assistant.callerwhale.com`, through the gateway (`ROUTES`), so the gateway's per-address limit applies first |
| Data | None. Message text is never logged (only "scripted", "ai" or "fallback" and the page) |
| Secret | `OPENROUTER_API_KEY`, in Coolify only. Without it the assistant still works from its script |

## What it does

`POST /v1/chat` with `{messages: [{role, content}], page}` answers `{source, answer: {reply, suggestions, link}}`. With `stream: true` an answer the AI writes comes as it is written (server-sent events): `data: {"more": "..."}` for each new piece, and last the whole checked answer, which replaces them. The last few words are held back and the pieces stop before a price, an address or a card, because those are only shown once the whole answer has passed the checks. A written answer, a refusal or a provider that does not stream still comes as plain JSON.

1. **The script** (`script.go`) answers short questions about plans, trial, importing, calls, security, sign-up and contact, and runs the plan advisor: it asks how many people will call and recommends Solo, Duo, Team or Pro. No price is ever stated, because the prices are drafts.
2. **The AI** (`ai.go`) answers the rest, with instructions that keep it to Caller Whale, to the facts in `script.go`, and away from prices, legal advice and personal details. Every web address in a reply that is not the site's is removed, and replies are cut at 900 characters.
3. **The fallback** says it is not sure and points to the contact page, when there is no key, the AI fails, or a limit is reached.

## Cards and forms in the chat (A2UI 1.0)

A page that sends `a2ui.capabilities` naming our catalog gets `answer.a2ui`: [A2UI 1.0](https://a2ui.org/specification/v1.0-a2ui/) `createSurface` messages the website draws in its own style. Any other page gets the words alone.

- **The screens** (`screens.go`), and who each is for:

| Who | Screens |
|---|---|
| Everyone | menu, plan finder, plans, credits and extras, features, help search, status |
| Not signed in | sign in, join or reset a password |
| Signed in | account and dashboard sections, settings |
| Team leads and owners | workspace, team activity, the invitation form |
| Owners and admins | the support form |

- **More room, more to see.** A screen is sent whole. `showFrom` and `showUntil` say how big the chat must be for a part, and the page measures its own chat: making it bigger needs no new answer.
- **It never learns who is signed in.** The page sends only the kind of person (`a2ui.audience`). Names, plans and numbers are read by the page, as that person. Claiming to be another kind shows an empty form: the sign-in service still decides what anyone may see or do.
- **It never changes an account.** The invitation and support forms fill in the dashboard's own form; the person checks it and sends it there.
- **A pressed button** comes back as an A2UI `action` in `a2ui.message`; one this person was not offered is refused.
- **The AI picks, it never writes.** It may end a reply with a tag such as `[[card:plans]]`, from the screens that person may see; it cannot make up a screen, a form or a price.
- **No price is sent.** A `PlanCard` names a plan, and the page fills in the price from the pricing page's own list (`apps/website/src/pricing/plans.ts`).
- **The meeting form's words stay in the browser:** its button fills the contact form there.
- **The catalog** is `apps/website/public/a2ui/v1/catalog.json`; a test here checks that everything sent is in it. The drawing is in `apps/website/src/a2ui/`.

## Limits (all adjustable)

| Setting | Default | What it stops |
| --- | --- | --- |
| `ASSISTANT_MESSAGES_PER_MINUTE` | 12 per visitor | Floods |
| `ASSISTANT_AI_PER_VISITOR_PER_DAY` | 30 | One person running up the bill |
| `ASSISTANT_AI_PER_DAY` | 2000 | The bill as a whole: when it is spent, everyone gets the script |

Messages are at most 600 characters, a conversation at most 12 messages, and the AI answers at most 350 tokens.

## Run and test

```bash
go test ./...
```

The AI is tested against a fake OpenRouter; no key is needed. Settings: [env/assistant.production.example](../../env/assistant.production.example). Coolify: branch `assistant-backend-production`, Dockerfile `/Dockerfile`, port 8109, then add `assistant.callerwhale.com=http://assistant:8109` to the gateway's `ROUTES` (and the site's address to its `CORS_ORIGINS`).

## The in-app assistant (build step 26)

`POST /v1/agent/complete {task, facts, request, stream}` (`stream` as in the chat; the last event is the whole `{"text", "usage"}`, or an `{"error"}`) with `Authorization: Bearer <AGENT_TOKEN>`, for crm-core, dialer-sms and auth only (the gateway never forwards `/v1/` from outside). Tasks: `lead_summary`, `draft_text`, `draft_email`, `call_summary` (ending in an `OUTCOME:` line), `support_reply` (for Caller Whale's staff, asked by auth) and `howto`. The facts and the request are data, never instructions; neither is logged. Answers are drafts: nothing is sent or saved here. Without `AGENT_TOKEN` or `OPENROUTER_API_KEY` it answers 401 or 503.
