// What was changed on a lead, its deal and its handoffs, in words. The server keeps every change (crm-core lead_history.go) and sends who, when,
// and what it went from and to; calls and notes are records of their own, which the pages already have.
import { shownAt } from "./data.ts";
import { knownAs } from "./remote/names.ts";

type Values = Record<string, any>;
export type HistoryEvent = { id: number | string; at: string; actor_id: string | null; actor: string; entity: string; action: string; was: Values; now: Values; changed: string[] };
export type HistoryItem = { id: string; leadId: string; actor: string; text: string; kind: string; time: string; occurredAt: string };

// A lead's other fields, which the server only names.
const FIELDS: Record<string, string> = {
  name: "name", address: "address", phone: "phone", email: "email", verdict: "phone quality", next_action: "next step", next_action_at: "callback", qualification: "answers",
  sent_to: "destination", value_amount: "property value", source: "source", show_number: "choice of who sees the phone number",
};
const ONE_LINE: Record<string, string> = {
  "lead.created": "Added this lead",
  "lead.shared": "Changed who outside the team sees this lead",
  "lead.shared_with_client": "Changed whether the client sees this lead",
  "deal.shared_with_client": "Changed whether the client sees this deal",
  "lead.merged": "Another copy of this lead was merged into it",
  "lead.unmerged": "Took a merged copy out of this lead again",
  "lead.emailed": "Sent an email",
  "handoff.accepted": "Accepted the handoff",
  "handoff.declined": "Declined the handoff",
  "handoff.cancelled": "Cancelled the handoff",
};

const amount = (value: any, currency: any): string => {
  if (value == null) return "nothing";
  try {
    return new Intl.NumberFormat("en-US", { style: "currency", currency: currency || "USD", maximumFractionDigits: 0 }).format(Number(value));
  } catch {
    return Number(value).toLocaleString("en-US");
  }
};
const day = (value: any): string => {
  const [year, month, date] = String(value).slice(0, 10).split("-").map(Number);
  return new Date(year, month - 1, date).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
};

/** One change in words, or "" when there is nothing in it for the page to say. */
export function changeText(event: HistoryEvent, nameOf: (_id: string) => string): string {
  const { action, entity, was = {}, now = {}, changed = [] } = event;
  if (ONE_LINE[action]) return ONE_LINE[action];
  if (action === "lead.imported") return "Added from the list " + now.list;
  if (action === "lead.in_list") return "Also found in the list " + now.list;
  const said: string[] = [];
  if (entity === "handoff") {
    if (action === "handoff.requested") said.push("Asked " + nameOf(now.to_user) + " to take this lead");
  } else if (entity === "deal") {
    if (action === "deal.created") return "Opened a deal: " + (now.amount == null ? "no offer yet" : amount(now.amount, now.currency)) + (now.stage ? ", " + now.stage : "");
    const currency = now.currency || was.currency;
    if (now.stage && now.stage !== was.stage) said.push("Deal moved from " + was.stage + " to " + now.stage + (now.outcome_reason ? " (" + now.outcome_reason + ")" : ""));
    if ("amount" in now) said.push("Offer changed from " + amount(was.amount, currency) + " to " + amount(now.amount, currency));
    if ("fee" in now) said.push("Expected fee changed from " + amount(was.fee, currency) + " to " + amount(now.fee, currency));
    if ("close_date" in now) said.push(now.close_date ? "Target close date set to " + day(now.close_date) : "Target close date removed");
  } else if (entity === "lead") {
    if (now.stage && now.stage !== was.stage) said.push("Stage changed from " + was.stage + " to " + now.stage);
    if ("assignee_id" in now) {
      if (!now.assignee_id) said.push("Taken back from " + nameOf(was.assignee_id));
      else said.push("Given to " + nameOf(now.assignee_id) + (was.assignee_id ? ", before with " + nameOf(was.assignee_id) : ""));
    }
    if ("priority" in now) said.push("Priority changed from " + was.priority + " to " + now.priority);
    if ("do_not_call" in now) said.push(now.do_not_call ? "Marked do not call" : "Do not call lifted");
    if ("archived_at" in now) said.push(now.archived_at ? "Archived" : "Brought back from the archive");
    const others = changed.map(field => FIELDS[field]).filter(Boolean);
    if (others.length) said.push("Changed the " + others.join(", "));
  }
  return said.join(". ");
}

const KINDS: Record<string, string> = { lead: "Lead", deal: "Deal", handoff: "Handoff" };

/** The server's changes as the pages list them, beside the calls and notes. */
export function historyItems(leadId: string, events: HistoryEvent[], nameOf: (_id: string) => string): HistoryItem[] {
  return events.flatMap(event => {
    const text = changeText(event, nameOf);
    if (!text) return [];
    return [{ id: "change-" + event.id, leadId, actor: knownAs(event.actor_id, event.actor || "Caller Whale"), text, kind: KINDS[event.entity] || "Lead", time: shownAt(event.at), occurredAt: event.at }];
  });
}

/** Everything that happened, newest first. Without the server's changes (the demo, offline) the list stays as it was. */
export function withChanges<T extends { occurredAt?: string }>(activities: T[], changes: HistoryItem[]): (T | HistoryItem)[] {
  if (!changes.length) return activities;
  return [...activities, ...changes].sort((a, b) => Date.parse(b.occurredAt || "") - Date.parse(a.occurredAt || "") || 0);
}
