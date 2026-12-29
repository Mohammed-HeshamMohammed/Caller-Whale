"""Everything billing reads and writes, as one class so the web layer never writes SQL. Each method is one transaction."""

import json
import logging
from dataclasses import dataclass
from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

import psycopg.errors
from psycopg.rows import dict_row
from psycopg_pool import ConnectionPool

from . import money
from .paddle import STATUSES

log = logging.getLogger("billing")

# Subscription states in which the workspace can be used.
GOOD_STANDING = {"trialing", "active"}

# Limits a workspace has. seats and monthly_minutes come from billing.plans, the rest from billing.plan_limits; staff may override
# any of them for one workspace (billing.org_limit_overrides). None means unlimited.
DISCOUNT_REASONS = ("shared_learning",)
DISCOUNT_KINDS = ("ai", "minutes", "texts")
NAMES = {"minutes": "call minutes", "skiptrace": "skip tracing credits"}  # what people read
LIMIT_KEYS = ("seats", "clients", "active_leads", "imports_monthly", "monthly_minutes", "skiptrace_credits", "file_storage_mb", "phone_numbers")


def plan_limits(conn, plan_key: str, people: int | None = None) -> dict:
    """What a plan allows, every key present. A plan sold per person allows more for each person paid for."""
    row = conn.execute("SELECT seats, monthly_minutes, per_person FROM billing.plans WHERE key = %s", (plan_key,)).fetchone()
    limits = {key: None for key in LIMIT_KEYS}
    if row is not None:
        limits["seats"], limits["monthly_minutes"] = _first(row, "seats", 0), _first(row, "monthly_minutes", 1)
    for found in conn.execute("SELECT key, value FROM billing.plan_limits WHERE plan_key = %s", (plan_key,)).fetchall():
        limits[_first(found, "key", 0)] = _first(found, "value", 1)
    if people and row is not None and _first(row, "per_person", 2):
        fewest = _first(row, "seats", 0)
        limits = {key: None if value is None else value * people // fewest for key, value in limits.items()}
    return limits


def effective_limits(conn, org_id: UUID, plan_key: str) -> tuple[dict, dict]:
    """(the workspace's limits, the overrides among them)."""
    paid_for = conn.execute("SELECT people FROM billing.subscriptions WHERE org_id = %s", (org_id,)).fetchone()
    limits = plan_limits(conn, plan_key, _first(paid_for, "people", 0) if paid_for else None)
    overrides = {_first(r, "key", 0): _first(r, "value", 1)
                 for r in conn.execute("SELECT key, value FROM billing.org_limit_overrides WHERE org_id = %s", (org_id,)).fetchall()}
    limits.update(overrides)
    return limits, overrides


def _first(row, name: str, index: int):
    """A column of a row read as a tuple or a dict (the connection may use either row factory)."""
    return row[name] if isinstance(row, dict) else row[index]


class Refused(Exception):
    """A request the rules refuse: the code programs read and the sentence people read."""

    def __init__(self, status: int, code: str, message: str):
        super().__init__(message)
        self.status, self.code, self.message = status, code, message


def _uuid_or_none(value) -> str | None:
    """A person's id from the provider's custom data, or None when it is missing or not an id."""
    try:
        return str(UUID(str(value))) if value else None
    except ValueError:
        return None


def _moment(value) -> datetime | None:
    """When a provider event happened (Paddle's occurred_at), or None when it is missing or unreadable."""
    try:
        moment = datetime.fromisoformat(str(value)) if value else None
    except ValueError:
        return None
    return moment if moment is None or moment.tzinfo is not None else moment.replace(tzinfo=UTC)


def add_months(moment: datetime, months: int) -> datetime:
    """The same day and time `months` calendar months later (the last day of the month when that day does not exist there)."""
    index = moment.month - 1 + months
    year, month = moment.year + index // 12, index % 12 + 1
    last = (datetime(year + (month == 12), month % 12 + 1, 1, tzinfo=moment.tzinfo) - timedelta(days=1)).day
    return moment.replace(year=year, month=month, day=min(moment.day, last))


def month_of(now: datetime) -> tuple[datetime, datetime]:
    """The calendar month (UTC) that contains now: credits reset on the first."""
    start = datetime(now.year, now.month, 1, tzinfo=UTC)
    end = datetime(now.year + (now.month == 12), now.month % 12 + 1, 1, tzinfo=UTC)
    return start, end


@dataclass
class Reservation:
    limited: bool
    duplicate: bool = False
    used: int = 0
    allowed: int | None = None

    def as_json(self) -> dict:
        body = {"limited": self.limited, "duplicate": self.duplicate}
        if self.limited:
            body.update(used=self.used, allowed=self.allowed, remaining=max(0, (self.allowed or 0) - self.used))
        return body


class Store:
    def __init__(self, pool: ConnectionPool, stripe_test: bool = False):
        """stripe_test: Stripe's key is a test one. Its customers, prices and subscriptions are not those of the live one."""
        self.pool, self.stripe_test = pool, stripe_test

    def plans(self) -> list[dict]:
        """The plans offered. per_person: sold for `seats` people or more, and the price is for that many. on_sale: Stripe has a
        price for exactly what the plan costs now. sold_online: may be put on sale at all."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute(
                "SELECT p.key, p.name, p.seats, p.monthly_minutes, p.price_minor, p.currency, p.per_person, p.sold_online, EXISTS (SELECT 1 FROM billing.stripe_prices s "
                "WHERE s.plan_key = p.key AND s.on_sale AND s.test = %s AND s.currency = p.currency "
                "AND s.amount_minor = p.price_minor / CASE WHEN p.per_person THEN p.seats ELSE 1 END) AS on_sale "
                "FROM billing.plans p WHERE p.active ORDER BY p.price_minor, p.key", (self.stripe_test,))
            rows = cur.fetchall()
            for row in rows:
                row["limits"] = plan_limits(conn, row["key"])
        for row in rows:
            row["price"] = str(money.from_minor(row["price_minor"], row["currency"]))
        return rows

    def entitlements(self, org_id: UUID) -> dict:
        """What one workspace may use: its plan's limits with staff overrides on top, and the discounts it earned. A
        workspace without a plan has no limits here."""
        discounts = self.discounts(org_id)
        with self.pool.connection() as conn:
            row = conn.execute("SELECT plan_key FROM billing.subscriptions WHERE org_id = %s", (org_id,)).fetchone()
            if row is None:
                return {"org_id": str(org_id), "plan": None, "limits": {key: None for key in LIMIT_KEYS}, "overrides": {}, "discounts": discounts}
            limits, overrides = effective_limits(conn, org_id, row[0])
        return {"org_id": str(org_id), "plan": row[0], "limits": limits, "overrides": overrides, "discounts": discounts}

    def set_discount(self, org_id: UUID, reason: str, kind: str, percent: int) -> dict:
        """Gives a workspace a discount for a reason, or ends it (percent 0). Answers the workspace's discounts by kind."""
        if reason not in DISCOUNT_REASONS or kind not in DISCOUNT_KINDS or not 0 <= percent <= 100:
            raise Refused(400, "bad_request", "reason is shared_learning; kind is ai, minutes or texts; percent is 0 to 100")
        with self.pool.connection() as conn:
            if percent == 0:
                conn.execute("DELETE FROM billing.discounts WHERE org_id = %s AND reason = %s AND kind = %s", (org_id, reason, kind))
            else:
                conn.execute(
                    "INSERT INTO billing.discounts (org_id, reason, kind, percent) VALUES (%s, %s, %s, %s) "
                    "ON CONFLICT (org_id, reason, kind) DO UPDATE SET percent = excluded.percent",
                    (org_id, reason, kind, percent),
                )
        return self.discounts(org_id)

    def allowance_use(self, org_id: UUID) -> list[dict]:
        """The plan's call minutes and skip tracing credits for this period and how much of each is used (CRM-12: the owner's overview
        shows one running low). Unlimited ones, and a workspace without a plan here, have none."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute("SELECT period_start, period_end, plan_key FROM billing.subscriptions WHERE org_id = %s", (org_id,))
            row = cur.fetchone()
            if row is None:
                return []
            limits = effective_limits(conn, org_id, row["plan_key"])[0]
            out = []
            for kind, key in (("minutes", "monthly_minutes"), ("skiptrace", "skiptrace_credits")):
                allowed = limits.get(key)
                if allowed is None:
                    continue
                cur.execute(
                    "SELECT coalesce(sum(amount), 0)::bigint AS used FROM billing.ledger WHERE account_id = %s AND kind = %s AND at >= %s AND at < %s",
                    (org_id, kind, row["period_start"], row["period_end"]),
                )
                out.append({"kind": kind, "allowed": allowed, "used": cur.fetchone()["used"]})
            return out

    def discounts(self, org_id: UUID) -> dict:
        """The largest discount the workspace has for each kind, in percent."""
        with self.pool.connection() as conn:
            rows = conn.execute("SELECT kind, max(percent) FROM billing.discounts WHERE org_id = %s GROUP BY kind", (org_id,)).fetchall()
        return {_first(r, "kind", 0): _first(r, "max", 1) for r in rows}

    def summary(self, now: datetime) -> dict:
        """What the platform owner's dashboard shows: money taken, who is on which plan, and what is being used. Totals only: no card
        or payment-provider details, and people appear by id."""
        start, end = month_of(now)
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute(
                # A plan staff gave for free, or bought in the provider's test mode, brings in nothing (D435).
                "SELECT s.plan_key, p.name, p.currency, CASE WHEN s.test OR s.provider = 'comp' THEN 0 "
                "WHEN p.per_person AND s.people IS NOT NULL THEN p.price_minor / p.seats * s.people "
                "ELSE p.price_minor END AS price_minor, s.status, count(*)::int AS workspaces "
                "FROM billing.subscriptions s JOIN billing.plans p ON p.key = s.plan_key GROUP BY 1, 2, 3, 4, 5 ORDER BY workspaces DESC"
            )
            subscriptions = cur.fetchall()
            cur.execute(
                "SELECT to_char(date_trunc('month', at), 'YYYY-MM') AS month, currency, coalesce(sum(amount_minor), 0)::bigint AS amount_minor, count(*)::int AS payments, "
                # What came through the payment provider, which takes its fee; a transfer staff recorded by hand has none (D435).
                "coalesce(sum(amount_minor) FILTER (WHERE provider <> 'manual'), 0)::bigint AS provider_minor, (count(*) FILTER (WHERE provider <> 'manual'))::int AS provider_payments "
                "FROM billing.payments WHERE status IN ('completed', 'paid', 'billed') AND NOT test AND at >= %s GROUP BY 1, 2 ORDER BY 1",
                (now - timedelta(days=365),),
            )
            revenue = cur.fetchall()
            # The ledger holds only what came out of a plan's allowance; minutes of a workspace with no plan are in the usage alone (D435).
            used = ("(SELECT account_id, kind, amount FROM billing.ledger WHERE at >= %s AND at < %s UNION ALL "
                    "SELECT u.org_id, u.kind, u.amount FROM billing.usage u WHERE u.kind IN ('minutes', 'skiptrace') AND u.at >= %s AND u.at < %s AND NOT EXISTS "
                    "(SELECT 1 FROM billing.ledger l WHERE l.account_id = u.org_id AND l.kind = u.kind AND l.request_id = u.request_id)) used")
            cur.execute(f"SELECT kind, sum(amount)::bigint AS total FROM {used} GROUP BY kind", (start, end, start, end))
            usage = {row["kind"]: row["total"] for row in cur.fetchall()}
            cur.execute(f"SELECT account_id::text AS account_id, kind, sum(amount)::bigint AS total FROM {used} GROUP BY 1, 2 ORDER BY total DESC LIMIT 20",
                        (start, end, start, end))
            top = cur.fetchall()
            # How close each workspace is to the minutes its plan includes, in the plan's current period: the nearest first. The
            # dashboard uses it to show who needs extra minutes bought for them, and what the minutes past the allowance cost.
            cur.execute(
                "SELECT org_id, plan_key, allowed, status, used FROM ("
                "SELECT s.org_id::text AS org_id, s.plan_key, CASE WHEN p.per_person AND s.people IS NOT NULL THEN p.monthly_minutes * s.people / p.seats "
                "ELSE p.monthly_minutes END AS allowed, s.status, "
                "coalesce((SELECT sum(l.amount) FROM billing.ledger l WHERE l.account_id = s.org_id AND l.kind = 'minutes' "
                "AND l.at >= s.period_start AND l.at < s.period_end), 0)::bigint AS used "
                "FROM billing.subscriptions s JOIN billing.plans p ON p.key = s.plan_key "
                "WHERE s.status IN ('active', 'trialing', 'past_due') AND p.monthly_minutes > 0"
                ") nearest ORDER BY used::numeric / allowed DESC, org_id LIMIT 100"
            )
            allowances = cur.fetchall()
        return {
            "as_of": now.isoformat(), "subscriptions": subscriptions, "revenue_by_month": revenue, "usage_this_month": usage,
            "top_usage": top, "allowances": allowances,
        }

    def agency_plans(self) -> list[dict]:
        """Every workspace's plan, for the staff's list of agencies. payment is how it is paid for: trial, free, manual, or the provider."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute(
                "SELECT org_id::text AS org_id, plan_key AS plan, status, CASE WHEN status = 'trialing' THEN 'trial' WHEN provider = 'comp' THEN 'free' ELSE coalesce(provider, '') END AS payment, "
                "extract(epoch FROM period_start)::bigint AS period_start, extract(epoch FROM period_end)::bigint AS period_end FROM billing.subscriptions ORDER BY org_id"
            )
            return cur.fetchall()

    def admin_usage(self, now: datetime) -> dict:
        """Each workspace's usage by month and its payments over the last year, and the subscriptions that are past due. A payment made in
        the provider's test mode has the status `test`, so nobody counts it as money."""
        since = (now - timedelta(days=366)).replace(day=1, hour=0, minute=0, second=0, microsecond=0)
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute(
                "SELECT org_id::text AS org_id, to_char(date_trunc('month', at AT TIME ZONE 'UTC'), 'YYYY-MM') AS month, kind, sum(amount)::bigint AS amount "
                "FROM billing.usage WHERE at >= %s GROUP BY 1, 2, 3 ORDER BY 1, 2, 3", (since,))
            usage = cur.fetchall()
            cur.execute(
                "SELECT org_id::text AS org_id, to_char(at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS at, amount_minor, currency, status, provider, first FROM ("
                "SELECT id, org_id, at, amount_minor, currency, provider, status, (status IN ('completed', 'paid', 'billed') AND NOT for_numbers AND row_number() OVER (PARTITION BY org_id, for_numbers, status IN ('completed', 'paid', 'billed') ORDER BY at, id) = 1) AS first "
                "FROM (SELECT id, org_id, at, amount_minor, currency, provider, for_numbers, CASE WHEN test THEN 'test' ELSE status END AS status "
                "FROM billing.payments WHERE org_id IS NOT NULL) seen) p WHERE at >= %s ORDER BY at DESC, id DESC LIMIT 20000", (since,))
            payments = cur.fetchall()
            cur.execute("SELECT org_id::text AS org_id, plan_key, status, period_end FROM billing.subscriptions WHERE status IN ('past_due', 'paused', 'unpaid') ORDER BY period_end")
            past_due = [{**row, "period_end": row["period_end"].isoformat()} for row in cur.fetchall()]
        return {"as_of": now.isoformat(), "usage": usage, "payments": payments, "past_due": past_due}

    def standing(self, org_id: UUID, now: datetime) -> dict:
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute(
                "SELECT s.plan_key, s.status, s.period_start, s.period_end, s.provider, s.payer_id, s.test, coalesce(s.people, p.seats) AS people "
                "FROM billing.subscriptions s "
                "JOIN billing.plans p ON p.key = s.plan_key WHERE s.org_id = %s",
                (org_id,),
            )
            sub = cur.fetchone()
            if sub is None:
                return {"org_id": str(org_id), "plan": None, "limited": False, "payment_required": False}
            cur.execute(
                "SELECT coalesce(sum(amount), 0)::bigint AS used FROM billing.ledger WHERE account_id = %s AND kind = 'minutes' AND at >= %s AND at < %s",
                (org_id, sub["period_start"], sub["period_end"]),
            )
            used = cur.fetchone()["used"]
            limits, _ = effective_limits(conn, org_id, sub["plan_key"])
        unpaid = sub["status"] not in GOOD_STANDING or sub["period_end"] <= now
        # A plan bought in test mode lasts to the end of its month, but with the live key nobody pays for it: its owner can buy one.
        provider = None if sub["test"] and not self.stripe_test else sub["provider"]
        return {
            "org_id": str(org_id), "plan": sub["plan_key"], "status": sub["status"], "period_end": sub["period_end"].isoformat(),
            "seats": limits["seats"], "minutes_allowed": limits["monthly_minutes"], "minutes_used": used, "limited": True, "payment_required": unpaid,
            "limits": limits,
            # Paid through the payment provider, and by whom: a handover of ownership waits for the new owner to pay (D70).
            "provider_paid": provider is not None and sub["status"] not in ("canceled",),
            "payer_id": str(sub["payer_id"]) if sub["payer_id"] else None,
            "provider": provider,  # stripe or paddle; manual, comp or None when staff gave the plan
            "people": sub["people"],  # how many the plan is paid for, whatever limits staff set
        }

    def reserve(self, kind: str, account_id: UUID, amount: int, request_id: UUID, detail: str, now: datetime) -> Reservation:
        """Takes call minutes or skip tracing credits (account = workspace) or desktop credits (account = person) from this period's
        allowance, once per request id. The allowance row stays locked until the use is written, so two requests cannot both take the
        last unit."""
        if kind not in ("minutes", "skiptrace", "credits"):
            raise Refused(400, "bad_request", "kind is minutes, skiptrace or credits")
        if not 1 <= amount <= 10_000_000:
            raise Refused(400, "bad_request", "Use 1 to 10,000,000 at a time.")
        detail = detail.strip()[:200]
        with self.pool.connection() as conn, conn.transaction(), conn.cursor(row_factory=dict_row) as cur:
            return take_allowance(cur, kind, account_id, amount, request_id, detail, now, write=True)

    def set_credit_limit(self, user_id: UUID, monthly_credits: int | None) -> None:
        with self.pool.connection() as conn, conn.transaction():
            if monthly_credits is None:
                conn.execute("DELETE FROM billing.credit_limits WHERE user_id = %s", (user_id,))
            else:
                conn.execute(
                    "INSERT INTO billing.credit_limits (user_id, monthly_credits) VALUES (%s, %s) "
                    "ON CONFLICT (user_id) DO UPDATE SET monthly_credits = excluded.monthly_credits, updated_at = now()",
                    (user_id, monthly_credits),
                )

    def start_trial(self, org_id: UUID, plan_key: str, days: int, now: datetime) -> bool:
        """Opens a trial for a new workspace. A workspace that already has a subscription keeps it."""
        with self.pool.connection() as conn, conn.transaction():
            cur = conn.execute(
                "INSERT INTO billing.subscriptions (org_id, plan_key, status, period_start, period_end) "
                "SELECT %s, key, 'trialing', %s, %s FROM billing.plans WHERE key = %s AND active ON CONFLICT (org_id) DO NOTHING",
                (org_id, now, now + timedelta(days=days), plan_key),
            )
            if cur.rowcount == 0:
                exists = conn.execute("SELECT 1 FROM billing.plans WHERE key = %s AND active", (plan_key,)).fetchone()
                if exists is None:
                    raise Refused(400, "bad_request", f"{plan_key} is not a plan.")
                return False
            return True

    def assign_membership(self, org_id: UUID, plan_key: str, payment: str, days: int, months: int, amount_minor: int | None, now: datetime,
                          limits: dict | None = None, set_by: str = "") -> dict:
        """Gives a workspace a plan by hand, for an owner or cofounder who has arranged it with the person.

        trial: the plan, free, for `days`. free: the plan with no payment, for `months`. manual: the plan, paid outside the payment
        provider (a bank transfer, cash), for `months`, and the payment is recorded so it counts as revenue. A workspace that is paying
        through the payment provider is not changed: its subscription belongs to the provider's webhooks.

        limits: when given, the workspace's limits ({key: number, or None for unlimited}); a key left out keeps the plan's value. Only
        values that differ from the plan are stored, as overrides, and earlier overrides are replaced."""
        if payment not in ("trial", "free", "manual"):
            raise Refused(400, "bad_request", "Choose trial, free or paid manually.")
        for limit, value in (limits or {}).items():
            if limit not in LIMIT_KEYS:
                raise Refused(400, "bad_request", f"{limit} is not a limit.")
            if value is not None and (not isinstance(value, int) or isinstance(value, bool) or not 0 <= value <= 1_000_000_000_000):
                raise Refused(400, "bad_request", f"{limit} must be a whole number of 0 or more, or unlimited.")
        if limits is not None and limits.get("seats") == 0:
            raise Refused(400, "bad_request", "A workspace needs at least one seat.")
        with self.pool.connection() as conn, conn.transaction():
            plan = conn.execute("SELECT key, name, price_minor, currency, per_person, seats FROM billing.plans WHERE key = %s AND active", (plan_key,)).fetchone()
            if plan is None:
                raise Refused(400, "bad_request", f"{plan_key} is not a plan.")
            key, name, price_minor, currency, per_person, fewest = plan
            seats = (limits or {}).get("seats")
            if per_person and seats is not None and seats < fewest:
                raise Refused(400, "too_few_people", f"{name} is for {fewest} people or more.")
            current = conn.execute("SELECT test, provider_subscription_id, status, period_end FROM billing.subscriptions WHERE org_id = %s FOR UPDATE", (org_id,)).fetchone()
            if current is not None and (self.stripe_test or not current[0]) and current[1] is not None and current[2] in GOOD_STANDING and current[3] > now:
                raise Refused(409, "conflict", "This workspace pays through the payment provider already. Change that plan there.")
            if payment == "trial":
                status, provider, ends = "trialing", None, now + timedelta(days=days)
            else:
                status, provider, ends = "active", ("manual" if payment == "manual" else "comp"), add_months(now, months)
            conn.execute(
                "INSERT INTO billing.subscriptions (org_id, plan_key, status, period_start, period_end, provider, provider_subscription_id, provider_event_at, updated_at) "
                "VALUES (%s, %s, %s, %s, %s, %s, NULL, %s, now()) ON CONFLICT (org_id) DO UPDATE SET plan_key = EXCLUDED.plan_key, status = EXCLUDED.status, "
                "period_start = EXCLUDED.period_start, period_end = EXCLUDED.period_end, provider = EXCLUDED.provider, provider_subscription_id = NULL, "
                "provider_event_at = EXCLUDED.provider_event_at, people = NULL, test = false, updated_at = now()",
                (org_id, key, status, now, ends, provider, now),
            )
            paid = 0
            if payment == "manual":
                paid = price_minor * months if amount_minor is None else amount_minor
                conn.execute(
                    "INSERT INTO billing.payments (org_id, provider, provider_payment_id, amount_minor, currency, status, at) VALUES (%s, 'manual', %s, %s, %s, 'completed', %s)",
                    (org_id, f"manual-{uuid4()}", paid, currency, now),
                )
            if limits is not None:
                base = plan_limits(conn, key)
                conn.execute("DELETE FROM billing.org_limit_overrides WHERE org_id = %s", (org_id,))
                for limit, value in limits.items():
                    if value != base[limit]:
                        conn.execute(
                            "INSERT INTO billing.org_limit_overrides (org_id, key, value, reason, set_by) VALUES (%s, %s, %s, 'given with the membership', %s)",
                            (org_id, limit, value, set_by[:100]),
                        )
            given_limits, overrides = effective_limits(conn, org_id, key)
        return {"org_id": str(org_id), "plan": key, "plan_name": name, "payment": payment, "status": status, "period_end": ends.isoformat(),
                "paid_minor": paid, "currency": currency, "limits": given_limits, "overrides": overrides}

    def customer(self, provider: str, org_id: UUID) -> str | None:
        """Who the workspace is at the provider."""
        with self.pool.connection() as conn:
            row = conn.execute("SELECT customer_id FROM billing.customers WHERE provider = %s AND org_id = %s AND test = %s", (provider, org_id, self.stripe_test)).fetchone()
        return row[0] if row else None

    def keep_customer(self, provider: str, org_id: UUID, customer_id: str) -> str:
        """Remembers the workspace's customer and answers the one that counts: the first one kept, when two were made at once."""
        with self.pool.connection() as conn, conn.transaction():
            conn.execute("INSERT INTO billing.customers (provider, customer_id, org_id, test) VALUES (%s, %s, %s, %s) ON CONFLICT DO NOTHING", (provider, customer_id, org_id, self.stripe_test))
            row = conn.execute("SELECT customer_id FROM billing.customers WHERE provider = %s AND org_id = %s AND test = %s", (provider, org_id, self.stripe_test)).fetchone()
        if row is None:
            raise Refused(409, "conflict", "That customer belongs to another workspace.")
        return row[0]

    def refuse_if_provider_paid(self, org_id: UUID, now: datetime | None = None) -> None:
        """A workspace that already pays through a provider (either one) cannot buy a second plan. One bought in test mode does not
        count once the key is live."""
        with self.pool.connection() as conn:
            row = conn.execute("SELECT status, period_end FROM billing.subscriptions WHERE org_id = %s AND provider_subscription_id IS NOT NULL AND (%s OR NOT test)",
                               (org_id, self.stripe_test)).fetchone()
        if row and row[0] in GOOD_STANDING and row[1] > (now or datetime.now(UTC)):
            raise Refused(409, "conflict", "This workspace already has a subscription. Change it in the billing portal.")

    def stripe_price(self, plan_key: str, amount_minor: int | None = None, currency: str | None = None) -> str | None:
        """The Stripe price a plan is on sale as; with an amount and currency, only when it still costs that."""
        with self.pool.connection() as conn:
            row = conn.execute(
                "SELECT s.price_id, s.amount_minor, s.currency FROM billing.stripe_prices s JOIN billing.plans p ON p.key = s.plan_key AND p.active "
                "WHERE s.plan_key = %s AND s.on_sale AND s.test = %s", (plan_key, self.stripe_test)).fetchone()
        return row[0] if row and amount_minor in (None, row[1]) and currency in (None, row[2]) else None

    def sold_as(self, price_id: str) -> dict | None:
        """The plan someone at this Stripe price has, and what they pay for one of it; also at a price no longer on sale."""
        with self.pool.connection() as conn, conn.cursor(row_factory=dict_row) as cur:
            cur.execute("SELECT p.key, p.seats, p.per_person, s.amount_minor FROM billing.stripe_prices s JOIN billing.plans p ON p.key = s.plan_key "
                        "WHERE s.price_id = %s", (price_id,))
            return cur.fetchone()

    def sell_stripe_price(self, price_id: str, plan_key: str, amount_minor: int, currency: str) -> None:
        """Puts a plan on sale at a new Stripe price. The older ones stay known, for the agencies who still pay them."""
        with self.pool.connection() as conn, conn.transaction():
            conn.execute("UPDATE billing.stripe_prices SET on_sale = false WHERE plan_key = %s AND on_sale AND test = %s", (plan_key, self.stripe_test))
            conn.execute("INSERT INTO billing.stripe_prices (price_id, plan_key, amount_minor, currency, test) VALUES (%s, %s, %s, %s, %s) "
                         "ON CONFLICT (price_id) DO UPDATE SET on_sale = true", (price_id, plan_key, amount_minor, currency, self.stripe_test))

    def record_webhook(self, provider: str, event: dict, now: datetime | None = None, received: dict | None = None) -> tuple[bool, str | None]:
        """Stores a provider event once and applies it. Returns (new, org whose standing changed). `received` is the event as the
        provider sent it, kept instead of `event` when that is our reading of it (Stripe)."""
        event_id, event_type = str(event.get("event_id") or ""), str(event.get("event_type") or "")
        if not event_id or not event_type:
            raise Refused(400, "bad_request", "The event has no id or type.")
        with self.pool.connection() as conn, conn.transaction():
            cur = conn.execute(
                "INSERT INTO billing.webhook_events (provider, event_id, event_type, payload) VALUES (%s, %s, %s, %s) ON CONFLICT DO NOTHING",
                (provider, event_id, str((received or {}).get("type") or event_type), json.dumps(received or event)),
            )
            if cur.rowcount == 0:
                return False, None
            test = (received or {}).get("livemode") is False  # Stripe's test mode: no money moved
            org = self._apply(conn, provider, event_type, event.get("data") or {}, _moment(event.get("occurred_at")), now or datetime.now(UTC), test)
            conn.execute("UPDATE billing.webhook_events SET processed_at = now() WHERE provider = %s AND event_id = %s", (provider, event_id))
            return True, org

    @staticmethod
    def _write_subscription(conn, event_type: str, org: str, sql: str, params: tuple) -> str | None:
        """Writes a subscription event; one that names a subscription another workspace took at the same moment is kept, not applied,
        rather than an error Paddle sends again and again (CRM-32 review)."""
        try:
            with conn.transaction():
                conn.execute(sql, params)
        except psycopg.errors.UniqueViolation:
            log.warning("subscription event %s names a subscription another workspace has: kept, not applied", event_type)
            return None
        return org

    def _apply(self, conn, provider: str, event_type: str, data: dict, occurred: datetime | None, now: datetime, test: bool = False) -> str | None:
        named = (data.get("custom_data") or {}).get("org_id")
        org = _uuid_or_none(named)
        payer = _uuid_or_none((data.get("custom_data") or {}).get("payer_id"))
        if data.get("customer_id"):  # Stripe's events name the customer, not the workspace
            known = conn.execute("SELECT org_id FROM billing.customers WHERE provider = %s AND customer_id = %s", (provider, data["customer_id"])).fetchone()
            org = str(known[0]) if known else None
        if named and org is None:
            log.warning("event %s names a workspace that is no id: kept, not applied", event_type)
            return None
        if event_type.startswith("subscription."):
            status = STATUSES.get(str(data.get("status")))
            period = data.get("current_billing_period") or {}
            items = data.get("items") or []
            item = items[0] if items else {}
            price, quantity = (item.get("price") or {}).get("id"), item.get("quantity")
            if not org or status is None:
                log.warning("subscription event %s without a workspace or a known status: kept, not applied", event_type)
                return None
            if occurred is None:
                # Paddle always says when an event happened; without it the event cannot be put in order (CRM-32 review).
                log.warning("subscription event %s without a time it happened: kept, not applied", event_type)
                return None
            sold_as = ("SELECT p.key, p.per_person FROM billing.stripe_prices s JOIN billing.plans p ON p.key = s.plan_key WHERE s.price_id = %s" if provider == "stripe"
                       else "SELECT key, per_person FROM billing.plans WHERE provider_price_id = %s")
            plan = conn.execute(sold_as, (price,)).fetchone()
            if plan is None:
                log.warning("subscription event %s names a price that is no plan here: kept, not applied", event_type)
                return None
            people = quantity if plan[1] and isinstance(quantity, int) and quantity > 0 else None
            # One event about a workspace at a time, also before it has a subscription row to lock (CRM-32 review).
            conn.execute("SELECT pg_advisory_xact_lock(hashtextextended('billing.subscription:' || %s, 0))", (org,))
            # Paddle does not deliver in order (CRM-32 review). An event that happened before the one applied last is kept, not applied;
            # and one about another subscription than the workspace's own (an old one, or none: a membership staff gave) does not end
            # a subscription that is in use.
            current = conn.execute(
                "SELECT status, period_end, provider_subscription_id, provider_event_at FROM billing.subscriptions WHERE org_id = %s FOR UPDATE",
                (org,),
            ).fetchone()
            if current is not None:
                was, was_end, was_id, was_at = current
                if was_at is not None and occurred < was_at:
                    log.warning("subscription event %s happened before the last one applied: kept, not applied", event_type)
                    return None
                if was_id != data.get("id") and was in GOOD_STANDING and was_end > now and status not in GOOD_STANDING:
                    log.warning("subscription event %s ends another subscription than the workspace's own: kept, not applied", event_type)
                    return None
            taken = conn.execute(
                "SELECT org_id FROM billing.subscriptions WHERE provider_subscription_id = %s AND org_id <> %s", (data.get("id"), org)
            ).fetchone()
            if taken is not None:
                log.warning("subscription event %s names a subscription another workspace has: kept, not applied", event_type)
                return None
            starts, ends = period.get("starts_at"), period.get("ends_at")
            if not starts or not ends:
                # A canceled or paused subscription can have no current period: keep the old one and change the status only. With no
                # subscription here yet, the event that creates it has not arrived: Paddle is asked to send this one again later, so a
                # cancel is never lost to an earlier event that comes after it (CRM-32 review).
                if current is None:
                    raise Refused(503, "try_later", "This workspace has no subscription here yet; send this event again later.")
                return self._write_subscription(conn, event_type, org,
                    "UPDATE billing.subscriptions SET status = %s, provider = %s, provider_subscription_id = %s, payer_id = coalesce(%s, payer_id), "
                    "provider_event_at = %s, updated_at = now() WHERE org_id = %s",
                    (status, provider, data.get("id"), payer, occurred, org),
                )
            written = self._write_subscription(conn, event_type, org,
                "INSERT INTO billing.subscriptions (org_id, plan_key, status, period_start, period_end, provider, provider_subscription_id, payer_id, provider_event_at, people, test) "
                "VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s) ON CONFLICT (org_id) DO UPDATE SET plan_key = excluded.plan_key, status = excluded.status, "
                "period_start = excluded.period_start, period_end = excluded.period_end, provider = excluded.provider, "
                "provider_subscription_id = excluded.provider_subscription_id, payer_id = coalesce(excluded.payer_id, billing.subscriptions.payer_id), "
                "provider_event_at = excluded.provider_event_at, people = excluded.people, test = excluded.test, updated_at = now()",
                (org, plan[0], status, starts, ends, provider, data.get("id"), payer, occurred, people, test),
            )
            if written and payer and (current is None or current[2] != data.get("id")):
                # Its owner bought this one, so they get what the payment page said: limits staff gave with an earlier membership end.
                conn.execute("DELETE FROM billing.org_limit_overrides WHERE org_id = %s", (org,))
            return written
        if event_type == "transaction.completed":
            totals = (data.get("details") or {}).get("totals") or {}
            currency = str(data.get("currency_code") or "").upper()
            amount = totals.get("grand_total")
            if not data.get("id") or amount is None or len(currency) != 3:
                log.warning("transaction event without an id, amount or currency: kept, not applied")
                return None
            conn.execute(
                "INSERT INTO billing.payments (org_id, provider, provider_payment_id, amount_minor, currency, status, at, test) "
                "VALUES (%s, %s, %s, %s, %s, %s, coalesce(%s::timestamptz, now()), %s) ON CONFLICT DO NOTHING",
                (org, provider, data["id"], money.parse_provider_minor(amount), currency, data.get("payment_status") or "completed", data.get("billed_at"), test),
            )
            return None
        return None


