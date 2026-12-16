// The dialer service (services/telnyx) from the app: place a call, follow it, hang up, and say how it went.
// The dialer is the record of every call it places: it logs the finished call in crm-core itself (call.record), so the
// app must not log the same call again (calling.ts decides that).

import { request } from "./api.ts";
import { wallTimeInstant } from "../data.ts";

const remembered = key => {
  try {
    return window.localStorage.getItem(key) || "";
  } catch {
    return "";
  }
};

/** Where the dialer is (VITE_CALLERWHALE_DIALER_URL). Empty: this build places no calls and keeps the demo call. */
export function dialerBase(): string {
  return (remembered("callerwhale.dialer.url") || import.meta.env?.VITE_CALLERWHALE_DIALER_URL || "").replace(/\/$/, "");
}

/** The dialer's view of one call (callRow in services/telnyx/calls.go), only the fields the app reads. */
export type DialerCall = {
  id: string;
  lead_id: string | null;
  answered_at: string | null;
  ended_at: string | null;
  hangup_source: string; // "caller" (our side), "callee" (the lead) or "unknown"
  outcome: string;
  report_state: string;
};

/** A call's captions (callCaptions in services/telnyx/captions.go). */
export type CaptionLine = { id: number; at: string; speaker: "lead" | "agent"; text: string; confidence: number | null; translation?: string | null };
export type CallCaptions = {
  captions: CaptionLine[];
  speaking: { at: string; speaker: "lead" | "agent"; text: string }[];
  captions_on: boolean;
  captions_paused: boolean;
  language: string;
  /** The language the lead's lines are also shown in ("" for none), and the call's last few translations (AI-19). */
  translate_to?: string;
  translations?: { id: number; translation: string }[];
};

/** The agency's captions languages: heard in `language`, the lead's lines also shown in `translate_to` ("" for none). */
/** A practice's signed speech-engine address, good for two minutes; the practice itself lasts up to `seconds`. */
export type CaptionsTry = { url: string; language: string; translate_to: string; seconds: number };
/** `level`: "light", "fast" or "best" when the agency picked one, "" for automatic; missing on a dialer from before levels. */
export type CaptionsSettings = { language: string; translate_to: string; languages: string[]; level?: string; can_change: boolean };

type Send = (method: string, path: string, body?: unknown, options?: { base?: string }) => Promise<any>;

// What the person may choose after a call (dispositions in services/telnyx/outcome.go) that the CRM also offers.
const DIALER_OUTCOMES = new Set(["Reached", "Not interested", "Callback", "Transfer", "Language barrier", "Wrong person", "Wrong number", "Do not call", "Dead call"]);

/** The CRM's outcome as the dialer takes it. Voicemail and Not available are what the carrier saw: "auto". */
export function toDialerOutcome(label: string): string {
  return DIALER_OUTCOMES.has(label) ? label : "auto";
}

export function dialerClient(send: Send = request, base: () => string = dialerBase) {
  const call = (method: string, path: string, body?: unknown) => send(method, path, body, { base: base() });
  return {
    /** The server dials the lead's number from the CRM; the browser never sends a number. `scenario` works in simulate mode only. */
    place: (leadId: string, scenario = ""): Promise<DialerCall> => call("POST", "/api/v1/calls", { lead_id: leadId, ...(scenario ? { scenario } : {}) }),
    get: (id: string): Promise<DialerCall> => call("GET", `/api/v1/calls/${encodeURIComponent(id)}`),
    /** The call's captions after line `after` (0: all of them), what each side is still saying, and the signals read from them. */
    captions: (id: string, after = 0): Promise<CallCaptions> => call("GET", `/api/v1/calls/${encodeURIComponent(id)}/captions${after ? `?after=${after}` : ""}`),
    /** The agency's captions languages (GET /api/v1/calls/captions-settings); the owner or an admin changes them. */
    captionsSettings: (): Promise<CaptionsSettings> => call("GET", "/api/v1/calls/captions-settings"),
    /** A practice address for trying captions without a call (POST /api/v1/calls/captions-try): "" asks for the agency's language. */
    tryCaptions: (language = ""): Promise<CaptionsTry> => call("POST", "/api/v1/calls/captions-try", { language }),
    setCaptionsLanguage: (language: string): Promise<unknown> => call("PUT", "/api/v1/calls/captions-language", { language }),
    setCaptionsLevel: (level: string): Promise<unknown> => call("PUT", "/api/v1/calls/captions-level", { level }),
    setCaptionsTranslation: (to: string): Promise<unknown> => call("PUT", "/api/v1/calls/captions-translation", { to }),
    hangup: (id: string): Promise<DialerCall> => call("POST", `/api/v1/calls/${encodeURIComponent(id)}/hangup`, {}),
    wrapUp: (id: string, { outcome, callbackAt = "", notes = "" }: { outcome: string; callbackAt?: string; notes?: string }): Promise<DialerCall> =>
      call("POST", `/api/v1/calls/${encodeURIComponent(id)}/disposition`, {
        outcome: toDialerOutcome(outcome),
        // The picker's time is the workspace's clock, not the caller's computer's.
        callback_at: callbackAt ? wallTimeInstant(callbackAt) : "",
        notes,
        dnc_kind: outcome === "Do not call" ? "agency" : "",
      }),
  };
}

export const dialer = dialerClient();
