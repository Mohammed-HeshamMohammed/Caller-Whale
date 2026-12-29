import assert from "node:assert/strict";
import test from "node:test";
import { callsDone, callWords, canSearch, changeSearch, dueWords, eventWords, foundWords, movedWords, moveWords, NO_SEARCH, numbersIncluded, numbersLeft, numberState, numbersToBuy, orderEnded, numberPrice, orderTotal, paidWords, phoneWords, searchQuery, searchWords, tidyMoveCode, US_STATES, usedBy, usedByAsk } from "@callerwhale/phone-numbers";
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
  assert.equal(numberPrice({ upfront_cost: "1.00000", monthly_cost: "2.00000" }), "$1.00 once, $2.00 a month");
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

test("a lock is said before a hold, with its reason, and who uses a number survives its menu", () => {
  const number = { phone_number: "+15125550100", assigned_to: null, team_id: null, calls_today: 0, daily_limit: 100, health: "good", held: true, locked: true, lock_reason: "Spam complaints" };
  assert.deepEqual(numberState(number), { words: "Locked by Caller Whale: Spam complaints", look: true });
  assert.equal(numberState({ ...number, locked: false }).words, "On hold");
  for (const [assigned_to, team_id] of [["p1", ""], ["", "t1"], ["", ""]]) assert.deepEqual(usedByAsk(usedBy({ ...number, assigned_to, team_id })), { assigned_to, team_id });
  assert.equal(eventWords({ at: "", phone_number: "+15125550100", action: "locked", staff: "Caller Whale", note: "Spam complaints" }), "(512) 555-0100 locked by Caller Whale: Spam complaints");
});

test("an agency can take what is left of its plan, nothing when staff stopped it or the plan is not known", () => {
  assert.equal(numbersLeft({ included: 5 }, 2), 3);
  assert.equal(numbersLeft({ included: 5 }, 9), 0);
  for (const none of [undefined, { unavailable: true }, { stopped: true, reason: "Spam", included: 5 }]) assert.equal(numbersLeft(none, 0), 0);
});

test("an order that missed some says which, and one that got all says nothing", () => {
  const order = { id: "o", state: "done", phone_numbers: ["+15125550100", "+15125550101"], missed: [], expires_at: null };
  assert.equal(orderEnded(order), "");
  assert.equal(orderEnded(null), "");
  assert.match(orderEnded({ ...order, missed: ["+15125550101"] }), /^\(512\) 555-0101 was gone/);
  assert.match(orderEnded({ ...order, state: "failed", missed: order.phone_numbers }), /Nothing was taken/);
  assert.equal(orderEnded({ ...order, state: "buying" }), "");
});

test("numbers past the plan can be bought only while a provider is open and nothing is unfinished", () => {
  const paid = { open: true, price_minor: 300, currency: "USD", places: 2, most: 25, status: "active", order: null };
  assert.equal(numbersToBuy({ included: 5, paid }), 23);
  assert.equal(numbersToBuy({ included: 5 }), 0);
  assert.equal(numbersToBuy({ stopped: true, paid }), 0);
  assert.equal(numbersToBuy({ paid: { ...paid, open: false } }), 0);
  assert.equal(numbersToBuy({ paid: { ...paid, status: "past_due" } }), 0);
  assert.equal(numbersToBuy({ paid: { ...paid, order: { state: "choosing" } } }), 0);
  assert.equal(numbersToBuy({ paid: { ...paid, order: { state: "refunded" } } }), 23);
  assert.equal(numbersLeft({ included: 5, free: 7, paid }, 6), 1);
  assert.match(paidWords({ ...paid, order: { state: "choosing", unused: 1, choose_until: null } }), /^1 number you paid for was gone.*Pick another at no extra cost, or the money/);
  assert.match(paidWords({ ...paid, order: { state: "refunded", refund_minor: 330 } }), /^\$3\.30 went back/);
  assert.equal(paidWords(paid), "");
});

test("the owner is told when numbers stop, when they leave, and that a month was not paid", () => {
  const due = { how_many: 2, stops_at: "2027-01-05T12:00:00Z", leaves_at: "2027-02-04T12:00:00Z", pay_for: 2, now_minor: 600 };
  assert.equal(dueWords(undefined), "");
  assert.equal(dueWords({ included: 5, paid: { status: "active" } }), "");
  assert.match(dueWords({ paid: { status: "past_due" } }), /did not go through\.$/);
  assert.match(dueWords({ not_covered: due }, Date.parse("2027-01-01")), /^2 of your numbers will stop on January 5: .* cover them/);
  assert.match(dueWords({ paid: { status: "past_due" }, not_covered: { ...due, how_many: 1 } }, Date.parse("2027-01-06")), /did not go through\. 1 of your numbers stopped.* After February 4 it leaves/);
  const number = { phone_number: "+15125550100", calls_today: 0, daily_limit: 100 };
  assert.deepEqual(numberState({ ...number, unpaid: true, held: true }), { words: "Stopped: not paid for", look: true });
  assert.match(numberState({ ...number, held: true, ends_at: "2027-01-05T12:00:00Z" }).words, /^On hold\. Given back: leaves on January 5$/);
  assert.match(eventWords({ phone_number: "+15125550100", action: "unpaid", staff: "Caller Whale" }), /not paid for by Caller Whale$/);
});

