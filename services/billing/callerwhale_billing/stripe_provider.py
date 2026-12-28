"""Stripe: checkout, the customer portal, invoices, and its signed webhooks.

Two rules shape this file:
  - Stripe does not deliver events in order, and their `created` time is not an order either. So an event about a subscription is only
    a sign that something changed: the subscription is read again from Stripe, and that answer is what is applied.
  - The plan changes only from a signed webhook, never from the page a person comes back to after paying.

The store applies one shape of event for every provider (Paddle's); `translate` puts Stripe's into it."""

import hashlib
import logging
from datetime import UTC, datetime
from typing import Callable
from uuid import UUID

import stripe

from . import money
from .store import Refused

log = logging.getLogger("billing")

TOLERANCE_SECONDS = 300
MOST_PEOPLE = 1000  # on a plan sold per person; a larger team is arranged with Caller Whale
# "Software as a service (SaaS) - business use", from https://docs.stripe.com/tax/tax-codes
SAAS_TAX_CODE = "txcd_10103001"
# Stripe's statuses, in the store's words. The first payment of an `incomplete` one has not gone through, so it opens nothing.
STATUSES = {"trialing": "trialing", "active": "active", "past_due": "past_due", "unpaid": "past_due", "paused": "paused", "canceled": "canceled"}
SUBSCRIPTION_EVENTS = {"customer.subscription." + change for change in ("created", "updated", "deleted", "paused", "resumed")}
# Nothing here answers these by itself: a person has to look, at Stripe.
RISK_EVENTS = {"charge.dispute.created", "radar.early_fraud_warning.created"}


def verified(header: str | None, body: bytes, secret: str) -> bool:
    """True when the body is exactly what Stripe signed with this secret, recently enough."""
    if not header or not secret:
        return False
    try:
        return bool(stripe.WebhookSignature.verify_header(body, header, secret, TOLERANCE_SECONDS))
    except (stripe.SignatureVerificationError, ValueError):  # ValueError: a body that is not text
        return False


def _moment(seconds) -> str | None:
    return datetime.fromtimestamp(seconds, UTC).isoformat() if isinstance(seconds, int) else None


def _payment(payment_id: str, customer, amount: int, currency, at, status: str = "completed") -> dict:
    return {"id": payment_id, "customer_id": customer, "currency_code": currency, "details": {"totals": {"grand_total": str(amount)}},
            "billed_at": _moment(at), "payment_status": status}


def translate(event: dict, subscription: Callable[[str], dict], now: Callable[[], datetime]) -> dict:
    """The event as the store reads it. Events nothing is done about keep their own type, so they are stored and change nothing."""
    kind, thing = str(event.get("type") or ""), (event.get("data") or {}).get("object") or {}
    out = {"event_id": event.get("id"), "event_type": kind, "data": {}}
    if kind in SUBSCRIPTION_EVENTS:
        # When it was asked, taken before asking: of two answers, the one asked for later is never the older one.
        asked = now()
        found = subscription(str(thing.get("id")))
        item = (((found.get("items") or {}).get("data")) or [{}])[0]  # the billing period is on the item
        out |= {"event_type": "subscription.updated", "occurred_at": asked.isoformat(), "data": {
            "id": found.get("id"), "customer_id": found.get("customer"), "status": STATUSES.get(str(found.get("status"))),
            "items": [{"price": {"id": (item.get("price") or {}).get("id")}, "quantity": item.get("quantity")}],
            "current_billing_period": {"starts_at": _moment(item.get("current_period_start")), "ends_at": _moment(item.get("current_period_end"))},
            "custom_data": {"payer_id": (found.get("metadata") or {}).get("payer_id")},
        }}
    elif kind == "invoice.paid" and thing.get("amount_paid"):  # a trial's first invoice is paid with nothing
        paid_at = (thing.get("status_transitions") or {}).get("paid_at")
        out |= {"event_type": "transaction.completed", "data": _payment(thing["id"], thing.get("customer"), thing["amount_paid"], thing.get("currency"), paid_at)}
    elif kind == "invoice.payment_failed" and thing.get("amount_due"):
        # Its own id for each try, so the invoice's own is free for when it is paid.
        failed = f"{thing['id']}:failed:{thing.get('attempt_count', 0)}"
        out |= {"event_type": "transaction.completed",
                "data": _payment(failed, thing.get("customer"), thing["amount_due"], thing.get("currency"), event.get("created"), "failed")}
    elif kind == "charge.refunded":
        # The charge says what was given back in all; what this refund added is the difference. A refund is its own row, below zero.
        total = thing.get("amount_refunded") or 0
        added = total - (((event.get("data") or {}).get("previous_attributes") or {}).get("amount_refunded") or 0)
        if added > 0:
            out |= {"event_type": "transaction.completed",
                    "data": _payment(f"{thing['id']}:refunded:{total}", thing.get("customer"), -added, thing.get("currency"), event.get("created"))}
    elif kind in RISK_EVENTS:
        log.error("Stripe event %s (%s) about charge %s needs a person to look at it in Stripe", kind, event.get("id"), thing.get("charge"))
    return out


