// The words and small rules behind the Settings pages of a real workspace: what each ability means, how an agency's own role is named,
// the time zones to choose from, and when a missed call is tried again. Pure functions: the pages and the tests use them the same way.

/** What a role may do, in the server's names and in people's words. "admin" is not here: only the owner and the admins they name have it. */
export const ABILITIES: { id: string; label: string }[] = [
  { id: "edit", label: "Change leads and their notes" },
  { id: "assign", label: "Give leads to people" },
  { id: "handoff", label: "Hand leads to a closer" },
  { id: "accept", label: "Accept handoffs" },
  { id: "call", label: "Call leads" },
  { id: "message", label: "Text and email leads" },
  { id: "export", label: "Export leads" },
  { id: "finance", label: "See deal amounts" },
  { id: "import", label: "Import lists" },
  { id: "review", label: "Check numbers in Skip Tracing" },
  { id: "rules", label: "Change the follow-up rules" },
];

/** Whose leads a role sees. */
export const REACH: { id: string; label: string; help: string }[] = [
  { id: "own", label: "Only their own leads", help: "The leads given to them." },
  { id: "team", label: "Their teams' leads", help: "Give this role beside Caller, Closer or Researcher: those are the roles that sit in a team." },
  { id: "organization", label: "Everyone's leads", help: "Every lead of the agency." },
];

const REACH_WORDS = { own: "Sees only their own leads", team: "Sees their teams' leads", organization: "Sees everyone's leads", shared: "Sees only what is shared with them", project: "Sees their projects' leads", none: "Adds no leads of its own" };
export const reachWords = (scope: string): string => REACH_WORDS[scope as keyof typeof REACH_WORDS] || REACH_WORDS.none;

const ROLE_NAMES = { owner: "Agency owner", solo: "Solo operator", admin: "Admin", manager: "Team lead", caller: "Caller", closer: "Acquisitions / closer", researcher: "Data researcher", client: "Client / partner" };
/** A role in words: a standard one's name, or an agency's own from its key ("senior_closer": "Senior closer"). */
export function roleName(key: string): string {
  if (key in ROLE_NAMES) return ROLE_NAMES[key as keyof typeof ROLE_NAMES];
  const words = key.replaceAll("_", " ").trim();
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** The key the server keeps a role under, from the name someone types. "" when the name has nothing it can use. */
export function roleKeyFrom(name: string): string {
  return name.normalize("NFKD").replace(/[̀-ͯ]/g, "").toLowerCase().replace(/[^a-z0-9]+/g, "_").replace(/^[^a-z]+/, "").replace(/_+$/, "").slice(0, 40).replace(/_+$/, "");
}

/** Whether a role can really do something: the follow-up rules are the whole agency's, so they need everyone's leads (crm-core followups.go). */
export const roleMay = (role: { capabilities?: string[]; scope: string }, ability: string): boolean =>
  Boolean(role.capabilities?.includes(ability)) && (ability !== "rules" || role.scope === "organization");

/** What is wrong with a new role before the server is asked, or "". */
export function roleProblem(name: string, abilities: string[], taken: string[]): string {
  const key = roleKeyFrom(name);
  if (!key) return "Name the role with English letters, like Senior closer.";
  if (key in ROLE_NAMES || taken.includes(key)) return "There is already a role with that name.";
  if (!abilities.length) return "Choose at least one thing this role may do.";
  return "";
}

const COMMON_ZONES = ["America/New_York", "America/Chicago", "America/Denver", "America/Phoenix", "America/Los_Angeles", "America/Anchorage", "Pacific/Honolulu", "UTC"];
const COMMON_NAMES = { "America/New_York": "Eastern", "America/Chicago": "Central", "America/Denver": "Mountain", "America/Phoenix": "Arizona", "America/Los_Angeles": "Pacific", "America/Anchorage": "Alaska", "Pacific/Honolulu": "Hawaii" };

/** Every time zone to choose from, the United States and UTC (where a new agency starts) first, each with the time there now. `current` is always in the list. */
export function zoneOptions(current: string, now = new Date()): { id: string; label: string }[] {
  const every = typeof Intl.supportedValuesOf === "function" ? Intl.supportedValuesOf("timeZone") : [];
  const rest = [...new Set([...every, ...(current ? [current] : [])])].filter(id => !COMMON_ZONES.includes(id)).sort();
  return [...COMMON_ZONES, ...rest].flatMap(id => {
    try {
      const clock = new Intl.DateTimeFormat("en-GB", { timeZone: id, hour: "2-digit", minute: "2-digit" }).format(now);
      const place = id.replaceAll("_", " ");
      return [{ id, label: (id in COMMON_NAMES ? COMMON_NAMES[id as keyof typeof COMMON_NAMES] + " (" + place.split("/").pop() + ")" : place) + " · " + clock }];
    } catch {
      return []; // this browser does not know the zone
    }
  });
}

type Outcome = { label: string; meaning: string; recallDays: number | null; help: string };
const missed = (outcome: Outcome) => outcome.meaning === "voicemail" || outcome.meaning === "no_answer";

/** In how many days an outcome's lead is called again: the agency's own number for a missed call (crm-core followups.go), else the usual. 0: not planned. */
export function recallDaysFor(outcome: Outcome, missedCallDays?: number): number {
  return missed(outcome) ? (missedCallDays ?? outcome.recallDays ?? 0) : outcome.recallDays ?? 0;
}

const inDays = (days: number) => (days === 0 ? "No next try is planned" : days === 1 ? "Try again tomorrow" : `Try again in ${days} days`);
/** What an outcome's button says it does, with the agency's own number of days. */
export function outcomeHelp(outcome: Outcome, missedCallDays?: number): string {
  if (!missed(outcome)) return outcome.help;
  const next = inDays(recallDaysFor(outcome, missedCallDays));
  return outcome.help.startsWith("Try again") ? next : `${outcome.help} · ${next}`;
}

/** Bytes as people read them: "0 MB", "12 MB", "1.5 GB". */
export function sizeWords(bytes: number): string {
  const mb = bytes / (1024 * 1024);
  if (mb >= 1024) return `${Number((mb / 1024).toFixed(1))} GB`;
  return bytes > 0 && mb < 1 ? "Under 1 MB" : `${Math.round(mb)} MB`;
}
