// One way for every page to start, end and wrap up a call, whichever kind it is:
//   "dialer"  the dialer service places it (a signed-in workspace in a build with VITE_CALLERWHALE_DIALER_URL);
//   "real"    Option B: the browser calls one of the team's own phones through Telnyx (realCall.ts);
//   "demo"    nothing is dialled (the sample workspace, or a build without a dialer).
// A number typed on the dial pad that is not a lead (lead.adHoc) goes through the dialer too, which decides whether it may be called.
// The dialer logs its calls to leads in crm-core itself, so after a dialer call the page must not dispatch its own CALL.
// Every page (the Calls page, the phone pad, the call log) starts and ends calls here, never with callSession.ts directly.

import { beginDemoCall, beginServerCall, canBeginCall, clearCallOutcome, endDemoCall, getCallSession, keptCall, markAnswered, resumeServerCall, setCallSession } from "./callSession.ts";
import { dialer as defaultDialer, dialerBase, toDialerOutcome } from "./remote/dialer.ts";
import { realCalls } from "./realCall.ts";
import { expectOwnCall, phoneProblem, setPhoneMuted } from "./remote/phone.ts";
import { unansweredReason } from "./callSound.ts";

export type CallMode = "demo" | "dialer" | "real";
// skip: the refusal was about this lead (blocked, outside its hours, called enough), so Auto dial goes on to the next one.
type Started = { ok: boolean; mode: CallMode; error?: string; skip?: boolean };
const ABOUT_THE_LEAD = ["lead_refused", "outside_hours", "not_found"];

type RealCalls = {
  allowed: (phone: string) => boolean;
  start: (lead: any, events: { onAnswered: () => void; onEnded: (by: "agent" | "contact") => void }) => Promise<void>;
  hangup: () => void;
  mute?: (on: boolean) => void;
};

type Deps = {
  dialer: any;
  hasDialer: () => boolean;
  every: (ms: number, tick: () => void | Promise<void>) => () => void;
  real: RealCalls;
  /** The browser phone a dialer call comes through: Mute, and why the caller could not talk on it right now ("" when they can). */
  browserPhone?: { mute: (on: boolean) => void; expect?: (on: boolean) => void; problem?: () => Promise<string> };
};

const POLL_MS = 1000;
// Questions in a row the dialer may leave unanswered before the call says its status is unknown.
const MISSES_BEFORE_TROUBLE = 3;
const TROUBLE = "The dialer is not answering, so this call's status is unknown. End call tries to hang it up.";

function everyInterval(ms: number, tick: () => void | Promise<void>) {
  const timer = setInterval(tick, ms);
  return () => clearInterval(timer);
}

