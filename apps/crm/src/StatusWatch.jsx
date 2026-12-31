import { shownAt } from "./data.ts";
import { useEffect, useRef, useState } from "react";
import { Coffee } from "@phosphor-icons/react";
import { api } from "./remote/api.ts";
import { phoneConnected, phoneState, setStatus, stillOpen, stopWorking, usePhone } from "./remote/phone.ts";
import { useCrm } from "./context.jsx";
import { capability } from "./model.ts";
import { useCallSession } from "./callSession.ts";
import { endPassed, nowIn, shiftEnd } from "./status-time.ts";
import { WORK_EVENTS, idleFor, stopsNow, worked } from "./work-clock.ts";

// D427, D451: the person's status switches on its own by the agency's rules (Settings → Statuses), and Break shows its own screen.
//   * Taking calls with nothing done in the app for idle_break_minutes (and no call): Break, from the last thing they did, so those
//     minutes are not counted. In a Meeting, after an hour.
//   * The phone service hears every minute that the app is open. When it no longer does, it sends the person Off, from when they stopped.
//   * The end of the person's own shift (after its grace minutes), while the app is open: Off, once, so working late stays possible.

const RECHECK = 30 * 1000;
const SEEN_EVERY = 55 * 1000;

const sinceWords = since => {
  if (!since) return "";
  const minutes = Math.max(0, Math.floor((Date.now() - since) / 60000));
  const clock = shownAt(since, { hour: "2-digit", minute: "2-digit" });
  return `Since ${clock} · ${minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`}`;
};

export function StatusWatch() {
  const { state, notify } = useCrm();
  const phone = usePhone();
  const [rules, setRules] = useState(null);
  const [hidden, setHidden] = useState(false);
  const [, tick] = useState(0);
  const lastSeen = useRef(null);
  const toldOpen = useRef(0);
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

  useEffect(() => {
    const active = () => worked();
    WORK_EVENTS.forEach(name => window.addEventListener(name, active, { passive: true, capture: true }));
    return () => WORK_EVENTS.forEach(name => window.removeEventListener(name, active, { capture: true }));
  }, []);

  // A call is work from its start to its end, where the time to say how it went starts.
  const session = useCallSession();
  const calling = Boolean(phone.call || phone.incoming || session.active);
  const onCall = useRef(calling);
  onCall.current = calling;
  useEffect(() => {
    if (!calling) return undefined;
    worked();
    return () => worked();
  }, [calling]);

  // A new status is told at once that the app is open, and a new Break shows the screen again.
  useEffect(() => {
    toldOpen.current = 0;
    if (phone.status === "break") setHidden(false);
  }, [phone.status, phone.statusSince]);

  useEffect(() => {
    if (!phoneConnected()) return undefined;
    // The phone service may have sent them Off already, while this page slept.
    const stopped = (was, words) => {
      const is = phoneState().status;
      if (is === was) return;
      if (is === "break") notify(words);
      else if (is === "off" && was !== "break") notify("You're Off now, so your time stopped. Choose a status in the menu under your picture to go on.");
    };
    const check = async () => {
      tick(value => value + 1);
      const now = live.current;
      if (onCall.current) worked();
      const idle = idleFor();
      if (!onCall.current && rules && stopsNow(now.status, idle, rules.idle_break_minutes)) {
        const meeting = now.status === "meeting"; // its hour may have been spent in it, so it is counted up to now
        try {
          await stopWorking(meeting ? 0 : idle);
          stopped(now.status, meeting ? "An hour in a Meeting with nothing done here, so you're on Break." : "Nothing done here for a while, so you're on Break. That time is not counted.");
        } catch { /* tried again at the next check */ }
        return;
      }
      if (now.status !== "off" && Date.now() - toldOpen.current >= SEEN_EVERY) {
        toldOpen.current = Date.now();
        try {
          await stillOpen(idle);
          stopped(now.status, "You're on Break."); // chosen in another tab
        } catch { /* said again in a minute */ }
      }
      if (onCall.current || now.wrapUp || !rules?.off_after_shift || !rules.schedule) return;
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
    // Back from another tab, or awake again: it looks at once.
    const back = () => { if (document.visibilityState === "visible") void check(); };
    document.addEventListener("visibilitychange", back);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", back);
    };
  }, [rules, notify, phone.status, phone.statusSince]);

  if (phone.status !== "break" || hidden || phone.call) return null;
  return (
    <div className="break-screen" role="dialog" aria-modal="true" aria-labelledby="break-screen-title">
      <div className="break-card">
        <Coffee size={40} weight="duotone" aria-hidden="true" />
        <h2 id="break-screen-title">You're on break</h2>
        <p className="muted">{sinceWords(phone.statusSince) || "Everything stops until you come back."}</p>
        <p>Your time is not counted until you're back.{capability(state, "call") ? " No calls reach you, and you can't place any." : ""} Everything waits for you.</p>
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
