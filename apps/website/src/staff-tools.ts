/** Small pieces the staff tools share, kept apart from the screens so they can be tested. */

/** "09:30" as minutes of the day, and back. Midnight at the end of a day is 24:00. */
export const toMinutes = (clock: string) => { const [h, m] = clock.split(":").map(Number); return h * 60 + (m || 0); };
export const toClock = (minutes: number) => `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;

/** Area codes written any way ("305, 786 954"), each once. */
export const areaCodes = (text: string) => [...new Set(text.match(/\d+/g) || [])];

/** Saved views: a name for a set of filters, kept in this browser. A broken or foreign value counts as none. */
export type SavedView = { name: string; value: Record<string, string> };
export function parseViews(raw: string | null): SavedView[] {
  try {
    const list = JSON.parse(raw || "[]");
    return Array.isArray(list) ? list.filter(item => item && typeof item.name === "string" && item.value && typeof item.value === "object") : [];
  } catch { return []; }
}
/** The list with one more view; a view of the same name is replaced. At most 20. */
export const withView = (list: SavedView[], view: SavedView) => [...list.filter(item => item.name !== view.name), view].slice(-20);

/** What each page of the staff dashboard is for, in a few lines. */
export const TIPS: Record<string, string[]> = {
  overview: ["People, plans, usage and money in one look. Support lands on Work instead.", "Press Ctrl+K (or Cmd+K) anywhere to find an agency, a person or a conversation."],
  team: ["Who works here, with which role. Owner and cofounder roles are permanent.", "Giving system admin needs a second person's approval."],
  members: ["Every account that is not staff. Click a name for the person's own page: sign them out everywhere or disable the account there."],
  agencies: ["The agencies that may need a call come first. Tick several to give the staff the same task about each.", "On an agency's page: pause it, stop its calls or texts, cap its calling, or hold its records for a legal case."],
  work: ["Today shows everything open with a date, soonest first. Choose a kind for its own list and form.", "Tick several to change their step, person or date together. Save a search as a view to come back to it."],
  health: ["A score from how the agency works, with the reasons. Red ones need a call.", "First 90 days shows what a new agency has not done yet."],
  usage: ["Minutes, payments and profit by agency and month, for the owner, cofounders and system admins.", "Founders are emailed when an agency passes 80% and all of its minutes."],
  signals: ["What should report in (backups, tests), keys and webhooks with an off switch, connected apps, shared devices, and settings this service is missing."],
  operations: ["Carrier and texting standing, stops, calling rules by area code, restores and practice agencies."],
  switches: ["Features that are on for some agencies, and where."],
  reviews: ["What waits for a decision: approvals, sign-in resets, reports, do-not-call reviews and the status page."],
  access: ["Invitations, the access review every three months, and who changed what."],
  costs: ["What Caller Whale pays each month. Profit on the overview comes from these."],
  announcement: ["The banner and side tab on the website. Nothing shows until you save."],
  help: ["Answer owners here. Draft a reply makes a first version for you to check and change; it never sends by itself.", "Help articles you write or change show on the public help page at once."],
  monitoring: ["The server, its containers, the services and their traffic, read every minute while this is open.", "Logs searches the last 7 days. Grafana's own screens are in the last tab; it still decides when alerts start."],
};
