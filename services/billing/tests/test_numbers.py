"""Extra phone numbers (D441) against a real PostgreSQL and a provider that takes no money."""

import json
import os
import sys
import unittest
from datetime import UTC, datetime, timedelta
from pathlib import Path
from uuid import uuid4

from fastapi.testclient import TestClient

from callerwhale_billing import config, db
from callerwhale_billing.app import create_app
from callerwhale_billing.numbers import Event, Numbers, cost
from callerwhale_billing.store import Refused, Store

sys.path.insert(0, str(Path(__file__).resolve().parent))
from practice_gateway import Practice, sign  # noqa: E402

URL = os.environ.get("TEST_DATABASE_URL", "")
NOW = datetime(2026, 11, 4, 12, 0, tzinfo=UTC)
CRM, AUTH = "crm-token-0123456789abcdef0123456789abcdef", "auth-token-0123456789abcdef0123456789abcd"


class CostTest(unittest.TestCase):
    def test_a_number_costs_a_month_or_the_days_left_of_it(self):
        start, end = NOW - timedelta(days=20), NOW + timedelta(days=10)
        self.assertEqual(cost(300, 2, NOW, None, None), 600)
        self.assertEqual(cost(300, 2, NOW, start, end), 200)
        self.assertEqual(cost(300, 1, NOW, NOW, NOW + timedelta(days=30)), 300)
        self.assertEqual(cost(300, 1, NOW, start, NOW + timedelta(hours=3)), 50, "never less than a card can be charged")
        self.assertEqual(cost(300, 1, NOW, start, NOW), 300, "a month that is over is a new one")


