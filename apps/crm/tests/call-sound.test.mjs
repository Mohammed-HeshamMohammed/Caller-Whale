import assert from "node:assert/strict";
import { afterEach, beforeEach, test } from "node:test";
import { checkMicrophone, chooseMic, chosenMic, loudness, startRinging, unansweredReason } from "../src/callSound.ts";

const failed = name => Object.assign(new Error(name), { name });

beforeEach(() => {
  const kept = new Map();
  globalThis.window = { localStorage: { getItem: key => kept.get(key) ?? null, setItem: (key, value) => kept.set(key, value), removeItem: key => kept.delete(key) } };
});
afterEach(() => {
  delete globalThis.window;
});

function microphone(answer) {
  const log = { asked: [], stopped: 0 };
  const getUserMedia = async wanted => {
    log.asked.push(wanted.audio);
    const error = answer(wanted.audio);
    if (error) throw error;
    return { getTracks: () => [{ stop: () => { log.stopped += 1; } }] };
  };
  return { devices: { getUserMedia }, log };
}

test("the microphone is opened for the check and closed again", async () => {
  const { devices, log } = microphone(() => null);
  assert.equal(await checkMicrophone(devices), "");
  assert.deepEqual(log.asked, [true]);
  assert.equal(log.stopped, 1);
});

test("a blocked, missing or busy microphone is said in words with what to do", async () => {
  for (const [name, words] of [["NotAllowedError", /blocked.*Allow it/], ["NotFoundError", /No microphone.*Plug one in/], ["NotReadableError", /did not start.*Close other apps/], ["Odd", /could not be checked/]]) {
    assert.match(await checkMicrophone(microphone(() => failed(name)).devices), words);
  }
  assert.match(await checkMicrophone(undefined), /No microphone/);
});

test("the chosen microphone is used, and the computer's usual one once it is unplugged", async () => {
  chooseMic("headset");
  const { devices, log } = microphone(audio => (audio === true ? null : failed("OverconstrainedError")));
  assert.equal(await checkMicrophone(devices), "");
  assert.deepEqual(log.asked, [{ deviceId: { exact: "headset" } }, true]);
  assert.equal(chosenMic(), "");
  chooseMic("headset");
  assert.match(await checkMicrophone(microphone(() => failed("NotAllowedError")).devices), /blocked/);
  assert.equal(chosenMic(), "headset", "a blocked one is still the choice");
});

test("it rings two seconds on and four off, and stops when told", () => {
  const plan = [];
  let closed = 0;
  const tones = [];
  const context = {
    currentTime: 0,
    destination: {},
    createGain: () => ({ connect: () => {}, gain: { value: 1, setValueAtTime: (value, at) => plan.push([at, value]), linearRampToValueAtTime: (value, at) => plan.push([at, value]) } }),
    createOscillator: () => {
      const tone = { frequency: { value: 0 }, connect: () => {}, start: () => {} };
      tones.push(tone);
      return tone;
    },
    close: async () => { closed += 1; },
  };
  const stop = startRinging(2, context);
  assert.deepEqual(tones.map(tone => tone.frequency.value), [440, 480]);
  const silentFrom = plan.filter(([, value]) => value === 0).map(([at]) => Math.round(at - 0.05));
  assert.deepEqual(silentFrom, [0, 2, 6, 8]);
  stop();
  stop();
  assert.equal(closed, 1);
  assert.doesNotThrow(startRinging(1, null), "a browser without sound still calls");
});

test("the bar is empty in silence and full when someone talks close", () => {
  assert.equal(loudness(new Float32Array(1024)), 0);
  assert.equal(loudness(new Float32Array(1024).fill(0.5)), 1);
  const quiet = loudness(new Float32Array(1024).fill(0.01));
  assert.ok(quiet > 0.3 && quiet < 0.5, String(quiet));
});

test("the carrier's reasons for a call nobody answered are said in words", () => {
  assert.equal(unansweredReason("user_busy", "480", 10.9), "Their line was busy, or they declined the call.");
  for (const seconds of [2.4, 6.3]) assert.match(unansweredReason("user_busy", "486", seconds), /ended at once.*the phone company could not reach their phone/);
  assert.equal(unansweredReason("user_busy", "486", NaN), unansweredReason("user_busy"), "a call without times says nothing about how soon");
  assert.equal(unansweredReason("timeout"), "Nobody answered.");
  assert.equal(unansweredReason("unallocated_number"), "This number is not in service.");
  assert.equal(unansweredReason(""), "The call did not get through.");
  assert.match(unansweredReason("call_rejected", "403"), /their phone did not ring/);
  assert.match(unansweredReason("call_rejected", "603"), /declined/);
});
