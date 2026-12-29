# Desktop frontend (React)

Every screen the person sees, moved here from the root of `Caller Whale CRM` (history kept). Run everything from this folder:

```bash
npm ci
npm run dev              # Vite on http://localhost:5190
npm run desktop          # the Tauri window, signed-in mode (needs a Caller Whale server)
npm run desktop:sample   # the Tauri window on the sample workspace
npm test                 # node --test tests/*.test.mjs
npm run lint
npm run typecheck      # TypeScript, checked without building
npm run build            # dist/client, plus the Sites build files for the demo
```

`npm run tauri -- <command>` runs the Tauri CLI inside `apps/crm-desktop` (`scripts/tauri.mjs`): the CLI only finds `tauri.conf.json` in the folder it runs from or below, and the container is a sibling of this folder.

## Signing in

The CRM signs in with the auth service (`services/auth`) through `@callerwhale/auth-client` (`packages/auth-client`, an npm workspace package: run `npm ci` at the repository root), and sends its token, and the chosen organization in `x-callerwhale-org`, with every request to Caller Whale's server (`src/remote/api.js`). Set `VITE_CALLERWHALE_API_URL` (default `http://localhost:8088`) and `VITE_CALLERWHALE_AUTH_URL` (default `http://localhost:8101`) when building. A person with no workspace yet starts a trial or joins an invitation from the sign-in card.

## Texts and emails with leads

In a signed-in workspace they are real (D446). `src/remote/leadtalk.ts` keeps the conversations: texts from the phone service (`services/telnyx`, asked for changes every 5 seconds) and emails from the CRM's server (`services/crm-core`, every minute or when the records change). `src/LeadTalk.jsx` draws them in the Inbox, beside a call and in Mail. The servers decide who may write to whom and when; `helpFor` and `reasonFor` turn their answer into words and a button. A number that is no lead yet (D447) is a conversation too, `stranger: true` and without a `leadId`; `becomeLead` adds or links the lead, and the lead's conversation keeps the old id in `was`, so the page that had it open shows it. The sample workspace never uses either file.

To try it without a carrier or a mail account, run `services/telnyx` in simulate mode (`POST /telnyx-sim/...` makes a lead text in) and leave crm-core's email settings empty: Mail then says that email to leads is not open yet.

## The conversation with a client

A client and the agency have one conversation, kept by the messaging service (D137, D448; `services/messaging`, "Client conversations"). `src/remote/messaging.ts` shows it under Partner: the agency reads the client's name, the client the agency's. The service opens it, so nobody starts one here; `src/PartnerChat.jsx` says why there is none yet, and lets the owner and admins choose who of the agency is in it. A partner who is no client's person has no conversation there (the service answers 403, status `refused`): they write notes on the property, and a note says whether the client or the partners read it (`noteSeenBy` in `src/model.ts`). The sample workspace keeps its own Partner demo.

## What is in this folder

| Path | What |
| --- | --- |
| `src/` | The screens, the CRM model, the clients and the sync engine. Splitting it into `app/`, `pages/`, `components/`, `styles/`, `state/`, `clients/` and `storage/` is a later step |
| `scripts/` | The dev server wrapper, the dev bridge to the Python engine, the Tauri wrapper, the sample launcher |
| `tests/` | The frontend's tests |
| `AGENTS.md`, `design-qa.md` | Design decisions for this app. They moved with the code they describe |

## The demo is still in here

The public demo (Vercel, and the Sites hosting build) is built from this same folder, so `vercel.json`, `.vercelignore`, `worker/`, `.openai/`, `scripts/prepare-sites-build.mjs` and `tests/sites-worker.test.mjs` moved with it. Moving them to `demo/` is a separate step.

**If the demo is deployed on Vercel, set the project's Root Directory to `apps/crm`.** That setting is in the Vercel dashboard, not in this repository, so it cannot be changed from here and the demo will not build until it is.

## Paths that depend on where this folder is

- The Python engine is found at `../../../../service` (the repository root's `service/`) by `scripts/service-bridge.mjs` and `tests/engine.test.mjs`, or at `CALLERWHALE_SERVICE_ROOT`.
- `apps/crm-desktop/tauri.conf.json` points back here: `beforeDevCommand` and `beforeBuildCommand` run in `../../frontend/react`, and `frontendDist` is `../../frontend/react/dist/client`.