test("a number that moves to another agency says so, and so do both histories", () => {
  const number = { phone_number: "+15125550100", calls_today: 0, daily_limit: 100, move_code_until: "2027-01-05T12:00:00Z" };
  assert.equal(moveWords(number), "Its moving code works until January 5");
  assert.equal(moveWords({ ...number, move_code_until: null }), "");
  assert.equal(moveWords({ ...number, moving: true }), "", "it was taken: there is no code any more");
  assert.deepEqual(numberState({ ...number, moving: true, held: true }), { words: "On its way to another agency", look: false });
  const moved = { phone_number: "+15125550100", from: "Oak Homes" };
  assert.match(movedWords({ ...moved, arrived: true }), /^\(512\) 555-0100 is yours now, from Oak Homes\./);
  assert.match(movedWords({ ...moved, arrived: false }), /on its way from Oak Homes.*by itself\.$/);
  for (const [action, words] of [["moving", "given a code to move to another agency"], ["not_moving", "kept here after all"], ["moved_out", "moved to another agency"], ["moved_in", "moved here from another agency"]])
    assert.equal(eventWords({ phone_number: "+15125550100", action, staff: "Sara" }), `(512) 555-0100 ${words} by Sara`);
});

test("a number's calls are said in words", () => {
  const call = { id: "1", at: "2026-12-29T10:00:00Z", direction: "outgoing", user_id: "u", other: "••• 0001", result: "answered", seconds: 125 };
  assert.equal(callWords(call), "Answered · 2:05");
  assert.equal(callWords({ ...call, result: "missed", seconds: 0 }), "Missed");
  assert.equal(callWords({ ...call, result: "live", seconds: 0 }), "On now");
  const done = { days: 30, out: 1204, in: 1, answered: 300, minutes: 1, calls: [], more: false };
  assert.equal(callsDone(done), "Last 30 days: 1,204 calls made, 1 came in, 300 answered, 1 minute talked.");
  assert.equal(callsDone({ ...done, out: 0, in: 0 }), "No calls in the last 30 days.");
});

test("a moving code can be typed or pasted in any way", () => {
  for (const typed of ["abcde23456", "ABCDE-23456", " abcde 23456 ", "ABCDE–23456", "ABCDE-23456-7"]) assert.equal(tidyMoveCode(typed), "ABCDE-23456");
  assert.equal(tidyMoveCode("abc"), "ABC");
  assert.equal(tidyMoveCode("abcde-"), "ABCDE");
});

test("a search asks for what was typed, and only when it can be answered", () => {
  const search = change => changeSearch(NO_SEARCH, change);
  for (const [change, can] of [[{}, false], [{ where: "ends" }, false], [{ area: "51" }, false], [{ area: "512" }, true], [{ city: "A" }, false], [{ city: "Austin" }, true], [{ state: "TX" }, true], [{ digits: "7" }, false], [{ digits: "77" }, true], [{ city: "Austin", area: "5" }, false]])
    assert.equal(canSearch(search(change)), can, JSON.stringify(change));
  assert.equal(searchQuery(search({ area: "(512)", city: " New York ", state: "NY", digits: "7-7", where: "ends" })), "area_code=512&city=New+York&state=NY&digits=77&where=ends");
  assert.equal(searchQuery(search({ state: "TX", where: "ends" })), "state=TX", "where means nothing without digits");
  assert.equal(search({ digits: "512 555 0100 99" }).digits, "5125550100");
  assert.equal(changeSearch(search({ digits: "5125550100" }), { area: "512" }).digits, "5125550", "7 digits come after an area code");
});

test("what was looked for is said in words", () => {
  const words = change => searchWords(changeSearch(NO_SEARCH, change));
  assert.equal(words({ area: "512" }), "with area code 512");
  assert.equal(words({ city: "Austin", state: "TX", area: "512", digits: "77", where: "ends" }), "in Austin, TX with area code 512, ending in 77");
  assert.equal(words({ state: "TX", digits: "77" }), "in Texas, with 77");
  assert.equal(words({ digits: "77", where: "starts" }), "starting with 77");
  assert.equal(words({ area: "512", digits: "77", where: "starts" }), "with area code 512, then 77");
  assert.equal(foundWords({ ...NO_SEARCH, area: "512" }, 3, false), "");
  assert.match(foundWords({ ...NO_SEARCH, area: "512" }, 3, true), /^No numbers with area code 512 right now\. These come close:$/);
  assert.match(foundWords({ ...NO_SEARCH, area: "512" }, 0, false), /nothing close/);
  assert.equal(US_STATES.length, 51);
  assert.ok(US_STATES.every(([code, name]) => /^[A-Z]{2}$/.test(code) && name.length > 3));
});