def take_allowance(cur, kind: str, account_id: UUID, amount: int, request_id: UUID, detail: str, now: datetime, write: bool,
                   enforce: bool = True) -> Reservation:
    """Reserve's work inside the caller's transaction; with write false it only checks that the amount is left. With enforce false
    it records a use that already happened, even past the allowance or after the plan lapsed."""
    if kind in ("minutes", "skiptrace"):
        cur.execute(
            "SELECT s.status, s.period_start, s.period_end, s.plan_key FROM billing.subscriptions s WHERE s.org_id = %s FOR UPDATE OF s",
            (account_id,),
        )
        row = cur.fetchone()
        if row is None:
            return Reservation(limited=False)  # a workspace without a plan here has no limit (self-hosted)
        if enforce and (row["status"] not in GOOD_STANDING or row["period_end"] <= now):
            work = "calls" if kind == "minutes" else "skip tracing"
            raise Refused(402, "payment_required", f"This workspace's plan needs paying before {work} can start.")
        allowed = effective_limits(cur.connection, account_id, row["plan_key"])[0].get("monthly_minutes" if kind == "minutes" else "skiptrace_credits")
        if allowed is None:
            return Reservation(limited=False)  # unlimited on this plan, or staff made it so
        start, end = row["period_start"], row["period_end"]
    else:
        cur.execute("SELECT monthly_credits AS allowed FROM billing.credit_limits WHERE user_id = %s FOR UPDATE", (account_id,))
        row = cur.fetchone()
        if row is None:
            return Reservation(limited=False)  # people not given a credit limit have none
        (start, end), allowed = month_of(now), row["allowed"]
    cur.execute("SELECT amount FROM billing.ledger WHERE account_id = %s AND kind = %s AND request_id = %s", (account_id, kind, request_id))
    earlier = cur.fetchone()
    cur.execute(
        "SELECT coalesce(sum(amount), 0)::bigint AS used FROM billing.ledger WHERE account_id = %s AND kind = %s AND at >= %s AND at < %s",
        (account_id, kind, start, end),
    )
    used = cur.fetchone()["used"]
    if earlier is not None:
        if earlier["amount"] != amount:
            raise Refused(409, "conflict", "That request id was already used for a different amount.")
        return Reservation(limited=True, duplicate=True, used=used, allowed=allowed)
    if used + amount > allowed and enforce:
        left = max(0, allowed - used)
        raise Refused(402, "limit_reached", f"Not enough {NAMES.get(kind, kind)} left this period: {left:,} left, and this needs {amount:,}.")
    if not write:
        return Reservation(limited=True, used=used, allowed=allowed)
    cur.execute(
        "INSERT INTO billing.ledger (account_id, kind, amount, request_id, detail, at) VALUES (%s, %s, %s, %s, %s, %s)",
        (account_id, kind, amount, request_id, detail, now),
    )
    return Reservation(limited=True, used=used + amount, allowed=allowed)
