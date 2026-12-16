import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { downsample, emptyShown, l16Base64, mediaMessage, sampleCall, sideName, startMessage, takeLine } from "../src/tryCaptions.ts";
import { dialerClient } from "../src/remote/dialer.ts";

const caption = (track, text, final, translation) => JSON.stringify({ event: "caption", call_id: "try-1", track, text, final, translation });

test("trying captions asks the dialer for a practice address in the language picked", async () => {
  const sent = [];
  const client = dialerClient(async (method, path, body) => {
    sent.push({ method, path, body });
    return { url: "wss://captions.example/media?call=try-1", language: "es", translate_to: "en", seconds: 300 };
  }, () => "https://dialer.example");
  assert.equal((await client.tryCaptions("es")).language, "es");
  await client.tryCaptions();
  assert.deepEqual(sent, [
    { method: "POST", path: "/api/v1/calls/captions-try", body: { language: "es" } },
    { method: "POST", path: "/api/v1/calls/captions-try", body: { language: "" } },
  ]);
});

test("the page streams 16 kHz L16 audio in the carrier's format", () => {
  assert.deepEqual(JSON.parse(startMessage()), { event: "start", start: { media_format: { encoding: "L16", sample_rate: 16000 } } });
  // 48 kHz down to 16 kHz averages each three samples.
  assert.deepEqual([...downsample(new Float32Array([0.3, 0.3, 0.3, -0.6, -0.6, -0.6, 0, 0]), 48000)].map(x => Math.round(x * 10) / 10), [0.3, -0.6]);
  assert.equal(downsample(new Float32Array(160), 16000).length, 160);
  // Full scale, silence and below full scale, little-endian.
  assert.deepEqual([...Buffer.from(l16Base64(new Float32Array([1, 0, -1, 2])), "base64")], [0xff, 0x7f, 0, 0, 0, 0x80, 0xff, 0x7f]);
  const media = JSON.parse(mediaMessage("outbound", new Float32Array([0])));
  assert.deepEqual(media, { event: "media", media: { track: "outbound", payload: "AAA=" } });
  assert.equal(sampleCall("es"), "/captions-samples/es.mp3");
  assert.equal(sampleCall("fr"), "/captions-samples/en.mp3");
});

test("live words show until the line is finished; finished lines keep their translation and only the newest stay", () => {
  let shown = emptyShown();
  shown = takeLine(shown, caption("inbound", "call me", false));
  shown = takeLine(shown, caption("outbound", "hi", false));
  assert.deepEqual(shown.live, { inbound: "call me", outbound: "hi" });
  shown = takeLine(shown, caption("inbound", "Call me tomorrow.", true, "Llámame mañana."));
  assert.deepEqual(shown.live, { outbound: "hi" });
  assert.deepEqual(shown.lines, [{ id: 1, track: "inbound", text: "Call me tomorrow.", translation: "Llámame mañana." }]);
  // Anything else from the socket is left alone, and an empty finished line only ends the live words.
  assert.equal(takeLine(shown, "not json"), shown);
  assert.equal(takeLine(shown, JSON.stringify({ event: "mark" })), shown);
  assert.equal(takeLine(shown, caption("sideways", "x", true)), shown);
  // The agent's lines are not shown translated, as on a call.
  const agent = takeLine(shown, caption("outbound", "Hi there.", true, "Hola."));
  assert.deepEqual(agent.lines.at(-1), { id: 2, track: "outbound", text: "Hi there.", translation: "" });
  shown = takeLine(shown, caption("outbound", "", true));
  assert.deepEqual(shown.live, {});
  for (let i = 0; i < 8; i++) shown = takeLine(shown, caption("outbound", "line " + i, true), 6);
  assert.deepEqual(shown.lines.map(line => line.text), ["line 2", "line 3", "line 4", "line 5", "line 6", "line 7"]);
  assert.equal(sideName("outbound", "sample"), "Agent");
  assert.equal(sideName("inbound", "sample"), "Lead");
  assert.equal(sideName("inbound", "mic"), "You");
});

test("the audio tap stays a file of its own: the web app's security policy refuses a script inlined as data", () => {
  assert.match(readFileSync(new URL("../src/practice.ts", import.meta.url), "utf8"), /from "\.\/tryCaptionsTap\.js\?url&no-inline"/);
});
