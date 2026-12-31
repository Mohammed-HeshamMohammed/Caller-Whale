// A lead's next step is real work: its earliest open task (a call, a text, an appointment, a follow-up), or the callback set on it.
// A lead with neither gets a suggestion from its stage, which one click turns into a task.

import { wallParts } from "./data.ts";

export const STEP_TYPES = ["Call", "Text", "Appointment", "Follow-up"];

const SUGGESTED: Record<string, { title: string; type: string }> = {
  New: { title: "First call", type: "Call" },
  Contacted: { title: "Follow-up call", type: "Follow-up" },
  Interested: { title: "Book an appointment", type: "Appointment" },
  Qualified: { title: "Hand to a closer", type: "Follow-up" },
};

export type NextStep =
  | { kind: "task"; id: string; title: string; type: string; date: string; time: string; assignee: string; overdue: boolean }
  | { kind: "callback"; title: string; type: string; date: string; time: string; overdue: boolean }
  | { kind: "suggested"; title: string; type: string };

type Lead = { id: string; stage?: string; verdict?: string; callbackDate?: string; callback?: string; archived?: boolean };
type Deal = { leadId?: string };
type Task = { id: string; leadId?: string; done?: boolean; date?: string; time?: string; title: string; type?: string; assignee?: string };

/** The workspace's date and time as text that sorts in time order: 2026-11-15T09:30. */
export const localKey = (now?: Date): string => wallParts(now).join("T");
// A step with a date and no time is due by the end of that day.
const dueKey = (date: string, time?: string) => `${date}T${time || "23:59"}`;

export function nextStepOf(lead: Lead, tasks: Task[], now: Date = new Date(), deals: Deal[] = [], alone = false): NextStep | null {
  const at = localKey(now);
  const open = tasks
    .filter(task => task.leadId === lead.id && !task.done)
    .sort((a, b) => (a.date ? dueKey(a.date, a.time) : "~").localeCompare(b.date ? dueKey(b.date, b.time) : "~"));
  const task = open[0];
  if (task)
    return {
      kind: "task",
      id: task.id,
      title: task.title,
      type: task.type || "Follow-up",
      date: task.date || "",
      time: task.time || "",
      assignee: task.assignee || "",
      overdue: Boolean(task.date) && dueKey(task.date as string, task.time) < at,
    };
  if (lead.callbackDate)
    return { kind: "callback", title: "Callback", type: "Call", date: lead.callbackDate, time: lead.callback || "", overdue: dueKey(lead.callbackDate, lead.callback) < at };
  if (lead.archived || lead.stage === "Closed" || lead.verdict === "Do not call") return null;
  if (lead.verdict === "Wrong number") return null; // there is nobody to reach on it
  if (lead.stage === "Qualified" && deals.some(deal => deal.leadId === lead.id)) return null; // it went to a closer already, whatever came of it
  const suggested = alone && lead.stage === "Qualified" ? { title: "Start the deal", type: "Follow-up" } : SUGGESTED[lead.stage || "New"]; // alone, they are the closer too
  return suggested ? { kind: "suggested", ...suggested } : null;
}
