import { ROLES } from "./data.ts";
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
  return [...entries.values()].sort((a, b) => (b.startedAt || new Date(b.at).getTime()) - (a.startedAt || new Date(a.at).getTime()));
}

/** The dialer's calls to numbers that are not leads (dialer.typedCalls), as rows of the call log. */
export function typedCallEntries(calls, people = []) {
  return calls.map(call => ({
    id: call.id,
    leadId: null,
    typed: true,
    name: "",
    phone: call.phone,
    startedAt: Date.parse(call.started_at),
    answeredAt: call.answered_at ? Date.parse(call.answered_at) : null,
    endedAt: Date.parse(call.ended_at),
    endedBy: call.ended_by_contact ? "contact" : "agent",
    answered: Boolean(call.answered_at),
    outcome: call.outcome,
    agent: people.find(person => person.id === call.user_id)?.name || "Former member",
  }));
}

/** How long the two sides talked, in seconds: not the ringing, where the answer's time is known; null when there is nothing to tell. */
export function talkSeconds(call): number | null {
  if (call.answered === false || !Number.isFinite(call.startedAt) || !Number.isFinite(call.endedAt)) return null;
  return Math.max(0, Math.floor((call.endedAt - (call.answeredAt || call.startedAt)) / 1000));
}

export function callDuration(call) {
  const seconds = talkSeconds(call);
  if (seconds === null) return "";
  return Math.floor(seconds / 60) + ":" + String(seconds % 60).padStart(2, "0");
}