@unittest.skipUnless(URL, "TEST_DATABASE_URL is not set")
class NumbersTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.pool = db.open_pool(URL)
        db.apply_setup(cls.pool)
        with cls.pool.connection() as conn:
            conn.execute("INSERT INTO billing.plans (key, name, seats, monthly_minutes, price_minor, currency) VALUES ('trial', 'Trial', 2, 100, 0, 'USD') ON CONFLICT DO NOTHING")

    @classmethod
    def tearDownClass(cls):
        cls.pool.close()

    def setUp(self):
        self.gateway, self.org = Practice(), uuid4()
        self.gateway.now = NOW
        self.numbers, self.store = Numbers(self.pool, self.gateway, frozenset({"all"})), Store(self.pool)
        self.store.start_trial(self.org, "trial", 60, NOW)

    def open(self, quantity=1, target=6, expected=None, order=None, now=NOW):
        order = order or uuid4()
        expected = expected or self.numbers.of(self.org, quantity, now)["now_minor"]
        return str(order), self.numbers.open_order(self.org, order, uuid4(), "o@example.com", quantity, target, expected, now + timedelta(minutes=30), now)

    def refused(self, code, call, *args, **kwargs):
        with self.assertRaises(Refused) as refused:
            call(*args, **kwargs)
        self.assertEqual(refused.exception.code, code)

    def income(self):
        with self.pool.connection() as conn:
            return [row[0] for row in conn.execute("SELECT amount_minor FROM billing.payments WHERE org_id = %s ORDER BY id", (self.org,)).fetchall()]

    def test_a_paid_number_is_the_agencys_place_once(self):
        order, shown = self.open(2)
        self.assertEqual((shown["state"], shown["amount_minor"], shown["url"][:8]), ("awaiting_payment", 600, "https://"))
        self.assertEqual(self.numbers.of(self.org, 1, NOW)["places"], 0, "an open page is not paid")
        _, again = self.open(2, order=order)
        self.assertEqual(again["url"], shown["url"], "a second click opens the same page")
        event = self.gateway.paid(order)
        self.assertTrue(self.numbers.record(event, NOW))
        self.assertFalse(self.numbers.record(event, NOW))
        self.numbers.record(self.gateway.paid(order, event="2"), NOW)  # paid twice: income is recorded, places are not doubled
        now = self.numbers.of(self.org, 1, NOW)
        self.assertEqual((now["places"], now["order"]["state"], now["order"]["url"]), (2, "paid", ""))
        self.assertIn(str(self.org), self.numbers.tend(NOW))
        self.assertEqual(self.numbers.outcome(self.org, order, 0, False, NOW)["state"], "done")
        self.assertNotIn(str(self.org), self.numbers.tend(NOW))
        self.assertEqual(self.gateway.refunds, {})
        seen = [p for p in self.store.admin_usage(NOW)["payments"] if p["org_id"] == str(self.org)]
        self.assertTrue(seen and not any(p["first"] for p in seen), "never the agency's first payment for its plan")

    def test_what_did_not_arrive_is_chosen_again_or_paid_back(self):
        order, _ = self.open(3)
        self.numbers.record(self.gateway.paid(order, amount=990), NOW)  # 900 and tax
        shown = self.numbers.outcome(self.org, order, 1, False, NOW)
        self.assertEqual((shown["state"], shown["unused"]), ("choosing", 1))
        later = NOW + timedelta(hours=23)
        self.assertEqual(self.numbers.outcome(self.org, order, 1, False, later)["state"], "choosing")
        self.gateway.down = True
        with self.assertRaises(Refused):
            self.numbers.outcome(self.org, order, 1, False, NOW + timedelta(hours=24))
        now = self.numbers.of(self.org, 1, later)
        self.assertEqual((now["order"]["state"], now["places"]), ("refunding", 2), "no number is bought on money going back")
        self.gateway.down = False
        for _ in range(2):
            self.assertEqual(self.numbers.outcome(self.org, order, 1, False, NOW + timedelta(hours=25))["state"], "refunded")
        self.assertEqual(list(self.gateway.refunds.values()), [(f"pay-{order}-1", 330, "USD")])
        self.assertEqual(self.gateway.places, {f"sub-{self.org}": (2, 600)})
        self.assertEqual(self.income(), [990, -330])
        self.assertEqual(self.numbers.of(self.org, 1, NOW)["status"], "active")

        # The other two at once, when the owner asks: nothing is left to pay each month.
        order, _ = self.open(1, now=NOW)
        self.numbers.record(self.gateway.paid(order), NOW)
        self.assertEqual(self.numbers.outcome(self.org, order, 9, True, NOW)["unused"], 1, "never more than was paid for")

    def test_a_first_number_paid_back_ends_the_monthly_payment(self):
        order, _ = self.open()
        self.numbers.record(self.gateway.paid(order), NOW)
        self.assertEqual(self.numbers.outcome(self.org, order, 1, True, NOW)["state"], "refunded")
        self.assertEqual((self.gateway.places, self.numbers.of(self.org, 1, NOW)["status"]), ({f"sub-{self.org}": (0, 0)}, "ended"))
        order, shown = self.open()
        self.assertEqual(shown["amount_minor"], 300)
        self.assertIsNone(self.gateway.pages[order].subscription_id)

    def test_money_that_comes_after_the_order_closed_goes_back(self):
        order, _ = self.open()
        self.gateway.paying = True
        self.refused("being_paid", self.numbers.close, self.org, order)
        self.gateway.paying = False
        self.assertEqual(self.numbers.close(self.org, order)["state"], "closed")
        self.numbers.record(self.gateway.paid(order), NOW)
        self.assertEqual(self.numbers.of(self.org, 1, NOW)["places"], 0)
        self.assertEqual(self.numbers.outcome(self.org, order, 0, False, NOW)["state"], "refunded")
        self.assertEqual((sum(self.income()), self.gateway.places), (0, {f"sub-{self.org}": (0, 0)}))

        order, _ = self.open()
        self.numbers.tend(NOW + timedelta(minutes=31))
        self.assertIn(order, self.gateway.closed, "a page is closed when the hold on its numbers ends")

    def test_an_order_is_refused_when_it_should_be(self):
        self.refused("price_changed", self.open, 1, expected=1)
        broke = uuid4()
        self.refused("plan_needed", self.numbers.open_order, broke, uuid4(), uuid4(), "o@example.com", 1, 6, 300, NOW, NOW)
        self.refused("plan_needed", self.open, 1, now=NOW + timedelta(days=61))
        order, _ = self.open()
        self.refused("not_found", self.numbers.open_order, broke, order, uuid4(), "o@example.com", 1, 6, 300, NOW, NOW)
        self.refused("not_found", self.numbers.outcome, broke, order, 1, True, NOW)
        self.assertEqual(self.numbers.close(broke, order)["state"], "none")
        self.numbers.record(self.gateway.paid(order, amount=299), NOW)
        self.assertEqual(self.numbers.of(self.org, 1, NOW)["places"], 0, "less than it costs buys nothing")
        self.numbers.record(self.gateway.paid(order, event="2"), NOW)
        self.refused("conflict", self.open)
        self.refused("payments_off", Numbers(self.pool, None).open_order, self.org, uuid4(), uuid4(), "o@example.com", 1, 6, 300, NOW, NOW)

    def test_the_provider_not_answering_loses_nothing(self):
        order = uuid4()
        self.gateway.down = True
        self.refused("payment_provider_unavailable", self.open, 1, order=order)
        self.gateway.down = False
        self.assertEqual(self.open(1, order=order)[1]["state"], "awaiting_payment")

    def test_months_after_the_first(self):
        order, _ = self.open()
        self.numbers.record(self.gateway.paid(order), NOW)
        self.numbers.outcome(self.org, order, 0, False, NOW)
        half = NOW + timedelta(days=15)
        self.gateway.saved_card, self.gateway.now = True, NOW
        more, shown = self.open(2, now=half)
        self.assertEqual((shown["state"], shown["amount_minor"]), ("paid", 300), "half a month of two")
        self.assertEqual((self.gateway.pages[more].places, self.gateway.pages[more].monthly_minor), (3, 900))
        self.numbers.outcome(self.org, more, 0, False, half)
        sub, end = f"sub-{self.org}", NOW + timedelta(days=30)

        def say(kind, name, start=None, until=None):
            self.numbers.record(Event(id=f"{name}-{self.org}", kind=kind, subscription_id=sub, payment_id=f"{name}-{self.org}", amount_minor=900, currency="USD",
                                      period_start=start, period_end=until), end)
            now = self.numbers.of(self.org, 1, end)
            return now["status"], now["places"]

        self.assertEqual(say("late", "a", end, end + timedelta(days=30)), ("past_due", 0))
        self.refused("payment_due", self.open, 1, now=NOW + timedelta(days=13))
        self.assertEqual(say("renewed", "b", end, end + timedelta(days=30)), ("active", 3))
        self.assertEqual(say("late", "c", end, end + timedelta(days=30)), ("active", 3), "an old message changes nothing")
        self.numbers.record(Event(id=f"d-{self.org}", kind="disputed", payment_id=f"b-{self.org}"), end)
        self.assertTrue(self.numbers.of(self.org, 1, end)["disputed"])
        self.assertIn(str(self.org), self.numbers.tend(NOW))
        self.numbers.dispute_seen(self.org)
        self.assertFalse(self.numbers.of(self.org, 1, end)["disputed"])
        self.assertEqual(say("ended", "e"), ("ended", 0))
        self.assertEqual(say("renewed", "f", end, end + timedelta(days=60)), ("ended", 0))

    def test_fewer_from_the_next_month_on(self):
        self.refused("not_paying", self.numbers.set_next, self.org, 0)
        self.refused("not_paying", self.numbers.page, self.org)
        order, _ = self.open(3)
        self.numbers.record(self.gateway.paid(order), NOW)
        self.numbers.outcome(self.org, order, 0, False, NOW)
        sub, end = f"sub-{self.org}", NOW + timedelta(days=30)
        self.assertEqual(self.numbers.page(self.org)["url"], f"https://pay.example.com/card/{sub}")
        self.numbers.set_next(self.org, 9)
        self.assertEqual(self.gateway.places, {}, "never more without paying")
        self.numbers.set_next(self.org, 1)
        now = self.numbers.of(self.org, 1, NOW)
        self.assertEqual((self.gateway.places[sub], now["places"], now["next_places"]), ((1, 300), 3, 1))
        self.assertEqual(self.income(), [900], "nothing is given back for the month that runs")
        # One more is bought meanwhile: it adds to what is paid from then on.
        more, _ = self.open(1)
        self.assertEqual(self.gateway.pages[more].places, 2)
        self.numbers.record(self.gateway.paid(more), NOW)
        self.numbers.outcome(self.org, more, 1, True, NOW)
        now = self.numbers.of(self.org, 1, NOW)
        self.assertEqual((now["places"], now["next_places"], self.gateway.places[sub]), (3, 1, (1, 300)), "and paying it back takes only that one away")
        self.numbers.record(Event(id=f"r-{self.org}", kind="renewed", subscription_id=sub, payment_id=f"r-{self.org}", amount_minor=300, currency="USD",
                                  period_start=end, period_end=end + timedelta(days=30)), end)
        now = self.numbers.of(self.org, 1, end)
        self.assertEqual((now["places"], now["next_places"]), (1, None))
        self.numbers.set_next(self.org, 0)
        self.numbers.set_next(self.org, 1)  # kept after all
        self.assertEqual((self.gateway.places[sub], self.numbers.of(self.org, 1, end)["next_places"]), ((1, 300), None))
        self.numbers.set_next(self.org, 0)
        self.numbers.tend(end + timedelta(days=29))
        self.assertEqual(self.numbers.of(self.org, 1, end)["places"], 1, "paid to the end of the month")
        self.numbers.tend(end + timedelta(days=30))
        self.assertEqual(self.numbers.of(self.org, 1, end)["status"], "ended")

    def test_only_the_agencies_it_is_open_to_can_buy(self):
        few = Numbers(self.pool, self.gateway, frozenset({str(uuid4())}))
        self.assertFalse(few.of(self.org, 1, NOW)["open"])
        self.refused("payments_off", few.open_order, self.org, uuid4(), uuid4(), "o@example.com", 1, 6, 300, NOW + timedelta(minutes=30), NOW)
        self.assertEqual(config.load({"DATABASE_URL": "x"}).numbers_open_to, frozenset())
        self.assertEqual(config.load({"DATABASE_URL": "x", "NUMBERS_OPEN_TO": f" {str(self.org).upper()}, all"}).numbers_open_to, {str(self.org), "all"})
        with self.assertRaises(config.SettingsError):
            config.load({"DATABASE_URL": "x", "NUMBERS_OPEN_TO": "everyone"})

    def client(self, gateway):
        settings = config.Settings(database_url=URL, tokens={CRM: "crm-core", AUTH: "auth"}, numbers_open_to=frozenset({str(self.org)}))
        return TestClient(create_app(settings, self.store, now=lambda: NOW, notify=lambda *_: None, number_gateway=gateway))

    def test_only_crm_core_asks_and_only_the_provider_says_paid(self):
        web, at = self.client(self.gateway), f"/v1/orgs/{self.org}"
        crm = {"Authorization": f"Bearer {CRM}"}
        for method, path in [("GET", f"{at}/numbers"), ("POST", f"{at}/number-orders"), ("PUT", f"{at}/number-orders/{uuid4()}/outcome"), ("POST", "/v1/number-orders/tend")]:
            self.assertEqual(web.request(method, path).status_code, 401)
            self.assertEqual(web.request(method, path, headers={"Authorization": f"Bearer {AUTH}"}, json={}).status_code in (400, 403), True)
        order = str(uuid4())
        made = web.post(f"{at}/number-orders", headers=crm, json={"order_id": order, "payer_id": str(uuid4()), "email": "o@example.com", "quantity": 1, "target": 6,
                                                                  "amount_minor": 300, "expires_at": (NOW + timedelta(minutes=30)).isoformat()})
        self.assertEqual(made.json()["state"], "awaiting_payment", made.text)
        body = json.dumps({"order_id": order}).encode()
        hook = "/api/v1/billing/webhook/numbers"
        self.assertEqual(web.post(hook, content=body, headers={"practice-signature": "wrong"}).status_code, 401)
        self.assertEqual(web.get(f"{at}/numbers", headers=crm).json()["places"], 0)
        self.assertEqual(web.post(hook, content=body, headers={"practice-signature": sign(body)}).json(), {"ok": True, "applied": True})
        self.assertEqual(web.get(f"{at}/numbers", headers=crm).json()["places"], 1)

    def test_without_a_provider_nothing_can_be_bought(self):
        web, crm = self.client(None), {"Authorization": f"Bearer {CRM}"}
        self.assertFalse(web.get(f"/v1/orgs/{self.org}/numbers", headers=crm).json()["open"])
        self.assertEqual(web.post("/api/v1/billing/webhook/numbers", content=b"{}").status_code, 503)


if __name__ == "__main__":
    unittest.main()
