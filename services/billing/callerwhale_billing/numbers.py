"""Extra phone numbers, paid by the month (D441).

crm-core has checked that the agency's owner asks, with a fresh code, and holds the numbers at the phone service. Here: what it costs, whether
it was paid, how many numbers the agency pays for (its places), and giving money back. crm-core then has the numbers bought and says how many
arrived. The order of it never changes: hold, take the money, buy, and what could not be bought is chosen again or paid back.

Which provider takes the money is not decided. Everything about one is behind Gateway: to add one, write a class that does what Gateway says and
hand it to create_app. Until then `gateway` is None: nothing can be bought, and nothing is shown to buy."""

import json
import logging
import math
from dataclasses import dataclass
from datetime import UTC, datetime, timedelta
from typing import Mapping, Protocol
from uuid import UUID

from psycopg.rows import dict_row

from .store import GOOD_STANDING, Refused

log = logging.getLogger("billing")

TIME_TO_CHOOSE = timedelta(hours=24)  # another number in place of one that could not be bought; then the money goes back
LEAST_CHARGE = 50  # cards are not charged less than this
OPEN = ("awaiting_payment", "paid", "choosing", "refunding")


@dataclass(frozen=True)
class Payment:
    """What a gateway is asked to take: amount_minor now, and monthly_minor each month from then on for `places` numbers in all."""

    order_id: UUID
    org_id: UUID
    email: str
    amount_minor: int
    currency: str
    places: int
    monthly_minor: int
    subscription_id: str | None  # the agency's monthly payment, when it has one: it grows, a second is never made
    expires_at: datetime


@dataclass(frozen=True)
class Event:
    """What a provider says happened. id is the provider's own, the same when it says it again."""

    id: str
    kind: str  # paid (an order), renewed, late (a month was not paid), ended, disputed
    order_id: str = ""  # paid
    payment_id: str = ""  # paid, renewed, disputed
    subscription_id: str = ""  # paid, renewed, late, ended
    amount_minor: int = 0
    currency: str = ""
    period_start: datetime | None = None
    period_end: datetime | None = None
    happened_at: datetime | None = None
    test: bool = False  # the provider's test mode: no money moved


@dataclass(frozen=True)
class Taken:
    """Either a page where the owner pays, or, on a card kept from before, that it is paid."""

    ref: str = ""
    url: str = ""
    paid: Event | None = None


class Gateway(Protocol):
    """A payment provider. Everything here may be asked again with the same order or key and must then do nothing twice. What it cannot do
    now it says with Refused."""

    name: str

    def take(self, payment: Payment) -> Taken: ...

    def close(self, ref: str) -> bool:
        """Ends an open page. True: it can never be paid any more. False: it was paid, or is being paid right now."""

    def refund(self, payment_id: str, amount_minor: int, currency: str, key: str) -> None: ...

    def set_places(self, subscription_id: str, places: int, monthly_minor: int) -> None:
        """What is paid from the next month on, with nothing taken or given back now. 0 ends it then,
        and asking again for some before that keeps it running."""

    def page(self, subscription_id: str) -> str:
        """The address of the provider's own page where the payer pays what is due and changes the card."""

    def read(self, headers: Mapping[str, str], body: bytes) -> Event | None:
        """The provider's message, or None for one that changes nothing here. Refused 401 when it is not signed by the provider."""


def cost(price: int, quantity: int, now: datetime, start: datetime | None, end: datetime | None) -> int:
    """What `quantity` more numbers cost today: a month, or the days left of the month already running."""
    whole = price * quantity
    if start is None or end is None or not start <= now < end:
        return whole
    days = max(round((end - start) / timedelta(days=1)), 1)
    left = min(math.ceil((end - now) / timedelta(days=1)), days)
    return min(max(math.ceil(whole * left / days), LEAST_CHARGE), whole)


