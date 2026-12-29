// The Calls page's log: the server says how many calls there are and sends the latest, and the page lists the ones held here that match
// the same choices, incoming or outgoing, with a recording asked for by the dialer's id.
import test from "node:test";
import assert from "node:assert/strict";
import { callAgent, callDirection, callDuration, callPeriod, callTotals, matchingCalls, typedCallEntries } from "../src/callLog.ts";
import { leadFromServer } from "../src/remote/translate.ts";
import { SyncEngine } from "../src/remote/engine.ts";
import { MemoryVault } from "../src/remote/vault.ts";
import { dialerClient } from "../src/remote/dialer.ts";

const record = (id, lead, at, more = {}) => ({ id, lead_id: lead, agent_id: "u1", agent_label: "Maya Chen", phone: "+15125550102", outcome: "Reached", meaning: "reached", occurred_at: at, notes: "", details: {}, operation_id: "dialer-" + id, ...more });

test("a call from the server says its direction, how long they talked and what its recording is asked for by", () => {
  const lead = { id: "l1", name: "Pat", stage: "New", version: 1, property: {} };
  const calls = [
    record("in", "l1", "2026-12-10T12:00:00Z", { details: { direction: "incoming", talk_seconds: 65, answered: true, recording_url: "https://old.example/a.mp3" } }),
    record("missed", "l1", "2026-12-11T12:00:00Z", { outcome: "Missed call", meaning: "no_answer", details: { direction: "incoming", talk_seconds: 0, answered: false } }),
    record("hand", "l1", "2026-12-12T12:00:00Z", { agent_id: null, agent_label: "Imported Ivy" }),
  ];
  const [incoming, missed, hand] = leadFromServer(lead, { calls }).calls;
  assert.deepEqual([callDirection(incoming), callDuration(incoming), incoming.recordingId, callAgent(incoming)], ["incoming", "1:05", "dialer-in", "u1"]);
  assert.deepEqual([callDuration(missed), missed.recordingId], ["", ""]);
  assert.deepEqual([callDirection(hand), callAgent(hand)], ["", "Imported Ivy"], "nothing is made up for a call logged by hand");
});

test("calls with numbers that are not leads: incoming ones say so, and play by their own id", () => {
  const call = { user_id: "u1", phone: "+15125550123", started_at: "2026-12-28T10:00:00Z", answered_at: null, ended_at: "2026-12-28T10:00:30Z", ended_by_contact: true, outcome: "Missed call" };
  const [incoming, older] = typedCallEntries([{ ...call, id: "s1", direction: "incoming", recording_url: "https://old.example/b.mp3" }, { ...call, id: "s2" }]);
  assert.deepEqual([incoming.direction, incoming.recordingId, older.direction, older.recordingId], ["incoming", "s1", "outgoing", ""]);
});

test("the page's choices match the calls the server matches", () => {
  const at = iso => ({ at: iso });
  const list = [
    { id: "a", ...at("2026-12-10T12:00"), name: "Bob's lead", phone: "+15125550102", outcome: "Callback", notes: "Asked about the roof", agentId: "u1", direction: "outgoing" },
    { id: "b", ...at("2026-12-11T12:00"), name: "Other", phone: "••• 0199", outcome: "Reached", agent: "Imported Ivy", details: { direction: "incoming" } },
    { id: "c", ...at("2026-12-12T12:00"), name: "Other", phone: "", outcome: "Reached", agentId: "u2" },
  ];
  const ids = choice => matchingCalls(list, choice).map(call => call.id).join("");
  assert.equal(ids({}), "abc");
  assert.equal(ids({ from: new Date("2026-12-11T00:00").getTime(), to: new Date("2026-12-12T00:00").getTime() }), "b");
  assert.equal(ids({ outcome: "Reached" }), "bc");
  assert.equal(ids({ agent: "u1" }), "a");
  assert.equal(ids({ agent: "Imported Ivy" }), "b");
  assert.equal(ids({ direction: "incoming" }) + ids({ direction: "outgoing" }), "ba");
  assert.equal(ids({ term: "THE ROOF" }), "a");
  assert.equal(ids({ term: "(512) 555-0102" }), "a");
  assert.equal(ids({ term: "0199" }), "b");
  assert.equal(ids({ term: "undefined" }), "", "a call without notes is not found by the word");
});

