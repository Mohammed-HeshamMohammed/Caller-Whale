import { useSyncExternalStore } from "react";

// What a running call shares with the rest of the app: whether captions are on, whether a call is live, who it is with,
// and what has been said so far. It lives outside any page so the call, its caption bar and the assistant carry on
// while you move around the app (and so a pop-out window can mirror it).
const CAPTIONS_KEY = "callerwhale.full-crm.captions";
// The dialer's id of the call on screen, kept in this tab so a refresh finds the call again (calling.ts resume). Nothing else is kept.
const CALL_KEY = "callerwhale.full-crm.call";

function read(key, fallback) {
  try {
    return window.localStorage.getItem(key) ?? fallback;
  } catch {
    return fallback;
  }
}

// Whose choice about captions this is: the signed-in person's id, or "" in the sample workspace. It is theirs, not the browser's, so
// whoever signs in next on the same computer starts with their own (captionsFor).
let person = "";
const captionsKey = () => CAPTIONS_KEY + (person && "." + person);

let session = {
  captions: read(captionsKey(), "off") === "on",
  // "mic" while the microphone is being captioned without a call, otherwise "". It is never remembered, so the microphone only ever
  // opens when someone presses for it. A call the dialer placed always shows its own captions.
  source: "",
  // Where the microphone is: "idle", "starting", "waiting" (for permission), "listening" or "ended"; micError says why it could not.
  micState: "idle",
  micError: "",
  // Why a real call shows no captions: "" (they are on), "off" for this call, or "paused" with the recording.
  captionsState: "",
  // True while the captions float in their own desktop window instead of inside the app.
  popout: false,
  active: false,
  callId: null,
  awaitingOutcome: false,
  startedAt: null,
  endedAt: null,
  endedBy: null,
  // How the call was made: "demo" (nothing dialled), "dialer" (the dialer service) or "real" (Option B, the browser).
  mode: "demo",
  // The dialer's id for this call, so the page can follow it, hang it up and save its outcome there.
  serverCallId: null,
  // When the other side answered; null while it rings.
  answeredAt: null,
  // Why the call's status is unknown right now (the dialer stopped answering), or "".
  trouble: "",
  // True while the microphone is being checked, before anything is dialed.
  checkingMic: false,
  // What a call nobody answered came to ("Nobody answered."), or "".
  unanswered: "",
  lead: null,
  // Settled lines, oldest first: { id, who, side, text }.
  transcript: [],
};
const listeners = new Set<() => void>();
const logListeners = new Set<(_call: any) => void>();
export function subscribeCallLog(listener) {
  logListeners.add(listener);
  return () => logListeners.delete(listener);
}

export const getCallSession = () => session;

export function setCallSession(patch) {
  session = { ...session, ...patch };
  try {
    if ("serverCallId" in patch) {
      if (session.serverCallId) window.sessionStorage.setItem(CALL_KEY, session.serverCallId);
      else window.sessionStorage.removeItem(CALL_KEY);
    }
    if ("captions" in patch) window.localStorage.setItem(captionsKey(), session.captions ? "on" : "off");
  } catch {
    /* The choice still holds for this session. */
  }
  listeners.forEach(listener => listener());
}

/** Somebody signed in or out: captions are as this person left them. */
export function captionsFor(id: string): void {
  if (id === person) return;
  person = id;
  // A microphone the last person had open for captions closes with them.
  session = { ...session, captions: read(captionsKey(), "off") === "on", source: "", popout: false };
  listeners.forEach(listener => listener());
}

/** The call this tab was on before it was refreshed, or "". */
export function keptCall(): string {
  try {
    return window.sessionStorage.getItem(CALL_KEY) || "";
  } catch {
    return "";
  }
}

/** Starting another call is blocked until the current call's outcome has been saved. Checked before any call is placed. */
export function canBeginCall(lead) {
  return !session.active && !session.awaitingOutcome && Boolean(lead?.phone?.trim());
}