class Numbers:
    def __init__(self, pool, gateway: Gateway | None, open_to: frozenset[str] = frozenset()):
        """open_to: the agencies that can buy, by id, or "all". Nobody unless said: a real provider is tried by one agency first."""
        self.pool, self.gateway, self.open_to = pool, gateway, open_to

    def _sells_to(self, org_id: UUID) -> bool:
        return self.gateway is not None and ("all" in self.open_to or str(org_id) in self.open_to)

    def _on(self) -> Gateway:
        if self.gateway is None:
            raise Refused(503, "payments_off", "Paying for more numbers is not open yet.")
        return self.gateway

    # ---- reading ----

    @staticmethod
    def _places(cur, org_id) -> dict | None:
        return cur.execute("SELECT * FROM billing.number_places WHERE org_id = %s", (org_id,)).fetchone()

    @staticmethod
    def _next(has: dict) -> int:
        return has["places"] if has["next_places"] is None else has["next_places"]

    @staticmethod
    def _price(cur) -> dict:
        return cur.execute("SELECT amount_minor, currency FROM billing.number_price").fetchone()

    @staticmethod
    def _lock(cur, org_id) -> None:
        cur.execute("SELECT pg_advisory_xact_lock(hashtextextended('billing.numbers:' || %s, 0))", (str(org_id),))

    def of(self, org_id: UUID, quantity: int, now: datetime) -> dict:
        """What an agency pays for, what `quantity` more would cost today, its open order, and how its last one of the week ended."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            price, has = self._price(cur), self._places(cur, org_id)
            order = cur.execute("SELECT * FROM billing.number_orders WHERE org_id = %s AND (state = ANY (%s) OR state = 'refunded' AND updated_at > %s) "
                                "ORDER BY state = 'refunded', state = 'awaiting_payment', created_at DESC LIMIT 1",
                                (org_id, list(OPEN), now - timedelta(days=7))).fetchone()
        active = has is not None and has["status"] == "active"
        period = (has["period_start"], has["period_end"]) if active else (None, None)
        return {
            "open": self._sells_to(org_id), "price_minor": price["amount_minor"], "currency": price["currency"],
            "places": has["places"] if active else 0, "status": has["status"] if has else "none", "disputed": bool(has and has["disputed_at"]),
            # Of a monthly payment that is running, late or not: how many it is for, from when to when, and how many from the next month on.
            "paying_for": has["places"] if has else 0, "next_places": has["next_places"] if has else None,
            "period_start": has["period_start"].isoformat() if has else None, "period_end": has["period_end"].isoformat() if has else None,
            "now_minor": cost(price["amount_minor"], quantity, now, *period), "order": self._shown(order),
        }

    @staticmethod
    def _shown(order: dict | None) -> dict | None:
        if order is None:
            return None
        return {"id": str(order["id"]), "state": order["state"], "quantity": order["quantity"], "target": order["target"],
                "amount_minor": order["amount_minor"], "currency": order["currency"], "url": order["pay_url"] if order["state"] == "awaiting_payment" else "",
                "payer_id": str(order["payer_id"]), "unused": order["unused"], "refund_minor": order["refund_minor"],
                "choose_until": order["choose_until"].isoformat() if order["choose_until"] else None}

    # ---- paying ----

    def open_order(self, org_id: UUID, order_id: UUID, payer_id: UUID, email: str, quantity: int, target: int, expected: int, expires_at: datetime,
                   now: datetime) -> dict:
        """Opens the payment of an order the phone service holds, or answers how it stands. expected is the amount the owner was shown."""
        gateway = self._on()
        if not self._sells_to(org_id):
            raise Refused(503, "payments_off", "Paying for more numbers is not open yet.")
        self._close_others(gateway, org_id, order_id)
        with self.pool.connection() as conn, conn.transaction(), conn.cursor(row_factory=dict_row) as cur:
            self._lock(cur, org_id)
            order = cur.execute("SELECT * FROM billing.number_orders WHERE id = %s", (order_id,)).fetchone()
            if order is not None and order["org_id"] != org_id:
                raise Refused(404, "not_found", "Your agency has no such order.")
            if order is not None and (order["state"] != "awaiting_payment" or order["pay_url"]):
                return self._shown(order)
            has = self._places(cur, org_id)
            if order is None:
                self._may_open(cur, org_id, has, now)
                price = self._price(cur)
                period = (has["period_start"], has["period_end"]) if has and has["status"] == "active" else (None, None)
                amount = cost(price["amount_minor"], quantity, now, *period)
                if amount != expected:
                    raise Refused(409, "price_changed", "The price is not the one you were shown any more. Look at it again before you pay.")
                order = cur.execute(
                    "INSERT INTO billing.number_orders (id, org_id, payer_id, quantity, target, amount_minor, currency, provider, expires_at) "
                    "VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s) RETURNING *",
                    (order_id, org_id, payer_id, quantity, target, amount, price["currency"], gateway.name, expires_at)).fetchone()
            price = self._price(cur)
        # Written down before the provider is asked. No answer: asked again with the same order, which the provider takes once.
        running = has if has and has["status"] == "active" else None
        places = (self._next(running) if running else 0) + order["quantity"]
        taken = gateway.take(Payment(order_id, org_id, email, order["amount_minor"], order["currency"], places, places * price["amount_minor"],
                                     running["subscription_id"] if running else None, order["expires_at"]))
        if taken.paid:
            self.record(taken.paid, now)
        else:
            if not taken.url.startswith("https://"):
                log.error("the payment provider answered no address for a number order")
                raise Refused(503, "payment_provider_refused", "The payment provider could not do that. Nothing was taken.")
            with self.pool.connection() as conn:
                conn.execute("UPDATE billing.number_orders SET pay_ref = %s, pay_url = %s, updated_at = now() WHERE id = %s AND state = 'awaiting_payment'",
                             (taken.ref, taken.url, order_id))
        return self._order(order_id)

    @staticmethod
    def _may_open(cur, org_id: UUID, has: dict | None, now: datetime) -> None:
        plan = cur.execute("SELECT status, period_end FROM billing.subscriptions WHERE org_id = %s", (org_id,)).fetchone()
        if plan is None or plan["status"] not in GOOD_STANDING or plan["period_end"] <= now:
            raise Refused(409, "plan_needed", "Your plan has to be paid before you add phone numbers to it.")
        if has and has["disputed_at"]:
            raise Refused(409, "disputed", "A payment for your numbers was questioned. Write to us under Support.")
        if has and has["status"] == "past_due":
            raise Refused(409, "payment_due", "Pay what is due for the numbers you have first.")
        if cur.execute("SELECT 1 FROM billing.number_orders WHERE org_id = %s AND state = ANY (%s) LIMIT 1", (org_id, list(OPEN))).fetchone():
            raise Refused(409, "conflict", "Your agency already has an order open. Finish that first.")

    def _order(self, order_id: UUID) -> dict:
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            return self._shown(cur.execute("SELECT * FROM billing.number_orders WHERE id = %s", (order_id,)).fetchone())

    def _close_others(self, gateway: Gateway, org_id: UUID, but: UUID) -> None:
        with self.pool.connection() as conn:
            others = conn.execute("SELECT id FROM billing.number_orders WHERE org_id = %s AND state = 'awaiting_payment' AND id <> %s", (org_id, but)).fetchall()
        for (other,) in others:
            self.close(org_id, other)

    def close(self, org_id: UUID, order_id: UUID) -> dict:
        """The owner does not want it, or its time ran out. An order that is being paid stays open."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            order = cur.execute("SELECT * FROM billing.number_orders WHERE id = %s AND org_id = %s", (order_id, org_id)).fetchone()
        if order is None:
            return {"state": "none"}
        if order["state"] == "awaiting_payment":
            # Without a page nothing could be paid, unless the provider never answered: then a payment that comes after all is paid back.
            if order["pay_ref"] and not self._on().close(order["pay_ref"]):
                raise Refused(409, "being_paid", "This order is being paid right now. Wait a moment and look again.")
            with self.pool.connection() as conn:
                conn.execute("UPDATE billing.number_orders SET state = 'closed', updated_at = now() WHERE id = %s AND state = 'awaiting_payment'", (order_id,))
        return self._order(order_id)

    # ---- what the provider says ----

    def record(self, event: Event, now: datetime) -> bool:
        """Applies what the provider said, once. False: it was said before."""
        provider = self._on().name
        with self.pool.connection() as conn, conn.transaction(), conn.cursor(row_factory=dict_row) as cur:
            kept = {key: value.isoformat() if isinstance(value, datetime) else value for key, value in vars(event).items()}
            cur.execute("INSERT INTO billing.webhook_events (provider, event_id, event_type, payload, processed_at) VALUES (%s, %s, %s, %s, now()) ON CONFLICT DO NOTHING",
                        (provider, f"numbers:{event.id}", f"numbers.{event.kind}", json.dumps(kept)))
            if cur.rowcount == 0:
                return False
            if event.kind == "paid":
                self._paid(cur, provider, event, now)
            elif event.kind in ("renewed", "late", "ended"):
                self._month(cur, provider, event, now)
            elif event.kind == "disputed":
                paid = cur.execute("SELECT org_id FROM billing.payments WHERE provider = %s AND provider_payment_id = %s AND for_numbers", (provider, event.payment_id)).fetchone()
                if paid:
                    cur.execute("UPDATE billing.number_places SET disputed_at = %s, updated_at = now() WHERE org_id = %s", (now, paid["org_id"]))
                log.error("number_payment_look: a payment for phone numbers of %s was disputed", paid and paid["org_id"])
        return True

    @staticmethod
    def _income(cur, provider: str, org_id, payment_id: str, amount: int, currency: str, at: datetime, test: bool) -> None:
        cur.execute("INSERT INTO billing.payments (org_id, provider, provider_payment_id, amount_minor, currency, status, at, test, for_numbers) "
                    "VALUES (%s, %s, %s, %s, %s, 'completed', %s, %s, true) ON CONFLICT DO NOTHING", (org_id, provider, payment_id, amount, currency, at, test))

    def _paid(self, cur, provider: str, event: Event, now: datetime) -> None:
        try:
            order_id = UUID(event.order_id)
        except ValueError:
            order_id = None
        found = order_id and cur.execute("SELECT org_id FROM billing.number_orders WHERE id = %s AND provider = %s", (order_id, provider)).fetchone()
        if not found:
            log.error("number_payment_look: payment %s is for no number order here", event.payment_id)
            return
        self._lock(cur, found["org_id"])
        order = cur.execute("SELECT * FROM billing.number_orders WHERE id = %s FOR UPDATE", (order_id,)).fetchone()
        org = order["org_id"]
        self._income(cur, provider, org, event.payment_id, event.amount_minor, event.currency.upper(), event.happened_at or now, event.test)
        if order["state"] not in ("awaiting_payment", "closed"):
            if event.payment_id != order["payment_id"]:
                log.error("number_payment_look: order %s was paid twice, also by %s", order_id, event.payment_id)
            return
        if event.amount_minor < order["amount_minor"] or event.currency.upper() != order["currency"] or not event.period_start or not event.period_end:
            log.error("number_payment_look: payment %s is not what order %s costs: nothing was delivered", event.payment_id, order_id)
            return
        late = order["state"] == "closed"
        cur.execute("UPDATE billing.number_orders SET state = %s, late = %s, unused = %s, choose_until = %s, payment_id = %s, subscription_id = %s, paid_minor = %s, "
                    "test = %s, pay_url = '', updated_at = now() WHERE id = %s",
                    ("choosing" if late else "paid", late, order["quantity"] if late else 0, now if late else None, event.payment_id, event.subscription_id,
                     event.amount_minor, event.test, order_id))
        if not late:
            cur.execute(
                "INSERT INTO billing.number_places (org_id, places, status, provider, subscription_id, period_start, period_end) VALUES (%s, %s, 'active', %s, %s, %s, %s) "
                "ON CONFLICT (org_id) DO UPDATE SET places = CASE WHEN billing.number_places.status = 'ended' THEN 0 ELSE billing.number_places.places END + excluded.places, "
                "status = 'active', provider = excluded.provider, subscription_id = excluded.subscription_id, period_start = excluded.period_start, "
                "period_end = excluded.period_end, next_places = CASE WHEN billing.number_places.status = 'ended' THEN NULL ELSE billing.number_places.next_places + excluded.places END, "
                "updated_at = now()",
                (org, order["quantity"], provider, event.subscription_id, event.period_start, event.period_end))

    def _month(self, cur, provider: str, event: Event, now: datetime) -> None:
        has = cur.execute("SELECT * FROM billing.number_places WHERE provider = %s AND subscription_id = %s FOR UPDATE", (provider, event.subscription_id)).fetchone()
        if has is None:
            log.warning("a message about a monthly payment for numbers that no agency has: kept, not applied")
            return
        if event.kind == "renewed":
            self._income(cur, provider, has["org_id"], event.payment_id, event.amount_minor, event.currency.upper(), event.happened_at or now, event.test)
            # A month older than the one running is only recorded as income: messages come out of order.
            if event.period_start and event.period_end and event.period_end > has["period_end"] and has["status"] != "ended":
                cur.execute("UPDATE billing.number_places SET status = 'active', places = coalesce(next_places, places), next_places = NULL, period_start = %s, period_end = %s, "
                            "updated_at = now() WHERE org_id = %s",
                            (event.period_start, event.period_end, has["org_id"]))
        elif event.kind == "ended":
            cur.execute("UPDATE billing.number_places SET status = 'ended', places = 0, next_places = NULL, updated_at = now() WHERE org_id = %s", (has["org_id"],))
        elif has["status"] == "active" and (event.period_end is None or event.period_end > has["period_end"]):
            cur.execute("UPDATE billing.number_places SET status = 'past_due', updated_at = now() WHERE org_id = %s", (has["org_id"],))

    # ---- what crm-core does after ----

    def tend(self, now: datetime) -> list[str]:
        """Closes pages whose time ran out, and names the agencies with something left to do."""
        with self.pool.connection() as conn:
            over = conn.execute("SELECT org_id, id FROM billing.number_orders WHERE state = 'awaiting_payment' AND expires_at <= %s LIMIT 50", (now,)).fetchall()
        for org_id, order_id in over:
            try:
                self.close(org_id, order_id)
            except Refused as refused:
                log.warning("number order %s stays open: %s", order_id, refused.code)
        with self.pool.connection() as conn:
            # An agency that gave all of them back paid to the end of its month.
            conn.execute("UPDATE billing.number_places SET status = 'ended', places = 0, next_places = NULL, updated_at = now() WHERE next_places = 0 AND status <> 'ended' AND period_end <= %s", (now,))
            silent = conn.execute("SELECT count(*) FROM billing.number_places WHERE status = 'active' AND period_end < %s", (now - timedelta(days=3),)).fetchone()[0]
            if silent:
                log.error("number_payment_look: the provider said nothing about the new month of %s agencies that pay for numbers", silent)
            late = conn.execute("SELECT count(*) FROM billing.number_orders WHERE state IN ('paid', 'refunding') AND updated_at < %s", (now - timedelta(minutes=15),)).fetchone()[0]
            if late:
                log.error("number_payment_look: %s paid orders for numbers wait for over 15 minutes to be bought or paid back", late)
            rows = conn.execute("SELECT org_id::text FROM billing.number_orders WHERE state IN ('paid', 'choosing', 'refunding') "
                                "UNION SELECT org_id::text FROM billing.number_places WHERE disputed_at IS NOT NULL ORDER BY 1 LIMIT 200").fetchall()
        return [row[0] for row in rows]

    def outcome(self, org_id: UUID, order_id: UUID, unused: int, give_back: bool, now: datetime) -> dict:
        """crm-core says how many paid numbers did not arrive. None: the order is done. Else the owner chooses others for a day, and then, or
        at once with give_back, the money for them goes back."""
        with self.pool.connection() as conn, conn.transaction(), conn.cursor(row_factory=dict_row) as cur:
            self._lock(cur, org_id)
            order = cur.execute("SELECT * FROM billing.number_orders WHERE id = %s AND org_id = %s FOR UPDATE", (order_id, org_id)).fetchone()
            if order is None:
                raise Refused(404, "not_found", "Your agency has no such order.")
            if order["state"] in ("paid", "choosing"):
                unused = order["quantity"] if order["late"] else min(max(unused, 0), order["quantity"])
                until = order["choose_until"] or now + TIME_TO_CHOOSE
                state = "done" if unused == 0 else "refunding" if give_back or until <= now else "choosing"
                back = order["paid_minor"] * unused // order["quantity"] if state == "refunding" else 0
                cur.execute("UPDATE billing.number_orders SET state = %s, unused = %s, choose_until = %s, refund_minor = %s, "
                            "updated_at = CASE WHEN state = %s THEN updated_at ELSE now() END WHERE id = %s", (state, unused, until, back, state, order_id))
                if state == "refunding" and not order["late"]:
                    cur.execute("UPDATE billing.number_places SET places = greatest(places - %s, 0), next_places = CASE WHEN next_places IS NOT NULL THEN greatest(next_places - %s, 0) END, updated_at = now() WHERE org_id = %s", (unused, unused, org_id))
        return self._give_back(org_id, order_id, now)

    def _give_back(self, org_id: UUID, order_id: UUID, now: datetime) -> dict:
        """Sends the money of a refunding order back and lowers the monthly payment. When the provider does not answer it stays refunding and
        crm-core asks again; the key makes the provider pay it back once."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            order = cur.execute("SELECT * FROM billing.number_orders WHERE id = %s", (order_id,)).fetchone()
            has, price = self._places(cur, org_id), self._price(cur)
        if order["state"] != "refunding":
            return self._shown(order)
        gateway = self._on()
        places = self._next(has) if has and has["status"] != "ended" and has["subscription_id"] == order["subscription_id"] else 0
        gateway.set_places(order["subscription_id"], places, places * price["amount_minor"])
        gateway.refund(order["payment_id"], order["refund_minor"], order["currency"], f"number-refund:{order_id}")
        with self.pool.connection() as conn, conn.transaction(), conn.cursor(row_factory=dict_row) as cur:
            cur.execute("UPDATE billing.number_orders SET state = 'refunded', updated_at = now() WHERE id = %s AND state = 'refunding'", (order_id,))
            if cur.rowcount:
                self._income(cur, order["provider"], org_id, f"{order['payment_id']}:refunded:{order_id}", -order["refund_minor"], order["currency"], now, order["test"])
                if has and has["places"] == 0:
                    cur.execute("UPDATE billing.number_places SET status = 'ended' WHERE org_id = %s AND subscription_id = %s AND places = 0", (org_id, order["subscription_id"]))
        return self._order(order_id)

    # ---- over time (D442) ----

    def set_next(self, org_id: UUID, places: int) -> dict:
        """How many the agency pays for from its next month on, never more than now: more is bought. Said again it changes nothing."""
        gateway = self._on()
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            has, price = self._places(cur, org_id), self._price(cur)
        if has is None or has["status"] != "active":
            raise Refused(409, "not_paying", "This agency pays for no numbers now.")
        places = min(places, has["places"])
        if places != self._next(has):
            gateway.set_places(has["subscription_id"], places, places * price["amount_minor"])
            with self.pool.connection() as conn:
                # Not when an order was paid meanwhile: crm-core works it out again.
                kept = conn.execute("UPDATE billing.number_places SET next_places = %s, updated_at = now() WHERE org_id = %s AND status = 'active' AND places = %s "
                                    "AND next_places IS NOT DISTINCT FROM %s", (None if places == has["places"] else places, org_id, has["places"], has["next_places"])).rowcount
            if not kept:  # the provider hears what is true now
                with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
                    has = self._places(cur, org_id)
                places = self._next(has) if has["status"] != "ended" else 0
                gateway.set_places(has["subscription_id"], places, places * price["amount_minor"])
        return {"next_places": places}

    def page(self, org_id: UUID) -> dict:
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            has = self._places(cur, org_id)
        if has is None or has["status"] == "ended":
            raise Refused(409, "not_paying", "Your agency pays for no extra numbers now.")
        url = self._on().page(has["subscription_id"])
        if not url.startswith("https://"):
            log.error("the payment provider answered no address for its payment page")
            raise Refused(503, "payment_provider_refused", "The payment provider could not do that.")
        return {"url": url}

    def dispute_seen(self, org_id: UUID) -> None:
        """crm-core stopped the agency taking numbers, which staff lift: the dispute is in their hands."""
        with self.pool.connection() as conn:
            conn.execute("UPDATE billing.number_places SET disputed_at = NULL, updated_at = now() WHERE org_id = %s", (org_id,))
