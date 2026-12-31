import { useState } from "react";
import { useCrm } from "./context.jsx";
import { capability } from "./model.ts";
import { phoneConnected, setStatus, startPhone, usePhone } from "./remote/phone.ts";

// D427: Taking calls (stored as "available"), Break, Meeting and Off. Only Taking calls is rung or places calls.
const STATUSES = [["available", "Taking calls"], ["break", "Break"], ["meeting", "Meeting"], ["off", "Off"]];
const STATUS_HINTS = {
  available: "You get calls and can call.",
  break: "A break from everything: no calls.",
  meeting: "Working, but no calls: reports, logs, leads and the rest are open.",
  off: "Your shift is over: no calls, and your time stops counting.",
};
const DEVICE_WORDS = { off: "Browser phone off", connecting: "Connecting the browser phone…", ready: "Browser phone ready", simulated: "Practice mode (no real calls)", error: "Browser phone not connected" };

/** The dot on the avatar: the person's status without opening the menu. */
export function PhoneStatusDot() {
  const phone = usePhone();
  if (!phoneConnected()) return null;
  return <span className={"phone-dot status-" + (phone.call ? "on-call" : phone.status)} aria-hidden="true" />;
}

/** The person's status (which is also their attendance), in the avatar menu. */
export function PhoneStatus() {
  const { state } = useCrm();
  const calls = capability(state, "call"); // somebody who only manages has the same statuses, for their hours, and no phone
  const phone = usePhone();
  const [message, setMessage] = useState("");
  if (!phoneConnected()) return null;
  const choose = async status => {
    setMessage("");
    try { await setStatus(status); } catch (reason) { setMessage(reason?.message || "Your status could not be changed."); }
  };
  return (
    <div className="phone-status">
      <div className="phone-statuses" role="group" aria-label="Your status">
        {STATUSES.map(([key, words]) => <button key={key} type="button" aria-pressed={phone.status === key} disabled={Boolean(phone.call)} onClick={() => void choose(key)}>{key === "available" && !calls ? "Working" : words}</button>)}
      </div>
      <p className="phone-status-hint">{phone.status === "available" && !calls ? "At work: your time is counted." : STATUS_HINTS[phone.status]}</p>
      {calls && <p className={"phone-device" + (phone.device === "error" ? " bad" : "")}>{DEVICE_WORDS[phone.device]}{phone.deviceError ? `: ${phone.deviceError}` : ""}{phone.device === "error" && <button type="button" className="text-button" onClick={() => void startPhone()}>Try again</button>}</p>}
      {message && <p className="notice bad" role="alert">{message}</p>}
    </div>
  );
}
