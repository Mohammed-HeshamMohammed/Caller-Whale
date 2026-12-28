"""Stripe, through its real library against a stand-in for Stripe's address, and the real SQL (skipped without TEST_DATABASE_URL)."""

import hashlib
import hmac
import json
import os
import time
import unittest
from datetime import UTC, datetime, timedelta
from pathlib import Path
from urllib.parse import parse_qsl
from uuid import UUID, uuid4

import stripe
from fastapi.testclient import TestClient

from callerwhale_billing import config, db, stripe_provider
from callerwhale_billing.app import create_app
from callerwhale_billing.store import Refused, Store

URL = os.environ.get("TEST_DATABASE_URL", "")
AUTH = "auth-token-0123456789abcdef0123456789abcd"
CRM = "crm-token-0123456789abcdef0123456789abcde"
HOOK = "whsec_test_secret"
START = datetime(2026, 12, 1, tzinfo=UTC)
SETTINGS = config.Settings(database_url="postgres://x", tokens={AUTH: "auth", CRM: "crm-core"}, stripe_webhook_secret=HOOK)


class FakeStripe(stripe.HTTPClient):
    """Answers like Stripe and keeps what was asked."""

    name = "fake"

    def __init__(self):
        super().__init__()
        self.asked, self.subscriptions, self.open_pages, self.down, self.made = [], {}, [], False, 0
        self.portals = []  # the portal settings made here

    def request(self, method, url, headers, post_data=None, *, _usage=None):
        if self.down:
            raise stripe.APIConnectionError("no answer")
        address, _, query = url.partition("?")
        path = address.split("api.stripe.com")[1]
        sent = dict(parse_qsl(post_data or query))
        self.asked.append((method, path, sent, dict(headers)))
        self.made += 1
        if path.startswith("/v1/subscriptions/"):
            found = self.subscriptions.get(path.rsplit("/", 1)[1])
            return (json.dumps(found), 200, {}) if found else (json.dumps({"error": {"type": "invalid_request_error", "code": "resource_missing"}}), 404, {})
        if method == "get" and path.startswith("/v1/prices/"):
            return json.dumps({"id": path.rsplit("/", 1)[1], "object": "price", "product": "prod_kept"}), 200, {}
        if method == "get" and path == "/v1/subscriptions":
            mine = [s for s in self.subscriptions.values() if s["customer"] == sent["customer"]]
            return json.dumps({"object": "list", "data": mine, "has_more": False}), 200, {}
        if method == "get" and path == "/v1/checkout/sessions":
            return json.dumps({"object": "list", "data": self.open_pages, "has_more": False}), 200, {}
        if path == "/v1/billing_portal/configurations":
            if method == "get":
                return json.dumps({"object": "list", "data": self.portals, "has_more": False}), 200, {}
            self.portals.append({"id": f"bpc_{self.made}", "object": "billing_portal.configuration", "metadata": {"upgrade_to": sent["metadata[upgrade_to]"]}})
            return json.dumps(self.portals[-1]), 200, {}
        name = {"/v1/customers": "cus", "/v1/products": "prod", "/v1/prices": "price", "/v1/subscriptions": "sub"}.get(path, "obj")
        return json.dumps({"id": f"{name}_{uuid4().hex[:12]}", "object": name, "status": "active", "url": "https://checkout.stripe.com/c/pay"}), 200, {}

    def close(self):
        pass

    def calls(self, method, path):
        return [sent for m, p, sent, _ in self.asked if (m, p) == (method, path)]


def subscription(sub_id, customer, price, status="active", start=START, payer=None, quantity=1):
    return {"id": sub_id, "object": "subscription", "customer": customer, "status": status, "metadata": {"payer_id": str(payer)} if payer else {},
            "items": {"object": "list", "data": [{"id": f"si_{sub_id}", "object": "subscription_item", "price": {"id": price, "object": "price"}, "quantity": quantity,
                      "current_period_start": int(start.timestamp()), "current_period_end": int((start + timedelta(days=31)).timestamp())}]}}


def event(kind, thing, **data):
    return {"id": f"evt_{uuid4().hex}", "object": "event", "type": kind, "created": int(START.timestamp()), "data": {"object": thing, **data}}


def signed(body, secret=HOOK, at=None):
    at = int(time.time()) if at is None else at
    return f"t={at},v1=" + hmac.new(secret.encode(), f"{at}.".encode() + body, hashlib.sha256).hexdigest()


