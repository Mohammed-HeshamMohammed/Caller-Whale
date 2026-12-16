import assert from "node:assert/strict";
import test from "node:test";
import { barLines, captionsState, effectiveSource, lastId, micLines, newLines, shownLine, speakerName, withTranslations } from "../src/callCaptions.ts";
import { dialerClient } from "../src/remote/dialer.ts";

const answer = (captions, speaking = [], more = {}) => ({ captions, speaking, captions_on: true, captions_paused: false, language: "en", ...more });
const line = (id, speaker, text, confidence = 0.93) => ({ id, at: "2026-12-11T15:00:00Z", speaker, text, confidence });

test("the app asks the dialer only for the caption lines after the last one it has", async () => {
  const sent = [];
  const client = dialerClient(async (method, path, body, options) => {
    sent.push({ method, path, base: options?.base });
    return answer([]);
  }, () => "https://dialer.example");
  await client.captions("call-1");
  await client.captions("call-1", 42);
  assert.deepEqual(sent, [
    { method: "GET", path: "/api/v1/calls/call-1/captions", base: "https://dialer.example" },
    { method: "GET", path: "/api/v1/calls/call-1/captions?after=42", base: "https://dialer.example" },
  ]);
});

test("both sides are named, new lines are taken once and unsure ones are marked", () => {
  assert.equal(speakerName("agent", "Sarah Johnson"), "You");
  assert.equal(speakerName("lead", "Sarah Johnson"), "Sarah");
  assert.equal(speakerName("lead", ""), "Lead");

  const first = answer([line(1, "agent", "Hi Sarah"), line(2, "lead", "Hello?", 0.4)]);
  const fresh = newLines(first, 0);
  assert.deepEqual(fresh.map(l => l.id), [1, 2]);
  assert.equal(lastId(fresh, 0), 2);
  // An answer that repeats a line already seen adds nothing.
  assert.deepEqual(newLines(answer([line(2, "lead", "Hello?")]), 2), []);
  assert.equal(lastId([], 2), 2);

  const agent = shownLine(fresh[0], "Sarah Johnson");
  const lead = shownLine(fresh[1], "Sarah Johnson");
  assert.deepEqual([agent.who, agent.side, agent.unsure], ["You", "agent", false]);
  assert.deepEqual([lead.who, lead.side, lead.unsure], ["Sarah", "owner", true]);
  assert.equal(shownLine(line(3, "lead", "ok", null), "Sarah").unsure, false, "a line without a confidence is not called unsure");
});

test("the bar shows the last finished lines, then what is still being said", () => {
  const finished = [shownLine(line(1, "agent", "Hi Sarah"), "Sarah Johnson"), shownLine(line(2, "lead", "Hello?"), "Sarah Johnson")];
  const now = answer([], [{ at: "2026-12-11T15:00:01Z", speaker: "lead", text: "I was just" }]);
  const shown = barLines(finished, now, "Sarah Johnson");
  assert.deepEqual(
    shown.map(l => [l.who, l.text, l.live]),
    [
      ["Sarah", "Hello?", false],
      ["Sarah", "I was just", true],
    ],
  );
  assert.deepEqual(barLines(finished, answer([]), "Sarah Johnson").map(l => l.text), ["Hi Sarah", "Hello?"]);
});

test("a call says when its captions are off or paused", () => {
  assert.equal(captionsState(null), "");
  assert.equal(captionsState(answer([])), "");
  assert.equal(captionsState(answer([], [], { captions_on: false })), "off");
  assert.equal(captionsState(answer([], [], { captions_paused: true })), "paused");
});

test("a lead's line shows its translation once the dialer has it, even after the line itself was shown", () => {
  // The line came without a translation; the next answer has no new lines but brings it (AI-19).
  let finished = [shownLine(line(7, "lead", "Llámame mañana"), "Sarah"), shownLine(line(8, "agent", "Claro"), "Sarah")];
  assert.equal(finished[0].translation, undefined);
  finished = withTranslations(finished, answer([], [], { translate_to: "en", translations: [{ id: 7, translation: "Call me tomorrow" }] }));
  assert.equal(finished[0].translation, "Call me tomorrow");
  assert.equal(finished[0].translatedInto, "en");
  assert.equal(finished[1].translation, undefined, "the agent's own line is not translated");
  // A line that came with its translation keeps it, and an answer without translations changes nothing.
  assert.equal(shownLine({ ...line(9, "lead", "Sí"), translation: "Yes" }, "Sarah").translation, "Yes");
  assert.deepEqual(withTranslations(finished, answer([])), finished);
});

test("a placed call shows its own captions from the first ring, and the microphone only when someone turned it on", () => {
  const none = { source: "", active: false, mode: "demo", serverCallId: null };
  assert.equal(effectiveSource(none), "");
  assert.equal(effectiveSource({ ...none, source: "mic" }), "mic");
  assert.equal(effectiveSource({ source: "mic", active: true, mode: "dialer", serverCallId: null }), "call");
  // A practice call has nobody on the line, so it invents nothing.
  assert.equal(effectiveSource({ ...none, active: true }), "");
});

test("the microphone's last lines show, with what is still being said last", () => {
  const shown = { lines: [1, 2, 3].map(id => ({ id, track: "inbound", text: "line " + id, translation: id === 3 ? "linea 3" : "" })), live: { inbound: "and now" }, next: 4 };
  const lines = micLines(shown, "es");
  assert.deepEqual(lines.map(line => [line.turn, line.text, line.live, line.translation]), [["m3", "line 3", false, "linea 3"], ["live", "and now", true, undefined]]);
});
