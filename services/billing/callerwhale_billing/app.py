"""The billing service's HTTP API. Public requests (plans, the payment provider's webhook) arrive through the gateway; private
ones come from Caller Whale's own services, each with its own token from BILLING_TOKEN_<CALLER>."""

import hmac
import json
import logging
import time
import urllib.request
from datetime import UTC, datetime
from typing import Callable
from uuid import UUID

from fastapi import Depends, FastAPI, Header, Query, Request
from fastapi.exceptions import RequestValidationError
from fastapi.concurrency import run_in_threadpool
from fastapi.responses import JSONResponse
from pydantic import BaseModel, Field

from . import SERVICE, VERSION, paddle
from . import budgets, stripe_provider
from . import numbers as paid_numbers
from .config import CALLER_RIGHTS, Settings
from .store import Refused

log = logging.getLogger("billing")


class ReserveBody(BaseModel):
    kind: str
    account_id: UUID
    amount: int
    request_id: UUID
    detail: str = Field(default="", max_length=200)


class UsageBody(BaseModel):
    org_id: UUID
    kind: str
    amount: int
    request_id: UUID
    team_id: UUID | None = None
    user_id: UUID | None = None
    client_id: UUID | None = None
    check_only: bool = False
    already_used: bool = False  # a call that ended or a text that went: recorded whatever is left


class BudgetBody(BaseModel):
    scope: str
    subject_id: UUID
    kind: str
    monthly: int | None = None
    set_by: UUID | None = None


class DiscountBody(BaseModel):
    kind: str
    percent: int = Field(ge=0, le=100)


class RaiseBody(BaseModel):
    scope: str
    subject_id: UUID
    kind: str
    asked_by: UUID
    note: str = Field(default="", max_length=500)


class CreditLimitBody(BaseModel):
    monthly_credits: int | None = Field(default=None, ge=0, le=1_000_000_000)


class MembershipBody(BaseModel):
    plan: str = Field(min_length=1, max_length=40)
    payment: str = Field(pattern="^(trial|free|manual)$")
    days: int = Field(default=14, ge=1, le=90)  # a trial's length
    months: int = Field(default=12, ge=1, le=36)  # how long a free or manually paid plan lasts
    amount_minor: int | None = Field(default=None, ge=0, le=1_000_000_000_000)  # what was paid, when it is not the plan's price for the months
    # The workspace's limits when they differ from the plan: {key: number, or null for unlimited}. Keys left out keep the plan's value.
    limits: dict[str, int | None] | None = None
    set_by: str = Field(default="", max_length=100)  # who gave it, for the record


EMAIL = r"^[^@\s]+@[^@\s]+\.[^@\s]+$"


class CheckoutBody(BaseModel):
    plan: str = Field(min_length=1, max_length=40)
    payer_id: UUID  # the person paying: a handover of ownership waits for the new owner to pay (D70)
    email: str = Field(max_length=254, pattern=EMAIL)
    people: int | None = Field(default=None, ge=1, le=1000)  # on a plan sold per person; left out, the fewest it is sold for


class PlanUpgradeBody(BaseModel):
    plan: str = Field(min_length=1, max_length=40)
    people: int | None = Field(default=None, ge=1, le=stripe_provider.MOST_PEOPLE)  # on a plan sold per person; left out, the fewest it is sold for


class InvoicedPlanBody(BaseModel):
    plan: str = Field(min_length=1, max_length=40)
    email: str = Field(max_length=254, pattern=EMAIL)  # where the invoices go
    days_until_due: int = Field(default=14, ge=1, le=90)
    request_id: UUID
    people: int | None = Field(default=None, ge=1, le=1000)


class NumberOrderBody(BaseModel):
    order_id: UUID
    payer_id: UUID
    email: str = Field(max_length=254, pattern=EMAIL)
    quantity: int = Field(ge=1, le=10)
    target: int = Field(ge=1, le=1000)
    amount_minor: int = Field(ge=1)  # what the owner was shown
    expires_at: datetime


class NumberOutcomeBody(BaseModel):
    unused: int = Field(ge=0, le=10)
    give_back: bool = False


class NextNumbersBody(BaseModel):
    places: int = Field(ge=0, le=1000)