function startSession(lead, mode, serverCallId) {
  const startedAt = Date.now();
  setCallSession({
    active: true,
    callId: crypto.randomUUID(),
    awaitingOutcome: false,
    lead: { id: lead.id, name: lead.name, phone: lead.phone, address: lead.address, motivation: lead.motivation, adHoc: Boolean(lead.adHoc) },
    startedAt,
    endedAt: null,
    endedBy: null,
    transcript: [],
    mode,
    serverCallId,
    // Nothing rings in a demo call: it is "in progress" at once.
    answeredAt: mode === "demo" ? startedAt : null,
    trouble: "",
    checkingMic: false,
    unanswered: "",
    muted: false,
  });
}

export function beginDemoCall(lead) {
  if (!canBeginCall(lead)) return false;
  startSession(lead, "demo", null);
  return true;
}

/** A call the dialer placed (or, in Option B, the browser): the same gate as a demo call, ringing until answered. */
export function beginServerCall(lead, serverCallId, mode = "dialer") {
  if (!canBeginCall(lead)) return false;
  startSession(lead, mode, serverCallId);
  return true;
}

/** Puts a call the dialer knows back on screen after a refresh, as it stands: ringing, in progress, or over with its outcome still to say. */
export function resumeServerCall(lead, call: { id: string; created_at?: string; initiated_at?: string | null; answered_at?: string | null; ended_at?: string | null }) {
  if (session.active || session.awaitingOutcome) return false;
  startSession(lead, "dialer", call.id);
  setCallSession({ startedAt: Date.parse(call.initiated_at || call.created_at || "") || Date.now(), answeredAt: call.answered_at ? Date.parse(call.answered_at) : null });
  if (call.ended_at) setCallSession({ active: false, awaitingOutcome: true, endedAt: Date.parse(call.ended_at) });
  return true;
}

/** The other side answered. Only the first answer counts. */
export function markAnswered(at = Date.now()) {
  if (session.active && !session.answeredAt) setCallSession({ answeredAt: at });
}

/** Both sides hanging up enter the same feedback step, retaining the lead and transcript. */
export function endDemoCall(endedBy = "agent") {
  if (!session.active) return false;
  setCallSession({ active: false, awaitingOutcome: true, endedAt: Date.now(), endedBy, trouble: "", muted: false });
  // The dialer records its calls to leads in the CRM itself, so those do not go in the page's call log.
  if (session.mode === "dialer" && !session.lead.adHoc) return true;
  // The dialer's list of these calls (typedCalls) has the same call under the dialer's id, and replaces this one.
  const call = { id: session.serverCallId || session.callId, leadId: session.lead.adHoc ? null : session.lead.id, name: session.lead.adHoc ? "" : session.lead.name, phone: session.lead.phone, direction: "outgoing", startedAt: session.startedAt, answeredAt: session.answeredAt, endedAt: session.endedAt, endedBy, answered: Boolean(session.answeredAt) };
  logListeners.forEach(listener => listener(call));
  return true;
}

export function clearCallOutcome() {
  setCallSession({ active: false, awaitingOutcome: false, callId: null, lead: null, transcript: [], startedAt: null, endedAt: null, endedBy: null, mode: "demo", serverCallId: null, answeredAt: null, trouble: "", checkingMic: false, unanswered: "", muted: false });
}

/** The call rings at the other end, so the caller hears it ring. */
export const isRinging = call => Boolean(call.active && call.mode === "dialer" && call.serverCallId && !call.answeredAt);

/** What a call that has not been answered yet is doing. */
export function waitingLabel(call): string {
  if (call.checkingMic) return "Checking your microphone. If your browser asks, choose Allow.";
  return call.mode === "dialer" && !call.serverCallId ? "Calling…" : "Ringing…";
}

let lineCounter = 0;
/** Adds one settled line of speech to the call's transcript. */
export function addTranscriptLine(line) {
  lineCounter += 1;
  setCallSession({ transcript: [...session.transcript, { id: lineCounter, ...line }].slice(-60) });
}

const subscribe = listener => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

export const useCallSession = () => useSyncExternalStore(subscribe, getCallSession);
