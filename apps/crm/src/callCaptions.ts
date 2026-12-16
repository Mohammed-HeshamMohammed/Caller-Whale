// Live captions of a real call: the dialer hears both sides (services/telnyx/captions.go) and the app asks it, about once a
// second, for the lines after the last one it has. Finished lines join the call's transcript; what each side is still saying
// shows as it is said.

import type { CallCaptions, CaptionLine } from "./remote/dialer.ts";
import type { TryShown } from "./tryCaptions.ts";

/** Below this, the carrier was unsure of what it heard, and the line says so. */
export const UNSURE_BELOW = 0.6;

export type ShownLine = {
  turn: string;
  who: string;
  side: "agent" | "owner";
  text: string;
  live: boolean;
  unsure?: boolean;
  translation?: string;
  translatedInto?: string;
};

/** Who said a line, as the caption bar names them: "You" for the agent, the lead's first name for the lead. */
export function speakerName(speaker: string, leadName: string): string {
  return speaker === "agent" ? "You" : leadName?.split(" ")[0] || "Lead";
}

/** The new finished lines of an answer, oldest first, skipping any already seen (ids up to `after`). */
export function newLines(answer: CallCaptions, after: number): CaptionLine[] {
  return (answer?.captions || []).filter(line => line.id > after).sort((a, b) => a.id - b.id);
}

/** The id to ask after next time. */
export function lastId(lines: CaptionLine[], after: number): number {
  return lines.reduce((most, line) => Math.max(most, line.id), after);
}

/** The finished line as the caption bar shows it. */
export function shownLine(line: CaptionLine, leadName: string): ShownLine {
  return {
    turn: "c" + line.id,
    who: speakerName(line.speaker, leadName),
    side: line.speaker === "agent" ? "agent" : "owner",
    text: line.text,
    live: false,
    unsure: line.confidence !== null && line.confidence !== undefined && line.confidence < UNSURE_BELOW,
    ...(line.translation ? { translation: line.translation } : {}),
  };
}

/** The finished lines with the translations an answer brought: a translation follows its line by a moment (AI-19). */
export function withTranslations(finished: ShownLine[], answer: CallCaptions): ShownLine[] {
  const byTurn = new Map((answer?.translations || []).map(t => ["c" + t.id, t.translation]));
  const into = answer?.translate_to || undefined;
  return finished.map(line =>
    byTurn.has(line.turn) && line.translation !== byTurn.get(line.turn) ? { ...line, translation: byTurn.get(line.turn), translatedInto: into } : line,
  );
}

/** The caption bar's lines: the last finished ones, then what each side is still saying, at most `keep` in all. */
export function barLines(finished: ShownLine[], answer: CallCaptions, leadName: string, keep = 2): ShownLine[] {
  const speaking = (answer?.speaking || [])
    .filter(line => line.text)
    .map(line => ({
      turn: "live-" + line.speaker,
      who: speakerName(line.speaker, leadName),
      side: (line.speaker === "agent" ? "agent" : "owner") as ShownLine["side"],
      text: line.text,
      live: true,
    }));
  return [...finished, ...speaking].slice(-keep);
}

/** Why a call shows no captions, or "": captions are off for this call, or paused with the recording. */
export function captionsState(answer: CallCaptions | null): "" | "off" | "paused" {
  if (!answer) return "";
  if (!answer.captions_on) return "off";
  return answer.captions_paused ? "paused" : "";
}

/** What the box shows: a call the dialer placed (from the moment it rings), the microphone someone turned on, or nothing yet. */
export function effectiveSource(session: { source: string; active: boolean; mode: string; serverCallId: string | null }): "call" | "mic" | "" {
  if (session.active && session.mode === "dialer") return "call";
  return session.source === "mic" ? "mic" : "";
}

/** The microphone's captions as the box shows them, at most `keep` lines. */
export function micLines(shown: TryShown, translatedInto = "", keep = 2): ShownLine[] {
  const lines: ShownLine[] = shown.lines.map(line => ({
    turn: "m" + line.id, who: "You", side: "agent", text: line.text, live: false, ...(line.translation ? { translation: line.translation, translatedInto } : {}),
  }));
  const speaking = Object.values(shown.live).filter(Boolean).map((text): ShownLine => ({ turn: "live", who: "You", side: "agent", text, live: true }));
  return [...lines, ...speaking].slice(-keep);
}
