import { useSyncExternalStore } from "react";
import { request, setCallCheck } from "./api.ts";
import { checkMicrophone, chosenMic, chosenSpeaker } from "../callSound.ts";

/** The phone service (calls, texts, statuses), fixed when the app is built (VITE_CALLERWHALE_PHONE_URL). Unset: calling is not
 * connected yet, and the status in the avatar menu and the Call buttons are not shown. */
export function phoneBase(): string {
  return (import.meta.env?.VITE_CALLERWHALE_PHONE_URL || "").replace(/\/$/, "");
}
export const phoneConnected = () => phoneApi.connected();

const ask = (method: string, path: string, body?: unknown) => request(method, path, body, { base: phoneBase() });

export const phoneApi = {
  connected: (): boolean => Boolean(phoneBase()),
  status: (): Promise<any> => ask("GET", "/api/v1/status"),
  /** With `idleSeconds` it is the app's own switch to Break, from when the person stopped; the answer is their status and since when. */
  setStatus: (status: string, idleSeconds?: number): Promise<any> => ask("PUT", "/api/v1/status", { status, ...(idleSeconds === undefined ? {} : { idle_seconds: idleSeconds }) }),
  /** The CRM is open, and this long ago its person last did something in it (D451). The answer is their status and since when. */
  seen: (idleSeconds: number): Promise<any> => ask("POST", "/api/v1/status/seen", { idle_seconds: idleSeconds }),
  dial: (leadID: string): Promise<any> => request("POST", "/api/v1/calls", { lead_id: leadID }, { base: phoneBase(), timeout: 30000 }),
  call: (id: string): Promise<any> => ask("GET", `/api/v1/calls/${encodeURIComponent(id)}`),
  calls: (): Promise<any> => ask("GET", "/api/v1/calls"),
  /** The incoming call that rings this person, or that they took, and who calls. */
  ringing: (): Promise<any> => ask("GET", "/api/v1/calls/ringing").then(answer => answer.call),
  /** Texts and callbacks nobody got to, for who should know. */
  alerts: (): Promise<any> => (phoneBase() ? ask("GET", "/api/v1/sms/alerts") : Promise.resolve({ alerts: [] })),
  alertSeen: (id: string): Promise<any> => ask("POST", `/api/v1/sms/alerts/${encodeURIComponent(id)}/seen`),
  hangup: (id: string): Promise<any> => ask("POST", `/api/v1/calls/${encodeURIComponent(id)}/hangup`),
  wrapUp: (id: string, body: Record<string, unknown>): Promise<any> => ask("POST", `/api/v1/calls/${encodeURIComponent(id)}/disposition`, body),
  join: (id: string, mode: string): Promise<any> => ask("POST", `/api/v1/calls/${encodeURIComponent(id)}/join`, { mode }),
  token: (): Promise<any> => ask("POST", "/api/v1/calls/token"),
};

/** How a call went, the words the phone service takes (outcome.go). */
export const DISPOSITIONS = ["Reached", "Not interested", "Callback", "Transfer", "Language barrier", "Wrong person", "Wrong number", "Do not call", "Dead call"];

type PhoneCall = { id: string; leadID: string; leadName: string; state: string; startedAt: number; answered: boolean; incoming?: boolean; error?: string };
/** Who calls: empty until the phone service has said. `answering`: the person picked it up and it is being put through. */
type Caller = { id: string; leadID: string; name: string; phone: string; to: string; answering: boolean };
type PhoneState = {
  device: "off" | "connecting" | "ready" | "simulated" | "error";
  deviceError: string;
  /** True while the agency has no number to call from. */
  noNumber: boolean;
  status: string;
  /** When this device last saw the status change (ms), for the break screen's clock. */
  statusSince?: number;
  call: PhoneCall | null;
  wrapUp: { id: string; leadName: string } | null;
  incoming: Caller | null;
  muted: boolean;
  /** The microphone of the call in progress, for the bar that shows it is heard. */
  mic: MediaStream | null;
  expectRing: number; // until when a ring is ours to answer by itself (our own call, or a supervisor joining)
};

/** The statuses that take no calls (D427), in words. "available" is shown as Taking calls. */
export const NOT_CALLING: Record<string, string> = { break: "on Break", meeting: "in a Meeting", off: "Off" };

