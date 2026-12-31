// Only the time somebody works is counted (D451): what is activity, when it stops, and what the phone service is told.
import assert from "node:assert/strict";
import { beforeEach, test } from "node:test";

const kept = new Map();
globalThis.window ??= {};
globalThis.window.localStorage = { getItem: key => kept.get(key) ?? null, setItem: (key, value) => void kept.set(key, String(value)), removeItem: key => void kept.delete(key) };
const { WORK_EVENTS, idleFor, stopsNow, worked } = await import("../src/work-clock.ts");
const { phoneApi, phoneState, setPhoneState, stillOpen, stopWorking } = await import("../src/remote/phone.ts");
const MINUTE = 60000;
const start = Date.UTC(2026, 11, 31, 9);

beforeEach(() => { kept.clear(); worked(start); });

test("a mouse that only passes over the page is not work", () => {
  assert(!WORK_EVENTS.some(name => /move|scroll/.test(name)));
});

test("time with nothing done is counted from the last thing done, in any tab", () => {
  assert.equal(idleFor(start + 4 * MINUTE), 4 * MINUTE);
  kept.set("callerwhale.full-crm.worked-at", String(start + 3 * MINUTE)); // another tab
  assert.equal(idleFor(start + 4 * MINUTE), MINUTE);
  worked(start + 4 * MINUTE);
  assert.equal(idleFor(start + 4 * MINUTE), 0);
  assert.equal(kept.get("callerwhale.full-crm.worked-at"), String(start + 4 * MINUTE));
  kept.set("callerwhale.full-crm.worked-at", String(start + 600 * MINUTE)); // a clock that was wrong
  assert.equal(idleFor(start + 9 * MINUTE), 0);
});

test("work stops after the agency's minutes, after an hour in a Meeting, and never by itself on Break, Off or at 0", () => {
  assert.equal(stopsNow("available", 5 * MINUTE - 1, 5), false);
  assert.equal(stopsNow("available", 5 * MINUTE, 5), true);
  assert.equal(stopsNow("available", 500 * MINUTE, 0), false);
  assert.equal(stopsNow("meeting", 59 * MINUTE, 5), false);
  assert.equal(stopsNow("meeting", 60 * MINUTE, 5), true);
  assert.equal(stopsNow("meeting", 60 * MINUTE, 90), false);
  for (const status of ["break", "off"]) assert.equal(stopsNow(status, 500 * MINUTE, 5), false);
});

test("the phone service is told, and its answer is what the page shows", async () => {
  const told = [];
  const since = "2026-12-31T09:00:00Z";
  phoneApi.setStatus = async (...asked) => { told.push(asked); return { status: "break", since }; };
  setPhoneState({ status: "available" });
  await stopWorking(5 * MINUTE + 400);
  assert.deepEqual(told, [["break", 300]]);
  assert.deepEqual([phoneState().status, phoneState().statusSince], ["break", start]);

  phoneApi.seen = async idle => { told.push(idle); return { status: "off", since }; };
  setPhoneState({ status: "available" });
  await stillOpen(90 * 1000);
  assert.deepEqual([told[1], phoneState().status], [90, "off"]); // sent Off while the page slept

  // On a call is still Taking calls, and a status chosen meanwhile is not undone.
  phoneApi.seen = async () => ({ status: "on_call", since });
  setPhoneState({ status: "available" });
  await stillOpen(0);
  assert.equal(phoneState().status, "available");
  phoneApi.seen = async () => { setPhoneState({ status: "meeting" }); return { status: "available", since }; };
  await stillOpen(0);
  assert.equal(phoneState().status, "meeting");
  setPhoneState({ status: "off" });
});
