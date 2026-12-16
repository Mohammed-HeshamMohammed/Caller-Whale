import assert from "node:assert/strict";
import test from "node:test";
import { PLANS, planContact, planRequest, yearly } from "../src/pricing/plans.ts";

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