class TrialBody(BaseModel):
    plan: str = "trial"
    days: int = Field(default=14, ge=1, le=90)


def tell_authorization(settings: Settings, org: str, standing: dict) -> None:
    """Passes a workspace's standing to the authorization service, so every grant follows the plan. A failure is logged and
    retried by the next webhook or standing check; it never loses the payment record, which is already stored."""
    if not settings.authz_url:
        return
    # Billing owns payment and the plan's seats and client places; it never says anything about a staff suspension.
    message = {"payment_required": bool(standing.get("payment_required"))}
    limits = standing.get("limits")
    if limits is not None:
        message["seats"], message["clients"] = limits.get("seats"), limits.get("clients")
    body = json.dumps(message).encode()
    req = urllib.request.Request(f"{settings.authz_url}/v1/orgs/{org}/standing", data=body, method="PUT",
                                 headers={"Authorization": f"Bearer {settings.authz_token}", "Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(req, timeout=5) as res:
            res.read()
    except OSError as error:
        log.error("could not tell the authorization service about workspace %s: %s", org, error)


def create_app(settings: Settings, store, now: Callable[[], datetime] = lambda: datetime.now(UTC), notify=tell_authorization,
               pay=None, number_gateway: paid_numbers.Gateway | None = None) -> FastAPI:
    if pay is None and settings.stripe_secret_key:
        pay = stripe_provider.Stripe(settings.stripe_secret_key, settings.stripe_return_url, settings.stripe_automatic_tax)
    numbers = paid_numbers.Numbers(getattr(store, "pool", None), number_gateway, settings.numbers_open_to)
    app = FastAPI(title="Caller Whale billing", version=VERSION, docs_url=None, redoc_url=None)

    @app.middleware("http")
    async def access_log(request: Request, call_next):
        """Method, path, status and time only: never headers or bodies."""
        started = time.perf_counter()
        status = 500
        try:
            response = await call_next(request)
            status = response.status_code
            return response
        finally:
            if not (request.url.path == "/healthz" and status < 400):
                print(json.dumps({"cw_event": "request", "method": request.method, "path": request.url.path, "status": status,
                                  "duration_seconds": round(time.perf_counter() - started, 6)}), flush=True)

    @app.exception_handler(Refused)
    async def refused(_: Request, error: Refused):
        return JSONResponse({"error": error.message, "code": error.code}, status_code=error.status, headers={"Cache-Control": "no-store"})

    @app.exception_handler(RequestValidationError)
    async def unreadable(_: Request, __: RequestValidationError):
        return JSONResponse({"error": "That request could not be read.", "code": "bad_request"}, status_code=400)

    def caller(right: str):
        def check(authorization: str = Header(default="")) -> str:
            token = authorization.removeprefix("Bearer ")
            # Compared as bytes: a header with other than ASCII in it is refused, not a TypeError and a 500 (CRM-32 review).
            name = next((n for t, n in settings.tokens.items() if hmac.compare_digest(t.encode(), token.encode())), None)
            if name is None:
                log.warning("refused a request without a known caller token")
                raise Refused(401, "unknown_caller", "This request is for Caller Whale's own services.")
            if right not in CALLER_RIGHTS[name]:
                raise Refused(403, "not_allowed", "This service may not make that request.")
            return name

        return Depends(check)

    @app.get("/healthz")
    def healthz():
        return {"ok": True, "service": SERVICE}

    @app.get("/version")
    def version():
        return {"service": SERVICE, "version": VERSION}

    @app.get("/api/v1/plans")
    def plans():
        return {"plans": [plan | {"on_sale": pay is not None and plan["on_sale"]} for plan in store.plans()]}

    @app.post("/api/v1/billing/webhook")
    async def paddle_webhook(request: Request, paddle_signature: str | None = Header(default=None)):
        body = await request.body()
        if not paddle.verify(paddle_signature, body, settings.paddle_webhook_secret, settings.paddle_tolerance_seconds):
            log.warning("refused a webhook whose signature does not match")
            raise Refused(401, "bad_signature", "The signature does not match.")
        try:
            event = json.loads(body)
        except ValueError as error:
            raise Refused(400, "bad_request", "The body is not JSON.") from error
        new, org = store.record_webhook("paddle", event, now())
        if org:
            notify(settings, org, store.standing(UUID(org), now()))
        return {"ok": True, "duplicate": not new}

    def stripe_on() -> stripe_provider.Stripe:
        if pay is None:
            raise Refused(503, "payments_off", "Paying online is not open yet.")
        return pay

    @app.post("/api/v1/billing/webhook/stripe")
    async def stripe_webhook(request: Request, stripe_signature: str | None = Header(default=None)):
        body = await request.body()
        if not stripe_provider.verified(stripe_signature, body, settings.stripe_webhook_secret):
            log.warning("refused a Stripe webhook whose signature does not match")
            raise Refused(401, "bad_signature", "The signature does not match.")
        received = json.loads(body)  # signed by Stripe, so it is JSON

        def apply():
            event = stripe_provider.translate(received, stripe_on().subscription, now)
            new, org = store.record_webhook("stripe", event, now(), received)
            if org:
                notify(settings, org, store.standing(UUID(org), now()))
            return new

        # Off the event loop: it asks Stripe and the database. A failure here is an error to Stripe, which sends the event again.
        return {"ok": True, "duplicate": not await run_in_threadpool(apply)}

    # Stripe's own pages, for the workspace's owner. The auth service checks who is asking; billing answers only an address to open.
    @app.post("/v1/orgs/{org_id}/checkout")
    def checkout(org_id: UUID, body: CheckoutBody, _: str = caller("pay")):
        return {"url": stripe_on().checkout(store, org_id, body.plan, body.payer_id, body.email, body.people)}

    @app.post("/v1/orgs/{org_id}/plan-upgrade")
    def plan_upgrade(org_id: UUID, body: PlanUpgradeBody, _: str = caller("pay")):
        return {"url": stripe_on().upgrade(store, org_id, body.plan, body.people)}

    @app.post("/v1/orgs/{org_id}/billing-portal")
    def billing_portal(org_id: UUID, _: str = caller("pay")):
        return {"url": stripe_on().portal(store, org_id)}

    # Extra phone numbers (D441). crm-core has checked who asks. The provider's message has no address in the gateway until there is a provider.
    @app.post("/api/v1/billing/webhook/numbers")
    async def number_webhook(request: Request):
        body = await request.body()
        if number_gateway is None:
            raise Refused(503, "payments_off", "Paying for more numbers is not open yet.")

        def apply():
            event = number_gateway.read(request.headers, body)
            return event is not None and numbers.record(event, now())

        return {"ok": True, "applied": await run_in_threadpool(apply)}

    @app.get("/v1/orgs/{org_id}/numbers")
    def paid_for_numbers(org_id: UUID, quantity: int = Query(default=1, ge=1, le=10), _: str = caller("numbers")):
        return numbers.of(org_id, quantity, now())

    @app.post("/v1/orgs/{org_id}/number-orders")
    def number_order(org_id: UUID, body: NumberOrderBody, _: str = caller("numbers")):
        return numbers.open_order(org_id, body.order_id, body.payer_id, body.email, body.quantity, body.target, body.amount_minor, body.expires_at, now())

    @app.post("/v1/orgs/{org_id}/number-orders/{order_id}/close")
    def close_number_order(org_id: UUID, order_id: UUID, _: str = caller("numbers")):
        return numbers.close(org_id, order_id)

    @app.put("/v1/orgs/{org_id}/number-orders/{order_id}/outcome")
    def number_outcome(org_id: UUID, order_id: UUID, body: NumberOutcomeBody, _: str = caller("numbers")):
        return numbers.outcome(org_id, order_id, body.unused, body.give_back, now())

    @app.put("/v1/orgs/{org_id}/numbers/next")
    def next_numbers(org_id: UUID, body: NextNumbersBody, _: str = caller("numbers")):
        return numbers.set_next(org_id, body.places)

    @app.post("/v1/orgs/{org_id}/numbers/page")
    def numbers_page(org_id: UUID, _: str = caller("numbers")):
        return numbers.page(org_id)

    @app.post("/v1/orgs/{org_id}/numbers/dispute-seen")
    def number_dispute_seen(org_id: UUID, _: str = caller("numbers")):
        numbers.dispute_seen(org_id)
        return {"ok": True}

    @app.post("/v1/number-orders/tend")
    def tend_number_orders(_: str = caller("numbers")):
        return {"orgs": numbers.tend(now())}

    # A plan paid by emailed invoices, for an agency that staff arranged it with.
    @app.post("/v1/admin/orgs/{org_id}/invoiced-plan")
    def invoiced_plan(org_id: UUID, body: InvoicedPlanBody, _: str = caller("assign")):
        return stripe_on().invoice_plan(store, org_id, body.plan, body.email, body.days_until_due, body.request_id, body.people)

    @app.post("/v1/reservations")
    def reserve(body: ReserveBody, _: str = caller("reserve")):
        return store.reserve(body.kind, body.account_id, body.amount, body.request_id, body.detail, now()).as_json()

    # Budgets: the dialer checks, then charges, each call's minutes and each text.
    @app.post("/v1/usage")
    def usage(body: UsageBody, _: str = caller("usage")):
        return budgets.use(store, body.org_id, body.kind, body.amount, body.request_id, body.team_id, body.user_id, body.client_id, now(), body.check_only, body.already_used)

    @app.put("/v1/orgs/{org_id}/budgets")
    def put_budget(org_id: UUID, body: BudgetBody, _: str = caller("budgets")):
        budgets.set_budget(store, org_id, body.scope, body.subject_id, body.kind, body.monthly, body.set_by)
        return {"ok": True}

    @app.get("/v1/orgs/{org_id}/budgets")
    def get_budgets(org_id: UUID, _: str = caller("budgets")):
        return {"budgets": budgets.budgets(store, org_id, now()), "raise_requests": budgets.raise_requests(store, org_id),
                "allowance": store.allowance_use(org_id)}

    @app.post("/v1/orgs/{org_id}/raise-requests")
    def ask_raise(org_id: UUID, body: RaiseBody, _: str = caller("budgets")):
        return {"id": budgets.ask_raise(store, org_id, body.scope, body.subject_id, body.kind, body.asked_by, body.note, now())}

    @app.get("/v1/admin/summary")
    def summary(_: str = caller("summary")):
        return store.summary(now())

    @app.get("/v1/admin/agency-plans")
    def agency_plans(_: str = caller("summary")):
        return {"plans": store.agency_plans()}

    # A year of usage and payments by workspace, for the staff's usage view.
    @app.get("/v1/admin/usage")
    def admin_usage(_: str = caller("summary")):
        return store.admin_usage(now())

    @app.put("/v1/admin/orgs/{org_id}/membership")
    def membership(org_id: UUID, body: MembershipBody, _: str = caller("assign")):
        given = store.assign_membership(org_id, body.plan, body.payment, body.days, body.months, body.amount_minor, now(), body.limits, body.set_by)
        notify(settings, str(org_id), store.standing(org_id, now()))
        return given

    @app.get("/v1/orgs/{org_id}/standing")
    def standing(org_id: UUID, _: str = caller("standing")):
        return store.standing(org_id, now())

    @app.get("/v1/orgs/{org_id}/entitlements")
    def entitlements(org_id: UUID, _: str = caller("standing")):
        return store.entitlements(org_id)

    # Discounts a workspace earns (D325): crm-core gives and ends the shared-learning discount on AI features.
    @app.put("/v1/orgs/{org_id}/discounts/{reason}")
    def put_discount(org_id: UUID, reason: str, body: DiscountBody, _: str = caller("discounts")):
        return {"discounts": store.set_discount(org_id, reason, body.kind, body.percent)}

    @app.put("/v1/orgs/{org_id}/trial")
    def trial(org_id: UUID, body: TrialBody, _: str = caller("subscribe")):
        opened = store.start_trial(org_id, body.plan, body.days, now())
        current = store.standing(org_id, now())
        if opened:
            notify(settings, str(org_id), current)
        return {"opened": opened, "standing": current}

    @app.put("/v1/people/{user_id}/credit-limit")
    def credit_limit(user_id: UUID, body: CreditLimitBody, _: str = caller("credits")):
        store.set_credit_limit(user_id, body.monthly_credits)
        return {"user_id": str(user_id), "monthly_credits": body.monthly_credits}

    return app
