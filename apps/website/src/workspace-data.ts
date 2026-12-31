// What the dashboard and the chat both read about a workspace. Every request is made as the signed-in person, so each sees only what they may.
import type { Auth } from "@callerwhale/auth-client";
import { steadyFetch } from "@callerwhale/auth-client/steady-fetch.js";

const gateway = (import.meta.env?.VITE_CALLERWHALE_GATEWAY_URL || "https://gate.callerwhale.com").replace(/\/$/, "");

export type Plan = { plan: string; plan_name?: string; status?: string; period_end?: string; seats?: number; minutes_allowed?: number; minutes_used?: number; limited: boolean; payment_required: boolean };
export type Members = { members: { user_id?: string; roles: string[]; restrictions?: string[]; suspended_at?: number }[]; teams: unknown[]; seats_used?: number | null };
export type Person = { user_id: string; name: string; roles: string[]; team_name: string; suspended: boolean };
export type Totals = { user_id: string; dials: number; connects: number; qualified: number; callbacks: number; bad_numbers: number; do_not_call: number; leads_worked: number; leads_held: number; tasks_done: number; tasks_open: number; tasks_overdue: number; notes: number; last_active?: string };

export async function authCall(auth: Auth, base: string, path: string, headers: Record<string, string> = {}, problem = "That could not be loaded.") {
  const token = await auth.accessToken();
  if (!token) throw new Error("Sign in again to continue.");
  const response = await steadyFetch(`${base}${path}`, { headers: { Authorization: `Bearer ${token}`, ...headers } });
  const body = await response.json().catch(() => null);
  if (!response.ok) throw new Error(body?.error || problem);
  return body;
}

const day = (date: Date) => `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}-${String(date.getDate()).padStart(2, "0")}`;

/** What each person did over the last days, from the CRM. */
export async function loadActivity(auth: Auth, orgId: string, days: number): Promise<(Person & Partial<Totals>)[]> {
  const to = new Date();
  const from = new Date(to);
  from.setDate(to.getDate() - (days - 1));
  const body = await authCall(auth, gateway, `/api/v1/stats/members?from=${day(from)}&to=${day(to)}`, { "x-callerwhale-org": orgId }, "The team's numbers could not be loaded.") as { people?: Person[]; totals?: Totals[] };
  const totals = new Map((body?.totals || []).map(row => [row.user_id, row]));
  return (body?.people || []).map(person => ({ ...person, ...(totals.get(person.user_id) || {}) }));
}

/** How a plan stands. canPay: the person can pay for it here, so they are not sent to ask. */
export const planWords = (plan: Plan, canPay = false) => `${plan.payment_required ? canPay ? "Needs paying" : "Ended: ask Caller Whale to renew it" : plan.status === "trialing" ? "Trial" : "Active"}${plan.period_end ? ` · until ${new Date(plan.period_end).toLocaleDateString()}` : ""}`;
/** The calling minutes used in the plan's current period, of those it comes with; "" when there is nothing to tell. */
export const minutesWords = (plan: Pick<Plan, "minutes_allowed" | "minutes_used">) => {
  const used = plan.minutes_used || 0; // left out of the answer when none were used
  if (plan.minutes_allowed) return `${used.toLocaleString()} of ${plan.minutes_allowed.toLocaleString()} calling minutes used`;
  return used ? `${used.toLocaleString()} calling minutes used` : "";
};
/** A plan with less than three days left, or no end that is known. */
export const endsSoon = (plan: Pick<Plan, "period_end">, now = Date.now()) => !plan.period_end || Date.parse(plan.period_end) - now < 3 * 86_400_000;
export const isWorking = (person: { roles: string[] }) => !(person.roles.length === 1 && person.roles[0] === "client");
/** Someone whose every role runs the workspace: the owner, an admin or a team lead. They take a seat only while they make calls. */
export const onlyManages = (roles: string[]) => roles.some(role => role !== "client") && roles.every(role => ["owner", "admin", "manager", "client"].includes(role));
/** What to say about the waiting invitations that have no seat left to accept into, or "". */
export const seatlessWords = (invitations: { email: string; status?: string; status_reason?: string }[]) => {
  const stuck = invitations.filter(item => item.status === "blocked" && /seat/i.test(item.status_reason || "")).map(item => item.email);
  if (!stuck.length) return "";
  return `No seat is left for ${stuck.length === 1 ? `the invitation to ${stuck[0]}` : `${stuck.length} waiting invitations`}: add a seat or free one before ${stuck.length === 1 ? "it is" : "they are"} accepted.`;
};
export const makesCalls = (person: { restrictions?: string[] }) => !person.restrictions?.includes("call");
/** Whether someone uses one of the plan's seats, by the same rule as the server (services/authz/seats.go). */
export const takesSeat = (person: { roles: string[]; restrictions?: string[]; suspended_at?: number }) => !person.suspended_at && person.roles.length > 0 && isWorking(person) && (!onlyManages(person.roles) || makesCalls(person));
export const percent = (part: number, whole: number) => (whole ? `${Math.round((part / whole) * 100)}%` : "—");
