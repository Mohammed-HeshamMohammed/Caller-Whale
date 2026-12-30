import { shownAt } from "./data.ts";
import { useEffect, useRef, useState } from "react";
import { Coffee } from "@phosphor-icons/react";
import { api } from "./remote/api.ts";
import { phoneConnected, setStatus, usePhone } from "./remote/phone.ts";
import { useCrm } from "./context.jsx";
import { endPassed, nowIn, shiftEnd } from "./status-time.ts";

// D427: the person's status switches on its own by the agency's rules (Settings → Statuses), and Break shows its own screen.
//   * Taking calls with no activity in the app for idle_break_minutes (and no call or wrap-up): Break.
//   * The end of the person's own shift (after its grace minutes), while the app is open: Off, once, so working late stays possible.

const RECHECK = 30 * 1000;

const sinceWords = since => {
  if (!since) return "";
  const minutes = Math.max(0, Math.floor((Date.now() - since) / 60000));
  const clock = shownAt(since, { hour: "2-digit", minute: "2-digit" });
  return `Since ${clock} · ${minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`}`;
};

export function StatusWatch() {
  const { notify } = useCrm();
  const phone = usePhone();
  const [rules, setRules] = useState(null);
  const [hidden, setHidden] = useState(false);
  const [, tick] = useState(0);
  const lastActive = useRef(Date.now());
  const lastSeen = useRef(null);
  const live = useRef(phone);
  live.current = phone;

  // The rules and the person's own shift, read now and every 5 minutes.
  useEffect(() => {
    if (!phoneConnected()) return undefined;
    let on = true;
    const load = () => api.myShift().then(answer => on && setRules(answer), () => {});
    load();
    const timer = setInterval(load, 5 * 60 * 1000);
    return () => {
      on = false;
      clearInterval(timer);
    };
  }, []);

  // Activity in the app: any key, click, scroll or move.
  useEffect(() => {
    const active = () => {
      lastActive.current = Date.now();
    };
    const events = ["pointerdown", "pointermove", "keydown", "wheel", "touchstart"];
    events.forEach(name => window.addEventListener(name, active, { passive: true }));
    return () => events.forEach(name => window.removeEventListener(name, active));
  }, []);

  // A call or its wrap-up is activity too.
  useEffect(() => {
    if (phone.call || phone.wrapUp || phone.incoming) lastActive.current = Date.now();
  }, [phone.call, phone.wrapUp, phone.incoming]);

  // A new Break shows the screen again.
  useEffect(() => {
    if (phone.status === "break") setHidden(false);
  }, [phone.status]);

  useEffect(() => {
    if (!rules) return undefined;
    const check = async () => {
      tick(value => value + 1);
      const now = live.current;
      if (now.call || now.wrapUp || now.incoming) return;
      const idle = rules.idle_break_minutes;
      if (now.status === "available" && idle > 0 && Date.now() - lastActive.current >= idle * 60000) {
        try {
          await setStatus("break");
          notify(`No activity for ${idle} minutes, so you're on Break. Calls stopped.`);
        } catch { /* tried again at the next check */ }
        return;
      }
      if (!rules.off_after_shift || !rules.schedule) return;
      const at = nowIn(rules.schedule.time_zone);
      const end = shiftEnd(rules.schedule, at.day);
      const before = lastSeen.current;
      lastSeen.current = at;
      // Only when the end passes while the app is open, so someone who goes back on after it is not sent Off again.
      if (!endPassed(before, at, end)) return;
      if (now.status === "off") return;
      try {
        await setStatus("off");
        notify("Your shift is over, so you're Off. Choose Taking calls in your menu to keep working.");
      } catch { /* the next end of shift tries again */ }
    };
    void check();
    const timer = setInterval(() => void check(), RECHECK);
    return () => clearInterval(timer);
  }, [rules, notify]);

  if (phone.status !== "break" || hidden || phone.call) return null;
  return (
    <div className="break-screen" role="dialog" aria-modal="true" aria-labelledby="break-screen-title">
      <div className="break-card">
        <Coffee size={40} weight="duotone" aria-hidden="true" />
        <h2 id="break-screen-title">You're on break</h2>
        <p className="muted">{sinceWords(phone.statusSince) || "Calls are stopped until you come back."}</p>
        <p>No calls reach you, and you can't place any. Everything waits until you're back.</p>
        <div className="row">
          <button type="button" className="button primary" autoFocus onClick={() => void setStatus("available").catch(reason => notify(reason?.message || "Your status could not be changed."))}>
            Back to work
          </button>
          <button type="button" className="button" onClick={() => setHidden(true)}>
            Stay on break and look around
          </button>
        </div>
      </div>
    </div>
  );
}
