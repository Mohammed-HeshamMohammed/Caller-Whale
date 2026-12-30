# Owner settings still needed

Settings only the owner can change. Nothing in the code does them. Remove a line once it is done.

## Calling from the CRM

There are two addresses, both for the phone service:

- `CALLERWHALE_DIALER_URL`, for the **Calls screen**: the repository variable is set to `https://dialer.callerwhale.com`, which answers and runs the simulator. A CRM image built since then uses it.
- `VITE_CALLERWHALE_PHONE_URL`, for the **phone panel, Call button and live board**: the repository variable `CALLERWHALE_PHONE_URL` is set to `https://dialer.callerwhale.com` and crm-web's image is built with it.

1. The phone service's public host: done (`dialer.callerwhale.com`).
2. Allow the CRM's addresses in the phone service's CORS setting: done (`https://app.callerwhale.com`, `tauri://localhost` and `http://tauri.localhost` are in `CORS_ORIGINS` on Caller Whale Dialer).
3. A repository Actions variable with the phone URL: done (`CALLERWHALE_PHONE_URL`).
4. `VITE_CALLERWHALE_PHONE_URL` mapped to it under crm-web's `buildArgs` in `tools/production.json`: done.
5. Set `VITE_CALLERWHALE_PHONE_URL=https://dialer.callerwhale.com` in the desktop app's environment.

`CALLERWHALE_REAL_CALL_NUMBERS` and `CALLERWHALE_REAL_CALL_FROM` (Option B, the team's own phones) are not set, so no real call can be made that way.

## Message requests in personal chats

Make one secret of 32+ characters and set it twice: as `AUTH_MESSAGING_TOKEN` on the sign-in service, and as `AUTH_TOKEN` on the messaging service with `AUTH_URL=http://auth:8101`. Until then personal chats start only with people one shares an agency with.

## The notification list

On the notification service set `AUTH_JWKS_URL=http://auth:8101/.well-known/jwks.json` and `CORS_ORIGINS=https://app.callerwhale.com,tauri://localhost,http://tauri.localhost`. It also needs `DATABASE_URL` (the one the mail queue uses). Until then the list answers "not open yet".

## Email bounces and complaints

Turning email to leads on, in one go: [deploy/lead-email](../../deploy/lead-email/README.md). It makes what is described here too.

When SES is set up (INF-06), make an SES configuration set with an event destination that sends **Bounce** and **Complaint** events to the same SNS topic as replies, and set its name as `EMAIL_SES_CONFIGURATION_SET` on crm-core. Until then bounces and complaints are not counted.

## Counting closed agencies before deletion

Make one secret of 32+ characters and set it as `AGENCY_DATA_TOKEN` on crm-core and `AUTH_CRM_AGENCY_DATA_TOKEN` on the sign-in service, with `AUTH_CRM_URL=http://crm-core:8107` and `AUTH_MESSAGING_URL=http://messaging:8108` there. This only counts; nothing is deleted until the lawyer's keep-list (LAW-12) exists.

## Drafted support replies

Set `AUTH_ASSISTANT_URL` and `AUTH_ASSISTANT_TOKEN` on the sign-in service. Until then drafting is off.

## Calling rules

Enter the lawyer's list under Calling and data. Until then no area code has rules of its own.

## Live Telnyx

1. Put the Telnyx API key in `TELNYX_API_KEY` on Caller Whale Dialer in Coolify, clear `TELNYX_MODE` and `TELNYX_FROM_NUMBER`, and redeploy. The service sets up the rest of the Telnyx account itself.
2. In the Telnyx portal, add money. Then, in the staff dashboard, open the agency and buy its numbers under Phone numbers. The account makes 10 calls at once, all agencies together; when support@telnyx.com has raised that, put the new number in `TELNYX_CALLS_AT_ONCE` on the calls and texts app in Coolify (`dialer-sms`; `telnyx-phone-api` once the six have taken over) and redeploy it.
3. Calls work now. For texts, register under Settings → Carrier registration in the CRM: as an individual (a US address and a US or Canadian mobile that gets a code; one number) or as a company (EIN). An individual can register a company there later.

More: "Switching from simulate to live Telnyx" in [services/telnyx/README.md](../../services/telnyx/README.md).

## Backups and tests that report in

1. Set `AUTH_HEARTBEAT_TOKEN` (32 or more random characters, letters and digits only) on the sign-in service in Coolify and redeploy it.
2. In Coolify, open Notifications → Webhook. The Webhook URL is `https://coolify:<the same token>@auth.callerwhale.com/v1/heartbeats/coolify`. Under Backups choose success and failure, then Enable. Each database's backup then reports in by itself, and the founders get an email when one fails or stays silent.
3. Anything else, such as the restore test (`tools/restore-test.mjs`), can send `POST https://auth.callerwhale.com/v1/heartbeats/restore-test` (or another name) with that token as a Bearer token. `{"ok": false}` says it failed.

Until then, Connections and checks says it is off.

## The dashboard's monitoring screens

1. Make a value: `openssl rand -hex 32`.
2. In Coolify, set it as `MONITOR_TOKEN` on the monitoring resource and as `AUTH_MONITOR_TOKEN` on the sign-in service. Redeploy both.

Until then, Monitoring says it is off and its Grafana tab works as before.

Alerts reach phones once `PUSH_TARGETS` on the monitoring resource holds each person's ntfy address (deploy/monitoring/README.md). With only one person, set `ONCALL_ORDER` to that name. Until then the alerts are only listed under Monitoring.

## Settings that stay off by choice

Connections and checks lists these apart from what is missing: `RESTORE_COPY_URL` (set only while one agency is being restored), `CARRIER_CHECK` (once agencies are registered with the carriers), `SHARED_LEARNING` and `LEARNING_ENABLED` (once the lawyer approves the agreement and the privacy notice says what is kept), and the Telegram settings (codes by Telegram as well as by email).

## Before the repository goes private

The desktop app downloads its updates from this repository's releases, which stop working without signing in. Move them first.

## Call recordings

Telnyx recording links from webhooks can expire, so QA playback of older calls may fail. The phone service could keep its own copy (a follow-up, not a setting).
