import assert from "node:assert/strict";
import test from "node:test";
import { firstSteps, healthOf, toCsv } from "../src/staff-health.ts";
import { WORK_KINDS, dueWords, stepName } from "../src/staff-work.ts";

const now = 1_800_000_000, day = 86400;
const agency = { org_id: "a", name: "A", owner_last_active: now - day, members: 5, paused: false, unpaid_since: null, closed_at: null, plan: "solo", plan_status: "active", period_end: now + 90 * day, created_at: now - 200 * day };
const busy = { org_id: "a", has_leads: true, calls: 400, calls_before: 390, reached: 90, callers: 4, first_call: "2026-01-01T00:00:00Z", last_call: "2026-11-01T00:00:00Z" };

test("an agency that works is green, and nothing is wrong with it", () => {
  assert.deepEqual(healthOf(agency, busy, now), { score: 100, level: "green", why: [] });
  assert.equal(healthOf(agency, undefined, now).score, 100); // the CRM cannot be reached: nothing is made up about calls
});

test("an owner who is gone, calls that fell and an unpaid plan make it red, each with its reason", () => {
  const health = healthOf({ ...agency, owner_last_active: now - 40 * day, unpaid_since: now - day }, { ...busy, calls: 100 }, now);
  assert.equal(health.level, "red");
  assert.deepEqual(health.why, ["The owner was last here 40 days ago", "Calls fell from 390 to 100", "Unpaid"]);
  assert.equal(healthOf(agency, { ...busy, calls: 10, calls_before: 40 }, now).score, 100); // too few calls before to say they fell
});

test("the first steps are done in their own right", () => {
  assert.deepEqual(firstSteps({ ...agency, members: 1, plan_status: "trialing" }, { ...busy, first_call: null }).map(step => step.done), [true, false, true, false, false]);
});

test("a CSV value that would run as a formula is kept as text", () => {
  assert.equal(toCsv([["=1+1", "@x", "-5", "-cmd", "a,b", 'say "hi"', null, 7]]), `'=1+1,'@x,-5,'-cmd,"a,b","say ""hi""",,7`);
  assert.equal(toCsv([["  =1+1", "\t=1", "+1 (813) 555-0100", "+1+cmd|x"]]), `'  =1+1,'\t=1,+1 (813) 555-0100,'+1+cmd|x`);
});

test("every kind of staff work has steps and words, and a date says how late it is", () => {
  for (const kind of WORK_KINDS) assert.ok(kind.steps.length >= 2 && kind.name && kind.add, kind.key);
  assert.equal(new Set(WORK_KINDS.map(kind => kind.key)).size, WORK_KINDS.length);
  assert.equal(stepName("sign_in_blocked"), "Sign-in blocked");
  assert.deepEqual(dueWords(now - 2 * day - 5, now), { text: "2 days late", late: true });
  assert.deepEqual(dueWords(now + 3 * 3600, now), { text: "in 3 h", late: false });
  assert.deepEqual(dueWords(0, now), { text: "", late: false });
});
