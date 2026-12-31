// When the person last did something in the CRM, in any of its tabs (D451): their working time is counted up to then. A press, a key, a
// scroll by hand or a call is something; a mouse that only passes over the page, or a page left open, is not.

const KEY = "callerwhale.full-crm.worked-at";
const WRITE_MS = 5000; // the other tabs learn of it at most this often
export const WORK_EVENTS = ["pointerdown", "keydown", "wheel", "touchstart"];
/** In a Meeting the CRM need not be touched, but not for longer than this. */
export const MEETING_IDLE_MINUTES = 60;

const kept = (): number => {
  try {
    return Number(window.localStorage.getItem(KEY)) || 0;
  } catch {
    return 0;
  }
};

let last = 0;
let written = 0;

export function worked(now: number = Date.now()): void {
  last = now;
  if (now - written < WRITE_MS && written <= now) return;
  written = now;
  try {
    window.localStorage.setItem(KEY, String(now));
  } catch {
    /* only this tab knows */
  }
}

/** How long nothing was done, in milliseconds. A page opened again goes on from what its last one knew. */
export function idleFor(now: number = Date.now()): number {
  if (!last) last = kept() || now;
  return Math.max(0, now - Math.max(last, Math.min(kept(), now)));
}

/** Whether their work stops now: too long with nothing done for the status they are in, by the agency's minutes (0: never). */
export function stopsNow(status: string, idle: number, breakMinutes: number): boolean {
  const limit = !breakMinutes ? 0 : status === "available" ? breakMinutes : status === "meeting" ? Math.max(breakMinutes, MEETING_IDLE_MINUTES) : 0;
  return limit > 0 && idle >= limit * 60000;
}
