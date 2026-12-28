import assert from "node:assert/strict";
import test from "node:test";
import { dialerClient, toDialerOutcome } from "../src/remote/dialer.ts";
import { setWorkspaceTimeZone } from "../src/data.ts";

function recorder(answer = { id: "call-1" }) {
  const sent = [];
  const send = async (method, path, body, options) => {
    sent.push({ method, path, body, base: options?.base });
    return answer;
  };
  return { sent, client: dialerClient(send, () => "https://dialer.example") };
}

test("outcomes the dialer does not take are left to the carrier", () => {
  assert.equal(toDialerOutcome("Callback"), "Callback");
  assert.equal(toDialerOutcome("Do not call"), "Do not call");
  assert.equal(toDialerOutcome("Transfer"), "Transfer");
  // TEL-15 review: every outcome both sides offer goes as chosen; "Wrong person" used to be logged as Reached.
  assert.equal(toDialerOutcome("Wrong person"), "Wrong person");
  assert.equal(toDialerOutcome("Reached"), "Reached");
  assert.equal(toDialerOutcome("Voicemail"), "auto");
  assert.equal(toDialerOutcome("Not available"), "auto");
});

test("placing a call sends only the lead, never a phone number", async () => {
  const { sent, client } = recorder();
  await client.place("lead-1");
  assert.deepEqual(sent[0], { method: "POST", path: "/api/v1/calls", body: { lead_id: "lead-1" }, base: "https://dialer.example" });
});

test("placing a call may wait for a free phone line, longer than other requests", async () => {
  const timeouts = [];
  const client = dialerClient(async (method, path, body, options) => { timeouts.push(options.timeout); return {}; }, () => "https://dialer.example");
  await client.place("lead-1");
  await client.placeNumber("+15125550123");
  await client.get("call-1");
  assert.deepEqual(timeouts, [30000, 30000, undefined]);
});

test("following and hanging up use the dialer's call id", async () => {
  const { sent, client } = recorder();
  await client.get("call-1");
  await client.hangup("call-1");
  assert.deepEqual(sent.map(item => item.method + " " + item.path), ["GET /api/v1/calls/call-1", "POST /api/v1/calls/call-1/hangup"]);
});

test("a callback is the workspace's wall-clock time sent as RFC 3339, and do-not-call goes on the agency's list", async () => {
  const { sent, client } = recorder();
  // 15:00 in New York is 20:00 UTC in November, whatever zone the caller's own computer is in.
  setWorkspaceTimeZone("America/New_York");
  await client.wrapUp("call-1", { outcome: "Callback", callbackAt: "2026-11-28T15:00", notes: "After work" });
  setWorkspaceTimeZone();
  assert.equal(sent[0].path, "/api/v1/calls/call-1/disposition");
  assert.deepEqual(sent[0].body, { outcome: "Callback", callback_at: "2026-11-28T20:00:00.000Z", notes: "After work", dnc_kind: "" });
  await client.wrapUp("call-1", { outcome: "Do not call" });
  assert.equal(sent[1].body.dnc_kind, "agency");
  assert.equal(sent[1].body.callback_at, "");
});

test("a typed number is sent as a number, and the dial pad's switch says who it is for", async () => {
  const { sent, client } = recorder();
  await client.placeNumber("+20 10 1234 5678");
  await client.dialPad();
  await client.setDialPad("team", true, "team-1");
  assert.deepEqual(sent.map(item => [item.method, item.path, item.body]), [
    ["POST", "/api/v1/calls", { phone: "+20 10 1234 5678" }],
    ["GET", "/api/v1/calls/dial-pad", undefined],
    ["PUT", "/api/v1/calls/dial-pad", { for: "team", team_id: "team-1", on: true }],
  ]);
});

test("the calls to typed numbers are read from the dialer, and an answer without any is an empty list", async () => {
  const { sent, client } = recorder({ calls: [{ id: "s1" }] });
  assert.deepEqual(await client.typedCalls(), [{ id: "s1" }]);
  assert.deepEqual(sent[0], { method: "GET", path: "/api/v1/calls/typed", body: undefined, base: "https://dialer.example" });
  assert.deepEqual(await recorder({}).client.typedCalls(), []);
});
