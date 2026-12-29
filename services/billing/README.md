# Billing service

Plans, subscriptions, payments, call minutes and desktop credits.
Money never moves through Caller Whale's servers: the payment provider takes it, and this service records what the provider's
signed webhooks say.

| | |
| --- | --- |
| Language | Python 3.13 (FastAPI). Chosen for exact money in the standard library and official Paddle and Stripe libraries |
| Port | 8103 |
| Owns data | Yes: its own PostgreSQL database and login, tables in the `billing` schema (`database_setup/`) |
| Public address | None of its own. The gateway sends `/api/v1/plans` `/api/v1/billing/webhook` and `/api/v1/billing/webhook/stripe` here once its `BILLING_URL` is set |
| Status | First version. Not yet used by the core API (shadow mode is the next step) |

## Coolify

| Setting | Value |
| --- | --- |
| Source | branch `billing-backend-production` |
| Build pack | Dockerfile |
| Base directory | `/` |
| Dockerfile location | `/Dockerfile` |
| Port | 8103 |
| Network alias | `billing`. On the server it is only `billing-for-gateway` so far (used by the gateway, auth and the monitoring checks), so the phone service and the CRM do not reach it yet: check their billing settings before adding `billing` |
| Domain | none |
| Settings | every key in `env/billing.production.example`, in Coolify only |

## What it answers

| Request | Who | Answer |
| --- | --- | --- |
| `GET /api/v1/plans` | anyone (through the gateway) | The plans offered, prices as exact decimals. `per_person`: sold for `seats` people or more, and the price is for that many. `on_sale`: Stripe is on and has a price for exactly what the plan costs now |
| `POST /api/v1/billing/webhook` | Paddle (through the gateway) | Checks `Paddle-Signature`, stores the event once by its id, applies subscription and payment events; a redelivery changes nothing, and an event that happened before the last one applied (Paddle does not deliver in order) or that would end the workspace's subscription in use from another one is kept, not applied |
| `POST /api/v1/billing/webhook/stripe` | Stripe (through the gateway) | Checks `Stripe-Signature`, stores the event once. A subscription event makes billing read the subscription again from Stripe, so late or out-of-order events never undo a newer state. Also records paid and failed invoices and refunds; disputes and fraud warnings are stored and logged as errors for a person to handle |
| `POST /v1/orgs/{org}/checkout` | auth | The address of Stripe's payment page for a plan, for `people` people when it is sold per person (`400 too_few_people` under its fewest). `409` when the workspace already has a subscription. Auth checks that the person is the workspace's owner (`services/auth/pay.go`) |
| `POST /v1/orgs/{org}/plan-upgrade` | auth | The address of Stripe's page to confirm a move to a bigger plan (`plan`, and `people` when it is sold per person). `409`: `not_bigger`, `payment_due`, `plan_ending` or `change_with_staff` (invoiced, or changed by hand in Stripe). Only Stripe's webhook changes the plan |
| `POST /v1/orgs/{org}/billing-portal` | auth | The address of Stripe's page to change the card, read invoices or cancel |
| `POST /v1/admin/orgs/{org}/invoiced-plan` | auth (staff) | Starts a plan paid by an emailed monthly invoice, due in `days_until_due` days, for `people` people when the plan is sold per person |
| `POST /v1/reservations` | core API | Takes call minutes or skip tracing credits (account = workspace) or desktop credits (account = person) from this period's allowance, once per `request_id`; `402 limit_reached` or `402 payment_required` when it cannot |
| `GET /v1/orgs/{org}/standing` | core API, worker, auth | Plan, status, period, seats, minutes used, whether the plan needs paying, and whether it is paid through the provider and by whom (`provider_paid`, `payer_id`, from the checkout's `custom_data.payer_id`; a handover of ownership waits for the new owner to pay) |
| `PUT /v1/orgs/{org}/trial` | core API | Opens a trial for a new workspace (once) |
| `POST /v1/usage` | dialer-sms | Checks (`check_only`) or charges call minutes, a text, an assistant use or skip traces (`kind`: `minutes`, `texts`, `ai`, `skiptrace`) to the lead's team, the person and the client, once per `request_id`, within their monthly budgets (and, for minutes and skip traces, the plan's allowance: `monthly_minutes`, `skiptrace_credits`); `402 budget_reached` when a budget is used up, `402 limit_reached` when the plan's allowance is (step 22, CRM-07). With no client budget, the agency's allowance pays (D218). The budgets, the allowance and the charge are one transaction, and `check_only` checks the allowance too, writing nothing |
| `GET`/`PUT /v1/orgs/{org}/budgets`, `POST /v1/orgs/{org}/raise-requests` | dialer-sms | Budgets per team, person or client with this month's use, and requests to raise them, which raising answers. Who may set which is checked by the dialer. `GET` also answers `allowance`: the plan's call minutes and skip tracing credits for the period with what is used (unlimited ones left out), for the owner's overview (CRM-12) |
| `PUT /v1/people/{user}/credit-limit` | core API | A person's monthly desktop credits, or no limit |
| `GET /healthz`, `GET /version` | anyone | Health and version |

Private requests need `Authorization: Bearer <token>` from `BILLING_TOKEN_<CALLER>`. When a workspace's standing changes, billing tells
the authorization service (`AUTHZ_URL`, `AUTHZ_TOKEN`), so every grant there follows the plan.

