"""A payment provider that takes no money, for tests only: it is not in the image, so no server can ever hand out numbers with it."""

import hashlib
import hmac
import json
from datetime import UTC, datetime, timedelta

from callerwhale_billing.numbers import Event, Taken
from callerwhale_billing.store import Refused

KEY = b"practice"


class Practice:
    name = "practice"

    def __init__(self):
        self.pages, self.closed, self.refunds, self.places = {}, set(), {}, {}
        self.paying, self.saved_card, self.down, self.now = False, False, False, None

    def _up(self):
        if self.down:
            raise Refused(503, "payment_provider_unavailable", "The payment provider is not answering.")

    def take(self, payment):
        self._up()
        self.pages[str(payment.order_id)] = payment
        if self.saved_card and payment.subscription_id:
            return Taken(paid=self.paid(str(payment.order_id)))
        return Taken(ref=str(payment.order_id), url=f"https://pay.example.com/{payment.order_id}")

    def close(self, ref):
        self._up()
        if not self.paying:
            self.closed.add(ref)
        return not self.paying

    def refund(self, payment_id, amount_minor, currency, key):
        self._up()
        self.refunds[key] = (payment_id, amount_minor, currency)

    def set_places(self, subscription_id, places, monthly_minor):
        self._up()
        self.places[subscription_id] = (places, monthly_minor)

    def page(self, subscription_id):
        self._up()
        return f"https://pay.example.com/card/{subscription_id}"

    def paid(self, order_id, amount=None, event="1"):
        """What the provider says once the page of this order is paid."""
        payment, now = self.pages[order_id], self.now or datetime.now(UTC)
        return Event(id=f"evt-{order_id}-{event}", kind="paid", order_id=order_id, payment_id=f"pay-{order_id}-{event}",
                     subscription_id=payment.subscription_id or f"sub-{payment.org_id}", amount_minor=amount or payment.amount_minor, currency="usd",
                     period_start=now, period_end=now + timedelta(days=30), happened_at=now)

    def read(self, headers, body):
        if not hmac.compare_digest(headers.get("practice-signature", ""), sign(body)):
            raise Refused(401, "bad_signature", "The signature does not match.")
        said = json.loads(body)
        return self.paid(said["order_id"]) if said.get("order_id") in self.pages else None


def sign(body: bytes) -> str:
    return hmac.new(KEY, body, hashlib.sha256).hexdigest()
