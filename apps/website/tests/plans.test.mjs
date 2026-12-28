import assert from "node:assert/strict";
import test from "node:test";
import { CREDIT_USES, EXTRAS, PLANS, planContact, planRequest, yearly } from "../src/pricing/plans.ts";

const plan = id => PLANS.find(p => p.id === id);

test("a plan's button fills the contact form with that plan and how it is paid", () => {
  const address = planContact(plan("solo"), "yearly");
  assert.equal(address, "/contact?plan=solo&pay=yearly");
  assert.match(planRequest(address.slice("/contact".length)).message, /Solo plan, paid yearly \(\$175 a month\).*meeting/);
  const team = planRequest("?plan=team&pay=monthly").message;
  assert.match(team, /\$139 a month per person/);
  assert.match(team, /How many people we are/);
});

test("an unknown plan, or one that is not open, fills nothing", () => {
  for (const search of ["", "?plan=pro&pay=monthly", "?plan=nope"]) assert.equal(planRequest(search), null);
});

test("only Pro is still to come, and a year costs twelve months at the yearly price", () => {
  assert.deepEqual(PLANS.filter(p => !p.open).map(p => p.id), ["pro"]);
  assert.deepEqual(yearly(plan("solo")), { upfront: 2100, saves: 288 });
  assert.deepEqual(yearly(plan("team")), { upfront: 4392, saves: 612 });
});

// What Telnyx charges, in dollars, read 2026-12-28 (docs/1-product/pricing-and-market).
const CARRIER_COSTS = { numberOnce: 1, numberMonth: 1.1, lookup: 0.007, lookupWithAddress: 0.044 };

test("numbers and lookups are sold for more than the phone company charges, after the card fee", () => {
  const kept = price => price * (1 - 0.036); // Stripe takes 2.9% of a card payment and 0.7% for the subscription
  const number = EXTRAS.find(e => e.name === "Extra phone number").price;
  assert.ok(kept(number) > CARRIER_COSTS.numberOnce + CARRIER_COSTS.numberMonth, "a number given back after one month");
  assert.ok(kept(number) >= CARRIER_COSTS.numberMonth * 2, "each later month");

  const packs = EXTRAS.filter(e => e.name.endsWith(" credits")).map(e => e.price / Number(e.name.replace(/[^0-9]/g, "")));
  assert.equal(packs.length, 3);
  const credits = what => Number.parseInt(CREDIT_USES.find(([name]) => name.startsWith(what))[1], 10);
  for (const [what, cost] of [["1 number lookup:", CARRIER_COSTS.lookup], ["1 number lookup with", CARRIER_COSTS.lookupWithAddress]]) {
    assert.ok(kept(Math.min(...packs) * credits(what)) > cost * 1.5, what);
  }
});
