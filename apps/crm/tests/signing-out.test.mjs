// Signing out: the person's working time ends with them, and nothing of theirs is left for whoever signs in next on the same computer.
import assert from "node:assert/strict";
import { test } from "node:test";

const kept = new Map();
const store = new Proxy({
  getItem: key => kept.get(key) ?? null,
  setItem: (key, value) => void kept.set(key, String(value)),
  removeItem: key => void kept.delete(key),
}, { ownKeys: () => [...kept.keys()], getOwnPropertyDescriptor: () => ({ enumerable: true, configurable: true }) });
globalThis.window ??= {};
globalThis.window.localStorage = store;
globalThis.localStorage = store;
const { goOff, phoneApi, setPhoneState, setStatus, startPhone, phoneState, stopPhone } = await import("../src/remote/phone.ts");
const { captionsFor, getCallSession, setCallSession } = await import("../src/callSession.ts");
const { clearDrafts, loadDraft, saveDraft } = await import("../src/handoff-draft.ts");
phoneApi.connected = () => true;

test("somebody who is working goes Off, and somebody who is Off is left alone", async () => {
  const sent = [];
  phoneApi.setStatus = async status => void sent.push(status);
  phoneApi.status = async () => ({ mine: { status: "available" }, people: [] });
  phoneApi.token = async () => ({ simulated: true });
  await startPhone();
  assert.equal(phoneState().status, "available");
  await goOff();
  stopPhone();
  assert.deepEqual(sent, ["off"]);
  await setStatus("off");
  await goOff();
  assert.deepEqual(sent, ["off", "off"]);
  stopPhone();
  // Before the phone service has said anything, "off" is only the value the page starts with: it is asked.
  await goOff();
  assert.deepEqual(sent, ["off", "off", "off"]);
  phoneApi.setStatus = async () => { throw new Error("offline"); };
  await goOff(); // never keeps anybody signed in
  setPhoneState({ status: "off" });
});

test("somebody who makes no calls has a status and no browser phone", async () => {
  let asked = 0;
  phoneApi.status = async () => ({ mine: { status: "meeting" }, people: [] });
  phoneApi.token = async () => { asked += 1; throw new Error("not allowed"); };
  phoneApi.setStatus = async () => undefined;
  await startPhone(false);
  await setStatus("available");
  assert.deepEqual([asked, phoneState().device, phoneState().status], [0, "off", "available"]);
  await startPhone(true);
  assert.deepEqual([asked, phoneState().device], [1, "error"]);
  stopPhone();
});

test("captions are each person's own", () => {
  captionsFor("adam");
  setCallSession({ captions: true, source: "mic" });
  captionsFor(""); // signed out
  assert.deepEqual([getCallSession().captions, getCallSession().source], [false, ""]);
  captionsFor("cleo");
  assert.equal(getCallSession().captions, false);
  captionsFor("adam");
  assert.equal(getCallSession().captions, true);
});

test("a saved handoff form is only its writer's, and signing out leaves none", () => {
  kept.set("callerwhale.other", "stays");
  kept.set("callerwhale.handoff-draft.lead-0", "{}"); // from before they were kept by person
  saveDraft("adam", "lead-1", { answers: { a: 1 }, extra: "", note: "Call after six" });
  assert.equal(loadDraft("adam", "lead-1").note, "Call after six");
  assert.equal(loadDraft("carla", "lead-1"), null);
  clearDrafts();
  assert.deepEqual([...kept.keys()].filter(key => key.includes("handoff-draft")), []);
  assert.equal(kept.get("callerwhale.other"), "stays");
});
