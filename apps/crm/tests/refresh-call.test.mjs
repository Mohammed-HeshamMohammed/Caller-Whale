// Refreshing the page on a call: the call is still on, so the page finds it again and asks how it went at the end.
import assert from "node:assert/strict";
import { afterEach, test } from "node:test";

const kept = new Map();
globalThis.window ??= {};
globalThis.window.sessionStorage = { getItem: key => kept.get(key) ?? null, setItem: (key, value) => void kept.set(key, value), removeItem: key => void kept.delete(key) };

const { createCalling } = await import("../src/calling.ts");
const { clearCallOutcome, getCallSession, setCallSession } = await import("../src/callSession.ts");
const { backOnIncoming, phoneApi, phoneState, setPhoneState } = await import("../src/remote/phone.ts");

const KEY = "callerwhale.full-crm.call";
const lead = { id: "lead-1", name: "Sarah Johnson", phone: "••• 0001" };
const placed = { id: "call-1", lead_id: "lead-1", report_state: "live", initiated_at: "2026-12-29T15:00:00Z", answered_at: null, ended_at: null };

function made(get, more = {}) {
  const expected = [];
  let tick = null;
  const calling = createCalling({
    dialer: { place: async () => ({ id: "call-1" }), get, hangup: async () => ({}), wrapUp: async () => ({}) },
    hasDialer: () => true,
    every: (_ms, fn) => { tick = fn; return () => { tick = null; }; },
    real: { allowed: () => false, start: async () => {}, hangup: () => {} },
    browserPhone: { mute: () => {}, expect: on => void expected.push(on) },
    ...more,
  });
  return { calling, expected, poll: () => tick?.(), following: () => tick !== null };
}
// What a refresh leaves: the tab's storage, and an app that starts from nothing.
const refresh = () => { const id = kept.get(KEY); clearCallOutcome(); kept.set(KEY, id); };

afterEach(() => { clearCallOutcome(); kept.clear(); });

test("a call in progress is back with its lead and its clock, and is followed to its end", async () => {
  let now = placed;
  const { calling, expected, poll, following } = made(async () => now);
  await calling.start({ remote: {} }, lead);
  assert.equal(kept.get(KEY), "call-1");
  refresh();
  now = { ...placed, answered_at: "2026-12-29T15:00:05Z" };
  assert.equal(await calling.resume(async id => (id === "lead-1" ? lead : null)), true);
  const call = getCallSession();
  assert.deepEqual([call.active, call.lead.name, call.answeredAt, call.startedAt], [true, "Sarah Johnson", Date.parse("2026-12-29T15:00:05Z"), Date.parse("2026-12-29T15:00:00Z")]);
  assert.deepEqual(expected, [true], "an answered call is not waited for again, or someone else's ring would be picked up");
  now = { ...now, ended_at: "2026-12-29T15:01:00Z", hangup_source: "callee", report_state: "wrapup" };
  await poll();
  assert.equal(getCallSession().awaitingOutcome, true);
  assert.equal(following(), false);
  assert.deepEqual(await calling.wrapUp({ outcome: "Reached" }), { logHere: false });
  clearCallOutcome();
  assert.equal(kept.has(KEY), false);
});

test("one still ringing is picked up by this browser when the lead answers", async () => {
  const { calling, expected } = made(async () => placed);
  kept.set(KEY, "call-1");
  assert.equal(await calling.resume(async () => lead), true);
  assert.deepEqual(expected, [true]);
  assert.equal(getCallSession().answeredAt, null);
});

test("one that ended meanwhile still asks how it went, and one already logged is left alone", async () => {
  let now = { ...placed, answered_at: "2026-12-29T15:00:05Z", ended_at: "2026-12-29T15:01:00Z", report_state: "wrapup" };
  const { calling } = made(async () => now);
  kept.set(KEY, "call-1");
  assert.equal(await calling.resume(async () => lead), true);
  assert.deepEqual([getCallSession().active, getCallSession().awaitingOutcome], [false, true]);
  clearCallOutcome();
  kept.set(KEY, "call-1");
  now = { ...now, report_state: "reported" };
  assert.equal(await calling.resume(async () => lead), false);
  assert.equal(kept.has(KEY), false);
  assert.equal(getCallSession().awaitingOutcome, false);
});

test("a slow phone service is asked again, a call that is not theirs is forgotten, and without one nothing is asked", async () => {
  let asked = 0;
  const { calling } = made(async () => { asked += 1; if (asked < 3) throw Object.assign(new Error("away"), { status: 0 }); return placed; });
  assert.equal(await calling.resume(async () => lead, 0), false);
  assert.equal(asked, 0);
  kept.set(KEY, "call-1");
  assert.equal(await calling.resume(async () => lead, 0), true);
  clearCallOutcome();
  kept.set(KEY, "call-2");
  const other = made(async () => { throw Object.assign(new Error("No such call"), { status: 404 }); });
  assert.equal(await other.calling.resume(async () => lead, 0), false);
  assert.equal(kept.has(KEY), false);
});

test("a dialed number that is no lead comes back too", async () => {
  const { calling } = made(async () => ({ ...placed, lead_id: null, to: "+13055550199" }));
  kept.set(KEY, "call-1");
  assert.equal(await calling.resume(async () => assert.fail("there is no lead to look for")), true);
  assert.deepEqual([getCallSession().lead.adHoc, getCallSession().lead.phone], [true, "+13055550199"]);
  setCallSession({ serverCallId: null });
});

test("an incoming call they had taken is back on screen; one that only rings, or none, is not", async () => {
  setPhoneState({ incoming: null, call: null, wrapUp: null });
  const pat = { id: "in-1", lead_id: "lead-1", name: "Pat Seller", phone: "••• 0142", to: "+15125550100", answered_at: null };
  for (const answer of [null, pat]) {
    phoneApi.ringing = async () => answer;
    await backOnIncoming();
    assert.equal(phoneState().call, null);
  }
  phoneApi.ringing = async () => ({ ...pat, answered_at: "2026-12-29T15:00:05Z" });
  await backOnIncoming();
  const { call } = phoneState();
  assert.deepEqual([call.id, call.leadName, call.startedAt, call.incoming], ["in-1", "Pat Seller", Date.parse("2026-12-29T15:00:05Z"), true]);
  setPhoneState({ call: null });
});