// Whether the phone service has said (or been told) the person's status; until then "off" is only the value it starts with.
let statusKnown = false;
let state: PhoneState = { device: "off", deviceError: "", noNumber: false, status: "off", call: null, wrapUp: null, incoming: null, muted: false, mic: null, expectRing: 0 };
// A call of our own, or one answered in the browser phone (incoming, or a team lead listening in), keeps the session from idling out.
setCallCheck(() => Boolean(state.call || rtcCall));
const listeners = new Set<() => void>();
const set = (change: Partial<PhoneState>) => {
  state = { ...state, ...change };
  listeners.forEach(listener => listener());
};
export const phoneState = () => state;
export { set as setPhoneState };
export function usePhone(): PhoneState {
  return useSyncExternalStore(listener => { listeners.add(listener); return () => listeners.delete(listener); }, () => state);
}

// The library's error for a call that could not be picked up again after a refresh (SESSION_NOT_REATTACHED).
const NOT_PICKED_UP_AGAIN = 48501;

// The browser phone (Telnyx WebRTC), loaded only when calling is set up.
let client: any = null;
let rtcCall: any = null;
let audio: HTMLAudioElement | null = null;

/** Picks a call up on the microphone and headphones chosen on this computer. */
function pickUp(call: any): void {
  const out: any = audio;
  void out?.setSinkId?.(chosenSpeaker()).catch(() => undefined); // unplugged: the computer's usual one stays
  call.answer(chosenMic() ? { micId: chosenMic() } : {});
}

let mayCall = true; // whether this person makes calls, as the page last said

async function readStatus(): Promise<void> {
  const own = await phoneApi.status();
  set({ noNumber: Boolean(own.no_number) });
  const mine = own.mine || (own.people || [])[0]; // `people` is everybody the person sees, in no order
  if (mine) { statusKnown = true; set({ status: mine.status === "on_call" ? "available" : mine.status }); }
}

/** Asks again whether the agency has a number to call from, while it had none: its owner may have just taken one. */
export async function recheckNumber(): Promise<void> {
  if (state.noNumber && phoneConnected()) await readStatus().catch(() => undefined);
}

/** Starts the browser phone: a short-lived login from the phone service, never the account key. In simulate mode there is no audio. */
export async function startPhone(calls = mayCall): Promise<void> {
  mayCall = calls;
  // Somebody who only manages (a team lead without a seat) has a status, for their hours, and no phone to call or be called on.
  if (!mayCall) { if (phoneConnected()) await readStatus().catch(() => undefined); return; }
  // One that failed is started afresh.
  if (state.device === "error" && !rtcCall) { const failed = client; client = null; failed?.disconnect?.(); }
  if (!phoneConnected() || client || state.device === "connecting") return;
  set({ device: "connecting", deviceError: "" });
  try {
    await readStatus();
    const login = await phoneApi.token();
    if (login.simulated) { set({ device: "simulated" }); return; }
    const { TelnyxRTC } = await import("@telnyx/webrtc");
    audio = audio || Object.assign(document.createElement("audio"), { autoplay: true });
    // Left to itself it hangs up as soon as the browser asks whether to leave the page, even when the person stays, and at every refresh.
    // This way the call goes on, and a refreshed page picks it up again.
    const rtc: any = new TelnyxRTC({ login_token: login.token, hangupOnBeforeUnload: false });
    client = rtc;
    rtc.remoteElement = audio;
    const ours = () => client === rtc; // not one that was replaced
    rtc.on("telnyx.ready", () => { if (ours()) set({ device: "ready", deviceError: "" }); });
    rtc.on("telnyx.error", (event: any) => {
      if (!ours() || event?.error?.code === NOT_PICKED_UP_AGAIN) return; // that call is over; the phone itself works
      set({ device: "error", deviceError: event?.error?.message || event?.message || "The browser phone could not connect." });
    });
    rtc.on("telnyx.socket.close", () => { if (ours()) { client = null; rtcCall = null; endIncoming(); set({ device: "off", incoming: null }); } });
    rtc.on("telnyx.notification", (note: any) => {
      if (note?.type !== "callUpdate" || !note.call) return;
      const call = note.call;
      if (call.state === "ringing") {
        rtcCall = call;
        // Our own call being put through, or a supervisor joining: answer by itself. Anything else rings.
        if (Date.now() < state.expectRing) pickUp(call);
        else if (!state.incoming) { set({ incoming: { id: "", leadID: "", name: "", phone: "", to: "", answering: false } }); void askWhoCalls(); }
      }
      // The call they were on before a refresh: the library answers it again by itself.
      if (["recovering", "active"].includes(call.state) && !rtcCall) { rtcCall = call; void backOnIncoming(); }
      if (call.state === "active") {
        if (state.incoming) tookIncoming();
        set({ mic: call.localStream || null });
      }
      if (["hangup", "destroy"].includes(call.state)) { rtcCall = null; endIncoming(); set({ incoming: null, muted: false, mic: null }); }
    });
    rtc.connect();
  } catch (error: any) {
    client = null;
    set({ device: "error", deviceError: error?.message || "The browser phone could not start." });
  }
}