test("periods are whole days of this device, the last one included", () => {
  const start = days => { const day = new Date(); day.setHours(0, 0, 0, 0); day.setDate(day.getDate() - days); return day.getTime(); };
  assert.deepEqual(callPeriod("all"), { from: 0, to: 0 });
  assert.deepEqual(callPeriod("today"), { from: start(0), to: 0 });
  assert.deepEqual(callPeriod("week"), { from: start(6), to: 0 });
  assert.deepEqual(callPeriod("month"), { from: start(29), to: 0 });
  assert.deepEqual(callPeriod("dates", "2026-12-01", "2026-12-31"), { from: new Date(2026, 11, 1).getTime(), to: new Date(2027, 0, 1).getTime() });
  assert.deepEqual(callPeriod("dates", "", ""), { from: 0, to: 0 });
  // The days the clocks change in some places have 23 or 25 hours.
  assert.equal(callPeriod("dates", "", "2026-11-01").to, new Date(2026, 10, 2).getTime());
});

test("the calls of leads this device does not hold arrive with those leads", async () => {
  const lead = id => ({ id, name: id, stage: "New", verdict: "Unverified", do_not_call: false, assignee_id: "u1", team_id: "t", project_id: "p", phone: "", email: "", version: 1, property: {} });
  const asked = [];
  const api = {
    snapshot: async () => ({ cursor: 1, access_revision: 1, leads_total: 5000, leads: [lead("held")], tasks: [], notes: [], calls: [], deals: [], handoffs: [] }),
    push: async () => ({ results: [] }),
    pull: async cursor => ({ cursor, changes: [], more: false, access_revision: 1 }),
    page: async key => (asked.push(key), { total: 1, sent: 1, outcomes: [], callers: [], records: { calls: [record("far", "beyond", "2026-12-10T12:00:00Z")], leads: [lead("beyond")] } }),
  };
  const engine = new SyncEngine({ vault: new MemoryVault(), api, socket: false });
  await engine.start({ organizationId: "o", directory: [], teams: [], projects: [] });
  await engine.sync();
  await engine.loadPage("calls", { direction: "incoming", q: "", rows: 200 });
  engine.stop();
  assert.deepEqual(asked, ["calls?direction=incoming&rows=200"]);
  assert.equal(engine.store.calls.far.lead_id, "beyond");
  assert.ok(engine.store.leads.beyond && engine.store.leads.held);
});

test("playing a recording asks the phone service for a link each time", async () => {
  const sent = [];
  const client = dialerClient(async (method, path) => (sent.push(method + " " + path), { url: "https://fresh.example/" + sent.length }), () => "https://phone.example");
  assert.equal(await client.recording("a b"), "https://fresh.example/1");
  assert.equal(await client.recording("a b"), "https://fresh.example/2");
  assert.deepEqual(sent, ["GET /api/v1/calls/a%20b/recording", "GET /api/v1/calls/a%20b/recording"]);
});

test("what a period's calls add up to: a missed call is not one made, and nobody talked in an unanswered one", () => {
  const calls = [
    { outcome: "Callback", details: { talk_seconds: 90, answered: true } },
    { outcome: "Reached", details: { talk_seconds: 30 } },
    { outcome: "No answer", details: { talk_seconds: 40, answered: false } },
    { outcome: "Missed call", details: { direction: "incoming" } },
  ];
  assert.deepEqual(callTotals(calls), { calls: 3, reached: 2, missed: 1, seconds: 120 });
  assert.deepEqual(callTotals([]), { calls: 0, reached: 0, missed: 0, seconds: 0 });
});
