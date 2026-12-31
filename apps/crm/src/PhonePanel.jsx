import { wallTimeInstant } from "./data.ts";
import { useEffect, useLayoutEffect, useState } from "react";
import { createPortal } from "react-dom";
import { DISPOSITIONS, answerIncoming, declineIncoming, dialLead, hangUp, phoneConnected, skipWrapUp, startPhone, toggleMute, usePhone, wrapUp } from "./remote/phone.ts";
import { useCrm } from "./context.jsx";
import { capability } from "./model.ts";
import { useRing } from "./SoundCheck.jsx";
import { Button, Select, formatPhone } from "./ui.jsx";

function Elapsed({ since }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => { const timer = setInterval(() => setNow(Date.now()), 1000); return () => clearInterval(timer); }, []);
  const seconds = Math.max(0, Math.floor((now - since) / 1000));
  return <span className="phone-elapsed">{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, "0")}</span>;
}

/** The window open over the page while the phone rings. Everything outside it is dead to clicks, so the ringing call is drawn inside it. */
function useOpenWindow(ringing) {
  const [found, setFound] = useState(null);
  useLayoutEffect(() => {
    if (!ringing) return undefined;
    const look = () => setFound([...document.querySelectorAll("dialog.modal[open]")].at(-1) || null);
    look();
    const watch = new MutationObserver(look);
    watch.observe(document.body, { subtree: true, childList: true, attributeFilter: ["open"] });
    return () => { watch.disconnect(); setFound(null); };
  }, [ringing]);
  return found;
}

/** The phone panel: the call a person is on, and how it went. It shows only then; their status is in the avatar menu (PhoneStatus). */
export function PhonePanel() {
  const { state, navigate } = useCrm();
  const phone = usePhone();
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState("");
  const [outcome, setOutcome] = useState("Reached");
  const [callbackAt, setCallbackAt] = useState("");
  const [notes, setNotes] = useState("");
  const [busy, setBusy] = useState(false);
  useRing(Boolean((phone.call && !phone.call.answered) || (phone.incoming && !phone.incoming.answering)));
  const openWindow = useOpenWindow(Boolean(phone.incoming));
  const calls = capability(state, "call");
  useEffect(() => { if (phoneConnected()) void startPhone(calls); }, [calls]);
  useEffect(() => { if (phone.call || phone.wrapUp || phone.incoming) setOpen(true); }, [phone.call, phone.wrapUp, phone.incoming]);

  const finish = async event => {
    event.preventDefault();
    if (outcome === "Callback" && !callbackAt) { setMessage("Choose when to call back."); return; }
    setBusy(true); setMessage("");
    try {
      await wrapUp({ outcome, notes, ...(outcome === "Callback" ? { callback_at: wallTimeInstant(callbackAt) } : {}) });
      setOutcome("Reached"); setCallbackAt(""); setNotes("");
    } catch (reason) { setMessage(reason?.message || "How the call went could not be saved."); }
    setBusy(false);
  };

  const answer = async () => {
    setMessage("");
    setMessage(await answerIncoming());
  };

  if (!phone.call && !phone.wrapUp && !phone.incoming) return null;
  const caller = phone.incoming;
  const label = caller ? "Incoming call" : phone.call ? `${phone.call.state === "talking" ? "On a call" : "Calling"}: ${phone.call.leadName}` : "How did it go?";
  const openLead = id => id && state.leads.some(lead => lead.id === id) && <Button onClick={() => navigate("work/leads/" + id)}>Open lead</Button>;
  const panel = (
    <aside className="live-phone" aria-label="Phone">
      <button type="button" className="phone-tab" onClick={() => setOpen(value => !value)} aria-expanded={open}><span className={"phone-dot" + (phone.call ? " status-on-call" : "")} aria-hidden="true" />{label}</button>
      {open && (
        <div className="phone-body">
          {caller && (
            <div className="phone-call" role="alert">
              <strong>{caller.id ? caller.name || formatPhone(caller.phone) || "Unknown number" : "Someone is calling"}</strong>
              <span className="muted">{caller.answering ? "Connecting…" : [caller.name && formatPhone(caller.phone), caller.id && !caller.leadID && "Not one of your leads", caller.to && "To " + formatPhone(caller.to)].filter(Boolean).join(" · ") || "Checking who it is…"}</span>
              <div className="phone-actions"><Button variant="primary" disabled={caller.answering} onClick={() => void answer()}>Answer</Button><Button onClick={declineIncoming}>Decline</Button>{openLead(caller.leadID)}</div>
            </div>
          )}
          {phone.call && (
            <div className="phone-call">
              <strong>{phone.call.leadName}</strong>
              <span className="muted">{phone.call.state === "dialing" ? "Dialing…" : phone.call.state === "ringing" ? "Ringing…" : "Talking"} · <Elapsed since={phone.call.startedAt} /></span>
              <div className="phone-actions">
                {phone.call.state === "talking" && <Button onClick={toggleMute}>{phone.muted ? "Unmute" : "Mute"}</Button>}
                <Button variant="danger-button" onClick={() => void hangUp()}>Hang up</Button>
                {phone.call.incoming && openLead(phone.call.leadID)}
              </div>
            </div>
          )}
          {phone.wrapUp && (
            <form className="phone-wrapup" onSubmit={finish}>
              <strong>How did the call with {phone.wrapUp.leadName} go?</strong>
              <label>Outcome<Select aria-label="Call outcome" value={outcome} onChange={event => setOutcome(event.target.value)}>{DISPOSITIONS.map(item => <option key={item} value={item}>{item}</option>)}</Select></label>
              {outcome === "Callback" && <label>Call back<input type="datetime-local" value={callbackAt} onChange={event => setCallbackAt(event.target.value)} /></label>}
              <label>Notes<textarea rows={2} maxLength={2000} value={notes} onChange={event => setNotes(event.target.value)} /></label>
              <div className="phone-actions"><Button type="submit" variant="primary" disabled={busy}>{busy ? "Saving…" : "Save"}</Button><Button onClick={skipWrapUp}>Later</Button></div>
              <small className="muted">If you do not say, it counts as Reached after a few minutes.</small>
            </form>
          )}
          {message && <p className="notice bad" role="alert">{message}</p>}
        </div>
      )}
    </aside>
  );
  return openWindow ? createPortal(panel, openWindow) : panel;
}

/** The Call button on a lead: the phone service dials the lead's number and puts the call through to this browser. */
export function CallButton({ lead, notify }) {
  const phone = usePhone();
  const [busy, setBusy] = useState(false);
  if (!phoneConnected() || !lead?.phone) return null;
  const call = async () => {
    setBusy(true);
    try { await dialLead(lead.id, lead.name); }
    catch (reason) { notify?.(reason?.message || "The call could not be placed."); }
    setBusy(false);
  };
  return <Button variant="primary call-action" disabled={busy || Boolean(phone.call) || Boolean(phone.wrapUp) || lead.verdict === "Do not call"} onClick={() => void call()} title={lead.verdict === "Do not call" ? "This lead is do-not-call." : ""}>{phone.call?.leadID === lead.id ? "On the call" : busy ? "Calling…" : "Call"}</Button>;
}
