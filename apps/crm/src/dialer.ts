import { canEditLead, capability, visibleLeads } from "./model.ts";
import { phoneNumberKey as dialNumberKey } from "./phone.ts";
export { phoneNumberKey as dialNumberKey } from "./phone.ts";

/** What to tell the caller about how long a call may last: outside +1 the phone service ends it (timeLimit in services/telnyx/calls.go). */
export function callLimitNote(phone) {
  return /^\s*\+(?!\s*1)/.test(String(phone || "")) ? "Calls outside the US and Canada end after 30 minutes." : "";
}

/**
 * Who "Call again" calls: the call's lead, by its record. Its number may be hidden from this person, and the server dials the whole one all
 * the same. A call with no lead, or one that went to another number of the lead, is called by the number, when it is shown.
 */
export function callAgainTarget(state, call) {
  if (!capability(state, "call")) return { error: "Calling is outside this role." };
  const phone = call.phone || "";
  const whole = phone.replace(/\D/g, "").length >= 7;
  const lead = call.leadId && visibleLeads(state).find(item => item.id === call.leadId);
  if (!lead) return whole || !call.leadId ? dialerTarget(state, phone) : { error: "Open the lead to call it again." };
  if (["Do not call", "Wrong number"].includes(lead.verdict) || lead.stage === "Closed") return { error: "Calling is unavailable for this lead." };
  if (!canEditLead(state, lead.id)) return { error: "This lead is outside your calling scope." };
  if (whole && dialNumberKey(phone) !== dialNumberKey(lead.phone)) return dialerTarget(state, phone);
  return lead.phone ? { lead } : { error: "This lead has no phone number." };
}

/** Resolve a typed number without creating a lead or bypassing an existing contact's calling restrictions. */
export function dialerTarget(state, number) {
  if (!capability(state, "call")) return { error: "Calling is outside this role." };
  const digits = String(number).replace(/\D/g, "");
  if (digits.length < 7 || digits.length > 15 || !/^\+?[\d ()*#-]+$/.test(number)) return { error: "Enter a phone number with 7–15 digits." };
  const matches = state.leads.filter(item => dialNumberKey(item.phone) === dialNumberKey(number));
  if (matches.some(item => ["Do not call", "Wrong number"].includes(item.verdict) || item.stage === "Closed")) return { error: "Calling is unavailable for this number." };
  if (matches.length) {
    const lead = visibleLeads(state).find(item => matches.some(match => match.id === item.id) && canEditLead(state, item.id));
    return lead ? { lead } : { error: "This number is outside your calling scope." };
  }
  return { lead: { id: "manual-" + crypto.randomUUID(), name: "Dialed number", phone: number.trim(), address: "", adHoc: true } };
}