export function createCalling({ dialer, hasDialer, every, real, browserPhone }: Deps) {
  let stopWatching = () => {};
  // The call being placed now (the dialer or Telnyx has not answered yet). end() waits for it, so none is left running.
  let placing: Promise<Started> | null = null;

  function modeFor(state, lead): CallMode {
    // The sample workspace never dials anything.
    if (!lead || !state?.remote) return "demo";
    if (!lead.adHoc && real.allowed(lead.phone)) return "real";
    return hasDialer() ? "dialer" : "demo";
  }

  /** Asks the dialer about the call every second until it ends. A slow answer never overlaps the next question. */
  function watch(id: string) {
    stopWatching();
    let asking = false;
    let misses = 0;
    const ours = () => getCallSession().serverCallId === id && getCallSession().active;
    const stop = every(POLL_MS, async () => {
      if (asking) return;
      asking = true;
      try {
        const call = await dialer.get(id);
        if (!ours()) return stop();
        misses = 0;
        if (getCallSession().trouble) setCallSession({ trouble: "" });
        if (call.answered_at) markAnswered(Date.parse(call.answered_at));
        if (call.ended_at) {
          stop();
          browserPhone?.expect?.(false);
          if (!getCallSession().answeredAt) setCallSession({ unanswered: unansweredReason(call.hangup_cause, call.sip_code, (Date.parse(call.ended_at) - Date.parse(call.initiated_at || call.created_at)) / 1000) });
          endDemoCall(call.hangup_source === "callee" ? "contact" : "agent");
        }
      } catch {
        // A missed answer is asked again on the next tick; several in a row are shown on the call.
        misses += 1;
        if (misses >= MISSES_BEFORE_TROUBLE && ours() && !getCallSession().trouble) setCallSession({ trouble: TROUBLE });
      } finally {
        asking = false;
      }
    });
    stopWatching = stop;
  }

  async function start(state, lead): Promise<Started> {
    const mode = modeFor(state, lead);
    // A call ended while the browser was still asking about the microphone: that question is still open.
    if (placing && !getCallSession().active) return { ok: false, mode, error: "Answer your browser's question about the microphone first." };
    if (placing || !canBeginCall(lead)) return { ok: false, mode, error: "Finish the current call first." };
    if (mode === "demo") return { ok: beginDemoCall(lead), mode };
    // The call rings on screen before the network answers, so no other call can start meanwhile.
    beginServerCall(lead, null, mode);
    placing = place(mode, lead, getCallSession().callId, id => state.leads?.find(item => item.id === id));
    try {
      return await placing;
    } finally {
      placing = null;
    }
  }

  async function place(mode: CallMode, lead, callId: string, leadOf: (id: string) => any): Promise<Started> {
    const ours = () => getCallSession().callId === callId;
    try {
      if (mode === "real") {
        await real.start(lead, {
          onAnswered: () => {
            if (ours()) markAnswered();
          },
          onEnded: by => {
            if (ours() && getCallSession().active) endDemoCall(by);
          },
        });
        return { ok: true, mode };
      }
      // Nobody's phone rings for a caller who could not talk (D394).
      if (browserPhone?.problem) {
        setCallSession({ checkingMic: true });
        const problem = await browserPhone.problem();
        if (!ours()) return { ok: false, mode, error: "The call was not placed." };
        setCallSession({ checkingMic: false });
        if (problem) throw new Error(problem);
      }
      // The lead is put through to this browser the moment they answer, so its phone must be ready to pick up by itself.
      browserPhone?.expect?.(true);
      const call = lead.adHoc ? await dialer.placeNumber(lead.phone) : await dialer.place(lead.id);
      // Someone who sees only a number's last digits types a lead's without the page knowing: the server does, and calls it as that lead.
      const known = lead.adHoc && call.lead_id ? leadOf(call.lead_id) : null;
      setCallSession({ serverCallId: call.id, ...(known && ours() ? { lead: { id: known.id, name: known.name, phone: known.phone, address: known.address, motivation: known.motivation, adHoc: false } } : {}) });
      watch(call.id);
      return { ok: true, mode };
    } catch (error: any) {
      if (mode === "dialer") browserPhone?.expect?.(false);
      // Nothing was placed, so the call this attempt put on screen comes off it.
      if (ours()) clearCallOutcome();
      return { ok: false, mode, error: error?.message || "The call did not start.", ...(ABOUT_THE_LEAD.includes(error?.code) && { skip: true }) };
    }
  }

  /** After a refresh: the call this tab was on goes on, or its outcome is still asked for. Whether there was one. */
  async function resume(leadOf: (id: string) => Promise<any>, wait = 2000): Promise<boolean> {
    const id = keptCall();
    if (!id || !hasDialer()) return false;
    for (let left = 5; left > 0; left -= 1) {
      try {
        const call = await dialer.get(id);
        if (call.ended_at && call.report_state !== "wrapup") break; // over, and logged without us
        const lead = call.lead_id ? await leadOf(call.lead_id) : { id: "manual-" + id, name: "Dialed number", phone: call.to, address: "", adHoc: true };
        if (!lead || !resumeServerCall(lead, call)) break;
        if (!call.ended_at) {
          // Not answered yet: the lead is still to be put through to this browser.
          if (!call.answered_at) browserPhone?.expect?.(true);
          watch(id);
        }
        return true;
      } catch (error: any) {
        if ([403, 404].includes(error?.status)) break; // not a call of theirs any more
        await new Promise(resolve => setTimeout(resolve, wait));
      }
    }
    setCallSession({ serverCallId: getCallSession().serverCallId }); // forgets the one it was on
    return false;
  }

  /** Hangs up. A hangup the dialer refuses leaves the call on screen and followed, and says why. */
  async function end(): Promise<{ ok: boolean; error?: string }> {
    // Nothing was dialed yet.
    if (getCallSession().checkingMic) {
      clearCallOutcome();
      return { ok: true };
    }
    // A call still being placed is hung up once it exists.
    if (placing) await placing;
    const { active, mode, serverCallId } = getCallSession();
    if (!active) return { ok: true };
    if (mode === "dialer" && serverCallId) {
      try {
        await dialer.hangup(serverCallId);
      } catch (error: any) {
        return { ok: false, error: error?.message || "The call did not end. Try again." };
      }
    }
    if (mode === "real") real.hangup();
    if (mode === "dialer") browserPhone?.expect?.(false);
    stopWatching();
    if (!getCallSession().answeredAt) setCallSession({ unanswered: "You ended the call before it was answered." });
    endDemoCall("agent");
    return { ok: true };
  }

  /**
   * Saves how the call went. logHere: true means the page logs the call itself (demo and real calls).
   * notice: the outcome was not saved because the dialer had already logged the call; the page says so and moves on.
   * noteHere: true means the call was logged before the note was written, so the page saves the note on the lead.
   */
  async function wrapUp({ outcome, callbackAt = "", notes = "" }: { outcome: string; callbackAt?: string; notes?: string }): Promise<{ logHere: boolean; error?: string; notice?: string; noteHere?: boolean }> {
    const { mode, serverCallId } = getCallSession();
    if (mode !== "dialer" || !serverCallId) return { logHere: true };
    const late = notes.trim() ? { noteHere: true } : {};
    try {
      // The dialer settles an unanswered call itself, within seconds, and any call when the wrap-up time runs out: it then answers with
      // the call as it was logged, without this note.
      const saved = await dialer.wrapUp(serverCallId, { outcome, callbackAt, notes });
      return { logHere: false, ...(typeof saved?.notes === "string" && saved.notes !== notes.trim() ? late : {}) };
    } catch (error: any) {
      if (error?.status !== 409) return { logHere: false, error: error?.message || "The outcome was not saved. Try again." };
      // "Already logged", with another outcome than this one. One left to the carrier is what it saved.
      if (toDialerOutcome(outcome) === "auto") return { logHere: false, ...late };
      const logged = await dialer.get(serverCallId).catch(() => null);
      if (logged?.outcome === outcome) return { logHere: false, ...late };
      return { logHere: false, ...late, notice: `The dialer had already logged this call as ${logged?.outcome || "another outcome"}, so ${outcome} was not saved.` };
    }
  }

  /** Mutes or unmutes the caller's microphone on the call in progress. A demo call has no audio, so only the button changes. */
  function mute(on: boolean): void {
    const { active, mode } = getCallSession();
    if (!active) return;
    if (mode === "real") real.mute?.(on);
    else if (mode === "dialer") browserPhone?.mute(on);
    setCallSession({ muted: on });
  }

  return { modeFor, start, resume, end, wrapUp, mute };
}

// Real calls happen only in a build with VITE_CALLERWHALE_REAL_CALL_NUMBERS and a login token on the device (realCall.ts).
export const calling = createCalling({ dialer: defaultDialer, hasDialer: () => Boolean(dialerBase()), every: everyInterval, real: realCalls, browserPhone: { mute: setPhoneMuted, expect: expectOwnCall, problem: phoneProblem } });