const seconds = (ms: number) => Math.floor(ms / 1000);

/** Takes the status the phone service says is theirs, unless they chose another one while it was being asked. */
function takeStatus(answer: any, asked: string): void {
  if (!answer?.status || state.status !== asked) return;
  const status = answer.status === "on_call" ? "available" : answer.status;
  if (status !== asked) set({ status, statusSince: Date.parse(answer.since) || Date.now() });
}

/** Says the CRM is open. When nothing is heard from it any more (closed, asleep, no connection) the phone service sends the person Off,
 * from when they stopped, so nothing is counted while they are gone; a page that wakes up learns it here. */
export async function stillOpen(idleMs: number): Promise<void> {
  const asked = state.status;
  takeStatus(await phoneApi.seen(seconds(idleMs)), asked);
}

/** Nothing done for this long: on Break, from when they stopped. */
export async function stopWorking(idleMs: number): Promise<void> {
  const asked = state.status;
  takeStatus(await phoneApi.setStatus("break", seconds(idleMs)), asked);
}

const OFF_MS = 3000;

/** Signing out ends the person's working time: they go Off, as if they had chosen it, or their hours would go on while they are away.
 * Asked before the session ends, which it needs. A phone service that does not answer never keeps anybody signed in. */
export async function goOff(): Promise<void> {
  if (!phoneConnected() || (statusKnown && state.status === "off")) return;
  await Promise.race([phoneApi.setStatus("off").catch(() => undefined), new Promise(done => setTimeout(done, OFF_MS))]);
}

/** Signing out: the browser phone stops being this person's, so whoever signs in next in this tab never gets their calls. */
export function stopPhone(): void {
  const old = client;
  client = null;
  rtcCall = null;
  old?.clearReconnectToken?.();
  void Promise.resolve(old?.disconnect?.()).catch(() => undefined);
  statusKnown = false;
  set({ device: "off", deviceError: "", status: "off", statusSince: undefined, call: null, wrapUp: null, incoming: null, muted: false, mic: null, expectRing: 0 });
}

export async function setStatus(status: string): Promise<void> {
  await phoneApi.setStatus(status);
  statusKnown = true;
  set({ status, statusSince: Date.now() });
  if (status !== "off" && mayCall) void startPhone();
}

const shownName = (caller: Caller) => caller.name || caller.phone || "Unknown number";

/** Asks the phone service who calls; again a moment later when it cannot say yet. The name comes in while it rings, or once they talk. */
export async function askWhoCalls(tries = 5, wait = 1000): Promise<void> {
  for (let left = tries; left > 0; left -= 1) {
    const who = await phoneApi.ringing().catch(() => null);
    const taken = state.call?.incoming && !state.call.id ? state.call : null;
    if (!state.incoming && !taken) return; // it stopped ringing
    if (who) {
      const caller: Caller = { id: who.id, leadID: who.lead_id || "", name: who.name || "", phone: who.phone || "", to: who.to || "", answering: Boolean(state.incoming?.answering) };
      if (taken) set({ call: { ...taken, id: caller.id, leadID: caller.leadID, leadName: shownName(caller) } });
      else set({ incoming: caller });
      return;
    }
    await new Promise(resolve => setTimeout(resolve, wait));
  }
}

/** After a refresh: an incoming call they had taken is back on screen. Calls they placed come back through calling.ts. */
export async function backOnIncoming(): Promise<void> {
  const who = await phoneApi.ringing().catch(() => null);
  if (!who?.answered_at || state.call || state.incoming) return;
  const caller: Caller = { id: who.id, leadID: who.lead_id || "", name: who.name || "", phone: who.phone || "", to: who.to || "", answering: false };
  set({ call: { id: caller.id, leadID: caller.leadID, leadName: shownName(caller), state: "talking", startedAt: Date.parse(who.answered_at), answered: true, incoming: true } });
}

/** They picked up: it is the call they are on, with its own Mute, Hang up and "how did it go", like one they placed. */
export function tookIncoming(): void {
  const caller = state.incoming;
  if (!caller) return;
  set({ incoming: null, call: { id: caller.id, leadID: caller.leadID, leadName: shownName(caller), state: "talking", startedAt: Date.now(), answered: true, incoming: true } });
}
/** The call they took ended, whoever hung up. */
export function endIncoming(): void {
  const { call } = state;
  if (call?.incoming) set({ call: null, wrapUp: call.id ? { id: call.id, leadName: call.leadName } : null });
}

