import { useEffect, useRef, useState } from "react";
import { Backspace, Microphone, MicrophoneSlash, Phone, PhoneDisconnect, X } from "@phosphor-icons/react";
import { useCrm } from "./context.jsx";
import { capability, visibleLeads } from "./model.ts";
import { clearCallOutcome, isRinging, useCallSession, waitingLabel } from "./callSession.ts";
import { calling } from "./calling.ts";
import { callLimitNote, dialerTarget } from "./dialer.ts";
import { CallTimer } from "./CallTimer.jsx";
import { dialer, dialerBase } from "./remote/dialer.ts";
import { usePhone } from "./remote/phone.ts";
import { MicMeter, SoundCheck, SoundRow, useMicAccess, useRing } from "./SoundCheck.jsx";
import { Button, usePresence } from "./ui.jsx";

const KEYS = [["1", ""], ["2", "ABC"], ["3", "DEF"], ["4", "GHI"], ["5", "JKL"], ["6", "MNO"], ["7", "PQRS"], ["8", "TUV"], ["9", "WXYZ"], ["*", ""], ["0", ""], ["#", ""]];

export function PhoneDialer() {
  const { state, navigate, notify, route } = useCrm();
  const session = useCallSession();
  const [open, setOpen] = useState(false);
  const [number, setNumber] = useState("");
  const root = useRef(null);
  const trigger = useRef(null);
  const input = useRef(null);
  const presence = usePresence(open);
  const allowed = capability(state, "call");
  const busy = session.active || session.awaitingOutcome;
  const linkedLead = visibleLeads(state).find(item => item.id === session.lead?.id);
  const contactVisible = session.lead?.adHoc || linkedLead;
  const target = dialerTarget(state, number);
  const padMode = calling.modeFor(state, target.lead || { adHoc: true });
  // Calls to numbers that are not leads are off until a manager turns them on (D402). Until the server has said, it is left to answer.
  const [pad, setPad] = useState(null);
  const [saving, setSaving] = useState(false);
  const [checking, setChecking] = useState(false);
  const phone = usePhone();
  const signedIn = Boolean(state.remote && dialerBase());
  const padOff = Boolean(number && target.lead?.adHoc && padMode === "dialer" && pad && !pad.on);
  const micAccess = useMicAccess(open && signedIn && allowed);
  // Whichever page placed the call, it is heard ringing from here.
  useRing(isRinging(session));

  useEffect(() => {
    setOpen(false);
    setNumber("");
  }, [state.role, allowed]);
  // The pad is where the phone panel shows a call (PhonePanel), so it gives way when one rings.
  const ringing = Boolean(phone.incoming);
  useEffect(() => {
    if (ringing) setOpen(false);
  }, [ringing]);
  // The sound check closes its microphone with the pad, and gives way to a call.
  useEffect(() => {
    if (!open || busy) setChecking(false);
  }, [open, busy]);
  useEffect(() => {
    if (!open || !signedIn || !allowed) return undefined;
    let live = true;
    dialer.dialPad().then(value => live && setPad(value)).catch(() => live && setPad(null));
    return () => {
      live = false;
    };
  }, [open, signedIn, allowed, state.remote?.organizationId]);
  useEffect(() => {
    if (!open) return;
    if (!busy) input.current?.focus({ preventScroll: true });
    else root.current?.querySelector(".phone-panel button")?.focus({ preventScroll: true });
  }, [open, busy, session.active]);
  useEffect(() => {
    if (!open) return undefined;
    const outside = event => {
      if (!root.current?.contains(event.target)) setOpen(false);
    };
    const keyboard = event => {
      if (event.key === "Escape") {
        setOpen(false);
        trigger.current?.focus({ preventScroll: true });
      }
    };
    document.addEventListener("pointerdown", outside);
    document.addEventListener("keydown", keyboard);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("keydown", keyboard);
    };
  }, [open]);

  if (!allowed) return null;
  function close() {
    setOpen(false);
    trigger.current?.focus({ preventScroll: true });
  }
  async function start(event) {
    event.preventDefault();
    if (busy || !state.online || target.error || padOff) return;
    const started = await calling.start(state, target.lead);
    if (!started.ok) notify(started.error || "The call did not start");
    else notify(started.mode === "demo" ? "Demo call started — no real number is dialed" : "Calling " + (target.lead.adHoc ? target.lead.phone : target.lead.name));
  }
  // Hanging up here also hangs up a dialer or real call, not only the screen.
  async function hangUp() {
    const ended = await calling.end();
    if (!ended.ok) notify(ended.error);
  }
  async function turnOn() {
    setSaving(true);
    try {
      setPad(await dialer.setDialPad("me", true));
      notify("You can now call numbers that are not leads");
    } catch (error) {
      notify(error?.message || "That could not be turned on. Try again.");
    }
    setSaving(false);
  }
  // A call to a number that is not a lead needs no outcome; someone who asked for no more calls goes on the do-not-call list.
  async function finish(outcome) {
    if (session.mode === "dialer") {
      setSaving(true);
      const saved = await calling.wrapUp({ outcome });
      setSaving(false);
      if (outcome === "Do not call") {
        if (saved.error) return notify(saved.error);
        notify(saved.notice || session.lead.phone + " is on your do-not-call list");
        setNumber("");
      }
    }
    clearCallOutcome();
  }
  function workspace() {
    if (!route.startsWith("work/calls")) navigate("work/calls/" + encodeURIComponent(session.lead?.id || ""));
    else if (route.includes("?")) navigate(route.split("?")[0]);
    close();
  }

  return (
    <div className="phone-dialer" ref={root}>
      {presence.mounted && <section id="phone-dial-pad" className={"phone-panel" + (presence.leaving ? " leaving" : "")} role="dialog" aria-label="Phone dial pad" aria-hidden={!open} inert={!open}>
        <header className="phone-panel-head">
          <h2>{busy ? session.active ? (session.answeredAt ? "On a call" : "Calling") : "Call ended" : checking ? "Sound check" : "Dial pad"}</h2>
          <button type="button" className="phone-close" aria-label="Close dial pad" onClick={close}><X size={18} /></button>
        </header>
        {busy ? <div className="phone-current-call">
          <span className={"phone-call-icon" + (session.awaitingOutcome ? " is-ended" : "")}><Phone size={25} weight="fill" /></span>
          <strong>{contactVisible ? session.lead?.adHoc ? session.lead.phone : linkedLead?.name : "Current call"}</strong>
          {linkedLead && <p>{linkedLead.phone}</p>}
          {!session.answeredAt ? <p className="muted" role="status">{session.active ? waitingLabel(session) : session.unanswered}</p> : <CallTimer key={session.startedAt} startedAt={session.answeredAt} endedAt={session.endedAt} />}
          {session.active && session.answeredAt && phone.mic && !session.muted && <span className="phone-call-mic"><Microphone size={15} /><MicMeter stream={phone.mic} /></span>}
          {session.active && session.trouble && <p className="muted" role="alert">{session.trouble}</p>}
          {session.lead?.adHoc && <small className="muted">This number is not linked to a lead.</small>}
          {session.mode === "dialer" && callLimitNote(session.lead?.phone) && <small className="muted">{callLimitNote(session.lead.phone)}</small>}
          {session.active ? <>
            {session.mode !== "demo" && session.answeredAt && <Button icon={session.muted ? MicrophoneSlash : Microphone} aria-pressed={Boolean(session.muted)} onClick={() => calling.mute(!session.muted)}>{session.muted ? "Muted · Unmute" : "Mute"}</Button>}
            <Button variant="danger-button" icon={PhoneDisconnect} onClick={hangUp}>{session.mode === "demo" ? "End demo call" : "End call"}</Button>
          </> : session.lead?.adHoc ? <>
            <Button variant="primary" disabled={saving} onClick={() => finish("Done")}>Done</Button>
            {session.mode === "dialer" && session.answeredAt && <button type="button" className="text-button" disabled={saving} onClick={() => finish("Do not call")}>They asked not to be called again</button>}
          </> : <>
            <p className="muted">Record the current call's outcome before dialing again.</p>
            <Button variant="primary" onClick={workspace}>Record call outcome</Button>
          </>}
          {session.active && linkedLead && <button type="button" className="text-button" onClick={workspace}>Open call workspace</button>}
        </div> : checking ? <SoundCheck onDone={() => setChecking(false)} /> : <form onSubmit={start}>
          <div className="phone-number-entry">
            <input ref={input} aria-label="Phone number" inputMode="tel" autoComplete="off" placeholder="Enter a number" maxLength={28} value={number} onChange={event => setNumber(event.target.value.replace(/[^\d+*# ()-]/g, ""))} />
            <button type="button" className="phone-close" aria-label="Delete last digit" disabled={!number} onClick={() => setNumber(value => value.slice(0, -1))}><Backspace size={20} /></button>
          </div>
          <p className="phone-number-context" role="status">{!state.online ? "Connect to start a call." : number ? target.error || (padOff ? "Calls to numbers that are not leads are off." + (pad.can_change ? "" : " Your manager can turn them on.") : target.lead.adHoc ? "Number not linked to a lead" : target.lead.name) : "Type, paste, or use the keypad."}</p>
          <div className="phone-keypad" aria-label="Number keypad">
            {KEYS.map(([digit, letters]) => <button key={digit} type="button" aria-label={digit + (letters ? " " + letters : "")} onClick={() => setNumber(value => (value + digit).slice(0, 28))}><span>{digit}</span>{letters && <small>{letters}</small>}</button>)}
          </div>
          <div className="phone-dial-actions">
            <button type="button" className="phone-plus" aria-label="Add international prefix" onClick={() => setNumber(value => value.startsWith("+") ? value : "+" + value)}>+</button>
            {padOff && pad.can_change
              ? <button type="button" className="button primary" disabled={saving || !state.online} onClick={turnOn}>Turn on for me</button>
              : <button type="submit" className="button primary" disabled={!state.online || Boolean(target.error) || padOff}><Phone size={18} />{padMode === "demo" ? "Start demo call" : "Start call"}</button>}
            <button type="button" className="phone-clear" disabled={!number} onClick={() => setNumber("")}>Clear</button>
          </div>
          {padMode === "dialer" && <SoundRow access={micAccess} onCheck={() => setChecking(true)} />}
          {padMode === "demo" && <p className="demo-note">No number is dialed and no microphone is used.</p>}
        </form>}
      </section>}
      <button ref={trigger} type="button" className={"phone-launcher" + (open ? " is-open" : "")} aria-label={open ? "Close phone dial pad" : "Open phone dial pad"} title={busy ? session.active ? "Phone · Call in progress" : session.lead?.adHoc ? "Phone · Call ended" : "Phone · Outcome needed" : "Phone dial pad"} aria-expanded={open} aria-controls="phone-dial-pad" onClick={() => setOpen(value => !value)}>
        <Phone size={25} weight="fill" />
        {busy && <span className={"phone-launcher-status" + (session.awaitingOutcome ? " is-ended" : "")} />}
      </button>
    </div>
  );
}
