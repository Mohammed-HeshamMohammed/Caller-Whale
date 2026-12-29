"""The real SQL against a real PostgreSQL. Set TEST_DATABASE_URL to an empty database billing may set up; without it these
tests are skipped."""

import os
import threading
import unittest
from datetime import UTC, datetime, timedelta
from uuid import UUID, uuid4

from callerwhale_billing import budgets, db
from callerwhale_billing.store import Refused, Store

URL = os.environ.get("TEST_DATABASE_URL", "")
NOW = datetime(2026, 11, 4, 12, 0, tzinfo=UTC)


@unittest.skipUnless(URL, "TEST_DATABASE_URL is not set")
class StoreTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.pool = db.open_pool(URL)
        db.apply_setup(cls.pool)
        db.apply_setup(cls.pool)  # a second start changes nothing
        with cls.pool.connection() as conn:
            conn.execute(
                "INSERT INTO billing.plans (key, name, seats, monthly_minutes, price_minor, currency, provider_price_id) "
                "VALUES ('trial', 'Trial', 2, 100, 0, 'USD', NULL), ('starter', 'Starter', 3, 1000, 4900, 'USD', 'pri_starter') "
                "ON CONFLICT (key) DO UPDATE SET seats = excluded.seats, monthly_minutes = excluded.monthly_minutes"
            )
            conn.commit()
        cls.store = Store(cls.pool)

    @classmethod
    def tearDownClass(cls):
        cls.pool.close()

    def test_minutes_stop_at_the_plan_and_retries_count_once(self):
        org = uuid4()
        self.assertTrue(self.store.start_trial(org, "trial", 14, NOW))
        self.assertFalse(self.store.start_trial(org, "trial", 14, NOW), "a workspace keeps its subscription")
        request = uuid4()
        first = self.store.reserve("minutes", org, 60, request, "call", NOW)
        again = self.store.reserve("minutes", org, 60, request, "call", NOW)
        self.assertEqual((first.used, again.duplicate, again.used), (60, True, 60))
        with self.assertRaises(Refused) as refused:
            self.store.reserve("minutes", org, 60, uuid4(), "call", NOW)
        self.assertEqual(refused.exception.code, "limit_reached")
        with self.assertRaises(Refused) as conflict:
            self.store.reserve("minutes", org, 10, request, "call", NOW)
        self.assertEqual(conflict.exception.code, "conflict")
        self.assertEqual(self.store.standing(org, NOW)["minutes_used"], 60)

    def test_the_staffs_usage_view(self):
        org = uuid4()
        self.store.start_trial(org, "starter", 14, NOW)
        with self.pool.connection() as conn:
            conn.execute("INSERT INTO billing.usage (org_id, kind, amount, request_id, at) VALUES (%s, 'texts', 3, %s, %s), (%s, 'texts', 4, %s, %s)",
                         (org, uuid4(), NOW, org, uuid4(), NOW))
            conn.execute("INSERT INTO billing.payments (org_id, provider, provider_payment_id, amount_minor, currency, status, at) VALUES "
                         "(%s, 'paddle', %s, 4900, 'USD', 'failed', %s), (%s, 'paddle', %s, 4900, 'USD', 'completed', %s), (%s, 'paddle', %s, 4900, 'USD', 'completed', %s)",
                         (org, str(uuid4()), NOW - timedelta(days=40), org, str(uuid4()), NOW - timedelta(days=30), org, str(uuid4()), NOW))
            conn.commit()
        seen = self.store.admin_usage(NOW)
        self.assertEqual([(u["month"], u["kind"], u["amount"]) for u in seen["usage"] if u["org_id"] == str(org)], [("2026-11", "texts", 7)])
        mine = [(p["status"], p["first"]) for p in seen["payments"] if p["org_id"] == str(org)]
        self.assertEqual(mine, [("completed", False), ("completed", True), ("failed", False)])

    def test_the_overview_counts_every_minute_and_no_free_plan_as_income(self):
        def seen():
            summary = self.store.summary(NOW)
            return summary["usage_this_month"].get("minutes", 0), sum(row["price_minor"] * row["workspaces"] for row in summary["subscriptions"])

        minutes, income = seen()
        without_plan, free = uuid4(), uuid4()
        self.store.assign_membership(free, "solo", "free", 14, 12, None, NOW, {}, "staff")
        budgets.use(self.store, without_plan, "minutes", 90, uuid4(), None, None, None, NOW, check_only=False, already_used=True)
        budgets.use(self.store, free, "minutes", 10, uuid4(), None, None, None, NOW, check_only=False, already_used=True)  # in the usage and the ledger
        self.assertEqual(seen(), (minutes + 100, income))
        top = {row["account_id"]: row["total"] for row in self.store.summary(NOW)["top_usage"] if row["kind"] == "minutes"}
        self.assertEqual((top[str(without_plan)], top[str(free)]), (90, 10))

    def test_every_agencys_plan_says_how_it_is_paid(self):
        trial, free = uuid4(), uuid4()
        self.store.start_trial(trial, "trial", 14, NOW)
        self.store.assign_membership(free, "solo", "free", 14, 12, None, NOW, {}, "staff")
        plans = {row["org_id"]: row for row in self.store.agency_plans()}
        self.assertEqual((plans[str(trial)]["plan"], plans[str(trial)]["payment"]), ("trial", "trial"))
        self.assertEqual(plans[str(trial)]["period_end"], int((NOW + timedelta(days=14)).timestamp()))
        self.assertEqual((plans[str(free)]["plan"], plans[str(free)]["payment"], plans[str(free)]["status"]), ("solo", "free", "active"))

    def test_a_payment_by_transfer_is_income_with_no_provider_fee(self):
        def seen():
            rows = [row for row in self.store.summary(NOW)["revenue_by_month"] if row["month"] == NOW.strftime("%Y-%m") and row["currency"] == "USD"]
            return [sum(row[key] for row in rows) for key in ("amount_minor", "payments", "provider_minor", "provider_payments")]

        before = seen()
        self.store.assign_membership(uuid4(), "solo", "manual", 14, 1, 19900, NOW, {}, "staff")
        self.assertEqual([after - was for after, was in zip(seen(), before)], [19900, 1, 0, 0])

    def test_a_discount_is_given_and_ended(self):
        org = uuid4()
        self.assertEqual(self.store.set_discount(org, "shared_learning", "ai", 20), {"ai": 20})
        self.assertEqual(self.store.entitlements(org)["discounts"], {"ai": 20}, "step 45: the shared-learning discount")
        self.assertEqual(self.store.set_discount(org, "shared_learning", "ai", 0), {})
        with self.assertRaises(Refused):
            self.store.set_discount(org, "a friend", "ai", 50)

    def test_staff_cannot_give_team_to_fewer_than_three_people(self):
        with self.assertRaises(Refused) as told:
            self.store.assign_membership(uuid4(), "team", "free", 14, 12, None, NOW, {"seats": 2})
        self.assertEqual(told.exception.code, "too_few_people")
        given = self.store.assign_membership(uuid4(), "team", "free", 14, 12, None, NOW, {"seats": 8})
        self.assertEqual((given["limits"]["seats"], given["limits"]["monthly_minutes"]), (8, 9000), "staff type the other limits themselves")

    def test_the_ready_made_plans_are_there_and_a_membership_keeps_only_the_limits_that_differ(self):
        keys = {p["key"]: p for p in self.store.plans()}
        self.assertTrue({"solo", "duo", "team", "pro", "custom"} <= set(keys))
        self.assertEqual(keys["solo"]["limits"]["active_leads"], 1_000_000)
        self.assertIsNone(keys["solo"]["limits"]["clients"], "clients are unlimited")
        self.assertEqual(keys["solo"]["limits"]["file_storage_mb"], 2048, "file storage on leads (step 38)")
        self.assertEqual([keys[k]["limits"]["phone_numbers"] for k in ("solo", "duo", "team", "pro")], [5, 10, 6, 0], "phone numbers (D440)")
        org = uuid4()
        given = self.store.assign_membership(org, "solo", "free", 14, 12, None, NOW, {"seats": 4, "active_leads": 1_000_000, "monthly_minutes": None}, "staff")
        self.assertEqual(given["overrides"], {"seats": 4, "monthly_minutes": None}, "a value equal to the plan's is not stored")
        self.assertEqual(self.store.standing(org, NOW)["seats"], 4)
        self.assertFalse(self.store.reserve("minutes", org, 50_000, uuid4(), "", NOW).limited, "unlimited minutes are not counted against")
        again = self.store.assign_membership(org, "duo", "free", 14, 12, None, NOW, {}, "staff")
        self.assertEqual((again["overrides"], again["limits"]["seats"]), ({}, 2), "giving a membership again replaces the overrides")
        self.assertEqual(self.store.entitlements(uuid4())["plan"], None)
        with self.assertRaises(Refused):
            self.store.assign_membership(org, "solo", "free", 14, 12, None, NOW, {"seats": 0})
        with self.assertRaises(Refused):
            self.store.assign_membership(org, "solo", "free", 14, 12, None, NOW, {"nonsense": 1})

    def test_two_requests_cannot_both_take_the_last_minutes(self):
        org = uuid4()
        self.store.start_trial(org, "trial", 14, NOW)
        results = []

        def take():
            try:
                results.append(self.store.reserve("minutes", org, 60, uuid4(), "", NOW).used)
            except Refused as r:
                results.append(r.code)

        threads = [threading.Thread(target=take) for _ in range(2)]
        [t.start() for t in threads]
        [t.join() for t in threads]
        self.assertEqual(sorted(map(str, results)), ["60", "limit_reached"])

    def test_an_expired_trial_needs_paying(self):
        org = uuid4()
        self.store.start_trial(org, "trial", 14, NOW)
        later = NOW + timedelta(days=15)
        self.assertTrue(self.store.standing(org, later)["payment_required"])
        with self.assertRaises(Refused) as refused:
            self.store.reserve("minutes", org, 1, uuid4(), "", later)
        self.assertEqual(refused.exception.code, "payment_required")

    def test_credits_reset_each_month(self):
        person = uuid4()
        self.assertFalse(self.store.reserve("credits", person, 5, uuid4(), "", NOW).limited, "no limit, no counting")
        self.store.set_credit_limit(person, 10)
        self.store.reserve("credits", person, 10, uuid4(), "", NOW)
        with self.assertRaises(Refused):
            self.store.reserve("credits", person, 1, uuid4(), "", NOW)
        self.assertEqual(self.store.reserve("credits", person, 1, uuid4(), "", NOW + timedelta(days=30)).used, 1)

    def test_the_ledger_is_append_only(self):
        with self.pool.connection() as conn:
            with self.assertRaises(Exception):
                conn.execute("DELETE FROM billing.ledger")
            conn.rollback()

    def test_paddle_events_apply_once(self):
        org = str(uuid4())
        event = {
            "event_id": "evt_" + org, "event_type": "subscription.activated", "occurred_at": "2026-11-01T00:00:00Z",
            "data": {"id": "sub_" + org, "status": "active", "custom_data": {"org_id": org}, "items": [{"price": {"id": "pri_starter"}}],
                     "current_billing_period": {"starts_at": "2026-11-01T00:00:00Z", "ends_at": "2026-12-01T00:00:00Z"}},
        }
        self.assertEqual(self.store.record_webhook("paddle", event), (True, org))
        self.assertEqual(self.store.record_webhook("paddle", event), (False, None))
        standing = self.store.standing(uuid4().__class__(org), NOW)
        self.assertEqual((standing["plan"], standing["status"], standing["payment_required"]), ("starter", "active", False))
        self.assertEqual((standing["provider_paid"], standing["payer_id"]), (True, None))

    def test_paddle_events_out_of_order_never_undo_a_later_one(self):
        # Paddle does not deliver in order, and retries late (CRM-32 review).
        org, other = str(uuid4()), str(uuid4())
        period = {"starts_at": "2026-11-01T00:00:00Z", "ends_at": "2026-12-01T00:00:00Z"}
        def event(n, status, at, sub=None, workspace=None):
            return {"event_id": f"evt_{n}_{org}", "event_type": "subscription.updated", "occurred_at": at,
                    "data": {"id": sub or "sub_" + org, "status": status, "custom_data": {"org_id": workspace or org},
                             "items": [{"price": {"id": "pri_starter"}}], "current_billing_period": period}}
        def status():
            return self.store.standing(UUID(org), NOW)["status"]
        with self.assertLogs("billing", "WARNING") as logged:
            self.store.record_webhook("paddle", event(1, "active", "2026-11-01T00:00:00Z"), NOW)
            self.store.record_webhook("paddle", event(2, "canceled", "2026-11-03T00:00:00Z"), NOW)
            self.store.record_webhook("paddle", event(3, "active", "2026-11-02T00:00:00.123456Z"), NOW)
            self.assertEqual(status(), "canceled", "a late 'active' from before the cancel does not reopen it")
            # A new subscription replaces the canceled one; the old one's later events do not end it.
            self.store.record_webhook("paddle", event(4, "active", "2026-11-03T01:00:00Z", sub="sub_new_" + org), NOW)
            self.store.record_webhook("paddle", event(5, "past_due", "2026-11-03T02:00:00Z"), NOW)
            self.assertEqual(status(), "active", "the old subscription's event does not end the new one")
            # Once that one is canceled, staff give a membership; an event from before it does not undo it.
            self.store.record_webhook("paddle", event(6, "canceled", "2026-11-03T03:00:00Z", sub="sub_new_" + org), NOW)
            self.store.assign_membership(UUID(org), "starter", "free", 14, 12, None, NOW)
            self.store.record_webhook("paddle", event(9, "active", "2026-11-03T03:30:00Z", sub="sub_new_" + org), NOW)
            self.assertIsNone(self.store.standing(UUID(org), NOW)["payer_id"])
            with self.pool.connection() as conn:
                provider = conn.execute("SELECT provider FROM billing.subscriptions WHERE org_id = %s", (org,)).fetchone()[0]
            self.assertEqual(provider, "comp", "an event from before the membership does not replace it")
            # A subscription another workspace has, or a workspace that is no id, is kept and not applied (not an error Paddle retries).
            third = str(uuid4())
            self.assertEqual(self.store.record_webhook("paddle", event(7, "active", "2026-11-04T00:00:00Z", sub="sub_" + third, workspace=third), NOW), (True, third))
            self.assertEqual(self.store.record_webhook("paddle", event(10, "active", "2026-11-04T00:00:00Z", sub="sub_" + third, workspace=other), NOW), (True, None))
            self.assertEqual(self.store.record_webhook("paddle", event(8, "active", "2026-11-04T00:00:00Z", workspace="not-an-id"), NOW), (True, None))
        self.assertEqual([r.getMessage().split(": ")[0] for r in logged.records], [
            "subscription event subscription.updated happened before the last one applied",
            "subscription event subscription.updated ends another subscription than the workspace's own",
            "subscription event subscription.updated happened before the last one applied",
            "subscription event subscription.updated names a subscription another workspace has",
            "event subscription.updated names a workspace that is no id",
        ])
        # A cancel with no period, for a workspace whose subscription has not arrived yet, is sent again later rather than lost.
        early = event(11, "canceled", "2026-11-05T00:00:00Z", sub="sub_early", workspace=str(uuid4()))
        early["data"]["current_billing_period"] = None
        with self.assertRaises(Refused) as later:
            self.store.record_webhook("paddle", early, NOW)
        self.assertEqual(later.exception.status, 503)
        with self.pool.connection() as conn:
            self.assertIsNone(conn.execute("SELECT 1 FROM billing.webhook_events WHERE event_id = %s", (early["event_id"],)).fetchone(), "kept to be sent again")
        # An event that does not say when it happened cannot be put in order: kept, not applied.
        untimed = event(12, "past_due", "", sub="sub_" + third, workspace=third)
        del untimed["occurred_at"]
        with self.assertLogs("billing", "WARNING"):
            self.assertEqual(self.store.record_webhook("paddle", untimed, NOW), (True, None))
        self.assertEqual(self.store.standing(UUID(third), NOW)["status"], "active")
        # A payment naming a workspace that is no id is kept, not recorded as nobody's.
        paid = {"event_id": "evt_paid_" + org, "event_type": "transaction.completed", "occurred_at": "2026-11-05T00:00:00Z",
                "data": {"id": "txn_" + org, "currency_code": "USD", "details": {"totals": {"grand_total": "4900"}}, "custom_data": {"org_id": "nope"}}}
        with self.assertLogs("billing", "WARNING"):
            self.store.record_webhook("paddle", paid, NOW)
        with self.pool.connection() as conn:
            self.assertIsNone(conn.execute("SELECT 1 FROM billing.payments WHERE provider_payment_id = %s", ("txn_" + org,)).fetchone())

    def test_the_payer_comes_from_the_checkout_and_stays_until_another_pays(self):
        org, payer, new_owner = str(uuid4()), str(uuid4()), str(uuid4())
        period = {"starts_at": "2026-11-01T00:00:00Z", "ends_at": "2026-12-01T00:00:00Z"}
        def event(n, custom):
            return {"event_id": f"evt_{n}_{org}", "event_type": "subscription.updated", "occurred_at": f"2026-11-01T00:00:0{n}Z",
                    "data": {"id": "sub_" + org, "status": "active", "custom_data": {"org_id": org, **custom}, "items": [{"price": {"id": "pri_starter"}}], "current_billing_period": period}}
        self.store.record_webhook("paddle", event(1, {"payer_id": payer}))
        self.store.record_webhook("paddle", event(2, {}))
        self.assertEqual(self.store.standing(UUID(org), NOW)["payer_id"], payer, "an event that names no payer keeps the one there")
        self.store.record_webhook("paddle", event(3, {"payer_id": new_owner}))
        self.assertEqual(self.store.standing(UUID(org), NOW)["payer_id"], new_owner)
        self.store.record_webhook("paddle", event(4, {"payer_id": "not-an-id"}))
        self.assertEqual(self.store.standing(UUID(org), NOW)["payer_id"], new_owner)


    def test_budgets_stop_a_team_and_a_person_and_raising_answers_the_request(self):
        from callerwhale_billing import budgets
        org, team, agent, other = uuid4(), uuid4(), uuid4(), uuid4()
        budgets.set_budget(self.store, org, "team", team, "texts", 3, None)
        budgets.set_budget(self.store, org, "person", agent, "texts", 2, None)
        use = lambda who, rid=None, check=False: budgets.use(self.store, org, "texts", 1, rid or uuid4(), team, who, None, NOW, check)
        rid = uuid4()
        use(agent, rid)
        self.assertTrue(use(agent, rid)["duplicate"], "the same text is charged once")
        use(agent)
        with self.assertRaises(Refused) as refused:
            use(agent, check=True)
        self.assertEqual((refused.exception.status, refused.exception.code), (402, "budget_reached"))
        use(other)  # the team still has one
        with self.assertRaises(Refused):
            use(other)
        listed = {(b["scope"], b["subject_id"]): b["used"] for b in budgets.budgets(self.store, org, NOW)}
        self.assertEqual(listed[("team", str(team))], 3)
        self.assertEqual(listed[("person", str(agent))], 2)
        # The assistant (step 26): a person's daily cap, counted from midnight.
        cap = budgets.AI_DAILY_CAP
        budgets.AI_DAILY_CAP = 2
        try:
            for _ in range(2):
                budgets.use(self.store, org, "ai", 1, uuid4(), team, agent, None, NOW, False)
            with self.assertRaises(Refused) as capped:
                budgets.use(self.store, org, "ai", 1, uuid4(), team, agent, None, NOW, False)
            self.assertEqual(capped.exception.status, 429)
            budgets.use(self.store, org, "ai", 1, uuid4(), team, other, None, NOW, False)  # someone else is not capped by it
        finally:
            budgets.AI_DAILY_CAP = cap
        budgets.ask_raise(self.store, org, "team", team, "texts", other, "Busy week", NOW)
        self.assertEqual(len(budgets.raise_requests(self.store, org)), 1)
        budgets.set_budget(self.store, org, "team", team, "texts", 10, None)
        self.assertEqual(budgets.raise_requests(self.store, org), [], "raising the budget answers the request")
        use(other)

    def test_a_call_that_ran_past_a_budget_is_still_charged_in_full(self):
        from callerwhale_billing import budgets
        org, team, agent = uuid4(), uuid4(), uuid4()
        self.assertTrue(self.store.start_trial(org, "trial", 14, NOW))  # 100 minutes
        budgets.set_budget(self.store, org, "team", team, "minutes", 10, None)
        budgets.use(self.store, org, "minutes", 1, uuid4(), team, agent, None, NOW, True)  # checked before it starts
        call = uuid4()
        # The call ran 120 minutes: past the team's 10 and the plan's 100. It already happened, so all of it is recorded.
        budgets.use(self.store, org, "minutes", 120, call, team, agent, None, NOW, False, already_used=True)
        self.assertTrue(budgets.use(self.store, org, "minutes", 120, call, team, agent, None, NOW, False, already_used=True)["duplicate"])
        listed = {(b["scope"], b["subject_id"]): b["used"] for b in budgets.budgets(self.store, org, NOW)}
        self.assertEqual(listed[("team", str(team))], 120)
        with self.pool.connection() as conn:
            used = conn.execute("SELECT coalesce(sum(amount), 0) FROM billing.ledger WHERE account_id = %s AND kind = 'minutes'", (org,)).fetchone()[0]
        self.assertEqual(used, 120, "the plan's minutes count the whole call")
        with self.assertRaises(Refused) as refused:
            budgets.use(self.store, org, "minutes", 1, uuid4(), team, agent, None, NOW, True)
        self.assertEqual(refused.exception.code, "budget_reached", "the next call is stopped")
        # Without already_used the same charge is refused, as before: the assistant charges before it answers.
        with self.assertRaises(Refused):
            budgets.use(self.store, org, "minutes", 5, uuid4(), team, agent, None, NOW, False)

    def test_skip_tracing_is_charged_to_the_client_and_team_within_the_plans_credits(self):
        from callerwhale_billing import budgets
        org, team, lead_of_team, acme, best = uuid4(), uuid4(), uuid4(), uuid4(), uuid4()
        self.store.start_trial(org, "trial", 14, NOW)
        with self.pool.connection() as conn:
            conn.execute("INSERT INTO billing.org_limit_overrides (org_id, key, value) VALUES (%s, 'skiptrace_credits', 6)", (org,))
        with self.assertRaisesRegex(Refused, "Not enough skip tracing credits left this period: 6 left, and this needs 400,000"):
            budgets.use(self.store, org, "skiptrace", 400_000, uuid4(), None, lead_of_team, None, NOW, False)  # a whole list at once
        budgets.set_budget(self.store, org, "client", acme, "skiptrace", 3, None)
        trace = lambda amount, client, rid=None: budgets.use(self.store, org, "skiptrace", amount, rid or uuid4(), team, lead_of_team, client, NOW, False)
        rid = uuid4()
        trace(2, acme, rid)
        self.assertTrue(trace(2, acme, rid)["duplicate"], "the same trace is charged once")
        # Acme's budget stops Acme's traces (D221); a client with no budget is paid from the agency's credits (D218).
        with self.assertRaises(Refused) as refused:
            trace(2, acme)
        self.assertEqual((refused.exception.status, refused.exception.code), (402, "budget_reached"))
        trace(3, best)
        trace(1, None)  # the agency's own business
        # The plan's credits for the period (6, all used now) stop every trace, whatever the budgets.
        with self.assertRaises(Refused) as spent:
            trace(1, best)
        self.assertEqual((spent.exception.status, spent.exception.code), (402, "limit_reached"))
        # The check before a trace (and the import's cost shown first) sees the plan's credits too, and writes nothing.
        with self.assertRaises(Refused) as checked:
            budgets.use(self.store, org, "skiptrace", 1, uuid4(), team, lead_of_team, best, NOW, True)
        self.assertEqual(checked.exception.code, "limit_reached")
        listed = {(b["scope"], b["subject_id"], b["kind"]): b["used"] for b in budgets.budgets(self.store, org, NOW)}
        self.assertEqual(listed[("client", str(acme), "skiptrace")], 2)
        with self.pool.connection() as conn:
            used = conn.execute("SELECT sum(amount) FROM billing.ledger WHERE account_id = %s AND kind = 'skiptrace'", (org,)).fetchone()[0]
        self.assertEqual(used, 6)
        # The owner's overview sees the plan's skip tracing credits used up (CRM-12).
        allowance = {a["kind"]: a for a in self.store.allowance_use(org)}
        self.assertEqual((allowance["skiptrace"]["allowed"], allowance["skiptrace"]["used"]), (6, 6))

if __name__ == "__main__":
    unittest.main()