/** Picks the call up; answers why it could not when the caller would not hear them. It rings on meanwhile. */
export async function answerIncoming(): Promise<string> {
  if (!rtcCall || !state.incoming) return "";
  const problem = await checkMicrophone();
  if (problem) return problem;
  if (!rtcCall || !state.incoming) return ""; // it stopped ringing
  set({ incoming: { ...state.incoming, answering: true } });
  pickUp(rtcCall);
  return "";
}
export function declineIncoming() { rtcCall?.hangup(); rtcCall = null; set({ incoming: null }); }
/** Mutes or unmutes the browser phone's call, if there is one (the Calls card's Mute). */
export function setPhoneMuted(on: boolean) {
  if (!rtcCall) return;
  if (on) rtcCall.muteAudio(); else rtcCall.unmuteAudio();
  set({ muted: on });
}
export function toggleMute() {
  if (!rtcCall) return;
  if (state.muted) rtcCall.unmuteAudio(); else rtcCall.muteAudio();
  set({ muted: !state.muted });
}

/** A call the Calls page placed: while it goes on, the browser phone answers the ring that puts the lead through. */
export function expectOwnCall(on: boolean): void {
  set({ expectRing: on ? Date.now() + 120000 : 0 });
  if (on) void startPhone();
}

const CONNECT_MS = 10000;

/** Why this person could not talk on a call right now, or "": their microphone, then the browser phone. A practice call needs neither. */
export async function phoneProblem(): Promise<string> {
  if (state.call?.incoming) return "Finish the call you are on first.";
  if (state.device === "simulated") return "";
  const microphone = await checkMicrophone();
  if (microphone || !phoneConnected()) return microphone;
  void startPhone();
  for (let waited = 0; waited < CONNECT_MS; waited += 100) {
    const { device, deviceError } = state as PhoneState;
    if (device === "ready" || device === "simulated") return "";
    if (device === "error") return `Nothing was dialed: your browser phone is not connected. ${deviceError}`.trim();
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  return "Nothing was dialed: your browser phone did not connect. Check your internet, then try again.";
}

let polling: ReturnType<typeof setInterval> | null = null;

/** Calls a lead: the phone service dials the CRM's number for them, and puts the call through to this browser when a person answers. */
export async function dialLead(leadID: string, leadName: string): Promise<void> {
  if (state.call) throw new Error("Finish the call you are on first.");
  // Only Taking calls places calls (D427); the phone service refuses the others too.
  if (state.status in NOT_CALLING) throw new Error(`You are ${NOT_CALLING[state.status]}. Choose Taking calls in your menu to call.`);
  if (state.wrapUp) throw new Error("Say how the last call went first.");
  // Nobody's phone rings for a caller who could not talk (D394).
  const problem = await phoneProblem();
  if (problem) throw new Error(problem);
  const placed = await phoneApi.dial(leadID);
  set({ call: { id: placed.id, leadID, leadName, state: "dialing", startedAt: Date.now(), answered: false }, expectRing: Date.now() + 120000 });
  if (polling) clearInterval(polling);
  polling = setInterval(async () => {
    const current = state.call;
    if (!current) { if (polling) clearInterval(polling); return; }
    try {
      const fresh = await phoneApi.call(current.id);
      const answered = Boolean(fresh.answered_at);
      if (fresh.ended_at) {
        if (polling) clearInterval(polling);
        set({ call: null, expectRing: 0, wrapUp: answered ? { id: current.id, leadName: current.leadName } : null });
        return;
      }
      set({ call: { ...current, state: answered ? "talking" : "ringing", answered } });
    } catch { /* a missed poll: the next one tries again */ }
  }, 2000);
}

export async function hangUp(): Promise<void> {
  const current = state.call;
  rtcCall?.hangup();
  if (current?.id) await phoneApi.hangup(current.id).catch(() => undefined);
}

export async function wrapUp(body: Record<string, unknown>): Promise<void> {
  if (!state.wrapUp) return;
  await phoneApi.wrapUp(state.wrapUp.id, body);
  set({ wrapUp: null });
}
export function skipWrapUp() { set({ wrapUp: null }); }

/** A team lead joins a live call: the phone service rings their browser phone, which answers by itself. */
export async function joinCall(id: string, mode: string): Promise<void> {
  await startPhone();
  set({ expectRing: Date.now() + 60000 });
  await phoneApi.join(id, mode);
}
