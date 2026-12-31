// The order leads are called in, one rule for the Calls queue, Auto dial and the Overview's suggestion (calls and texts, topic 2, section 6):
// callbacks whose time has come, people never called, people called before, and last the callbacks still to come.

import { CALL_OUTCOMES, today } from "./data.ts";
import { callMoment } from "./callLog.ts";
import { localKey } from "./next-step.ts";

export type QueueGroup = "due" | "new" | "before" | "later";
type Call = { at: string; outcome: string; startedAt?: number };
type Lead = { callback?: string; callbackDate?: string; calls?: Call[]; phone?: string; stage?: string; verdict?: string };

export const QUEUE_GROUPS: { id: QueueGroup; title: string }[] = [
  { id: "due", title: "Due now" },
  { id: "new", title: "Never called" },
  { id: "before", title: "Called before" },
  { id: "later", title: "Callbacks still to come" },
];

const HOUR = 3_600_000;
const DAY = 24 * HOUR;
// How often Auto dial calls one lead that nobody set a time for (D410's standard: 2 calls in 24 hours, 4 hours apart).
const GAP = 4 * HOUR;
const IN_A_DAY = 2;

/** Nobody can be called without a phone number, on a number that is wrong, or after asking not to be. A caller may see only the last digits
 * ("••• 6868", D163): the number is still there, and the dialer dials the real one. */
export function canBeCalled(lead: Lead): boolean {
  const phone = String(lead.phone || "");
  const known = /\d{7}/.test(phone.replace(/\D/g, "")) || /^•+\s*\d{2,}$/.test(phone.trim());
  return known && lead.stage !== "Closed" && lead.verdict !== "Do not call" && lead.verdict !== "Wrong number";
}

const callbackAt = (lead: Lead) => `${lead.callbackDate || today()}T${lead.callback}`;

/** A callback is due once its day and time have come; it stays marked until the lead is called again. */
export const callbackDue = (lead: Lead, now = localKey()): boolean => Boolean(lead.callback) && callbackAt(lead) <= now;

export function queueGroup(lead: Lead, now = localKey()): QueueGroup {
  if (lead.callback) return callbackDue(lead, now) ? "due" : "later";
  return lead.calls?.length ? "before" : "new";
}

/** Leads in the order they are called: the earliest callback first, and of people called before, the one left alone the longest. */
export function inCallingOrder<T extends Lead>(leads: T[], now = localKey(), listOf: (_lead: T) => number = () => 0): T[] {
  return leads
    .map((lead, index) => {
      const group = queueGroup(lead, now);
      return { lead, index, group: QUEUE_GROUPS.findIndex(item => item.id === group), list: listOf(lead), at: lead.callback ? callbackAt(lead) : lead.calls?.at(-1)?.at || "" };
    })
    .sort((a, b) => a.group - b.group || (a.at < b.at ? -1 : a.at > b.at ? 1 : 0) || a.list - b.list || a.index - b.index)
    .map(entry => entry.lead);
}

/** The lead the Overview offers: the first of the queue, with one the server picked from beyond what this device holds. */
export function nextToCall<T extends Lead>(leads: T[], picked?: T, now = localKey()): T | undefined {
  return inCallingOrder((picked && !leads.includes(picked) ? [...leads, picked] : leads).filter(canBeCalled), now)[0];
}

/** Whether Auto dial may call this lead now. A callback still to come waits for its time. Someone called before is called again only when
 * their last outcome comes back by itself (a voicemail the next day, "not interested" after three months, never a transfer), and never twice
 * within four hours or three times in a day. */
export function autoDials(lead: Lead, now = new Date(), key = localKey(now)): boolean {
  const group = queueGroup(lead, key);
  if (group !== "before") return group !== "later";
  const calls = lead.calls || [];
  const outcome = CALL_OUTCOMES.find(item => item.label === calls.at(-1)?.outcome);
  // "Wrong number" was said of a number that has been corrected since: with the wrong one the lead could not be called at all (canBeCalled).
  if (outcome && !outcome.recallDays && outcome.label !== "Wrong number") return false;
  const within = (time: number) => calls.filter(call => callMoment(call) > now.getTime() - time).length;
  return within(Math.max(GAP, (outcome?.recallDays || 0) * DAY)) === 0 && within(DAY) < IN_A_DAY;
}