class Stripe:
    """The calls billing makes to Stripe. Every one that creates something carries an idempotency key, so a retry makes it once."""

    def __init__(self, secret_key: str, return_url: str, automatic_tax: bool = False, http_client=None):
        # The SDK's own API version is used, so an upgrade of the SDK is the only thing that changes it.
        self.client = stripe.StripeClient(secret_key, max_network_retries=2, http_client=http_client or stripe.RequestsClient(timeout=10))
        self.return_url, self.automatic_tax = return_url, automatic_tax

    def _ask(self, call, *args, **kwargs):
        """Runs a call to Stripe. What went wrong is logged by its code and request id: never the key or a person's details."""
        try:
            return call(*args, **kwargs)
        except stripe.StripeError as error:
            log.error("Stripe refused or did not answer: %s, code %s, request %s", type(error).__name__, error.code, error.request_id)
            if isinstance(error, (stripe.APIConnectionError, stripe.RateLimitError, stripe.APIError)):
                raise Refused(503, "payment_provider_unavailable", "The payment provider is not answering. Try again in a minute.") from error
            # Sign-in passes this on to the browser. 503, not 502: Cloudflare puts its own page in place of a 502, and the browser never
            # sees these words.
            raise Refused(503, "payment_provider_refused", "The payment provider could not do that. Caller Whale's staff can see why.") from error

    def subscription(self, subscription_id: str) -> dict:
        return self._ask(self.client.v1.subscriptions.retrieve, subscription_id).to_dict()

    def _customer(self, store, org_id: UUID, email: str) -> str:
        known = store.customer("stripe", org_id)
        if known:
            return known
        address = hashlib.sha256(email.encode()).hexdigest()[:16]  # the key names nobody
        made = self._ask(self.client.v1.customers.create, {"email": email, "metadata": {"org_id": str(org_id)}},
                         {"idempotency_key": f"customer:{org_id}:{address}"})
        return store.keep_customer("stripe", org_id, made.id)

    def _on_sale(self, store, plan: str, people: int | None) -> tuple[dict, str, int]:
        """(the plan, its price at Stripe, how many of it), or a refusal."""
        sold = next((found for found in store.plans() if found["key"] == plan and found["on_sale"]), None)
        price = store.stripe_price(plan) if sold else None
        if price is None:
            raise Refused(400, "not_for_sale", "This plan cannot be bought online yet.")
        quantity = (people or sold["seats"]) if sold["per_person"] else 1
        if sold["per_person"] and quantity < sold["seats"]:
            raise Refused(400, "too_few_people", f"{sold['name']} is for {sold['seats']} people or more.")
        return sold, price, quantity

    def _in_use(self, customer: str) -> list[dict]:
        """The customer's subscriptions that are not over."""
        listed = self._ask(self.client.v1.subscriptions.list, {"customer": customer, "status": "all", "limit": 100}).data
        return [found.to_dict() for found in listed if found.status in STATUSES and found.status != "canceled"]

    def _ready_to_buy(self, store, org_id: UUID, plan: str, email: str, people: int | None) -> tuple[str, dict]:
        """(customer, what they buy), or a refusal. Stripe is asked for a subscription in use, not only our own records: its webhook may still
        be on the way, and paying twice is the one mistake an agency would not forgive."""
        _, price, quantity = self._on_sale(store, plan, people)
        store.refuse_if_provider_paid(org_id)
        customer = self._customer(store, org_id, email)
        if self._in_use(customer):
            raise Refused(409, "conflict", "This workspace already has a subscription. Change it in the billing portal.")
        return customer, {"price": price, "quantity": quantity}

    def checkout(self, store, org_id: UUID, plan: str, payer_id: UUID, email: str, people: int | None = None) -> str:
        """The address of Stripe's own payment page for this plan; people is how many, on a plan sold per person."""
        customer, item = self._ready_to_buy(store, org_id, plan, email, people)
        # A page opened earlier and left could still be paid, which would make two subscriptions: only the newest one stays open.
        for old in self._ask(self.client.v1.checkout.sessions.list, {"customer": customer, "status": "open", "limit": 100}).data:
            self._ask(self.client.v1.checkout.sessions.expire, old.id)
        params = {
            "mode": "subscription", "customer": customer, "line_items": [item],
            "client_reference_id": str(org_id), "subscription_data": {"metadata": {"org_id": str(org_id), "payer_id": str(payer_id)}},
            "success_url": f"{self.return_url}?checkout=done", "cancel_url": f"{self.return_url}?checkout=cancelled",
            "integration_identifier": "callerwhale_plan_qzhvkwmt",
            # Kept on the customer from the first sale, before any tax is collected: where tax is owed depends on where they are.
            "billing_address_collection": "required", "customer_update": {"address": "auto", "name": "auto"},
        }
        if self.automatic_tax:
            params |= {"automatic_tax": {"enabled": True}, "tax_id_collection": {"enabled": True}}
        return self._ask(self.client.v1.checkout.sessions.create, params).url

    def upgrade(self, store, org_id: UUID, plan: str, people: int | None = None) -> str:
        """The address of Stripe's own page that shows what moving to a bigger plan (or more people on the same one) costs now, and does it
        once the payer agrees. Nothing changes here: the plan follows the webhook, as after a checkout."""
        sold, price, quantity = self._on_sale(store, plan, people)
        customer = store.customer("stripe", org_id)
        in_use = self._in_use(customer) if customer else []
        if not in_use:
            raise Refused(404, "not_found", "This workspace does not pay through Stripe.")
        now = in_use[0]
        items = now["items"]["data"]
        has = store.sold_as(items[0]["price"]["id"])
        # Stripe's page changes only a subscription with one plan, paid by card and with nothing planned for it.
        if len(in_use) > 1 or len(items) != 1 or has is None or now.get("collection_method") == "send_invoice" or now.get("schedule"):
            raise Refused(409, "change_with_staff", "This plan was arranged with Caller Whale. Contact us to change it.")
        if now["status"] not in ("active", "trialing"):
            raise Refused(409, "payment_due", "Pay what is due first, under Manage payment. Then you can upgrade.")
        if now.get("cancel_at_period_end") or now.get("cancel_at"):
            raise Refused(409, "plan_ending", "Your plan is set to end. Keep it first, under Manage payment. Then you can upgrade.")
        held = items[0].get("quantity") or 1
        people_now = held if has["per_person"] else has["seats"]
        people_then = quantity if sold["per_person"] else sold["seats"]
        cost = sold["price_minor"] // sold["seats"] if sold["per_person"] else sold["price_minor"]
        if has["key"] == plan:  # more people on the plan they have, at the price they bought it at
            price, cost = items[0]["price"]["id"], has["amount_minor"]
        if people_then < people_now or cost * quantity <= has["amount_minor"] * held:
            raise Refused(409, "not_bigger", f"Choose a plan bigger than the one you have, for {people_now} {'person' if people_now == 1 else 'people'} or more.")
        return self._ask(self.client.v1.billing_portal.sessions.create, {
            "customer": customer, "return_url": self.return_url, "configuration": self._upgrade_page(price, sold),
            "flow_data": {
                "type": "subscription_update_confirm",
                "subscription_update_confirm": {"subscription": now["id"], "items": [{"id": items[0]["id"], "price": price, "quantity": quantity}]},
                "after_completion": {"type": "redirect", "redirect": {"return_url": f"{self.return_url}?checkout=changed"}},
            },
        }).url

    def _upgrade_page(self, price: str, sold: dict) -> str:
        """The portal settings that allow moving to this price and nothing else; made once for each price. The portal's own settings, which
        the page for the card and invoices uses, keep plan changes off."""
        for found in self._ask(self.client.v1.billing_portal.configurations.list, {"active": True, "limit": 100}).data:
            if (found.to_dict().get("metadata") or {}).get("upgrade_to") == price:
                return found.id
        product = {"product": self._ask(self.client.v1.prices.retrieve, price).product, "prices": [price]}
        if sold["per_person"]:
            product["adjustable_quantity"] = {"enabled": True, "minimum": sold["seats"], "maximum": MOST_PEOPLE}
        return self._ask(self.client.v1.billing_portal.configurations.create, {
            # Stripe refuses plan changes on a page where the card cannot be changed.
            "features": {"payment_method_update": {"enabled": True}, "subscription_update": {
                "enabled": True, "default_allowed_updates": ["price", "quantity"], "products": [product],
                "proration_behavior": "always_invoice",  # the rest of this month's difference is paid now, not found on the next bill
            }},
            "metadata": {"upgrade_to": price},
        }, {"idempotency_key": f"upgrade-page:{price}"}).id

    def portal(self, store, org_id: UUID) -> str:
        """The address of Stripe's own page where the payer changes the card, reads invoices or cancels."""
        customer = store.customer("stripe", org_id)
        if customer is None:
            raise Refused(404, "not_found", "This workspace does not pay through Stripe.")
        return self._ask(self.client.v1.billing_portal.sessions.create, {"customer": customer, "return_url": self.return_url}).url

    def invoice_plan(self, store, org_id: UUID, plan: str, email: str, days_until_due: int, request_id: UUID, people: int | None = None) -> dict:
        """Starts a plan paid by an emailed invoice each month instead of a saved card. The agency can work while the invoice is open;
        Stripe calls the subscription past due once the invoice is."""
        if self.automatic_tax:
            raise Refused(409, "conflict", "Invoiced plans need the agency's address for tax, which is not collected here yet. Use checkout.")
        customer, item = self._ready_to_buy(store, org_id, plan, email, people)
        made = self._ask(self.client.v1.subscriptions.create, {
            "customer": customer, "items": [item], "collection_method": "send_invoice", "days_until_due": days_until_due,
            "metadata": {"org_id": str(org_id)},
        }, {"idempotency_key": f"invoice-plan:{request_id}"})
        return {"subscription_id": made.id, "status": made.status}

    def make_prices(self, store) -> list[str]:
        """Makes each plan on sale a product and a monthly price at Stripe, and a new price where the plan's amount changed. Agencies who
        bought at an older price keep it. Returns what was made. Run by hand: python -m callerwhale_billing stripe-prices"""
        made = []
        for plan in store.plans():
            amount, currency = plan["price_minor"] // (plan["seats"] if plan["per_person"] else 1), plan["currency"]
            if amount <= 0 or not plan["sold_online"] or store.stripe_price(plan["key"], amount, currency):
                continue
            sold = store.stripe_price(plan["key"])  # at another amount: the same product gets one more price
            product = self._ask(self.client.v1.prices.retrieve, sold).product if sold else self._ask(
                self.client.v1.products.create, {"name": f"Caller Whale {plan['name']}", "tax_code": SAAS_TAX_CODE, "metadata": {"plan": plan["key"]}},
                {"idempotency_key": f"product:{plan['key']}"}).id
            price = self._ask(self.client.v1.prices.create, {
                "product": product, "currency": currency.lower(), "unit_amount": amount, "recurring": {"interval": "month"},
                "tax_behavior": "exclusive", "metadata": {"plan": plan["key"]},
            }, {"idempotency_key": f"price:{product}:{amount}:{currency}"})
            store.sell_stripe_price(price.id, plan["key"], amount, currency)
            made.append(f"{plan['name']}: {money.from_minor(amount, currency)} {currency} a month{' for each person' if plan['per_person'] else ''} ({price.id})")
        return made
