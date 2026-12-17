import assert from "node:assert/strict";
import { test } from "node:test";
import { endPassed, nowIn, shiftEnd } from "../src/status-time.ts";

test("the time now is read in the shift's own time zone", () => {
  const at = new Date("2026-12-14T22:30:00Z"); // a Monday
  assert.deepEqual(nowIn("America/New_York", at), { day: "mon", minutes: 17 * 60 + 30 });
  assert.deepEqual(nowIn("Europe/Paris", at), { day: "mon", minutes: 23 * 60 + 30 });
});

test("a shift ends at its last time plus its grace minutes", () => {
  const schedule = { days: { mon: ["09:00", "17:00"] }, grace_minutes: 10 };
  assert.equal(shiftEnd(schedule, "mon"), 17 * 60 + 10);
  assert.equal(shiftEnd(schedule, "tue"), null);
  assert.equal(shiftEnd(null, "mon"), null);
});

test("Off comes only as the end passes, so someone working late is not sent Off again", () => {
  const end = 17 * 60;
  assert.equal(endPassed({ day: "mon", minutes: end - 1 }, { day: "mon", minutes: end }, end), true);
  assert.equal(endPassed({ day: "mon", minutes: end + 5 }, { day: "mon", minutes: end + 6 }, end), false);
  assert.equal(endPassed(null, { day: "mon", minutes: end }, end), false);
  assert.equal(endPassed({ day: "sun", minutes: end - 1 }, { day: "mon", minutes: end }, end), false);
  assert.equal(endPassed({ day: "mon", minutes: end - 1 }, { day: "mon", minutes: end }, null), false);
});
