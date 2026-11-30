# Owner settings still needed

Settings only the owner can change. Nothing in the code does them. Remove a line once it is done.

## Calling from the CRM

Until these are done, the CRM's phone panel says calling is not connected yet.

1. Give the phone service a public host: the gateway's `ROUTES` in Coolify, and DNS.
2. Allow the CRM's addresses in the phone service's CORS setting.
3. Add a repository Actions variable with the phone URL.
4. Then map `VITE_CALLERWHALE_PHONE_URL` to it under crm-web's `buildArgs` in `tools/production.json`. A missing variable fails the image build, so the variable comes first.
5. Set `VITE_CALLERWHALE_PHONE_URL` in the desktop app's environment.

## Live Telnyx

Follow "Switching from simulate to live Telnyx" in [services/telnyx/README.md](../../services/telnyx/README.md).

## Call recordings

Telnyx recording links from webhooks can expire, so QA playback of older calls may fail. The phone service could keep its own copy (a follow-up, not a setting).
