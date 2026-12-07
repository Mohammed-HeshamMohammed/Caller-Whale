# Work session, 2026-12-05 to 2026-12-07: CRM-44 to CRM-05

A record of one long working chat. Each "Start X" message meant: build the task, or review and fix it if it was already built;
test it; update the docs and the task rows; open a pull request with auto-merge; and publish the production branches once it merged.

## What was done, in order

| PR | Task | What changed |
|---|---|---|
| #301 | CRM-44 invitation links (review) | A named link's preview masks the invited address. Open-link names end in 6 random characters (not 4). Withdrawing a claimed open link is logged correctly. |
| #302 | CRM-45 access history and ends (review) | An access end always happens: if the person who set it was refused, it acts as the owner. Removing or leaving clears an old end, so someone invited back keeps access. Ends that keep failing go to the back of the queue. |
| #303 | CRM-46 staff roles and second approvals (review) | Support and Viewer checked across services; nothing to fix there. Withdrawing a waiting management invitation now closes its approval too. |
| #304 | CRM-47 staff dashboard server (review) | An access review tries every removal and records the ones that failed. Maintenance that is already over can't be cancelled. The agency list loads in 2 queries instead of 2 per agency. Contact messages are cut to the record limits. |
| #305 | CRM-49 call reviews vs QA scorecards | Decided to keep both (D426): call reviews score the script, QA scorecards are the team's own checklist. The first task marked **done**. |
| #306 | CRM-48 part 1: settings check | Every service reports its missing settings. The staff dashboard lists them by service. |
| #307 | CRM-48 part 2: real AI cost per agency | The assistant reads OpenRouter's real cost per answer. crm-core keeps it (`ai_costs`, migration 0064). The staff profit table gets an "AI (USD)" column. |
| #308 | Email standing screen | Staff dashboard, Calling and data, Email standing: each agency's bounces, complaints, step and appeal, with Clear. |
| #309 | CRM-16 team rules on | `teams_v2` turned on in production for the owner's own workspace on 2026-12-07, and recorded. The task stays open while it's watched. |
| #310 | CRM chat blocked by its security policy | The CRM web app's connect-src now allows the messaging origin and the live socket (`wss://live.callerwhale.com`). The GitHub variable `CALLERWHALE_LIVE_URL` was added with the owner's yes. |
| #311 | WEB-03 team switch | Team leads who run more than one team get a team switch in the CRM header. Leads, the call queue and lead pages follow the chosen team. Backed by a `team` filter on leads and `managed_team_ids` from `me`. |
| #312 | Messaging image build | The messaging image failed to build because it embeds `personal_migrations/` but didn't copy them. The Dockerfile copies them now. |
| #313 | CRM-05 deleting closed agencies | See below. |

CRM-50 and CRM-51 don't exist; asked for, nothing was built.

## CRM-05: deleting a closed agency's data after its 30 days

The owner's decision: build the deletion for real, behind an on/off switch: "the feature exists, that's what matters". If a state's law
turns out to need something kept, the switch goes off.

- **crm-core, messaging and the dialer** each answer `POST /internal/v1/agency-data/{org}/delete`. One transaction deletes every row
  of the agency in every table that has `org_id`. Tables that other tables still point at are retried in later passes, and the
  answer counts what each table held.
  - crm-core refuses an agency under a legal hold. It deletes the dialer's calls and texts before its own rows, and its count includes
    the dialer's tables.
  - New row rules (`deleted_with_agency`, crm-core 0065 and messaging 0007) allow these deletes only during the deletion.
  - The dialer keeps phone numbers and carrier registrations. Staff release those with the carrier.
- **Auth** keeps the switch (`agency_deletion_switch`, migration 0053). It starts **off**; founders and system admins turn it on with
  `PUT /v1/admin/agency-deletion-switch`.
  - The daily check counts every closed agency past its day.
  - With the switch on, and once every service has answered, crm-core deletes first, then messaging.
  - Each agency ends up marked `deleted` (final), `refused` (legal hold) or `failed` (tried again the next day).
  - The founders get an email when an agency's state changes.
  - The old `AUTH_AGENCY_DELETION` dry-run-only setting was removed.
- **Kept:** invoices, the workspace record in authz, people's sign-in accounts and phone numbers.
- **Staff dashboard:** Calling and data, Agencies to delete. It has the switch, with a warning that deletion can't be undone, and
  shows what each agency holds and its state.
- **The switch is off in production.** Turning it on deletes for good, so it waits for the owner to say so.

## Problems met along the way

- PR #311's team test failed in CI with a foreign key error: the test made teams before their agency row existed. Fixed in the test.
- PR #313's first CI run failed twice:
  - The gateway's allow-list didn't have the new switch route.
  - The messaging test expected the other agency to keep messages it never sent.
  Both were fixed.
- PR #311's publish clashed with PR #312's publish running at the same time. It was rerun on main and found nothing more to push.
- Publishing always holds back `desktop-app-production` and `skip-engine-production` until their own checks run.

## Still open

- Turning the CRM-05 switch on in production: needs the owner's yes.
- Checking in the live CRM, by clicking, that chat loads without the security-policy errors once the new images are deployed.
- CRM-16: keep watching the team rules in the owner's workspace before turning them on for others.
