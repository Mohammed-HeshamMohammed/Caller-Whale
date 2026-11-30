import { useEffect, useState } from "react";
import { DISPOSITIONS, answerIncoming, declineIncoming, dialLead, hangUp, phoneConnected, setStatus, skipWrapUp, startPhone, toggleMute, usePhone, wrapUp } from "./remote/phone.ts";
import { Button, Select } from "./ui.jsx";

const STATUSES = [["available", "Available"], ["break", "Break"], ["off", "Off"]];
const DEVICE_WORDS = { off: "Browser phone off", connecting: "Connecting the browser phone…", ready: "Browser phone ready", simulated: "Practice mode (no real calls)", error: "Browser phone not connected" };

function Elapsed({ since }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => { const timer = setInterval(() => setNow(Date.now()), 1000); return () => clearInterval(timer); }, []);
  const seconds = Math.max(0, Math.floor((now - since) / 1000));
  return <span className="phone-elapsed">{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, "0")}</span>;
}

/** The phone panel: the caller's status (which is also their attendance), the call they are on, and how it went. */
export function PhonePanel() {
  const phone = usePhone();
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState("");
  const [outcome, setOutcome] = useState("Reached");
  const [callbackAt, setCallbackAt] = useState("");
  const [notes, setNotes] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => { if (phoneConnected()) void startPhone(); }, []);
  useEffect(() => { if (phone.call || phone.wrapUp || phone.incoming) setOpen(true); }, [phone.call, phone.wrapUp, phone.incoming]);

  const choose = async status => {
    setMessage("");
    try { await setStatus(status); } catch (reason) { setMessage(reason?.message || "Your status could not be changed."); }
  };
  const finish = async event => {
    event.preventDefault();
    if (outcome === "Callback" && !callbackAt) { setMessage("Choose when to call back."); return; }
    setBusy(true); setMessage("");
    try {
      await wrapUp({ outcome, notes, ...(outcome === "Callback" ? { callback_at: new Date(callbackAt).toISOString() } : {}) });
      setOutcome("Reached"); setCallbackAt(""); setNotes("");
    } catch (reason) { setMessage(reason?.message || "How the call went could not be saved."); }
    setBusy(false);
  };

  if (!phoneConnected()) {
    return (
      <aside className="phone-panel phone-panel-closed" aria-label="Phone">
        <button type="button" className="phone-tab" onClick={() => setOpen(value => !value)} aria-expanded={open}>Phone</button>
        {open && <div className="phone-body"><p className="muted">Calling from the CRM is not connected yet. Your agency owner turns it on with Caller Whale.</p></div>}
      </aside>
    );
  }
  const label = phone.call ? `${phone.call.state === "talking" ? "On a call" : "Calling"}: ${phone.call.leadName}` : phone.wrapUp ? "How did it go?" : phone.incoming ? "Incoming call" : STATUSES.find(([key]) => key === phone.status)?.[1] || "Phone";
  return (
    <aside className={"phone-panel status-" + phone.status + (phone.call ? " on-call" : "")} aria-label="Phone">
      <button type="button" className="phone-tab" onClick={() => setOpen(value => !value)} aria-expanded={open}><span className="phone-dot" aria-hidden="true" />{label}</button>
      {open && (
        <div className="phone-body">
          <div className="phone-statuses" role="group" aria-label="Your status">
            {STATUSES.map(([key, words]) => <button key={key} type="button" aria-pressed={phone.status === key} disabled={Boolean(phone.call)} onClick={() => void choose(key)}>{words}</button>)}
          </div>
          <p className={"phone-device" + (phone.device === "error" ? " bad" : "")}>{DEVICE_WORDS[phone.device]}{phone.deviceError ? `: ${phone.deviceError}` : ""}{phone.device === "error" && <button type="button" className="text-button" onClick={() => void startPhone()}>Try again</button>}</p>
          {phone.incoming && (
            <div className="phone-call">
              <strong>A lead is calling</strong>
              <div className="phone-actions"><Button variant="primary" onClick={answerIncoming}>Answer</Button><Button onClick={declineIncoming}>Decline</Button></div>
            </div>
          )}
          {phone.call && (
            <div className="phone-call">
              <strong>{phone.call.leadName}</strong>
              <span className="muted">{phone.call.state === "dialing" ? "Dialing…" : phone.call.state === "ringing" ? "Ringing…" : "Talking"} · <Elapsed since={phone.call.startedAt} /></span>
              <div className="phone-actions">
                {phone.call.state === "talking" && <Button onClick={toggleMute}>{phone.muted ? "Unmute" : "Mute"}</Button>}
                <Button variant="danger-button" onClick={() => void hangUp()}>Hang up</Button>
              </div>
            </div>
          )}
          {phone.wrapUp && (
            <form className="phone-wrapup" onSubmit={finish}>
              <strong>How did the call with {phone.wrapUp.leadName} go?</strong>
              <label>Outcome<Select aria-label="Call outcome" value={outcome} onChange={event => setOutcome(event.target.value)}>{DISPOSITIONS.map(item => <option key={item} value={item}>{item}</option>)}</Select></label>
              {outcome === "Callback" && <label>Call back<input type="datetime-local" value={callbackAt} onChange={event => setCallbackAt(event.target.value)} /></label>}
              <label>Notes<textarea rows={2} maxLength={2000} value={notes} onChange={event => setNotes(event.target.value)} /></label>
              <div className="phone-actions"><Button variant="primary" disabled={busy}>{busy ? "Saving…" : "Save"}</Button><Button onClick={skipWrapUp}>Later</Button></div>
              <small className="muted">If you do not say, it counts as Reached after a few minutes.</small>
            </form>
          )}
          {message && <p className="notice bad" role="alert">{message}</p>}
        </div>
      )}
    </aside>
  );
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
  return <Button variant="primary" disabled={busy || Boolean(phone.call) || Boolean(phone.wrapUp) || lead.verdict === "Do not call"} onClick={() => void call()} title={lead.verdict === "Do not call" ? "This lead is do-not-call." : ""}>{phone.call?.leadID === lead.id ? "On the call" : busy ? "Calling…" : "Call"}</Button>;
}
