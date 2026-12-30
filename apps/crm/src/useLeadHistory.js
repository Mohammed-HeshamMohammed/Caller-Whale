import { useEffect, useMemo, useState } from "react";
import { useCrm } from "./context.jsx";
import { api } from "./remote/api.ts";
import { historyItems } from "./lead-history.ts";

const NONE = [];

/**
 * What was changed on a lead, its deal and its handoffs, asked for when its page is opened and again once a change made here, or one that came
 * from somebody else, is on the server. Without an answer (offline, the demo, people from outside) there is none, and the page shows the rest.
 */
export function useLeadHistory(leadId) {
  const { state } = useCrm();
  const lead = state.leads.find(item => item.id === leadId);
  const enabled = Boolean(state.remote) && state.role !== "client" && Boolean(lead);
  // A new key when the lead, its deal or its handoffs are not as they were. A change still waiting here (a lead just made, too) is not on
  // the server yet: it is asked once that has been sent.
  const key = enabled && !state.queue.some(item => item.leadId === leadId)
    ? JSON.stringify([leadId, lead.version, state.deals.filter(deal => deal.leadId === leadId).map(deal => [deal.stage, deal.amount, deal.fee, deal.closeDate]), state.handoffs.filter(item => item.leadId === leadId).map(item => [item.id, item.status])])
    : "";
  const [found, setFound] = useState({ leadId: "", events: NONE });
  useEffect(() => {
    if (!key) return undefined;
    let live = true;
    api.leadHistory(leadId).then(answer => live && setFound({ leadId, events: answer.events || NONE }), () => {});
    return () => {
      live = false;
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps -- key stands for leadId and what is on the lead now
  }, [key]);
  const people = state.remote?.people;
  return useMemo(
    () => (enabled && found.leadId === leadId ? historyItems(leadId, found.events, id => (people || []).find(person => person.id === id)?.name || "a former member") : NONE),
    [enabled, found, leadId, people],
  );
}
