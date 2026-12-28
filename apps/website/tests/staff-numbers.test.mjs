import assert from "node:assert/strict";
import test from "node:test";
import { numberState, numbersIncluded, orderTotal, phoneWords } from "../src/staff-numbers.ts";
import { PLANS } from "../src/pricing/plans.ts";

test("each plan comes with the numbers the pricing page promises, and Team with two a person", () => {
  for (const plan of ["solo", "duo"]) {
    const line = PLANS.find(item => item.id === plan).includes.find(text => text.endsWith("phone numbers"));
    assert.equal(numbersIncluded(plan, 1), Number.parseInt(line, 10));
  }
  assert.equal(numbersIncluded("team", 5), 10);
  assert.equal(numbersIncluded("team", undefined), 6); // never sold for fewer than three
  assert.equal(numbersIncluded("custom", 4), null);
  assert.equal(numbersIncluded(undefined, 4), null);
});

test("buying says what it costs, and a number is written as people read it", () => {
  assert.equal(orderTotal([{ upfront_cost: "1.00", monthly_cost: "1.00" }, { upfront_cost: "1.00", monthly_cost: "1.10" }]), "$2.00 now and $2.10 a month");
  assert.equal(phoneWords("+15125550100"), "(512) 555-0100");
  assert.equal(phoneWords("+447700900123"), "+447700900123");
});

test("a number says what is wrong with it", () => {
  const number = { resting: false, health: "good", calls_today: 5, daily_limit: 100 };
  assert.deepEqual(numberState(number), { words: "In use", look: false });
  assert.equal(numberState({ ...number, calls_today: 100 }).look, true);
  assert.equal(numberState({ ...number, health: "watch" }).look, true);
  assert.equal(numberState({ ...number, health: "watch", resting: true }).look, false);
});
