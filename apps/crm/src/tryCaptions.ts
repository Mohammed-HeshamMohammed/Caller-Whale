/**
 * Trying live captions without a call (AI-11): the page streams a sample call, or the microphone, to Caller Whale's own speech
 * engine the way the carrier streams a call's two sides, and shows the lines the engine sends back on the same socket. The dialer
 * signs the address (POST /api/v1/calls/captions-try); nothing is saved and no call is made.
 */

/** The rate the page sends audio at: what the speech engine's models hear. */
export const TRY_RATE = 16000;

/** The sample calls (public/captions-samples): the agent on the left channel, the lead on the right. */
export const sampleCall = (language: string) => `/captions-samples/${language === "es" ? "es" : "en"}.mp3`;

/** Resamples audio to `to` Hz by averaging, enough for speech going down from the browser's 44.1 or 48 kHz. */
export function downsample(input: Float32Array, from: number, to = TRY_RATE): Float32Array {
  if (from === to) return input;
  if (from < to) throw new Error("audio below " + to + " Hz");
  const ratio = from / to;
  const out = new Float32Array(Math.floor(input.length / ratio));
  for (let i = 0; i < out.length; i++) {
    const start = Math.floor(i * ratio);
    const end = Math.min(input.length, Math.floor((i + 1) * ratio));
    let sum = 0;
    for (let j = start; j < end; j++) sum += input[j];
    out[i] = end > start ? sum / (end - start) : 0;
  }
  return out;
}

/** Samples as base64 16-bit little-endian PCM ("L16", as the speech engine reads it). */
export function l16Base64(samples: Float32Array): string {
  const bytes = new Uint8Array(samples.length * 2);
  const view = new DataView(bytes.buffer);
  for (let i = 0; i < samples.length; i++) {
    const s = Math.max(-1, Math.min(1, samples[i]));
    view.setInt16(i * 2, s < 0 ? s * 0x8000 : s * 0x7fff, true);
  }
  let text = "";
  for (let i = 0; i < bytes.length; i += 0x8000) text += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(text);
}

/** The messages the page sends, in the carrier's media streaming format. */
export const startMessage = () => JSON.stringify({ event: "start", start: { media_format: { encoding: "L16", sample_rate: TRY_RATE } } });
export const mediaMessage = (track: "inbound" | "outbound", samples: Float32Array) =>
  JSON.stringify({ event: "media", media: { track, payload: l16Base64(samples) } });
export const stopMessage = () => JSON.stringify({ event: "stop" });

/** A line from the speech engine. */
export type TryLine = { track: string; text: string; final: boolean; translation?: string; confidence?: number };

/** What the practice shows: finished lines, newest last, and what each side is still saying. */
export type TryShown = { lines: { id: number; track: string; text: string; translation: string }[]; live: Record<string, string>; next: number };

export const emptyShown = (): TryShown => ({ lines: [], live: {}, next: 1 });

/** Takes one message from the engine into what is shown: a finished line ends that side's live words; the last `keep` lines stay. */
export function takeLine(shown: TryShown, raw: string, keep = 6): TryShown {
  let line: (TryLine & { event?: string }) | null = null;
  try {
    line = JSON.parse(raw);
  } catch {
    return shown;
  }
  if (!line || line.event !== "caption" || (line.track !== "inbound" && line.track !== "outbound")) return shown;
  const text = (line.text || "").trim();
  if (!line.final) return { ...shown, live: { ...shown.live, [line.track]: text } };
  const live = { ...shown.live };
  delete live[line.track];
  if (!text) return { ...shown, live };
  // Only the lead's words are shown translated, as on a call (the dialer keeps the lead's translations alone).
  const translation = line.track === "inbound" ? (line.translation || "").trim() : "";
  const lines = [...shown.lines, { id: shown.next, track: line.track, text, translation }].slice(-keep);
  return { lines, live, next: shown.next + 1 };
}

/** Who a side is, for the practice: the sample call's agent and lead, or the person at the microphone. */
export const sideName = (track: string, source: "sample" | "mic") => (source === "mic" ? "You" : track === "outbound" ? "Agent" : "Lead");
