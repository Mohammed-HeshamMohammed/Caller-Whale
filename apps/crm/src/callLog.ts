import { CALL_OUTCOMES, ROLES } from "./data.ts";
import { visibleLeads } from "./model.ts";

export function visibleCallLog(state) {
  const leads = visibleLeads(state);
  const byId = new Map<any, any>(leads.map(lead => [lead.id, lead]));
  const entries = new Map<any, any>((state.callLog || [])
    // The dialer already answered with only the typed calls this person may see.
    .filter(call => call.leadId ? byId.has(call.leadId) : call.typed || call.agent === ROLES[state.role].person)
    .map(call => [call.id, { ...call, name: byId.get(call.leadId)?.name || call.name, outcome: call.leadId ? "Outcome not recorded" : (call.typed && call.outcome) || (call.answered === false ? "Not answered" : "Completed") }]));
  for (const lead of leads) {
    for (const call of lead.calls || []) {
      entries.set(call.id, { ...entries.get(call.id), ...call, leadId: lead.id, name: lead.name, phone: call.phone || entries.get(call.id)?.phone || lead.phone });
    }
  }
  return [...entries.values()].sort((a, b) => callMoment(b) - callMoment(a));
}

/** The dialer's calls to and from numbers that are not leads (dialer.typedCalls), as rows of the call log. */
export function typedCallEntries(calls, people = []) {
  return calls.map(call => ({
    id: call.id,
    leadId: null,
    typed: true,
    name: "",
    phone: call.phone,
    direction: call.direction || "outgoing",
    recordingId: call.recording_url ? call.id : "",
    startedAt: Date.parse(call.started_at),
    answeredAt: call.answered_at ? Date.parse(call.answered_at) : null,
    endedAt: Date.parse(call.ended_at),
    endedBy: call.ended_by_contact ? "contact" : "agent",
    answered: Boolean(call.answered_at),
    outcome: call.outcome,
    agentId: call.user_id || "",
    agent: people.find(person => person.id === call.user_id)?.name || "Former member",
  }));
}

/** When a call was, in milliseconds. */
export const callMoment = call => call.startedAt || new Date(call.at).getTime();

/** "incoming", "outgoing", or "" for a call nothing says it about: one logged by hand, or from an imported history. */
export const callDirection = (call): string => call.direction || call.details?.direction || "";

/** Who handled a call, for the page's filter: the person, or the name alone on calls that came with no more than a name. */
export const callAgent = (call): string => call.agentId || call.agent || "";

/** How long the two sides talked, in seconds: not the ringing, where the answer's time is known; null when there is nothing to tell. */
export function talkSeconds(call): number | null {
  // The dialer measured its own calls to leads.
  if (Number.isFinite(call.details?.talk_seconds)) return call.details.answered === false ? null : call.details.talk_seconds;
  if (call.answered === false || !Number.isFinite(call.startedAt) || !Number.isFinite(call.endedAt)) return null;
  return Math.max(0, Math.floor((call.endedAt - (call.answeredAt || call.startedAt)) / 1000));
}

/** "Reached" is the dialer's own word for a person who answered, when the caller chose no closer one. */
export const reachedSomeone = (call): boolean => call.outcome === "Reached" || CALL_OUTCOMES.find(item => item.label === call.outcome)?.meaning === "reached";

/** What some calls add up to, the way the server counts a period's (myReport in services/crm-core/pages_mine.go). */
export function callTotals(calls) {
  const missed = calls.filter(call => call.outcome === "Missed call").length;
  return { calls: calls.length - missed, reached: calls.filter(reachedSomeone).length, missed, seconds: calls.reduce((sum, call) => sum + (talkSeconds(call) || 0), 0) };
}

export function callDuration(call) {
  const seconds = talkSeconds(call);
  if (seconds === null) return "";
  return Math.floor(seconds / 60) + ":" + String(seconds % 60).padStart(2, "0");
}

const DAY = 86400000;
const midnight = (days = 0) => new Date(new Date().setHours(0, 0, 0, 0) + days * DAY + DAY / 2).setHours(0, 0, 0, 0); // noon first: a day may have 23 or 25 hours

/** The moments a period begins and ends (0: open), by this device's days: a week and a month are the last 7 and 30 days, today included. */
export function callPeriod(range: string, first = "", last = ""): { from: number; to: number } {
  const day = (value: string) => (value ? new Date(value + "T00:00").getTime() : 0);
  if (range === "dates") return { from: day(first), to: last ? new Date(day(last) + DAY + DAY / 2).setHours(0, 0, 0, 0) : 0 };
  return { from: range === "today" ? midnight() : range === "week" ? midnight(-6) : range === "month" ? midnight(-29) : 0, to: 0 };
}

/**
 * The calls that match what the page is asked for. The same rules as the server's (myCalls in services/crm-core/pages_mine.go): it says how many
 * there are, and these are the rows shown.
 */
export function matchingCalls(entries, { from = 0, to = 0, outcome = "", agent = "", direction = "", term = "" }) {
  const words = term.trim().toLowerCase();
  const digits = /^[\d+()\-. ]+$/.test(words) ? words.replace(/\D/g, "") : "";
  return entries.filter(call =>
    callMoment(call) >= from &&
    (!to || callMoment(call) < to) &&
    (!outcome || call.outcome === outcome) &&
    (!agent || callAgent(call) === agent) &&
    (!direction || callDirection(call) === direction) &&
    (!words || [call.name, call.phone, call.outcome, call.notes].filter(Boolean).join(" ").toLowerCase().includes(words) ||
      (digits.length > 2 && String(call.phone || "").replace(/\D/g, "").includes(digits))));
}
