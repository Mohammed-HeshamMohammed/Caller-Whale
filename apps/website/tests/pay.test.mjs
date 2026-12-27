import test from "node:test";
import assert from "node:assert/strict";
import { cameBack, order, priceWords, seatWarning, startPeople, whoFor } from "../src/pay.ts";
import { planWords } from "../src/workspace-data.ts";

const solo = { key: "solo", name: "Solo", price_minor: 17900, currency: "USD", per_person: false, people: 1, minutes: 3000 };
const team = { key: "team", name: "Team", price_minor: 14600, currency: "USD", per_person: true, people: 3, minutes: 3000 };

test("Team is priced for each person and never for fewer than three", () => {
  assert.equal(whoFor(team), "3 or more people");
  assert.match(priceWords(team), /146\.00 a month for each person$/);
  for (const typed of ["2", "1", "0", "", "-4", "3.5", "1e3", "abc"]) assert.equal(order(team, typed).problem, "Team is for 3 people or more.", typed);
  assert.match(order(team, "3").total, /438\.00$/);
  const five = order(team, "5");
  assert.deepEqual([five.people, five.problem], [5, ""]);
  assert.match(five.total, /730\.00$/);
  assert.match(order(team, "1001").problem, /contact us/);
});

test("a plan with one price ignores the number of people", () => {
  assert.equal(whoFor(solo), "1 person");
  const one = order(solo, "9");
  assert.deepEqual([one.people, one.problem], [1, ""]);
  assert.match(one.total, /179\.00$/);
});

test("the number of people starts at everyone working now, and at least the fewest", () => {
  assert.deepEqual([startPeople(team, 1), startPeople(team, 7), startPeople(solo, 7)], [3, 7, 1]);
  assert.match(seatWarning(1, 5), /^5 people use a seat now and this covers 1\./);
  assert.equal(seatWarning(5, 5), "");
});

test("coming back from the payment page says one of two things, and nothing else is read from the address", () => {
  assert.deepEqual(["?checkout=done", "?checkout=cancelled", "?checkout=free", "?x=1", ""].map(cameBack), ["done", "cancelled", "", "", ""]);
});

test("a plan that ended is paid here by who can, and asked for by everyone else", () => {
  const ended = { plan: "team", limited: true, payment_required: true };
  assert.equal(planWords(ended, true), "Needs paying");
  assert.equal(planWords(ended), "Ended: ask Caller Whale to renew it");
});