## Stripe

Beside Paddle, and off until its settings are in Coolify. The agency's owner opens the payment page and the page for their card and invoices
from their dashboard on the website (`apps/website/src/PlanPayment.tsx`), through the auth service (`services/auth/pay.go`). Nothing calls the
invoiced plan yet.

**Team is sold per person, for 3 or more** (`plans.per_person`, `0011_per_person.sql`). Its row holds the fewest people, and the price and the
limits for that many; Stripe's price is for one person, and the quantity is how many are paid for. Seats, minutes and the other limits follow the
quantity in Stripe. People means people who make calls: managers who do not are free on every plan (D432). Fewer than 3 is refused at checkout, for invoiced plans and when staff give the plan. When an owner buys a plan, limits staff gave
with an earlier membership end.

1. In a Stripe sandbox, make a restricted key (`rk_`) with write access to Customers, Checkout Sessions, Customer portal, Subscriptions,
   Products and Prices, and nothing else.
2. Add a webhook endpoint, `https://gate.callerwhale.com/api/v1/billing/webhook/stripe`, on API version `2026-12-16.endive` (the SDK's), with
   these events: `customer.subscription.created`, `.updated`, `.deleted`, `.paused`, `.resumed`, `invoice.paid`, `invoice.payment_failed`,
   `charge.refunded`, `charge.dispute.created`, `radar.early_fraud_warning.created`.
3. Set `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET` and `STRIPE_RETURN_URL` (`https://callerwhale.com/dashboard`, where the owner's plan is) in Coolify, and
   the gateway's `BILLING_URL`. Auth also needs `AUTH_BILLING_URL` and `AUTH_BILLING_TOKEN`; from then on it reads every plan from billing, and no
   longer from the memberships it kept itself, so those must be given again in billing.
4. Run `python -m callerwhale_billing stripe-prices` in the container. It makes a product and a monthly price for each plan that has a price
   and may be sold online (`plans.sold_online`: not Pro, until its price is settled).
   Run it again after a plan's price changes: agencies on the old price keep it. Until then the plan is not on sale.
   Test and live are kept apart (`0014_stripe_live.sql`): billing sells and reads only what was made with the kind of key it has. To go
   live, do steps 1 to 5 in the live account and change `STRIPE_SECRET_KEY` and `STRIPE_WEBHOOK_SECRET` together. Plans bought in test
   mode last to the end of their month, and their owners can buy a real one at once.
5. Save the customer portal's settings in Stripe, and leave changing plans there off. Upgrades (D433) have a page of their own: billing makes a
   second set of portal settings for each price the first time someone moves to it (`_upgrade_page`), which allows that price only and takes the
   difference for the rest of the month at once. Leave those as they are in Stripe.

- **Tax:** Stripe is not the seller, so Caller Whale owes the sales tax or VAT (Paddle handles that itself). `STRIPE_AUTOMATIC_TAX` stays
  `false` until the registrations are in Stripe; an accountant says where they are needed.
- **Billing address:** checkout always asks for it and keeps it on the customer in Stripe, also while no tax is collected, so it is known where each
  agency is.
- **Invoiced plans** open the plan at once and are refused while automatic tax is on, as no address is collected.
- **Changing who pays:** a handover of ownership of an agency that pays through Stripe cannot finish yet, as nothing moves the subscription
  to the new owner.

## Money rules

- Amounts are `Decimal` in code and whole minor units (cents) with an ISO 4217 code in the database. Never `float`.
- One rounding rule: half-even.
- The ledger is append-only (a database trigger refuses edits and deletes); a correction is its own row.
- A payment or plan from Stripe's test mode (`"livemode": false` on the event) opens the plan and is kept, marked `test`; the staff figures leave it out of income, and so a plan given for free (D435).
- A reservation locks the allowance row until the use is written, so two requests cannot both take the last unit.

## Extra phone numbers

Numbers past a plan's are paid by the month (D441, `callerwhale_billing/numbers.py`). No payment provider is chosen: `Gateway` there says what one must do, and until a class for it is given to `create_app`, nothing can be bought. crm-core opens the orders, has paid numbers bought and says how many arrived; the price is the one row of `billing.number_price`. crm-core also says how many are paid for from the next month on, when numbers were given back (D442). `NUMBERS_OPEN_TO` (agencies' ids with commas, or `all`) says who can pay; empty, nobody can.

## Run and test

```bash
python -m venv .venv
.venv/Scripts/python -m pip install -r requirements-test.txt     # on Linux/macOS: .venv/bin/python
.venv/Scripts/python -m unittest discover -s tests
```

The database tests (`tests/test_store_db.py`, `tests/test_stripe.py`) run against a real, empty PostgreSQL database: set `TEST_DATABASE_URL`.

`openapi.yaml` is generated from the code, and a test fails when it is out of date. Regenerate it with:

```bash
.venv/Scripts/python -c "import json; from callerwhale_billing import config; from callerwhale_billing.app import create_app; open('openapi.yaml','w').write('# Generated from the code (see README). JSON is valid YAML.\n' + json.dumps(create_app(config.Settings(database_url='x'), None).openapi(), indent=2) + '\n')"
```
