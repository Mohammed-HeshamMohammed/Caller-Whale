# Remaining work (written 2026-11-30)

The plan for picking this work up on another computer. Follow [AGENTS.md](AGENTS.md) for every change: a branch from an up-to-date `main`, a pull request, wait for **CI summary**, merge with a merge commit, then `node tools/publish-production.mjs --push` from the merged `main`.

Delete this file in the pull request that finishes the last item.

## Where things stand

### Merged and deployed
| PR | What |
| --- | --- |
| #219, #220 | Withdrawn invitations disappear; the withdraw code box shows beside the list |
| #222 | Access history (agencies and management) |
| #223 | Access that ends on a date (reminder 2 days before, removed by itself) |
| #224 | Invite requests: team leads' invitations wait for the owner's approval |
| #225 | Access check-up: last active, inactive people flagged |
| #226 | Calling and texting hours in the lead's own time zone (area code) |
| #227 | Goals per agency, team and person (CRM Team page and overview) |
| #229 | QA scorecards on calls (CRM) |
| #230 | Shifts, attendance and timesheets (CRM) |
| #231 | Calling from the CRM: phone panel, Call button, live board; outgoing calls put through to the caller's browser phone |

### Open, CI passed, not merged yet
1. **#232 Staff dashboard: Reviews inbox** (branch `staff-reviews`): account resets, reported invitations (new close-with-note route, auth migration 0044), shared do-not-call queue, status incidents, breach notices. Merge it first.
2. **#233 Staff dashboard: agencies** (branch `agency-page`, stacked on #232): authz `GET /v1/orgs`, auth `GET /v1/admin/agencies` and `/{org}`, the Agencies view with search, filters and the "may need a call" list, and the agency page with Pause and the team-rules switch. After #232 merges, merge `main` into `agency-page`, wait for CI again, then merge.

After both: publish with `node tools/publish-production.mjs --push`, then check the Images run's **Deploy to Coolify** job passed (it sometimes waits for the owner's approval of the "production" environment on GitHub).

## Still to build (staff dashboard, in this order)

### 1. Support and Viewer staff roles
Started on branch `staff-roles` (nothing committed yet: start it again from `main` once #233 is in).
- **authz** (`services/authz`):
  - add a statement to the list in `postgres.go` that drops `authz_staff_role_check` and adds it back with `'support', 'viewer'`;
  - in `postgres.go` the delete and upsert in `setStaff` only touch `('system_admin','tester')`: add the two roles;
  - `api.go` `putStaff` accepts only `system_admin` / `tester`: add them;
  - add names to `ladder` (api.go) and `platformRoleNames` (catalog.go);
  - leave `staffBoss` (tree.go) as it is.
- **auth** (`services/auth`):
  - `assignableStaffRole` (admin.go);
  - `roleWords` (invitations.go);
  - the end-date checks in `access_ends.go` (two places): let support and viewer roles end on a date too;
  - `staffActor` (admin.go): allow `support` and `viewer` into the staff dashboard; refuse every non-GET request for `viewer` ("read-only"); refuse `manage` actions for both.
  - `checkManagementInvite` keeps founders as the only ones giving these roles.
- **website** (`apps/website/src`):
  - `staffRoles` in Dashboard.tsx (who sees the staff dashboard) gets both; `canManage` stays owner, cofounder, system admin;
  - add them to `PLATFORM_ROLES` (roles.ts), the staff role select in Dashboard.tsx, and the founders' role list in `AccessManagement.tsx` (`InviteManager`).
- **Tests**:
  - authz putStaff accepts the new roles;
  - auth: a viewer GETs admin pages but cannot POST, and a support person cannot change staff roles.

### 2. A second approval for dangerous actions
- New auth table `staff_approvals` (id, action, payload jsonb, asked_by, asked_at, decided_by, decided_at, decision).
- The dangerous actions are:
  - pausing an agency;
  - giving a membership;
  - sending breach notices;
  - setting a staff role to system_admin.
- For those, the handler stores the request and answers `202 {approval_id}`, unless the asker is the only founder (no cofounder exists).
- The other founder approves or refuses: `GET /v1/admin/approvals` and `POST /v1/admin/approvals/{id}/{approve|refuse}`.
- Approving runs the stored action as the original asker. Record both steps in the access history.
- Show waiting approvals in the Reviews inbox as a new tab, with a count.
- Allow the new routes in `services/gateway/shield.go`; its test enforces that every auth route is listed.

### 3. Search everything
- A Ctrl+K box in the staff dashboard that finds agencies (from `/v1/admin/agencies`), people (`/v1/admin/members`), invitations (`/v1/admin/invitations`) and support threads.
- Opening a result goes to the right view (the agency page, Members filtered, etc.).

### 4. Feature switches across agencies
- One view listing each switch (today `teams_v2`, plus early features) and every agency that has it on.
- Switch it there with `PUT /v1/admin/workspaces/{org}/features/{name}`.
- Show a change log (record `staff.feature_set` in the access history from `putWorkspaceFeature`).

### 5. Targeted announcements
- `PUT /v1/admin/announcement` today goes to everyone. Add an audience: everyone, agencies on a trial, one plan, or a list of agencies.
- Store the audience with the announcement and filter it in `GET /v1/announcement` by the asker's workspaces.

### 6. Staff activity log
- Record every staff action as `staff.*` in the platform access history:
  - resets decided;
  - incidents opened, updated and resolved;
  - breach notices;
  - pause;
  - feature switches;
  - memberships (already logged);
  - costs and rates;
  - announcements.
- Add a "Staff actions" filter to the management's Access history.

### Also worth adding to the agency page
- CRM numbers per agency (calls and minutes, last 30 days). They live in crm-core, so add a staff route there (like `/api/v1/platform/do-not-call`, which uses `s.staff`) and call it through the gateway from the agency page.

## Owner settings still needed (not code)
These are the owner's to change; nothing in the code does them.
- **Calling from the CRM**:
  - give the phone service a public host in the gateway's `ROUTES` (Coolify) and DNS;
  - allow the CRM origins in the phone service's CORS setting;
  - add a repository Actions variable for the phone URL;
  - map `VITE_CALLERWHALE_PHONE_URL` to it under crm-web's `buildArgs` in `tools/production.json` (a missing variable fails the image build, so add the variable first);
  - set `VITE_CALLERWHALE_PHONE_URL` in the desktop env.
  
  Until then the CRM's phone panel says calling is not connected yet.
- **Live Telnyx**: follow "Switching from simulate to live Telnyx" in [services/telnyx/README.md](services/telnyx/README.md).
- **Call recordings**: Telnyx recording links from webhooks can expire, so QA playback of older calls may fail. The phone service could keep its own copy (follow-up).

## Things to know
- The repository's Go files use CRLF line endings; `gofmt -l` lists them all for that reason only.
- auth, crm-core and telnyx database tests need a database and run only in CI.
- The CRM's `npm test` needs `npm run build` first (one test reads `dist/client/index.html`).
- Before pushing, run `npm ci` at the repository root in a fresh checkout or worktree.
