import test from "node:test";
import assert from "node:assert/strict";
import { cameBack, order, priceWords, seatWarning, startPeople, upgrades, whoFor } from "../src/pay.ts";
import { minutesWords, planWords, takesSeat } from "../src/workspace-data.ts";

const solo = { key: "solo", name: "Solo", price_minor: 17900, currency: "USD", per_person: false, people: 1, minutes: 3000 };
const duo = { key: "duo", name: "Duo", price_minor: 28800, currency: "USD", per_person: false, people: 2, minutes: 6000 };
const pro = { key: "pro", name: "Pro", price_minor: 90000, currency: "USD", per_person: false, people: 3, minutes: 24000 };
const team = { key: "team", name: "Team", price_minor: 14600, currency: "USD", per_person: true, people: 3, minutes: 3000 };

test("Team is priced for each person and never for fewer than three", () => {
  assert.equal(whoFor(team), "3 or more people who call");
  assert.match(priceWords(team), /146\.00 a month for each person$/);
  for (const typed of ["2", "1", "0", "", "-4", "3.5", "1e3", "abc"]) assert.equal(order(team, typed).problem, "Team is for 3 people or more.", typed);
  assert.match(order(team, "3").total, /438\.00$/);
  const five = order(team, "5");
  assert.deepEqual([five.people, five.problem], [5, ""]);
  assert.match(five.total, /730\.00$/);
  assert.match(order(team, "1001").problem, /contact us/);
});

test("a plan with one price ignores the number of people", () => {
  assert.deepEqual([whoFor(solo), whoFor(duo)], ["1 person who calls", "2 people who call"]);
  const one = order(solo, "9");
  assert.deepEqual([one.people, one.problem], [1, ""]);
  assert.match(one.total, /179\.00$/);
});

test("the number of people starts at everyone who calls now, and at least the fewest", () => {
  assert.deepEqual([startPeople(team, 1), startPeople(team, 7), startPeople(solo, 7)], [3, 7, 1]);
  assert.match(seatWarning(1, 5), /^5 people use a seat now and this covers 1\./);
  assert.equal(seatWarning(5, 5), "");
});

test("coming back from the payment page says one of three things, and nothing else is read from the address", () => {
  assert.deepEqual(["?checkout=done", "?checkout=cancelled", "?checkout=changed", "?checkout=free", "?x=1", ""].map(cameBack), ["done", "cancelled", "changed", "", "", ""]);
});

test("the plan card says how many calling minutes were used, of those the plan comes with", () => {
  assert.equal(minutesWords({ minutes_allowed: 5000, minutes_used: 1250 }), "1,250 of 5,000 calling minutes used");
  assert.equal(minutesWords({ minutes_allowed: 5000 }), "0 of 5,000 calling minutes used", "the answer leaves out a zero");
  assert.equal(minutesWords({ minutes_used: 111 }), "111 calling minutes used", "a plan without a limit");
  assert.equal(minutesWords({}), "");
});

test("a plan that ended is paid here by who can, and asked for by everyone else", () => {
  const ended = { plan: "team", limited: true, payment_required: true };
  assert.equal(planWords(ended, true), "Needs paying");
  assert.equal(planWords(ended), "Ended: ask Caller Whale to renew it");
});

test("from every plan the owner can move to every bigger one, and to no smaller one", () => {
  const from = (plan, people) => upgrades([solo, duo, team, pro], { plan, people }).map(item => [item.key, item.people]);
  assert.deepEqual(from("solo", 1), [["duo", 2], ["team", 3], ["pro", 3]]);
  assert.deepEqual(from("duo", 2), [["team", 3], ["pro", 3]]);
  assert.deepEqual(from("team", 3), [["team", 4], ["pro", 3]]);
  assert.deepEqual(from("team", 5), [["team", 6]], "Pro covers fewer people than they have");
  assert.deepEqual(from("pro", 3), [["team", 7]], "a team of 7 is the first that costs more");
  assert.deepEqual(from("team", 1000), [], "a larger team is arranged with us");
  const more = upgrades([team], { plan: "team", people: 4 })[0];
  assert.equal(order(more, "4", true).problem, "Choose 5 people or more to upgrade.");
  assert.match(order(more, "6", true).total, /876\.00$/);
});

test("a seat is for someone who calls: whoever only manages is free without calls, on every plan", () => {
  const noCalls = { restrictions: ["call"] };
  for (const roles of [["owner"], ["admin"], ["manager"], ["admin", "manager"]]) assert.deepEqual([takesSeat({ roles }), takesSeat({ roles, ...noCalls })], [true, false], roles.join());
  for (const roles of [["solo"], ["caller"], ["closer"], ["researcher"], ["manager", "caller"], ["my-own-role"]]) assert.equal(takesSeat({ roles, ...noCalls }), true, roles.join());
  assert.equal(takesSeat({ roles: ["client"] }), false);
  assert.equal(takesSeat({ roles: ["caller"], suspended_at: 1 }), false);
});

test("an invitation left without a seat is named when the last one is taken", async () => {
  const { seatlessWords } = await import("../src/workspace-data.ts");
  const full = { status: "blocked", status_reason: "Every seat on this plan is taken." };
  assert.equal(seatlessWords([{ email: "a@x.co", status: "pending" }, { email: "b@x.co", status: "blocked", status_reason: "Every client place on this plan is taken." }]), "");
  assert.match(seatlessWords([{ email: "a@x.co", ...full }]), /the invitation to a@x\.co: add a seat or free one before it is accepted/);
  assert.match(seatlessWords([{ email: "a@x.co", ...full }, { email: "b@x.co", ...full }]), /2 waiting invitations: .* before they are accepted/);
});
