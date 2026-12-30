// What the first agency run on the live site showed (30 Dec 2026): hidden numbers, one clock for the workspace, and calling again.
import assert from "node:assert/strict";
import { afterEach, test } from "node:test";
import { avatarSources } from "../src/avatars.ts";
import { daysAfter, setClock, setWorkspaceTimeZone, shownAt, wallParts } from "../src/data.ts";
import { callAgainTarget } from "../src/dialer.ts";
import { phoneShown } from "../src/phone.ts";
import { leadFromServer, operationFor } from "../src/remote/translate.ts";

afterEach(() => {
  setClock();
  setWorkspaceTimeZone();
});

test("a moment is shown by the workspace's clock, wherever the device is", () => {
  const at = "2026-10-16T19:12:00Z";
  setWorkspaceTimeZone("America/New_York");
  assert.deepEqual(wallParts(at), ["2026-10-16", "15:12"]);
  assert.match(shownAt(at, { hour: "numeric", minute: "2-digit" }, "en-US"), /^3:12\sPM$/);
  setWorkspaceTimeZone("Africa/Cairo");
  assert.deepEqual(wallParts(at), ["2026-10-16", "22:12"]);
  // Midnight belongs to the new day, and is written 00, never 24.
  assert.deepEqual(wallParts("2026-10-16T21:00:00Z"), ["2026-10-17", "00:00"]);
  assert.equal(daysAfter("2026-12-30", 30), "2027-01-29");
});

test("a call-back written for 10:00 is 10:00 in the workspace, and is sent back as the same moment", () => {
  setWorkspaceTimeZone("America/New_York");
  const lead = leadFromServer({ id: "l1", name: "Ben Bluedoor", stage: "New", next_action_at: "2027-01-04T15:00:00Z" });
  assert.deepEqual([lead.callbackDate, lead.callback], ["2027-01-04", "10:00"]);
  const sent = operationFor({ type: "UPDATE_LEAD", id: "l1", change: { callback: "11:30" } }, { leads: [lead], online: true }, {});
  assert.equal(new Date(sent.payload.changes.next_action_at).toISOString(), "2027-01-04T16:30:00.000Z");
});

test("whether agents see the number goes with the lead, both ways", () => {
  for (const [stored, shown] of [[true, true], [false, false], [null, null]]) {
    assert.equal(leadFromServer({ id: "l1", name: "Ben", stage: "New", show_number: stored }).showNumber ?? null, shown);
  }
  const sent = operationFor({ type: "UPDATE_LEAD", id: "l1", change: { showNumber: false } }, { leads: [{ id: "l1" }], online: true }, {});
  assert.equal(sent.payload.changes.show_number, false);
});

const state = (lead, capabilities = ["edit", "call"]) => ({
  role: "Caller",
  settings: {},
  leads: [{ id: "l1", name: "Ben", phone: "••• 0121", stage: "New", assignee: "Adam Agent", ...lead }],
  deals: [], tasks: [], handoffs: [],
  remote: { user: { name: "Adam Agent" }, capabilities, roles: ["caller"], people: [] },
});

test("Call again works on a lead whose number is hidden: the lead is called, not the dots", () => {
  const call = { leadId: "l1", phone: "••• 0121" };
  assert.equal(callAgainTarget(state(), call).lead?.id, "l1");
  for (const refused of [{ verdict: "Do not call" }, { verdict: "Wrong number" }, { stage: "Closed" }, { phone: "" }]) {
    assert.ok(callAgainTarget(state(refused), call).error, JSON.stringify(refused));
  }
  assert.ok(callAgainTarget(state({}, ["edit"]), call).error, "somebody who may not call");
  assert.ok(callAgainTarget({ ...state(), leads: [] }, call).error, "a hidden number of a lead they no longer see");
});

test("a whole number is written the way it is read out, a hidden one stays hidden", () => {
  assert.equal(phoneShown("8135550100"), "(813) 555-0100");
  assert.equal(phoneShown("+18135550100"), "(813) 555-0100");
  for (const kept of ["••• 0121", "+20 100 123 4567", "", "ask at reception"]) assert.equal(phoneShown(kept), kept);
});

test("nobody has no face", () => {
  assert.equal(avatarSources("", "Unassigned").length, 1);
  assert.notDeepEqual(avatarSources("", "Unassigned"), avatarSources("", "Adam Agent"));
});
