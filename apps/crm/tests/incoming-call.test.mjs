// A call that comes in: who calls is shown while it rings, and once taken it is a call like any other, with its outcome asked at the end.
import test from "node:test";
import assert from "node:assert/strict";
import { askWhoCalls, endIncoming, phoneApi, phoneState, tookIncoming, setPhoneState } from "../src/remote/phone.ts";

const nobody = { id: "", leadID: "", name: "", phone: "", to: "", answering: false };
const pat = { id: "call-1", lead_id: "lead-1", name: "Pat Seller", phone: "••• 0142", to: "+15125550100" };
const starts = incoming => setPhoneState({ incoming, call: null, wrapUp: null });

test("who calls is shown while it rings, and the call stays on screen once taken", async () => {
  starts(nobody);
  phoneApi.ringing = async () => pat;
  await askWhoCalls(1, 0);
  assert.equal(phoneState().incoming.name, "Pat Seller");
  tookIncoming();
  assert.equal(phoneState().incoming, null);
  const { call } = phoneState();
  assert.deepEqual([call.id, call.leadID, call.leadName, call.state, call.answered], ["call-1", "lead-1", "Pat Seller", "talking", true]);
  endIncoming();
  assert.equal(phoneState().call, null);
  assert.deepEqual(phoneState().wrapUp, { id: "call-1", leadName: "Pat Seller" });
});

test("a call picked up before the phone service said who it was gets its name while they talk", async () => {
  starts(nobody);
  let asked = 0;
  phoneApi.ringing = async () => {
    asked += 1;
    if (asked === 1) throw new Error("offline");
    if (asked === 2) return null;
    return { ...pat, lead_id: null, name: "" };
  };
  const asking = askWhoCalls(5, 0);
  tookIncoming();
  assert.equal(phoneState().call.leadName, "Unknown number");
  await asking;
  assert.equal(phoneState().call.id, "call-1");
  assert.equal(phoneState().call.leadName, "••• 0142");
});

test("a call that stopped ringing is not brought back, and a call they placed is left alone", async () => {
  starts(null);
  phoneApi.ringing = async () => pat;
  await askWhoCalls(1, 0);
  assert.equal(phoneState().incoming, null);
  const placed = { id: "own", leadID: "lead-2", leadName: "Sam", state: "talking", startedAt: 1, answered: true };
  setPhoneState({ call: placed });
  endIncoming();
  assert.equal(phoneState().call, placed);
  setPhoneState({ call: null });
});