class SignatureAndSettingsTest(unittest.TestCase):
    def test_only_what_stripe_signed_recently_is_accepted(self):
        body = b'{"id": "evt_1"}'
        self.assertTrue(stripe_provider.verified(signed(body), body, HOOK))
        self.assertFalse(stripe_provider.verified(signed(body), body + b" ", HOOK))
        self.assertFalse(stripe_provider.verified(signed(body, "whsec_other"), body, HOOK))
        self.assertFalse(stripe_provider.verified(signed(body, at=int(time.time()) - 301), body, HOOK))
        for header, secret in ((None, HOOK), ("", HOOK), ("nonsense", HOOK), (signed(body), "")):
            self.assertFalse(stripe_provider.verified(header, body, secret))
        self.assertFalse(stripe_provider.verified(signed(b"\xff"), b"\xff", HOOK), "a body that is not text is refused, not an error")

    def test_stripe_is_off_until_all_three_settings_are_there(self):
        base = {"DATABASE_URL": "postgres://x"}
        whole = base | {"STRIPE_SECRET_KEY": "rk_test_1", "STRIPE_WEBHOOK_SECRET": "whsec_1", "STRIPE_RETURN_URL": "https://callerwhale.com/account"}
        self.assertEqual(config.load(base).stripe_secret_key, "")
        loaded = config.load(whole)
        self.assertFalse(loaded.stripe_automatic_tax)
        self.assertTrue(loaded.stripe_test)
        self.assertFalse(config.load(whole | {"STRIPE_SECRET_KEY": "rk_live_1"}).stripe_test)
        self.assertNotIn("rk_test_1", repr(loaded), "a key is never printed with the settings")
        for wrong in ({"STRIPE_WEBHOOK_SECRET": ""}, {"STRIPE_SECRET_KEY": "pk_test_1"}, {"STRIPE_WEBHOOK_SECRET": "rk_test_1"}, {"STRIPE_RETURN_URL": "http://callerwhale.com"}):
            with self.assertRaises(config.SettingsError):
                config.load(whole | wrong)

    def test_with_stripe_off_nothing_is_sold(self):
        client = TestClient(create_app(SETTINGS, None))
        res = client.post(f"/v1/orgs/{uuid4()}/billing-portal", headers={"Authorization": f"Bearer {AUTH}"})
        self.assertEqual((res.status_code, res.json()["code"]), (503, "payments_off"))


