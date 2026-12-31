// The one order leads are called in, for the Calls queue, Auto dial and the Overview, and what a search by phone finds.
import assert from "node:assert/strict";
import { test } from "node:test";
import { autoDials, canBeCalled, inCallingOrder, nextToCall, queueGroup } from "../src/call-queue.ts";
import { ROLES, seedState } from "../src/data.ts";
import { textFinds } from "../src/search.ts";
import { localKey, nextStepOf } from "../src/next-step.ts";
import { handsOff, reducer } from "../src/model.ts";
import { operationFor } from "../src/remote/translate.ts";

const now = new Date();
const ago = hours => new Date(now.getTime() - hours * 3_600_000);
const key = localKey(now);
const phone = "+15125550101";
const called = (outcome, ...hours) => ({ phone, calls: hours.map(back => ({ outcome, at: localKey(ago(back)), startedAt: ago(back).getTime() })) });
const callback = hours => ({ phone, calls: [], callbackDate: localKey(ago(hours)).slice(0, 10), callback: localKey(ago(hours)).slice(11, 16) });

test("callbacks that are due come first, then people never called, then those called before, then callbacks still to come", () => {
  const leads = [
    { id: "later", ...callback(-30) }, { id: "yesterday", ...called("Voicemail", 24) }, { id: "last week", ...called("Voicemail", 170) },
    { id: "new", phone, calls: [] }, { id: "due", ...callback(1) }, { id: "overdue", ...callback(50) },
  ];
  assert.deepEqual(inCallingOrder(leads, key).map(lead => lead.id), ["overdue", "due", "new", "last week", "yesterday", "later"]);
  assert.equal(queueGroup(leads[0], key), "later");
});

test("Auto dial waits for a callback's time, and does not call anyone too often", () => {
  const dials = lead => autoDials(lead, now, key);
  assert.equal(dials({ phone, calls: [] }), true);
  assert.equal(dials(callback(1)), true);
  assert.equal(dials(callback(-2)), false);
  assert.equal(dials(called("Voicemail", 3)), false); // it comes back the next day
  assert.equal(dials(called("Voicemail", 25)), true);
  assert.equal(dials(called("Not interested", 24 * 30)), false);
  assert.equal(dials(called("Not interested", 24 * 91)), true);
  assert.equal(dials(called("Transfer", 24 * 300)), false);
  assert.equal(dials(called("No answer", 3)), false); // an outcome of another kind: four hours apart, twice in a day
  assert.equal(dials(called("No answer", 5)), true);
  assert.equal(dials(called("No answer", 12, 5)), false);
  assert.equal(dials(called("Wrong number", 5)), true); // the number was corrected since, or it could not be called at all
});

test("the Overview offers who the queue starts with, never a number that is wrong", () => {
  const wrong = { id: "wrong", ...callback(1), verdict: "Wrong number" };
  const fresh = { id: "new", phone, calls: [] };
  const beyond = { id: "beyond this device", ...callback(5) };
  assert.equal(canBeCalled(wrong), false);
  assert.equal(nextToCall([wrong, { id: "no phone", calls: [] }, { id: "later", ...callback(-5) }, fresh]).id, "new");
  assert.equal(nextToCall([wrong, fresh], beyond).id, "beyond this device");
  assert.equal(nextToCall([wrong]), undefined);
});

test("a phone is found however it is typed or kept", () => {
  for (const kept of ["+18135550100", "8135550100", "(813) 555-0100"])
    for (const typed of ["(813) 555-0100", "813-555-0100", "+1 813 555 0100", "5550100", "18135550100"]) assert.equal(textFinds(typed, ["Pat Oak"], kept), true, typed + " in " + kept);
  assert.equal(textFinds("(813) 555-0199", ["Pat Oak"], "+18135550100"), false);
  assert.equal(textFinds("oak", ["Pat Oak", undefined], undefined), true);
  assert.equal(textFinds("8135550100", ["Pat Oak"], false), false); // a client is not told whose phone it is
});

test("someone working alone has nobody to hand a lead to", () => {
  assert.equal(ROLES.solo.pages.includes("handoffs"), false);
  assert.equal(handsOff({ ...seedState(), role: "solo" }), false);
  assert.equal(handsOff({ ...seedState(), role: "owner" }), true);
  assert.equal(nextStepOf({ id: "a", stage: "Qualified" }, [], now, [], true).title, "Start the deal");
});

test("a lead's details are corrected: only what was changed is sent, with what it was", () => {
  const state = { ...seedState(), role: "owner" };
  const lead = { ...state.leads[0], name: "No name", address: "Address not supplied", phone: "5125550101", verdict: "Wrong number", value: 0 };
  const before = { ...state, leads: [lead, ...state.leads.slice(1)] };
  const change = { name: "Pat Oak", address: "12 Oak St", zip: "78701", phone: "(512) 555-0102", value: 250000 };
  const sent = operationFor({ type: "UPDATE_LEAD", id: lead.id, change }, before, {});
  assert.equal(sent.kind, "lead.update");
  assert.deepEqual(sent.payload.changes, { name: "Pat Oak", phone: "(512) 555-0102", address: "12 Oak St", postal_code: "78701", value_amount: 250000 });
  assert.deepEqual(sent.payload.base, { name: "", phone: "5125550101", address: "", postal_code: String(lead.zip || ""), value_amount: null });
  const after = reducer(before, { type: "UPDATE_LEAD", id: lead.id, change });
  const now = after.leads.find(item => item.id === lead.id);
  assert.deepEqual([now.name, now.phone, now.verdict], ["Pat Oak", "(512) 555-0102", "Unverified"]);
  assert.match(after.activities[0].text, /details$/);
  // The same number written another way is no new number.
  const same = reducer(before, { type: "UPDATE_LEAD", id: lead.id, change: { phone: "(512) 555-0101" } });
  assert.equal(same.leads.find(item => item.id === lead.id).verdict, "Wrong number");
});