@unittest.skipUnless(URL, "TEST_DATABASE_URL is not set")
class StripeStoreTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.pool = db.open_pool(URL)
        db.apply_setup(cls.pool)
        cls.store = Store(cls.pool)

    @classmethod
    def tearDownClass(cls):
        cls.pool.close()

    def setUp(self):
        self.clock = START + timedelta(days=2)
        self.told = []
        self.web = FakeStripe()
        self.pay = stripe_provider.Stripe("rk_test_x", "https://callerwhale.com/account", http_client=self.web)
        app = create_app(SETTINGS, self.store, now=lambda: self.clock, notify=lambda s, org, standing: self.told.append((org, standing["payment_required"])), pay=self.pay)
        self.client = TestClient(app)
        self.org, self.payer = uuid4(), uuid4()
        self.pay.make_prices(self.store)
        self.price = self.store.stripe_price("solo")

    def ask(self, path, body=None, token=AUTH):
        return self.client.post(path, json=body, headers={"Authorization": f"Bearer {token}"})

    def buy(self, plan="solo", **more):
        return self.ask(f"/v1/orgs/{self.org}/checkout", {"plan": plan, "payer_id": str(self.payer), "email": "owner@example.com"} | more)

    def hook(self, sent):
        body = json.dumps(sent).encode()
        return self.client.post("/api/v1/billing/webhook/stripe", content=body, headers={"Stripe-Signature": signed(body)})

    def paid(self, sub_id="sub_a", **more):
        """The workspace bought the plan and Stripe said so."""
        customer = self.store.customer("stripe", self.org) or self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        sub_id = f"{sub_id}_{self.org.hex}"
        self.web.subscriptions[sub_id] = subscription(sub_id, customer, more.pop("price", self.price), payer=self.payer, **more)
        return customer, sub_id, self.hook(event("customer.subscription.updated", {"id": sub_id, "customer": customer}))

    def payments(self):
        with self.pool.connection() as conn:
            return conn.execute("SELECT status, amount_minor, currency FROM billing.payments WHERE org_id = %s ORDER BY id", (self.org,)).fetchall()

    def test_checkout_opens_stripes_page_for_the_plans_price_and_changes_nothing_here(self):
        res = self.buy()
        self.assertEqual((res.status_code, res.json()["url"]), (200, "https://checkout.stripe.com/c/pay"))
        sent = self.web.calls("post", "/v1/checkout/sessions")[0]
        self.assertEqual((sent["mode"], sent["line_items[0][price]"], sent["line_items[0][quantity]"]), ("subscription", self.price, "1"))
        self.assertEqual(sent["subscription_data[metadata][payer_id]"], str(self.payer))
        self.assertEqual(sent["customer"], self.store.customer("stripe", self.org))
        self.assertEqual((sent["billing_address_collection"], sent["customer_update[address]"]), ("required", "auto"), "where they are is known from the first sale")
        self.assertFalse([key for key in sent if key.startswith("payment_method_types") or key.startswith("automatic_tax")])
        self.assertIsNone(self.store.standing(self.org, self.clock)["plan"], "only a signed webhook gives the plan")
        self.buy()
        self.assertEqual(len(self.web.calls("post", "/v1/customers")), 1, "one customer for a workspace")

    def test_what_stripe_refuses_is_a_503_so_the_browser_gets_the_words(self):
        with self.assertRaises(Refused) as refused:
            self.pay.subscription("sub_not_there")
        self.assertEqual((refused.exception.status, refused.exception.code), (503, "payment_provider_refused"))

    def test_checkout_closes_a_page_left_open_so_nobody_pays_twice(self):
        self.web.open_pages = [{"id": "cs_old", "object": "checkout.session"}]
        self.assertEqual(self.buy().status_code, 200)
        self.assertEqual(len(self.web.calls("post", "/v1/checkout/sessions/cs_old/expire")), 1)

    def test_a_workspace_that_pays_already_cannot_buy_again(self):
        self.paid()
        self.assertEqual(self.buy().status_code, 409)
        self.org = uuid4()  # paid at Stripe, and its webhook is still on the way
        customer = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        for status, answer in (("past_due", 409), ("unpaid", 409), ("canceled", 200), ("incomplete_expired", 200)):
            self.web.subscriptions = {"sub_x": subscription("sub_x", customer, self.price, status)}
            self.assertEqual(self.buy().status_code, answer, status)

    def test_plans_without_a_price_are_not_for_sale_and_only_the_auth_service_may_ask(self):
        self.assertEqual(self.buy("custom").json()["code"], "not_for_sale")
        self.assertEqual(self.buy("nothing").json()["code"], "not_for_sale")
        body = {"plan": "solo", "payer_id": str(self.payer), "email": "owner@example.com"}
        self.assertEqual(self.ask(f"/v1/orgs/{self.org}/checkout", body, CRM).status_code, 403)
        self.assertEqual(self.ask(f"/v1/orgs/{self.org}/checkout", body | {"email": "nobody"}).status_code, 400)

    def test_team_is_sold_for_each_person_and_for_three_or_more(self):
        sold = {plan["key"]: plan for plan in self.client.get("/api/v1/plans").json()["plans"]}
        self.assertEqual((sold["team"]["per_person"], sold["team"]["seats"], sold["solo"]["per_person"]), (True, 3, False))
        with self.pool.connection() as conn:
            self.assertEqual(conn.execute("SELECT amount_minor FROM billing.stripe_prices WHERE plan_key = 'team' AND on_sale").fetchone(), (13900,), "one person's price")
        for people in (1, 2):
            res = self.buy("team", people=people)
            self.assertEqual((res.status_code, res.json()["code"], res.json()["error"]), (400, "too_few_people", "Team is for 3 people or more."))
        self.assertEqual(self.web.calls("post", "/v1/customers"), [], "refused before Stripe hears of it")
        self.assertEqual(self.buy("team", people=0).status_code, 400)
        for asked, quantity in (({}, "3"), ({"people": 5}, "5")):
            self.assertEqual(self.buy("team", **asked).status_code, 200)
            self.assertEqual(self.web.calls("post", "/v1/checkout/sessions")[-1]["line_items[0][quantity]"], quantity)
        self.buy("solo", people=9)
        self.assertEqual(self.web.calls("post", "/v1/checkout/sessions")[-1]["line_items[0][quantity]"], "1", "Solo is one price")

    def test_a_team_gets_the_seats_and_limits_of_the_people_it_pays_for(self):
        # Limits staff gave with an earlier membership end when the owner buys a plan.
        self.store.assign_membership(self.org, "team", "trial", 14, 1, None, START - timedelta(days=30), {"seats": 4, "active_leads": 10})
        price = self.store.stripe_price("team")
        self.paid(price=price, quantity=5)
        self.assertEqual(self.told[-1], (str(self.org), False))
        standing = self.store.standing(self.org, self.clock)
        self.assertEqual((standing["plan"], standing["seats"], standing["minutes_allowed"], standing["provider"]), ("team", 5, 15000, "stripe"))
        self.assertEqual((standing["limits"]["active_leads"], standing["limits"]["clients"]), (5_000_000, None))
        rows = [row for row in self.store.summary(self.clock)["subscriptions"] if row["plan_key"] == "team"]
        self.assertIn(5 * 13900, [row["price_minor"] for row in rows], "what five people pay counts as revenue")
        self.paid(price=price, quantity=6)  # one more person, added at Stripe
        self.assertEqual(self.store.standing(self.org, self.clock)["seats"], 6)

    def sell_pro(self):
        """Pro is not sold yet; these check that moving up to it works once it is."""
        if self.store.stripe_price("pro") is None:
            self.store.sell_stripe_price("price_pro_test", "pro", 90000, "USD")

    def test_the_pricing_pages_plans_are_sold_at_its_prices_and_pro_is_not_sold(self):
        plans = {plan["key"]: plan for plan in self.client.get("/api/v1/plans").json()["plans"]}
        self.assertEqual([(plans[key]["price"], plans[key]["on_sale"]) for key in ("solo", "duo", "team")], [("199.00", True), ("299.00", True), ("417.00", True)])
        with self.pool.connection() as conn:
            conn.execute("UPDATE billing.stripe_prices SET on_sale = false WHERE plan_key = 'pro'")
        self.assertEqual(self.pay.make_prices(self.store), [])
        self.assertEqual(self.buy("pro").json()["code"], "not_for_sale")

    def test_a_plan_is_on_sale_only_at_what_stripe_charges_for_it(self):
        def solo(client):
            return next(plan["on_sale"] for plan in client.get("/api/v1/plans").json()["plans"] if plan["key"] == "solo")

        self.assertTrue(solo(self.client))
        self.assertFalse(solo(TestClient(create_app(SETTINGS, self.store))), "Stripe is off")
        with self.pool.connection() as conn:
            conn.execute("UPDATE billing.plans SET price_minor = price_minor + 100 WHERE key = 'solo'")
        try:
            self.assertFalse(solo(self.client), "the new amount has no price at Stripe yet")
            self.assertEqual(self.buy().json()["code"], "not_for_sale")
        finally:
            with self.pool.connection() as conn:
                conn.execute("UPDATE billing.plans SET price_minor = price_minor - 100 WHERE key = 'solo'")

    def test_a_paid_subscription_gives_the_plan_and_tells_authorization(self):
        _, _, res = self.paid()
        self.assertEqual((res.status_code, self.told), (200, [(str(self.org), False)]))
        standing = self.store.standing(self.org, self.clock)
        self.assertEqual((standing["plan"], standing["status"], standing["provider_paid"], standing["payer_id"]), ("solo", "active", True, str(self.payer)))
        self.assertEqual(datetime.fromisoformat(standing["period_end"]), START + timedelta(days=31))

    def test_an_event_that_comes_late_applies_what_is_true_now(self):
        # Without a web request, whose log line would land in this test's result: CI looks for it by name.
        def arrives(sent):
            return self.store.record_webhook("stripe", stripe_provider.translate(sent, self.pay.subscription, lambda: self.clock), self.clock, sent)[0]

        customer, sub_id = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}"), f"sub_{self.org.hex}"
        self.web.subscriptions[sub_id] = subscription(sub_id, customer, self.price)
        arrives(event("customer.subscription.created", {"id": sub_id, "customer": customer}))
        self.assertEqual(self.store.standing(self.org, self.clock)["status"], "active")
        self.web.subscriptions[sub_id]["status"] = "canceled"
        self.clock += timedelta(minutes=1)
        arrives(event("customer.subscription.deleted", {"id": sub_id, "customer": customer}))
        self.clock += timedelta(minutes=1)
        late = event("customer.subscription.updated", {"id": sub_id, "customer": customer, "status": "active"})
        self.assertTrue(arrives(late))
        self.assertEqual(self.store.standing(self.org, self.clock)["status"], "canceled", "the old 'active' in the event is not believed")
        self.assertFalse(arrives(late), "the same event again is not applied")

    def test_an_unpaid_subscription_needs_paying_and_an_unfinished_one_opens_nothing(self):
        self.paid(status="incomplete")
        self.assertIsNone(self.store.standing(self.org, self.clock)["plan"])
        self.paid(status="unpaid")
        self.assertTrue(self.store.standing(self.org, self.clock)["payment_required"])

    def test_when_stripe_does_not_answer_the_event_is_not_lost(self):
        customer = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        self.web.subscriptions["sub_d"] = subscription("sub_d", customer, self.price)
        sent = event("customer.subscription.created", {"id": "sub_d", "customer": customer})
        self.web.down = True
        self.assertEqual(self.hook(sent).status_code, 503)
        self.web.down = False
        self.assertEqual(self.hook(sent).json(), {"ok": True, "duplicate": False}, "Stripe sends it again, and it is applied")
        self.assertEqual(self.store.standing(self.org, self.clock)["plan"], "solo")

    def test_payments_failures_and_refunds_are_recorded_once(self):
        customer = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        invoice = {"id": f"in_{uuid4().hex}", "customer": customer, "currency": "usd", "amount_due": 17900, "amount_paid": 0, "attempt_count": 1}
        self.hook(event("invoice.payment_failed", invoice))
        paid = invoice | {"amount_paid": 17900, "status_transitions": {"paid_at": int(START.timestamp())}}
        self.hook(event("invoice.paid", paid))
        self.hook(event("invoice.paid", paid))  # another event about the same invoice
        self.hook(event("invoice.paid", invoice | {"id": "in_trial"}))  # paid with nothing: no payment
        charge = {"id": f"ch_{uuid4().hex}", "customer": customer, "currency": "usd", "amount_refunded": 5000}
        self.hook(event("charge.refunded", charge, previous_attributes={"amount_refunded": 0}))
        self.hook(event("charge.refunded", charge | {"amount_refunded": 17900}, previous_attributes={"amount_refunded": 5000}))
        self.assertEqual(self.payments(), [("failed", 17900, "USD"), ("completed", 17900, "USD"), ("completed", -5000, "USD"), ("completed", -12900, "USD")])

    def test_a_payment_in_test_mode_opens_the_plan_and_is_not_income(self):
        def money():
            seen = self.store.summary(self.clock)
            return sum(row["amount_minor"] for row in seen["revenue_by_month"]), sum(row["price_minor"] * row["workspaces"] for row in seen["subscriptions"] if row["status"] == "active")

        before = money()
        customer = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        sub_id = f"sub_{uuid4().hex}"
        self.web.subscriptions[sub_id] = subscription(sub_id, customer, self.price, payer=self.payer)
        self.hook(event("customer.subscription.updated", {"id": sub_id, "customer": customer}) | {"livemode": False})
        paid = {"id": f"in_{uuid4().hex}", "customer": customer, "currency": "usd", "amount_paid": 19900, "status_transitions": {"paid_at": int(START.timestamp())}}
        self.hook(event("invoice.paid", paid) | {"livemode": False})
        self.assertEqual(self.store.standing(self.org, self.clock)["plan"], "solo", "the plan opens, so the whole way can be tried")
        self.assertEqual(self.payments(), [("completed", 19900, "USD")], "and the payment is kept")
        self.assertEqual(money(), before, "but no money came in")
        mine = [(p["status"], p["first"]) for p in self.store.admin_usage(self.clock)["payments"] if p["org_id"] == str(self.org)]
        self.assertEqual(mine, [("test", False)])

        self.hook(event("customer.subscription.updated", {"id": sub_id, "customer": customer}) | {"livemode": True})
        self.hook(event("invoice.paid", paid | {"id": f"in_{uuid4().hex}"}) | {"livemode": True})
        self.assertEqual(money(), (before[0] + 19900, before[1] + 19900), "real money counts")
        mine = [(p["status"], p["first"]) for p in self.store.admin_usage(self.clock)["payments"] if p["org_id"] == str(self.org)]
        self.assertEqual(mine, [("completed", True), ("test", False)])

    def test_the_live_key_starts_clean_after_the_test_one(self):
        trying = Store(self.pool, stripe_test=True)
        self.pay.make_prices(trying)
        test_price, test_customer = trying.stripe_price("solo"), trying.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        self.assertNotEqual(test_price, self.price, "each mode sells its own price")
        self.assertEqual(self.store.stripe_price("solo"), self.price, "and making the test ones takes no live one off sale")
        sub_id = f"sub_{uuid4().hex}"
        self.web.subscriptions[sub_id] = subscription(sub_id, test_customer, test_price, payer=self.payer)
        self.hook(event("customer.subscription.updated", {"id": sub_id, "customer": test_customer}) | {"livemode": False})
        with self.assertRaises(Refused):
            trying.refuse_if_provider_paid(self.org, self.clock)
        self.assertEqual((trying.standing(self.org, self.clock)["provider"], trying.standing(self.org, self.clock)["provider_paid"]), ("stripe", True))

        now = self.store.standing(self.org, self.clock)
        self.assertEqual((now["plan"], now["provider"], now["provider_paid"]), ("solo", None, False), "the plan stays, but nobody pays for it")
        self.assertIsNone(self.store.customer("stripe", self.org), "the test customer does not exist in live mode")
        self.assertEqual(self.buy().status_code, 200)
        self.assertEqual(self.web.calls("post", "/v1/checkout/sessions")[-1]["line_items[0][price]"], self.price)
        self.assertNotEqual(self.store.customer("stripe", self.org), test_customer)
        self.assertEqual(trying.customer("stripe", self.org), test_customer, "and the test one is still known")

    def test_the_test_payments_already_here_are_found_by_their_events(self):
        customer = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        invoice = {"id": f"in_{uuid4().hex}", "customer": customer, "currency": "usd", "amount_due": 19900, "amount_paid": 0, "attempt_count": 1}
        self.hook(event("invoice.payment_failed", invoice) | {"livemode": False})
        self.hook(event("invoice.paid", invoice | {"amount_paid": 19900}) | {"livemode": False})
        self.hook(event("invoice.paid", invoice | {"id": f"in_{uuid4().hex}", "amount_paid": 5000}) | {"livemode": True})
        script = (Path(__file__).parent.parent / "database_setup" / "0013_test_payments.sql").read_text(encoding="utf-8")
        updates = script[script.index("UPDATE billing.payments"):]
        with self.pool.connection() as conn:
            conn.execute("UPDATE billing.payments SET test = false WHERE org_id = %s", (self.org,))  # as they were before the column
            conn.execute(updates)
            conn.commit()
            rows = conn.execute("SELECT amount_minor, status, test FROM billing.payments WHERE org_id = %s ORDER BY id", (self.org,)).fetchall()
        self.assertEqual(rows, [(19900, "failed", True), (19900, "completed", True), (5000, "completed", False)])

    def test_a_dispute_is_kept_and_said_loudly(self):
        with self.assertLogs("billing", "ERROR") as said:
            self.assertEqual(self.hook(event("charge.dispute.created", {"id": "dp_1", "charge": "ch_9"})).status_code, 200)
        self.assertIn("ch_9", said.output[0])

    def test_an_unsigned_event_and_a_strangers_customer_change_nothing(self):
        body = json.dumps(event("customer.subscription.created", {"id": "sub_z"})).encode()
        self.assertEqual(self.client.post("/api/v1/billing/webhook/stripe", content=body, headers={"Stripe-Signature": signed(body, "whsec_no")}).status_code, 401)
        self.web.subscriptions["sub_s"] = subscription("sub_s", "cus_stranger", self.price)
        self.assertEqual(self.hook(event("customer.subscription.created", {"id": "sub_s"})).status_code, 200)
        self.assertEqual(self.told, [])

    def test_a_new_price_is_sold_and_agencies_on_the_old_one_keep_their_plan(self):
        with self.pool.connection() as conn:
            conn.execute("INSERT INTO billing.plans (key, name, seats, monthly_minutes, price_minor, currency) VALUES ('stripe_test', 'Test', 1, 10, 1000, 'USD') "
                         "ON CONFLICT (key) DO UPDATE SET price_minor = 1000")
        self.pay.make_prices(self.store)
        old = self.store.stripe_price("stripe_test")
        self.assertEqual(self.pay.make_prices(self.store), [], "run again, it makes nothing")
        with self.pool.connection() as conn:
            conn.execute("UPDATE billing.plans SET price_minor = 2000 WHERE key = 'stripe_test'")
        made = self.pay.make_prices(self.store)
        self.assertEqual(len(made), 1)
        self.assertNotEqual(self.store.stripe_price("stripe_test"), old)
        sent = self.web.calls("post", "/v1/prices")[-1]
        self.assertEqual((sent["unit_amount"], sent["product"]), ("2000", "prod_kept"), "the plan stays one product")
        self.paid(price=old)
        self.assertEqual(self.store.standing(self.org, self.clock)["plan"], "stripe_test")

    def test_an_invoiced_plan_is_emailed_and_the_portal_needs_a_customer(self):
        self.assertEqual(self.ask(f"/v1/orgs/{self.org}/billing-portal").status_code, 404)
        body = {"plan": "team", "email": "accounts@example.com", "days_until_due": 30, "request_id": str(uuid4())}
        self.assertEqual(self.ask(f"/v1/admin/orgs/{self.org}/invoiced-plan", body, CRM).status_code, 403)
        self.assertEqual(self.ask(f"/v1/admin/orgs/{self.org}/invoiced-plan", body).json()["status"], "active")
        sent = self.web.calls("post", "/v1/subscriptions")[0]
        self.assertEqual((sent["collection_method"], sent["days_until_due"], sent["items[0][quantity]"]), ("send_invoice", "30", "3"))
        self.assertEqual(self.ask(f"/v1/orgs/{self.org}/billing-portal").status_code, 200)

    def test_two_customers_made_at_once_become_one(self):
        first = self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}")
        self.assertEqual(self.store.keep_customer("stripe", self.org, f"cus_{uuid4().hex}"), first)
        with self.assertRaises(Refused):
            self.store.keep_customer("stripe", uuid4(), first)

    def upgrade(self, plan, **more):
        return self.ask(f"/v1/orgs/{self.org}/plan-upgrade", {"plan": plan} | more)

    def test_every_plan_moves_up_to_any_bigger_one_on_stripes_page(self):
        self.sell_pro()
        price = {plan: self.store.stripe_price(plan) for plan in ("solo", "duo", "team", "pro")}
        for now, held, to, people, quantity in (
            ("solo", 1, "duo", None, "1"), ("solo", 1, "team", 3, "3"), ("solo", 1, "pro", None, "1"), ("duo", 1, "team", None, "3"),
            ("duo", 1, "team", 8, "8"), ("team", 3, "team", 4, "4"), ("team", 3, "pro", None, "1"),
        ):
            with self.subTest(now=now, to=to, people=people):
                self.org = uuid4()
                customer, sub_id, _ = self.paid(price=price[now], quantity=held)
                before = self.store.standing(self.org, self.clock)
                res = self.upgrade(to, **({"people": people} if people else {}))
                self.assertEqual((res.status_code, res.json().get("url")), (200, "https://checkout.stripe.com/c/pay"), res.json())
                sent = self.web.calls("post", "/v1/billing_portal/sessions")[-1]
                confirm = "flow_data[subscription_update_confirm]"
                self.assertEqual((sent["customer"], sent["flow_data[type]"], sent[f"{confirm}[subscription]"], sent[f"{confirm}[items][0][id]"]),
                                 (customer, "subscription_update_confirm", sub_id, f"si_{sub_id}"))
                self.assertEqual((sent[f"{confirm}[items][0][price]"], sent[f"{confirm}[items][0][quantity]"]), (price[to], quantity))
                self.assertEqual(sent["flow_data[after_completion][redirect][return_url]"], "https://callerwhale.com/account?checkout=changed")
                self.assertEqual(self.store.standing(self.org, self.clock), before, "only a signed webhook changes the plan")
        # Once agreed to, Stripe says so, and the plan follows.
        self.paid(price=price["team"], quantity=5)
        standing = self.store.standing(self.org, self.clock)
        self.assertEqual((standing["plan"], standing["people"], standing["seats"]), ("team", 5, 5))

    def test_the_upgrade_page_allows_that_plan_only_and_is_set_up_once(self):
        team = self.store.stripe_price("team")
        self.paid()
        for people in (3, 6):
            self.assertEqual(self.upgrade("team", people=people).status_code, 200)
        made = self.web.calls("post", "/v1/billing_portal/configurations")
        self.assertEqual(len(made), 1)
        update = "features[subscription_update]"
        self.assertEqual((made[0][f"{update}[products][0][prices][0]"], made[0][f"{update}[proration_behavior]"]), (team, "always_invoice"))
        self.assertEqual((made[0][f"{update}[products][0][adjustable_quantity][minimum]"], made[0]["metadata[upgrade_to]"]), ("3", team))
        self.assertNotIn(f"{update}[products][1][product]", made[0])
        self.assertEqual(made[0]["features[payment_method_update][enabled]"], "true", "Stripe refuses a page that changes plans but not the card")
        self.assertEqual(self.web.calls("post", "/v1/billing_portal/sessions")[-1]["configuration"], self.web.portals[0]["id"])
        self.ask(f"/v1/orgs/{self.org}/billing-portal")
        self.assertNotIn("configuration", self.web.calls("post", "/v1/billing_portal/sessions")[-1], "the page for the card keeps its own settings")

    def test_only_a_bigger_plan_is_an_upgrade(self):
        self.sell_pro()
        for now, held, to, people in (("solo", 1, "solo", None), ("duo", 1, "solo", None), ("team", 5, "team", 5), ("team", 5, "team", 4),
                                      ("team", 3, "duo", None), ("team", 5, "pro", None), ("pro", 1, "team", 3)):
            with self.subTest(now=now, to=to, people=people):
                self.org = uuid4()
                self.paid(price=self.store.stripe_price(now), quantity=held)
                res = self.upgrade(to, **({"people": people} if people else {}))
                self.assertEqual((res.status_code, res.json()["code"]), (409, "not_bigger"))
        self.assertEqual(self.upgrade("team", people=2).json()["code"], "too_few_people")
        self.assertEqual(self.upgrade("custom").json()["code"], "not_for_sale")
        self.assertEqual(self.web.calls("post", "/v1/billing_portal/sessions"), [])

    def test_an_upgrade_waits_for_what_stands_in_its_way(self):
        self.assertEqual(self.upgrade("duo").status_code, 404, "nothing is paid through Stripe")
        customer, sub_id, _ = self.paid()
        has = self.web.subscriptions[sub_id]
        for change, code in (({"status": "past_due"}, "payment_due"), ({"status": "unpaid"}, "payment_due"), ({"cancel_at_period_end": True}, "plan_ending"),
                             ({"cancel_at": 1}, "plan_ending"), ({"collection_method": "send_invoice"}, "change_with_staff"), ({"schedule": "sub_sched_1"}, "change_with_staff"),
                             ({"items": subscription("x", customer, "price_unknown")["items"]}, "change_with_staff")):
            with self.subTest(change=change):
                self.web.subscriptions[sub_id] = has | change
                res = self.upgrade("duo")
                self.assertEqual((res.status_code, res.json()["code"]), (409, code))
        self.web.subscriptions[sub_id] = has | {"status": "canceled"}
        self.assertEqual(self.upgrade("duo").status_code, 404, "one that is over is bought again, not upgraded")
        self.assertEqual(self.ask(f"/v1/orgs/{self.org}/plan-upgrade", {"plan": "duo"}, CRM).status_code, 403)

    def test_a_team_on_an_older_price_keeps_it_when_people_join(self):
        old = f"price_old_{self.org.hex}"
        now = self.store.stripe_price("team")
        with self.pool.connection() as conn:
            conn.execute("INSERT INTO billing.stripe_prices (price_id, plan_key, amount_minor, currency, on_sale) VALUES (%s, 'team', 9900, 'USD', false)", (old,))
        self.paid(price=old, quantity=4)
        self.assertEqual(self.upgrade("team", people=5).status_code, 200)
        self.assertEqual(self.web.calls("post", "/v1/billing_portal/sessions")[-1]["flow_data[subscription_update_confirm][items][0][price]"], old)
        self.assertEqual(self.store.stripe_price("team"), now)

    def test_automatic_tax_asks_for_the_tax_id_and_is_refused_for_invoices(self):
        self.pay.automatic_tax = True
        self.buy()
        sent = self.web.calls("post", "/v1/checkout/sessions")[0]
        self.assertEqual((sent["automatic_tax[enabled]"], sent["tax_id_collection[enabled]"], sent["billing_address_collection"]), ("true", "true", "required"))
        with self.assertRaises(Refused):
            self.pay.invoice_plan(self.store, self.org, "team", "a@example.com", 14, uuid4())


if __name__ == "__main__":
    unittest.main()
